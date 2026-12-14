package workflow

import "github.com/apostoldevel/go-platform/lib/openapi"

// ── rows ───────────────────────────────────────────────────────────────

// EntityRow is a row of an entity.
type EntityRow struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the entity."`
	Code        string  `json:"code" doc:"Code of the entity."`
	Name        *string `json:"name" doc:"Name in the session's locale."`
	Description *string `json:"description" doc:"Description in the session's locale."`
}

// CatalogueRow is a row of an action, a priority, a state type or an event type.
type CatalogueRow struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier."`
	Code        string  `json:"code" doc:"Code."`
	Name        *string `json:"name" doc:"Name in the session's locale."`
	Description *string `json:"description" doc:"Description in the session's locale."`
}

// TypeRow is a row of an object type.
type TypeRow struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the type."`
	Entity      string  `json:"entity" format:"uuid" doc:"Entity of the class."`
	EntityCode  string  `json:"entitycode" doc:"Code of the entity."`
	EntityName  *string `json:"entityname" doc:"Name of the entity in the session's locale."`
	Class       string  `json:"class" format:"uuid" doc:"Class of the type."`
	ClassCode   string  `json:"classcode" doc:"Code of the class."`
	ClassLabel  *string `json:"classlabel" doc:"Label of the class in the session's locale."`
	Code        string  `json:"code" doc:"Code of the type, unique within the class."`
	Name        *string `json:"name" doc:"Name in the session's locale."`
	Description *string `json:"description" doc:"Description in the session's locale."`
}

// ClassBits are the decoded rights on a class.
type ClassBits struct {
	A *bool `json:"a" doc:"Access."`
	C *bool `json:"c" doc:"Create."`
	S *bool `json:"s" doc:"Select (read)."`
	U *bool `json:"u" doc:"Update."`
	D *bool `json:"d" doc:"Delete."`
}

// ClassRow is a row of a class of the class tree.
type ClassRow struct {
	ID         string    `json:"id" format:"uuid" doc:"Identifier of the class."`
	Parent     *string   `json:"parent" format:"uuid" doc:"Parent class, or null for a root."`
	Entity     string    `json:"entity" format:"uuid" doc:"Entity of the class."`
	EntityCode string    `json:"entitycode" doc:"Code of the entity."`
	EntityName *string   `json:"entityname" doc:"Name of the entity in the session's locale."`
	Level      int32     `json:"level" doc:"Depth in the tree."`
	Code       string    `json:"code" doc:"Code of the class."`
	Label      *string   `json:"label" doc:"Label in the session's locale."`
	Abstract   bool      `json:"abstract" doc:"True when the class cannot be instantiated."`
	SortList   []int64   `json:"sortlist" doc:"Position in the tree: for each depth from the root down to the class, the rank of the class or its ancestor among all classes at that depth, ordered by code. These are not sibling numbers; sorting by this property gives tree order."`
	Access     ClassBits `json:"access" doc:"The caller's own rights on the class."`
}

// StateRow is a row of a state.
type StateRow struct {
	ID         string  `json:"id" format:"uuid" doc:"Identifier of the state."`
	Entity     string  `json:"entity" format:"uuid" doc:"Entity of the class."`
	EntityCode string  `json:"entitycode" doc:"Code of the entity."`
	EntityName *string `json:"entityname" doc:"Name of the entity in the session's locale."`
	Class      string  `json:"class" format:"uuid" doc:"Class of the state."`
	ClassCode  string  `json:"classcode" doc:"Code of the class."`
	ClassLabel *string `json:"classlabel" doc:"Label of the class."`
	Type       string  `json:"type" format:"uuid" doc:"State type."`
	TypeCode   string  `json:"typecode" doc:"Code of the state type."`
	TypeName   *string `json:"typename" doc:"Name of the state type."`
	Code       string  `json:"code" doc:"Code of the state, unique within the class."`
	Label      *string `json:"label" doc:"Label in the session's locale."`
	Sequence   int32   `json:"sequence" doc:"Order."`
}

