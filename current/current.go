// Package current is the GoAPI package of the SQL modules current and session
// (db/sql/platform/current, db/sql/platform/session): the caller's own session
// as one resource, /api/v2/me — v1 rest.current (seven reads) and rest.session
// (four writes), and the name and picture of v1 /user/profile/set
// (api.set_my_profile). GET answers {user, area, interface, locale, oper_date}
// in one object; PATCH sets any of area, interface, locale, oper_date,
// family_name, given_name, patronymic_name, picture and answers the same
// object. The session code itself is never on the wire: v2 knows it from the
// JWT; neither is a user id: the profile written is the caller's.
// POST /me/signout ends the session of the token: v1 /sign/out under a Bearer.
// The caller's own lists and password sit beside it: GET /me/areas and
// /me/interfaces (the areas and interfaces the caller may enter), GET
// /me/classes (the class tree, for any session) and POST
// /me/actions/change-password — each acts for the session's user and takes no
// user id.
package current

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/apostoldevel/go-platform/lib/rest"
	"github.com/jackc/pgx/v5"
)

// Doer runs the request transaction (pgtx.Runner in production).
type Doer = rest.Doer

// Config wires the package.
type Config struct {
	Doer   Doer
	Logger *slog.Logger
}

type module struct {
	cfg Config
	log *slog.Logger
}

const prefix = "/api/v2/me"

// signoutPath is the sign-out of the caller's own session.
const signoutPath = prefix + "/signout"

// The caller's own lists and the change of the caller's own password.
const (
	areasPath          = prefix + "/areas"
	interfacesPath     = prefix + "/interfaces"
	classesPath        = prefix + "/classes"
	changePasswordPath = prefix + "/actions/change-password"
)

// readMe is the v1 reads as one object: user, area, interface, locale — the
// first row of api.current_<x>() or null — and the scalar oper_date.
func readMe(ctx context.Context, tx pgx.Tx) (json.RawMessage, error) {
	out := map[string]json.RawMessage{}
	for _, k := range []string{"user", "area", "interface", "locale"} {
		row, err := pgtx.CallRow(ctx, tx, "current_"+k, nil)
		if errors.Is(err, pgtx.ErrNoRow) || (err == nil && row == nil) {
			row = json.RawMessage("null")
		} else if err != nil {
			return nil, err
		}
		out[k] = row
	}
	od, err := pgtx.CallRow(ctx, tx, "oper_date", nil)
	if err != nil {
		return nil, err
	}
	if od == nil {
		od = json.RawMessage("null")
	}
	out["oper_date"] = od
	return json.Marshal(out)
}

// body is what PATCH /me may set. area, interface and locale take a uuid or
// a code (the api.* overloads); oper_date is RFC 3339, null clears it. The
// four profile keys are text: absent or null leaves the value, "" empties it.
type body struct {
	Area           *string         `json:"area"`
	Interface      *string         `json:"interface"`
	Locale         *string         `json:"locale"`
	OperDate       json.RawMessage `json:"oper_date"` // "null" when given as null, nil when absent
	FamilyName     *string         `json:"family_name"`
	GivenName      *string         `json:"given_name"`
	PatronymicName *string         `json:"patronymic_name"`
	Picture        *string         `json:"picture"`
	Scope          *string         `json:"scope"` // session | profile | both: where locale, area and interface are written
}

// profile is the arguments of api.set_my_profile for the keys the body gives;
// nil when it gives none.
func (b body) profile() pgtx.Args {
	var args pgtx.Args
	for _, f := range []struct {
		name string
		v    *string
	}{{"familyname", b.FamilyName}, {"givenname", b.GivenName}, {"patronymicname", b.PatronymicName}, {"picture", b.Picture}} {
		if f.v == nil {
			continue
		}
		if args == nil {
			args = pgtx.Args{}
		}
		args[f.name] = *f.v
	}
	return args
}

