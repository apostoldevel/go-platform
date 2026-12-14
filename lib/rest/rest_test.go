package rest_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/apostoldevel/go-platform/lib/pgtx/pgtxtest"
	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/apostoldevel/go-platform/lib/rest"
	"github.com/jackc/pgx/v5"
)

// noDB fails the test if a handler reaches the database.
type noDB struct{ t *testing.T }

func (n noDB) Do(context.Context, pgtx.Session, *pgtx.Request, func(context.Context, pgx.Tx) error) error {
	n.t.Fatal("database reached")
	return nil
}

func TestETagOf_LastUpdateThenUdateThenHash(t *testing.T) {
	if got := rest.ETagOf([]byte(`{"id":1,"lastupdate":"2026-09-16T10:00:00","udate":"x"}`)); got != `W/"2026-09-16T10:00:00"` {
		t.Fatal(got)
	}
	if got := rest.ETagOf([]byte(`{"id":1,"udate":"2026-09-16T10:00:00"}`)); got != `W/"2026-09-16T10:00:00"` {
		t.Fatal(got)
	}
	// no update stamp (api.user has none): a digest of the row — stable for the same row, different for another
	a, b, c := rest.ETagOf([]byte(`{"id":1,"name":"a"}`)), rest.ETagOf([]byte(`{"id":1,"name":"a"}`)), rest.ETagOf([]byte(`{"id":1,"name":"b"}`))
	if a == "" || a != b || a == c || !strings.HasPrefix(a, `W/"`) {
		t.Fatalf("%s %s %s", a, b, c)
	}
	if rest.ETagOf(nil) != "" || rest.ETagOf([]byte(`not json`)) != "" {
		t.Fatal("garbage must not get a tag")
	}
}

func TestIDOf_RefusesNonUUID(t *testing.T) {
	mux := http.NewServeMux()
	var got string
	var err error
	mux.HandleFunc("GET /x/{id}", func(w http.ResponseWriter, r *http.Request) { got, err = rest.IDOf(r) })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/x/not-a-uuid", nil))
	if err == nil || got != "" {
		t.Fatalf("%q %v", got, err)
	}
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/x/7f3a0000-0000-4000-8000-000000000001", nil))
	if err != nil || got != "7f3a0000-0000-4000-8000-000000000001" {
		t.Fatalf("%q %v", got, err)
	}
}

// The unknown key carries the code v1 gives it (IncorrectJsonKey); the mark is
// the text of encoding/json, which has no typed error for it — this test is
// what breaks if a Go release rewords it.
func TestReadBody_UnknownKeyCode(t *testing.T) {
	var into struct {
		Name *string `json:"name"`
	}
	_, err := rest.ReadBody(httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"a","nope":1}`)), &into)
	var p *problem.Problem
	if !errors.As(err, &p) || p.Status != 400 || p.Code == nil || *p.Code != "ERR-400-061" {
		t.Fatalf("%#v", err)
	}
	// any other decode failure is a 400 with no code
	_, err = rest.ReadBody(httptest.NewRequest("POST", "/", strings.NewReader(`{"name":1}`)), &into)
	if !errors.As(err, &p) || p.Status != 400 || p.Code != nil {
		t.Fatalf("%#v", err)
	}
}

func TestReadBody_UnknownKeyIs400_EmptyIsOK(t *testing.T) {
	var into struct {
		Name *string `json:"name"`
	}
	raw, err := rest.ReadBody(httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"a","nope":1}`)), &into)
	if err == nil {
		t.Fatalf("unknown key accepted: %s", raw)
	}
	raw, err = rest.ReadBody(httptest.NewRequest("POST", "/", strings.NewReader("")), &into)
	if err != nil || len(raw) != 0 {
		t.Fatalf("%v %q", err, raw)
	}
}

