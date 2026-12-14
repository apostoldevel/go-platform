package pgtxtest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/apostoldevel/go-platform/lib/pgtx"
	"github.com/jackc/pgx/v5"
)

// IdemDB is a stand-in for gateway.idempotency that keeps the contract of
// api.idempotency_begin and api.idempotency_complete: a key is claimed and
// completed inside one transaction, a claim of a transaction that fails
// vanishes with it, a second claim of an open key waits for the first to end
// (here: answers busy at once, as after the wait), and a commit with a claim
// not completed is refused. Doers made from one IdemDB are the instances of a
// service sharing one database. A unit test of the Idempotency-Key through it
// proves what Go does with the contract; the contract itself is the
// database's, and is proved by the integration tests.
type IdemDB struct {
	mu   sync.Mutex
	rows map[string]*idemRow
}

type idemRow struct {
	hash   string
	status int
	header json.RawMessage
	body   *string
	open   bool // claimed by a transaction that has not ended
}

// NewIdemDB makes an empty store.
func NewIdemDB() *IdemDB { return &IdemDB{rows: map[string]*idemRow{}} }

// Rows is the number of keys kept (open claims included).
func (d *IdemDB) Rows() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.rows)
}

// Doer is an instance of the service on this database: fn runs on a
// transaction that answers the two functions and, for everything else, is
// handed to next (nil: any other call is an error). A nil error from fn is a
// commit, anything else a rollback that takes the claims of the transaction.
func (d *IdemDB) Doer(next func(fn string, args map[string]any) (json.RawMessage, error)) *IdemDoer {
	return &IdemDoer{db: d, next: next}
}

// IdemDoer is one instance of the service on an IdemDB.
type IdemDoer struct {
	db    *IdemDB
	next  func(string, map[string]any) (json.RawMessage, error)
	calls atomic.Int64
}

// Calls is how many transactions ran the action — reached a function other
// than the two of the store.
func (i *IdemDoer) Calls() int { return int(i.calls.Load()) }

// CreatedRow is the database of a create: add_* / create_* answer the id of the
// new object, any other function (the read after it) a row.
func CreatedRow(fn string, _ map[string]any) (json.RawMessage, error) {
	if strings.HasPrefix(fn, "add_") || strings.HasPrefix(fn, "create_") {
		return json.RawMessage(`"7f3a0000-0000-4000-8000-0000000000bb"`), nil
	}
	return json.RawMessage(`{"id":"7f3a0000-0000-4000-8000-0000000000bb","code":"c1","udate":"2026-12-03T10:00:00"}`), nil
}

// Fails is the database whose every function raises err.
func Fails(err error) func(string, map[string]any) (json.RawMessage, error) {
	return func(string, map[string]any) (json.RawMessage, error) { return nil, err }
}

func (i *IdemDoer) Do(ctx context.Context, s pgtx.Session, _ *pgtx.Request, fn func(context.Context, pgx.Tx) error) error {
	ran := false
	tx := &idemTx{db: i.db, next: func(f string, a map[string]any) (json.RawMessage, error) {
		if i.next == nil {
			return nil, errors.New("pgtxtest: no handler for " + f)
		}
		if !ran {
			ran = true
			i.calls.Add(1)
		}
		return i.next(f, a)
	}, user: s.Code, mine: map[string]bool{}}
	err := fn(ctx, tx)
	i.db.mu.Lock()
	defer i.db.mu.Unlock()
	if err == nil {
		for k := range tx.mine {
			if r := i.db.rows[k]; r != nil && r.status == 0 {
				err = errors.New("idempotency key claimed and not completed")
			}
		}
	}
	for k := range tx.mine {
		if err != nil {
			delete(i.db.rows, k)
		} else {
			i.db.rows[k].open = false
		}
	}
	return err
}

type idemTx struct {
	pgx.Tx
	db   *IdemDB
	next func(string, map[string]any) (json.RawMessage, error)
	user string // the caller: a key is never shared between users
	mine map[string]bool
}

var namedArg = regexp.MustCompile(`p(\w+) => \$(\d+)`)

func (t *idemTx) Query(_ context.Context, sql string, vals ...any) (pgx.Rows, error) {
	m := regexp.MustCompile(`FROM api\.(\w+)\(`).FindStringSubmatch(sql)
	if m == nil {
		return nil, errors.New("pgtxtest: not a call: " + sql)
	}
	args := map[string]any{}
	for _, a := range namedArg.FindAllStringSubmatch(sql, -1) {
		n, _ := strconv.Atoi(a[2])
		args[a[1]] = vals[n-1]
	}
	var row json.RawMessage
	var err error
	switch m[1] {
	case "idempotency_begin":
		row, err = t.begin(args)
	case "idempotency_complete":
		err = t.complete(args)
		row = json.RawMessage(`null`)
	default:
		row, err = t.next(m[1], args)
	}
	if err != nil {
		return nil, err
	}
	return &idemRows{row: row}, nil
}

func (t *idemTx) begin(a map[string]any) (json.RawMessage, error) {
	key := t.user + "\x00" + fmt.Sprint(a["scope"]) + "\x00" + fmt.Sprint(a["key"])
	hash := fmt.Sprint(a["hash"])
	t.db.mu.Lock()
	defer t.db.mu.Unlock()
	state := func(s string, r *idemRow) json.RawMessage {
		out := map[string]any{"state": s, "status": nil, "header": nil, "body": nil}
		if r != nil {
			out["status"], out["header"], out["body"] = r.status, r.header, r.body
		}
		b, _ := json.Marshal(out)
		return b
	}
	r := t.db.rows[key]
	switch {
	case r == nil:
		t.db.rows[key] = &idemRow{hash: hash, open: true}
		t.mine[key] = true
		return state("new", nil), nil
	case r.hash != hash:
		return state("mismatch", nil), nil
	case r.open || r.status == 0:
		return state("busy", nil), nil
	}
	return state("replay", r), nil
}

func (t *idemTx) complete(a map[string]any) error {
	key := t.user + "\x00" + fmt.Sprint(a["scope"]) + "\x00" + fmt.Sprint(a["key"])
	t.db.mu.Lock()
	defer t.db.mu.Unlock()
	r := t.db.rows[key]
	if r == nil || !t.mine[key] || r.status != 0 {
		return errors.New("the key is not claimed in this transaction")
	}
	st, _ := a["status"].(int)
	if st < 100 || st > 599 {
		return errors.New("status must be an HTTP status")
	}
	r.status = st
	if s, ok := a["body"].(string); ok && len(s) > 1<<20 {
		return errors.New("the answer is too large to keep")
	}
	if h, ok := a["header"].(json.RawMessage); ok {
		r.header = h
	}
	if s, ok := a["body"].(string); ok {
		r.body = &s
	}
	return nil
}

type idemRows struct {
	pgx.Rows
	row  json.RawMessage
	done bool
}

func (r *idemRows) Next() bool {
	if r.done {
		return false
	}
	r.done = true
	return true
}
func (r *idemRows) Scan(dest ...any) error { *(dest[0].(*[]byte)) = r.row; return nil }
func (r *idemRows) Err() error             { return nil }
func (r *idemRows) Close()                 {}