// MethodRow is a row of a method, with the caller's rights on it.
type MethodRow struct {
	ID         string  `json:"id" format:"uuid" doc:"Identifier of the method."`
	Parent     *string `json:"parent" format:"uuid" doc:"Parent method, or null."`
	Entity     string  `json:"entity" format:"uuid" doc:"Entity of the class."`
	EntityCode string  `json:"entitycode" doc:"Code of the entity."`
	EntityName *string `json:"entityname" doc:"Name of the entity in the session's locale."`
	Class      string  `json:"class" format:"uuid" doc:"Class of the method."`
	ClassCode  string  `json:"classcode" doc:"Code of the class."`
	ClassLabel *string `json:"classlabel" doc:"Label of the class."`
	State      *string `json:"state" format:"uuid" doc:"State the method belongs to, or null."`
	StateCode  *string `json:"statecode" doc:"Code of the state."`
	StateLabel *string `json:"statelabel" doc:"Label of the state."`
	Action     string  `json:"action" format:"uuid" doc:"Action the method performs."`
	ActionCode string  `json:"actioncode" doc:"Code of the action."`
	ActionName *string `json:"actionname" doc:"Name of the action."`
	Code       string  `json:"code" doc:"Code of the method, unique within the class."`
	Label      *string `json:"label" doc:"Label in the session's locale."`
	Sequence   int32   `json:"sequence" doc:"Order."`
	Execute    bool    `json:"execute" doc:"The caller may run the method."`
	Visible    bool    `json:"visible" doc:"The method is shown to the caller: the caller's right, not the visible flag of the method."`
	Enable     bool    `json:"enable" doc:"The method is enabled for the caller."`
}

// TransitionRow is a row of a transition.
type TransitionRow struct {
	ID               string  `json:"id" format:"uuid" doc:"Identifier of the transition."`
	State            *string `json:"state" format:"uuid" doc:"State before, or null."`
	StateTypeCode    *string `json:"statetypecode" doc:"Code of the type of that state."`
	StateTypeName    *string `json:"statetypename" doc:"Name of the type of that state."`
	StateCode        *string `json:"statecode" doc:"Code of that state."`
	StateLabel       *string `json:"statelabel" doc:"Label of that state."`
	Method           string  `json:"method" format:"uuid" doc:"Method that makes the transition."`
	MethodCode       string  `json:"methodcode" doc:"Code of the method."`
	MethodLabel      *string `json:"methodlabel" doc:"Label of the method."`
	ActionCode       string  `json:"actioncode" doc:"Code of the method's action."`
	ActionName       *string `json:"actionname" doc:"Name of the method's action."`
	NewState         string  `json:"newstate" format:"uuid" doc:"State after."`
	NewStateTypeCode string  `json:"newstatetypecode" doc:"Code of the type of the state after."`
	NewStateTypeName *string `json:"newstatetypename" doc:"Name of the type of the state after."`
	NewStateCode     string  `json:"newstatecode" doc:"Code of the state after."`
	NewStateLabel    *string `json:"newstatelabel" doc:"Label of the state after."`
}

// EventRow is a row of an event handler.
type EventRow struct {
	ID         string  `json:"id" format:"uuid" doc:"Identifier of the event."`
	Class      string  `json:"class" format:"uuid" doc:"Class of the event."`
	Type       string  `json:"type" format:"uuid" doc:"Event type."`
	TypeCode   string  `json:"typecode" doc:"Code of the event type."`
	TypeName   *string `json:"typename" doc:"Name of the event type."`
	Action     string  `json:"action" format:"uuid" doc:"Action that fires the event."`
	ActionCode string  `json:"actioncode" doc:"Code of the action."`
	ActionName *string `json:"actionname" doc:"Name of the action."`
	Label      *string `json:"label" doc:"Label in the session's locale."`
	Text       *string `json:"text" doc:"Code of the handler."`
	Sequence   int32   `json:"sequence" doc:"Order among the events of the action."`
	Enabled    bool    `json:"enabled" doc:"Whether the handler is active."`
}

