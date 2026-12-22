package gatewaystub_test

import (
	"context"
	"testing"
	"time"

	"github.com/apostoldevel/go-platform/internal/gatewaystub"
	"github.com/apostoldevel/go-platform/lib/gatewayclient"
)

// The registration timer of a connection that has registered fires without
// closing it; under -race it also shows that the flag it reads is shared
// safely with the connection's own goroutine.
func TestRegisterTimeout_LeavesARegisteredConnection(t *testing.T) {
	stub := gatewaystub.New(t, gatewaystub.Options{Secret: "s", Audience: "gateway-test", HeartbeatInterval: 1, RegisterTimeout: 100 * time.Millisecond})
	c, err := gatewayclient.New(gatewayclient.Config{URL: stub.URL(), Module: "m", Instance: "i", Version: "0", Address: "127.0.0.1:1", Prefixes: []string{"/api/v2/m"}, Capacity: 1,
		Token: func(context.Context) (string, error) { return gatewaystub.ServiceToken("s", "gateway-test"), nil }})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = c.Run(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	stub.WaitRegistered(t, 2*time.Second)
	time.Sleep(300 * time.Millisecond)
	if codes := stub.CloseCodes(); len(codes) != 0 || stub.Registrations() != 1 {
		t.Fatalf("closed %v, registrations %d", codes, stub.Registrations())
	}
}
