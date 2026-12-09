package current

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

type noDB struct{ t *testing.T }

func (n noDB) Do(context.Context, pgtx.Session, *pgtx.Request, func(context.Context, pgx.Tx) error) error {
	n.t.Fatal("database reached")
	return nil
}

func TestModule_NameAndRoutes(t *testing.T) {
	m := New(Config{Doer: noDB{t}})
	if m.Name() != "current" || strings.Join(m.Prefixes(), " ") != "/api/v2/me" {
		t.Fatalf("%s %v", m.Name(), m.Prefixes())
	}
	mux := http.NewServeMux()
	m.Routes(mux)
	for _, w := range []string{"GET /api/v2/me", "PATCH /api/v2/me", "POST /api/v2/me/signout", "GET /api/v2/me/areas", "GET /api/v2/me/interfaces", "GET /api/v2/me/classes", "POST /api/v2/me/actions/change-password"} {
		method, pattern, _ := strings.Cut(w, " ")
		r, _ := http.NewRequest(method, "http://x"+pattern, nil)
		if _, got := mux.Handler(r); got != w {
			t.Fatalf("%s → %q", w, got)
		}
	}
}

func TestPatch_DecidesBeforeTheDatabase(t *testing.T) {
	mux := http.NewServeMux()
	New(Config{Doer: noDB{t}}).Routes(mux)
	for name, body := range map[string]string{
		"empty body":     ``,
		"nothing to set": `{}`,
		"unknown key":    `{"session":"x"}`,
		"empty area":     `{"area":""}`,
		"bad oper_date":  `{"oper_date":"yesterday"}`,
		"interface code": `{"interface":"default"}`,
		"null names":     `{"given_name":null,"picture":null}`,
		"name not text":  `{"given_name":1}`,
		"null scope":     `{"locale":"en","scope":null}`,
		"scope+oper":     `{"oper_date":"2026-01-02T03:04:05Z","scope":"session"}`,
		"bad scope":      `{"locale":"en","scope":"all"}`,
		"scope alone":    `{"scope":"profile"}`,
		"scope+names":    `{"given_name":"x","scope":"both"}`,
		"oper_date+prof": `{"oper_date":"2026-01-02T03:04:05Z","locale":"en","scope":"profile"}`,
		"foreign user":   `{"userid":"7f3a0000-0000-4000-8000-000000000001","given_name":"x"}`,
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("PATCH", "/api/v2/me", strings.NewReader(body)))
		if rec.Code != 400 {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

// area/interface/locale take a uuid or a code: the function and its key are
// chosen from the shape of the value — by the parameter's name for locale
// (pLocale / pCode), by a function of its own for an area's code
// (set_session_area_by_code: daemon.call chooses a form by keys, and both
// set_session_area forms have one key); interface is a uuid.
func TestSessionCall_UUIDOrCode(t *testing.T) {
	const id = "7f3a0000-0000-4000-8000-000000000001"
	for _, c := range []struct {
		name, v string
		fn      string
		want    pgtx.Args
	}{
		{"locale", id, "set_session_locale", pgtx.Args{"locale": id}},
		{"locale", "ru", "set_session_locale", pgtx.Args{"code": "ru"}},
		{"area", id, "set_session_area", pgtx.Args{"area": id}},
		{"area", "default", "set_session_area_by_code", pgtx.Args{"code": "default"}},
		{"interface", id, "set_session_interface", pgtx.Args{"interface": id}},
	} {
		if fn, got := sessionCall(c.name, c.v); fn != c.fn || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %q: %s %#v, want %s %#v", c.name, c.v, fn, got, c.fn, c.want)
		}
	}
}

// rec runs the request transaction over a transaction that records every call
// and answers one row.
type rec struct {
	pgx.Tx
	sql  []string
	args [][]any
}

func (x *rec) Do(ctx context.Context, _ pgtx.Session, _ *pgtx.Request, fn func(context.Context, pgx.Tx) error) error {
	return fn(ctx, x)
}

func (x *rec) Query(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
	x.sql, x.args = append(x.sql, sql), append(x.args, args)
	return &oneRow{}, nil
}

type oneRow struct {
	pgx.Rows
	done bool
}

func (r *oneRow) Next() bool { first := !r.done; r.done = true; return first }
func (r *oneRow) Scan(dest ...any) error {
	*dest[0].(*[]byte) = []byte(`{}`)
	return nil
}
func (r *oneRow) Close()     {}
func (r *oneRow) Err() error { return nil }

// writes are the calls of one PATCH that are not the reads of the answer.
func writes(t *testing.T, body string) (calls []string, args [][]any) {
	t.Helper()
	d := &rec{}
	mux := http.NewServeMux()
	New(Config{Doer: d}).Routes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("PATCH", "/api/v2/me", strings.NewReader(body)))
	if w.Code != 200 {
		t.Fatalf("%s: %d %s", body, w.Code, w.Body)
	}
	for i, sql := range d.sql {
		if strings.Contains(sql, "api.set_") {
			calls, args = append(calls, sql), append(args, d.args[i])
		}
	}
	return calls, args
}

