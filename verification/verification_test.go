package verification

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

func TestModule_NameAndRoutes(t *testing.T) {
	m := New(Config{Doer: noDB{t}})
	if m.Name() != "verification" || strings.Join(m.Prefixes(), " ") != "/api/v2/verification" {
		t.Fatalf("%s %v", m.Name(), m.Prefixes())
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	for _, w := range []string{"GET /api/v2/verification/codes", "GET /api/v2/verification/codes/{id}", "POST /api/v2/verification/codes", "POST /api/v2/verification/codes/confirm"} {
		method, pattern, _ := strings.Cut(w, " ")
		r, _ := http.NewRequest(method, "http://x"+strings.ReplaceAll(pattern, "{id}", "7f3a0000-0000-4000-8000-000000000001"), nil)
		if _, got := mux.Handler(r); got != w {
			t.Fatalf("%s → %q", w, got)
		}
	}
}

const code = "7f3a0000-0000-4000-8000-000000000002"

func TestBodies_DecidedBeforeTheDatabase(t *testing.T) {
	mux := http.NewServeMux()
	New(Config{Doer: noDB{t}}).Routes(mux)
	for name, c := range map[string][2]string{
		"new: no type":         {"/api/v2/verification/codes", `{}`},
		"new: bad type":        {"/api/v2/verification/codes", `{"type":"fax"}`},
		"new: empty code":      {"/api/v2/verification/codes", `{"type":"email","code":""}`},
		"confirm: no body":     {"/api/v2/verification/codes/confirm", ``},
		"confirm: no code":     {"/api/v2/verification/codes/confirm", `{"type":"email"}`},
		"confirm: empty code":  {"/api/v2/verification/codes/confirm", `{"code":""}`},
		"confirm: not a uuid":  {"/api/v2/verification/codes/confirm", `{"code":"123456"}`},
		"confirm: phone":       {"/api/v2/verification/codes/confirm", `{"type":"phone","code":"` + code + `"}`},
		"confirm: bad type":    {"/api/v2/verification/codes/confirm", `{"type":"M","code":"` + code + `"}`},
		"confirm: unknown key": {"/api/v2/verification/codes/confirm", `{"code":"` + code + `","user":"u"}`},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", c[0], strings.NewReader(c[1])))
		if rec.Code != 400 {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

func TestKindOf_EmailIsM_PhoneIsP(t *testing.T) {
	if k, ok := kindOf("email"); !ok || k != "M" {
		t.Fatal(k, ok)
	}
	if k, ok := kindOf("phone"); !ok || k != "P" {
		t.Fatal(k, ok)
	}
	if _, ok := kindOf("M"); ok {
		t.Fatal("the database letter is not the wire word")
	}
}

// seen is a Doer that keeps the request the handler described and the SQL it
// ran, over a transaction that answers one row.
type seen struct {
	pgx.Tx
	req  *pgtx.Request
	sql  []string
	args [][]any
	row  string
}

func (x *seen) Do(ctx context.Context, _ pgtx.Session, req *pgtx.Request, fn func(context.Context, pgx.Tx) error) error {
	x.req = req
	return fn(ctx, x)
}

func (x *seen) Query(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
	x.sql, x.args = append(x.sql, sql), append(x.args, args)
	return &oneRow{row: x.row}, nil
}

type oneRow struct {
	pgx.Rows
	row  string
	done bool
}

func (r *oneRow) Next() bool { first := !r.done; r.done = true; return first }
func (r *oneRow) Scan(dest ...any) error {
	*dest[0].(*[]byte) = []byte(r.row)
	return nil
}
func (r *oneRow) Close()     {}
func (r *oneRow) Err() error { return nil }

func post(d Doer, path, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	New(Config{Doer: d}).Routes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
	return w
}

// The confirmation calls the e-mail function with the code alone — the
// database tells a service session from a person — and keeps the code out of
// the journal; the older {type: "email"} form is still read.
func TestConfirm_CallsTheEmailFunctionAndHidesTheCode(t *testing.T) {
	for _, body := range []string{`{"code":"` + code + `"}`, `{"type":"email","code":"` + code + `"}`} {
		d := &seen{row: `{"result":true,"message":"Email address confirmed."}`}
		w := post(d, "/api/v2/verification/codes/confirm", body)
		if w.Code != 200 || w.Body.String() != `{"confirmed":true}` {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body)
		}
		if len(d.sql) != 1 || d.sql[0] != "SELECT to_json(t) FROM api.confirm_email_code(pcode => $1) t" || d.args[0][0] != code {
			t.Fatalf("%s: %v %v", body, d.sql, d.args)
		}
		if strings.Contains(string(d.req.Payload), code) || !strings.Contains(string(d.req.Payload), `"code":"***"`) {
			t.Fatalf("journal body: %s", d.req.Payload)
		}
	}
}

// A code the database does not accept is 400 with its reason, not a success.
func TestConfirm_RefusedCodeIs400WithTheReason(t *testing.T) {
	d := &seen{row: `{"result":false,"message":"The code has already been used."}`}
	w := post(d, "/api/v2/verification/codes/confirm", `{"code":"`+code+`"}`)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "already been used") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// An explicit code of a new code request is hidden in the journal too.
func TestCreate_HidesTheExplicitCode(t *testing.T) {
	d := &seen{row: `{"id":"` + code + `","type":"email","code":"x"}`}
	post(d, "/api/v2/verification/codes", `{"type":"email","code":"abc-secret"}`)
	if d.req == nil || strings.Contains(string(d.req.Payload), "abc-secret") || !strings.Contains(string(d.req.Payload), `"type":"email"`) {
		t.Fatalf("journal body: %v", d.req)
	}
}

// The journal hides the code whatever the case of its key.
func TestConfirm_HidesTheCodeInAnyCase(t *testing.T) {
	d := &seen{row: `{"result":true,"message":"ok"}`}
	if w := post(d, "/api/v2/verification/codes/confirm", `{"CODE":"`+code+`"}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if strings.Contains(string(d.req.Payload), code) {
		t.Fatalf("journal body: %s", d.req.Payload)
	}
}
