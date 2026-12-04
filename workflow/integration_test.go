//go:build integration

package workflow

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/internal/resttest"
	"github.com/apostoldevel/go-platform/lib/pgtx"
)

func live(t *testing.T) *resttest.Live {
	return resttest.Start(t, "go-workflow-test", func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
}

// Reads of every catalogue with parity of one row each; the constructor's
// collections scoped to one class as the panel does it.
func TestIntegration_CataloguesAndClassScopedReads(t *testing.T) {
	l := live(t)
	for _, res := range []struct {
		path, getFn string
	}{{"entities", "api.get_entity"}, {"actions", "api.get_action"}, {"priorities", "api.get_priority"}, {"classes", "api.get_class"}, {"types", "api.get_type"}, {"states", "api.get_state"}, {"methods", "api.get_method"}, {"transitions", "api.get_transition"}, {"events", "api.get_event"}} {
		p := resttest.ListOf(t, l.Call("GET", "/api/v2/"+res.path+"?page[limit]=3", ""), res.path)
		id, _ := p.Items[0]["id"].(string)
		rec := l.Call("GET", "/api/v2/"+res.path+"/"+id, "")
		if rec.Code != 200 || !resttest.SameJSON(rec.Body.Bytes(), l.Row(t, res.getFn, pgtx.Args{"id": id})) {
			t.Fatalf("%s/%s parity: %d %s", res.path, id, rec.Code, rec.Body)
		}
		if rec.Header().Get("ETag") == "" {
			t.Fatalf("%s: no ETag", res.path)
		}
	}
	// a concrete class (one that has a type) and what the constructor shows for it
	aType := resttest.ListOf(t, l.Call("GET", "/api/v2/types?page[limit]=1", ""), "a type")
	class, _ := aType.Items[0]["class"].(string)
	for sub, sort := range map[string]string{"types": "code", "states": "sequence", "methods": "sequence", "events": "sequence"} {
		resttest.ListOf(t, l.Call("GET", "/api/v2/"+sub+"?filter[class]="+class+"&sort="+sort, ""), sub+" of the class")
	}
	// rights of the class: who holds what, and the caller's own bits decoded
	rec := l.Call("GET", "/api/v2/classes/"+class+"/access", "")
	if rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "[") || !resttest.SameJSON(rec.Body.Bytes(), l.Rows(t, "class_access", pgtx.Args{"id": class})) {
		t.Fatalf("class access: %d %s", rec.Code, rec.Body)
	}
	rec = l.Call("GET", "/api/v2/classes/"+class+"/access/decode", "")
	var bits map[string]bool
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &bits) != nil || len(bits) != 5 {
		t.Fatalf("class access decode: %d %s", rec.Code, rec.Body)
	}
	methods := resttest.ListOf(t, l.Call("GET", "/api/v2/methods?filter[class]="+class+"&page[limit]=1", ""), "one method")
	method, _ := methods.Items[0]["id"].(string)
	rec = l.Call("GET", "/api/v2/methods/"+method+"/access/decode", "")
	bits = nil
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &bits) != nil || len(bits) != 3 {
		t.Fatalf("method access decode: %d %s", rec.Code, rec.Body)
	}
	// state types: the module calls api.list_state_type (limit 0 — all of
	// them) and no longer reads the view api.state_type, so there is no
	// privilege on the view to probe; the reference is the same function
	rec = l.Call("GET", "/api/v2/state-types", "")
	if rec.Code != 200 || !resttest.SameJSON(rec.Body.Bytes(), l.Rows(t, "list_state_type", pgtx.Args{"limit": 0})) {
		t.Fatalf("state-types: %d %s", rec.Code, rec.Body)
	}
	stateTypes := resttest.ListOf(t, l.Call("GET", "/api/v2/states?page[limit]=1", ""), "a state")
	st, _ := stateTypes.Items[0]["type"].(string)
	if rec = l.Call("GET", "/api/v2/state-types/"+st, ""); rec.Code != 200 {
		t.Fatalf("state-types/{id}: %d %s", rec.Code, rec.Body)
	}
}

