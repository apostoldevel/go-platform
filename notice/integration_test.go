//go:build integration

package notice

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/internal/resttest"
	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/apostoldevel/go-platform/lib/pgtx/pgtxtest"
	"github.com/jackc/pgx/v5"
)

// The caller sees and marks its own notices only: one of another user is
// neither listed nor marked, by id or by mark-all. The other user is made for
// the run and reads its own notice in a session of its own; the rows stay: the
// base of a run is thrown away.
func TestIntegration_ListAndMarkOwnOnly(t *testing.T) {
	l := resttest.Start(t, "go-notice-test", func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("GO_TEST_ADMIN_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(ctx) })
	if _, err := conn.Exec(ctx, "SELECT kernel.sessionin($1, 'go-notice-test', '127.0.0.1')", l.Session.Code); err != nil {
		t.Fatalf("the administrator's session: %v", err)
	}

	var me struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(l.Row(t, "current_user", nil), &me); err != nil || me.ID == "" {
		t.Fatalf("current_user: %v", err)
	}
	run := fmt.Sprint(time.Now().UnixNano())
	login, password, category := "go-notice-"+run, "Go-notice-1!"+run, "go-notice-"+run
	var other string
	if err := conn.QueryRow(ctx, "SELECT api.add_user($1, $2, $1)", login, password).Scan(&other); err != nil {
		t.Fatalf("another user: %v", err)
	}
	seed := func(user string) (id string) {
		t.Helper()
		if err := conn.QueryRow(ctx, "SELECT api.add_notice($1::uuid, null, 'go-notice-test', $2)", user, category).Scan(&id); err != nil {
			t.Fatalf("seed: %v", err)
		}
		return id
	}
	first, second, theirs := seed(me.ID), seed(me.ID), seed(other)

	session, token, err := pgtxtest.Login(ctx, conn, os.Getenv("GO_TEST_AUDIENCE"), login, password, "go-notice-test")
	if err != nil {
		t.Fatal(err)
	}
	// status is a notice as its recipient reads it
	status := func(s pgtx.Session, id string) (out int) {
		t.Helper()
		req := &pgtx.Request{Method: "GET", Path: "/api/v2/notices", Status: 200}
		if err := l.Runner.Do(ctx, s, req, func(ctx context.Context, tx pgx.Tx) error {
			rows, err := pgtx.Call(ctx, tx, "list_notice", pgtx.Args{"filter": pgtx.JSON([]byte(`{"id":"` + id + `"}`))})
			if err != nil {
				return err
			}
			if len(rows) != 1 {
				return fmt.Errorf("%d rows of notice %s", len(rows), id)
			}
			var row struct {
				Status int `json:"status"`
			}
			err = json.Unmarshal(rows[0], &row)
			out = row.Status
			return err
		}); err != nil {
			t.Fatalf("status: %v", err)
		}
		return out
	}
	stranger := pgtx.Session{Code: session, Token: token, Agent: "go-notice-test", Host: "127.0.0.1"}

	p := resttest.ListOf(t, l.Call("GET", "/api/v2/notices?filter[category]="+category+"&page[limit]=10", ""), "notices")
	got := map[any]bool{}
	for _, n := range p.Items {
		got[n["id"]] = true
	}
	if p.Total != 2 || len(p.Items) != 2 || !got[first] || !got[second] {
		t.Fatalf("the list is not the caller's two notices: total %d %v", p.Total, p.Items)
	}
	// the row on the wire is the row the document describes: the same keys
	described := map[string]bool{}
	for rt, i := reflect.TypeOf(Row{}), 0; i < rt.NumField(); i++ {
		described[rt.Field(i).Tag.Get("json")] = true
	}
	wire := map[string]bool{}
	for k := range p.Items[0] {
		wire[k] = true
	}
	if !reflect.DeepEqual(described, wire) {
		t.Fatalf("columns of the row %v, described %v", wire, described)
	}

	mark := func(path, want string) {
		t.Helper()
		if rec := l.Call("POST", path, ""); rec.Code != 200 || rec.Body.String() != want {
			t.Fatalf("%s: %d %s, want %s", path, rec.Code, rec.Body, want)
		}
	}
	const no, yes = `{"marked":false}`, `{"marked":true}`
	mark("/api/v2/notices/"+theirs+"/actions/mark", no)
	if s := status(stranger, theirs); s != 0 {
		t.Fatalf("another user's notice changed: status %d", s)
	}
	mark("/api/v2/notices/"+first+"/actions/mark", yes)
	if a, b := status(l.Session, first), status(l.Session, second); a != 2 || b != 0 {
		t.Fatalf("one marked: %d %d", a, b)
	}
	mark("/api/v2/notices/"+first+"/actions/mark", no)
	mark("/api/v2/notices/actions/mark-all", yes)
	if a, b := status(l.Session, second), status(stranger, theirs); a != 2 || b != 0 {
		t.Fatalf("mark-all: own %d, another user's %d", a, b)
	}
}
