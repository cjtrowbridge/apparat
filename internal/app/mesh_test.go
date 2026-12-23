// Reproduces a stale saved endpoint and an unreachable second hop without multicast.
// The same user must authenticate against the final worker on every path.
package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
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
	checkDistance(t, &n, w.Cluster, w.Fingerprint, b.peer.ID, 1)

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
	watch, stop := context.WithTimeout(ctx, 6*time.Second)
	defer stop()
	received := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		done <- client.WatchInference(watch, func() {
			select {
			case received <- struct{}{}:
			default:
			}
		})
	}()
	select {
	case <-received:
	case e := <-done:
		t.Fatal("routed subscription failed", e)
	case <-watch.Done():
		t.Fatal("no subscription hint")
	}
	bridge.Keys.Lock()
	select {
	case <-done:
		if watch.Err() != nil {
			t.Fatal("subscription ended only at deadline")
		}
	case <-watch.Done():
		t.Fatal("locked relay kept stream open")
	}
	mustInference(t, bridge.Keys.Unlock(""))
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
	checkDistance(t, &n, w.Cluster, w.Fingerprint, b.peer.ID, 2)
	n.mesh.fixture[b.peer.ID] = next.Addr().String()
	_, err = client.WhoAmI(ctx)
	if err == nil {
		t.Fatal("wrong bridge key accepted")
	}
	mustInference(t, n.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: second.peer.ID, Host: "neighbor"}))
	mustInference(t, second.p.db.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: identity.Fingerprint(key.Public()), Host: "client"}))
	n.mesh.fixture[second.peer.ID] = next.Addr().String()
	access, err = client.WhoAmI(ctx)
	mustInference(t, err)
	if access.Device != identity.Fingerprint(key.Public()) {
		t.Fatal("alternate path changed identity")
	}
	headless := workerFixture(t, user, key, provider.port)
	mustInference(t, headless.p.install(ctx, domain.InferenceRoster{Cluster: w.Cluster, Peers: []domain.InferencePeer{headless.peer, c.peer}}))
	via, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = via.Close()
	}()
	headless.p.runtime.mesh.fixture = map[string]string{c.peer.ID: c.peer.Address}
	go headless.p.runtime.acceptMesh(ctx, via)
	mustInference(t, n.database.SaveWorkerAccess(ctx, "worker-relay", "192.0.2.1:44571", headless.peer.ID, headless.c.Access))
	n.mesh.fixture = map[string]string{headless.peer.ID: via.Addr().String()}
	access, err = client.WhoAmI(ctx)
	mustInference(t, err)
	if access.Device != identity.Fingerprint(key.Public()) {
		t.Fatal("headless relay changed caller")
	}
	stranger := identity.NewSession(t.TempDir())
	mustInference(t, stranger.Install(nil, "", "plain", "", "", true))
	unregistered := Runtime{Keys: stranger, Personal: user, database: n.database}
	unregistered.mesh.fixture = n.mesh.fixture
	_, err = unregistered.meshDial(ctx, w.Cluster, c.peer.ID)
	if err == nil {
		t.Fatal("unregistered device bypassed headless admission")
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
	q.Version = 2
	if m.admit(q, "client", "bridge") {
		t.Fatal("incompatible route accepted")
	}
	q.Version = 1
	q.Expires = time.Now().Unix() - 1
	if m.admit(q, "client", "bridge") || stableAddress("127.0.0.1:11434", "44571") != "" {
		t.Fatal("expired or local route accepted")
	}
}

