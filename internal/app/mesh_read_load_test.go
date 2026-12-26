// Observe each TLS connection in parallel authenticated reads during relay changes.
// Use disposable GUI peers and count successful first hops without logging addresses.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMeshConcurrentReadPaths(t *testing.T) {
	dir := t.TempDir()
	person := identity.NewPersonal(dir)
	mustInference(t, person.Create("Owner", []byte("fixture password")))
	key := fixtureDevice(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	owner := workerFixture(t, person, key, provider.port)
	want := owner.c.Access
	origin, primary := routeFixtureClients(t, person, key, provider.port, &owner)
	backup := addBackupRelay(t, origin, owner, person, dir)
	first := origin.mesh.fixture[primary.DeviceFingerprint()]
	second := origin.mesh.fixture[backup.DeviceFingerprint()]
	if first == "" || second == "" || first == second {
		t.Fatal("expected distinct relay listeners")
	}
	run := func(name, address string) {
		t.Run(name, func(t *testing.T) {
			var readers sync.WaitGroup
			start := make(chan struct{})
			for range 4 {
				readers.Go(func() {
					<-start
					var mu sync.Mutex
					var hops []string
					dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
						c, err := origin.meshDial(ctx, want.Cluster, owner.peer.ID)
						if err == nil {
							mu.Lock()
							hops = append(hops, c.RemoteAddr().String())
							mu.Unlock()
						}
						return c, err
					}
					client, err := httpapi.OpenRoutedWorker(t.Context(), "127.0.0.1:1", owner.peer.ID, person, key, dial)
					if address == "" {
						mu.Lock()
						defer mu.Unlock()
						if err == nil || len(hops) != 0 {
							t.Error("accepted a route with both relay keys locked")
						}
						return
					}
					if err != nil {
						t.Error(err)
						return
					}
					access, err := client.WhoAmI(t.Context())
					if err != nil || client.Worker != owner.peer.ID || access != want {
						t.Error("worker or caller changed", err)
					}
					mu.Lock()
					defer mu.Unlock()
					if len(hops) != 3 {
						t.Error("expected challenge, login and protected read", len(hops))
					}
					for phase, hop := range hops {
						if hop != address {
							t.Error("unexpected first hop in phase", phase)
						}
					}
				})
			}
			close(start)
			readers.Wait()
		})
	}
	run("warm primary", first)
	primary.Keys.Lock()
	run("alternate", second)
	backup.Keys.Lock()
	run("unavailable", "")
	mustInference(t, primary.Keys.Unlock(""))
	run("recovered primary", first)
	mustInference(t, backup.Keys.Unlock(""))
	run("both available", first)

	t.Run("handoff within login", func(t *testing.T) {
		var mu sync.Mutex
		var hops []string
		dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
			mu.Lock()
			defer mu.Unlock()
			switch len(hops) {
			case 1:
				primary.Keys.Lock()
			case 2:
				backup.Keys.Lock()
				err := primary.Keys.Unlock("")
				if err != nil {
					return nil, err
				}
			}
			c, err := origin.meshDial(ctx, want.Cluster, owner.peer.ID)
			if err == nil {
				hops = append(hops, c.RemoteAddr().String())
			}
			return c, err
		}
		client, err := httpapi.OpenRoutedWorker(t.Context(), "127.0.0.1:1", owner.peer.ID, person, key, dial)
		mustInference(t, err)
		access, err := client.WhoAmI(t.Context())
		mustInference(t, err)
		mu.Lock()
		defer mu.Unlock()
		if client.Worker != owner.peer.ID || access != want || !slices.Equal(hops, []string{first, second, first}) {
			t.Fatal("caller, worker or relay sequence changed")
		}
	})
}

