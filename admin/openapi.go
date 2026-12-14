package admin

import (
	"github.com/apostoldevel/go-platform/lib/openapi"
)

// Locale is a row of the view api.locale: a language of the texts.
type Locale struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the locale."`
	Code        string  `json:"code" doc:"Code of the locale."`
	Name        string  `json:"name" doc:"Name of the locale."`
	Description *string `json:"description" doc:"Description of the locale."`
}

// UserRow is a row of the view api.user: an account with its profile in the
// session's scope.
type UserRow struct {
	ID                string  `json:"id" format:"uuid" doc:"Identifier of the user."`
	Username          string  `json:"username" doc:"Login."`
	Name              string  `json:"name" doc:"Full name."`
	GivenName         *string `json:"given_name" doc:"Given name."`
	FamilyName        *string `json:"family_name" doc:"Family name."`
	PatronymicName    *string `json:"patronymic_name" doc:"Patronymic name."`
	Email             *string `json:"email" doc:"E-mail address."`
	EmailVerified     *bool   `json:"email_verified" doc:"The e-mail address is verified."`
	Phone             *string `json:"phone" doc:"Phone number."`
	PhoneVerified     *bool   `json:"phone_verified" doc:"The phone number is verified."`
	SessionLimit      int32   `json:"session_limit" doc:"Limit of sessions of the profile."`
	Created           string  `json:"created" format:"date-time" doc:"Time the account was created."`
	Locale            string  `json:"locale" format:"uuid" doc:"Default locale."`
	LocaleCode        string  `json:"locale_code" doc:"Code of the default locale."`
	Area              string  `json:"area" format:"uuid" doc:"Default area."`
	AreaCode          string  `json:"area_code" doc:"Code of the default area."`
	Interface         string  `json:"interface" format:"uuid" doc:"Default interface."`
	InterfaceCode     string  `json:"interface_code" doc:"Code of the default interface."`
	Description       *string `json:"description" doc:"Description."`
	Picture           *string `json:"picture" doc:"Picture of the profile."`
	PasswordChange    bool    `json:"passwordchange" doc:"The password has to be changed."`
	PasswordNotChange bool    `json:"passwordnotchange" doc:"The user may not change the password."`
	System            bool    `json:"system" doc:"A system account."`
	Readonly          bool    `json:"readonly" doc:"A built-in or service account, protected from changes."`
	Status            int32   `json:"status" doc:"Status of the account as a bit mask: 1 open, 2 active, 4 locked, 8 expired."`
	StatusText        string  `json:"statustext" doc:"The status in words."`
	State             int32   `json:"state" doc:"Where the user is online from, as a bit mask: 1 external, 2 local, 4 trusted."`
	StateText         string  `json:"statetext" doc:"The state in words."`
	LockDate          *string `json:"lock_date" format:"date-time" doc:"Time the account was locked."`
	ExpiryDate        *string `json:"expiry_date" format:"date-time" doc:"Time the account expires."`
	LcIP              *string `json:"lc_ip" doc:"Last client IP address."`
	InputCount        int32   `json:"input_count" doc:"Number of sign-ins."`
	InputLast         *string `json:"input_last" format:"date-time" doc:"Time of the last sign-in."`
	InputError        int32   `json:"input_error" doc:"Failed sign-ins counted now."`
	InputErrorLast    *string `json:"input_error_last" format:"date-time" doc:"Time of the last failed sign-in."`
	InputErrorAll     int32   `json:"input_error_all" doc:"Failed sign-ins in all."`
	Scope             string  `json:"scope" format:"uuid" doc:"Scope of the profile."`
	ScopeCode         string  `json:"scope_code" doc:"Code of the scope."`
	ScopeName         string  `json:"scope_name" doc:"Name of the scope."`
	ScopeDescription  *string `json:"scope_description" doc:"Description of the scope."`
}

// GroupRow is a row of the view api.group.
type GroupRow struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the group."`
	Username    string  `json:"username" doc:"Code of the group."`
	Name        string  `json:"name" doc:"Name of the group."`
	Description *string `json:"description" doc:"Description of the group."`
	System      bool    `json:"system" doc:"A system group."`
}

