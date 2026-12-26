// Package pgtx runs one HTTP request as one database transaction. Where the
// connection's role may call daemon.begin/call/end (db-platform 1.2.31, the
// daemon role) the database opens, guards and journals the request itself:
//
//	BEGIN
//	  SELECT * FROM daemon.begin($token, $agent, $host, $method, $path, $payload, $request_id)
//	  SAVEPOINT request
//	  … the handler's daemon.call(fn, args) …
//	  [ROLLBACK TO SAVEPOINT request]      -- on a refusal
//	  SELECT * FROM daemon.end($status, $message)
//	COMMIT
//
// begin verifies the token, opens the session context and runs the guard of
// the route; a refusal there is already journalled and commits alone. Before
// 1.2.31, or under a role without the daemon functions:
//
//	BEGIN
//	  SELECT * FROM api.authorize_local($sub, $agent, $host)
//	  SAVEPOINT request                    -- when the database journals (gateway patch)
//	  … the handler's api.* calls …
//	  SELECT api.log_request(…, status)    -- 2xx: in the same transaction
//	COMMIT
//
// A refusal is journalled too: the handler's work is undone with ROLLBACK
// TO SAVEPOINT, api.log_request(…, 4xx) runs under the session context that
// api.authorize_local set before the savepoint — it survives the partial
// rollback — and the transaction commits with the audit row alone. A
// session the database refuses (401: unknown, or raised — locked user,
// expired password, IP table) is journalled without a session, in a fresh
// transaction when authorize aborted the request's one. The catalogue words
// a refusal last, when the request holds no connection (describe).
//
// Session context is per transaction here — under a pool the next request
// would otherwise inherit a stranger's session — so every api.* call of a
// request goes through the same tx, and the pool runs RESET ALL on release
// as the second-layer guard.
package pgtx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Session identifies the caller: the session code from the verified JWT's
// `sub`, the bearer token itself (daemon.begin verifies it again — the
// database trusts no code it did not check), the client's User-Agent and
// address (the host decides it from X-Forwarded-For and the peer;
// platform.Config.TrustedProxies).
type Session struct {
	Code  string
	Token string
	Agent string
	Host  string
}

// Features are the api.* functions of the gateway patch the database
// has; Detect fills them, so one binary runs before and after the patch.
type Features struct {
	AuthorizeLocal bool // api.authorize_local — session context set transaction-locally
	LogRequest     bool // api.log_request(method, path, payload, status, runtime, request_id)
	LogRequestErr  bool // … plus a seventh pError (db-platform 1.2.24): the catalogue code of a refusal, under _request.error
	ParseMessage   bool // api.parse_message — the catalogue cut done by the database
	// Idempotency: api.idempotency_begin and api.idempotency_complete (db-platform
	// 1.2.52) — the shared store of the Idempotency-Key. Present, not
	// executable by the role: the daemon role reaches them through daemon.call
	Idempotency bool
	// Daemon: daemon.begin, call, end, error and routes (db-platform 1.2.31)
	// exist and the connection's role may execute them — the request road
	// Do takes, and the only one open to the daemon role
	Daemon bool
}

// Runner holds the pool and what the database offers.
type Runner struct {
	Pool     *pgxpool.Pool
	Features Features
	Logger   *slog.Logger
	// BeginTimeout bounds how long a request waits to start its transaction
	// (a free connection, a new one, BEGIN); zero means DefaultBeginTimeout.
	// A wait that runs out is a 503 with Retry-After, not a wait for the
	// gateway's cut-off.
	BeginTimeout time.Duration
	// titles: the catalogue message of each code the platform refuses with
	// itself (problem.Code*), read once at Detect — a refusal never asks the
	// database for its own wording
	titles map[string]string
	// looked: catalogueTitle's answers for the other codes, one lookup each
	looked sync.Map
}

// titleCodes are the codes Detect reads the catalogue messages of.
var titleCodes = []string{problem.CodeLoginFailed, problem.CodeTokenExpired}

// Title implements problem.Catalogue: the catalogue message read at Detect;
// fallback for a code it does not hold.
func (r *Runner) Title(code, fallback string) string {
	if t := r.titles[code]; t != "" {
		return t
	}
	return fallback
}

// usableTitle: a catalogue message that is a format template ("… %s …") is
// no title — it would reach the client with the verb in it.
func usableTitle(msg string) bool {
	return msg != "" && !strings.Contains(msg, "%")
}

