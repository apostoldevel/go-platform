// Package rest is what every GoAPI package repeats over api.*: the
// conventions of /api/v2 — a list with total and paging, a
// single row with ETag and 304, problem+json for any error, JSON bodies
// with unknown keys refused (as CheckJsonbKeys does), Idempotency-Key replay.
// A package supplies its api.* names and its writable body; the shape of the
// wire is here. It mirrors the SQL schema `rest` in role: the dispatcher
// convention, not the business.
package rest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/apostoldevel/go-platform/lib/query"
	"github.com/jackc/pgx/v5"
)

// Doer runs the request transaction (pgtx.Runner in production).
type Doer interface {
	Do(ctx context.Context, s pgtx.Session, req *pgtx.Request, fn func(context.Context, pgx.Tx) error) error
}

// Resource names the api.* functions of one resource. Get takes ($1::uuid),
// List takes (search, filter, limit, offset, orderby), Count takes (search,
// filter) — the shapes db-platform generates for every entity and for the
// admin module's users/groups/areas/interfaces alike.
type Resource struct {
	Prefix  string // "/api/v2/users"
	GetFn   string // "api.get_user"
	ListFn  string // "api.list_user"
	CountFn string // "api.count_user"
	IntID   bool   // the id is a bigint (journals), not a uuid
	// Columns, when set, are the columns of the view behind the resource
	// (ColumnsOf its row struct): a `fields` name outside them is refused
	// before the database. Unset, `fields` is not checked and a name the
	// row has not is dropped from the answer.
	Columns []string
}

// ReqOf describes the request for the journal and the route guard; status is
// what the handler will answer on success. The path is the escaped one, as
// it came: daemon.begin judges the path the mux routed, and a %2F inside a
// segment must not read as a deeper node there (it refuses any escape).
func ReqOf(r *http.Request, status int, payload []byte) *pgtx.Request {
	return &pgtx.Request{Method: r.Method, Path: r.URL.EscapedPath(), Payload: payload, RequestID: r.Header.Get("X-Request-Id"), Status: status}
}

// Fail writes any error as problem+json; a non-problem becomes 500 and is logged.
func Fail(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var p *problem.Problem
	if !errors.As(err, &p) {
		if log == nil {
			log = slog.Default()
		}
		log.Error("unexpected error", "request_id", r.Header.Get("X-Request-Id"), "err", err)
		p = problem.New(500, "internal", "Internal error", "")
	}
	p.Write(w, r)
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID says whether s has the shape of a UUID.
func IsUUID(s string) bool { return uuidRe.MatchString(s) }

// IDOf is the {id} path value, refused before the database when it is not a UUID.
func IDOf(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !IsUUID(id) {
		return "", problem.New(400, "validation", "Bad request", "id must be a UUID")
	}
	return id, nil
}

// IntIDOf is the {id} path value of a journal row: a positive integer.
func IntIDOf(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, problem.New(400, "validation", "Bad request", "id must be a positive integer")
	}
	return id, nil
}

// id is the {id} of this resource in the type its api.* takes.
func (res Resource) id(r *http.Request) (any, error) {
	if res.IntID {
		return IntIDOf(r)
	}
	return IDOf(r)
}

// WriteJSON writes a JSON body with the status.
func WriteJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// ETagOf derives the weak ETag of a row: from its last update where the view
// exposes one (`lastupdate` of Object<X>, or `udate`), otherwise a
// digest of the row itself — api.user and the admin views carry no stamp,
// and If-Match must still be able to say "unchanged since I read it".
func ETagOf(row json.RawMessage) string {
	if len(row) == 0 || !json.Valid(row) {
		return ""
	}
	var u struct {
		LastUpdate string `json:"lastupdate"`
		Udate      string `json:"udate"`
	}
	_ = json.Unmarshal(row, &u)
	if u.LastUpdate == "" {
		u.LastUpdate = u.Udate
	}
	if u.LastUpdate != "" {
		return `W/"` + u.LastUpdate + `"`
	}
	return `W/"` + hashOf(row)[:32] + `"`
}

