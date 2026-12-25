// Exercises the native verification prompt contract without displaying or reading real identities.
// Verifies explicit consent on first contact and safe handling of an unavailable dialog.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestWorkerFingerprintRequiresExplicitConsent(t *testing.T) {
	if approveTrust(nil, "worker", "compare fingerprints") {
		t.Fatal("accepted unavailable dialog")
	}
	for _, reply := range []string{"null", "invalid", `"Keep disconnected"`, `"Continue"`, `"I verified the fingerprint"`} {
		actual := approveTrust(func(request string) string {
			var r struct {
				Op, Title, Message string
				Options            []string
			}
			err := json.Unmarshal([]byte(request), &r)
			if err != nil || r.Op != "trust" || r.Title != "worker" || len(r.Options) != 2 || r.Options[0] != "Keep disconnected" {
				t.Fatal("unsafe trust prompt")
			}
			return reply
		}, "worker", "compare fingerprints")
		if actual != (reply == `"I verified the fingerprint"`) {
			t.Fatal("unexpected trust decision", reply)
		}
	}
}

func TestMeshWorkerNameRecovery(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	old := workerFixture(t, actor.person, actor.device, port)
	wrong := workerFixture(t, actor.person, actor.device, port)
	target := workerFixture(t, actor.person, actor.device, port)
	ctx := t.Context()
	n := Runtime{Keys: actor.device, Personal: actor.person, database: old.p.db}
	w := domain.ClusterDevice{Host: "moved", Address: "127.0.0.1:1", Fingerprint: target.peer.ID, Cluster: target.c.Access.Cluster}
	mustInference(t, n.database.SaveWorkerAccess(ctx, w.Host, w.Address, w.Fingerprint, target.c.Access))
	count := 0
	answers := []string{wrong.peer.Address}
	n.workerNameLookup = func(call context.Context, name string) []string {
		end, bounded := call.Deadline()
		if !bounded || time.Until(end) > 2*time.Second || name != w.Host {
			t.Fatal("unexpected resolver request")
		}
		count++
		return answers
	}
	n.ResolveSaved = func(context.Context, string, string) (string, error) {
		return "", domain.ErrUnavailable
	}
	rows := func() domain.ClusterDevice {
		r, err := n.WorkerDirectory(ctx)
		mustInference(t, err)
		if len(r) != 1 || r[0].Fingerprint != w.Fingerprint || r[0].Cluster != w.Cluster {
			t.Fatal("registration changed")
		}
		return r[0]
	}
	before := len(wrong.p.runtime.observations.Snapshot("worker", "", 0).Events)
	_, err := n.openSavedWorker(ctx, w)
	var changed *httpapi.ChangedWorker
	if err == nil || errors.As(err, &changed) || rows().Address != w.Address || count != 1 {
		t.Fatal("wrong-key candidate changed trust or bypassed discovery")
	}
	answers = append(answers, target.peer.Address)
	// Withdrawal and reapproval leave the same durable endpoint. A login
	// started by the old reader cannot update it even with a valid pin.
	delayed := n.beginWorkerReads()
	key := actor.person.Fingerprint() + "/" + w.Fingerprint
	n.mu.Lock()
	n.setWorkerDenied(key, true)
	n.setWorkerDenied(key, false)
	n.mu.Unlock()
	late, err := delayed.recoverWorkerName(ctx, w)
	if late != nil || !errors.Is(err, domain.ErrUnavailable) || rows().Address != w.Address || rows().Path != "" {
		t.Fatal("old reader published a recovered endpoint after readmission")
	}
	c, err := n.openSavedWorker(ctx, w)
	mustInference(t, err)
	access, err := c.WhoAmI(ctx)
	mustInference(t, err)
	if access.Device != target.c.Access.Device || access.User != target.c.Access.User || rows().Address != target.peer.Address || count != 3 {
		t.Fatal("name recovery lost caller or endpoint")
	}
	if len(wrong.p.runtime.observations.Snapshot("worker", "", 0).Events) != before {
		t.Fatal("wrong candidate received HTTP")
	}
	_, err = n.openSavedWorker(ctx, rows())
	mustInference(t, err)
	if count != 3 {
		t.Fatal("repeated hostname lookup on direct success")
	}
	err = n.database.MoveWorkerAddress(ctx, w, access, wrong.peer.Address)
	if err == nil || rows().Address != target.peer.Address {
		t.Fatal("delayed update replaced a newer endpoint")
	}
	current := rows()
	mustInference(t, n.database.SaveWorkerAccess(ctx, "different", wrong.peer.Address, wrong.peer.ID, wrong.c.Access))
	err = n.database.MoveWorkerAddress(ctx, current, access, wrong.peer.Address)
	if err == nil || !n.database.WorkerEndpointCurrent(ctx, current, access.User) {
		t.Fatal("an address already assigned to another pin was accepted")
	}
	for _, invalid := range []string{"pending", "blocked"} {
		a := access
		a.Admission = invalid
		if n.database.MoveWorkerAddress(ctx, current, a, w.Address) == nil {
			t.Fatal("unapproved worker login replaced the saved endpoint")
		}
	}
}