// Request describes the HTTP request for api.log_request. The handler may
// set Status inside fn (201, 204); default 200. On a refusal the status
// journalled is the problem's. LogID is the db.api_log row Do wrote, 0 when
// the database does not journal or Do could not confirm the row.
type Request struct {
	Method string
	Path   string
	// Payload is the JSON body supplied for request logging, or nil.
	// The runner masks selected fields before passing the payload to the
	// database for logging and, on the daemon path, route authorization.
	Payload   []byte
	RequestID string // X-Request-Id, a UUID
	Status    int
	LogID     int64
}

func (r *Request) status() int {
	if r == nil || r.Status == 0 {
		return 200
	}
	return r.Status
}

// proc is one function of the request road as pg_proc lists it: its schema
// and name, how many parameters it declares — the shape of a signature that
// grew (log_request: six before 1.2.24, seven since) is read off the
// database, not off a flag — and whether the connection's role may call it.
type proc struct {
	schema string
	name   string
	nargs  int
	exec   bool
}

// daemonRoad are the functions of the daemon road; all of them, callable,
// or the road is not taken.
var daemonRoad = []string{"begin", "call", "end", "error", "routes"}

// Detect asks pg_proc which functions of the request road exist, in which
// shape, and which of them the connection's role may execute — the catalogue
// reads under any role.
func (r *Runner) Detect(ctx context.Context) error {
	rows, err := r.Pool.Query(ctx, `SELECT n.nspname, p.proname, p.pronargs,
	       has_schema_privilege(p.pronamespace, 'USAGE') AND has_function_privilege(p.oid, 'EXECUTE')
	  FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
	 WHERE n.nspname = 'api' AND p.proname IN ('authorize_local', 'log_request', 'parse_message', 'idempotency_begin', 'idempotency_complete')
	    OR n.nspname = 'daemon' AND p.proname = ANY ($1)`, daemonRoad)
	if err != nil {
		return err
	}
	defer rows.Close()
	var procs []proc
	for rows.Next() {
		var p proc
		if err := rows.Scan(&p.schema, &p.name, &p.nargs, &p.exec); err != nil {
			return err
		}
		procs = append(procs, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	r.Features = featuresFrom(procs)
	if !r.Features.Idempotency && r.Logger != nil {
		r.Logger.Warn("the database has no Idempotency-Key store (db-platform 1.2.52): a key is not honoured")
	}
	r.loadTitles(ctx)
	return nil
}

// loadTitles reads the catalogue messages of titleCodes in the locale a
// session-less connection gets (the deployment's default), through the same
// SECURITY DEFINER function describe uses. Detect runs once, before the
// process serves, so the map is never written while Title reads it. A
// database that cannot answer leaves the fallback titles — the codes are
// sent either way — and says why in the log.
func (r *Runner) loadTitles(ctx context.Context) {
	warn := func(err error) {
		if r.Logger != nil {
			r.Logger.Warn("catalogue titles not read", "err", err)
		}
	}
	sql := "SELECT e.code, e.message FROM unnest($1::text[]) c, api.get_error_by_code(c) e"
	if r.Features.Daemon {
		sql = "SELECT c, e->>'message' FROM unnest($1::text[]) c, daemon.error(c) e"
	}
	rows, err := r.Pool.Query(ctx, sql, titleCodes)
	if err != nil {
		warn(err)
		return
	}
	defer rows.Close()
	titles := map[string]string{}
	for rows.Next() {
		var code string
		var msg *string
		if err := rows.Scan(&code, &msg); err != nil {
			warn(err)
			return
		}
		if msg != nil && usableTitle(*msg) {
			titles[code] = *msg
		}
	}
	if err := rows.Err(); err != nil {
		warn(err)
		return
	}
	r.titles = titles
}

func featuresFrom(procs []proc) Features {
	var f Features
	var beginSeen, completeSeen bool
	road := map[string]bool{}
	for _, p := range procs {
		if p.schema == "daemon" {
			road[p.name] = road[p.name] || p.exec
			continue
		}
		switch p.name {
		case "authorize_local":
			f.AuthorizeLocal = true
		case "log_request":
			f.LogRequest = true
			// two overloads (an --update that added the parameter without the
			// patch's DROP) make the six-argument call ambiguous and the
			// seven-argument one exact: seven wins whatever the row order
			f.LogRequestErr = f.LogRequestErr || p.nargs >= 7
		case "parse_message":
			f.ParseMessage = true
		case "idempotency_begin":
			beginSeen = true
		case "idempotency_complete":
			completeSeen = true
		}
	}
	f.Idempotency = beginSeen && completeSeen
	f.Daemon = true
	for _, name := range daemonRoad {
		f.Daemon = f.Daemon && road[name]
	}
	return f
}

func (r *Runner) authorizeSQL() string {
	if r.Features.AuthorizeLocal {
		return "SELECT authorized, message FROM api.authorize_local($1, $2, $3::inet)"
	}
	return "SELECT authorized, message FROM api.authorize($1, $2, $3::inet)"
}

// Pool and request limits. The gateway cuts a request at 30 s; a database
// that does not answer must be refused well before that, and the connections
// a pool keeps are a share of the pooler's budget, not of the host's CPUs.
const (
	// DefaultBeginTimeout is Runner.BeginTimeout when it is zero.
	DefaultBeginTimeout = 5 * time.Second
	// DefaultConnectTimeout applies when the DSN has no connect_timeout.
	DefaultConnectTimeout = 5 * time.Second
	// DefaultMaxConns applies when neither the DSN (pool_max_conns) nor
	// WithMaxConns names a ceiling; pgx would take max(4, NumCPU).
	DefaultMaxConns = 10
	// DefaultMaxConnIdleTime applies when the DSN has no pool_max_conn_idle_time.
	DefaultMaxConnIdleTime = 5 * time.Minute
)

// PoolOption changes the pool NewPool builds; it wins over the DSN.
type PoolOption func(*pgxpool.Config)

// WithMaxConns sets the pool's connection ceiling; n < 1 is ignored.
func WithMaxConns(n int32) PoolOption {
	return func(c *pgxpool.Config) {
		if n >= 1 {
			c.MaxConns = n
		}
	}
}

// dsnKeys returns the parameter names a DSN sets: the query of a URL, or
// the key = value pairs of the keyword form (libpq: blanks around "=",
// single-quoted values with backslash escapes). A name inside a value is not
// a parameter.
func dsnKeys(dsn string) map[string]bool {
	keys := map[string]bool{}
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		if u, err := url.Parse(dsn); err == nil {
			for k := range u.Query() {
				keys[k] = true
			}
		}
		return keys
	}
	for i := 0; i < len(dsn); {
		for i < len(dsn) && dsn[i] == ' ' {
			i++
		}
		start := i
		for i < len(dsn) && dsn[i] != '=' && dsn[i] != ' ' {
			i++
		}
		key := dsn[start:i]
		for i < len(dsn) && dsn[i] == ' ' {
			i++
		}
		if i >= len(dsn) || dsn[i] != '=' {
			continue // a token with no value: not a pair
		}
		i++
		for i < len(dsn) && dsn[i] == ' ' {
			i++
		}
		if i < len(dsn) && dsn[i] == '\'' {
			for i++; i < len(dsn) && dsn[i] != '\''; i++ {
				if dsn[i] == '\\' {
					i++
				}
			}
			i++
		} else {
			for i < len(dsn) && dsn[i] != ' ' {
				if dsn[i] == '\\' {
					i++
				}
				i++
			}
		}
		if key != "" {
			keys[key] = true
		}
	}
	return keys
}

// NewPool opens a pgx pool that resets session state on every release. What
// the DSN names (connect_timeout, pool_max_conns, pool_max_conn_idle_time)
// stays; what it leaves out gets the Default* limits above.
func NewPool(ctx context.Context, dsn string, opts ...PoolOption) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	set := dsnKeys(dsn)
	// PGCONNECT_TIMEOUT of the environment is the operator's as well
	if !set["connect_timeout"] && cfg.ConnConfig.ConnectTimeout == 0 {
		cfg.ConnConfig.ConnectTimeout = DefaultConnectTimeout
	}
	if !set["pool_max_conns"] {
		cfg.MaxConns = DefaultMaxConns
	}
	if !set["pool_max_conn_idle_time"] {
		cfg.MaxConnIdleTime = DefaultMaxConnIdleTime
	}
	for _, o := range opts {
		o(cfg)
	}
	cfg.AfterRelease = func(conn *pgx.Conn) bool {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, err := conn.Exec(ctx, "RESET ALL")
		return err == nil // a connection that cannot be reset is dropped
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}

func (r *Runner) beginTimeout() time.Duration {
	if r.BeginTimeout <= 0 {
		return DefaultBeginTimeout
	}
	return r.BeginTimeout
}

// begin starts the request transaction within BeginTimeout. The deadline
// belongs to the start only: pgx does not keep the context once BEGIN is
// done, so the transaction itself runs under the request's own context.
func (r *Runner) begin(ctx context.Context) (pgx.Tx, error) {
	bctx, cancel := context.WithTimeout(ctx, r.beginTimeout())
	defer cancel()
	opts := pgx.TxOptions{}
	if repeatableRead(ctx) {
		opts.IsoLevel = pgx.RepeatableRead
	}
	tx, err := r.Pool.BeginTx(bctx, opts)
	if err != nil && r.Logger != nil {
		// a refused start is a dead database or an exhausted pool; the pool's
		// own counts tell which
		st := r.Pool.Stat()
		r.Logger.Warn("transaction not started", "err", err, "acquired", st.AcquiredConns(), "idle", st.IdleConns(), "total", st.TotalConns(), "max", st.MaxConns())
	}
	return tx, err
}

type isoKey struct{}

// RepeatableRead marks ctx so that Do runs the request transaction at
// REPEATABLE READ instead of the default READ COMMITTED. A write that reads
// the row, compares its ETag (If-Match) and then updates it needs it: the
// transaction keeps one snapshot from the read to the update, so a row
// committed by another request in between makes the update fail with
// SQLSTATE 40001, which Do answers as 412 Precondition Failed. Without it
// two requests carrying the same ETag would both pass the comparison and the
// later write would silently replace the earlier one (a lost update).
func RepeatableRead(ctx context.Context) context.Context {
	return context.WithValue(ctx, isoKey{}, true)
}

func repeatableRead(ctx context.Context) bool {
	v, _ := ctx.Value(isoKey{}).(bool)
	return v
}

// HasIdempotency tells rest.Once whether the database has the shared store of
// the Idempotency-Key (rest.IdemAware).
func (r *Runner) HasIdempotency() bool { return r.Features.Idempotency }

// Do runs fn inside the request transaction. The error returned is always a
// *problem.Problem when the request failed for the client's reasons, so the
// handler can write it as is.
func (r *Runner) Do(ctx context.Context, s Session, req *Request, fn func(ctx context.Context, tx pgx.Tx) error) error {
	if r.Features.Daemon {
		return r.doDaemon(ctx, s, req, fn)
	}
	started := time.Now()
	if req != nil {
		req.LogID = 0
	}
	tx, err := r.begin(ctx)
	if err != nil {
		return r.notStarted(err)
	}
	// a refusal is worded once the transaction has released its connection
	var refused, cause error
	defer func() {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		if cause != nil {
			r.describe(ctx, refused, cause)
		}
	}()
	refuse := func(err error) error {
		refused, cause = r.explain(req, err), err
		return refused
	}

	var authorized bool
	var message *string
	var host any
	if ip := net.ParseIP(s.Host); ip != nil {
		host = ip.String()
	}
	journal := r.Features.LogRequest && req != nil
	if err := tx.QueryRow(ctx, r.authorizeSQL(), s.Code, nilIfEmpty(s.Agent), host).Scan(&authorized, &message); err != nil {
		p := refuse(err)
		if journal {
			// the refusal aborted the transaction before any savepoint; there
			// is no session context to keep, so a fresh one journals it
			jctx, cancel := journalCtx(ctx)
			defer cancel()
			_ = tx.Rollback(jctx)
			if fresh, berr := r.Pool.Begin(jctx); berr == nil {
				r.journalRefusal(jctx, fresh, req, started, p)
				_ = fresh.Rollback(jctx)
			} else if r.Logger != nil {
				r.Logger.Error("refusal not journalled", "where", "begin", "err", berr)
			}
		}
		return p
	}
	if !authorized {
		detail := ""
		if message != nil {
			detail = *message
		}
		// the session the database does not know — v1 answers the same with
		// LoginFailed; its own message ("Session code not found.") is the detail
		p := problem.Unauthorized(r, problem.CodeLoginFailed, detail)
		if journal {
			// no session context to lose: the row carries the path and the
			// status, api_log.session stays empty
			jctx, cancel := journalCtx(ctx)
			defer cancel()
			r.journalRefusal(jctx, tx, req, started, p)
		}
		return p
	}
	if journal {
		if _, err := tx.Exec(ctx, "SAVEPOINT request"); err != nil {
			return r.internal("savepoint", err)
		}
	}
	if err := fn(ctx, tx); err != nil {
		p := refuse(err)
		if journal {
			// undo the handler's work, keep the session context set before
			// the savepoint; a transaction that cannot roll back to it
			// (connection gone) has nothing to journal on
			jctx, cancel := journalCtx(ctx)
			defer cancel()
			if _, rerr := tx.Exec(jctx, "ROLLBACK TO SAVEPOINT request"); rerr == nil {
				r.journalRefusal(jctx, tx, req, started, p)
			} else if r.Logger != nil {
				r.Logger.Error("refusal not journalled", "where", "rollback to savepoint", "err", rerr)
			}
		}
		return p
	}
	if journal {
		if err := r.logRequest(ctx, tx, req, started, req.status(), ""); err != nil {
			return refuse(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		if req != nil {
			req.LogID = 0 // the deferred rollback discards the row
		}
		return refuse(err)
	}
	return nil
}

// journalCtx is the context the audit row is written under: the client
// that gave up on the answer does not take the row with it.
func journalCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
}

// logRequest writes the db.api_log row for the request's outcome; code is
// the catalogue code of a refusal (ERR-GGG-CCC), empty on success or when
// the refusal has none (a module-side problem: not-found, validation) —
// written as pError where the database takes it, so that a 4xx line says
// what was refused, not only that it was.
func (r *Runner) logRequest(ctx context.Context, tx pgx.Tx, req *Request, started time.Time, status int, code string) error {
	payload := req.journalPayload()
	var rid any
	if req.RequestID != "" && isUUID(req.RequestID) {
		rid = req.RequestID
	}
	if r.Features.LogRequestErr {
		var errCode any
		if code != "" {
			errCode = code
		}
		return tx.QueryRow(ctx, "SELECT api.log_request($1, $2, $3::jsonb, $4, $5::interval, $6::uuid, $7::text)", req.Method, req.Path, payload, status, time.Since(started), rid, errCode).Scan(&req.LogID)
	}
	return tx.QueryRow(ctx, "SELECT api.log_request($1, $2, $3::jsonb, $4, $5::interval, $6::uuid)", req.Method, req.Path, payload, status, time.Since(started), rid).Scan(&req.LogID)
}

// journalRefusal commits the audit row of a refused request under a
// journalCtx; the answer to the client is the problem either way — an audit
// that cannot be written is logged, not turned into a second error.
func (r *Runner) journalRefusal(ctx context.Context, tx pgx.Tx, req *Request, started time.Time, p error) {
	status, code := 500, ""
	var pr *problem.Problem
	if errors.As(p, &pr) {
		status = pr.Status
		if pr.Code != nil {
			code = *pr.Code
		}
	}
	err := r.logRequest(ctx, tx, req, started, status, code)
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		req.LogID = 0
		if r.Logger != nil {
			r.Logger.Error("refusal not journalled", "where", "log_request", "status", status, "err", err)
		}
	}
}

type kind int

const (
	kindProblem       kind = iota // already a *problem.Problem
	kindCatalogue                 // RAISE 'ERR-GGG-CCC: text'
	kindRaise                     // RAISE without a catalogue code
	kindConstraint                // SQLSTATE class 23: a constraint refused the client's data
	kindData                      // SQLSTATE class 22: the client's data did not read (a bad uuid, a number out of range, bad base64)
	kindSerialization             // SQLSTATE 40001: a row changed under a REPEATABLE READ snapshot since it was read
	kindInternal                  // anything else
)

// classify sorts an error from inside the transaction.
func classify(err error) (code, detail string, k kind) {
	var p *problem.Problem
	if errors.As(err, &p) {
		return "", "", kindProblem
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "P0001" {
		if code, text, ok := problem.ParseMessage(pg.Message); ok {
			return code, text, kindCatalogue
		}
		return "", pg.Message, kindRaise
	}
	if pg != nil && pg.Code == "40001" {
		return pg.Code, pg.Message, kindSerialization
	}
	if pg != nil && strings.HasPrefix(pg.Code, "23") {
		return pg.Code, pg.Message, kindConstraint
	}
	if pg != nil && strings.HasPrefix(pg.Code, "22") {
		return pg.Code, pg.Message, kindData
	}
	return "", "", kindInternal
}

// explain turns the failure into a problem without asking the database, so it
// may run while the request holds its connection; a catalogue refusal carries
// the raised text until describe words it. req (may be nil) tells the method:
// the same constraint means a different thing on a DELETE.
func (r *Runner) explain(req *Request, err error) error {
	code, detail, k := classify(err)
	switch k {
	case kindProblem:
		return err
	case kindCatalogue:
		return problem.FromCode(code, detail, detail)
	case kindRaise:
		return problem.New(400, "raise", "Request refused", detail)
	case kindConstraint:
		// the constraint's own text, as v1 sends it; pg Detail carries the
		// failing row or the duplicate key and stays out of the answer.
		// Logged: a platform defect surfacing as a constraint would otherwise
		// be indistinguishable from bad input
		if r.Logger != nil {
			r.Logger.Warn("constraint refused", "sqlstate", code, "err", detail)
		}
		switch {
		case code == "23505": // unique_violation
			return problem.New(409, "conflict", "Conflict", detail)
		case code == "23503" && req != nil && req.Method == http.MethodDelete:
			// foreign_key_violation on a DELETE: the resource is still
			// referenced — a conflict with its state, not bad input
			return problem.New(409, "conflict", "Conflict", detail)
		}
		return problem.New(400, "validation", "Bad request", detail)
	case kindSerialization:
		// the row this request read was committed by another request before
		// this one wrote it: the ETag it compared is no longer current
		return problem.New(412, "precondition-failed", "Precondition failed", "the object changed since it was read")
	case kindData:
		// what the database could not read as the type it expected is the
		// client's to fix, not an internal failure — the same 400 v1 sends
		return problem.New(400, "validation", "Bad request", detail)
	}
	return r.internal("request", err)
}

// describe words the problem explain made of a catalogue refusal. The
// catalogue is read on a pool connection, outside the failed transaction: call
// it only once the request has given its own connection back, or a full pool
// waits on itself.
func (r *Runner) describe(ctx context.Context, p, cause error) {
	code, detail, k := classify(cause)
	var pr *problem.Problem
	if k != kindCatalogue || !errors.As(p, &pr) {
		return
	}
	if r.Features.Daemon {
		// the text is cut already, the way kernel.ParseMessage cuts it; the
		// catalogue answers without a session
		pr.Title = r.catalogueTitle(ctx, code, detail)
		return
	}
	if r.Pool == nil {
		return
	}
	lookup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	if r.Features.ParseMessage {
		// the database's own cut of the message
		var pgErr *pgconn.PgError
		errors.As(cause, &pgErr)
		var c int
		var m, e string
		if qerr := r.Pool.QueryRow(lookup, "SELECT code, message, error FROM api.parse_message($1)", pgErr.Message).Scan(&c, &m, &e); qerr == nil && m != "" {
			pr.Detail = m
		}
	}
	var msg string
	// the catalogue message may be a format template ("… \"%s\" …"); a
	// template is no title — the raised text (already filled in) is
	if qerr := r.Pool.QueryRow(lookup, "SELECT message FROM api.get_error_by_code($1)", code).Scan(&msg); qerr == nil && usableTitle(msg) {
		pr.Title = msg
	}
}

func (r *Runner) internal(where string, err error) error {
	if r.Logger != nil {
		r.Logger.Error("database failure", "where", where, "err", err)
	}
	return problem.New(500, "internal", "Internal error", fmt.Sprintf("%s failed", where))
}

// retryAfter is the Retry-After of a request that found no connection, in
// seconds: the gateway's own for an instance that is not ready.
const retryAfter = 1

// notStarted is the problem of a request whose transaction did not start.
// When the wait ran out (a pool with every connection taken, a database that
// does not answer) nothing was executed and the request may be repeated:
// 503. Any other failure — a refused connection, a refused login, a client
// that hung up — is internal.
func (r *Runner) notStarted(err error) error {
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &ne) && ne.Timeout() {
		return problem.Unavailable("database-unavailable", "Service unavailable", "no database connection in time", retryAfter)
	}
	return r.internal("begin", err)
}

func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
