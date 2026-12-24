// Package notice is the GoAPI package of the SQL module notice
// (db/sql/platform/notice): the notices addressed to the caller, as
// /api/v2/notices — v1 /notice/count, /notice/list and /notice/mark.
//
// api.notice holds the rows of the session's user only and api.mark_notice
// writes those only, so a notice of another user is neither listed nor marked.
// Writing and deleting notices stay on v1.
package notice

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	platform "github.com/apostoldevel/go-platform"
	"github.com/apostoldevel/go-platform/lib/pgtx"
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

var notices = rest.Resource{Prefix: "/api/v2/notices", ListFn: "api.list_notice", CountFn: "api.count_notice"}

// New returns the package as a platform.Module.
func New(cfg Config) platform.Module {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	return &module{cfg: cfg, log: cfg.Logger}
}

func (m *module) Name() string       { return "notice" }
func (m *module) Prefixes() []string { return []string{notices.Prefix} }

// Routes registers the list and the two ways to mark a notice read.
func (m *module) Routes(mux *http.ServeMux) {
	p := notices.Prefix
	mux.HandleFunc("GET "+p, notices.List(m.cfg.Doer, m.log))
	rest.Handle(mux, "POST "+p+"/{id}/actions/mark", m.mark)
	rest.Handle(mux, "POST "+p+"/actions/mark-all", m.markAll)
}

// mark is POST /notices/{id}/actions/mark.
func (m *module) mark(w http.ResponseWriter, r *http.Request) {
	id, err := rest.IDOf(r)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	m.markRead(w, r, id)
}

// markAll is POST /notices/actions/mark-all: every unread notice of the
// caller — v1 /notice/mark with a null id.
func (m *module) markAll(w http.ResponseWriter, r *http.Request) {
	m.markRead(w, r, nil)
}

// markRead is api.mark_notice(id), nil being all of the caller's; the answer
// is its boolean: whether any notice changed. A mark takes no body: a key in
// one is refused, so that an id sent in the body cannot be taken for "all".
func (m *module) markRead(w http.ResponseWriter, r *http.Request, id any) {
	if _, err := rest.ReadBody(r, &struct{}{}); err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	var marked bool
	if err := m.cfg.Doer.Do(r.Context(), platform.SessionOf(r), rest.ReqOf(r, 200, nil), func(ctx context.Context, tx pgx.Tx) error {
		return pgtx.CallScalar(ctx, tx, "mark_notice", pgtx.Args{"id": id}, &marked)
	}); err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	body, _ := json.Marshal(map[string]bool{"marked": marked})
	rest.WriteJSON(w, 200, body)
}
