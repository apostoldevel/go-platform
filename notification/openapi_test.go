package notification

import (
	"net/http"
	"testing"

	"github.com/apostoldevel/go-platform/lib/openapi"
)

// What the module describes is what it mounts, and nothing more is mounted on
// the paths it describes.
func TestOperations_AreMounted(t *testing.T) {
	m := New(Config{})
	mux := http.NewServeMux()
	m.Routes(mux)
	ops := m.(openapi.Documented).Operations()
	if len(ops) == 0 {
		t.Fatal("nothing is described")
	}
	if missing, undocumented := openapi.Gaps(mux, ops); len(missing)+len(undocumented) != 0 {
		t.Fatalf("missing %v, undocumented %v", missing, undocumented)
	}
}

func TestNotificationUserID(t *testing.T) {
	ops := New(Config{}).(openapi.Documented).Operations()
	doc, err := openapi.Build(openapi.Info{Title: "Notifications", Version: "1"}, ops)
	if err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	props := schemas["Notification"].(map[string]any)["properties"].(map[string]any)
	for _, tc := range []struct {
		name  string
		value any
		valid bool
	}{
		{"hidden", nil, true},
		{"visible", "180aa528-56ea-4bde-a654-1c98e4318a32", true},
		{"invalid UUID", "unknown", false},
		{"wrong type", false, false},
	} {
		if issues := openapi.Conforms(doc, props["userid"], tc.value); (len(issues) == 0) != tc.valid {
			t.Errorf("%s: userid = %v, want valid = %t, issues = %v", tc.name, tc.value, tc.valid, issues)
		}
	}
}