func TestList_BadParamsIs400WithoutDB(t *testing.T) {
	res := rest.Resource{Prefix: "/api/v2/xs", GetFn: "api.get_x", ListFn: "api.list_x", CountFn: "api.count_x"}
	rec := httptest.NewRecorder()
	res.List(noDB{t}, nil).ServeHTTP(rec, httptest.NewRequest("GET", "/api/v2/xs?page[limit]=0", nil))
	if rec.Code != 400 || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestGet_BadIDIs400WithoutDB(t *testing.T) {
	res := rest.Resource{Prefix: "/api/v2/xs", GetFn: "api.get_x"}
	mux := http.NewServeMux()
	mux.Handle("GET /api/v2/xs/{id}", res.Get(noDB{t}, nil))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v2/xs/nope", nil))
	if rec.Code != 400 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestIntID_GetTakesBigint(t *testing.T) {
	res := rest.Resource{Prefix: "/api/v2/event-log", GetFn: "api.get_event_log", IntID: true}
	mux := http.NewServeMux()
	mux.Handle("GET /api/v2/event-log/{id}", res.Get(noDB{t}, nil))
	for _, bad := range []string{"nope", "7f3a0000-0000-4000-8000-000000000001", "-1", "0"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v2/event-log/"+bad, nil))
		if rec.Code != 400 {
			t.Fatalf("%s: %d %s", bad, rec.Code, rec.Body)
		}
	}
	if id, err := rest.IntIDOf(bound("GET /api/v2/event-log/{id}", "GET", "/api/v2/event-log/42")); err != nil || id != 42 {
		t.Fatalf("%d %v", id, err)
	}
}

// bound returns the request as the handler of pattern sees it (path values set).
func bound(pattern, method, path string) *http.Request {
	var out *http.Request
	m := http.NewServeMux()
	m.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) { out = r })
	m.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, path, nil))
	return out
}

func TestFail_NonProblemIs500(t *testing.T) {
	rec := httptest.NewRecorder()
	rest.Fail(rec, httptest.NewRequest("GET", "/", nil), nil, context.DeadlineExceeded)
	var p map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 500 || p["type"] != "urn:apostol:error:internal" {
		t.Fatalf("%d %v", rec.Code, p)
	}
}

func TestProject_KeepsRequestedFieldsOnly(t *testing.T) {
	out := rest.Project([]byte(`{"id":1,"a":2,"b":3}`), []string{"id", "b", "zzz"})
	if string(out) != `{"b":3,"id":1}` {
		t.Fatal(string(out))
	}
	if string(rest.Project([]byte(`{"id":1}`), nil)) != `{"id":1}` {
		t.Fatal("no fields = whole row")
	}
}

func TestIfMatch_StarMatchesAnyRow(t *testing.T) {
	r := httptest.NewRequest("PATCH", "/", nil)
	r.Header.Set("If-Match", "*")
	if err := rest.IfMatch(r, []byte(`{"id":1}`)); err != nil {
		t.Fatal(err)
	}
	r.Header.Set("If-Match", `W/"other"`)
	if err := rest.IfMatch(r, []byte(`{"id":1}`)); err == nil {
		t.Fatal("stale tag accepted")
	}
}

// onceRig is a service of two instances on one database (pgtxtest.IdemDB):
// call goes through instance n, act counts its runs.
type onceRig struct {
	db   *pgtxtest.IdemDB
	inst [2]rest.Doer
	runs int
}

func newOnceRig() *onceRig {
	r := &onceRig{db: pgtxtest.NewIdemDB()}
	r.inst = [2]rest.Doer{r.db.Doer(nil), r.db.Doer(nil)}
	return r
}

// call is one POST through instance n; act answers status (or the error when
// fail is set) and, when inner is set, makes another request with the same
// key from inside the action — a request that arrives while the first is in
// flight.
func (r *onceRig) call(n int, path, body, key string, status int, fail error, inner func()) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	rest.Once(rec, req, r.inst[n], rest.NewIdempotency(time.Hour), []byte(body), nil, &pgtx.Request{Method: "POST", Path: path},
		func(context.Context, pgx.Tx) (*rest.Answer, error) {
			r.runs++
			if inner != nil {
				inner()
			}
			if fail != nil {
				return nil, fail
			}
			a := rest.JSONAnswer(status, []byte(`{"n":`+strconv.Itoa(r.runs)+`}`))
			a.Header.Set("Location", path+"/"+strconv.Itoa(r.runs))
			return a, nil
		})
	return rec
}