// A type of a class is the cheapest thing the constructor creates: create →
// parity → patch with ETag → delete → 404; leaves nothing behind.
func TestIntegration_TypeLifecycle(t *testing.T) {
	l := live(t)
	classes := resttest.ListOf(t, l.Call("GET", "/api/v2/classes?filter[code]=client", ""), "class client")
	class, _ := classes.Items[0]["id"].(string)
	code := fmt.Sprintf("go-test-%d.client", time.Now().UnixNano())

	rec := l.Call("POST", "/api/v2/types", `{"class":"`+class+`","code":"`+code+`","name":"Go test type"}`, "Idempotency-Key", code)
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id, _ := created["id"].(string)
	if id == "" || rec.Header().Get("Location") != "/api/v2/types/"+id {
		t.Fatalf("created: %s %v", rec.Body, rec.Header())
	}
	t.Cleanup(func() { l.Call("DELETE", "/api/v2/types/"+id, "") })
	if again := l.Call("POST", "/api/v2/types", `{"class":"`+class+`","code":"`+code+`","name":"Go test type"}`, "Idempotency-Key", code); again.Code != 201 || again.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("replay: %d %v", again.Code, again.Header())
	}
	rec = l.Call("GET", "/api/v2/types/"+id, "")
	if rec.Code != 200 || !resttest.SameJSON(rec.Body.Bytes(), l.Row(t, "get_type", pgtx.Args{"id": id})) {
		t.Fatalf("parity: %d %s", rec.Code, rec.Body)
	}
	if st := l.Call("PATCH", "/api/v2/types/"+id, `{"name":"Renamed"}`, "If-Match", `W/"stale"`); st.Code != 412 {
		t.Fatalf("412: %d %s", st.Code, st.Body)
	}
	rec = l.Call("PATCH", "/api/v2/types/"+id, `{"name":"Renamed"}`, "If-Match", rec.Header().Get("ETag"))
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if rec.Code != 200 || created["name"] != "Renamed" {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body)
	}
	if rec = l.Call("DELETE", "/api/v2/types/"+id, ""); rec.Code != 204 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if rec = l.Call("GET", "/api/v2/types/"+id, ""); rec.Code != 404 {
		t.Fatalf("after delete: %d %s", rec.Code, rec.Body)
	}
}

// The event types are read through api.list_event_type / count_event_type —
// the same rows in a page with the total — by an administrator; an ordinary
// user is refused by the route.
func TestIntegration_EventTypesAreAnAdministratorsList(t *testing.T) {
	admin := live(t)
	p := resttest.ListOf(t, admin.Call("GET", "/api/v2/event-types", ""), "event types")
	var want []map[string]any
	if err := json.Unmarshal(admin.Rows(t, "list_event_type", pgtx.Args{"limit": 1000}), &want); err != nil || int(p.Total) != len(want) || len(p.Items) != len(want) {
		t.Fatalf("list parity: total %d, items %d, function %d (%v)", p.Total, len(p.Items), len(want), err)
	}
	id, _ := p.Items[0]["id"].(string)
	if rec := admin.Call("GET", "/api/v2/event-types/"+id, ""); rec.Code != 200 {
		t.Fatalf("get: %d %s", rec.Code, rec.Body)
	}
	_, user, pw := admin.MakeUser(t, "event-types", "event-types@example.test")
	l := resttest.StartAs(t, "go-workflow-own-test", user, pw, func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
	for _, path := range []string{"/api/v2/event-types", "/api/v2/event-types/" + id} {
		if rec := l.Call("GET", path, ""); rec.Code != 403 {
			t.Fatalf("%s as an ordinary user: %d %s", path, rec.Code, rec.Body)
		}
	}
}
