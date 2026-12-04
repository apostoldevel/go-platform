//go:build integration

package verification

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/internal/resttest"
	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/jackc/pgx/v5"
)

func live(t *testing.T) *resttest.Live {
	return resttest.Start(t, "go-verification-test", func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
}

// A code is issued, read back by id and in the list with parity. Confirming it
// is not the caller's: the route is for a service session, and the session of
// a person under a public client is refused (see
// TestIntegration_ConfirmByAServiceSession).
func TestIntegration_CodeLifecycle(t *testing.T) {
	l := live(t)
	var flags struct {
		Email bool `json:"email_verified"`
		Phone bool `json:"phone_verified"`
	}
	_ = json.Unmarshal(l.Row(t, "current_user", nil), &flags)
	channel := "email"
	if !flags.Email && flags.Phone {
		channel = "phone"
	}
	rec := l.Call("POST", "/api/v2/verification/codes", `{"type":"`+channel+`"}`, "Idempotency-Key", "go-verification-"+channel)
	if rec.Code != 201 {
		t.Fatalf("issue: %d %s", rec.Code, rec.Body)
	}
	var issued struct {
		ID   string  `json:"id"`
		Type string  `json:"type"`
		Code string  `json:"code"`
		Used *string `json:"used"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &issued)
	if issued.Type != channel || issued.Code == "" || issued.Used != nil || rec.Header().Get("Location") != "/api/v2/verification/codes/"+issued.ID {
		t.Fatalf("issued: %s %v", rec.Body, rec.Header())
	}
	if again := l.Call("POST", "/api/v2/verification/codes", `{"type":"`+channel+`"}`, "Idempotency-Key", "go-verification-"+channel); again.Header().Get("Idempotency-Replayed") != "true" || !strings.Contains(again.Body.String(), issued.ID) {
		t.Fatalf("replay: %d %v", again.Code, again.Header())
	}
	rec = l.Call("GET", "/api/v2/verification/codes/"+issued.ID, "")
	if rec.Code != 200 || !resttest.SameJSON(rec.Body.Bytes(), l.Row(t, "get_verification_code", pgtx.Args{"id": issued.ID})) {
		t.Fatalf("get parity: %d %s", rec.Code, rec.Body)
	}
	p := resttest.ListOf(t, l.Call("GET", "/api/v2/verification/codes?filter[code]="+issued.Code, ""), "my codes")
	if p.Total != 1 || p.Items[0]["id"] != issued.ID {
		t.Fatalf("list: %+v", p)
	}
	if rec = l.Call("POST", "/api/v2/verification/codes/confirm", `{"code":"`+issued.Code+`"}`); rec.Code != 403 {
		t.Fatalf("an administrator's session of a public client confirms nothing: %d %s", rec.Code, rec.Body)
	}
}

// The code of a letter is confirmed by a service session — the caller of the
// page the letter links to — without a sign-in of the person: 200, the address
// is verified, a spent or unknown code is 400, a person's session is refused.
func TestIntegration_ConfirmByAServiceSession(t *testing.T) {
	admin := live(t)
	uid, user, pw := admin.MakeUser(t, "confirm", "confirm@example.test")
	person := resttest.StartAs(t, "go-verification-person", user, pw, func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
	// the code of the letter: issued for the user by the administrator; the
	// row of another user's code is not in the administrator's view, so the
	// owner's connection (the one the service session is opened on) reads it
	dsn := os.Getenv("GO_TEST_SERVICE_DSN")
	if dsn == "" {
		t.Skip("GO_TEST_SERVICE_DSN not set")
	}
	_ = admin.Rows(t, "new_verification_code", pgtx.Args{"type": "M", "userid": uid})
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	var issued struct{ Code string }
	if err := conn.QueryRow(context.Background(), "SELECT code FROM db.verification_code WHERE userid = $1 AND type = 'M' AND used IS NULL ORDER BY validfromdate DESC LIMIT 1", uid).Scan(&issued.Code); err != nil {
		t.Fatalf("the code issued for the user: %v", err)
	}
	verified := func() bool {
		var u struct {
			Email bool `json:"email_verified"`
		}
		_ = json.Unmarshal(admin.Row(t, "get_user", pgtx.Args{"id": uid}), &u)
		return u.Email
	}
	if verified() {
		t.Fatal("the address was verified before the confirmation")
	}
	// the person's own session is refused by the route; nothing is spent
	rec := person.Call("POST", "/api/v2/verification/codes/confirm", `{"code":"`+issued.Code+`"}`)
	if rec.Code != 403 || verified() {
		t.Fatalf("a person confirming: %d %s", rec.Code, rec.Body)
	}
	svc := resttest.StartService(t, "go-verification-service", func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
	for name, body := range map[string]string{
		"a phone":        `{"type":"phone","code":"` + issued.Code + `"}`,
		"not a UUID":     `{"code":"123456"}`,
		"no code":        `{}`,
		"another source": `{"code":"` + issued.Code + `","userid":"` + uid + `"}`,
	} {
		if rec = svc.Call("POST", "/api/v2/verification/codes/confirm", body); rec.Code != 400 || verified() {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec = svc.Call("POST", "/api/v2/verification/codes/confirm", `{"code":"`+issued.Code+`"}`); rec.Code != 200 || rec.Body.String() != `{"confirmed":true}` || !verified() {
		t.Fatalf("confirm: %d %s verified=%v", rec.Code, rec.Body, verified())
	}
	if rec = svc.Call("POST", "/api/v2/verification/codes/confirm", `{"code":"`+issued.Code+`"}`); rec.Code != 400 || !strings.Contains(rec.Body.String(), "already been used") {
		t.Fatalf("a spent code: %d %s", rec.Code, rec.Body)
	}
	if rec = svc.Call("POST", "/api/v2/verification/codes/confirm", `{"code":"7f3a0000-0000-4000-8000-000000000003"}`); rec.Code != 400 || !strings.Contains(rec.Body.String(), "not found") {
		t.Fatalf("an unknown code: %d %s", rec.Code, rec.Body)
	}
}