// Exercise the ordinary pool and recovery suite with the two worker endpoints
// accessible to the requesting console only through a separate GUI.
func routeFixtureClients(t *testing.T, user *identity.Personal, key *identity.Session, port int, targets ...*inferenceFixture) (*Runtime, *Runtime) {
	t.Helper()
	ctx := t.Context()
	origin := workerFixture(t, user, key, port)
	intermediary := workerFixture(t, user, key, port)
	n := Runtime{Keys: key, Personal: user, database: origin.p.db}
	b := Runtime{Keys: intermediary.p.keys, Personal: user, database: intermediary.p.db}
	mustInference(t, n.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: intermediary.peer.ID, Host: "relay"}))
	mustInference(t, b.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: identity.Fingerprint(key.Public()), Host: "sender"}))
	b.mesh.fixture = map[string]string{}
	for _, target := range targets {
		b.mesh.fixture[target.peer.ID] = target.peer.Address
		mustInference(t, b.database.SaveWorkerAccess(ctx, target.peer.ID, target.peer.Address, target.peer.ID, target.c.Access))
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	n.mesh.fixture = map[string]string{intermediary.peer.ID: listener.Addr().String()}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		b.acceptMesh(ctx, listener)
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		<-stopped
	})
	for i, target := range targets {
		w := domain.ClusterDevice{Fingerprint: target.peer.ID, Cluster: target.c.Access.Cluster, Address: net.JoinHostPort("127.0.0.1", strconv.Itoa(i+1))}
		mustInference(t, n.database.SaveWorkerAccess(ctx, target.peer.ID, w.Address, w.Fingerprint, target.c.Access))
		target.c, err = n.openWorkerPaths(ctx, w)
		mustInference(t, err)
	}
	return &n, &b
}

// An offline GUI directory must not become a device grant by accident.
// A separately authorized daemon path can later satisfy the positive case.
func TestMeshNoImplicitTransit(t *testing.T) {
	node := &Runtime{}
	directory := node.meshDirectory(t.Context(), "cluster")
	if len(directory.workers) != 0 || len(directory.gui) != 0 || directory.user != "" {
		t.Fatal("a node with no authority inherited relay access")
	}
	if node.permitMesh(t.Context(), meshRequest{Target: "worker"}, "caller", directory) {
		t.Fatal("unregistered relay authorized traffic")
	}
}

// Reopen the worker on a different port with the original database and keys.
// Only the discovery answer is simulated. Both endpoints require pinned TLS.
func TestMeshWorkerPortRecovery(t *testing.T) {
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	key := identity.NewSession(t.TempDir())
	mustInference(t, key.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	other := workerFixture(t, user, key, provider.port)
	worker := workerFixture(t, user, key, provider.port)
	n := Runtime{Keys: key, Personal: user, database: other.p.db}
	w := domain.ClusterDevice{Fingerprint: worker.peer.ID, Host: "moved", Address: worker.peer.Address, Cluster: worker.c.Access.Cluster}
	mustInference(t, n.database.SaveWorkerAccess(ctx, w.Host, w.Address, w.Fingerprint, worker.c.Access))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = listener.Close()
	}()
	worker.stop()
	replacement := httpapi.ServeWorkerListener(listener, worker.p.runtime.config.ArtifactsDir, worker.p.db, worker.p.keys, httpapi.WorkerSurface{Inference: worker.p})
	defer func() {
		mustInference(t, replacement.Close())
	}()
	answer := other.peer.Address
	n.ResolveSaved = func(context.Context, string, string) (string, error) {
		return answer, nil
	}
	checkSaved := func(expected string) {
		rows, err := n.database.KnownWorkers(ctx, user.Fingerprint())
		mustInference(t, err)
		if len(rows) != 1 || rows[0].Address != expected || rows[0].Fingerprint != w.Fingerprint {
			t.Fatal("unexpected saved worker after rediscovery")
		}
	}
	_, err = n.openSavedWorker(ctx, w)
	if err == nil {
		t.Fatal("accepted another worker on the proposed endpoint")
	}
	checkSaved(w.Address)
	answer = listener.Addr().String()
	client, err := n.openSavedWorker(ctx, w)
	mustInference(t, err)
	checkSaved(answer)
	access, err := client.WhoAmI(ctx)
	mustInference(t, err)
	if access.Device != worker.c.Access.Device || access.User != worker.c.Access.User {
		t.Fatal("endpoint migration changed the caller")
	}
	w.Address = answer
	n.ResolveSaved = func(context.Context, string, string) (string, error) {
		t.Fatal("rediscovered an already repaired direct route")
		return "", domain.ErrUnavailable
	}
	_, err = n.openSavedWorker(ctx, w)
	mustInference(t, err)
}

func TestMeshCatalogInterruption(t *testing.T) {
	if !catalogInterrupted(domain.ErrUnavailable) || !catalogInterrupted(context.DeadlineExceeded) {
		t.Fatal("lost route did not request a new connection")
	}
	for _, err := range []error{httpapi.ErrDenied, httpapi.ErrWorkspaceLocked, &httpapi.ChangedWorker{}, context.Canceled} {
		if catalogInterrupted(err) {
			t.Fatal("unexpected catalog retry")
		}
	}
}