func TestMeshNameFallback(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	target := workerFixture(t, actor.person, actor.device, port)
	n, _ := routeFixtureClients(t, actor.person, actor.device, port, &target)
	ctx := t.Context()
	const name = "unresolved"
	mustInference(t, n.database.SaveWorkerAccess(ctx, name, "127.0.0.1:1", target.peer.ID, target.c.Access))
	workers, err := n.KnownWorkers(ctx)
	mustInference(t, err)
	count := 0
	n.workerNameLookup = func(context.Context, string) []string {
		count++
		return nil
	}
	c, err := n.openSavedWorker(ctx, workers[0])
	mustInference(t, err)
	_, err = c.Inventory(ctx)
	mustInference(t, err)
	rows, err := n.WorkerDirectory(ctx)
	mustInference(t, err)
	if count != 1 || len(rows) != 1 || rows[0].Path != "Apparat mesh" || rows[0].Address != workers[0].Address {
		t.Fatal("a missing DNS answer prevented mesh fallback or changed the registration")
	}
}

func TestWorkerNameCandidates(t *testing.T) {
	var ips []netip.Addr
	for _, raw := range []string{"::", "127.0.0.1", "224.0.0.251", "fe80::1", "::ffff:192.0.2.4", "192.0.2.4", "2001:db8::1", "192.0.2.5", "192.0.2.6", "192.0.2.7"} {
		ips = append(ips, netip.MustParseAddr(raw))
	}
	got := workerNameCandidates(ips)
	if !slices.Equal(got, []string{"192.0.2.4:44571", "[2001:db8::1]:44571", "192.0.2.5:44571", "192.0.2.6:44571"}) {
		t.Fatal("wrong name candidate limits")
	}
}