func hashOf(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// MaxBody is the largest body ReadBody takes.
const MaxBody = 1 << 20

// maxDrain bounds what is read and dropped of a body that is refused as too
// large: a proxy that is still sending gets the answer, not a closed socket.
const maxDrain = 16 << 20

// ReadBody decodes a JSON object body of at most MaxBody bytes, refusing
// unknown keys; an empty body is not an error — the handler decides whether
// it needs one. A larger body is 413.
func ReadBody(r *http.Request, into any) ([]byte, error) {
	return ReadBodyLimit(r, into, MaxBody)
}

// ReadBodyLimit is ReadBody with a limit of the route's own, in bytes; the
// limit is a whole number of MiB.
func ReadBodyLimit(r *http.Request, into any, limit int64) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return nil, problem.New(400, "validation", "Bad request", "cannot read body")
	}
	if int64(len(raw)) > limit {
		_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, maxDrain))
		return nil, problem.New(413, "validation", "Payload too large", "body over "+strconv.FormatInt(limit>>20, 10)+" MiB")
	}
	if len(raw) == 0 {
		return raw, nil
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		bad := problem.New(400, "validation", "Bad request", err.Error())
		// encoding/json has no typed error for DisallowUnknownFields: its
		// text is the only mark, pinned by TestReadBody_UnknownKeyCode
		if strings.HasPrefix(err.Error(), "json: unknown field ") {
			bad = bad.WithCode(problem.CodeJSONKey)
		}
		return nil, bad
	}
	if dec.Decode(new(json.RawMessage)) != io.EOF {
		return nil, problem.New(400, "validation", "Bad request", "trailing data after JSON value")
	}
	return raw, nil
}

// ColumnsOf are the json names of a row struct, in field order, embedded
// structs flattened and `json:"-"` left out — the columns of the view the
// struct describes. Anything but a struct (or a pointer to one) has none.
func ColumnsOf(row any) []string {
	t := reflect.TypeOf(row)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	var out []string
	var walk func(reflect.Type)
	walk = func(t reflect.Type) {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			tag := f.Tag.Get("json")
			name, _, _ := strings.Cut(tag, ",")
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem() // encoding/json flattens an embedded *Struct too
			}
			switch {
			case tag == "-":
			case f.Anonymous && name == "" && ft.Kind() == reflect.Struct:
				walk(ft)
			case !f.IsExported():
			case name == "":
				out = append(out, f.Name)
			default:
				out = append(out, name)
			}
		}
	}
	walk(t)
	return out
}

// CheckFields refuses, with 400 and the code v1 gives it (IncorrectValueInArray,
// array `fields`), the first name of fields that is not among the columns of
// the view. With no columns the route does not know its view, and nothing
// is refused.
func CheckFields(fields, columns []string) error {
	if len(columns) == 0 {
		return nil
	}
	for _, f := range fields {
		if !slices.Contains(columns, f) {
			return problem.New(400, "validation", "Bad request",
				`Invalid value "`+f+`" in array "fields". Valid values: [`+strings.Join(columns, ", ")+`]`).WithCode(problem.CodeArrayValue)
		}
	}
	return nil
}