// Complete the same role matrix through a paired relay once the member is
// approved. The owner changes policy independently of the routed reader.
func routedRoleClient(t *testing.T, member workspaceActor, reader *httpapi.WorkerClient, address string) *httpapi.WorkerClient {
	t.Helper()
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := inferenceFixture{c: reader, peer: domain.InferencePeer{Address: address, ID: reader.Worker}}
	origin, _ := routeFixtureClients(t, member.person, member.device, provider.port, &target)
	path, ok := origin.workerPaths.Load(reader.Access.User + "/" + reader.Worker)
	if !ok || path.(workerPath).name != "Apparat mesh" || target.c.Access.Device != reader.Access.Device {
		t.Fatal("role checks did not reach the worker through the expected relay")
	}
	return target.c
}

func TestMeshHashRecovery(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	a := workerFixture(t, actor.person, actor.device, provider.port)
	origin, relay := routeFixtureClients(t, actor.person, actor.device, provider.port, &a)
	const pool = "interactive"
	var head persistence.PolicyCursor
	change := func(edit identity.PolicyEdit) {
		t.Helper()
		edit.Base, edit.Cluster, edit.ID = head.Revision, a.c.Access.Cluster, edit.Kind
		event, err := a.c.ChangePolicy(ctx, actor.person, actor.device, edit, head.Hash)
		mustInference(t, err)
		head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	}
	change(identity.PolicyEdit{Kind: "order_on_worker", Target: a.peer.ID, Value: a.c.Access.User, Service: a.c.Access.Device})
	change(identity.PolicyEdit{Kind: "add_pool", Pool: pool})
	err := a.c.SubmitHash(ctx, pool, "withdraw", "fixture")
	if err == nil {
		t.Fatal("task accepted before service enrollment")
	}
	change(identity.PolicyEdit{Kind: "pool_service", Pool: pool, Target: a.peer.ID, Service: persistence.HashService, Value: "add"})
	// Seed pending work at the owner before the synchronous HTTP dispatcher runs.
	mustInference(t, a.p.db.SubmitHash(ctx, a.c.Access, pool, "withdraw", "fixture"))
	mustInference(t, a.c.Cancel(ctx, pool, "withdraw"))
	mustInference(t, a.c.SubmitHash(ctx, pool, "keep", "fixture"))
	relay.Keys.Lock()
	_, err = a.c.Result(ctx, pool, "keep")
	if err == nil {
		t.Fatal("result bypassed unavailable relay")
	}
	mustInference(t, relay.Keys.Unlock(""))
	result, err := a.c.Result(ctx, pool, "keep")
	mustInference(t, err)
	if result != fmt.Sprintf("%x\n", sha256.Sum256([]byte("fixture"))) {
		t.Fatal("unexpected task result")
	}
	mustInference(t, a.c.SubmitHash(ctx, pool, "keep", "fixture"))
	err = a.c.SubmitHash(ctx, pool, "keep", "conflicting")
	if err == nil {
		t.Fatal("task ID reused for different input")
	}
	history, err := a.c.QueueChanges(ctx, pool, 0)
	mustInference(t, err)
	if len(history) != 5 || history[1].State != "cancelled" || history[4].State != "succeeded" {
		t.Fatal("unexpected task transitions", history)
	}
	delta, err := a.c.QueueChanges(ctx, pool, history[3].Revision)
	mustInference(t, err)
	if len(delta) != 1 || delta[0] != history[4] || delta[0].ID != "keep" {
		t.Fatal("queue cursor did not recover the original result")
	}
	_, err = a.c.Result(ctx, pool, "withdraw")
	if err == nil {
		t.Fatal("cancelled task returned an artifact")
	}
	for range 3 {
		_, err = a.c.Sync(ctx, origin.database)
		mustInference(t, err)
	}
	rows, err := origin.database.LocalPoolTasks(ctx, a.c.Worker, a.c.Access, pool)
	mustInference(t, err)
	if len(rows) != 2 {
		t.Fatal("routed queue replica did not converge")
	}
}