func TestMeshInactiveRelay(t *testing.T) {
	ctx := t.Context()
	user := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, user.person, user.device, provider.port)
	cluster := worker.c.Access.Cluster
	target := worker.peer.ID
	origin, paired := routeFixtureClients(t, user.person, user.device, provider.port, &worker)
	other, alternate := routeFixtureClients(t, user.person, user.device, provider.port, &worker)
	first := paired.DeviceFingerprint()
	second := alternate.DeviceFingerprint()
	origin.mesh.fixture[second] = other.mesh.fixture[second]
	origin.publishRelay(ctx, user.person.Fingerprint(), relayTarget{Cluster: cluster, Worker: target}, domain.PoolDevice{ID: second, Host: "alternate"})
	change := func(n *Runtime, id, state string, revision uint64) {
		t.Helper()
		edit := identity.PolicyEdit{Cluster: cluster, ID: commandID(), Target: id, Base: revision, Kind: "device_participation", Value: state}
		p, err := user.person.Propose(user.device, edit)
		mustInference(t, err)
		mustInference(t, n.database.SaveParticipation(ctx, p, false))
	}
	check := func(step, id string) {
		t.Helper()
		conn, err := origin.meshDial(ctx, cluster, target)
		if err != nil {
			if id != "" {
				t.Fatal(step, err)
			}
			return
		}
		defer func() {
			_ = conn.Close()
		}()
		if id == "" || conn.RemoteAddr().String() != origin.mesh.fixture[id] {
			t.Error("unexpected relay at", step)
		}
	}
	// A failed directory read must not retain enough identity to load a
	// signed hint without the participation check and socket watcher.
	interrupted, cancel := context.WithCancel(ctx)
	cancel()
	incomplete := origin.meshDirectory(interrupted, cluster)
	if incomplete.user != "" || incomplete.db != nil {
		t.Fatal("failed directory exposed a hint lookup")
	}
	check("warm pairing", first)
	change(origin, first, "paused", 1)
	check("only alternate eligible", second)
	change(origin, second, "joining", 1)
	check("both excluded", "")
	change(origin, first, "active", 2)
	check("reinstated pairing", first)
	change(paired, origin.DeviceFingerprint(), "paused", 1)
	check("caller paused on relay", "")
	change(paired, origin.DeviceFingerprint(), "active", 2)
	check("caller reinstated", first)
	change(origin, first, "retired", 3)
	change(origin, second, "active", 2)
	check("only reinstated alternate eligible", second)
}

func TestMeshPendingWithdrawal(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	person := identity.NewPersonal(root)
	password := []byte("fixture password")
	mustInference(t, person.Create("Owner", password))
	local := identity.NewPersonal(root)
	mustInference(t, local.Unlock(password))
	key := fixtureDevice(t)
	port := stalledModelRegistry(t)
	owner := workerFixture(t, person, key, port)
	a := workerFixture(t, person, key, port)
	b := workerFixture(t, person, key, port)
	origin := &Runtime{Keys: key, Personal: person, database: a.p.db}
	bridge := &Runtime{Keys: b.p.keys, Personal: local, database: b.p.db}
	last := &Runtime{Keys: fixtureDevice(t)}
	user := person.Fingerprint()
	for _, node := range []*Runtime{origin, bridge} {
		mustInference(t, node.database.SaveWorkerAccess(ctx, "target", "127.0.0.1:1", owner.peer.ID, owner.c.Access))
	}
	mustInference(t, origin.database.RememberGUIPeer(ctx, user, domain.PoolDevice{ID: bridge.DeviceFingerprint(), Host: "bridge"}))
	mustInference(t, bridge.database.RememberGUIPeer(ctx, user, domain.PoolDevice{ID: origin.DeviceFingerprint(), Host: "origin"}))
	mustInference(t, bridge.database.RememberGUIPeer(ctx, user, domain.PoolDevice{ID: last.DeviceFingerprint(), Host: "last"}))
	first, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	second, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	mustInference(t, err)
	defer func() {
		_ = second.Close()
	}()
	origin.mesh.fixture = map[string]string{bridge.DeviceFingerprint(): first.Addr().String()}
	bridge.mesh.fixture = map[string]string{last.DeviceFingerprint(): second.Addr().String()}
	done := make(chan struct{})
	go func() {
		defer close(done)
		bridge.acceptMesh(ctx, first)
	}()
	defer func() {
		_ = first.Close()
		<-done
	}()
	var revision uint64
	change := func(node *Runtime, id, value string) {
		t.Helper()
		revision++
		edit := identity.PolicyEdit{Cluster: owner.c.Access.Cluster, ID: commandID(), Target: id, Base: revision, Kind: "device_participation", Value: value}
		p, err := person.Propose(key, edit)
		mustInference(t, err)
		mustInference(t, node.database.SaveParticipation(ctx, p, false))
	}
	for _, phase := range []string{"initial", "lock", "pending", "live", "origin", "caller", "local", "destination", "recovered"} {
		opened := make(chan net.Conn, 1)
		go func() {
			c, _ := origin.meshDial(ctx, owner.c.Access.Cluster, owner.peer.ID)
			opened <- c
		}()
		mustInference(t, second.SetDeadline(time.Now().Add(5*time.Second)))
		conn, e := second.Accept()
		mustInference(t, e)
		defer func() {
			_ = conn.Close()
		}()
		mustInference(t, conn.SetDeadline(time.Now().Add(5*time.Second)))
		c, e := httpapi.MeshTLS(conn, last.Keys, true, false)
		mustInference(t, e)
		var req meshRequest
		mustInference(t, json.NewDecoder(c).Decode(&req))
		switch phase {
		case "lock":
			bridge.Personal.Lock()
		case "pending":
			change(bridge, last.DeviceFingerprint(), "paused")
		}
		err = last.sendHopAck(ctx, c, req, meshDirectory{}, nil)
		if phase != "pending" {
			mustInference(t, err)
		}
		stream := <-opened
		if stream != nil {
			defer func() {
				_ = stream.Close()
			}()
		}
		want := phase != "lock" && phase != "pending"
		if (stream != nil) != want {
			t.Fatal("unexpected relay acknowledgment", phase)
		}
		if phase == "live" || phase == "origin" || phase == "caller" || phase == "local" || phase == "destination" {
			mustInference(t, stream.SetDeadline(time.Now().Add(5*time.Second)))
			_, err = stream.Write([]byte{1})
			mustInference(t, err)
			var b [1]byte
			_, err = c.Read(b[:])
			mustInference(t, err)
			if b[0] != 1 {
				t.Fatal("live path was not established")
			}
			pulse := func(n *Runtime, peer string) {
				change(n, peer, "paused")
				change(n, peer, "active")
			}
			switch phase {
			case "origin":
				change(origin, last.DeviceFingerprint(), "paused")
				_, err = c.Write([]byte{2})
				mustInference(t, err)
				_, err = stream.Read(b[:])
				mustInference(t, err)
				if b[0] != 2 {
					t.Fatal("unrelated exclusion interrupted the stream")
				}
				pulse(origin, bridge.DeviceFingerprint())
			case "caller":
				pulse(bridge, origin.DeviceFingerprint())
			case "local":
				pulse(origin, origin.DeviceFingerprint())
			case "destination":
				pulse(bridge, owner.peer.ID)
			default:
				change(bridge, last.DeviceFingerprint(), "paused")
			}
			_, err = stream.Read(b[:])
			if err == nil || os.IsTimeout(err) {
				t.Fatal("inactive next hop remained connected", phase, err)
			}
		}
		_ = conn.Close()
		if phase == "lock" {
			mustInference(t, local.Unlock(password))
		}
		if phase == "pending" || phase == "live" {
			change(bridge, last.DeviceFingerprint(), "active")
		}
	}
}

