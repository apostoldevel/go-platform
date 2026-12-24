package rest

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/jackc/pgx/v5"
)

// AccessBody is one grant of the three access tables of db-platform (ACU
// on a class, AMU on a method, AOU on an object): the user or group and
// the mask; for a class also whether to descend the class tree and to
// rewrite the existing objects (the defaults of api.chmodc otherwise).
type AccessBody struct {
	UserID    string `json:"userid"`
	Mask      *int   `json:"mask"`
	Recursive *bool  `json:"recursive"`
	ObjectSet *bool  `json:"objectset"`
}

// Validate is the 400 of a grant without a user or a mask.
func (b *AccessBody) Validate() error {
	if !IsUUID(b.UserID) {
		return problem.New(400, "validation", "Bad request", "userid is required")
	}
	if b.Mask == nil || *b.Mask < 0 {
		return problem.New(400, "validation", "Bad request", "mask is required")
	}
	return nil
}

// The width of a mask: the database casts it to bit(n) and a wider number
// wraps — 64 into bit(6) is 000000, a revoke — so the bound is decided here.
const (
	MaskBits6  = 63   // api.chmodo, api.chmodm: deny/allow × s/u/d
	MaskBits10 = 1023 // api.chmodc: deny/allow × the five class bits
)

// Bound is the 400 of a mask wider than the grant takes, and of the class
// options (recursive, objectset) on a grant that has none.
func (b *AccessBody) Bound(max int, classOptions bool) error {
	if *b.Mask > max {
		return problem.New(400, "validation", "Bad request", "mask must be at most "+strconv.Itoa(max))
	}
	if !classOptions && (b.Recursive != nil || b.ObjectSet != nil) {
		return problem.New(400, "validation", "Bad request", "recursive and objectset apply to a class only")
	}
	return nil
}

// Access is the access form of a resource, the same for a class, a method
// and an object:
//
//	GET <prefix>/{id}/access                 who holds what — ListFn(id)
//	PUT <prefix>/{id}/access {userid, mask}  one grant — Set (api.chmodc / chmodm / chmodo); mask 0 revokes
//	GET <prefix>/{id}/access/decode[?userid=] the bits of one user, decoded — DecodeFn(id, user);
//	                                          without userid and with DecodeMyFn set, the caller's own — DecodeMyFn(id)
//
// The row must be visible first (404 through Resource.GetFn), so a
// foreign object answers as if it did not exist rather than with three
// NULLs — DecodeObjectAccess reads NULL & B'100' as NULL for a row it
// cannot see. The id is a uuid (Resource.IntID is not read: the three
// access tables key objects, classes and methods by uuid).
type Access struct {
	Resource Resource
	ListFn   string // "api.object_access"
	DecodeFn string // "api.decode_object_access"
	// DecodeMyFn, when set, answers a request without userid: the caller's
	// own bits by a function that takes no user (api.decode_my_object_access).
	// DecodeFn then stays for a given userid — a function open to
	// administrators only. Unset, the request without userid reaches DecodeFn
	// with the parameter's DEFAULT, current_userid().
	DecodeMyFn   string
	MaxMask      int  // MaskBits6 or MaskBits10 — decided before the database
	ClassOptions bool // recursive and objectset are taken (a class), else refused
	Set          func(ctx context.Context, tx pgx.Tx, id string, b AccessBody) error
}

// Routes registers the three routes on the mux.
func (a Access) Routes(mux *http.ServeMux, d Doer, log *slog.Logger) {
	res, listFn, decodeFn, decodeMyFn, set := a.Resource, a.ListFn, a.DecodeFn, a.DecodeMyFn, a.Set
	Handle(mux, "GET "+res.Prefix+"/{id}/access", func(w http.ResponseWriter, r *http.Request) {
		id, err := IDOf(r)
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var rows []json.RawMessage
		err = d.Do(r.Context(), platform.SessionOf(r), ReqOf(r, 200, nil), func(ctx context.Context, tx pgx.Tx) error {
			if _, err := res.GetRow(ctx, tx, id); err != nil {
				return err
			}
			rows, err = pgtx.Call(ctx, tx, listFn, pgtx.Args{"id": id})
			return err
		})
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		body, _ := json.Marshal(rows)
		WriteJSON(w, 200, body)
	})
	Handle(mux, "PUT "+res.Prefix+"/{id}/access", func(w http.ResponseWriter, r *http.Request) {
		id, err := IDOf(r)
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var b AccessBody
		raw, err := ReadBody(r, &b)
		if err == nil {
			err = b.Validate()
		}
		if err == nil {
			err = b.Bound(a.MaxMask, a.ClassOptions)
		}
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var rows []json.RawMessage
		err = d.Do(r.Context(), platform.SessionOf(r), ReqOf(r, 200, raw), func(ctx context.Context, tx pgx.Tx) error {
			if _, err := res.GetRow(ctx, tx, id); err != nil {
				return err
			}
			if err := set(ctx, tx, id, b); err != nil {
				return err
			}
			rows, err = pgtx.Call(ctx, tx, listFn, pgtx.Args{"id": id})
			return err
		})
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		body, _ := json.Marshal(rows)
		WriteJSON(w, 200, body)
	})
	Handle(mux, "GET "+res.Prefix+"/{id}/access/decode", func(w http.ResponseWriter, r *http.Request) {
		id, err := IDOf(r)
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		var user *string
		if u := r.URL.Query().Get("userid"); u != "" {
			if !IsUUID(u) {
				Fail(w, r, log, problem.New(400, "validation", "Bad request", "userid must be a UUID"))
				return
			}
			user = &u
		}
		var row json.RawMessage
		err = d.Do(r.Context(), platform.SessionOf(r), ReqOf(r, 200, nil), func(ctx context.Context, tx pgx.Tx) error {
			if _, err := res.GetRow(ctx, tx, id); err != nil {
				return err
			}
			if user == nil && decodeMyFn != "" {
				row, err = pgtx.CallRow(ctx, tx, decodeMyFn, pgtx.Args{"id": id})
				return err
			}
			// no userid: the key is left out, and the parameter's DEFAULT is current_userid()
			args := pgtx.Args{"id": id}
			if user != nil {
				args["userid"] = *user
			}
			row, err = pgtx.CallRow(ctx, tx, decodeFn, args)
			return err
		})
		if err != nil {
			Fail(w, r, log, err)
			return
		}
		WriteJSON(w, 200, row)
	}, "userid")
}
