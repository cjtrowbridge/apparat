// Exercise real authenticated connections with distinct keys and isolated SQLite stores.
// Timed cases use a synthetic receipt time instead of sleeping for five minutes.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestDeviceRequestInbox(t *testing.T) {
	ctx := t.Context()
	path, _ := windowFixture(t)
	n := openWindow(t, path)
	admin := fixtureActor(t, "Admin")
	guest := fixtureActor(t, "Guest")
	n.Personal, n.Keys = admin.person, admin.device
	peer := domain.PoolDevice{ID: identity.Fingerprint(guest.device.Public()), Host: "test-laptop", OS: "linux"}
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1}
	p, err := n.queueDevice(ctx, peer, addr, "identity", time.Now().Add(-5*time.Minute))
	mustInference(t, err)
	rows, err := n.DeviceRequests(ctx)
	mustInference(t, err)
	if len(rows) != 0 || n.DecideDevice(ctx, p.view.ID, "approve") == nil {
		t.Fatal("expired request actionable")
	}
	// The old connection can still be waiting when a new request arrives.
	now := time.Now()
	replacement, err := n.queueDevice(ctx, peer, addr, "identity", now)
	mustInference(t, err)
	select {
	case ok := <-p.decision:
		if ok {
			t.Fatal("expired connection approved")
		}
	default:
		t.Fatal("expired connection retained")
	}
	// Simulate sleep while a monotonic timer has time remaining.
	replacement.view.Expires = time.Now().UnixMilli()
	if n.DecideDevice(ctx, replacement.view.ID, "approve") == nil {
		t.Fatal("displayed expiration ignored after sleep")
	}
	disconnected, cancel := context.WithCancel(ctx)
	_, err = n.queueDevice(disconnected, peer, addr, "relay", now)
	cancel()
	mustInference(t, err)
	a, err := n.queueDevice(ctx, peer, addr, "relay", now)
	mustInference(t, err)
	if !a.until.Equal(now.Add(300 * time.Second)) {
		t.Fatal("incorrect request lifetime")
	}
	_, err = n.queueDevice(ctx, peer, addr, "identity", now)
	if err == nil {
		t.Fatal("duplicate request replaced original scope")
	}
	mustInference(t, n.DecideDevice(ctx, a.view.ID, "deny"))
	if <-a.decision {
		t.Fatal("denial released data")
	}
	b, err := n.queueDevice(ctx, peer, addr, "identity", now)
	mustInference(t, err)
	if n.DecideDevice(ctx, a.view.ID, "approve") == nil || n.DecideDevice(ctx, b.view.ID, "other") == nil {
		t.Fatal("stale or unknown action accepted")
	}
	mustInference(t, n.DecideDevice(ctx, b.view.ID, "block"))
	if <-b.decision {
		t.Fatal("blocking approved a transfer")
	}
	mustInference(t, n.database.Close())
	n = openWindow(t, path)
	n.Keys, n.Personal = admin.device, admin.person
	for _, kind := range []string{"relay", "identity"} {
		_, err = n.queueDevice(ctx, peer, addr, kind, time.Now())
		if err == nil {
			t.Fatal("block lost after restart")
		}
	}
}

// Cut the next response after the owner has made a decision.
type interruptedDeviceReply struct {
	net.Conn
	armed atomic.Bool
	cut   atomic.Bool
}

func (c *interruptedDeviceReply) Read(buf []byte) (int, error) {
	n, err := c.Conn.Read(buf)
	if n > 0 && c.armed.Load() {
		c.cut.Store(true)
		_ = c.Close()
		return 1, net.ErrClosed
	}
	return n, err
}

