//go:build integration

package admin

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func idemUser(name string) string {
	return `{"username":"` + name + `","password":"Go-test-1!","name":"Go test","email":"` + name + `@example.test"}`
}

func cleanupUser(t *testing.T, l interface {
	Call(method, path, body string, hdr ...string) *httptest.ResponseRecorder
}, rec *httptest.ResponseRecorder, prefix ...string) {
	p := "/api/v2/users/"
	if len(prefix) > 0 {
		p = prefix[0]
	}
	var u struct{ ID string }
	_ = json.Unmarshal(rec.Body.Bytes(), &u)
	if u.ID != "" {
		t.Cleanup(func() { l.Call("DELETE", p+u.ID, "") })
	}
}

// The store of the Idempotency-Key is the database's (gateway.idempotency,
// db-platform 1.2.52): the answer given by one instance of the service — one
// pool, one session — is replayed by another, and by one started after it,
// with the same Location and body and no second user.
func TestIntegration_Idempotency_ReplayedByAnotherInstance(t *testing.T) {
	a, b := live(t), live(t)
	name := fmt.Sprintf("go-idem-%d", time.Now().UnixNano())
	first := a.Call("POST", "/api/v2/users", idemUser(name), "Idempotency-Key", name)
	if first.Code != 201 || first.Header().Get("Idempotency-Replayed") != "" {
		t.Fatalf("first: %d %v %s", first.Code, first.Header(), first.Body)
	}
	cleanupUser(t, a, first)
	second := b.Call("POST", "/api/v2/users", idemUser(name), "Idempotency-Key", name)
	if second.Code != 201 || second.Header().Get("Idempotency-Replayed") != "true" || second.Body.String() != first.Body.String() ||
		second.Header().Get("Location") != first.Header().Get("Location") || second.Header().Get("ETag") != first.Header().Get("ETag") {
		t.Fatalf("replay on the other instance: %d %v %s / first %v %s", second.Code, second.Header(), second.Body, first.Header(), first.Body)
	}
	// "after a restart": an instance that did not exist when the key was used
	c := live(t)
	if third := c.Call("POST", "/api/v2/users", idemUser(name), "Idempotency-Key", name); third.Code != 201 || third.Header().Get("Idempotency-Replayed") != "true" || third.Body.String() != first.Body.String() {
		t.Fatalf("replay after a restart: %d %v %s", third.Code, third.Header(), third.Body)
	}
	// another body under the key is a conflict, not a second user
	if other := b.Call("POST", "/api/v2/users", idemUser(name+"x"), "Idempotency-Key", name); other.Code != 409 {
		t.Fatalf("another body: %d %s", other.Code, other.Body)
	}
	// another resource is another answer: the scope is the path
	if grp := b.Call("POST", "/api/v2/groups", `{"username":"`+name+`","name":"Go test"}`, "Idempotency-Key", name); grp.Header().Get("Idempotency-Replayed") != "" {
		t.Fatalf("the key crossed to another resource: %d %v", grp.Code, grp.Header())
	} else if grp.Code == 201 {
		cleanupUser(t, b, grp, "/api/v2/groups/")
	}
}

// Requests that carry one key at the same moment, through two instances,
// make one object: the others wait on the unique index and read the answer.
func TestIntegration_Idempotency_ConcurrentRequestsMakeOneObject(t *testing.T) {
	ls := []interface {
		Call(method, path, body string, hdr ...string) *httptest.ResponseRecorder
	}{live(t), live(t)}
	name := fmt.Sprintf("go-idem-c-%d", time.Now().UnixNano())
	const n = 8
	recs := make([]*httptest.ResponseRecorder, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range recs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			recs[i] = ls[i%2].Call("POST", "/api/v2/users", idemUser(name), "Idempotency-Key", name)
		}(i)
	}
	close(start)
	wg.Wait()
	fresh := 0
	for i, rec := range recs {
		if rec.Code != 201 {
			t.Fatalf("request %d: %d %s — a waiter must read the answer, not fail", i, rec.Code, rec.Body)
		}
		if rec.Header().Get("Idempotency-Replayed") == "" {
			fresh++
			cleanupUser(t, ls[0], rec)
		}
		if rec.Header().Get("Location") != recs[0].Header().Get("Location") || rec.Body.String() != recs[0].Body.String() {
			t.Fatalf("request %d made another object: %v / %v", i, rec.Header().Get("Location"), recs[0].Header().Get("Location"))
		}
	}
	if fresh != 1 {
		t.Fatalf("%d requests ran the action, want 1", fresh)
	}
}

// A refused request takes its claim with it: nothing is stored under the
// key, so the retry — even with another body — runs.
func TestIntegration_Idempotency_RefusalIsNotStored(t *testing.T) {
	l := live(t)
	name := fmt.Sprintf("go-idem-r-%d", time.Now().UnixNano())
	ok := l.Call("POST", "/api/v2/users", idemUser(name))
	if ok.Code != 201 {
		t.Fatalf("setup: %d %s", ok.Code, ok.Body)
	}
	cleanupUser(t, l, ok)
	key := name + "-k"
	refused := l.Call("POST", "/api/v2/users", idemUser(name), "Idempotency-Key", key) // the user exists
	if refused.Code < 400 || refused.Header().Get("Idempotency-Replayed") != "" {
		t.Fatalf("a duplicate must be refused: %d %s", refused.Code, refused.Body)
	}
	again := l.Call("POST", "/api/v2/users", idemUser(name), "Idempotency-Key", key)
	if again.Code != refused.Code || again.Header().Get("Idempotency-Replayed") != "" {
		t.Fatalf("the refusal was stored: %d %v", again.Code, again.Header())
	}
	fixed := l.Call("POST", "/api/v2/users", idemUser(name+"2"), "Idempotency-Key", key)
	if fixed.Code != 201 || fixed.Header().Get("Idempotency-Replayed") != "" {
		t.Fatalf("the key is free after a refusal: %d %v %s", fixed.Code, fixed.Header(), fixed.Body)
	}
	cleanupUser(t, l, fixed)
}
