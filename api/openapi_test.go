package api

import (
	"net/http"
	"testing"

	"github.com/apostoldevel/go-platform/lib/openapi"
)

// What the module describes is what it mounts, nothing more is mounted on the
// paths it describes, and the whole journal is the administrators'.
func TestOperations_AreMounted(t *testing.T) {
	m := New(Config{})
	mux := http.NewServeMux()
	m.Routes(mux)
	ops := m.(openapi.Documented).Operations()
	if len(ops) != 2 {
		t.Fatalf("described %d operations, want 2", len(ops))
	}
	if missing, undocumented := openapi.Gaps(mux, ops); len(missing)+len(undocumented) != 0 {
		t.Fatalf("missing %v, undocumented %v", missing, undocumented)
	}
	for _, o := range ops {
		if !o.Administrative {
			t.Errorf("%s is not marked administrative", o.Pattern())
		}
	}
}
