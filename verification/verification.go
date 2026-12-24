// Package verification is the GoAPI package of the SQL module verification
// (db/sql/platform/verification): one-time codes for confirming an e-mail or
// a phone, as /api/v2/verification/codes — v1 rest.verification. A code is
// issued by POST /codes {type: email|phone}; POST /codes/confirm {code}
// confirms an e-mail address by the code of the letter for a service session
// (v1's four email|phone × code|confirm paths, the confirm of a phone left
// out: it takes a sign-in).
package verification

import (
	"context"
	"encoding/json"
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
	cfg  Config
	log  *slog.Logger
	idem *rest.Idempotency
}

const prefix = "/api/v2/verification"

var codes = rest.Resource{Prefix: prefix + "/codes", GetFn: "api.get_verification_code", ListFn: "api.list_verification_code", CountFn: "api.count_verification_code"}

// kindOf maps the wire word to the database's channel letter.
func kindOf(t string) (string, bool) {
	switch t {
	case "email":
		return "M", true
	case "phone":
		return "P", true
	}
	return "", false
}

// body is a code request or its confirmation: the channel (for a request) and
// the code (an explicit value, or the one to confirm).
type body struct {
	Type string  `json:"type"`
	Code *string `json:"code"`
}

func (m *module) read(r *http.Request) (body, []byte, error) {
	var b body
	raw, err := rest.ReadBody(r, &b)
	if err != nil {
		return b, raw, err
	}
	if _, ok := kindOf(b.Type); !ok {
		return b, raw, problem.New(400, "validation", "Bad request", "type must be email or phone")
	}
	if b.Code != nil && *b.Code == "" {
		return b, raw, problem.New(400, "validation", "Bad request", "code is required")
	}
	return b, raw, nil
}

// New returns the package as a platform.Module.
func New(cfg Config) platform.Module {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	return &module{cfg: cfg, log: cfg.Logger, idem: rest.NewIdempotency(24 * time.Hour)}
}

func (m *module) Name() string       { return "verification" }
func (m *module) Prefixes() []string { return []string{prefix} }

// Routes registers the codes and their two actions on the shared mux.
func (m *module) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+codes.Prefix, codes.List(m.cfg.Doer, m.log))
	rest.Handle(mux, "GET "+codes.Prefix+"/{id}", codes.Get(m.cfg.Doer, m.log))
	rest.Handle(mux, "POST "+codes.Prefix, m.create)
	rest.Handle(mux, "POST "+codes.Prefix+"/confirm", m.confirm)
}

// create is POST /verification/codes {type, code?}: a new code for the
// caller — generated when not given — as 201 with the row.
func (m *module) create(w http.ResponseWriter, r *http.Request) {
	b, raw, err := m.read(r)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	kind, _ := kindOf(b.Type)
	rest.Once(w, r, m.cfg.Doer, m.idem, raw, m.log, rest.ReqOf(r, 201, rest.Redact(raw, "code")), func(ctx context.Context, tx pgx.Tx) (*rest.Answer, error) {
		row, err := pgtx.CallRow(ctx, tx, "new_verification_code", pgtx.Args{"type": kind, "code": b.Code})
		if err != nil {
			return nil, err
		}
		a := rest.JSONAnswer(201, row)
		if loc := rest.LocationOf(codes, row); loc != "" {
			a.Header.Set("Location", loc)
		}
		if tag := rest.ETagOf(row); tag != "" {
			a.Header.Set("ETag", tag)
		}
		return a, nil
	})
}

// confirm is POST /verification/codes/confirm {code}: the e-mail code of a
// letter is spent for a service session, by api.confirm_email_code — 200
// {confirmed: true}; a wrong or used code is 400 with the database's reason,
// as in v1's {result: false, message}. Only the e-mail channel: a phone code
// is confirmed under the person's own session — {type: "phone"} is 400, and a
// session of a person or of a public client is refused by the database (the
// route guard). "type" is accepted for
// the callers of the earlier form and must say "email". The body is kept out
// of the journal with the code hidden.
func (m *module) confirm(w http.ResponseWriter, r *http.Request) {
	var b body
	raw, err := rest.ReadBody(r, &b)
	switch {
	case err != nil:
	case b.Type != "" && b.Type != "email":
		err = problem.New(400, "validation", "Bad request", "only an e-mail code is confirmed here")
	case b.Code == nil || *b.Code == "":
		err = problem.New(400, "validation", "Bad request", "code is required")
	case !rest.IsUUID(*b.Code):
		err = problem.New(400, "validation", "Bad request", "code must be the UUID from the letter")
	}
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	err = m.cfg.Doer.Do(r.Context(), platform.SessionOf(r), rest.ReqOf(r, 200, rest.Redact(raw, "code")), func(ctx context.Context, tx pgx.Tx) error {
		row, err := pgtx.CallRow(ctx, tx, "confirm_email_code", pgtx.Args{"code": *b.Code})
		if err != nil {
			return err
		}
		var res struct {
			Result  bool    `json:"result"`
			Message *string `json:"message"`
		}
		if err := json.Unmarshal(row, &res); err != nil {
			return err
		}
		if !res.Result {
			detail := "the code is not valid"
			if res.Message != nil && *res.Message != "" {
				detail = *res.Message
			}
			return problem.New(400, "verification", "Bad request", detail)
		}
		return nil
	})
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	rest.WriteJSON(w, 200, []byte(`{"confirmed":true}`))
}