// AreaRow is a row of the view api.area: a node of the tree of areas.
type AreaRow struct {
	ID               string  `json:"id" format:"uuid" doc:"Identifier of the area."`
	Parent           *string `json:"parent" format:"uuid" doc:"The area above, or null."`
	Level            int32   `json:"level" doc:"Depth in the tree."`
	Sequence         int32   `json:"sequence" doc:"Order among the siblings."`
	Type             string  `json:"type" format:"uuid" doc:"Type of the area."`
	TypeCode         string  `json:"typecode" doc:"Code of the type."`
	TypeName         *string `json:"typename" doc:"Name of the type."`
	Scope            string  `json:"scope" format:"uuid" doc:"Scope of the area."`
	ScopeCode        string  `json:"scopecode" doc:"Code of the scope."`
	ScopeName        string  `json:"scopename" doc:"Name of the scope."`
	ScopeDescription *string `json:"scopedescription" doc:"Description of the scope."`
	Code             string  `json:"code" doc:"Code of the area."`
	Name             string  `json:"name" doc:"Name of the area."`
	Description      *string `json:"description" doc:"Description of the area."`
	ValidFromDate    string  `json:"validfromdate" format:"date-time" doc:"Start of validity."`
	ValidToDate      string  `json:"validtodate" format:"date-time" doc:"End of validity."`
	SortList         []int64 `json:"sortlist" doc:"Sort key, one number per depth from the root down to the area: each is the rank among all areas of that depth, not the sequence. Sorting by it gives tree order."`
}

// InterfaceRow is a row of the view api.interface.
type InterfaceRow struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the interface."`
	Code        string  `json:"code" doc:"Code of the interface."`
	Name        string  `json:"name" doc:"Name of the interface."`
	Description *string `json:"description" doc:"Description of the interface."`
}

// AreaTypeRow is a row of the view api.area_type.
type AreaTypeRow struct {
	ID   string  `json:"id" format:"uuid" doc:"Identifier of the type."`
	Code string  `json:"code" doc:"Code of the type."`
	Name *string `json:"name" doc:"Name of the type."`
}

// SessionRow is a row of the view api.session.
type SessionRow struct {
	Code         string  `json:"code" doc:"Code of the session."`
	UserID       string  `json:"userid" format:"uuid" doc:"User the session acts as."`
	SUID         string  `json:"suid" format:"uuid" doc:"User who signed in."`
	Username     string  `json:"username" doc:"Login of the user."`
	Name         string  `json:"name" doc:"Full name of the user."`
	Locale       string  `json:"locale" format:"uuid" doc:"Locale of the session."`
	Area         string  `json:"area" format:"uuid" doc:"Area of the session."`
	Interface    string  `json:"interface" format:"uuid" doc:"Interface of the session."`
	Created      string  `json:"created" format:"date-time" doc:"Time the session was opened."`
	Updated      string  `json:"updated" format:"date-time" doc:"Time the session was last updated."`
	InputLast    *string `json:"input_last" format:"date-time" doc:"Time of the user's last sign-in."`
	Host         *string `json:"host" doc:"IP address of the session."`
	LcIP         *string `json:"lc_ip" doc:"Last client IP address of the user."`
	Status       int32   `json:"status" doc:"Status of the account as a bit mask."`
	StatusText   string  `json:"statustext" doc:"The status in words."`
	State        int32   `json:"state" doc:"Online state as a bit mask."`
	StateText    string  `json:"statetext" doc:"The state in words."`
	SessionLimit int32   `json:"session_limit" doc:"Limit of sessions of the profile."`
	System       bool    `json:"system" doc:"The user is a system account."`
}

// GroupRef is a group a user belongs to.
type GroupRef struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the group."`
	Username    string  `json:"username" doc:"Code of the group."`
	Name        string  `json:"name" doc:"Name of the group."`
	Description *string `json:"description" doc:"Description of the group."`
}

// GroupMemberRow is a member of a group.
type GroupMemberRow struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the member."`
	Username    string  `json:"username" doc:"Login."`
	Name        string  `json:"name" doc:"Full name."`
	Email       *string `json:"email" doc:"E-mail address."`
	Phone       *string `json:"phone" doc:"Phone number."`
	Description *string `json:"description" doc:"Description."`
}

// MemberRow is a member of an area or of an interface: a user or a group.
type MemberRow struct {
	ID          string  `json:"id" format:"uuid" doc:"Identifier of the member."`
	Type        string  `json:"type" enum:"U,G" doc:"U for a user, G for a group."`
	Username    string  `json:"username" doc:"Login of the user or code of the group."`
	Name        string  `json:"name" doc:"Name."`
	Description *string `json:"description" doc:"Description."`
}