// sessionCall is the api.set_session_<name> call for a uuid or a code:
// locale names them apart (pLocale uuid | pCode text); area has one name for
// both overloads, so a code goes to api.set_session_area_by_code — the one
// daemon.call can tell apart by name, and the same on the direct road;
// interface takes a uuid only (a code is refused before the database, see
// patch).
func sessionCall(name, v string) (string, pgtx.Args) {
	isID := rest.IsUUID(v)
	switch {
	case name == "locale" && isID:
		return "set_session_locale", pgtx.Args{"locale": v}
	case name == "locale":
		return "set_session_locale", pgtx.Args{"code": v}
	case name == "area" && !isID:
		return "set_session_area_by_code", pgtx.Args{"code": v}
	}
	return "set_session_" + name, pgtx.Args{name: v}
}

// New returns the package as a platform.Module.
func New(cfg Config) platform.Module {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	return &module{cfg: cfg, log: cfg.Logger}
}

func (m *module) Name() string       { return "current" }
func (m *module) Prefixes() []string { return []string{prefix} }

// Routes registers the resource on the shared mux.
func (m *module) Routes(mux *http.ServeMux) {
	rest.Handle(mux, "GET "+prefix, m.get)
	rest.Handle(mux, "PATCH "+prefix, m.patch)
	rest.Handle(mux, "POST "+signoutPath, m.signout)
	rest.Handle(mux, "GET "+areasPath, rest.CallRowsHandler(m.cfg.Doer, m.log, "my_member_area", nil))
	rest.Handle(mux, "GET "+interfacesPath, rest.CallRowsHandler(m.cfg.Doer, m.log, "my_member_interface", nil))
	rest.Handle(mux, "GET "+classesPath, rest.CallRowsOf(m.cfg.Doer, m.log, "class", classArgs), "parent")
	rest.Handle(mux, "POST "+changePasswordPath, m.changePassword)
}

// classArgs is the parent of GET /me/classes: a UUID, or none for the whole
// tree from its roots. api.class(pParent) has no default, so the key is
// always sent — null reads the roots.
func classArgs(r *http.Request) (pgtx.Args, error) {
	parent := r.URL.Query().Get("parent")
	if parent == "" {
		return pgtx.Args{"parent": nil}, nil
	}
	if !rest.IsUUID(parent) {
		return nil, problem.New(400, "validation", "Bad request", "parent must be a UUID")
	}
	return pgtx.Args{"parent": parent}, nil
}

// passwordBody is what POST /me/actions/change-password takes.
type passwordBody struct {
	Old *string `json:"old"`
	New *string `json:"new"`
}

