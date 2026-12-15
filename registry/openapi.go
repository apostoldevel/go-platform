package registry

import (
	"encoding/json"

	"github.com/apostoldevel/go-platform/lib/numeric"
	"github.com/apostoldevel/go-platform/lib/openapi"
)

// Variant is a typed value: vtype says which of the other properties holds it.
type Variant struct {
	VType     *int32         `json:"vtype" doc:"Type of the value: 0 integer, 1 numeric, 2 datetime, 3 string, 4 boolean."`
	VInteger  *int32         `json:"vinteger" doc:"The value of an integer."`
	VNumeric  *numeric.Value `json:"vnumeric" doc:"The value of a numeric."`
	VDatetime *string        `json:"vdatetime" doc:"The value of a datetime, without a time zone."`
	VString   *string        `json:"vstring" doc:"The value of a string; a secret is answered as ********."`
	VBoolean  *bool          `json:"vboolean" doc:"The value of a boolean."`
}

// EntryRow is a row of GET /registry: a key with one of its values, or a key
// that has none.
type EntryRow struct {
	ID         string   `json:"id" format:"uuid" doc:"Identifier of the value; of the key when it has no value."`
	Key        string   `json:"key" format:"uuid" doc:"Identifier of the root key."`
	KeyName    string   `json:"keyname" enum:"CURRENT_CONFIG,CURRENT_USER" doc:"The root."`
	Parent     *string  `json:"parent" format:"uuid" doc:"The key above, or null."`
	SubKey     string   `json:"subkey" format:"uuid" doc:"Identifier of the key."`
	SubKeyName string   `json:"subkeyname" doc:"Name of the key."`
	Level      int32    `json:"level" doc:"Depth of the key in the tree."`
	ValueName  *string  `json:"valuename" doc:"Name of the value, or null."`
	Value      *Variant `json:"value" doc:"The value, or null."`
}

// EntryExRow is EntryRow with the value's properties beside the others.
type EntryExRow struct {
	ID         string  `json:"id" format:"uuid" doc:"Identifier of the value; of the key when it has no value."`
	Key        string  `json:"key" format:"uuid" doc:"Identifier of the root key."`
	KeyName    string  `json:"keyname" enum:"CURRENT_CONFIG,CURRENT_USER" doc:"The root."`
	Parent     *string `json:"parent" format:"uuid" doc:"The key above, or null."`
	SubKey     string  `json:"subkey" format:"uuid" doc:"Identifier of the key."`
	SubKeyName string  `json:"subkeyname" doc:"Name of the key."`
	Level      int32   `json:"level" doc:"Depth of the key in the tree."`
	ValueName  *string `json:"valuename" doc:"Name of the value, or null."`
	Variant
}

// KeyRow is a row of GET /registry/keys.
type KeyRow struct {
	ID     string  `json:"id" format:"uuid" doc:"Identifier of the key."`
	Root   *string `json:"root" format:"uuid" doc:"Root of the tree the key belongs to."`
	Parent *string `json:"parent" format:"uuid" doc:"The key above."`
	Key    string  `json:"key" doc:"Name of the key."`
	Level  int32   `json:"level" doc:"Depth of the key in the tree."`
}

// SubKeyRow is a row of GET /registry/keys/enum.
type SubKeyRow struct {
	ID     string `json:"id" format:"uuid" doc:"Identifier of the subkey."`
	Key    string `json:"key" enum:"CURRENT_CONFIG,CURRENT_USER" doc:"The root, as asked."`
	SubKey string `json:"subkey" doc:"Full path of the subkey under the root, names separated by a backslash."`
}

// ValueRow is a row of GET /registry/values.
type ValueRow struct {
	ID        string  `json:"id" format:"uuid" doc:"Identifier of the value."`
	Key       string  `json:"key" enum:"CURRENT_CONFIG,CURRENT_USER" doc:"The root, as asked."`
	SubKey    *string `json:"subkey" doc:"The path, as asked, or null."`
	ValueName string  `json:"valuename" doc:"Name of the value."`
	Value     Variant `json:"value" doc:"The value."`
}

// ValueExRow is ValueRow with the value's properties beside the others.
type ValueExRow struct {
	ID        string  `json:"id" format:"uuid" doc:"Identifier of the value."`
	Key       string  `json:"key" enum:"CURRENT_CONFIG,CURRENT_USER" doc:"The root, as asked."`
	SubKey    *string `json:"subkey" doc:"The path, as asked, or null."`
	ValueName string  `json:"valuename" doc:"Name of the value."`
	Variant
}

// KeyPath is the answer of GET /registry/keys/{id}/path.
type KeyPath struct {
	ID   string `json:"id" format:"uuid" doc:"Identifier of the key, as asked."`
	Path string `json:"path" doc:"Path of the key, names separated by a backslash."`
}