// UserInput is the body of POST /users and PATCH /users/{id}.
type UserInput struct {
	Username          *string `json:"username" required:"create" doc:"Login. Not empty."`
	Password          *string `json:"password" doc:"Password."`
	Name              *string `json:"name" doc:"Full name."`
	Phone             *string `json:"phone" doc:"Phone number."`
	Email             *string `json:"email" doc:"E-mail address."`
	Description       *string `json:"description" doc:"Description."`
	PasswordChange    *bool   `json:"passwordchange" doc:"The password has to be changed; true on a new account unless said otherwise."`
	PasswordNotChange *bool   `json:"passwordnotchange" doc:"The user may not change the password; false on a new account unless said otherwise."`
}

// UserPatchInput is UserInput with nothing required.
type UserPatchInput struct {
	Username          *string `json:"username" doc:"Login. Not empty."`
	Password          *string `json:"password" doc:"New password; an empty one changes nothing."`
	Name              *string `json:"name" doc:"Full name. Not empty."`
	Phone             *string `json:"phone" doc:"Phone number; an empty string clears it."`
	Email             *string `json:"email" doc:"E-mail address; an address that is set cannot be emptied."`
	Description       *string `json:"description" doc:"Description; an empty string clears it."`
	PasswordChange    *bool   `json:"passwordchange" doc:"The password has to be changed."`
	PasswordNotChange *bool   `json:"passwordnotchange" doc:"The user may not change the password."`
}

// ProfileInput is the body of PATCH /users/{id}/profile.
type ProfileInput struct {
	FamilyName     *string `json:"family_name" doc:"Family name."`
	GivenName      *string `json:"given_name" doc:"Given name."`
	PatronymicName *string `json:"patronymic_name" doc:"Patronymic name."`
	Locale         *string `json:"locale" doc:"Code of the default locale; a code that names nothing changes nothing."`
	Area           *string `json:"area" doc:"Code of the default area in the session's scope; a code that names nothing changes nothing."`
	Interface      *string `json:"interface" doc:"Code of the default interface; a code that names nothing changes nothing."`
	Picture        *string `json:"picture" doc:"Picture of the profile."`
}

// GroupInput is the body of POST /groups.
type GroupInput struct {
	Username    *string `json:"username" required:"create" doc:"Code of the group. Not empty."`
	Name        *string `json:"name" doc:"Name of the group."`
	Description *string `json:"description" doc:"Description of the group."`
}

// GroupPatchInput is GroupInput with nothing required.
type GroupPatchInput struct {
	Username    *string `json:"username" doc:"Code of the group. Not empty."`
	Name        *string `json:"name" doc:"Name of the group."`
	Description *string `json:"description" doc:"Description of the group."`
}

// AreaInput is the body of POST /areas.
type AreaInput struct {
	Parent        *string `json:"parent" format:"uuid" doc:"The area to put it under; the root when absent."`
	Type          *string `json:"type" format:"uuid" doc:"Type of the area; the default type when absent."`
	Scope         *string `json:"scope" format:"uuid" doc:"Scope; the session's own when absent."`
	Code          *string `json:"code" required:"create" doc:"Code, unique in the scope. Not empty."`
	Name          *string `json:"name" doc:"Name."`
	Description   *string `json:"description" doc:"Description."`
	Sequence      *int    `json:"sequence" doc:"Order among the siblings; when parent is given, absent or 0 puts the area last."`
	ValidFromDate *string `json:"valid_from_date" doc:"Not applied on create: change it with PATCH."`
	ValidToDate   *string `json:"valid_to_date" doc:"Not applied on create: change it with PATCH."`
}

// AreaPatchInput is the body of PATCH /areas/{id}.
type AreaPatchInput struct {
	Parent        *string `json:"parent" format:"uuid" doc:"The area above. It may not be one below this area."`
	Type          *string `json:"type" format:"uuid" doc:"Type of the area."`
	Scope         *string `json:"scope" format:"uuid" doc:"Scope."`
	Code          *string `json:"code" doc:"Code, unique in the scope. Not empty."`
	Name          *string `json:"name" doc:"Name."`
	Description   *string `json:"description" doc:"Description; an empty string clears it."`
	Sequence      *int    `json:"sequence" doc:"Order among the siblings."`
	ValidFromDate *string `json:"valid_from_date" doc:"Start of validity, date and time."`
	ValidToDate   *string `json:"valid_to_date" doc:"End of validity, date and time."`
}

