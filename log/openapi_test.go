package log

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/apostoldevel/go-platform/lib/openapi"
)

// What the module describes is what it mounts, nothing more is mounted on the
// paths it describes, and the whole log, not the caller's own journal, is the
// administrators'.
func TestOperations_AreMounted(t *testing.T) {
	m := New(Config{})
	mux := http.NewServeMux()
	m.Routes(mux)
	ops := m.(openapi.Documented).Operations()
	if len(ops) != 5 {
		t.Fatalf("described %d operations, want 5", len(ops))
	}
	if missing, undocumented := openapi.Gaps(mux, ops); len(missing)+len(undocumented) != 0 {
		t.Fatalf("missing %v, undocumented %v", missing, undocumented)
	}
	for _, o := range ops {
		if want := strings.HasPrefix(o.Path, eventLog.Prefix); o.Administrative != want {
			t.Errorf("%s: administrative %v, want %v", o.Pattern(), o.Administrative, want)
		}
	}
}

// The body POST is described by names the keys the handler decodes.
func TestBody_NamesTheSameKeys(t *testing.T) {
	keys := func(v any) []string {
		var out []string
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			out = append(out, rt.Field(i).Tag.Get("json"))
		}
		return out
	}
	if a, b := keys(entry{}), keys(Input{}); !reflect.DeepEqual(a, b) {
		t.Fatalf("entry %v, input %v", a, b)
	}
}