// changePassword is POST /me/actions/change-password {old, new}: the
// caller's own password, by api.change_my_password — no user id on the wire
// or in the function. The old password is checked by the database; the
// answer is 204, and the journal keeps the body with both values hidden.
func (m *module) changePassword(w http.ResponseWriter, r *http.Request) {
	var b passwordBody
	raw, err := rest.ReadBody(r, &b)
	if err == nil && (b.Old == nil || *b.Old == "" || b.New == nil || *b.New == "") {
		err = problem.New(400, "validation", "Bad request", "old and new passwords are required")
	}
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	if err := m.cfg.Doer.Do(r.Context(), platform.SessionOf(r), rest.ReqOf(r, 204, rest.Redact(raw, "old", "new")), func(ctx context.Context, tx pgx.Tx) error {
		_, err := pgtx.Call(ctx, tx, "change_my_password", pgtx.Args{"oldpass": *b.Old, "newpass": *b.New})
		return err
	}); err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// signoutBody is what POST /me/signout may carry; the body itself is optional.
type signoutBody struct {
	CloseAll *bool `json:"close_all"`
}

// signout closes the session the Bearer token was verified for and revokes
// its tokens (close_all: every session of the user) — pgtx.SignOut, the one
// call daemon.call cannot make; the same transaction ends the request as 204.
// The token is dead afterwards: the next request with it is 401.
func (m *module) signout(w http.ResponseWriter, r *http.Request) {
	var b signoutBody
	raw, err := rest.ReadBody(r, &b)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	closeAll := b.CloseAll != nil && *b.CloseAll
	if err := m.cfg.Doer.Do(r.Context(), platform.SessionOf(r), rest.ReqOf(r, 204, raw), func(ctx context.Context, tx pgx.Tx) error {
		return pgtx.SignOut(ctx, tx, closeAll)
	}); err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *module) get(w http.ResponseWriter, r *http.Request) {
	var row json.RawMessage
	if err := m.cfg.Doer.Do(r.Context(), platform.SessionOf(r), rest.ReqOf(r, 200, nil), func(ctx context.Context, tx pgx.Tx) error {
		var err error
		row, err = readMe(ctx, tx)
		return err
	}); err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	rest.WriteJSON(w, 200, row)
}

// patch is PATCH /me: the body is decided first (nothing to set is 400),
// then, with scope, locale/area/interface go in one api.set_my_settings call
// (session, profile or both), otherwise by api.set_session_<x>; every present field — the session's, then the profile's — is set in the
// one transaction and the whole object is read back: the answer is what GET
// would say next.
func (m *module) patch(w http.ResponseWriter, r *http.Request) {
	var b body
	raw, err := rest.ReadBody(r, &b)
	if err == nil && len(raw) == 0 {
		err = problem.New(400, "validation", "Bad request", "a JSON body is required")
	}
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	// encoding/json drops an explicit null into a nil pointer — presence is read from the keys
	var keys map[string]json.RawMessage
	_ = json.Unmarshal(raw, &keys)
	_, hasOperDate := keys["oper_date"]
	var operDate *time.Time
	_, hasScope := keys["scope"]
	if hasScope && b.Scope == nil {
		rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", "scope must be session, profile or both"))
		return
	}
	scoped := b.Scope != nil
	if scoped {
		switch *b.Scope {
		case "session", "profile", "both":
		default:
			rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", "scope must be session, profile or both"))
			return
		}
		if b.Area == nil && b.Interface == nil && b.Locale == nil {
			rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", "scope needs one of area, interface, locale"))
			return
		}
		if hasOperDate && *b.Scope == "profile" {
			rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", "oper_date belongs to the session: scope profile does not take it"))
			return
		}
	}
	// the three keys of the body, in the order they run: api.set_session_<x> each,
	// or one api.set_my_settings when scope is given (it checks all before any write)
	fields := []struct {
		name string
		v    *string
	}{{"area", b.Area}, {"interface", b.Interface}, {"locale", b.Locale}}
	for _, f := range fields {
		if f.v != nil && *f.v == "" {
			rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", f.name+" must not be empty"))
			return
		}
		// api.set_session_interface takes a uuid only: a code would be 42883
		// (api.set_my_settings, used when scope is given, takes a code too)
		if f.name == "interface" && f.v != nil && !scoped && !rest.IsUUID(*f.v) {
			rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", "interface must be a UUID"))
			return
		}
	}
	if hasOperDate && string(b.OperDate) != "null" {
		var ts time.Time
		if json.Unmarshal(b.OperDate, &ts) != nil {
			rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", "oper_date must be an RFC 3339 timestamp or null"))
			return
		}
		operDate = &ts
	}
	profile := b.profile()
	if b.Area == nil && b.Interface == nil && b.Locale == nil && !hasOperDate && profile == nil {
		rest.Fail(w, r, m.log, problem.New(400, "validation", "Bad request", "nothing to set: one of area, interface, locale, oper_date, family_name, given_name, patronymic_name, picture"))
		return
	}
	var row json.RawMessage
	err = m.cfg.Doer.Do(r.Context(), platform.SessionOf(r), rest.ReqOf(r, 200, raw), func(ctx context.Context, tx pgx.Tx) error {
		if scoped {
			// one call writes locale, area and interface where scope says, checking all before any write
			args := pgtx.Args{"scope": *b.Scope}
			for _, f := range fields {
				if f.v != nil {
					args[f.name] = *f.v
				}
			}
			if _, err := pgtx.Call(ctx, tx, "set_my_settings", args); err != nil {
				return err
			}
		}
		for _, f := range fields {
			if f.v == nil || scoped {
				continue
			}
			fn, args := sessionCall(f.name, *f.v)
			if _, err := pgtx.Call(ctx, tx, fn, args); err != nil {
				return err
			}
		}
		if hasOperDate {
			if _, err := pgtx.Call(ctx, tx, "set_session_oper_date", pgtx.Args{"operdate": pgtx.Typed{V: operDate, Type: "timestamptz"}}); err != nil {
				return err
			}
		}
		if profile != nil {
			if _, err := pgtx.Call(ctx, tx, "set_my_profile", profile); err != nil {
				return err
			}
		}
		var err error
		row, err = readMe(ctx, tx)
		return err
	})
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	rest.WriteJSON(w, 200, row)
}
