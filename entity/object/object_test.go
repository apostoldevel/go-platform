package object

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/jackc/pgx/v5"
)

type noDB struct{ t *testing.T }

func (n noDB) Do(context.Context, pgtx.Session, *pgtx.Request, func(context.Context, pgx.Tx) error) error {
	n.t.Fatal("database reached")
	return nil
}

const id = "7f3a0000-0000-4000-8000-000000000001"

func TestModule_NameAndRoutes(t *testing.T) {
	m := New(Config{Doer: noDB{t}})
	if m.Name() != "object" || strings.Join(m.Prefixes(), " ") != "/api/v2/objects /api/v2/search" {
		t.Fatalf("%s %v", m.Name(), m.Prefixes())
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	for _, w := range []string{"GET /api/v2/search", "GET /api/v2/objects", "GET /api/v2/objects/{id}", "GET /api/v2/objects/{id}/methods", "POST /api/v2/objects/{id}/actions/{action}", "POST /api/v2/objects/{id}/methods/{method}",
		"GET /api/v2/objects/{id}/access", "PUT /api/v2/objects/{id}/access", "GET /api/v2/objects/{id}/access/decode",
		"GET /api/v2/objects/{id}/files", "POST /api/v2/objects/{id}/files", "DELETE /api/v2/objects/{id}/files", "GET /api/v2/objects/{id}/files/{file}", "DELETE /api/v2/objects/{id}/files/{file}"} {
		method, pattern, _ := strings.Cut(w, " ")
		path := strings.NewReplacer("{id}", id, "{action}", "enable", "{method}", id, "{file}", id).Replace(pattern)
		r, _ := http.NewRequest(method, "http://x"+path, nil)
		if _, got := mux.Handler(r); got != w {
			t.Fatalf("%s → %q", w, got)
		}
	}
}

func TestParams_DecidedBeforeTheDatabase(t *testing.T) {
	mux := http.NewServeMux()
	New(Config{Doer: noDB{t}}).Routes(mux)
	for name, c := range map[string][3]string{
		"search: no q":        {"GET", "/api/v2/search", ""},
		"search: bad entity":  {"GET", "/api/v2/search?q=x&entities=Client", ""},
		"action: bad name":    {"POST", "/api/v2/objects/" + id + "/actions/Drop%20It", ""},
		"action: bad body":    {"POST", "/api/v2/objects/" + id + "/actions/enable", "not json"},
		"method: not a uuid":  {"POST", "/api/v2/objects/" + id + "/methods/enable", ""},
		"methods: bad id":     {"GET", "/api/v2/objects/nope/methods", ""},
		"action: body a list": {"POST", "/api/v2/objects/" + id + "/actions/enable", "[1]"},
		"access: bad id":      {"GET", "/api/v2/objects/nope/access", ""},
		"decode: bad userid":  {"GET", "/api/v2/objects/" + id + "/access/decode?userid=me", ""},
		"grant: no mask":      {"PUT", "/api/v2/objects/" + id + "/access", `{"userid":"` + id + `"}`},
		"grant: no user":      {"PUT", "/api/v2/objects/" + id + "/access", `{"mask":6}`},
		"files: bad filter":   {"GET", "/api/v2/objects/" + id + "/files?filter[name][zz]=1", ""},
		"files: not an array": {"POST", "/api/v2/objects/" + id + "/files", `{"name":"a"}`},
		"files: empty array":  {"POST", "/api/v2/objects/" + id + "/files", `[]`},
		"files: unknown key":  {"POST", "/api/v2/objects/" + id + "/files", `[{"name":"a","owner":"x"}]`},
		"files: file id":      {"POST", "/api/v2/objects/" + id + "/files", `[{"name":"a","file":"` + id + `"}]`},
		"files: null element": {"POST", "/api/v2/objects/" + id + "/files", `[null]`},
		"files: no name":      {"POST", "/api/v2/objects/" + id + "/files", `[{"path":"/x/"}]`},
		"files: size < 0":     {"POST", "/api/v2/objects/" + id + "/files", `[{"name":"a","size":-1}]`},
		"files: size a word":  {"POST", "/api/v2/objects/" + id + "/files", `[{"name":"a","size":"big"}]`},
		"grant: mask 64":      {"PUT", "/api/v2/objects/" + id + "/access", `{"userid":"` + id + `","mask":64}`},
		"grant: class option": {"PUT", "/api/v2/objects/" + id + "/access", `{"userid":"` + id + `","mask":7,"recursive":true}`},
		"file: bad file id":   {"GET", "/api/v2/objects/" + id + "/files/nope", ""},
		"delete: bad file id": {"DELETE", "/api/v2/objects/" + id + "/files/nope", ""},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(c[0], c[1], strings.NewReader(c[2])))
		if rec.Code != 400 {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

// scriptTx is a transaction that answers the calls of one run by script:
// the SQL text of a call is matched by its function name, the answer is the
// next entry of that function's script — rows as JSON, or an error.
type scriptTx struct {
	pgx.Tx
	script map[string][]scriptStep
	calls  []string
}

type scriptStep struct {
	row json.RawMessage // nil: no row
	err error
}

func (s *scriptTx) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	for fn, steps := range s.script {
		if strings.Contains(sql, fn+"(") {
			s.calls = append(s.calls, fn)
			if len(steps) == 0 {
				return nil, errors.New("script of " + fn + " is over")
			}
			step := steps[0]
			s.script[fn] = steps[1:]
			if step.err != nil {
				return nil, step.err
			}
			return &scriptRows{row: step.row}, nil
		}
	}
	return nil, errors.New("no script for: " + sql)
}

type scriptRows struct {
	pgx.Rows
	row  json.RawMessage
	done bool
}

func (r *scriptRows) Next() bool {
	if r.done || r.row == nil {
		return false
	}
	r.done = true
	return true
}
func (r *scriptRows) Scan(dest ...any) error { *(dest[0].(*[]byte)) = r.row; return nil }
func (r *scriptRows) Err() error             { return nil }
func (r *scriptRows) Close()                 {}

// scriptDoer runs the handler's function on the scripted transaction and
// keeps the request, whose Status the handler may have changed.
type scriptDoer struct {
	tx  *scriptTx
	req *pgtx.Request
}

func (d *scriptDoer) Do(ctx context.Context, _ pgtx.Session, req *pgtx.Request, fn func(context.Context, pgx.Tx) error) error {
	d.req = req
	return fn(ctx, d.tx)
}

func runOnce(t *testing.T, script map[string][]scriptStep, path string) (*httptest.ResponseRecorder, *scriptDoer) {
	t.Helper()
	d := &scriptDoer{tx: &scriptTx{script: script}}
	mux := http.NewServeMux()
	New(Config{Doer: d}).Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", path, nil))
	return rec, d
}

// An action or a method that succeeds and removes the object leaves nothing
// to read: the answer is 204 with no body, and the request is journalled as
// 204. The row that is still there is the 200 with its ETag as before; a
// failure of the run, or of the read after it, is never turned into 204; an
// object that was not visible before the run is 404 and the run never starts.
func TestRun_RemovedObjectIs204_OthersAsBefore(t *testing.T) {
	row := json.RawMessage(`{"id":"` + id + `","udate":"2026-12-02T10:00:00"}`)
	for _, path := range []string{"/api/v2/objects/" + id + "/actions/drop", "/api/v2/objects/" + id + "/methods/" + id} {
		fn := "execute_object_action"
		if strings.Contains(path, "/methods/") {
			fn = "execute_method"
		}
		rec, d := runOnce(t, map[string][]scriptStep{"get_object": {{row: row}, {}}, fn: {{row: json.RawMessage(`{}`)}}}, path)
		if rec.Code != 204 || rec.Body.Len() != 0 || d.req.Status != 204 {
			t.Fatalf("%s removed: %d %q journalled %d", path, rec.Code, rec.Body, d.req.Status)
		}
		rec, d = runOnce(t, map[string][]scriptStep{"get_object": {{row: row}, {row: row}}, fn: {{row: json.RawMessage(`{}`)}}}, path)
		if rec.Code != 200 || rec.Header().Get("ETag") != `W/"2026-12-02T10:00:00"` || d.req.Status != 200 || !strings.Contains(rec.Body.String(), id) {
			t.Fatalf("%s kept: %d %q journalled %d", path, rec.Code, rec.Body, d.req.Status)
		}
		rec, _ = runOnce(t, map[string][]scriptStep{"get_object": {{row: row}, {err: errors.New("lost connection")}}, fn: {{row: json.RawMessage(`{}`)}}}, path)
		if rec.Code != 500 {
			t.Fatalf("%s: a failed re-read is not a removal: %d %s", path, rec.Code, rec.Body)
		}
		rec, d = runOnce(t, map[string][]scriptStep{"get_object": {{}}, fn: {}}, path)
		if rec.Code != 404 || slices.Contains(d.tx.calls, fn) {
			t.Fatalf("%s: an invisible object: %d, calls %v", path, rec.Code, d.tx.calls)
		}
	}
}

// A fields name the view api.object has not is refused before the database,
// on the list of objects and of files; one it has is not.
func TestFields_UnknownNameOfTheViewIsRefusedBeforeTheDatabase(t *testing.T) {
	mux := http.NewServeMux()
	New(Config{Doer: noDB{t}}).Routes(mux)
	for _, path := range []string{"/api/v2/objects?fields=id,labl", "/api/v2/objects/" + id + "/files?fields=nme"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "ERR-400-065") {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	for _, c := range []string{"id", "label", "entitycode"} {
		if !slices.Contains(objects.Columns, c) {
			t.Fatalf("the view's column %q is not among %v", c, objects.Columns)
		}
	}
}