func TestMeshFullRefresh(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	target := workerFixture(t, actor.person, actor.device, port)
	original := target.c.Access
	direct := workerFixture(t, actor.person, actor.device, port)
	local := &Runtime{Keys: actor.device, Personal: actor.person, database: direct.p.db}
	ctx := t.Context()
	mustInference(t, local.database.SaveWorkerAccess(ctx, "target", target.peer.Address, target.peer.ID, original))
	routed, _ := routeFixtureClients(t, actor.person, actor.device, port, &target)
	for _, n := range []*Runtime{local, routed} {
		for round := range 2 {
			prior := n.observations.Snapshot("console", "", 0)
			begin := time.Now()
			n.refreshInventoryCycle(ctx)
			elapsed := time.Since(begin)
			events := n.observations.Snapshot("console", "", uint64(len(prior.Events))).Events
			var auth, failedAuth, requests, bytes, observed int
			for _, event := range events {
				if event.Operation == "worker-inventory" && !event.Failed {
					observed++
				}
				if strings.HasPrefix(event.Operation, "http-") {
					requests++
					bytes += event.Received + event.Sent
				}
				if event.Operation == "http-auth" {
					if event.Failed {
						failedAuth++
					} else {
						auth++
					}
				}
			}
			rows, err := n.WorkerDirectory(ctx)
			mustInference(t, err)
			if len(rows) != 1 || rows[0].Inventory == nil || rows[0].Inventory.LastContact == 0 || (rows[0].Path == "Apparat mesh") != (n == routed) {
				t.Fatal("missing fresh observation on expected path")
			}
			t.Log("full refresh", rows[0].Path, round, elapsed, "requests", requests, "auth", auth, "failed challenge", failedAuth, "payload bytes", bytes)
			wantFailures := 0
			if round == 0 && n == routed {
				wantFailures = 1
			}
			if observed != 1 || failedAuth != wantFailures || requests != 3+auth+failedAuth || bytes == 0 || (round == 0 && auth != 2) || (round == 1 && auth != 0) {
				t.Fatal("unexpected refresh traffic")
			}
		}
	}
}

func TestMeshBridgeMove(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	worker := workerFixture(t, actor.person, actor.device, port)
	origin := workerFixture(t, actor.person, actor.device, port)
	relay := workerFixture(t, actor.person, actor.device, port)
	n := &Runtime{Keys: actor.device, Personal: actor.person, database: origin.p.db}
	b := &Runtime{Keys: relay.p.keys, Personal: actor.person, database: relay.p.db}
	user := actor.person.Fingerprint()
	mustInference(t, n.database.RememberGUIPeer(ctx, user, domain.PoolDevice{ID: relay.peer.ID, Host: "bridge"}))
	mustInference(t, b.database.RememberGUIPeer(ctx, user, domain.PoolDevice{ID: n.DeviceFingerprint(), Host: "caller"}))
	w := domain.ClusterDevice{Cluster: worker.c.Access.Cluster, Host: "target", Fingerprint: worker.peer.ID, Address: worker.peer.Address}
	mustInference(t, b.database.SaveWorkerAccess(ctx, w.Host, w.Address, w.Fingerprint, worker.c.Access))
	remote := w
	remote.Address = "127.0.0.1:1"
	mustInference(t, n.database.SaveWorkerAccess(ctx, w.Host, remote.Address, w.Fingerprint, worker.c.Access))
	next, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = next.Close()
	}()
	address := next.Addr().String()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = l.Close()
	}()
	n.mesh.fixture = map[string]string{relay.peer.ID: l.Addr().String()}
	b.mesh.fixture = map[string]string{w.Fingerprint + "/" + w.Address: w.Address, w.Fingerprint + "/" + address: address}
	b.workerNameLookup = func(context.Context, string) []string {
		return []string{address}
	}
	n.ResolveSaved = func(context.Context, string, string) (string, error) {
		return "", domain.ErrUnavailable
	}
	b.ResolveSaved = n.ResolveSaved
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.acceptMesh(run, l)
	}()
	defer func() {
		cancel()
		<-done
	}()
	read := func() {
		client, err := n.openSavedWorker(ctx, remote)
		mustInference(t, err)
		who, err := client.WhoAmI(ctx)
		mustInference(t, err)
		if who.Device != n.DeviceFingerprint() || who.User != user || client.Worker != w.Fingerprint {
			t.Fatal("lost origin or target identity")
		}
	}
	read()
	worker.stop()
	_, err = n.openSavedWorker(ctx, remote)
	if err == nil {
		t.Fatal("stopped endpoint remained available")
	}
	start := time.Now()
	restarted := httpapi.ServeWorkerListener(next, worker.p.runtime.config.ArtifactsDir, worker.p.db, worker.p.keys, httpapi.WorkerSurface{Inference: worker.p})
	defer func() {
		_ = restarted.Close()
	}()
	_, err = b.openSavedWorker(ctx, w)
	mustInference(t, err)
	read()
	t.Log("bridge rediscovery and origin read", time.Since(start))
	for node, want := range map[*Runtime]string{n: remote.Address, b: address} {
		rows, err := node.WorkerDirectory(ctx)
		mustInference(t, err)
		if len(rows) != 1 || rows[0].Address != want {
			t.Fatal("address change escaped the recovering GUI")
		}
	}
}