// The key of a stored answer lives in the database, not in the process: the
// same key and body through the other instance replays the answer — body and
// headers as first given — without running the action; no key, no store.
func TestOnce_ReplaysAcrossInstances(t *testing.T) {
	r := newOnceRig()
	first := r.call(0, "/api/v2/xs", `{"a":1}`, "k", 201, nil, nil)
	second := r.call(1, "/api/v2/xs", `{"a":1}`, "k", 201, nil, nil)
	if r.runs != 1 || r.db.Rows() != 1 {
		t.Fatalf("the action ran %d times, %d rows — want 1, 1", r.runs, r.db.Rows())
	}
	if second.Code != 201 || second.Body.String() != first.Body.String() || second.Header().Get("Location") != first.Header().Get("Location") ||
		second.Header().Get("Content-Type") != "application/json" || second.Header().Get("Idempotency-Replayed") != "true" || first.Header().Get("Idempotency-Replayed") != "" {
		t.Fatalf("replay differs: %d %q %v / %d %q %v", second.Code, second.Body, second.Header(), first.Code, first.Body, first.Header())
	}
	r.call(0, "/api/v2/xs", `{"a":1}`, "", 201, nil, nil)
	r.call(1, "/api/v2/xs", `{"a":1}`, "", 201, nil, nil)
	if r.runs != 3 || r.db.Rows() != 1 {
		t.Fatalf("without a key every call runs: runs=%d rows=%d", r.runs, r.db.Rows())
	}
}

// Another body under the key is 409 and the action does not run; the same key
// on another resource is another answer.
func TestOnce_ConflictAndScope(t *testing.T) {
	r := newOnceRig()
	r.call(0, "/api/v2/xs", `{"a":1}`, "k", 201, nil, nil)
	if rec := r.call(1, "/api/v2/xs", `{"a":2}`, "k", 201, nil, nil); r.runs != 1 || rec.Code != 409 {
		t.Fatalf("another body: runs=%d %d", r.runs, rec.Code)
	}
	if rec := r.call(1, "/api/v2/ys", `{"a":2}`, "k", 201, nil, nil); r.runs != 2 || rec.Code != 201 || r.db.Rows() != 2 {
		t.Fatalf("another resource: runs=%d %d rows=%d", r.runs, rec.Code, r.db.Rows())
	}
}

// A failed action takes its claim with it: nothing is stored and the retry
// runs again — on this instance and on the other — whatever the failure.
func TestOnce_FailureIsNotStored(t *testing.T) {
	r := newOnceRig()
	for i, fail := range []error{problem.New(500, "internal", "Internal error", "deadlock"), problem.New(400, "validation", "Bad request", "no")} {
		k, rows := "k"+strconv.Itoa(i), r.db.Rows()
		if rec := r.call(0, "/api/v2/xs", `{"b":1}`, k, 201, fail, nil); rec.Code != fail.(*problem.Problem).Status || r.db.Rows() != rows {
			t.Fatalf("failure: %d rows %d→%d", rec.Code, rows, r.db.Rows())
		}
		before := r.runs
		if rec := r.call(1, "/api/v2/xs", `{"b":1}`, k, 201, nil, nil); r.runs != before+1 || rec.Code != 201 || rec.Header().Get("Idempotency-Replayed") != "" {
			t.Fatalf("the retry after a failure: runs %d→%d %d %v", before, r.runs, rec.Code, rec.Header())
		}
	}
}

// A request that meets the key while the first one is still in flight does
// not run its action: 409, and the first one still commits its answer.
func TestOnce_InFlightKeyIs409(t *testing.T) {
	r := newOnceRig()
	var inner *httptest.ResponseRecorder
	first := r.call(0, "/api/v2/xs", `{"a":1}`, "k", 201, nil, func() {
		inner = r.call(1, "/api/v2/xs", `{"a":1}`, "k", 201, nil, nil)
	})
	if inner.Code != 409 || r.runs != 1 || first.Code != 201 || r.db.Rows() != 1 {
		t.Fatalf("in flight: inner %d, runs %d, first %d, rows %d", inner.Code, r.runs, first.Code, r.db.Rows())
	}
	if again := r.call(1, "/api/v2/xs", `{"a":1}`, "k", 201, nil, nil); again.Code != 201 || again.Header().Get("Idempotency-Replayed") != "true" || r.runs != 1 {
		t.Fatalf("after the first committed: %d %v runs %d", again.Code, again.Header(), r.runs)
	}
}