// Check both receiving relays independently. Every connection goes to a
// disposable listener, including when a target is not a worker fingerprint.
func checkHopAdmission(t *testing.T, from, to *Runtime, w domain.ClusterDevice, addr net.Addr, previous []string) {
	t.Helper()
	_, binding, err := from.Personal.Credentials(from.Keys.Public())
	mustInference(t, err)
	_, different, err := from.Personal.Credentials(to.Keys.Public())
	mustInference(t, err)
	local := from.DeviceFingerprint()
	peer := to.DeviceFingerprint()
	d := from.meshDirectory(t.Context(), w.Cluster)
	sequence := 0
	request := func() meshRequest {
		sequence++
		return meshRequest{
			Version: 1, Cluster: w.Cluster, Target: w.Fingerprint,
			Path: append(slices.Clone(previous), local), Binding: binding,
			Nonce:   fmt.Sprintf("%016x%016x", len(previous)+1, sequence),
			Expires: time.Now().Unix() + 9,
		}
	}
	check := func(label string, q meshRequest, allowed bool) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()
		conn, err := from.meshHop(ctx, q, d, peer, addr.String(), "test")
		if conn != nil {
			_ = conn.Close()
		}
		if ctx.Err() != nil || (err == nil) != allowed || (conn != nil) != allowed {
			t.Fatalf("hop %d %s expected admission %t, got %v", len(previous)+1, label, allowed, err)
		}
	}
	initial := request()
	check("original", initial, true)
	check("duplicate", initial, false)
	for _, target := range []string{"other", "127.0.0.1", "127.0.0.1:11434", "http://localhost", peer, local} {
		q := request()
		q.Target = target
		check("destination", q, false)
	}
	q := request()
	q.Binding = different
	check("different device", q, false)
	q = request()
	q.Cluster = "other"
	check("other cluster", q, false)
	q = request()
	q.Path = []string{peer, local}
	check("cycle", q, false)
	q = request()
	q.Path = []string{w.Fingerprint}
	check("wrong sender", q, false)
	check("fresh", request(), true)
}
