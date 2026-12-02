package pgtx

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// onDaemonRoad has two witnesses, and each alone must put a call on the
// daemon road: the transaction handed to the handler (daemonTx) and the mark
// in its context (roadKey — a nested tx.Begin of the handler loses the
// wrapper but keeps the context). An integration test cannot tell them apart:
// doDaemon always sets both.
func TestOnDaemonRoad_EachWitnessAlone(t *testing.T) {
	bare := context.Background()
	marked := context.WithValue(bare, roadKey{}, true)
	if onDaemonRoad(bare, nil) {
		t.Fatal("neither witness: the direct road")
	}
	if !onDaemonRoad(bare, daemonTx{}) {
		t.Fatal("daemonTx alone must be the daemon road")
	}
	if !onDaemonRoad(marked, nil) {
		t.Fatal("the context mark alone must be the daemon road (a nested transaction of the handler)")
	}
	if !onDaemonRoad(marked, daemonTx{}) {
		t.Fatal("both witnesses: the daemon road")
	}
}

// SignOut on the daemon road is daemon.signout, never a call through
// daemon.call (which refuses a session that ends other than it began); the
// direct road calls api.signout by name.
func TestSignOut_RoadChoosesTheCall(t *testing.T) {
	tx := &signoutTx{ok: true}
	if err := SignOut(context.WithValue(context.Background(), roadKey{}, true), tx, true); err != nil {
		t.Fatal(err)
	}
	if tx.sql != "SELECT daemon.signout($1)" || len(tx.args) != 1 || tx.args[0] != true {
		t.Fatalf("daemon road: %q %v", tx.sql, tx.args)
	}
	// a refusal of the database is the caller's, not swallowed
	tx = &signoutTx{ok: false}
	if err := SignOut(context.WithValue(context.Background(), roadKey{}, true), tx, false); err == nil {
		t.Fatal("daemon.signout answered false: an error is expected")
	}
}

// The direct road reads api.signout's answer the same way: false is an error,
// true is nothing.
func TestSignOut_DirectRoadReadsTheAnswer(t *testing.T) {
	tx := &signoutTx{ok: true}
	if err := SignOut(context.Background(), tx, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tx.sql, "api.signout(pcloseall => $1)") || len(tx.args) != 1 || tx.args[0] != true {
		t.Fatalf("direct road: %q %v", tx.sql, tx.args)
	}
	tx = &signoutTx{ok: false}
	if err := SignOut(context.Background(), tx, false); err == nil {
		t.Fatal("api.signout answered false: an error is expected")
	}
}

// signoutTx answers QueryRow (the daemon road) and Query (the direct one) with ok; any other method of the transaction
// is a nil-pointer panic, which is the assertion that nothing else is called.
type signoutTx struct {
	pgx.Tx
	sql  string
	args []any
	ok   bool
}

type okRow struct{ ok bool }

func (r okRow) Scan(dest ...any) error { *(dest[0].(*bool)) = r.ok; return nil }

func (t *signoutTx) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	t.sql, t.args = sql, args
	return okRow{t.ok}
}

// Query is the direct road: one row, the JSON of the boolean.
func (t *signoutTx) Query(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
	t.sql, t.args = sql, args
	return &boolRows{ok: t.ok}, nil
}

type boolRows struct {
	pgx.Rows
	ok   bool
	done bool
}

func (r *boolRows) Next() bool {
	if r.done {
		return false
	}
	r.done = true
	return true
}

func (r *boolRows) Scan(dest ...any) error {
	*(dest[0].(*[]byte)) = []byte(strconv.FormatBool(r.ok))
	return nil
}
func (r *boolRows) Err() error { return nil }
func (r *boolRows) Close()     {}