// The profile keys are one call of api.set_my_profile, which has no user
// parameter: only the keys given travel, so the others stay as they are, and
// an empty string is a value.
func TestPatch_OwnProfile(t *testing.T) {
	const call = "SELECT to_json(t) FROM api.set_my_profile("
	for _, c := range []struct {
		body, sql string
		args      []any
	}{
		{`{"given_name":"Ann"}`, call + "pgivenname => $1) t", []any{"Ann"}},
		{`{"patronymic_name":""}`, call + "ppatronymicname => $1) t", []any{""}},
		{`{"family_name":"Lee","given_name":"Ann","patronymic_name":"M","picture":"p.png"}`,
			call + "pfamilyname => $1, pgivenname => $2, ppatronymicname => $3, ppicture => $4) t", []any{"Lee", "Ann", "M", "p.png"}},
		{`{"family_name":"Lee","picture":null}`, call + "pfamilyname => $1) t", []any{"Lee"}},
	} {
		sql, args := writes(t, c.body)
		if !reflect.DeepEqual(sql, []string{c.sql}) || !reflect.DeepEqual(args, [][]any{c.args}) {
			t.Errorf("%s: %v %#v", c.body, sql, args)
		}
	}
}

// Session keys and profile keys go in the one transaction, the session first.
func TestPatch_SessionThenProfile(t *testing.T) {
	sql, _ := writes(t, `{"given_name":"Ann","locale":"ru"}`)
	if len(sql) != 2 || !strings.Contains(sql[0], "api.set_session_locale(") || !strings.Contains(sql[1], "api.set_my_profile(") {
		t.Fatalf("%v", sql)
	}
	if sql, _ := writes(t, `{"locale":"ru"}`); len(sql) != 1 {
		t.Fatalf("a session change alone writes no profile: %v", sql)
	}
}