// Project keeps only the requested fields (api.list_* has no pFields).
func Project(row json.RawMessage, fields []string) json.RawMessage {
	if len(fields) == 0 {
		return row
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(row, &m) != nil {
		return row
	}
	out := make(map[string]json.RawMessage, len(fields))
	for _, f := range fields {
		if v, ok := m[f]; ok {
			out[f] = v
		}
	}
	b, _ := json.Marshal(out)
	return b
}

// Rows collects row_to_json rows of a query.
//
// Deprecated: text of SQL does not pass under the daemon role — use
// pgtx.Call; kept until the projects on go-platform have moved.
func Rows(ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]json.RawMessage, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var row json.RawMessage
		if err := rows.Scan(&row); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// RowsHandler answers a whole row_to_json query as a JSON array — the v1
// branches that read a view or a set-returning function with no paging.
//
// Deprecated: use CallRowsHandler.
func RowsHandler(d Doer, log *slog.Logger, sql string, args ...any) http.HandlerFunc {
	return RowsOf(d, log, sql, func(*http.Request) ([]any, error) { return args, nil })
}

// RowsOf is RowsHandler with the arguments decided from the request — its
// error is answered as is, before the database.
//
// Deprecated: use CallRowsOf.
func RowsOf(d Doer, log *slog.Logger, sql string, args func(*http.Request) ([]any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, err := args(r)
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var rows []json.RawMessage
		err = d.Do(r.Context(), platform.SessionOf(r), ReqOf(r, 200, nil), func(ctx context.Context, tx pgx.Tx) (err error) {
			rows, err = Rows(ctx, tx, sql, a...)
			return err
		})
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		body, _ := json.Marshal(rows)
		WriteJSON(w, 200, body)
	}
}

// CallRowsHandler answers every row of one api.* function as a JSON array —
// the v1 branches that read a set-returning function with no paging.
func CallRowsHandler(d Doer, log *slog.Logger, fn string, args pgtx.Args) http.HandlerFunc {
	return CallRowsOf(d, log, fn, func(*http.Request) (pgtx.Args, error) { return args, nil })
}

// CallRowsOf is CallRowsHandler with the arguments decided from the request
// — its error is answered as is, before the database.
func CallRowsOf(d Doer, log *slog.Logger, fn string, args func(*http.Request) (pgtx.Args, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, err := args(r)
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var rows []json.RawMessage
		err = d.Do(r.Context(), platform.SessionOf(r), ReqOf(r, 200, nil), func(ctx context.Context, tx pgx.Tx) (err error) {
			rows, err = pgtx.Call(ctx, tx, fn, a)
			return err
		})
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		body, _ := json.Marshal(rows)
		WriteJSON(w, 200, body)
	}
}

// CallRowHandler answers one row of an api.* function keyed by the request —
// a lookup by something other than the id (a catalogue code, path elements):
// args decides the arguments (its error is answered as is), no row is 404,
// the row carries an ETag and honours If-None-Match as Get does.
func CallRowHandler(d Doer, log *slog.Logger, fn string, args func(*http.Request) (pgtx.Args, error)) http.HandlerFunc {
	return rowHandler(d, log, args, func(ctx context.Context, tx pgx.Tx, a pgtx.Args) (json.RawMessage, error) {
		return pgtx.CallRow(ctx, tx, fn, a)
	}, nil)
}

// RowHandler answers one row of an api.* query keyed by the request — a
// lookup by something other than the id (a catalogue code, path elements):
// args decides the arguments (its error is answered as is), no row is 404,
// the row carries an ETag and honours If-None-Match as Get does.
//
// Deprecated: use CallRowHandler.
func RowHandler(d Doer, log *slog.Logger, sql string, args func(*http.Request) ([]any, error)) http.HandlerFunc {
	return rowHandler(d, log, args, func(ctx context.Context, tx pgx.Tx, a []any) (json.RawMessage, error) {
		var row json.RawMessage
		err := tx.QueryRow(ctx, sql, a...).Scan(&row)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pgtx.ErrNoRow
		}
		return row, err
	}, nil)
}

// RowFunc is the one-row answer over any read — a call whose row is shaped
// in Go (a scalar wrapped into an object, a projection): pgtx.ErrNoRow is
// 404, the row carries an ETag and honours If-None-Match.
func RowFunc(d Doer, log *slog.Logger, args func(*http.Request) (pgtx.Args, error), read func(context.Context, pgx.Tx, pgtx.Args) (json.RawMessage, error)) http.HandlerFunc {
	return rowHandler(d, log, args, read, nil)
}

// RowFieldsFunc is RowFunc whose body is cut to the fields the request names:
// fields decides them (its error is answered as is; none means the whole row).
// The ETag and If-None-Match are those of the whole row, not of the cut — the
// tag names the version of the row, and the If-Match of a PATCH is compared
// with the whole row too.
func RowFieldsFunc(d Doer, log *slog.Logger, args func(*http.Request) (pgtx.Args, error), read func(context.Context, pgx.Tx, pgtx.Args) (json.RawMessage, error), fields func(*http.Request) ([]string, error)) http.HandlerFunc {
	return rowHandler(d, log, args, read, fields)
}

