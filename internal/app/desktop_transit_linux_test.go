// Reconcile real loopback-only sockets, including loss of a profile or grant.
// Never request a production port or bind a live external interface.
package app

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestTransitWithdrawal(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	const loop = "lo/loopback/local/127.0.0.1"
	active := map[string]bool{loop: true}
	grants := map[string]string{loop: "original"}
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
	if s.reconcile(ctx, grants, nil) != "transit_unavailable" || address != "" {
		t.Fatal("bound without a profile")
	}
	for _, withdraw := range []bool{true, false} {
		if s.reconcile(ctx, grants, active) != "transit_listening" {
			t.Fatal("missing listener")
		}
		existing := address
		if s.reconcile(ctx, grants, active) != "transit_listening" || existing != address {
			t.Fatal("unnecessary listener churn")
		}
		c, err := net.DialTimeout("tcp4", address, time.Second)
		mustInference(t, err)
		if withdraw {
			s.reconcile(ctx, nil, active)
		} else {
			s.reconcile(ctx, grants, nil)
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
		if s.reconcile(ctx, map[string]string{key: "original"}, profiles) != "transit_bind_failed" {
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
	grants := map[string]string{"test": "original"}
	start := func() {
		if s.reconcile(ctx, grants, profiles) != "transit_listening" {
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
	pending = nil
	for range 16 {
		pending = append(pending, dial())
	}
	expectClosed(dial())
	grants["test"] = "reinstated"
	start()
	for _, c := range pending {
		expectClosed(c)
	}
	c := dial()
	s.stop()
	expectClosed(c)
}

// Revoke through the embedded CLI between two desktop reads. The unaffected
// listener must keep its original ID even as the policy changes writers.
func TestTransitMixedWriters(t *testing.T) {
	ctx := t.Context()
	path := t.TempDir() + "/node.db"
	db, err := persistence.Open(ctx, path)
	mustInference(t, err)
	defer func() {
		_ = db.Close()
	}()
	mustInference(t, db.Migrate(ctx))
	active := map[string]bool{"a": true, "b": true}
	selectBoth := func() {
		edit, e := db.InterfaceSelection(ctx, active, nil)
		mustInference(t, e)
		edit.Selected = []string{"a", "b"}
		edit.Transit = edit.Selected
		_, e = db.InterfaceSelection(ctx, active, &edit)
		mustInference(t, e)
	}
	ids := func(mesh bool) map[string]string {
		got, e := db.ListenerGrants(ctx, mesh)
		mustInference(t, e)
		return got
	}
	selectBoth()
	incoming, transit := ids(false), ids(true)
	stale, err := db.InterfaceSelection(ctx, active, nil)
	mustInference(t, err)
	mustInference(t, discovery.Command(ctx, "revoke", path, "a").Run())
	if ids(false)["a"] != "" || ids(true)["a"] != "" {
		t.Fatal("CLI withdrawal ignored")
	}
	selectBoth()
	_, err = db.InterfaceSelection(ctx, active, &stale)
	if err == nil {
		t.Fatal("accepted a stale selection after CLI withdrawal")
	}
	for mesh, previous := range map[bool]map[string]string{false: incoming, true: transit} {
		current := ids(mesh)
		if current["a"] == "" || current["a"] == previous["a"] || current["b"] == "" || current["b"] != previous["b"] {
			t.Fatal("unexpected listener change after CLI and desktop edits")
		}
	}
}

func TestTransitUpdateAdmission(t *testing.T) {
	ctx := t.Context()
	var relay Runtime
	for range 500 {
		start := make(chan struct{})
		admitted := make(chan bool, 1)
		go func() {
			<-start
			admitted <- relay.mesh.beginForward()
		}()
		close(start)
		drained := relay.PrepareInferenceUpdate(ctx)
		forward := <-admitted
		if forward == drained {
			t.Fatal("idle relay must admit exactly one of stream and update")
		}
		if forward {
			relay.mesh.endForward()
		} else {
			relay.CancelInferenceUpdate(ctx)
		}
	}
}

func TestTransitUpdateMissingVoter(t *testing.T) {
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("fixture password")))
	device := fixtureDevice(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	relay := workerWithUpdateMode(t, user, device, provider.port, true)
	voter := workerFixture(t, user, device, provider.port)
	r := domain.InferenceRoster{Cluster: relay.c.Access.Cluster, Peers: []domain.InferencePeer{relay.peer, voter.peer}}
	mustInference(t, relay.p.install(ctx, r))
	mustInference(t, voter.p.install(ctx, r))
	voter.stop()
	n := relay.p.runtime
	n.config.ManagedWorker = true
	if n.PrepareManagedUpdate(ctx) {
		t.Fatal("accepted update without the other voter")
	}
	if !n.mesh.beginForward() {
		t.Fatal("failed withdrawal left relay disabled")
	}
	n.mesh.endForward()
	mustInference(t, n.database.FenceManagedUpdate(ctx))
	mustInference(t, n.database.ResumeManagedUpdate(ctx))
}
