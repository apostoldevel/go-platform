// Package report is the GoAPI package of the SQL module report
// (db/sql/platform/report and its tree, form and ready): what an operator's
// panel needs to build a report and to follow its runs, as /api/v2/reports —
// v1 /report/tree/list, /report/list, /report/form/build, /report/build and
// /report/ready/get, /report/ready/list, /report/ready/count.
//
// Every function decides access itself, as on v1: a list of the tree or of
// the reports and a read of a run pass through the access of the caller; a
// form or a build asks the database whether the caller may build the report,
// and a refusal is the database's. The files of a finished run are the
// object's files (/api/v2/objects/{id}/files). Writing the definitions stays
// on v1.
package report

import (
	"bytes"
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

// Prefix is the one prefix of the package: the gateway guards the subtree.
const Prefix = "/api/v2/reports"

// ready are the runs of the reports (api.report_ready): paged, with total.
var ready = rest.Resource{Prefix: Prefix + "/ready", ListFn: "api.list_report_ready", CountFn: "api.count_report_ready", Columns: rest.ColumnsOf(ReadyRow{})}

// New returns the package as a platform.Module.
func New(cfg Config) platform.Module {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	return &module{cfg: cfg, log: cfg.Logger, idem: rest.NewIdempotency(24 * time.Hour)}
}

func (m *module) Name() string       { return "report" }
func (m *module) Prefixes() []string { return []string{Prefix} }

// Routes registers the two catalogues, the two actions and the runs.
func (m *module) Routes(mux *http.ServeMux) {
	d, log := m.cfg.Doer, m.log
	// the tree and the reports are catalogues: the whole of what the caller
	// may read, as an array (limit 0 lifts the default 500 of api.sql)
	mux.HandleFunc("GET "+Prefix+"/tree", rest.CallRowsOf(d, log, "list_report_tree", catalogue))
	mux.HandleFunc("GET "+Prefix, rest.CallRowsOf(d, log, "list_report", catalogue))
	mux.HandleFunc("POST "+Prefix+"/{id}/actions/build-form", m.buildForm)
	mux.HandleFunc("POST "+Prefix+"/{id}/actions/build", m.build)
	mux.HandleFunc("GET "+ready.Prefix, ready.List(d, log))
	mux.HandleFunc("GET "+ready.Prefix+"/{id}", rest.CallRowHandler(d, log, "get_report_ready", idArgs))
}

// catalogue is the call of a whole catalogue; it takes no query parameter,
// so that a filter or a page the list would ignore is refused, not dropped.
func catalogue(r *http.Request) (pgtx.Args, error) {
	if r.URL.RawQuery != "" {
		return nil, problem.New(400, "validation", "Bad request", "the list takes no query parameters")
	}
	return pgtx.Args{"limit": 0}, nil
}

func idArgs(r *http.Request) (pgtx.Args, error) {
	id, err := rest.IDOf(r)
	if err != nil {
		return nil, err
	}
	return pgtx.Args{"id": id}, nil
}

// object is a JSON object: what a form's parameters and a filled form are.
// Absent or null is NULL, as on v1; any other JSON value is refused by the
// decoder. The values stay raw: a number is passed as it was written.
type object = *map[string]json.RawMessage

// arg is the value of the call: NULL when absent.
func arg(o object) (any, error) {
	if o == nil {
		return nil, nil
	}
	b, err := json.Marshal(*o)
	return json.RawMessage(b), err
}

// MaxBuildBody is the largest body of build: a filled form may carry the text
// of a file the report reads, tens of thousands of lines.
const MaxBuildBody = 8 << 20

// maxKeptAnswer is the largest answer api.idempotency_complete keeps.
const maxKeptAnswer = 1 << 20

// compact is the run as build answers it: a run too large to be kept for a
// replay goes without its form — the caller has just sent it, and the run at
// Location carries it.
func compact(row json.RawMessage) (json.RawMessage, error) {
	if len(row) <= maxKeptAnswer {
		return row, nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(row, &m); err != nil {
		return nil, err
	}
	m["form"] = json.RawMessage("null")
	return json.Marshal(m)
}

// readBody is rest.ReadBodyLimit that also refuses the literal null: a body is
// absent or a JSON object.
func readBody(r *http.Request, into any, limit int64) ([]byte, error) {
	raw, err := rest.ReadBodyLimit(r, into, limit)
	if err == nil && string(bytes.TrimSpace(raw)) == "null" {
		err = problem.New(400, "validation", "Bad request", "the body is a JSON object")
	}
	return raw, err
}

// FormBody is the body of build-form: the parameters the form's function takes.
type FormBody struct {
	Params object `json:"params" doc:"Parameters passed to the function that builds the form, a JSON object; absent or null passes none."`
}

// BuildBody is the body of build: the filled form.
type BuildBody struct {
	Form object `json:"form" doc:"The filled form: the values the report's routine reads, a JSON object; absent or null passes none."`
}

// buildForm is POST /reports/{id}/actions/build-form {params}: the form of a
// report, built by its function — api.build_report_form(id, params). The id
// names the report or the form itself, as on v1. The answer is the JSON the
// function returns, as it is. It writes nothing: no Idempotency-Key.
func (m *module) buildForm(w http.ResponseWriter, r *http.Request) {
	id, err := rest.IDOf(r)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	var b FormBody
	raw, err := readBody(r, &b, rest.MaxBody)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	params, err := arg(b.Params)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	var form json.RawMessage
	if err := m.cfg.Doer.Do(r.Context(), platform.SessionOf(r), rest.ReqOf(r, 200, raw), func(ctx context.Context, tx pgx.Tx) error {
		return pgtx.CallScalar(ctx, tx, "build_report_form", pgtx.Args{"id": id, "params": params}, &form)
	}); err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	if form == nil {
		form = json.RawMessage("null")
	}
	rest.WriteJSON(w, 200, form)
}

// build is POST /reports/{id}/actions/build {form}: a new run of the report —
// api.build_report(report, form). The run is created in its first state and
// built by the report server afterwards; the answer is 201 with the run and
// its Location, which the caller polls until the run is done. A run over
// 1 MiB is answered with a null form (compact). It writes, so
// an Idempotency-Key replays the first answer instead of a second run.
func (m *module) build(w http.ResponseWriter, r *http.Request) {
	id, err := rest.IDOf(r)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	var b BuildBody
	raw, err := readBody(r, &b, MaxBuildBody)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	form, err := arg(b.Form)
	if err != nil {
		rest.Fail(w, r, m.log, err)
		return
	}
	rest.Once(w, r, m.cfg.Doer, m.idem, raw, m.log, rest.ReqOf(r, 201, raw), func(ctx context.Context, tx pgx.Tx) (*rest.Answer, error) {
		row, err := pgtx.CallRow(ctx, tx, "build_report", pgtx.Args{"report": id, "form": form})
		if err != nil {
			return nil, err
		}
		body, err := compact(row)
		if err != nil {
			return nil, err
		}
		ans := rest.JSONAnswer(201, body)
		if loc := rest.LocationOf(ready, row); loc != "" {
			ans.Header.Set("Location", loc)
		}
		return ans, nil
	})
}