// GrantRow is one entry of the rights on a class or a method.
type GrantRow struct {
	UserID      string  `json:"userid" format:"uuid" doc:"User or group the entry is for."`
	Deny        int32   `json:"deny" doc:"Denied bits."`
	Allow       int32   `json:"allow" doc:"Allowed bits."`
	Mask        int32   `json:"mask" doc:"Effective bits of the entry: allowed and not denied."`
	Type        string  `json:"type" doc:"Kind of the subject: U for a user, G for a group." enum:"U,G"`
	Username    string  `json:"username" doc:"Login of the user or group."`
	Name        string  `json:"name" doc:"Name of the user or group."`
	Description *string `json:"description" doc:"Description of the user or group."`
}

// ClassGrantRow is a grant on a class.
type ClassGrantRow struct {
	Class string `json:"class" format:"uuid" doc:"The class."`
	GrantRow
}

// MethodGrantRow is a grant on a method.
type MethodGrantRow struct {
	Method string `json:"method" format:"uuid" doc:"The method."`
	GrantRow
}

// MethodBits are the decoded rights on a method.
type MethodBits struct {
	X *bool `json:"x" doc:"Execute."`
	V *bool `json:"v" doc:"Visible."`
	E *bool `json:"e" doc:"Enabled."`
}

// ── bodies ─────────────────────────────────────────────────────────────
// The keys of the structs the handlers decode (a test holds them equal).

// TypeInput is the body of a type.
type TypeInput struct {
	Class       *string `json:"class" format:"uuid" required:"create" doc:"Class of the type."`
	Code        *string `json:"code" required:"create" doc:"Code, unique within the class."`
	Name        *string `json:"name" doc:"Name, written for every locale. Needed on create."`
	Description *string `json:"description" doc:"Description, written for every locale."`
}

// TypePatch is TypeInput with nothing required.
type TypePatch struct {
	Class       *string `json:"class" format:"uuid" doc:"Class of the type."`
	Code        *string `json:"code" doc:"Code. Not empty."`
	Name        *string `json:"name" doc:"Name in the session's locale."`
	Description *string `json:"description" doc:"Description in the session's locale. An empty string removes it."`
}

// ClassInput is the body of a class.
type ClassInput struct {
	Parent   *string `json:"parent" format:"uuid" required:"create" doc:"Parent class."`
	Entity   *string `json:"entity" format:"uuid" required:"create" doc:"Entity of the class."`
	Code     *string `json:"code" required:"create" doc:"Code, unique among classes."`
	Label    *string `json:"label" doc:"Label. Needed on create."`
	Abstract *bool   `json:"abstract" doc:"True when absent or null."`
}

// ClassPatch is ClassInput with nothing required.
type ClassPatch struct {
	Parent   *string `json:"parent" format:"uuid" doc:"Parent class. Send the current parent with a change; level is computed from the parent sent."`
	Entity   *string `json:"entity" format:"uuid" doc:"Entity of the class."`
	Code     *string `json:"code" doc:"Code. Not empty."`
	Label    *string `json:"label" doc:"Label in the session's locale."`
	Abstract *bool   `json:"abstract" doc:"Unlike the other keys, absent or null does not keep the value: it sets true. Send the current value to keep it."`
}

// StateInput is the body of a state.
type StateInput struct {
	Class    *string `json:"class" format:"uuid" required:"create" doc:"Class of the state."`
	Type     *string `json:"type" format:"uuid" required:"create" doc:"State type."`
	Code     *string `json:"code" required:"create" doc:"Code, unique within the class."`
	Label    *string `json:"label" doc:"Label. Needed on create."`
	Sequence *int    `json:"sequence" doc:"Order; on create, after the last state of the same class and type when absent."`
}

// StatePatch is StateInput with nothing required.
type StatePatch struct {
	Class    *string `json:"class" format:"uuid" doc:"Class of the state."`
	Type     *string `json:"type" format:"uuid" doc:"State type."`
	Code     *string `json:"code" doc:"Code. Not empty."`
	Label    *string `json:"label" doc:"Label in the session's locale."`
	Sequence *int    `json:"sequence" doc:"Order."`
}

