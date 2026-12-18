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