// A key the database would refuse is refused before it, as 400, and nothing runs.
func TestOnce_KeyTooLongIs400(t *testing.T) {
	r := newOnceRig()
	if rec := r.call(0, "/api/v2/xs", `{"a":1}`, strings.Repeat("k", rest.MaxIdempotencyKey+1), 201, nil, nil); rec.Code != 400 || r.runs != 0 {
		t.Fatalf("%d runs=%d", rec.Code, r.runs)
	}
	if rec := r.call(0, "/api/v2/xs", `{"a":1}`, strings.Repeat("k", rest.MaxIdempotencyKey), 201, nil, nil); rec.Code != 201 {
		t.Fatalf("the longest key: %d", rec.Code)
	}
}

// noStore is a Doer whose database has no store (before db-platform 1.2.52):
// the key is not honoured and the action runs as without it.
type noStore struct{ rest.Doer }

func (noStore) HasIdempotency() bool { return false }

func TestOnce_DatabaseWithoutStoreRunsTheAction(t *testing.T) {
	r := newOnceRig()
	r.inst[0] = noStore{r.inst[0]}
	r.call(0, "/api/v2/xs", `{"a":1}`, "k", 201, nil, nil)
	r.call(0, "/api/v2/xs", `{"a":1}`, "k", 201, nil, nil)
	if r.runs != 2 || r.db.Rows() != 0 {
		t.Fatalf("runs=%d rows=%d", r.runs, r.db.Rows())
	}
}

