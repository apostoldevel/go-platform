package report

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/apostoldevel/go-platform/lib/pgtx/pgtxtest"
	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/apostoldevel/go-platform/lib/rest"
	"github.com/jackc/pgx/v5"
)

type noDB struct{ t *testing.T }

func (n noDB) Do(context.Context, pgtx.Session, *pgtx.Request, func(context.Context, pgx.Tx) error) error {
	n.t.Fatal("database reached")
	return nil
}

const id = "8a1b0c2d-3e4f-4a5b-8c6d-7e8f9a0b1c2d"

func TestModule_NameAndRoutes(t *testing.T) {
	m := New(Config{Doer: noDB{t}})
	if m.Name() != "report" || strings.Join(m.Prefixes(), " ") != "/api/v2/reports" {
		t.Fatalf("%s %v", m.Name(), m.Prefixes())
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	for _, w := range []string{
		"GET /api/v2/reports/tree", "GET /api/v2/reports",
		"POST /api/v2/reports/{id}/actions/build-form", "POST /api/v2/reports/{id}/actions/build",
		"GET /api/v2/reports/ready", "GET /api/v2/reports/ready/{id}",
	} {
		method, pattern, _ := strings.Cut(w, " ")
		r, _ := http.NewRequest(method, "http://x"+strings.ReplaceAll(pattern, "{id}", id), nil)
		if _, got := mux.Handler(r); got != w {
			t.Fatalf("%s → %q", w, got)
		}
	}
	// nothing else is mounted under the prefix: no write of a definition or a run
	for _, w := range []string{"POST /api/v2/reports", "PATCH /api/v2/reports/ready/" + id, "DELETE /api/v2/reports/ready/" + id, "GET /api/v2/reports/" + id} {
		method, path, _ := strings.Cut(w, " ")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != 404 && rec.Code != 405 {
			t.Fatalf("%s: %d", w, rec.Code)
		}
	}
}

// Every refusal of the request's shape comes before the database: noDB fails
// the test if it is reached.
func TestRequest_RefusedBeforeTheDatabase(t *testing.T) {
	mux := http.NewServeMux()
	New(Config{Doer: noDB{t}}).Routes(mux)
	for name, c := range map[string]struct{ method, path, body string }{
		"tree: a query parameter":    {"GET", "/api/v2/reports/tree?filter[code]=x", ""},
		"list: a query parameter":    {"GET", "/api/v2/reports?page[limit]=1", ""},
		"ready: not a uuid":          {"GET", "/api/v2/reports/ready/abc", ""},
		"ready list: unknown param":  {"GET", "/api/v2/reports/ready?status=1", ""},
		"build: not a uuid":          {"POST", "/api/v2/reports/abc/actions/build", `{"form":{}}`},
		"build: unknown key":         {"POST", "/api/v2/reports/" + id + "/actions/build", `{"id":"` + id + `","form":{}}`},
		"build: form not an object":  {"POST", "/api/v2/reports/" + id + "/actions/build", `{"form":[1]}`},
		"build: form a string":       {"POST", "/api/v2/reports/" + id + "/actions/build", `{"form":"{}"}`},
		"build: body not an object":  {"POST", "/api/v2/reports/" + id + "/actions/build", `[]`},
		"form: not a uuid":           {"POST", "/api/v2/reports/abc/actions/build-form", `{}`},
		"form: unknown key":          {"POST", "/api/v2/reports/" + id + "/actions/build-form", `{"form":{}}`},
		"form: params not an object": {"POST", "/api/v2/reports/" + id + "/actions/build-form", `{"params":7}`},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if rec.Code != 400 {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

// seenDoer keeps the request of the call and runs none of it.
type seenDoer struct{ req *pgtx.Request }

func (d *seenDoer) Do(_ context.Context, _ pgtx.Session, req *pgtx.Request, _ func(context.Context, pgx.Tx) error) error {
	d.req = req
	return problem.New(418, "test", "Test", "seen")
}

// build takes a filled form over the common 1 MiB whole, up to its own limit;
// build-form keeps the common one.
func TestBuild_BodyLimit(t *testing.T) {
	body := func(n int) string {
		const open, end = `{"form":{"text":"`, `"}}`
		return open + strings.Repeat("a", n-len(open)-len(end)) + end
	}
	post := func(action string, n int) (int, *pgtx.Request) {
		d := &seenDoer{}
		mux := http.NewServeMux()
		New(Config{Doer: d}).Routes(mux)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v2/reports/"+id+"/actions/"+action, strings.NewReader(body(n))))
		return rec.Code, d.req
	}
	for _, n := range []int{rest.MaxBody + 1, MaxBuildBody} {
		if code, req := post("build", n); code != 418 || req == nil || len(req.Payload) != n {
			t.Fatalf("build of %d: %d", n, code)
		}
	}
	for action, n := range map[string]int{"build": MaxBuildBody + 1, "build-form": rest.MaxBody + 1} {
		if code, req := post(action, n); code != 413 || req != nil {
			t.Fatalf("%s of %d: %d", action, n, code)
		}
	}
}

// A build with a large form and an Idempotency-Key: the answer the store keeps
// is under its limit, so the run is made once and replayed.
func TestBuild_LargeFormWithIdempotencyKey(t *testing.T) {
	text := strings.Repeat("a", 2<<20)
	row := `{"id":"` + id + `","form":{"text":"` + text + `"},"statecode":"progress"}`
	d := pgtxtest.NewIdemDB().Doer(func(string, map[string]any) (json.RawMessage, error) {
		return json.RawMessage(row), nil
	})
	mux := http.NewServeMux()
	New(Config{Doer: d}).Routes(mux)
	for _, replayed := range []string{"", "true"} {
		r := httptest.NewRequest("POST", "/api/v2/reports/"+id+"/actions/build", strings.NewReader(`{"form":{"text":"`+text+`"}}`))
		r.Header.Set("Idempotency-Key", "k1")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		if rec.Code != 201 || rec.Header().Get("Idempotency-Replayed") != replayed {
			t.Fatalf("%d %q %.200s", rec.Code, rec.Header().Get("Idempotency-Replayed"), rec.Body)
		}
		if want := `{"form":null,"id":"` + id + `","statecode":"progress"}`; rec.Body.String() != want {
			t.Fatalf("%.200s", rec.Body)
		}
		if loc := rec.Header().Get("Location"); loc != "/api/v2/reports/ready/"+id {
			t.Fatalf("Location %q", loc)
		}
	}
	if d.Calls() != 1 {
		t.Fatalf("the run was built %d times", d.Calls())
	}
}