// MethodInput is the body of a method.
type MethodInput struct {
	Parent   *string `json:"parent" format:"uuid" doc:"Parent method."`
	Class    *string `json:"class" format:"uuid" required:"create" doc:"Class of the method."`
	State    *string `json:"state" format:"uuid" required:"create" doc:"State the method belongs to."`
	Action   *string `json:"action" format:"uuid" required:"create" doc:"Action the method performs."`
	Code     *string `json:"code" doc:"Code, unique within the class; made of the state and action codes when absent or null. An empty string is stored as an empty code."`
	Label    *string `json:"label" doc:"Label; the name of the action when absent."`
	Sequence *int    `json:"sequence" doc:"Order; after the last method of the class and state when absent."`
	Visible  *bool   `json:"visible" doc:"The visible flag of the method; true when absent. It sets the initial rights on the method and is applied again by a later grant on the class. The visible property of a row is the caller's right."`
}

// MethodPatch is MethodInput with nothing required.
type MethodPatch struct {
	Parent   *string `json:"parent" format:"uuid" doc:"Parent method."`
	Class    *string `json:"class" format:"uuid" doc:"Class of the method."`
	State    *string `json:"state" format:"uuid" doc:"State. Not empty."`
	Action   *string `json:"action" format:"uuid" doc:"Action."`
	Code     *string `json:"code" doc:"Code. An empty string is stored as an empty code."`
	Label    *string `json:"label" doc:"Label in the session's locale."`
	Sequence *int    `json:"sequence" doc:"Order."`
	Visible  *bool   `json:"visible" doc:"The visible flag of the method. It is applied by a later grant on the class; changing it alone does not change the returned row or its ETag."`
}

// TransitionInput is the body of a transition.
type TransitionInput struct {
	State    *string `json:"state" format:"uuid" required:"create" doc:"State before."`
	Method   *string `json:"method" format:"uuid" required:"create" doc:"Method that makes the transition; one transition per method."`
	NewState *string `json:"newstate" format:"uuid" required:"create" doc:"State after."`
}

// TransitionPatch is TransitionInput with nothing required.
type TransitionPatch struct {
	State    *string `json:"state" format:"uuid" doc:"State before."`
	Method   *string `json:"method" format:"uuid" doc:"Method."`
	NewState *string `json:"newstate" format:"uuid" doc:"State after."`
}

// EventInput is the body of an event.
type EventInput struct {
	Class    *string `json:"class" format:"uuid" required:"create" doc:"Class of the event."`
	Type     *string `json:"type" format:"uuid" required:"create" doc:"Event type."`
	Action   *string `json:"action" format:"uuid" required:"create" doc:"Action that fires the event."`
	Label    *string `json:"label" doc:"Label. Needed on create."`
	Text     *string `json:"text" doc:"Code of the handler; an empty string is stored as null."`
	Sequence *int    `json:"sequence" doc:"Order; after the last event of the class and action when absent."`
	Enabled  *bool   `json:"enabled" doc:"Whether the handler is active. Needed on create."`
}

// EventPatch is EventInput with nothing required.
type EventPatch struct {
	Class    *string `json:"class" format:"uuid" doc:"Class of the event."`
	Type     *string `json:"type" format:"uuid" doc:"Event type."`
	Action   *string `json:"action" format:"uuid" doc:"Action."`
	Label    *string `json:"label" doc:"Label in the session's locale."`
	Text     *string `json:"text" doc:"Code of the handler; an empty string removes it."`
	Sequence *int    `json:"sequence" doc:"Order."`
	Enabled  *bool   `json:"enabled" doc:"Whether the handler is active."`
}

// CopyInput is the body of the action copy.
type CopyInput struct {
	Destination string `json:"destination" format:"uuid" required:"create" doc:"Class that receives the copies."`
}

// CloneInput is the body of the action clone.
type CloneInput struct {
	Parent   *string `json:"parent" format:"uuid" doc:"Accepted and ignored: the parent is the class of the path."`
	Entity   *string `json:"entity" format:"uuid" required:"create" doc:"Entity of the new class."`
	Code     *string `json:"code" required:"create" doc:"Code of the new class."`
	Label    *string `json:"label" doc:"Label of the new class. Needed."`
	Abstract *bool   `json:"abstract" doc:"False when absent or null."`
}