// RowsOf decides its arguments from the request before the database.
func TestRowsOf_ArgsErrorIsAnsweredWithoutDB(t *testing.T) {
	h := rest.RowsOf(noDB{t}, nil, "SELECT 1", func(*http.Request) ([]any, error) {
		return nil, problem.New(400, "validation", "Bad request", "no")
	})
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != 400 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// doerRun runs the read inside the handler with no transaction: the read of
// these tests is a canned row.
type doerRun struct{}

func (doerRun) Do(ctx context.Context, _ pgtx.Session, _ *pgtx.Request, fn func(context.Context, pgx.Tx) error) error {
	return fn(ctx, nil)
}

// RowFieldsFunc cuts the body to the fields and leaves the ETag, and the 304
// of If-None-Match, to the whole row: the tag is the version of the row — the
// If-Match of a PATCH is compared with the whole row too.
func TestRowFieldsFunc_CutsBodyNotTheTag(t *testing.T) {
	row := json.RawMessage(`{"id":"1","code":"RUB","name":"Ruble","lastupdate":"2026-10-27T10:00:00"}`)
	id := func(*http.Request) (pgtx.Args, error) { return pgtx.Args{"id": "1"}, nil }
	read := func(context.Context, pgx.Tx, pgtx.Args) (json.RawMessage, error) { return row, nil }
	fields := func(r *http.Request) ([]string, error) {
		if r.URL.RawQuery == "bad" {
			return nil, problem.New(400, "validation", "Bad request", "bad")
		}
		if r.URL.RawQuery == "" {
			return nil, nil
		}
		return []string{"code", "nope"}, nil
	}
	h := rest.RowFieldsFunc(doerRun{}, nil, id, read, fields)
	get := func(q string, hdr ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/x/1?"+q, nil)
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	rec := get("cut")
	if rec.Code != 200 || rec.Body.String() != `{"code":"RUB"}` {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if tag := rec.Header().Get("ETag"); tag != `W/"2026-10-27T10:00:00"` {
		t.Fatalf("the tag of the cut body %q is not the whole row's", tag)
	}
	if rec = get(""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"Ruble"`) {
		t.Fatalf("no fields is the whole row: %d %s", rec.Code, rec.Body)
	}
	if rec = get("cut", "If-None-Match", `W/"2026-10-27T10:00:00"`); rec.Code != 304 || rec.Body.Len() != 0 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec = get("bad"); rec.Code != 400 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// A bad fields is refused before the database.
func TestRowFieldsFunc_BadFieldsWithoutDB(t *testing.T) {
	h := rest.RowFieldsFunc(noDB{t}, nil,
		func(*http.Request) (pgtx.Args, error) { return pgtx.Args{}, nil }, nil,
		func(*http.Request) ([]string, error) {
			return nil, problem.New(400, "validation", "Bad request", "bad")
		})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x/1", nil))
	if rec.Code != 400 {
		t.Fatalf("%d", rec.Code)
	}
}

// colRow stands for the Row struct of an entity: the columns of its view.
type colRow struct {
	ID   string  `json:"id"`
	Code string  `json:"code"`
	Note *string `json:"note"`
	Skip string  `json:"-"`
	embedRow
	*ptrRow
}

type ptrRow struct {
	Extra string `json:"extra"`
}

type embedRow struct {
	LastUpdate string `json:"lastupdate"`
}

func TestColumnsOf_JSONNamesOfAStruct(t *testing.T) {
	got := rest.ColumnsOf(colRow{})
	if strings.Join(got, ",") != "id,code,note,lastupdate,extra" {
		t.Fatalf("%v", got)
	}
	if rest.ColumnsOf(nil) != nil || rest.ColumnsOf(42) != nil {
		t.Fatal("no struct, no columns")
	}
	if p := rest.ColumnsOf(&colRow{}); len(p) != 5 {
		t.Fatalf("a pointer reads as its struct: %v", p)
	}
}

// An unknown name is refused with the code v1 gives it
// (IncorrectValueInArray, array `fields`); known names and no columns pass.
func TestCheckFields_UnknownNameIs400WithTheCodeOfV1(t *testing.T) {
	cols := rest.ColumnsOf(colRow{})
	if err := rest.CheckFields([]string{"id", "code"}, cols); err != nil {
		t.Fatalf("known names: %v", err)
	}
	if err := rest.CheckFields(nil, cols); err != nil {
		t.Fatalf("no fields: %v", err)
	}
	if err := rest.CheckFields([]string{"zzz"}, nil); err != nil {
		t.Fatalf("a resource that names no columns is not checked: %v", err)
	}
	err := rest.CheckFields([]string{"id", "cod"}, cols)
	var p *problem.Problem
	if !errors.As(err, &p) || p.Status != 400 || p.Code == nil || *p.Code != "ERR-400-065" {
		t.Fatalf("%v", err)
	}
	if !strings.Contains(p.Detail, `"cod"`) || !strings.Contains(p.Detail, "fields") {
		t.Fatalf("the detail names the value and the array: %q", p.Detail)
	}
}

// The list of a resource with columns refuses an unknown field before the
// database; without columns the route is as before.
func TestList_UnknownFieldIs400WithoutDB(t *testing.T) {
	res := rest.Resource{Prefix: "/api/v2/xs", GetFn: "api.get_x", ListFn: "api.list_x", CountFn: "api.count_x",
		Columns: rest.ColumnsOf(colRow{})}
	rec := httptest.NewRecorder()
	res.List(noDB{t}, nil).ServeHTTP(rec, httptest.NewRequest("GET", "/api/v2/xs?fields=id,cod", nil))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), `"code":"ERR-400-065"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// A secret is hidden whatever the case of its key — the decoder reads "OLD" as
// "old" — and under every duplicate; what is not a secret is kept.
func TestRedact(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`{"old":"a","new":"b","x":1}`, `{"new":"***","old":"***","x":1}`},
		{`{"OLD":"a","New":"b"}`, `{"New":"***","OLD":"***"}`},
		{`{"old":"decoy","Old":"real"}`, `{"Old":"***","old":"***"}`},
		{`{"x":1}`, `{"x":1}`},
		{``, ``},
		{`["old"]`, ``},
	} {
		if got := string(rest.Redact([]byte(c.in), "old", "new")); got != c.want {
			t.Errorf("%s: %s, want %s", c.in, got, c.want)
		}
	}
}

// sized is a body of n bytes: an object and the padding a decoder ignores, so
// that a body cut at the limit would still decode.
func sized(n int) string {
	const obj = `{"name":"a"}`
	return obj + strings.Repeat(" ", n-len(obj))
}

func TestReadBody_OverTheLimitIs413(t *testing.T) {
	var into struct {
		Name string `json:"name"`
	}
	raw, err := rest.ReadBody(httptest.NewRequest("POST", "/", strings.NewReader(sized(rest.MaxBody))), &into)
	if err != nil || len(raw) != rest.MaxBody {
		t.Fatalf("at the limit: %d %v", len(raw), err)
	}
	body := strings.NewReader(sized(rest.MaxBody + 4096))
	_, err = rest.ReadBody(httptest.NewRequest("POST", "/", body), &into)
	var p *problem.Problem
	if !errors.As(err, &p) || p.Status != 413 || p.Detail != "body over 1 MiB" {
		t.Fatalf("over the limit: %v", err)
	}
	if body.Len() != 0 {
		t.Fatalf("%d bytes of the refused body left unread", body.Len())
	}
}
