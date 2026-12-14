package admin

import (
	"net/http"
	"reflect"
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

// The default route guards give every route of the module to administrators,
// except the reading of the locales.
func TestOperations_Administrative(t *testing.T) {
	for _, o := range New(Config{}).(openapi.Documented).Operations() {
		if want := o.Path != locales.Prefix; o.Administrative != want {
			t.Errorf("%s: administrative %v, want %v", o.Pattern(), o.Administrative, want)
		}
	}
}

// The document builds: ids are unique, path parameters are declared, one
// schema name is one schema.
func TestOperations_Build(t *testing.T) {
	if _, err := openapi.Build(openapi.Info{Title: "t", Version: "1"}, New(Config{}).(openapi.Documented).Operations()); err != nil {
		t.Fatal(err)
	}
}

// The bodies the handlers decode and the ones the document describes name the
// same keys.
func TestBodies_NameTheSameKeys(t *testing.T) {
	keys := func(v any) []string {
		var out []string
		rt := reflect.TypeOf(v)
		for i := 0; i < rt.NumField(); i++ {
			out = append(out, rt.Field(i).Tag.Get("json"))
		}
		return out
	}
	for _, c := range []struct{ decoded, described any }{
		{userBody{}, UserInput{}}, {userBody{}, UserPatchInput{}},
		{profileBody{}, ProfileInput{}},
		{groupBody{}, GroupInput{}}, {groupBody{}, GroupPatchInput{}},
		{areaBody{}, AreaInput{}}, {areaBody{}, AreaPatchInput{}},
		{interfaceBody{}, InterfaceInput{}}, {interfaceBody{}, InterfacePatchInput{}},
		{iptable{}, IPTableInput{}},
	} {
		if a, b := keys(c.decoded), keys(c.described); !reflect.DeepEqual(a, b) {
			t.Errorf("%T %v, %T %v", c.decoded, a, c.described, b)
		}
	}
}