// InterfaceInput is the body of POST /interfaces.
type InterfaceInput struct {
	Code        *string `json:"code" required:"create" doc:"Code of the interface. Not empty."`
	Name        *string `json:"name" doc:"Name of the interface."`
	Description *string `json:"description" doc:"Description of the interface."`
}

// InterfacePatchInput is InterfaceInput with nothing required.
type InterfacePatchInput struct {
	Code        *string `json:"code" doc:"Code of the interface. Not empty."`
	Name        *string `json:"name" doc:"Name of the interface."`
	Description *string `json:"description" doc:"Description; an empty string clears it."`
}

// PasswordChangeInput is the body of the change-password action.
type PasswordChangeInput struct {
	Old *string `json:"old" required:"create" doc:"The user's current password."`
	New *string `json:"new" required:"create" doc:"The new password."`
}

// MemberInput names what a membership is made with.
type MemberInput struct {
	ID *string `json:"id" format:"uuid" required:"create" doc:"Identifier."`
}

// IPTableInput is the body of PUT /users/{id}/iptable.
type IPTableInput struct {
	Allow []string `json:"allow" doc:"Addresses allowed: a single address (192.168.1.1), a range (10.0.0.1-10.0.0.5) or a wildcard (192.168.*.*); not CIDR."`
	Deny  []string `json:"deny" doc:"Addresses denied, written the same way."`
}

const (
	adminOnly   = " Administrators only."
	etagDesc    = "Weak ETag of the row: a digest of it."
	fieldsAdmin = "Comma-separated properties to return; the others are left out of each item. A name the row has not is ignored."
)

// collectionDoc is what differs between the four writable collections.
type collectionDoc struct {
	prefix, tag, one, many string
	row, in, patch         openapi.Schema
	createNote, patchNote  string
	deleteNote             string
}

// Operations is the module's description of its routes.
func (m *module) Operations() []openapi.Operation { return openapi.Docs(m.docs()...) }

var _ openapi.Documented = (*module)(nil)

func input(name, desc string, v any) openapi.Schema {
	return openapi.Schema{Name: name, Value: v, Mode: openapi.Create, Description: desc}
}

func listParams() []openapi.Param {
	ps := openapi.ListParams()
	for i := range ps {
		if ps[i].Name == "fields" {
			ps[i].Description = fieldsAdmin
		}
	}
	return ps
}

func tooLarge() openapi.Response {
	return openapi.Response{Status: "413", Problem: true, Description: "The body is over 1 MiB."}
}

func noContent(desc string) []openapi.Response {
	return []openapi.Response{{Status: "204", Description: desc + " No body."}}
}

func etagHeader() openapi.Header {
	return openapi.Header{Name: "ETag", Description: etagDesc, Schema: openapi.String}
}

func ifMatch() openapi.Param {
	return openapi.Param{Name: "If-Match", In: "header", Required: true, Schema: openapi.String,
		Description: "The ETag of the row as read; * matches any current row. Without it the answer is 428 and the body is not read."}
}

func preconditions() []openapi.Response {
	return []openapi.Response{
		{Status: "412", Problem: true, Description: "The row changed since it was read: If-Match is no longer its ETag."},
		{Status: "428", Problem: true, Description: "No If-Match header."},
	}
}