func TestDeviceRequestExchange(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	path, _ := windowFixture(t)
	n := openWindow(t, path)
	owner := fixtureActor(t, "Owner")
	n.Keys, n.Personal = owner.device, owner.person
	n.config.DesktopService = true
	admin := identity.Fingerprint(n.Keys.Public())
	provider := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, n.Personal, n.Keys, provider.port)
	w := worker.peer
	phonePath, _ := windowFixture(t)
	phone := openWindow(t, phonePath)
	phone.Personal = n.Personal
	phone.Keys = identity.NewSession(t.TempDir())
	mustInference(t, phone.Keys.Install(nil, "", "plain", "", "", true))
	mustInference(t, phone.Keys.SetHostname("test-phone"))
	origin, err := httpapi.OpenWorker(ctx, w.Address, w.ID, phone.Personal, phone.Keys)
	mustInference(t, err)
	mustInference(t, phone.database.SaveWorkerAccess(ctx, "test-worker", "127.0.0.1:1", w.ID, origin.Access))
	mustInference(t, phone.database.RememberGUIPeer(ctx, n.DirectoryOwner(), domain.PoolDevice{ID: admin, Host: "owner-desktop"}))
	profile, proof, err := n.Personal.Credentials(n.Keys.Public())
	mustInference(t, err)
	mustInference(t, n.database.RememberDevice(ctx, profile, proof))
	n.mesh.fixture = map[string]string{w.ID: w.Address}
	mustInference(t, n.database.SaveWorkerAccess(ctx, "test-worker", w.Address, w.ID, worker.c.Access))
	_, err = worker.c.Sync(ctx, n.database)
	mustInference(t, err)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	done := make(chan struct{})
	go func() {
		n.acceptMesh(ctx, listener)
		close(done)
	}()
	defer func() {
		cancel()
		<-done
	}()
	client := identity.NewSession(t.TempDir())
	mustInference(t, client.Install(nil, "", "plain", "", "", true))
	mustInference(t, client.SetHostname("relay-test"))
	pin := identity.Fingerprint(client.Public())
	issue := func(kind, key string) chan deviceReply {
		ch := make(chan deviceReply, 1)
		conn, e := net.Dial("tcp", listener.Addr().String())
		mustInference(t, e)
		go func() {
			reply, _ := requestDevice(ctx, conn, client, key, kind)
			_ = conn.Close()
			ch <- reply
		}()
		return ch
	}
	wait := func(want int) []domain.DeviceRequest {
		t.Helper()
		limit := time.Now().Add(4 * time.Second)
		for time.Now().Before(limit) {
			rows, e := n.DeviceRequests(ctx)
			mustInference(t, e)
			if len(rows) == want {
				return rows
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("request count did not converge")
		return nil
	}
	sender, err := n.inspectSender(ctx, listener.Addr().String())
	if err == nil || sender.ID != "" {
		t.Fatal("accepted own device as a sender")
	}
	receiver := &Runtime{Keys: client}
	sender, err = receiver.inspectSender(ctx, listener.Addr().String())
	mustInference(t, err)
	if sender.ID != admin {
		t.Fatal("wrong sender pin")
	}
	abandoned, err := net.Dial("tcp", listener.Addr().String())
	mustInference(t, err)
	go func() {
		_, _ = requestDevice(ctx, abandoned, client, admin, "identity")
	}()
	old := wait(1)[0]
	_ = abandoned.Close()
	wait(0)
	if n.DecideDevice(ctx, old.ID, "approve") == nil {
		t.Fatal("authorized a disconnected requester")
	}
	<-issue("identity", pin)
	wait(0)
	for _, kind := range []string{"identity", "relay"} {
		wire, e := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
		mustInference(t, e)
		interrupted := &interruptedDeviceReply{Conn: wire}
		call, stop := context.WithTimeout(ctx, 8*time.Second)
		failed := make(chan bool, 1)
		go func() {
			partial, e := requestDevice(call, interrupted, client, admin, kind)
			_ = wire.Close()
			failed <- e != nil && partial.Grant == nil && len(partial.Identity) == 0
		}()
		previous := wait(1)[0]
		interrupted.armed.Store(true)
		mustInference(t, n.DecideDevice(ctx, previous.ID, "approve"))
		rejected := <-failed
		stop()
		wait(0)
		if !rejected || !interrupted.cut.Load() || n.DecideDevice(ctx, previous.ID, "approve") == nil {
			t.Fatal("partial response or reusable approval", kind)
		}
		ch := issue(kind, admin)
		r := wait(1)[0]
		if r.ID == previous.ID || r.Kind != kind || r.Device != pin || r.Host != "relay-test" {
			t.Fatal("wrong requester presented")
		}
		mustInference(t, n.DecideDevice(ctx, r.ID, "approve"))
		var reply deviceReply
		select {
		case reply = <-ch:
		case <-time.After(10 * time.Second):
			t.Fatal("no response")
		}
		if kind == "identity" {
			if reply.Grant != nil || len(reply.Identity) == 0 {
				t.Fatal("missing isolated identity response")
			}
			checkApprovedIdentity(t, client, admin, reply.Identity, worker)
			clear(reply.Identity)
			continue
		}
		if reply.Grant == nil || len(reply.Identity) != 0 || !reply.Grant.valid(pin, admin) {
			t.Fatal("relay authority missing or leaked personal data")
		}
		root, _ := windowFixture(t)
		relay := openWindow(t, root)
		relay.Keys = client
		relay.Personal = identity.NewPersonal(t.TempDir())
		relay.config.DesktopService = true
		raw, err := json.Marshal(reply.Grant)
		mustInference(t, err)
		mustInference(t, relay.database.InstallRelay(ctx, "", string(raw)))
		d := relay.meshDirectory(ctx, worker.c.Access.Cluster)
		_, binding, err := n.Personal.Credentials(n.Keys.Public())
		mustInference(t, err)
		q := meshRequest{Cluster: worker.c.Access.Cluster, Target: w.ID, Binding: binding}
		if !relay.permitMesh(ctx, q, admin, d) || relay.permitMesh(ctx, q, pin, d) || len(relay.meshDirectory(ctx, "other").workers) > 0 {
			t.Fatal("incorrect relay permissions")
		}
		alternate, err := net.Listen("tcp", "127.0.0.1:0")
		mustInference(t, err)
		relay.mesh.fixture = map[string]string{w.ID: w.Address}
		altDone := make(chan struct{})
		go func() {
			relay.acceptMesh(ctx, alternate)
			close(altDone)
		}()
		defer func() {
			cancel()
			<-altDone
		}()
		phone.mesh.fixture = map[string]string{admin: listener.Addr().String(), pin: alternate.Addr().String()}
		workerRow := domain.ClusterDevice{Fingerprint: w.ID, Cluster: q.Cluster, Address: "127.0.0.1:1"}
		for _, stage := range []string{"original", "alternate"} {
			via, e := phone.openSavedWorker(ctx, workerRow)
			mustInference(t, e)
			who, e := via.WhoAmI(ctx)
			mustInference(t, e)
			if who.Device != phone.DeviceFingerprint() || phone.database.RelayHint(ctx, hintKey(n.DirectoryOwner(), q.Cluster, w.ID)) == "" {
				t.Fatal("missing hint or wrong device", stage)
			}
			if stage == "original" {
				_ = listener.Close()
				<-done
			}
		}
		reply.Grant.Scope.Targets[0].Address = "192.0.2.1:4444"
		if reply.Grant.valid(pin, admin) {
			t.Fatal("unsigned directory change accepted")
		}
	}
}

func TestMeshSearchRecovery(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	p := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, actor.person, actor.device, p.port)
	origin, relay := routeFixtureClients(t, actor.person, actor.device, p.port, &worker)
	cluster, target := worker.c.Access.Cluster, worker.peer.ID
	d := origin.meshDirectory(ctx, cluster)
	origin.mesh.mu.Lock()
	clear(origin.mesh.routes)
	clear(origin.mesh.observed)
	origin.mesh.mu.Unlock()
	id := identity.Fingerprint(relay.Keys.Public())
	// Five distinct peers have the same display name. Four are offline.
	offline, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	addr := offline.Addr().String()
	mustInference(t, offline.Close())
	for _, prefix := range []string{"!a", "!b", "!c", "!d"} {
		pin := prefix + id[2:]
		d.gui[pin] = d.gui[id]
		origin.mesh.fixture[pin] = addr
	}
	var attempt int
	dial := func(call context.Context, _, _ string) (net.Conn, error) {
		attempt++
		q := meshRequest{Version: 1, Cluster: cluster, Target: target, Nonce: fmt.Sprintf("%032x", attempt), Expires: time.Now().Unix() + 8}
		return origin.meshConnect(call, q, d, false)
	}
	open := func() (*httpapi.WorkerClient, error) {
		return httpapi.OpenRoutedWorker(ctx, worker.peer.Address, target, actor.person, actor.device, dial)
	}
	_, err = open()
	if err == nil || attempt != 1 {
		t.Fatal("exceeded four attempts")
	}
	client, err := open()
	mustInference(t, err)
	who, err := client.WhoAmI(ctx)
	mustInference(t, err)
	if who.Device != worker.c.Access.Device || client.Worker != target {
		t.Fatal("retry changed caller or destination")
	}
}