func TestWorkerReplacementReview(t *testing.T) {
	for _, scenario := range []string{"reject", "moved", "denied", "readmitted", "accept"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := t.Context()
			actor := fixtureActor(t, "Owner")
			port := newPriorityProvider(t, "fixture", "chosen").port
			old := workerFixture(t, actor.person, actor.device, port)
			replacement := workerFixture(t, actor.person, actor.device, port)
			n, _ := routeFixtureClients(t, actor.person, actor.device, port, &old)
			_, err := old.c.Sync(ctx, n.database)
			mustInference(t, err)
			rows, err := n.KnownWorkers(ctx)
			mustInference(t, err)
			if len(rows) != 1 || !rows[0].Admin {
				t.Fatal("missing approved worker")
			}
			original := rows[0]
			expected := original.Address
			asked := false
			review := func(body string) string {
				asked = true
				if !strings.Contains(body, old.peer.ID) || !strings.Contains(body, replacement.peer.ID) {
					t.Fatal("missing worker fingerprints")
				}
				switch scenario {
				case "reject":
					return `"Keep disconnected"`
				case "moved":
					expected = old.peer.Address
					mustInference(t, n.database.MoveWorkerAddress(ctx, original, old.c.Access, expected))
				case "denied", "readmitted":
					before := n.beginWorkerReads()
					_ = before.syncFailure(ctx, old.peer.ID, old.c.Access, httpapi.ErrDenied)
					if scenario == "readmitted" {
						_, e := old.c.Sync(ctx, n.database)
						mustInference(t, e)
						reads := n.beginWorkerReads()
						if !reads.admitWorker(old.c.Access.User + "/" + old.peer.ID) {
							t.Fatal("readmission failed")
						}
					}
				}
				return `"I verified the fingerprint"`
			}
			err = n.reviewReplacement(ctx, review, old.peer.ID, replacement.peer.ID, replacement.peer.Address)
			if !asked {
				t.Fatal("review not shown")
			}
			accepted := scenario == "accept"
			if (err == nil) != accepted {
				t.Errorf("unexpected acceptance %t", err == nil)
			}
			rows, err = n.WorkerDirectory(ctx)
			mustInference(t, err)
			pin := old.peer.ID
			if accepted {
				pin, expected = replacement.peer.ID, replacement.peer.Address
			}
			if len(rows) != 1 || rows[0].Address != expected || rows[0].Fingerprint != pin {
				t.Fatal("wrong registration after review")
			}
		})
	}
}

// The worker now answers on the fixed port. An older directory snapshot
// still refers to a superseded dynamic endpoint on the same host.
func checkStalePort(t *testing.T, ctx context.Context, n *Runtime, obsolete string) {
	t.Helper()
	rows, err := n.WorkerDirectory(ctx)
	mustInference(t, err)
	if len(rows) != 1 || rows[0].Address == obsolete {
		t.Fatal("missing newer registration")
	}
	stale := rows[0]
	stale.Address = obsolete
	key := n.Personal.Fingerprint() + "/" + stale.Fingerprint
	n.workerPaths.Delete(key)
	client, err := n.openSavedWorker(ctx, stale)
	_, reported := n.workerPaths.Load(key)
	if !errors.Is(err, domain.ErrUnavailable) || client != nil || reported {
		t.Fatalf("superseded fixed-port login returned client=%t path=%t error=%v", client != nil, reported, err)
	}
	if !n.database.WorkerEndpointCurrent(ctx, rows[0], n.Personal.Fingerprint()) {
		t.Fatal("superseded login changed the registration")
	}
}
