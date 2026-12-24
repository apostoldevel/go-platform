package gatewayclient_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/apostoldevel/go-platform/internal/gatewaystub"
	"github.com/apostoldevel/go-platform/lib/gatewayclient"
)

// drainsAtOnce asserts that Drain and Run both end without a session, and
// that no connection is attempted afterwards.
func drainsAtOnce(t *testing.T, c *gatewayclient.Client, rec *gatewayclient.Recorder, done <-chan error, dials *atomic.Int32) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := c.Drain(ctx, "stop"); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run goes on after Drain")
	}
	rec.Wait(t, gatewayclient.EventDrained, time.Second)
	if s := c.State(); s != gatewayclient.Offline {
		t.Fatalf("state %s", s)
	}
	n := dials.Load()
	time.Sleep(50 * time.Millisecond)
	if dials.Load() != n {
		t.Fatal("connects after Drain")
	}
}

func TestDrain_WithoutSession_EndsAtOnce(t *testing.T) {
	long := func() time.Duration { return time.Minute }
	client := func(t *testing.T, url string, token func(context.Context) (string, error)) (*gatewayclient.Client, *gatewayclient.Recorder, *atomic.Int32) {
		rec, dials := gatewayclient.NewRecorder(), new(atomic.Int32)
		c, err := gatewayclient.New(gatewayclient.Config{URL: url, Module: "m", Instance: "i", Version: "0", Address: "127.0.0.1:1", Prefixes: []string{"/api/v2/m"}, Capacity: 1,
			Token: func(ctx context.Context) (string, error) {
				dials.Add(1)
				return token(ctx)
			},
			OnEvent: rec.Record, Reconnect: func(int) time.Duration { return long() }, ReconnectAfterRefusal: long})
		if err != nil {
			t.Fatal(err)
		}
		return c, rec, dials
	}
	token := func(context.Context) (string, error) { return "t", nil }

	t.Run("gateway unreachable, reconnect pause", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		url := "ws" + srv.URL[len("http"):] + "/gateway"
		srv.Close()
		c, rec, dials := client(t, url, token)
		_, done := run(t, c)
		rec.Wait(t, gatewayclient.EventConnectFailed, 2*time.Second)
		drainsAtOnce(t, c, rec, done, dials)
	})
	t.Run("handshake rejected, pause after refusal", func(t *testing.T) {
		stub := gatewaystub.New(t, gatewaystub.Options{Secret: testSecret, Audience: "gateway-test", HeartbeatInterval: 1})
		c, rec, dials := client(t, stub.URL(), token)
		_, done := run(t, c)
		rec.Wait(t, gatewayclient.EventHandshakeRejected, 2*time.Second)
		drainsAtOnce(t, c, rec, done, dials)
	})
	t.Run("handshake never answered", func(t *testing.T) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = l.Close() }()
		c, rec, dials := client(t, "ws://"+l.Addr().String()+"/gateway", token)
		_, done := run(t, c)
		conn, err := l.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = conn.Close() }()
		drainsAtOnce(t, c, rec, done, dials)
	})
	t.Run("token call never answered", func(t *testing.T) {
		asked := make(chan struct{})
		c, rec, dials := client(t, "ws://127.0.0.1:1/gateway", func(ctx context.Context) (string, error) {
			close(asked)
			<-ctx.Done()
			return "", ctx.Err()
		})
		_, done := run(t, c)
		<-asked
		drainsAtOnce(t, c, rec, done, dials)
	})
	t.Run("before Run", func(t *testing.T) {
		c, rec, dials := client(t, "ws://127.0.0.1:1/gateway", token)
		early := make(chan error, 1)
		go func() { early <- c.Drain(context.Background(), "early") }()
		time.Sleep(50 * time.Millisecond)
		_, done := run(t, c)
		drainsAtOnce(t, c, rec, done, dials)
		if err := <-early; err != nil {
			t.Fatal(err)
		}
	})
	t.Run("before Run with a blocked token call", func(t *testing.T) {
		c, rec, dials := client(t, "ws://127.0.0.1:1/gateway", func(ctx context.Context) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		})
		// Queue the drain synchronously. Cancel only the caller's wait so that
		// no second Drain can cancel the token call after Run starts.
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := c.Drain(ctx, "early"); !errors.Is(err, context.Canceled) {
			t.Fatalf("Drain: %v", err)
		}
		_, done := run(t, c)
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("pending drain did not cancel the token call")
		}
		rec.Wait(t, gatewayclient.EventDrained, time.Second)
		if n := dials.Load(); n != 1 {
			t.Fatalf("token calls: %d, want 1", n)
		}
	})
}

// A Drain after the client has drained has nothing to stop, and leaves
// nothing behind that would stop the next Run.
func TestDrain_AfterDrained_DoesNotStopTheNextRun(t *testing.T) {
	stub := gatewaystub.New(t, gatewaystub.Options{Secret: testSecret, Audience: "gateway-test", HeartbeatInterval: 1})
	c, _ := module(t, stub, nil)
	_, done := run(t, c)
	stub.WaitRegistrations(t, 1, 2*time.Second)
	for range 2 {
		if err := c.Drain(context.Background(), "stop"); err != nil {
			t.Fatal(err)
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	_, done = run(t, c)
	stub.WaitRegistrations(t, 2, 2*time.Second)
	select {
	case err := <-done:
		t.Fatalf("the next Run ended by a stale Drain: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
}
