package gatewayclient

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestRejectedHandshakesReleaseConnections(t *testing.T) {
	var open atomic.Int32
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		switch state {
		case http.StateNew:
			open.Add(1)
		case http.StateClosed:
			open.Add(-1)
		}
	}
	srv.Start()
	defer srv.Close()
	c, err := New(Config{URL: "ws" + srv.URL[len("http"):], Module: "m", Instance: "i", Version: "0", Address: "127.0.0.1:1", Prefixes: []string{"/api/v2/m"}, Capacity: 1,
		Token: func(context.Context) (string, error) { return "t", nil }})
	if err != nil {
		t.Fatal(err)
	}
	before := runtime.NumGoroutine()
	for range 8 {
		_, err := c.runSession(t.Context())
		var r *refusal
		if !errors.As(err, &r) || !r.handshake || r.code != http.StatusNotFound {
			t.Fatalf("expected handshake refusal, got %v", err)
		}
	}
	// Allow the transport and server loops to finish before closing the server.
	deadline := time.Now().Add(2 * time.Second)
	for open.Load() != 0 || runtime.NumGoroutine() > before+1 {
		if time.Now().After(deadline) {
			t.Fatalf("open connections: %d, goroutines: %d -> %d", open.Load(), before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