// An unresponsive preferred neighbor must leave time to authenticate through
// another route during the same read. The idle listener never answers TLS.
func TestMeshSilentNeighbor(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	p := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, actor.person, actor.device, p.port)
	origin, relay := routeFixtureClients(t, actor.person, actor.device, p.port, &worker)
	cluster, target := worker.c.Access.Cluster, worker.peer.ID
	d := origin.meshDirectory(ctx, cluster)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = l.Close()
	}()
	other := identity.NewSession(t.TempDir())
	mustInference(t, other.Install(nil, "", "plain", "", "", true))
	id := identity.Fingerprint(other.Public())
	mustInference(t, origin.database.RememberGUIPeer(ctx, d.user, domain.PoolDevice{ID: id, Host: "silent"}))
	origin.mesh.fixture[id] = l.Addr().String()
	key := identity.Fingerprint(actor.device.Public()) + "/" + d.user + "/" + cluster + "/" + target
	// Seed a formerly responsive first hop with the same distance and
	// lowest cost bucket as the working alternate.
	now := time.Now()
	origin.mesh.observeRoute(key, routeReport{Origin: id, Hops: 1, Sequence: 1, Expires: now.Add(30 * time.Second).UnixMilli()}, now, now)
	origin.mesh.remember(key, meshHint{}, meshHint{peer: id, until: now.Add(30 * time.Second)})
	call, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	start := time.Now()
	who, err := worker.c.WhoAmI(call)
	mustInference(t, err)
	origin.mesh.mu.Lock()
	selected := origin.mesh.routes[key].peer
	origin.mesh.mu.Unlock()
	if selected != identity.Fingerprint(relay.Keys.Public()) || who.Device != worker.c.Access.Device || worker.c.Worker != target {
		t.Fatal("wrong alternate, caller or destination")
	}
	mustInference(t, l.(*net.TCPListener).SetDeadline(time.Now().Add(time.Second)))
	conn, err := l.Accept()
	mustInference(t, err)
	_ = conn.Close()
	t.Log("authenticated read with silent preferred relay", time.Since(start))
}

func TestMeshRouteCache(t *testing.T) {
	var m meshState
	expiry := time.Now().Add(time.Minute)
	for i := range 256 {
		m.remember(fmt.Sprintf("worker-%03d", i), meshHint{}, meshHint{after: "offline", until: expiry})
	}
	success := meshHint{peer: "working", until: expiry.Add(time.Minute)}
	m.remember("worker-001", meshHint{}, success)
	m.remember("worker-001", meshHint{}, meshHint{after: "delayed failure", until: expiry})
	if m.routes["worker-001"] != success || len(m.routes) != 256 {
		t.Fatal("late failure displaced success or update evicted another route")
	}
	m.remember("replacement", meshHint{}, success)
	_, exists := m.routes["worker-000"]
	if exists || len(m.routes) != 256 || m.routes["replacement"] != success || m.routes["worker-001"] != success {
		t.Fatal("wrong eviction at capacity")
	}
}