// rowHandler is the one-row answer of RowHandler and CallRowHandler: no row
// is 404, the row carries an ETag and honours If-None-Match. fields, when set,
// is read before the database and cuts the body, never the ETag.
func rowHandler[A any](d Doer, log *slog.Logger, args func(*http.Request) (A, error), read func(context.Context, pgx.Tx, A) (json.RawMessage, error), fields func(*http.Request) ([]string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, err := args(r)
		var cut []string
		if err == nil && fields != nil {
			cut, err = fields(r)
		}
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var row json.RawMessage
		req := ReqOf(r, 200, nil)
		if err := d.Do(r.Context(), platform.SessionOf(r), req, func(ctx context.Context, tx pgx.Tx) error {
			var err error
			if row, err = read(ctx, tx, a); errors.Is(err, pgtx.ErrNoRow) {
				return problem.New(404, "not-found", "Not found", "")
			} else if err != nil {
				return err
			}
			if tag := ETagOf(row); tag != "" && r.Header.Get("If-None-Match") == tag {
				req.Status = 304
			}
			return nil
		}); err != nil {
			Fail(w, r, log, err)
			return
		}
		SetETag(w, row)
		if req.Status == 304 {
			w.WriteHeader(304)
			return
		}
		WriteJSON(w, 200, Project(row, cut))
	}
}

// GetRow is one row of Get by id; no row is 404 — RLS does not distinguish
// "no such object" from "no rights", neither does the answer.
func (res Resource) GetRow(ctx context.Context, tx pgx.Tx, id any) (json.RawMessage, error) {
	row, err := pgtx.CallRow(ctx, tx, res.GetFn, pgtx.Args{"id": id})
	if errors.Is(err, pgtx.ErrNoRow) {
		return nil, problem.New(404, "not-found", "Not found", "")
	}
	return row, err
}

// List is GET <prefix>: ?filter/sort/fields/page → api.count_* + api.list_*,
// answered as {items, total, limit, offset}.
func (res Resource) List(d Doer, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params, err := query.Parse(r.URL.Query())
		if err != nil {
			Fail(w, r, log, QueryError(err))
			return
		}
		if err := CheckFields(params.Fields, res.Columns); err != nil {
			Fail(w, r, log, err)
			return
		}
		search, orderby, _ := params.JSONArgs()
		var items []json.RawMessage
		var total int64
		qp, _ := json.Marshal(map[string]any{"query": r.URL.RawQuery})
		err = d.Do(r.Context(), platform.SessionOf(r), ReqOf(r, 200, qp), func(ctx context.Context, tx pgx.Tx) error {
			if err := pgtx.CallScalar(ctx, tx, res.CountFn, pgtx.Args{"search": pgtx.JSON(search)}, &total); err != nil {
				return err
			}
			rows, err := pgtx.Call(ctx, tx, res.ListFn, pgtx.Args{"search": pgtx.JSON(search), "limit": params.Limit, "offset": params.Offset, "orderby": pgtx.JSON(orderby)})
			if err != nil {
				return err
			}
			for _, row := range rows {
				items = append(items, Project(row, params.Fields))
			}
			return nil
		})
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		if items == nil {
			items = []json.RawMessage{}
		}
		body, _ := json.Marshal(map[string]any{"items": items, "total": total, "limit": params.Limit, "offset": params.Offset})
		WriteJSON(w, 200, body)
	}
}