// ClassGrantInput is the body of a grant on a class.
type ClassGrantInput struct {
	UserID    string `json:"userid" format:"uuid" required:"create" doc:"User or group."`
	Mask      int    `json:"mask" required:"create" doc:"0 to 1023: ten bits, the denied five above the allowed five, each access 16, create 8, select 4, update 2, delete 1. 0 removes the entry on the class; the entries on its methods are rewritten as the operation describes."`
	Recursive *bool  `json:"recursive" doc:"Also apply to all classes below; true when absent."`
	ObjectSet *bool  `json:"objectset" doc:"Also rewrite the rights on the existing objects of the class that the user does not own; false when absent."`
}

// MethodGrantInput is the body of a grant on a method.
type MethodGrantInput struct {
	UserID string `json:"userid" format:"uuid" required:"create" doc:"User or group."`
	Mask   int    `json:"mask" required:"create" doc:"0 to 63: six bits, the denied three above the allowed three, each execute 4, visible 2, enabled 1. 0 removes the entry."`
}

// ── operations ─────────────────────────────────────────────────────────

// Operations is the module's description of its routes. The platform's default
// guard reserves all of them to administrators.
func (m *module) Operations() []openapi.Operation {
	ds := m.docs()
	for i := range ds {
		ds[i].Administrative = true
		ds[i].Description += " Administrators only."
	}
	return openapi.Docs(ds...)
}

var _ openapi.Documented = (*module)(nil)

// noun is the words of one collection.
type noun struct {
	path, id, tag string // "/api/v2/types", "types", "types"
	one, many     string // "a type", "types"
}

func nounOf(prefix, id, one, many string) noun {
	return noun{path: prefix, id: id, tag: prefix[len("/api/v2/"):], one: one, many: many}
}

var (
	etagHeader = openapi.Header{Name: "ETag", Description: "Weak ETag of the row: a digest of it.", Schema: openapi.String}

	badList  = "A bad filter, sort, fields or page value, or a query parameter the list does not know."
	tooLarge = openapi.Response{Status: "413", Problem: true, Description: "The body is over 1 MiB."}
)

func (n noun) idParam() openapi.Param { return openapi.PathID("id", "Identifier.") }

// list is GET <prefix>.
func (n noun) list(row openapi.Schema, note string) openapi.Doc {
	params := openapi.ListParams()
	for i := range params {
		if params[i].Name == "fields" {
			params[i].Description = "Comma-separated properties to return; the others are left out of each item. A name the row does not have is ignored."
		}
	}
	return openapi.Doc{Method: "GET", Path: n.path, ID: n.id + "_list", Tag: n.tag,
		Summary:     "List " + n.many,
		Description: "The " + n.many + ", filtered, sorted and paged. total counts the rows of the same selection before paging." + note,
		Params:      params,
		OK:          openapi.OK200("The page.", openapi.Page(row)),
		Bad:         badList}
}

// get is GET <prefix>/{id}.
func (n noun) get(row openapi.Schema, note string) openapi.Doc {
	return openapi.Doc{Method: "GET", Path: n.path + "/{id}", ID: n.id + "_get", Tag: n.tag,
		Summary:     "Get " + n.one,
		Description: "One row. The answer carries an ETag and honours If-None-Match." + note,
		Params: []openapi.Param{n.idParam(), {Name: "If-None-Match", In: "header", Schema: openapi.String,
			Description: "The ETag of the copy the client holds: when it is current the answer is 304 with no body."}},
		OK:       []openapi.Response{{Status: "200", Description: "The row.", Schema: row, Headers: []openapi.Header{etagHeader}}},
		Bad:      "The id is not a UUID.",
		NotFound: "There is no such row.",
		Extra:    []openapi.Response{{Status: "304", Description: "Not changed since If-None-Match. No body.", Headers: []openapi.Header{etagHeader}}}}
}

// needs adds the keys the database will not take a create without to a body
// schema, without claiming that an empty string is refused.
func needs(in openapi.Schema, keys map[string]string) any {
	if len(keys) == 0 {
		return in
	}
	props := map[string]any{}
	var req []any
	for _, k := range []string{"name", "label", "enabled"} {
		if typ, ok := keys[k]; ok {
			props[k] = map[string]any{"type": typ}
			req = append(req, k)
		}
	}
	return map[string]any{"allOf": []any{in, map[string]any{"type": "object", "required": req, "properties": props}}}
}

