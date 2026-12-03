package job

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/apostoldevel/go-platform/lib/pgtx/pgtxtest"
)

const jobID = "7f3a0000-0000-4000-8000-0000000000aa"

// Idempotency-Key replay is rest.Writable.Create's, wired like the rest of
// the form: the same body under the same key replays the stored answer
// through the other instance of the service, with no second add_job — the
// store is the database's (pgtxtest.IdemDB keeps its contract).
func TestIdempotencyKey_ReplaysStoredResponseOnAnotherInstance(t *testing.T) {
	db := pgtxtest.NewIdemDB()
	adds := 0
	next := func(fn string, _ map[string]any) (json.RawMessage, error) {
		if fn == "add_job" {
			adds++
			return json.RawMessage(`"` + jobID + `"`), nil
		}
		return json.RawMessage(`{"id":"` + jobID + `","code":"j1","udate":"2026-12-03T10:00:00"}`), nil
	}
	a, b := srv(t, New(Config{Doer: db.Doer(next)})), srv(t, New(Config{Doer: db.Doer(next)}))
	hdr := []string{"Idempotency-Key", "k1"}
	body := `{"code":"j1","scheduler":"7f3a0000-0000-4000-8000-000000000001","program":"7f3a0000-0000-4000-8000-000000000002"}`
	first := do(a, "POST", Prefix, body, hdr...)
	second := do(b, "POST", Prefix, body, hdr...)
	if first.Code != 201 || adds != 1 || db.Rows() != 1 {
		t.Fatalf("first %d %s, add_job ran %d times, %d rows — want 201, 1, 1", first.Code, first.Body, adds, db.Rows())
	}
	if first.Code != second.Code || !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) || first.Header().Get("Location") != second.Header().Get("Location") || second.Header().Get("ETag") != first.Header().Get("ETag") {
		t.Fatalf("replay differs: %d/%d %s/%s %v/%v", first.Code, second.Code, first.Body, second.Body, first.Header(), second.Header())
	}
	if second.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatal("replay must be marked")
	}
}

// A failure is not stored, whoever raised it: the next request with the same
// key runs again.
func TestIdempotencyKey_FailureIsNotStored(t *testing.T) {
	db := pgtxtest.NewIdemDB()
	adds := 0
	next := func(fn string, _ map[string]any) (json.RawMessage, error) {
		adds++
		return nil, errFakeCreated
	}
	h := srv(t, New(Config{Doer: db.Doer(next)}))
	hdr := []string{"Idempotency-Key", "k5"}
	body := `{"code":"j1","scheduler":"7f3a0000-0000-4000-8000-000000000001","program":"7f3a0000-0000-4000-8000-000000000002"}`
	first := do(h, "POST", Prefix, body, hdr...)
	second := do(h, "POST", Prefix, body, hdr...)
	if first.Code != 422 || second.Code != 422 || adds != 2 || db.Rows() != 0 {
		t.Fatalf("%d/%d adds=%d rows=%d — a failure must be retried, not replayed", first.Code, second.Code, adds, db.Rows())
	}
	if second.Header().Get("Idempotency-Replayed") != "" {
		t.Fatal("failure replayed")
	}
}
