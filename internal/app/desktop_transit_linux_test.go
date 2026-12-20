// Reconcile real loopback-only sockets, including loss of a profile or grant.
// Never request a production port or bind a live external interface.
package app

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestTransitWithdrawal(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	const loop = "lo/loopback/local/127.0.0.1"
	active := map[string]bool{loop: true}
	address := ""
	listen := func(c context.Context, key, port string) (net.Listener, error) {
		l, err := discovery.ListenProfile(c, key, port)
		if err == nil {
			address = l.Addr().String()
		}
		return l, err
	}
	keys := identity.NewSession(t.TempDir())
	mustInference(t, keys.Install(nil, "", "plain", "", "", true))
	s := transitSupervisor{node: &Runtime{Keys: keys}, live: map[string]transitListener{}, listen: listen, port: "0"}
	defer s.stop()
	if s.reconcile(ctx, nil, active) != "transit_disabled" || address != "" {
		t.Fatal("bound without permission")
	}
	if s.reconcile(ctx, active, nil) != "transit_unavailable" || address != "" {
		t.Fatal("bound without a profile")
	}
	for _, withdraw := range []bool{true, false} {
		if s.reconcile(ctx, active, active) != "transit_listening" {
			t.Fatal("missing listener")
		}
		existing := address
		if s.reconcile(ctx, active, active) != "transit_listening" || existing != address {
			t.Fatal("unnecessary listener churn")
		}
		c, err := net.DialTimeout("tcp4", address, time.Second)
		mustInference(t, err)
		if withdraw {
			s.reconcile(ctx, nil, active)
		} else {
			s.reconcile(ctx, active, nil)
		}
		_ = c.SetReadDeadline(time.Now().Add(time.Second))
		var b [1]byte
		_, err = c.Read(b[:])
		_ = c.Close()
		timeout, ok := err.(net.Error)
		if err == nil || ok && timeout.Timeout() {
			t.Fatal("connection survived permission loss")
		}
		retry, err := net.DialTimeout("tcp4", address, time.Second)
		if err == nil {
			_ = retry.Close()
			t.Fatal("listener survived permission loss")
		}
	}
	for _, key := range []string{"lo/id/local/0.0.0.0", "lo/id/local/::", "lo/id/local/192.0.2.7", "/id/local/127.0.0.1"} {
		profiles := map[string]bool{key: true}
		if s.reconcile(ctx, profiles, profiles) != "transit_bind_failed" {
			t.Fatal("unsafe listener", key)
		}
	}
}

// Unexpected listener failure must release the supervisor slot even when
// every accepted connection is still waiting for its first handshake.
func TestTransitListenerFailureAtCapacity(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var listener net.Listener
	listen := func(context.Context, string, string) (net.Listener, error) {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		listener = l
		return l, err
	}
	s := transitSupervisor{node: &Runtime{Keys: fixtureDevice(t)}, live: map[string]transitListener{}, listen: listen}
	defer s.stop()
	profiles := map[string]bool{"test": true}
	start := func() {
		if s.reconcile(ctx, profiles, profiles) != "transit_listening" {
			t.Fatal("transit did not start")
		}
	}
	start()
	dial := func() net.Conn {
		c, err := net.DialTimeout("tcp4", listener.Addr().String(), time.Second)
		mustInference(t, err)
		t.Cleanup(func() {
			_ = c.Close()
		})
		return c
	}
	expectClosed := func(c net.Conn) {
		mustInference(t, c.SetReadDeadline(time.Now().Add(time.Second)))
		var b [1]byte
		_, err := c.Read(b[:])
		timeout, ok := err.(net.Error)
		if err == nil || ok && timeout.Timeout() {
			t.Fatal("expected closed stream")
		}
	}
	var pending []net.Conn
	for range 16 {
		pending = append(pending, dial())
	}
	expectClosed(dial())
	mustInference(t, listener.Close())
	select {
	case <-s.live["test"].done:
	case <-time.After(time.Second):
		t.Fatal("failed listener still holds the supervisor slot")
	}
	for _, c := range pending {
		expectClosed(c)
	}
	start()
	c := dial()
	s.stop()
	expectClosed(c)
}
