// Reproduces a stale saved endpoint and an unreachable second hop without multicast.
// The same user must authenticate against the final worker on every path.
package app

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMeshReconnect(t *testing.T) {
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	key := identity.NewSession(t.TempDir())
	mustInference(t, key.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	a := workerFixture(t, user, key, provider.port)
	b := workerFixture(t, user, key, provider.port)
	c := workerFixture(t, user, key, provider.port)
	n := Runtime{Keys: key, Personal: user, database: a.p.db}
	n.ResolveSaved = func(context.Context, string, string) (string, error) {
		return "", domain.ErrUnavailable
	}
	w := domain.ClusterDevice{Fingerprint: c.peer.ID, Address: c.peer.Address, Cluster: c.c.Access.Cluster}
	start := time.Now()
	client, err := n.openSavedWorker(ctx, w)
	mustInference(t, err)
	_, err = client.WhoAmI(ctx)
	mustInference(t, err)
	t.Log("direct authenticated read", time.Since(start))
	w.Address = "127.0.0.1:1"
	mustInference(t, n.database.SaveWorkerAccess(ctx, "target", w.Address, w.Fingerprint, c.c.Access))
	mustInference(t, b.p.db.SaveWorkerAccess(ctx, "target", c.peer.Address, w.Fingerprint, c.c.Access))
	mustInference(t, n.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: b.peer.ID, Host: "bridge", OS: "linux"}))
	mustInference(t, b.p.db.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: identity.Fingerprint(key.Public()), Host: "client", OS: "linux"}))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = listener.Close()
	}()
	bridge := Runtime{Keys: b.p.keys, Personal: user, database: b.p.db}
	bridge.mesh.fixture = map[string]string{c.peer.ID: c.peer.Address}
	n.mesh.fixture = map[string]string{b.peer.ID: listener.Addr().String()}
	go bridge.acceptMesh(ctx, listener)
	start = time.Now()
	client, err = n.openSavedWorker(ctx, w)
	if err != nil {
		t.Fatalf("no route via authorized GUI after %v: %v", time.Since(start), err)
	}
	access, err := client.WhoAmI(ctx)
	mustInference(t, err)
	if client.Worker != c.peer.ID || access.Device != identity.Fingerprint(key.Public()) {
		t.Fatal("wrong identity")
	}
	t.Log("routed authenticated read", time.Since(start))

	_, err = client.Inventory(ctx)
	mustInference(t, err)
	_, err = client.RemoteProjects(ctx)
	mustInference(t, err)
	_, err = client.Inference(ctx, domain.InferenceCommand{Operation: "status"})
	mustInference(t, err)
	_, err = n.meshDial(ctx, "other", c.peer.ID)
	if err == nil {
		t.Fatal("cross-cluster request accepted")
	}
	_, err = n.meshDial(ctx, w.Cluster, "arbitrary")
	if err == nil {
		t.Fatal("unknown target accepted")
	}
	second := workerFixture(t, user, key, provider.port)
	mustInference(t, second.p.db.SaveWorkerAccess(ctx, "target", c.peer.Address, w.Fingerprint, c.c.Access))
	mustInference(t, second.p.db.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: b.peer.ID, Host: "bridge"}))
	mustInference(t, b.p.db.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: second.peer.ID, Host: "neighbor"}))
	next, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = next.Close()
	}()
	relay := Runtime{Keys: second.p.keys, Personal: user, database: second.p.db}
	relay.mesh.fixture = map[string]string{c.peer.ID: c.peer.Address}
	go relay.acceptMesh(ctx, next)
	replacement, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = replacement.Close()
	}()
	first := Runtime{Keys: b.p.keys, Personal: user, database: b.p.db}
	first.mesh.fixture = map[string]string{second.peer.ID: next.Addr().String()}
	go first.acceptMesh(ctx, replacement)
	n.mesh.fixture[b.peer.ID] = replacement.Addr().String()
	access, err = client.WhoAmI(ctx)
	mustInference(t, err)
	if access.Device != identity.Fingerprint(key.Public()) {
		t.Fatal("two-hop device mismatch")
	}
	n.mesh.fixture[b.peer.ID] = next.Addr().String()
	_, err = client.WhoAmI(ctx)
	if err == nil {
		t.Fatal("wrong bridge key accepted")
	}
}

func TestMeshBounds(t *testing.T) {
	var m meshState
	q := meshRequest{Version: 1, Cluster: "cluster", Target: "worker", Path: []string{"client"}, Nonce: "0123456789abcdef0123456789abcdef", Expires: time.Now().Unix() + 8}
	if !m.admit(q, "client", "bridge") || m.admit(q, "client", "bridge") {
		t.Fatal("invalid duplicate filtering")
	}
	q.Nonce = "0123456789abcdef0123456789abcdee"
	for _, path := range [][]string{{}, {"other"}, {"bridge", "client"}, {"other", "other", "client"}, {"a", "b", "c", "d", "client"}} {
		q.Path = path
		if m.admit(q, "client", "bridge") {
			t.Fatal("invalid path accepted")
		}
	}
	q.Path = []string{"client"}
	q.Expires = time.Now().Unix() - 1
	if m.admit(q, "client", "bridge") || stableAddress("127.0.0.1:11434", "44571") != "" {
		t.Fatal("expired or local route accepted")
	}
}