// writable describes list, get, create, update and delete of a collection.
func writable(c collectionDoc) []openapi.Doc {
	p := c.prefix
	id := openapi.PathID("id", "Identifier of the "+c.one+".")
	badID := "The id is not a UUID."
	notFound := "There is no such " + c.one + ", or it is not shown to this session."
	// name is not checked by the handler, only required by the database on a new row
	createSchema := map[string]any{"allOf": []any{c.in, map[string]any{"type": "object", "required": []any{"name"},
		"properties": map[string]any{"name": openapi.String}}}}
	return []openapi.Doc{
		{Method: "GET", Path: p, ID: c.tag + "_list", Tag: c.tag, Administrative: true,
			Summary:     "List " + c.many,
			Description: "Filtered, sorted and paged; total counts the rows of the same selection before paging." + adminOnly,
			Params:      listParams(),
			OK:          openapi.OK200("The page.", openapi.Page(c.row)),
			Bad:         "A bad filter, sort, fields or page value, or a query parameter the list does not know."},
		{Method: "GET", Path: p + "/{id}", ID: c.tag + "_get", Tag: c.tag, Administrative: true,
			Summary:     "Get one of the " + c.many,
			Description: "The answer carries an ETag and honours If-None-Match." + adminOnly,
			Params: []openapi.Param{id, {Name: "If-None-Match", In: "header", Schema: openapi.String,
				Description: "The ETag of the copy the client holds: when it is current the answer is 304 with no body."}},
			OK:       []openapi.Response{{Status: "200", Description: "The row.", Schema: c.row, Headers: []openapi.Header{etagHeader()}}},
			Bad:      badID,
			NotFound: notFound,
			Extra:    []openapi.Response{{Status: "304", Description: "The row has not changed since If-None-Match. No body.", Headers: []openapi.Header{etagHeader()}}}},
		{Method: "POST", Path: p, ID: c.tag + "_create", Tag: c.tag, Administrative: true,
			Summary:     "Create one of the " + c.many,
			Description: c.createNote + " One request is one transaction; the answer is the new row." + adminOnly,
			Params:      []openapi.Param{{Name: "Idempotency-Key", In: "header", Schema: openapi.String, Description: openapi.IdempotencyKeyDescription}},
			Body:        &openapi.Body{Required: true, Schema: createSchema},
			OK: []openapi.Response{{Status: "201", Description: "Created.", Schema: c.row, Headers: []openapi.Header{
				{Name: "Location", Description: "Path of the new row.", Schema: openapi.String}, etagHeader()}}},
			Bad: "No body, an unknown key, a value of the wrong type, a required value missing or empty, an Idempotency-Key that is too long, or a value the database refuses (a login, a group code or an area code already taken among them).",
			Extra: []openapi.Response{
				{Status: "409", Problem: true, Description: "Idempotency-Key reused with a different body or still in progress, or a value that must be unique is taken."},
				tooLarge()}},
		{Method: "PATCH", Path: p + "/{id}", ID: c.tag + "_update", Tag: c.tag, Administrative: true,
			Summary:     "Change one of the " + c.many,
			Description: "The given keys change; an absent key and an explicit null both keep the value. If-Match is required." + c.patchNote + adminOnly,
			Params:      []openapi.Param{id, ifMatch()},
			Body:        &openapi.Body{Required: false, Schema: c.patch},
			OK:          []openapi.Response{{Status: "200", Description: "The row after the change.", Schema: c.row, Headers: []openapi.Header{etagHeader()}}},
			Bad:         "The id is not a UUID, an unknown key, a value of the wrong type, an empty required value, or a value the database refuses.",
			NotFound:    notFound,
			Extra: append(preconditions(),
				openapi.Response{Status: "409", Problem: true, Description: "A value that must be unique is taken."},
				tooLarge())},
		{Method: "DELETE", Path: p + "/{id}", ID: c.tag + "_delete", Tag: c.tag, Administrative: true,
			Summary:     "Delete one of the " + c.many,
			Description: c.deleteNote + adminOnly,
			Params:      []openapi.Param{id},
			OK:          noContent("Deleted."),
			Bad:         "The id is not a UUID, or the database refuses the deletion.",
			NotFound:    notFound,
			Extra:       []openapi.Response{{Status: "409", Problem: true, Description: "The row is still referred to."}}},
	}
}

// members describes the members of a group, an area or an interface.
func members(prefix, tag, one string, row openapi.Schema, in openapi.Schema, what string) []openapi.Doc {
	p := prefix + "/{id}/members"
	id := openapi.PathID("id", "Identifier of the "+one+".")
	return []openapi.Doc{
		{Method: "GET", Path: p, ID: tag + "_members_list", Tag: tag, Administrative: true,
			Summary:     "List the members of one of the " + tag,
			Description: "The direct members, not paged." + adminOnly,
			Params:      []openapi.Param{id},
			OK:          openapi.OK200("The members.", openapi.Array(row)),
			Bad:         "The id is not a UUID.",
			NotFound:    "There is no such " + one + ", or it is not shown to this session."},
		{Method: "POST", Path: p, ID: tag + "_members_add", Tag: tag, Administrative: true,
			Summary:     "Add a member to one of the " + tag,
			Description: "The body names " + what + ". Adding a member twice changes nothing." + adminOnly,
			Params:      []openapi.Param{id},
			Body:        &openapi.Body{Required: true, Schema: in},
			OK:          noContent("Added."),
			Bad:         "No body, an unknown key, an id that is not a UUID or names nothing that can be joined, or a refusal of the database.",
			Extra:       []openapi.Response{tooLarge()}},
		{Method: "DELETE", Path: p + "/{uid}", ID: tag + "_members_remove", Tag: tag, Administrative: true,
			Summary:     "Remove a member from one of the " + tag,
			Description: "Removing what is not a member changes nothing and is answered 204 as well." + adminOnly,
			Params:      []openapi.Param{id, openapi.PathID("uid", "Identifier of the member.")},
			OK:          noContent("Removed."),
			Bad:         "An id is not a UUID, or the database refuses the removal."},
	}
}

