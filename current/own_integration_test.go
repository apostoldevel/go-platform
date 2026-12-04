//go:build integration

package current

import (
	"encoding/json"
	"strings"
	"testing"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/internal/resttest"
	"github.com/apostoldevel/go-platform/lib/pgtx"
)

func liveAs(t *testing.T, user, password string) *resttest.Live {
	return resttest.StartAs(t, "go-me-own-test", user, password, func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
}

// An ordinary user — not an administrator — reads its own areas, interfaces
// and the class tree; each answer is the same rows the function gives the
// session, and no user id travels.
func TestIntegration_OwnListsOfAnOrdinaryUser(t *testing.T) {
	_, user, pw := live(t).MakeUser(t, "me-lists", "me-lists@example.test")
	l := liveAs(t, user, pw)
	for path, fn := range map[string]string{"/api/v2/me/areas": "my_member_area", "/api/v2/me/interfaces": "my_member_interface"} {
		rec := l.Call("GET", path, "")
		if rec.Code != 200 || !resttest.SameJSON(rec.Body.Bytes(), l.Rows(t, fn, nil)) {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	rec := l.Call("GET", "/api/v2/me/classes", "")
	var tree []struct {
		ID     string          `json:"id"`
		Parent *string         `json:"parent"`
		Code   string          `json:"code"`
		Access json.RawMessage `json:"access"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tree); err != nil || rec.Code != 200 || len(tree) < 2 {
		t.Fatalf("classes: %d %.200s", rec.Code, rec.Body)
	}
	if !resttest.SameJSON(rec.Body.Bytes(), l.Rows(t, "class", pgtx.Args{"parent": nil})) {
		t.Fatalf("classes parity")
	}
	if tree[0].Parent != nil || len(tree[0].Access) == 0 || string(tree[0].Access) == "null" {
		t.Fatalf("a root with the caller's rights is first: %+v", tree[0])
	}
	sub := l.Call("GET", "/api/v2/me/classes?parent="+tree[0].ID, "")
	var part []map[string]any
	if err := json.Unmarshal(sub.Body.Bytes(), &part); err != nil || sub.Code != 200 || len(part) == 0 || len(part) >= len(tree) {
		t.Fatalf("a subtree is part of the tree: %d of %d, %d", len(part), len(tree), sub.Code)
	}
	if rec := l.Call("GET", "/api/v2/me/classes?parent=root", ""); rec.Code != 400 {
		t.Fatalf("a parent that is not a UUID: %d %s", rec.Code, rec.Body)
	}
}

// The password is changed by the caller alone: a wrong old one is refused and
// changes nothing, the right one is 204, and from then on the new one signs in
// and the old one does not.
func TestIntegration_ChangeOwnPassword(t *testing.T) {
	_, user, pw := live(t).MakeUser(t, "me-pwd", "me-pwd@example.test")
	l := liveAs(t, user, pw)
	const next = "Next-Passw0rd-go"
	rec := l.Call("POST", "/api/v2/me/actions/change-password", `{"old":"not-the-password","new":"`+next+`"}`)
	if rec.Code != 400 || strings.Contains(rec.Body.String(), next) {
		t.Fatalf("a wrong old password: %d %s", rec.Code, rec.Body)
	}
	t.Logf("wrong old password: %d %s", rec.Code, rec.Body)
	rec = l.Call("POST", "/api/v2/me/actions/change-password", `{"old":"`+pw+`","new":""}`)
	if rec.Code != 400 {
		t.Fatalf("an empty new password: %d %s", rec.Code, rec.Body)
	}
	rec = l.Call("POST", "/api/v2/me/actions/change-password", `{"old":"`+pw+`","new":"`+next+`"}`)
	if rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("change: %d %s", rec.Code, rec.Body)
	}
	// the new password signs in; the session of the old one stays until it ends
	liveAs(t, user, next)
	if rec := l.Call("POST", "/api/v2/me/actions/change-password", `{"old":"`+pw+`","new":"Again-Passw0rd-go"}`); rec.Code < 400 {
		t.Fatalf("the old password no longer matches: %d %s", rec.Code, rec.Body)
	}
}