// Input is the body of PUT /registry/values.
type Input struct {
	ID     *string         `json:"id" format:"uuid" doc:"Identifier of the value to change, which also takes the name sent, or of the key to hold it. When present, key and subkey are not needed."`
	Key    *string         `json:"key" doc:"The root, CURRENT_CONFIG or CURRENT_USER. Required without id."`
	SubKey *string         `json:"subkey" doc:"Path of the key under the root, names separated by a backslash; keys that are missing are created. Required without id."`
	Name   string          `json:"name" required:"create" doc:"Name of the value. With the id of a value, the new name of that value."`
	Type   string          `json:"type" required:"create" enum:"integer,numeric,datetime,string,boolean" doc:"Type of the value."`
	Value  json.RawMessage `json:"value" required:"create" doc:"The value, not null: a whole number for integer; a number, or a string holding one, for numeric; a boolean for boolean; a string for string and datetime."`
}

// Written is the answer of PUT /registry/values.
type Written struct {
	ID   string `json:"id" format:"uuid" doc:"Identifier of the value."`
	Name string `json:"name" doc:"Name, as asked."`
	Type string `json:"type" enum:"integer,numeric,datetime,string,boolean" doc:"Type, as asked."`
}

// Operations is the module's description of its routes.
func (m *module) Operations() []openapi.Operation { return openapi.Docs(m.docs()...) }

var _ openapi.Documented = (*module)(nil)

