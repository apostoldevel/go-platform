package pgtx

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/apostoldevel/go-platform/lib/problem"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
)

const (
	boolOID = 16
	int8OID = 20
	int4OID = 23
	textOID = 25
)

// roadServer answers the statements of both request roads and records them;
// fail names a statement it refuses.
type roadServer struct {
	fail string

	mu  sync.Mutex
	sql []string
}

func (s *roadServer) start(t *testing.T) (dsn string) {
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
			go s.serve(c)
		}
	}()
	return "postgres://u:p@" + l.Addr().String() + "/d?sslmode=disable&default_query_exec_mode=simple_protocol"
}

func (s *roadServer) serve(c net.Conn) {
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
	row := func(oids []uint32, values ...any) {
		fields := make([]pgproto3.FieldDescription, len(values))
		cells := make([][]byte, len(values))
		for i, v := range values {
			fields[i] = pgproto3.FieldDescription{Name: []byte{'a' + byte(i)}, DataTypeOID: oids[i], DataTypeSize: -1, TypeModifier: -1}
			if v != nil {
				cells[i] = []byte(v.(string))
			}
		}
		b.Send(&pgproto3.RowDescription{Fields: fields})
		b.Send(&pgproto3.DataRow{Values: cells})
		b.Send(&pgproto3.CommandComplete{CommandTag: []byte("SELECT 1")})
	}
	for b.Flush() == nil {
		m, err := b.Receive()
		if err != nil {
			return
		}
		q, ok := m.(*pgproto3.Query)
		if !ok {
			return
		}
		sql := strings.TrimSpace(q.String)
		s.mu.Lock()
		s.sql = append(s.sql, sql)
		s.mu.Unlock()
		has := func(sub string) bool { return strings.Contains(sql, sub) }
		switch {
		case s.fail != "" && has(s.fail):
			// a failed COMMIT ends the transaction, as PostgreSQL reports it
			switch {
			case sql == "commit":
				status = 'I'
			case status == 'T':
				status = 'E'
			}
			b.Send(&pgproto3.ErrorResponse{Severity: "ERROR", Code: "P0001", Message: "ERR-400-001: raised text"})
		case has("daemon.begin("):
			row([]uint32{boolOID, int4OID, textOID, textOID}, "t", nil, nil, nil)
		case has("api.authorize"):
			row([]uint32{boolOID, textOID}, "t", nil)
		case has("daemon.end(") || has("api.log_request("):
			row([]uint32{int8OID}, "7")
		case has("daemon.error(") || has("api.get_error_by_code("):
			row([]uint32{textOID}, "Catalogue title")
		case has("api.parse_message("):
			row([]uint32{int4OID, textOID, textOID}, "400001", "parsed detail", "ERR-400-001")
		default:
			verb := strings.ToUpper(strings.Fields(sql + " ;")[0])
			switch {
			case verb == "BEGIN":
				status = 'T'
			case verb == "COMMIT", verb == "ROLLBACK" && !strings.Contains(strings.ToUpper(sql), "SAVEPOINT"):
				status = 'I'
			case verb == "ROLLBACK":
				status = 'T'
			}
			b.Send(&pgproto3.CommandComplete{CommandTag: []byte(verb)})
		}
		b.Send(&pgproto3.ReadyForQuery{TxStatus: status})
	}
}

func (s *roadServer) journal() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, q := range s.sql {
		if strings.Contains(q, "daemon.end(") || strings.Contains(q, "api.log_request(") {
			out = append(out, q)
		}
	}
	return strings.Join(out, "\n")
}

// A refusal is titled from the catalogue without a second connection while
// the request still holds its own: with a pool of one the title arrives at
// once, and the journal line is the same.
func TestDo_RefusalTitleNeedsNoSecondConnection(t *testing.T) {
	raised := &pgconn.PgError{Code: "P0001", Message: "ERR-400-001: raised text"}
	direct := Features{AuthorizeLocal: true, LogRequest: true, LogRequestErr: true, ParseMessage: true}
	for _, c := range []struct {
		name     string
		features Features
		fail     string // the statement the database refuses
		handler  error
		detail   string
		journal  []string
	}{
		{"daemon, handler", Features{Daemon: true}, "", raised, "raised text", []string{"'400'", "'ERR-400-001: raised text'"}},
		{"daemon, commit", Features{Daemon: true}, "commit", nil, "raised text", nil},
		{"direct, handler", direct, "", raised, "parsed detail", []string{"'400'", "'ERR-400-001'"}},
		{"direct, handler, no journal", Features{ParseMessage: true}, "", raised, "parsed detail", nil},
		{"direct, authorize", direct, "api.authorize", nil, "parsed detail", []string{"'400'", "'ERR-400-001'"}},
		{"direct, log_request", direct, "api.log_request(", nil, "parsed detail", nil},
		{"direct, commit", direct, "commit", nil, "parsed detail", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &roadServer{fail: c.fail}
			pool, err := NewPool(context.Background(), s.start(t), WithMaxConns(1))
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			r := &Runner{Pool: pool, Features: c.features}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			started := time.Now()
			err = r.Do(ctx, Session{Token: "t", Code: "c"}, &Request{Method: "POST", Path: "/x"}, func(context.Context, pgx.Tx) error {
				return c.handler
			})
			took := time.Since(started)
			var p *problem.Problem
			if !errors.As(err, &p) {
				t.Fatalf("err %v, want a problem", err)
			}
			if p.Title != "Catalogue title" || p.Detail != c.detail || p.Status != 400 {
				t.Errorf("problem %d %q %q, want 400 %q %q", p.Status, p.Title, p.Detail, "Catalogue title", c.detail)
			}
			if took > time.Second {
				t.Errorf("the refusal took %v: it waited for a connection the request holds", took)
			}
			line := s.journal()
			for _, want := range c.journal {
				if !strings.Contains(line, want) {
					t.Errorf("journal line %q, want %s in it", line, want)
				}
			}
		})
	}
}
