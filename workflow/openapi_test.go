package workflow

import (
	"encoding/json"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/apostoldevel/go-platform/lib/openapi"
	"github.com/apostoldevel/go-platform/lib/rest"
)

func operations(t *testing.T) (*http.ServeMux, []openapi.Operation) {
	t.Helper()
	m := New(Config{})
	mux := http.NewServeMux()
	m.Routes(mux)
	ops := m.(openapi.Documented).Operations()
	if len(ops) == 0 {
		t.Fatal("nothing is described")
	}
	return mux, ops
}

// What the module describes is what it mounts, and nothing more is mounted on
// the paths it describes. Gaps cannot see a whole path nothing names, so the
// paths are counted from the collections too.
func TestOperations_AreMounted(t *testing.T) {
	mux, ops := operations(t)
	if missing, undocumented := openapi.Gaps(mux, ops); len(missing)+len(undocumented) != 0 {
		t.Fatalf("missing %v, undocumented %v", missing, undocumented)
	}
	// 5 read-only × 2, 6 writable × 5, 2 access × 3, 1 class action
	if len(ops) != 47 {
		t.Fatalf("%d operations", len(ops))
	}
}

// The platform's default guard reserves every route of the module to
// administrators.
func TestOperations_AreAdministrative(t *testing.T) {
	_, ops := operations(t)
	for _, o := range ops {
		if !o.Administrative || !strings.HasSuffix(o.Description, "Administrators only.") {
			t.Errorf("%s is not marked administrative", o.Pattern())
		}
	}
}

// The document builds, and names no database object.
func TestOperations_Build(t *testing.T) {
	_, ops := operations(t)
	doc, err := openapi.Build(openapi.Info{Title: "t", Version: "1"}, ops)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := openapi.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if found := regexp.MustCompile(`\b(api|db|kernel|rest|daemon)\.[a-z_]+`).FindAllString(string(raw), -1); found != nil {
		t.Fatalf("database names in the document: %v", found)
	}
}

// The bodies the document describes name the keys the handlers decode.
func TestBodies_NameTheSameKeys(t *testing.T) {
	keys := func(v any) []string {
		out := rest.ColumnsOf(v)
		slices.Sort(out)
		return out
	}
	for name, c := range map[string][]any{
		"type":       {typeBody{}, TypeInput{}, TypePatch{}},
		"class":      {classBody{}, ClassInput{}, ClassPatch{}, CloneInput{}},
		"state":      {stateBody{}, StateInput{}, StatePatch{}},
		"method":     {methodBody{}, MethodInput{}, MethodPatch{}},
		"transition": {transitionBody{}, TransitionInput{}, TransitionPatch{}},
		"event":      {eventBody{}, EventInput{}, EventPatch{}},
	} {
		for _, v := range c[1:] {
			if a, b := keys(c[0]), keys(v); !reflect.DeepEqual(a, b) {
				t.Errorf("%s: the handler takes %v, %T names %v", name, a, v, b)
			}
		}
	}
	// a grant: the class takes every key of the access body, a method two
	var b rest.AccessBody
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if len(m) != len(keys(ClassGrantInput{})) {
		t.Errorf("access body %v, class grant %v", m, keys(ClassGrantInput{}))
	}
	for _, k := range keys(ClassGrantInput{}) {
		if _, ok := m[k]; !ok {
			t.Errorf("the access body has no %q", k)
		}
	}
}

// The keys a create is described as requiring include those the handler
// refuses a create without.
func TestBodies_RequiredAsValidated(t *testing.T) {
	for name, c := range map[string]struct {
		body rest.Body
		in   any
	}{
		"type":       {&typeBody{}, TypeInput{}},
		"class":      {&classBody{}, ClassInput{}},
		"state":      {&stateBody{}, StateInput{}},
		"method":     {&methodBody{}, MethodInput{}},
		"transition": {&transitionBody{}, TransitionInput{}},
		"event":      {&eventBody{}, EventInput{}},
	} {
		// fill the keys tagged required, then every one of them must matter
		rt := reflect.TypeOf(c.in)
		var required []string
		for i := range rt.NumField() {
			if rt.Field(i).Tag.Get("required") == "create" {
				required = append(required, rt.Field(i).Tag.Get("json"))
			}
		}
		fill := func(skip string) error {
			m := map[string]string{}
			for _, k := range required {
				if k != skip {
					m[k] = "x"
				}
			}
			raw, _ := json.Marshal(m)
			b := reflect.New(reflect.TypeOf(c.body).Elem()).Interface().(rest.Body)
			if err := json.Unmarshal(raw, b); err != nil {
				t.Fatal(err)
			}
			return b.Validate(true)
		}
		if err := fill(""); err != nil {
			t.Errorf("%s: the required keys %v are not enough: %v", name, required, err)
		}
		for _, k := range required {
			if fill(k) == nil {
				t.Errorf("%s: a create without %q passes the handler", name, k)
			}
		}
	}
}