func (m *module) docs() []openapi.Doc {
	p := Prefix
	row := func(name string, v any, doc string) openapi.Schema {
		return openapi.Schema{Name: name, Value: v, Mode: openapi.Row, Description: doc}
	}
	either := func(a, b openapi.Schema) map[string]any {
		return openapi.Array(map[string]any{"oneOf": []any{a, b}})
	}
	entry := row("RegistryEntry", EntryRow{}, "A key of the registry with one of its values, or a key without values.")
	entryEx := row("RegistryEntryExtended", EntryExRow{}, "RegistryEntry with the properties of the value beside the others.")
	key := row("RegistryKey", KeyRow{}, "A key of the registry.")
	sub := row("RegistrySubKey", SubKeyRow{}, "A child of a key.")
	value := row("RegistryValue", ValueRow{}, "A value of a key.")
	valueEx := row("RegistryValueExtended", ValueExRow{}, "RegistryValue with the properties of the value beside the others.")
	variant := row("RegistryVariant", Variant{}, "A typed value. Every property is null when the key has no value of that name.")
	in := openapi.Schema{Name: "RegistryValueInput", Value: Input{}, Mode: openapi.Create,
		Description: "Body of PUT " + p + "/values. A key the schema does not name is refused with 400."}

	const admin = " Administrators only."
	const roots = " CURRENT_CONFIG is the configuration's tree, CURRENT_USER the caller's own."
	root := openapi.Q("key", map[string]any{"type": "string", "enum": []any{"CURRENT_CONFIG", "CURRENT_USER"}}, true, "The root."+roots)
	subkey := openapi.Q("subkey", openapi.String, false, "Path of the key under the root, names separated by a backslash, without a leading or trailing one; the root itself when absent or empty.")
	name := openapi.Q("name", openapi.String, true, "Name of the value.")
	extended := func(doc string) openapi.Param {
		return openapi.Q("extended", openapi.String, false, "true "+doc+"; any other value is as absent.")
	}
	const badRoot = "key is missing or is not one of the two roots"
	refusedMissing := func(what string) string { return badRoot + ", or there is no such " + what + "." }
	noContent := func(desc string) []openapi.Response {
		return []openapi.Response{{Status: "204", Description: desc + " No body."}}
	}

	return []openapi.Doc{
		{Method: "GET", Path: p, ID: "registry_entries_list", Tag: "registry", Administrative: true,
			Summary:     "List registry entries",
			Description: "The keys of the configuration's tree and of the caller's own tree with their values, as one array without paging. The conditions given are joined with AND. The roots themselves are not entries: values held on a root are listed by GET " + p + "/values without subkey." + admin,
			Params: []openapi.Param{
				openapi.QID("id", false, "Identifier of the value, or of a key without values."),
				openapi.QID("key", false, "Identifier of the root key."),
				openapi.QID("subkey", false, "Identifier of the key."),
				extended("puts the properties of the value beside the others instead of under value")},
			OK:  openapi.OK200("The entries.", either(entry, entryEx)),
			Bad: "id, key or subkey is not a UUID."},
		{Method: "GET", Path: p + "/keys", ID: "registry_keys_list", Tag: "registry", Administrative: true,
			Summary:     "List registry keys",
			Description: "The keys under the root of the configuration's tree and of the caller's own tree, as one array without paging. The conditions given are joined with AND." + admin,
			Params: []openapi.Param{
				openapi.QID("id", false, "Identifier of the key."),
				openapi.QID("root", false, "Identifier of the root key."),
				openapi.QID("parent", false, "Identifier of the key above."),
				openapi.Q("key", openapi.String, false, "Name of the key.")},
			OK:  openapi.OK200("The keys.", openapi.Array(key)),
			Bad: "id, root or parent is not a UUID."},
		{Method: "GET", Path: p + "/keys/{id}/path", ID: "registry_key_path_get", Tag: "registry", Administrative: true,
			Summary:     "Get the path of a registry key",
			Description: "The path of the key." + admin,
			Params:      []openapi.Param{openapi.PathID("id", "Identifier of the key.")},
			OK:          openapi.OK200("The path.", row("RegistryKeyPath", KeyPath{}, "")),
			Bad:         "The id is not a UUID.",
			NotFound:    "There is no such key."},
		{Method: "GET", Path: p + "/keys/enum", ID: "registry_subkeys_list", Tag: "registry", Administrative: true,
			Summary:     "List the subkeys of a registry key",
			Description: "The children of the key, as one array; empty when the key has none or does not exist." + admin,
			Params:      []openapi.Param{root, subkey},
			OK:          openapi.OK200("The subkeys.", openapi.Array(sub)),
			Bad:         badRoot + "."},
		{Method: "GET", Path: p + "/values", ID: "registry_values_list", Tag: "registry", Administrative: true,
			Summary:     "List the values of a registry key",
			Description: "The values of the key, as one array; empty when the key has none or does not exist." + admin,
			Params:      []openapi.Param{root, subkey, extended("puts the properties of the value beside the others instead of under value")},
			OK:          openapi.OK200("The values.", either(value, valueEx)),
			Bad:         badRoot + "."},
		{Method: "GET", Path: p + "/values/read", ID: "registry_value_get", Tag: "registry", Administrative: true,
			Summary:     "Read a registry value",
			Description: "One value by its name. A key or a name that does not exist is answered 200 with every property null." + admin,
			Params:      []openapi.Param{root, subkey, name},
			OK:          openapi.OK200("The value.", variant),
			Bad:         badRoot + ", or name is missing."},
		{Method: "PUT", Path: p + "/values", ID: "registry_value_write", Tag: "registry", Administrative: true,
			Summary:     "Write a registry value",
			Description: "Creates or changes a value. It is addressed by id, or by key, subkey and name; a value addressed by its id also takes the name sent. Writing the string ******** to a value that holds a secret leaves the stored secret as it is." + admin,
			Body:        &openapi.Body{Required: true, Schema: in},
			OK:          openapi.OK200("Written.", row("RegistryValueWritten", Written{}, "")),
			Bad:         "No body, an unknown key, a missing name, type or value, neither id nor key and subkey, an id that is not a UUID or names nothing, an unknown root, a value that does not fit the type, or a value the database refuses.",
			Extra: []openapi.Response{
				{Status: "409", Problem: true, Description: "The database reports a conflict: the name is taken by another value of the key."},
				{Status: "413", Problem: true, Description: "The body is over 1 MiB."}}},
		{Method: "DELETE", Path: p + "/values/{id}", ID: "registry_value_delete", Tag: "registry", Administrative: true,
			Summary:     "Delete a registry value by identifier",
			Description: "Deletes the value; an id that names no value is answered the same way." + admin,
			Params:      []openapi.Param{openapi.PathID("id", "Identifier of the value.")},
			OK:          noContent("Deleted, or there was nothing to delete."),
			Bad:         "The id is not a UUID."},
		{Method: "DELETE", Path: p + "/values", ID: "registry_named_value_delete", Tag: "registry", Administrative: true,
			Summary:     "Delete a registry value by name",
			Description: "Deletes the value of that name from the key." + admin,
			Params:      []openapi.Param{root, subkey, name},
			OK:          noContent("Deleted."),
			Bad:         "name is missing, " + refusedMissing("key or value")},
		{Method: "DELETE", Path: p + "/keys", ID: "registry_key_delete", Tag: "registry", Administrative: true,
			Summary:     "Delete a registry key",
			Description: "Deletes a key that has no subkeys, with its values. When subkey is absent or empty it is the root key itself." + admin,
			Params:      []openapi.Param{root, subkey},
			OK:          noContent("Deleted."),
			Bad:         refusedMissing("key"),
			Extra:       []openapi.Response{{Status: "409", Problem: true, Description: "The key has subkeys."}}},
		{Method: "DELETE", Path: p + "/tree", ID: "registry_tree_delete", Tag: "registry", Administrative: true,
			Summary:     "Delete a registry subtree",
			Description: "Deletes the specified subtree and all its values." + admin,
			Params:      []openapi.Param{root, openapi.Q("subkey", openapi.String, true, "Non-empty path under the root; separate names with a backslash.")},
			OK:          noContent("Deleted."),
			Bad:         refusedMissing("key or subkey")},
	}
}