// userMembership describes the groups, areas or interfaces of a user.
func userMembership(path, one string, row openapi.Schema, in openapi.Schema, listNote string) []openapi.Doc {
	p := users.Prefix + "/{id}/" + path
	id := openapi.PathID("id", "Identifier of the user.")
	return []openapi.Doc{
		{Method: "GET", Path: p, ID: "users_" + path + "_list", Tag: "users", Administrative: true,
			Summary:     "List the " + path + " of a user",
			Description: listNote + " Not paged." + adminOnly,
			Params:      []openapi.Param{id},
			OK:          openapi.OK200("The "+path+".", openapi.Array(row)),
			Bad:         "The id is not a UUID.",
			NotFound:    "There is no such user, or it is not shown to this session."},
		{Method: "POST", Path: p, ID: "users_" + path + "_add", Tag: "users", Administrative: true,
			Summary:     "Add a user to one of the " + path,
			Description: "The body names the " + one + ". Adding twice changes nothing." + adminOnly,
			Params:      []openapi.Param{id},
			Body:        &openapi.Body{Required: true, Schema: in},
			OK:          noContent("Added."),
			Bad:         "No body, an unknown key, an id that is not a UUID or names nothing that can be joined, or a refusal of the database.",
			Extra:       []openapi.Response{tooLarge()}},
		{Method: "DELETE", Path: p + "/{gid}", ID: "users_" + path + "_remove", Tag: "users", Administrative: true,
			Summary:     "Remove a user from one of the " + path,
			Description: "Removes a direct membership. Removing one that does not exist changes nothing and is answered 204 as well." + adminOnly,
			Params:      []openapi.Param{id, openapi.PathID("gid", "Identifier of the "+one+".")},
			OK:          noContent("Removed."),
			Bad:         "An id is not a UUID, or the database refuses the removal."},
	}
}