// POST /me/signout decides its body before the database; the one call it
// makes inside the request is the sign-out, answered 204 with no body.
func TestSignout_BodyIsDecidedBeforeTheDatabase(t *testing.T) {
	mux := http.NewServeMux()
	New(Config{Doer: noDB{t}}).Routes(mux)
	for name, body := range map[string]string{
		"unknown key":   `{"session":"x"}`,
		"not a boolean": `{"close_all":"yes"}`,
		"not an object": `[true]`,
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v2/me/signout", strings.NewReader(body)))
		if rec.Code != 400 {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

type onlyDo struct{ ran *bool }

func (o onlyDo) Do(context.Context, pgtx.Session, *pgtx.Request, func(context.Context, pgx.Tx) error) error {
	*o.ran = true
	return nil
}

func TestSignout_Answers204WithoutABody(t *testing.T) {
	mux := http.NewServeMux()
	var ran bool
	New(Config{Doer: onlyDo{&ran}}).Routes(mux)
	for _, body := range []string{``, `{}`, `{"close_all":true}`, `{"close_all":null}`} {
		ran = false
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v2/me/signout", strings.NewReader(body)))
		if rec.Code != 204 || rec.Body.Len() != 0 || !ran {
			t.Fatalf("%q: %d %q ran=%v", body, rec.Code, rec.Body, ran)
		}
	}
}

// seen is a Doer that keeps the request the handler described and the calls it
// made, over the same recording transaction as rec.
type seen struct {
	rec
	req *pgtx.Request
}

func (x *seen) Do(ctx context.Context, _ pgtx.Session, req *pgtx.Request, fn func(context.Context, pgx.Tx) error) error {
	x.req = req
	return fn(ctx, &x.rec)
}

func serve(d Doer, method, path, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	New(Config{Doer: d}).Routes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

// The two lists and the class tree call functions that take no user: the
// caller's own areas and interfaces, and the class tree from a parent or from
// the roots.
func TestOwnLists_CallTheFunctionsWithoutAUser(t *testing.T) {
	const parent = "7f3a0000-0000-4000-8000-000000000001"
	for _, c := range []struct {
		path, sql string
		args      []any
	}{
		{"/api/v2/me/areas", "SELECT to_json(t) FROM api.my_member_area() t", nil},
		{"/api/v2/me/interfaces", "SELECT to_json(t) FROM api.my_member_interface() t", nil},
		{"/api/v2/me/classes", "SELECT to_json(t) FROM api.class(pparent => $1) t", []any{nil}},
		{"/api/v2/me/classes?parent=" + parent, "SELECT to_json(t) FROM api.class(pparent => $1) t", []any{parent}},
	} {
		d := &seen{}
		if w := serve(d, "GET", c.path, ""); w.Code != 200 {
			t.Fatalf("%s: %d %s", c.path, w.Code, w.Body)
		}
		if len(d.sql) != 1 || d.sql[0] != c.sql || !reflect.DeepEqual(d.args[0], c.args) && !(len(d.args[0]) == 0 && len(c.args) == 0) {
			t.Errorf("%s: %v %#v", c.path, d.sql, d.args)
		}
	}
	if w := serve(noDB{t}, "GET", "/api/v2/me/classes?parent=root", ""); w.Code != 400 {
		t.Fatalf("a parent that is not a UUID: %d %s", w.Code, w.Body)
	}
}

// POST /me/actions/change-password decides its body before the database, takes
// no user id, and answers 204.
func TestChangePassword_BodyIsDecidedBeforeTheDatabase(t *testing.T) {
	for name, body := range map[string]string{
		"no body":       ``,
		"no new":        `{"old":"a"}`,
		"no old":        `{"new":"b"}`,
		"empty new":     `{"old":"a","new":""}`,
		"null old":      `{"old":null,"new":"b"}`,
		"a user id":     `{"id":"7f3a0000-0000-4000-8000-000000000001","old":"a","new":"b"}`,
		"not an object": `["a","b"]`,
	} {
		if w := serve(noDB{t}, "POST", "/api/v2/me/actions/change-password", body); w.Code != 400 {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body)
		}
	}
}

func TestChangePassword_CallsOwnFunctionAndHidesTheBody(t *testing.T) {
	d := &seen{}
	w := serve(d, "POST", "/api/v2/me/actions/change-password", `{"old":"s3cret-old","new":"s3cret-new"}`)
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("%d %q", w.Code, w.Body)
	}
	if len(d.sql) != 1 || d.sql[0] != "SELECT to_json(t) FROM api.change_my_password(pnewpass => $1, poldpass => $2) t" || !reflect.DeepEqual(d.args[0], []any{"s3cret-new", "s3cret-old"}) {
		t.Fatalf("%v %v", d.sql, d.args)
	}
	if d.req.Status != 204 || strings.Contains(string(d.req.Payload), "s3cret") || !strings.Contains(string(d.req.Payload), `"old":"***"`) || !strings.Contains(string(d.req.Payload), `"new":"***"`) {
		t.Fatalf("journal body: %d %s", d.req.Status, d.req.Payload)
	}
}

// The journal hides the passwords whatever the case of their keys: the body
// decoder reads "OLD" as "old", so the redaction must too.
func TestChangePassword_HidesKeysInAnyCase(t *testing.T) {
	d := &seen{}
	if w := serve(d, "POST", "/api/v2/me/actions/change-password", `{"OLD":"s3cret-old","New":"s3cret-new"}`); w.Code != 204 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if strings.Contains(string(d.req.Payload), "s3cret") {
		t.Fatalf("journal body: %s", d.req.Payload)
	}
}

// With scope the three keys are one api.set_my_settings call, scope and the keys given only;
// without it the calls are the old api.set_session_<x>.
func TestPatch_Scope(t *testing.T) {
	const call = "SELECT to_json(t) FROM api.set_my_settings("
	for _, c := range []struct {
		body, sql string
		args      []any
	}{
		{`{"locale":"en","scope":"profile"}`, call + "plocale => $1, pscope => $2) t", []any{"en", "profile"}},
		{`{"area":"a","interface":"default","locale":"ru","scope":"both"}`,
			call + "parea => $1, pinterface => $2, plocale => $3, pscope => $4) t", []any{"a", "default", "ru", "both"}},
	} {
		sql, args := writes(t, c.body)
		if !reflect.DeepEqual(sql, []string{c.sql}) || !reflect.DeepEqual(args, [][]any{c.args}) {
			t.Errorf("%s: %v %#v", c.body, sql, args)
		}
	}
	sql, _ := writes(t, `{"locale":"en","scope":"session","oper_date":null,"given_name":"A"}`)
	if len(sql) != 3 || !strings.Contains(sql[0], "api.set_my_settings(") || !strings.Contains(sql[1], "set_session_oper_date") || !strings.Contains(sql[2], "set_my_profile") {
		t.Fatalf("%v", sql)
	}
	if sql, _ := writes(t, `{"interface":"default","scope":"profile"}`); len(sql) != 1 || !strings.Contains(sql[0], "api.set_my_settings(") {
		t.Fatalf("interface by code is allowed with scope: %v", sql)
	}
	if sql, _ := writes(t, `{"locale":"en","oper_date":"2026-01-02T03:04:05Z","scope":"both"}`); len(sql) != 2 {
		t.Fatalf("oper_date with both: %v", sql)
	}
	if sql, _ := writes(t, `{"locale":"en"}`); len(sql) != 1 || !strings.Contains(sql[0], "api.set_session_locale(") {
		t.Fatalf("no scope, as before: %v", sql)
	}
}
