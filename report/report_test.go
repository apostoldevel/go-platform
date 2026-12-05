package report

import (
	"context"
	"net/http"
	"net/http/httptest"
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