// Get is GET <prefix>/{id}: the row with ETag, 304 on If-None-Match.
func (res Resource) Get(d Doer, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := res.id(r)
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var row json.RawMessage
		req := ReqOf(r, 200, nil)
		if err := d.Do(r.Context(), platform.SessionOf(r), req, func(ctx context.Context, tx pgx.Tx) error {
			if row, err = res.GetRow(ctx, tx, id); err != nil {
				return err
			}
			// decided here so that api.log_request records the status that goes on the wire
			if tag := ETagOf(row); tag != "" && r.Header.Get("If-None-Match") == tag {
				req.Status = 304
			}
			return nil
		}); err != nil {
			Fail(w, r, log, err)
			return
		}
		if tag := ETagOf(row); tag != "" {
			w.Header().Set("ETag", tag)
		}
		if req.Status == 304 {
			w.WriteHeader(304)
			return
		}
		WriteJSON(w, 200, row)
	}
}

// Precondition is the 428 of a PATCH without If-Match — decided before the
// body is read and before the database is touched.
func Precondition(r *http.Request) error {
	if r.Header.Get("If-Match") == "" {
		return problem.New(428, "precondition-required", "Precondition required", "PATCH needs If-Match with the ETag of the current revision")
	}
	return nil
}

// ConditionalCtx is the context of a request that reads a row, compares its
// If-Match and writes: its transaction runs at REPEATABLE READ (see
// pgtx.RepeatableRead), so two writes carrying the same ETag cannot both pass.
func ConditionalCtx(r *http.Request) context.Context {
	return pgtx.RepeatableRead(r.Context())
}

// IfMatch compares If-Match with the current row inside the transaction:
// 412 when the row moved on since it was read.
func IfMatch(r *http.Request, current json.RawMessage) error {
	if err := Precondition(r); err != nil {
		return err
	}
	if tag := r.Header.Get("If-Match"); tag != "*" && ETagOf(current) != tag { // RFC 9110 §13.1.1: * is any current row
		return problem.New(412, "precondition-failed", "Precondition failed", "the object changed since it was read")
	}
	return nil
}

// ── Idempotency-Key ────────────────────────────────────────────────────

// SetETag sets the ETag of a row when it has one.
func SetETag(w http.ResponseWriter, row json.RawMessage) {
	if tag := ETagOf(row); tag != "" {
		w.Header().Set("ETag", tag)
	}
}

// Idempotency is the policy of the Idempotency-Key of a POST: how long the
// database keeps the answer. The answers themselves live in the database
// (gateway.idempotency, db-platform 1.2.52), shared by every instance of the
// module and surviving a restart; a nil *Idempotency turns the key off.
type Idempotency struct {
	ttl time.Duration
}

// NewIdempotency makes the policy: the answer of a key is kept for ttl.
func NewIdempotency(ttl time.Duration) *Idempotency { return &Idempotency{ttl: ttl} }

var errNoAnswer = errors.New("rest: the action returned no answer")

// MaxIdempotencyScope is the longest request path the database takes as the scope of a key.
const MaxIdempotencyScope = 1024

// MaxIdempotencyKey is the longest Idempotency-Key the database takes.
const MaxIdempotencyKey = 255

// IdemAware is implemented by a Doer that knows whether its database has the
// store; a Doer that does not say (a test double) is taken to have it.
type IdemAware interface{ HasIdempotency() bool }

// Answer is the whole answer of a request that writes: what Once sends and,
// under an Idempotency-Key, what the database keeps for the replay.
type Answer struct {
	Status int
	Header http.Header
	Body   []byte
}

// JSONAnswer is a JSON answer with the status.
func JSONAnswer(status int, body []byte) *Answer {
	return &Answer{Status: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: body}
}

// Write sends the answer; replayed marks it with Idempotency-Replayed.
func (a *Answer) Write(w http.ResponseWriter, replayed bool) {
	for k, v := range a.Header {
		w.Header()[k] = v
	}
	if replayed {
		w.Header().Set("Idempotency-Replayed", "true")
	}
	w.WriteHeader(a.Status)
	_, _ = w.Write(a.Body)
}

// idemState is the row api.idempotency_begin answers with.
type idemState struct {
	State  string          `json:"state"`
	Status int             `json:"status"`
	Header json.RawMessage `json:"header"`
	Body   *string         `json:"body"`
}