// writable is the five routes of a collection the constructor edits. dbNeeds
// are the keys create also needs, with their types; inUse is why a DELETE can
// be refused with 409, empty when nothing can refer to a row.
func (n noun) writable(row, in, patch openapi.Schema, dbNeeds map[string]string, note, deletes, inUse string) []openapi.Doc {
	key := openapi.Param{Name: "Idempotency-Key", In: "header", Schema: openapi.String, Description: openapi.IdempotencyKeyDescription}
	ifMatch := openapi.Param{Name: "If-Match", In: "header", Required: true, Schema: openapi.String,
		Description: "The ETag of the row as read; * matches any current row. Without it the answer is 428 and the body is not read."}
	del := openapi.Doc{Method: "DELETE", Path: n.path + "/{id}", ID: n.id + "_delete", Tag: n.tag,
		Summary:     "Delete " + n.one,
		Description: "Deletes a row the caller can read." + deletes,
		Params:      []openapi.Param{n.idParam()},
		OK:          []openapi.Response{{Status: "204", Description: "Deleted. No body."}},
		Bad:         "The id is not a UUID, or the database refuses the deletion.",
		NotFound:    "There is no such row."}
	if inUse != "" {
		del.Extra = []openapi.Response{{Status: "409", Problem: true, Description: inUse}}
	}
	return []openapi.Doc{
		n.list(row, note),
		n.get(row, note),
		{Method: "POST", Path: n.path, ID: n.id + "_create", Tag: n.tag,
			Summary:     "Create " + n.one,
			Description: "Creates a row and answers it. One request is one transaction.",
			Params:      []openapi.Param{key},
			Body:        &openapi.Body{Required: true, Schema: needs(in, dbNeeds)},
			OK: []openapi.Response{{Status: "201", Description: "Created.", Schema: row, Headers: []openapi.Header{
				{Name: "Location", Description: "Path of the new row.", Schema: openapi.String}, etagHeader}}},
			Bad: "No body, an unknown key, a value of the wrong type, a missing or empty required key, or a value the database refuses.",
			Extra: []openapi.Response{
				{Status: "409", Problem: true, Description: "A row with the same unique key exists, or the Idempotency-Key was reused with a different body or is still in progress."},
				tooLarge}},
		{Method: "PATCH", Path: n.path + "/{id}", ID: n.id + "_update", Tag: n.tag,
			Summary:     "Change " + n.one,
			Description: "Changes the given keys; an absent key and an explicit null keep the value unless the key says otherwise. Texts are written for the session's locale. If-Match is required.",
			Params:      []openapi.Param{n.idParam(), ifMatch},
			Body:        &openapi.Body{Schema: patch},
			OK:          []openapi.Response{{Status: "200", Description: "The row after the change.", Schema: row, Headers: []openapi.Header{etagHeader}}},
			Bad:         "The id is not a UUID, an unknown key, a value of the wrong type, an empty required key, or a value the database refuses.",
			NotFound:    "There is no such row.",
			Extra: []openapi.Response{
				{Status: "409", Problem: true, Description: "A row with the same unique key exists."},
				{Status: "412", Problem: true, Description: "The row changed since it was read: If-Match is no longer its ETag."},
				tooLarge,
				{Status: "428", Problem: true, Description: "No If-Match header."}}},
		del,
	}
}

