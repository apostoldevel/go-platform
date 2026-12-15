//go:build integration

package registry

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/internal/resttest"
	"github.com/apostoldevel/go-platform/lib/pgtx"
)

func live(t *testing.T) *resttest.Live {
	return resttest.Start(t, "go-registry-test", func(r resttest.Doer) platform.Module { return New(Config{Doer: r}) })
}

func TestIntegration_RegistryLifecycle(t *testing.T) {
	l := live(t)
	sub := fmt.Sprintf(`go-test\%d`, time.Now().UnixNano())
	ref := "key=CURRENT_USER&subkey=" + url.QueryEscape(sub)
	t.Cleanup(func() { l.Call("DELETE", "/api/v2/registry/tree?"+ref, "") })

	// three typed values under a fresh subkey of the user's hive
	for name, tv := range map[string][2]any{"n": {"integer", 42}, "s": {"string", "hello"}, "b": {"boolean", true}} {
		body, _ := json.Marshal(map[string]any{"key": "CURRENT_USER", "subkey": sub, "name": name, "type": tv[0], "value": tv[1]})
		rec := l.Call("PUT", "/api/v2/registry/values", string(body))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"`+name+`"`) {
			t.Fatalf("write %s: %d %s", name, rec.Code, rec.Body)
		}
	}
	// one read back, typed
	rec := l.Call("GET", "/api/v2/registry/values/read?"+ref+"&name=n", "")
	var v struct {
		VType    int  `json:"vtype"`
		VInteger *int `json:"vinteger"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil || rec.Code != 200 || v.VType != 0 || v.VInteger == nil || *v.VInteger != 42 {
		t.Fatalf("read: %d %s", rec.Code, rec.Body)
	}
	// enumerated: three values, parity with api.registry_enum_value_ex
	rec = l.Call("GET", "/api/v2/registry/values?"+ref+"&extended=true", "")
	var values []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &values); err != nil || rec.Code != 200 || len(values) != 3 {
		t.Fatalf("enum values: %d %s", rec.Code, rec.Body)
	}
	if !resttest.SameJSON(rec.Body.Bytes(), l.Rows(t, "registry_enum_value_ex", pgtx.Args{"key": "CURRENT_USER", "subkey": sub})) {
		t.Fatalf("enum parity: %s", rec.Body)
	}
	// the key tree as the panel reads it; the path of the value's key
	rec = l.Call("GET", "/api/v2/registry/keys", "")
	var tree []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &tree); err != nil || rec.Code != 200 || len(tree) == 0 {
		t.Fatalf("keys: %d %s", rec.Code, rec.Body)
	}
	keyID, _ := tree[0]["id"].(string)
	if rec = l.Call("GET", "/api/v2/registry/keys/"+keyID+"/path", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"path":`) {
		t.Fatalf("key path: %d %s", rec.Code, rec.Body)
	}
	// delete one value by (key, subkey, name), the rest with the tree
	if rec = l.Call("DELETE", "/api/v2/registry/values?"+ref+"&name=s", ""); rec.Code != 204 {
		t.Fatalf("delete value: %d %s", rec.Code, rec.Body)
	}
	rec = l.Call("GET", "/api/v2/registry/values?"+ref, "")
	_ = json.Unmarshal(rec.Body.Bytes(), &values)
	if rec.Code != 200 || len(values) != 2 {
		t.Fatalf("after delete: %d %s", rec.Code, rec.Body)
	}
	if rec = l.Call("DELETE", "/api/v2/registry/tree?"+ref, ""); rec.Code != 204 {
		t.Fatalf("delete tree: %d %s", rec.Code, rec.Body)
	}
}

func TestIntegration_RegistryDeleteSubtree(t *testing.T) {
	l := live(t)
	parent := fmt.Sprintf("go-tree-test-%d", time.Now().UnixNano())
	target := parent + `\target`
	child := target + `\child`
	sibling := parent + `\sibling`
	const root = "key=CURRENT_USER"
	ref := func(subkey string) string { return root + "&subkey=" + url.QueryEscape(subkey) }

	t.Cleanup(func() { l.Call("DELETE", Prefix+"/tree?"+ref(parent), "") })
	for _, key := range []string{parent, target, child, sibling} {
		body, err := json.Marshal(valueBody{
			Key: new("CURRENT_USER"), SubKey: &key, Name: "sample", Type: "boolean", Value: json.RawMessage("true"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if rec := l.Call("PUT", Prefix+"/values", string(body)); rec.Code != 200 {
			t.Fatalf("set up %q: %d %s", key, rec.Code, rec.Body)
		}
	}
	count := func(key string, want int) {
		t.Helper()
		rec := l.Call("GET", Prefix+"/values?"+ref(key), "")
		var values []json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &values); err != nil || rec.Code != 200 || len(values) != want {
			t.Fatalf("values at %q: %d %s, want %d values", key, rec.Code, rec.Body, want)
		}
	}
	for _, query := range []string{root, ref(""), ref(" \t"), ref(`\\`), ref(` \ `)} {
		if rec := l.Call("DELETE", Prefix+"/tree?"+query, ""); rec.Code != 400 {
			t.Fatalf("status: %d, want 400", rec.Code)
		}
		for _, key := range []string{parent, target, child, sibling} {
			count(key, 1)
		}
	}
	if rec := l.Call("DELETE", Prefix+"/tree?"+ref(target), ""); rec.Code != 204 {
		t.Fatalf("delete %q: %d %s", target, rec.Code, rec.Body)
	}
	count(target, 0)
	count(child, 0)
	count(parent, 1)
	count(sibling, 1)
}