// Once runs a POST that writes under its Idempotency-Key. act is the action:
// it runs inside the request transaction and returns the answer it will give.
//
// With no key (or no policy, or a database without the store) act just runs.
// With a key the transaction begins with api.idempotency_begin: a key that
// is new runs act and stores its answer in the same transaction
// (api.idempotency_complete), so the key and the action commit or vanish
// together; a key already answered replays that answer without running act;
// another body under the key is 409; a key whose first request is still in
// flight is waited for on the database's unique index and, after the wait,
// 409. An action that fails rolls the claim back with it — the answer of a
// failure is not stored and the retry runs again. The transaction is at READ
// COMMITTED: under REPEATABLE READ a claim committed after the snapshot is a
// serialization failure, not a replay.
func Once(w http.ResponseWriter, r *http.Request, d Doer, idem *Idempotency, raw []byte, log *slog.Logger, req *pgtx.Request, act func(context.Context, pgx.Tx) (*Answer, error)) {
	var ans *Answer
	replayed := false
	key := r.Header.Get("Idempotency-Key")
	if aw, ok := d.(IdemAware); key == "" || idem == nil || (ok && !aw.HasIdempotency()) {
		err := d.Do(r.Context(), platform.SessionOf(r), req, func(ctx context.Context, tx pgx.Tx) (err error) {
			if ans, err = act(ctx, tx); err == nil && ans == nil {
				err = errNoAnswer
			}
			return err
		})
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		ans.Write(w, false)
		return
	}
	if len(r.URL.Path) > MaxIdempotencyScope {
		Fail(w, r, log, problem.New(400, "validation", "Bad request", "the path is too long for an Idempotency-Key"))
		return
	}
	if len(key) > MaxIdempotencyKey {
		Fail(w, r, log, problem.New(400, "validation", "Bad request", "Idempotency-Key is longer than "+strconv.Itoa(MaxIdempotencyKey)+" characters"))
		return
	}
	scope := r.URL.Path
	err := d.Do(r.Context(), platform.SessionOf(r), req, func(ctx context.Context, tx pgx.Tx) error {
		ans, replayed = nil, false
		row, err := pgtx.CallRow(ctx, tx, "idempotency_begin", pgtx.Args{"scope": scope, "key": key, "hash": hashOf(raw), "ttl": int(idem.ttl / time.Second)})
		if err != nil {
			return err
		}
		var st idemState
		if err := json.Unmarshal(row, &st); err != nil {
			return err
		}
		switch st.State {
		case "new":
		case "replay":
			a := &Answer{Status: st.Status, Header: http.Header{}}
			if st.Body != nil {
				a.Body = []byte(*st.Body)
			}
			if len(st.Header) > 0 {
				if err := json.Unmarshal(st.Header, &a.Header); err != nil {
					return err
				}
			}
			ans, replayed = a, true
			return nil
		case "mismatch":
			return problem.New(409, "conflict", "Conflict", "Idempotency-Key reused with a different body")
		case "busy":
			return problem.New(409, "conflict", "Conflict", "a request with this Idempotency-Key is still in progress")
		default:
			return fmt.Errorf("rest: api.idempotency_begin answered state %q", st.State)
		}
		if ans, err = act(ctx, tx); err != nil {
			return err
		} else if ans == nil {
			return errNoAnswer
		}
		hdr, err := json.Marshal(ans.Header)
		if err != nil {
			return err
		}
		_, err = pgtx.CallRow(ctx, tx, "idempotency_complete", pgtx.Args{"scope": scope, "key": key, "status": ans.Status, "header": json.RawMessage(hdr), "body": string(ans.Body)})
		return err
	})
	if err != nil {
		Fail(w, r, log, err)
		return
	}
	ans.Write(w, replayed)
}

// QueryError translates list parser failures into request problems.
func QueryError(err error) *problem.Problem {
	bad := problem.New(400, "validation", "Bad request", err.Error())
	var unknown *query.UnknownParameter
	if errors.As(err, &unknown) {
		return bad.WithCode(problem.CodeJSONKey)
	}
	return bad
}
