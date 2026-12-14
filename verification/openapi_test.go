package verification

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/apostoldevel/go-platform/lib/openapi"
)

// What the module describes is what it mounts, nothing more is mounted on the
// paths it describes, and every route is reserved: to administrators, and the
// confirmation to a service session.
func TestOperations_AreMounted(t *testing.T) {
	m := New(Config{})
	mux := http.NewServeMux()
	m.Routes(mux)
	ops := m.(openapi.Documented).Operations()
	if len(ops) != 4 {
		t.Fatalf("described %d operations, want 4", len(ops))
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

// The bodies the two POSTs are described by name the keys the handler decodes.
func TestBodies_NameTheSameKeys(t *testing.T) {
	keys := func(v any) []string {
		var out []string
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			out = append(out, rt.Field(i).Tag.Get("json"))
		}
		return out
	}
	if a, b, c := keys(body{}), keys(Input{}), keys(ConfirmInput{}); !reflect.DeepEqual(a, b) || !reflect.DeepEqual(a, c) {
		t.Fatalf("body %v, input %v, confirm %v", a, b, c)
	}
}
