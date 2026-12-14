package registry

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/apostoldevel/go-platform/lib/openapi"
)

// What the module describes is what it mounts, nothing more is mounted on the
// paths it describes, and the whole registry is the administrators'.
func TestOperations_AreMounted(t *testing.T) {
	m := New(Config{})
	mux := http.NewServeMux()
	m.Routes(mux)
	ops := m.(openapi.Documented).Operations()
	if len(ops) != 11 {
		t.Fatalf("described %d operations, want 11", len(ops))
	}
	if missing, undocumented := openapi.Gaps(mux, ops); len(missing)+len(undocumented) != 0 {
		t.Fatalf("missing %v, undocumented %v", missing, undocumented)
	}
	for _, o := range ops {
		if !o.Administrative {
			t.Errorf("%s is not marked administrative", o.Pattern())
		}
	}
	// the schemas build: no name is given to two shapes
	if _, err := openapi.Build(openapi.Info{Title: "t", Version: "1"}, ops); err != nil {
		t.Fatal(err)
	}
}

// The body PUT is described by names the keys the handler decodes.
func TestBody_NamesTheSameKeys(t *testing.T) {
	keys := func(v any) []string {
		var out []string
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			out = append(out, rt.Field(i).Tag.Get("json"))
		}
		return out
	}
	if a, b := keys(valueBody{}), keys(Input{}); !reflect.DeepEqual(a, b) {
		t.Fatalf("body %v, input %v", a, b)
	}
}