// access is the three routes of the rights on a class or a method.
func (n noun) access(row, in, bits openapi.Schema, note string) []openapi.Doc {
	grants := openapi.Array(row)
	p := n.path + "/{id}/access"
	return []openapi.Doc{
		{Method: "GET", Path: p, ID: n.id + "_access", Tag: n.tag,
			Summary:     "Rights on " + n.one,
			Description: "Every user and group that has an entry, with its bits. Not paged; query parameters are not read.",
			Params:      []openapi.Param{n.idParam()},
			OK:          openapi.OK200("The entries.", grants),
			Bad:         "The id is not a UUID.",
			NotFound:    "There is no such row."},
		{Method: "PUT", Path: p, ID: n.id + "_access_set", Tag: n.tag,
			Summary:     "Set one entry of the rights on " + n.one,
			Description: "Writes the entry of one user or group and answers all entries." + note,
			Params:      []openapi.Param{n.idParam()},
			Body:        &openapi.Body{Required: true, Schema: in},
			OK:          openapi.OK200("The entries after the change.", grants),
			Bad:         "The id is not a UUID, no userid or mask, a mask out of range, an unknown key, a value of the wrong type, or a value the database refuses, such as an unknown user for whom an entry would be written.",
			NotFound:    "There is no such row.",
			Extra:       []openapi.Response{tooLarge}},
		{Method: "GET", Path: p + "/decode", ID: n.id + "_access_decode", Tag: n.tag,
			Summary:     "Decoded rights of one user on " + n.one,
			Description: "The bits of one user decoded. A bit is null when the database has nothing to decide it from.",
			Params:      []openapi.Param{n.idParam(), openapi.QID("userid", false, "Whose rights; the caller's own when absent or empty.")},
			OK:          openapi.OK200("The bits.", bits),
			Bad:         "The id or userid is not a UUID.",
			NotFound:    "There is no such row."},
	}
}

func schema(name string, v any, doc string) openapi.Schema {
	return openapi.Schema{Name: name, Value: v, Mode: openapi.Row, Description: doc}
}

// input is a body schema: the keys tagged required:"create" are required, the
// rest is free (a patch struct tags none).
func input(name string, v any) openapi.Schema {
	return openapi.Schema{Name: name, Value: v, Mode: openapi.Create,
		Description: "A key the schema does not name is refused with 400."}
}