func (m *module) docs() []openapi.Doc {
	row := func(name, desc string, v any) openapi.Schema {
		return openapi.Schema{Name: name, Value: v, Mode: openapi.Row, Description: desc}
	}
	userRow := row("AdminUser", "A user account with its profile. In a list answered with `fields`, only the named properties are present.", UserRow{})
	groupRow := row("AdminGroup", "A group of users. In a list answered with `fields`, only the named properties are present.", GroupRow{})
	areaRow := row("AdminArea", "A node of the tree of areas. In a list answered with `fields`, only the named properties are present.", AreaRow{})
	ifaceRow := row("AdminInterface", "An interface users are assigned to. In a list answered with `fields`, only the named properties are present.", InterfaceRow{})
	typeRow := row("AreaType", "A type of area.", AreaTypeRow{})
	sessionRow := row("AdminSession", "A session. In a list answered with `fields`, only the named properties are present.", SessionRow{})
	groupRef := row("UserGroup", "A group a user belongs to.", GroupRef{})
	groupMember := row("GroupMember", "A member of a group.", GroupMemberRow{})
	member := row("Member", "A member of an area or of an interface.", MemberRow{})

	bodyNote := " A key the schema does not name is refused with 400."
	ref := input("MemberInput", "What the membership is made with."+bodyNote, MemberInput{})

	cs := []collectionDoc{
		{prefix: users.Prefix, tag: "users", one: "user", many: "users", row: userRow,
			in:         input("UserInput", "A new account."+bodyNote, UserInput{}),
			patch:      input("UserPatch", "Changes of an account."+bodyNote, UserPatchInput{}),
			createNote: "username and name are required. Without a password the database generates one, which is not given out.",
			patchNote:  " Setting a password ends the user's other sessions. System and protected accounts refuse some changes.",
			deleteNote: "Deletes the account with its memberships and sessions. The caller's own account and a system account cannot be deleted."},
		{prefix: groups.Prefix, tag: "groups", one: "group", many: "groups", row: groupRow,
			in:         input("GroupInput", "A new group."+bodyNote, GroupInput{}),
			patch:      input("GroupPatch", "Changes of a group."+bodyNote, GroupPatchInput{}),
			createNote: "username (the code) and name are required.",
			patchNote:  " A built-in group cannot be changed, and a system group cannot be renamed.",
			deleteNote: "Deletes the group, the memberships of its members and its own links to areas and interfaces. A system group cannot be deleted; while the group is a member of another group the answer is 409."},
		{prefix: areas.Prefix, tag: "areas", one: "area", many: "areas", row: areaRow,
			in:         input("AreaInput", "A new area."+bodyNote, AreaInput{}),
			patch:      input("AreaPatch", "Changes of an area."+bodyNote, AreaPatchInput{}),
			createNote: "code and name are required. valid_from_date and valid_to_date are not applied on create.",
			patchNote:  "",
			deleteNote: "Deletes the area."},
		{prefix: interfaces.Prefix, tag: "interfaces", one: "interface", many: "interfaces", row: ifaceRow,
			in:         input("InterfaceInput", "A new interface."+bodyNote, InterfaceInput{}),
			patch:      input("InterfacePatch", "Changes of an interface."+bodyNote, InterfacePatchInput{}),
			createNote: "code and name are required.",
			patchNote:  "",
			deleteNote: "Deletes the interface."},
	}
	var out []openapi.Doc
	for _, c := range cs {
		out = append(out, writable(c)...)
	}

	out = append(out, members(groups.Prefix, "groups", "group", groupMember, ref, "the user")...)
	out = append(out, members(areas.Prefix, "areas", "area", member, ref, "the user (or group)")...)
	out = append(out, members(interfaces.Prefix, "interfaces", "interface", member, ref, "the user (or group)")...)

	userID := openapi.PathID("id", "Identifier of the user.")
	noUser := "There is no such user, or it is not shown to this session."
	iptableRow := openapi.Obj("The addresses a user may and may not sign in from.", map[string]any{
		"allow": openapi.Array(openapi.String), "deny": openapi.Array(openapi.String)})

	out = append(out,
		openapi.Doc{Method: "PATCH", Path: users.Prefix + "/{id}/profile", ID: "users_profile_update", Tag: "users", Administrative: true,
			Summary:     "Change the profile of a user",
			Description: "The profile in the session's scope. The given keys change; an absent key and an explicit null both keep the value. If-Match is required: the ETag of the user." + adminOnly,
			Params:      []openapi.Param{userID, ifMatch()},
			Body:        &openapi.Body{Required: false, Schema: input("UserProfilePatch", "Changes of a profile."+bodyNote, ProfileInput{})},
			OK:          []openapi.Response{{Status: "200", Description: "The user after the change.", Schema: userRow, Headers: []openapi.Header{etagHeader()}}},
			Bad:         "The id is not a UUID, an unknown key, a value of the wrong type, or a value the database refuses.",
			NotFound:    noUser,
			Extra:       append(preconditions(), tooLarge())},
		openapi.Doc{Method: "POST", Path: users.Prefix + "/{id}/actions/{action}", ID: "users_action", Tag: "users", Administrative: true,
			Summary: "Lock, unlock or change the password of a user",
			Description: "lock and unlock read no body and answer the user. change-password takes {old, new}, checks the old password of that user and answers 204; it ends the user's other sessions. " +
				"If-Match is not read." + adminOnly,
			Params: []openapi.Param{userID, {Name: "action", In: "path", Required: true,
				Schema: map[string]any{"type": "string", "enum": []any{"lock", "unlock", "change-password"}}, Description: "The action."}},
			Body: &openapi.Body{Description: "Read by change-password only, which requires it.",
				Schema: input("UserPasswordChange", "The old and the new password, both not empty."+bodyNote, PasswordChangeInput{})},
			OK: []openapi.Response{
				{Status: "200", Description: "lock, unlock: the user after the action.", Schema: userRow, Headers: []openapi.Header{etagHeader()}},
				{Status: "204", Description: "change-password: changed. No body."}},
			Bad:      "The id is not a UUID; for change-password, an unknown key, a missing or empty password, a wrong old password, an unknown user, or a refusal of the database.",
			NotFound: "No such action; for lock and unlock also no such user.",
			Extra:    []openapi.Response{tooLarge()}},
		openapi.Doc{Method: "GET", Path: users.Prefix + "/{id}/iptable", ID: "users_iptable_get", Tag: "users", Administrative: true,
			Summary:     "Get the address lists of a user",
			Description: "The allowed and the denied addresses; an empty array where there are none." + adminOnly,
			Params:      []openapi.Param{userID},
			OK:          openapi.OK200("The lists.", iptableRow),
			Bad:         "The id is not a UUID.",
			NotFound:    noUser},
		openapi.Doc{Method: "PUT", Path: users.Prefix + "/{id}/iptable", ID: "users_iptable_set", Tag: "users", Administrative: true,
			Summary:     "Replace the address lists of a user",
			Description: "Both lists are replaced: an absent or empty list is cleared, and so are both when there is no body. The answer repeats the lists as sent." + adminOnly,
			Params:      []openapi.Param{userID},
			Body:        &openapi.Body{Schema: input("UserIPTableInput", "The new lists."+bodyNote, IPTableInput{})},
			OK:          openapi.OK200("The lists as sent.", iptableRow),
			Bad:         "The id is not a UUID, an unknown key, a value of the wrong type, or an address the database cannot read.",
			NotFound:    noUser,
			Extra:       []openapi.Response{tooLarge()}},
		openapi.Doc{Method: "GET", Path: users.Prefix + "/{id}/memberships", ID: "users_memberships_list", Tag: "users", Administrative: true,
			Summary:     "List the memberships of a user",
			Description: "The groups the user belongs to, the same rows as GET .../groups. Areas and interfaces have their own routes. Not paged." + adminOnly,
			Params:      []openapi.Param{userID},
			OK:          openapi.OK200("The groups.", openapi.Array(groupRef)),
			Bad:         "The id is not a UUID.",
			NotFound:    noUser},
	)
	out = append(out, userMembership("groups", "group", groupRef, ref, "The groups the user belongs to.")...)
	out = append(out, userMembership("areas", "area", areaRow, ref,
		"The areas open to the user, directly or through a group, with the areas below them.")...)
	out = append(out, userMembership("interfaces", "interface", ifaceRow, ref,
		"The interfaces open to the user, directly or through a group.")...)

	areaID := openapi.PathID("id", "Identifier of the area.")
	out = append(out,
		openapi.Doc{Method: "POST", Path: areas.Prefix + "/{id}/actions/{action}", ID: "areas_action", Tag: "areas", Administrative: true,
			Summary:     "Delete an area if it can be deleted",
			Description: "delete-safely deletes the area and, where the database refuses, answers deleted: false instead of an error. No body is read." + adminOnly,
			Params: []openapi.Param{areaID, {Name: "action", In: "path", Required: true,
				Schema: map[string]any{"type": "string", "enum": []any{"delete-safely"}}, Description: "The action."}},
			OK:       openapi.OK200("Whether the area was deleted.", openapi.Obj("The outcome.", map[string]any{"deleted": openapi.Boolean})),
			Bad:      "The id is not a UUID.",
			NotFound: "No such action, or no such area."},
		openapi.Doc{Method: "POST", Path: areas.Prefix + "/actions/clear", ID: "areas_clear", Tag: "areas", Administrative: true,
			Summary:     "Delete the areas that hold no documents",
			Description: "Deletes every area, in every scope, that no document belongs to and that the database lets go of, whatever its dates of validity; the others are left. No body is read." + adminOnly,
			OK:          openapi.OK200("The number of areas deleted.", openapi.Obj("The outcome.", map[string]any{"cleared": openapi.Integer}))},
		openapi.Doc{Method: "GET", Path: areaTypes.Prefix, ID: "area_types_list", Tag: "area-types", Administrative: true,
			Summary:     "List the types of areas",
			Description: "All of them, not paged; query parameters are not read." + adminOnly,
			OK:          openapi.OK200("The types.", openapi.Array(typeRow))},
		openapi.Doc{Method: "GET", Path: sessions.Prefix, ID: "sessions_list", Tag: "sessions", Administrative: true,
			Summary:     "List sessions",
			Description: "Filtered, sorted and paged; total counts the rows of the same selection before paging. A session is not addressed by path." + adminOnly,
			Params:      listParams(),
			OK:          openapi.OK200("The page.", openapi.Page(sessionRow)),
			Bad:         "A bad filter, sort, fields or page value, or a query parameter the list does not know."},
		openapi.Doc{Method: "GET", Path: locales.Prefix, ID: "locales_list", Tag: "locales",
			Summary:     "List locales",
			Description: "The languages the texts exist in, by code, not paged. Open to every signed-in user, not to service sessions.",
			OK:          openapi.OK200("The locales.", openapi.Array(row("Locale", "A language of the texts.", Locale{})))},
	)
	return out
}
