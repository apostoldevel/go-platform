package pgtx

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgproto3"
)

// sqlServer speaks enough of the PostgreSQL protocol to start and end a
// transaction, and refuses every other statement with SQLSTATE XX000.
func sqlServer(t *testing.T) (dsn string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serveSQL(c)
		}
	}()
	return "postgres://u:p@" + l.Addr().String() + "/d?sslmode=disable&default_query_exec_mode=simple_protocol"
}

func serveSQL(c net.Conn) {
	defer func() { _ = c.Close() }()
	b := pgproto3.NewBackend(c, c)
	if _, err := b.ReceiveStartupMessage(); err != nil {
		return
	}
	status := byte('I')
	b.Send(&pgproto3.AuthenticationOk{})
	b.Send(&pgproto3.ParameterStatus{Name: "standard_conforming_strings", Value: "on"})
	b.Send(&pgproto3.ParameterStatus{Name: "client_encoding", Value: "UTF8"})
	b.Send(&pgproto3.BackendKeyData{ProcessID: 1, SecretKey: []byte{0, 0, 0, 1}})
	b.Send(&pgproto3.ReadyForQuery{TxStatus: status})
	for b.Flush() == nil {
		m, err := b.Receive()
		if err != nil {
			return
		}
		q, ok := m.(*pgproto3.Query)
		if !ok {
			return
		}
		switch verb := strings.ToLower(strings.Fields(q.String + " ;")[0]); verb {
		case "begin", "rollback", "reset":
			if status = 'I'; verb == "begin" {
				status = 'T'
			}
			b.Send(&pgproto3.CommandComplete{CommandTag: []byte(strings.ToUpper(verb))})
		default:
			if status == 'T' {
				status = 'E'
			}
			b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "XX000", Message: "broken"})
		}
		b.Send(&pgproto3.ReadyForQuery{TxStatus: status})
	}
}

// answer runs one request on r and returns the response a handler would send.
func answer(t *testing.T, r *Runner) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := r.Do(ctx, Session{Token: "t", Code: "c"}, &Request{Method: "GET", Path: "/x"}, func(context.Context, pgx.Tx) error {
		t.Error("handler ran without a session")
		return nil
	})
	var p *problem.Problem
	if !errors.As(err, &p) {
		t.Fatalf("err %v, want a problem", err)
	}
	rec := httptest.NewRecorder()
	p.Write(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	return rec
}

var roads = map[string]Features{"direct": {}, "daemon": {Daemon: true}}

// A pool with every connection taken is 503 with Retry-After; the same
// request on the same pool with a free connection reaches the database, and
// what the database fails with stays 500 without the header.
func TestDo_BusyPoolIs503_SQLErrorIs500(t *testing.T) {
	for name, f := range roads {
		t.Run(name, func(t *testing.T) {
			pool, err := NewPool(context.Background(), sqlServer(t), WithMaxConns(1))
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			r := &Runner{Pool: pool, BeginTimeout: 200 * time.Millisecond, Features: f}
			held, err := pool.Acquire(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			rec := answer(t, r)
			held.Release()
			if rec.Code != 503 || rec.Header().Get("Retry-After") != "1" || !strings.Contains(rec.Body.String(), `"urn:apostol:error:database-unavailable"`) {
				t.Errorf("busy pool: %d Retry-After %q %s", rec.Code, rec.Header().Get("Retry-After"), rec.Body)
			}
			r.BeginTimeout = 2 * time.Second
			rec = answer(t, r)
			if rec.Code != 500 || rec.Header().Get("Retry-After") != "" || !strings.Contains(rec.Body.String(), `"urn:apostol:error:internal"`) {
				t.Errorf("SQL error: %d Retry-After %q %s", rec.Code, rec.Header().Get("Retry-After"), rec.Body)
			}
		})
	}
}

// The connection's own timeout, shorter than BeginTimeout, is the same wait.
func TestDo_ConnectTimeoutIs503(t *testing.T) {
	pool, err := NewPool(context.Background(), silentServer(t)+"&connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if rec := answer(t, &Runner{Pool: pool, BeginTimeout: 4 * time.Second}); rec.Code != 503 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

// Not a wait: a refused connection and a client that hung up stay 500.
func TestDo_OtherBeginFailuresAre500(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	refused, err := NewPool(context.Background(), "postgres://u:p@"+addr+"/d?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer refused.Close()
	if rec := answer(t, &Runner{Pool: refused}); rec.Code != 500 {
		t.Errorf("refused connection: %d %s", rec.Code, rec.Body)
	}

	silent, err := NewPool(context.Background(), silentServer(t))
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)
	err = (&Runner{Pool: silent}).Do(ctx, Session{}, &Request{}, nil)
	var p *problem.Problem
	if !errors.As(err, &p) || p.Status != 500 {
		t.Errorf("cancelled request: %v", err)
	}
}

func TestNotStartedNetworkTimeout(t *testing.T) {
	for _, tc := range []struct {
		cause  error
		status int
	}{
		{os.ErrDeadlineExceeded, http.StatusServiceUnavailable},
		{net.ErrClosed, http.StatusInternalServerError},
	} {
		err := (&Runner{}).notStarted(&net.OpError{Op: "dial", Net: "tcp", Err: tc.cause})
		var p *problem.Problem
		if !errors.As(err, &p) || p.Status != tc.status {
			t.Errorf("%v: got %v, want HTTP %d", tc.cause, err, tc.status)
		}
	}
}
