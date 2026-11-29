package notice

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/jackc/pgx/v5"
)

const id = "7f3a0000-0000-4000-8000-000000000001"

type noDB struct{ t *testing.T }

func (n noDB) Do(context.Context, pgtx.Session, *pgtx.Request, func(context.Context, pgx.Tx) error) error {
	n.t.Fatal("database reached")
	return nil
}

// rec runs the request transaction over a transaction that records every
// call and answers one value.
type rec struct {
	pgx.Tx
	answer string
	sql    []string
	args   [][]any
	req    *pgtx.Request
}

func (x *rec) Do(ctx context.Context, _ pgtx.Session, req *pgtx.Request, fn func(context.Context, pgx.Tx) error) error {
	x.req = req
	return fn(ctx, x)
}

func (x *rec) Query(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
	x.sql, x.args = append(x.sql, sql), append(x.args, args)
	return &oneRow{value: x.answer}, nil
}

type oneRow struct {
	pgx.Rows
	value string
	done  bool
}

func (r *oneRow) Next() bool { first := !r.done; r.done = true; return first }
func (r *oneRow) Scan(dest ...any) error {
	*dest[0].(*[]byte) = []byte(r.value)
	return nil
}
func (r *oneRow) Close()     {}
func (r *oneRow) Err() error { return nil }

func serve(d Doer, method, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	New(Config{Doer: d}).Routes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestModule_NameAndRoutes(t *testing.T) {
	m := New(Config{Doer: noDB{t}})
	if m.Name() != "notice" || strings.Join(m.Prefixes(), " ") != "/api/v2/notices" {
		t.Fatalf("%s %v", m.Name(), m.Prefixes())
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	for _, w := range []string{"GET /api/v2/notices", "POST /api/v2/notices/{id}/actions/mark", "POST /api/v2/notices/actions/mark-all"} {
		method, pattern, _ := strings.Cut(w, " ")
		r, _ := http.NewRequest(method, "http://x"+strings.ReplaceAll(pattern, "{id}", id), nil)
		if _, got := mux.Handler(r); got != w {
			t.Fatalf("%s → %q", w, got)
		}
	}
}

// A mark takes no body: a key in it — an id sent to mark-all, as v1 takes it —
// must not be ignored, or every notice would become read.
func TestMark_RefusesABody(t *testing.T) {
	for _, path := range []string{"/api/v2/notices/actions/mark-all", "/api/v2/notices/" + id + "/actions/mark"} {
		for body, status := range map[string]int{`{"id":"` + id + `"}`: 400, `[1]`: 400, `x`: 400, `{}`: 200, ``: 200} {
			var d Doer = noDB{t}
			if status == 200 {
				d = &rec{answer: "true"}
			}
			mux := http.NewServeMux()
			New(Config{Doer: d}).Routes(mux)
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
			if w.Code != status {
				t.Errorf("%s %q: %d %s", path, body, w.Code, w.Body)
			}
		}
	}
}

func TestDecidedBeforeTheDatabase(t *testing.T) {
	for name, c := range map[string]struct {
		method, path string
		status       int
	}{
		"mark: bad id":     {"POST", "/api/v2/notices/nope/actions/mark", 400},
		"list: bad limit":  {"GET", "/api/v2/notices?page[limit]=x", 400},
		"list: bad filter": {"GET", "/api/v2/notices?filter[text][nope]=1", 400},
		"no other action":  {"POST", "/api/v2/notices/" + id + "/actions/delete", 404},
	} {
		if w := serve(noDB{t}, c.method, c.path); w.Code != c.status {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
}

// One notice is api.mark_notice(id); all of them is the same function with an
// explicit NULL — it has no default, so the key must be there.
func TestMark_CallsAndAnswers(t *testing.T) {
	const call = "SELECT to_json(t) FROM api.mark_notice(pid => $1) t"
	for _, c := range []struct {
		name, path, answer, body string
		arg                      any
	}{
		{"one, marked", "/api/v2/notices/" + id + "/actions/mark", "true", `{"marked":true}`, id},
		{"one, nothing to mark", "/api/v2/notices/" + id + "/actions/mark", "false", `{"marked":false}`, id},
		{"all", "/api/v2/notices/actions/mark-all", "true", `{"marked":true}`, nil},
	} {
		d := &rec{answer: c.answer}
		w := serve(d, "POST", c.path)
		if w.Code != 200 || w.Body.String() != c.body {
			t.Fatalf("%s: %d %s", c.name, w.Code, w.Body)
		}
		if !reflect.DeepEqual(d.sql, []string{call}) || !reflect.DeepEqual(d.args, [][]any{{c.arg}}) {
			t.Fatalf("%s: %v %#v", c.name, d.sql, d.args)
		}
		if d.req.Method != "POST" || d.req.Path != c.path || d.req.Status != 200 {
			t.Fatalf("%s: journal %+v", c.name, d.req)
		}
	}
}

// The list is the pair every list is: api.count_notice for total, then
// api.list_notice for the page.
func TestList_CountsAndLists(t *testing.T) {
	d := &rec{answer: "1"}
	w := serve(d, "GET", "/api/v2/notices?page[limit]=2&page[offset]=1")
	if w.Code != 200 || w.Body.String() != `{"items":[1],"limit":2,"offset":1,"total":1}` {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if len(d.sql) != 2 || !strings.Contains(d.sql[0], "api.count_notice(") || !strings.Contains(d.sql[1], "api.list_notice(") {
		t.Fatalf("%v", d.sql)
	}
}