func (m *module) docs() []openapi.Doc {
	var ds []openapi.Doc

	// read-only catalogues
	catalogue := func(n noun, row openapi.Schema, note string) {
		ds = append(ds, n.list(row, note), n.get(row, note))
	}
	catalogue(nounOf(entities.Prefix, "entities", "an entity", "entities"),
		schema("WorkflowEntity", EntityRow{}, "An entity of the workflow."), "")
	catalogue(nounOf(actions.Prefix, "actions", "an action", "actions"),
		schema("WorkflowAction", CatalogueRow{}, "An action of the workflow."), "")
	catalogue(nounOf(priorities.Prefix, "priorities", "a priority", "priorities"),
		schema("WorkflowPriority", CatalogueRow{}, "A priority."), "")
	catalogue(nounOf(eventTypes.Prefix, "event_types", "an event type", "event types"),
		schema("WorkflowEventType", CatalogueRow{}, "An event type."), "")

	st := nounOf(stateTypes.Prefix, "state_types", "a state type", "state types")
	stRow := schema("WorkflowStateType", CatalogueRow{}, "A state type.")
	ds = append(ds, openapi.Doc{Method: "GET", Path: st.path, ID: st.id + "_list", Tag: st.tag,
		Summary:     "List state types",
		Description: "All state types as a plain array, not paged; query parameters are not read.",
		OK:          openapi.OK200("The state types.", openapi.Array(stRow))},
		st.get(stRow, ""))

	// the constructor's material
	ty := nounOf(types.Prefix, "types", "a type", "types")
	ds = append(ds, ty.writable(schema("WorkflowType", TypeRow{}, "An object type of a class."),
		input("WorkflowTypeInput", TypeInput{}), input("WorkflowTypePatch", TypePatch{}),
		map[string]string{"name": "string"}, "", "", "The type is still in use.")...)

	cl := nounOf(classes.Prefix, "classes", "a class", "classes")
	clRow := schema("WorkflowClass", ClassRow{}, "A class of the class tree.")
	classDocs := cl.writable(clRow,
		input("WorkflowClassInput", ClassInput{}), input("WorkflowClassPatch", ClassPatch{}),
		map[string]string{"label": "string"}, "", "",
		"The class still has child classes, types, states, methods or events, or is otherwise in use.")
	for i := range classDocs {
		if classDocs[i].Method == "PATCH" {
			classDocs[i].Description += " Send the current parent with a change; level is computed from the parent sent."
		}
	}
	ds = append(ds, classDocs...)

	ds = append(ds, openapi.Doc{Method: "POST", Path: cl.path + "/{id}/actions/{action}", ID: "classes_action", Tag: cl.tag,
		Summary: "Copy or clone the workflow of a class",
		Description: "copy (body with destination) adds to the destination class the default methods without a state and their transitions, and copies of the event handlers of this class, of its own states and of its methods of those states with their transitions; answers 204. " +
			"Methods without a state, parent links of methods and rights on methods are not copied from this class. " +
			"The destination must already have or inherit states coded created, enabled, disabled and deleted. " +
			"clone (body with entity, code, label, abstract) creates a class under this one and fills it the same way, so this class must have or inherit those states; answers 201 with the new class. Idempotency-Key is not read.",
		Params: []openapi.Param{openapi.PathID("id", "Identifier of the source class."),
			{Name: "action", In: "path", Required: true, Schema: map[string]any{"type": "string", "enum": []any{"copy", "clone"}}, Description: "The action."}},
		Body: &openapi.Body{Required: true, Description: "CopyInput for copy, CloneInput for clone.",
			Schema: map[string]any{"anyOf": []any{input("WorkflowClassCopy", CopyInput{}), needs(input("WorkflowClassClone", CloneInput{}), map[string]string{"label": "string"})}}},
		OK: []openapi.Response{
			{Status: "201", Description: "clone: the new class.", Schema: clRow, Headers: []openapi.Header{
				{Name: "Location", Description: "Path of the new class.", Schema: openapi.String}, etagHeader}},
			{Status: "204", Description: "copy: done. No body."}},
		Bad:      "The id is not a UUID, a missing or empty required key, an unknown key, or a value the database refuses (such as a destination that does not exist or lacks a required state).",
		NotFound: "There is no such class, or no such action.",
		Extra: []openapi.Response{
			{Status: "409", Problem: true, Description: "A class, state or method code being created already exists."},
			tooLarge}})

	ds = append(ds, cl.access(schema("WorkflowClassGrant", ClassGrantRow{}, "A grant on a class."),
		input("WorkflowClassGrantInput", ClassGrantInput{}),
		schema("WorkflowClassBits", ClassBits{}, "The rights of a user on a class."),
		" The same user's entries on the methods of the class, and of the classes below when recursive, are rewritten: "+
			"when the mask allows create or update, execute and enabled are allowed and visible follows the visible flag of the method; "+
			"otherwise, including mask 0, a method with that flag keeps or gets an entry with visible only, and a method without it loses its entry.")...)

	sta := nounOf(states.Prefix, "states", "a state", "states")
	ds = append(ds, sta.writable(schema("WorkflowState", StateRow{}, "A state of a class."),
		input("WorkflowStateInput", StateInput{}), input("WorkflowStatePatch", StatePatch{}),
		map[string]string{"label": "string"}, "",
		" The methods of the state and the transitions from and into it are deleted with it.",
		"The state is still in use.")...)

	me := nounOf(methods.Prefix, "methods", "a method", "methods")
	ds = append(ds, me.writable(schema("WorkflowMethod", MethodRow{}, "A method of a class, with the caller's rights on it."),
		input("WorkflowMethodInput", MethodInput{}), input("WorkflowMethodPatch", MethodPatch{}),
		nil, " Only methods on which the caller, or a group of the caller, has a rights entry are seen.",
		" Its transitions and rights entries are deleted with it.",
		"The method is still in use.")...)
	ds = append(ds, me.access(schema("WorkflowMethodGrant", MethodGrantRow{}, "A grant on a method."),
		input("WorkflowMethodGrantInput", MethodGrantInput{}),
		schema("WorkflowMethodBits", MethodBits{}, "The rights of a user on a method."), "")...)

	tr := nounOf(transitions.Prefix, "transitions", "a transition", "transitions")
	ds = append(ds, tr.writable(schema("WorkflowTransition", TransitionRow{}, "A transition between states."),
		input("WorkflowTransitionInput", TransitionInput{}), input("WorkflowTransitionPatch", TransitionPatch{}),
		nil, "", "", "")...)

	ev := nounOf(events.Prefix, "events", "an event", "events")
	ds = append(ds, ev.writable(schema("WorkflowEvent", EventRow{}, "An event handler of a class."),
		input("WorkflowEventInput", EventInput{}), input("WorkflowEventPatch", EventPatch{}),
		map[string]string{"label": "string", "enabled": "boolean"}, "", "", "")...)

	return ds
}
