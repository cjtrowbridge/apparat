// Exercise route ranking, expiry and withdrawal with synthetic requests and
// private loopback relays. No production identity or listener is needed.
package app

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMeshReportValidation(t *testing.T) {
	n := &Runtime{Keys: fixtureDevice(t)}
	id := n.DeviceFingerprint()
	q := meshRequest{Cluster: "cluster", Target: "worker", Path: []string{"origin"}, Nonce: "request"}
	now := time.Now()
	r := n.routeReport(q, meshDirectory{}, &reportedStream{hops: 1})
	if r.Hops != 2 || r.Origin != id || r.Role != "console" {
		t.Fatal("incorrect route origin or distance")
	}
	parse := func(t *testing.T, v routeReport, valid bool) {
		t.Helper()
		raw, err := json.Marshal(v)
		mustInference(t, err)
		_, ok := readRouteReport(raw, q, id, now)
		if ok != valid {
			t.Fatal("unexpected report validity")
		}
	}
	parse(t, r, true)
	for _, kind := range []string{"version", "nonce", "cluster", "target", "origin", "role", "expired", "future", "ttl", "sequence", "path", "long", "negative", "oversize"} {
		t.Run(kind, func(t *testing.T) {
			bad := r
			switch kind {
			case "version":
				bad.Version++
			case "nonce":
				bad.Nonce = "another"
			case "cluster":
				bad.Cluster = "other"
			case "target":
				bad.Target = id
			case "origin":
				bad.Origin = "another"
			case "role":
				bad.Role = "admin"
			case "expired":
				bad.Expires = now.UnixMilli()
				bad.Observed = bad.Expires - 30000
			case "future":
				bad.Observed += 16000
				bad.Expires += 16000
			case "ttl":
				bad.Expires++
			case "sequence":
				bad.Sequence = 0
			case "path":
				bad.Path = []string{id, id}
			case "long":
				bad.Hops = 5
			case "negative":
				bad.Hops = -1
			case "oversize":
				bad.Role = string(make([]byte, 2049))
			}
			parse(t, bad, false)
		})
	}
	legacy := n.routeReport(q, meshDirectory{allowed: map[string][]string{}}, &reportedStream{})
	if legacy.Hops != 0 || legacy.Role != "relay" || legacy.Sequence <= r.Sequence {
		t.Fatal("missing boundary for unknown distance")
	}
	parse(t, legacy, true)
	raw, err := json.Marshal(r)
	mustInference(t, err)
	for _, bad := range [][]byte{append(slices.Clone(raw), '0'), append(slices.Clone(raw[:len(raw)-1]), []byte(`,"Address":"untrusted"}`)...)} {
		_, ok := readRouteReport(bad, q, id, now)
		if ok {
			t.Fatal("accepted extra route data")
		}
	}
}

func TestMeshReportRanking(t *testing.T) {
	var m meshState
	now := time.Now()
	const scope = "self/user/cluster/target"
	observe := func(peer string, hops int, seq int64, cost time.Duration) {
		r := routeReport{Origin: peer, Hops: hops, Expires: now.Add(30 * time.Second).UnixMilli(), Sequence: seq}
		m.observeRoute(scope, r, now.Add(-cost), now)
	}
	check := func(key string, when time.Time, want ...string) {
		t.Helper()
		ids := []string{"unseen", "slow", "long", "quick"}
		m.rankNeighbors(key, ids, when)
		if !slices.Equal(ids, want) {
			t.Fatal(ids)
		}
	}
	observe("long", 2, 1, time.Millisecond)
	observe("slow", 1, 2, time.Second)
	observe("quick", 1, 2, 10*time.Millisecond)
	observe("quick", 4, 1, time.Second)
	observe("quick", 4, 2, time.Second)
	m.withdrawObservation(scope, "quick", now.Add(-time.Second))
	check(scope, now, "quick", "slow", "long", "unseen")
	check("different", now, "unseen", "slow", "long", "quick")
	check(scope, now.Add(-time.Minute), "unseen", "slow", "long", "quick")
	check(scope, now.Add(30*time.Second), "unseen", "slow", "long", "quick")
	m.withdrawObservation(scope, "quick", now)
	observe("quick", 1, 2, time.Millisecond)
	check(scope, now, "slow", "long", "unseen", "quick")
	observe("quick", 1, 3, time.Millisecond)
	check(scope, now, "slow", "long", "unseen", "quick")
	now = now.Add(time.Second)
	observe("quick", 1, 4, time.Millisecond)
	check(scope, now, "quick", "slow", "long", "unseen")
	for i := range 300 {
		observe(fmt.Sprint(i), 1, 1, time.Millisecond)
	}
	if len(m.observed) != 256 {
		t.Fatal("unbounded neighbor cache")
	}
}

func checkDistance(t *testing.T, n *Runtime, cluster, target, peer string, hops int) {
	t.Helper()
	scope := n.DeviceFingerprint() + "/" + n.Personal.Fingerprint() + "/" + cluster + "/" + target
	n.mesh.mu.Lock()
	v := n.mesh.observed[scope+"/"+peer]
	n.mesh.mu.Unlock()
	rows, err := n.WorkerDirectory(t.Context())
	mustInference(t, err)
	if len(rows) != 1 {
		t.Fatal("missing routed registration")
	}
	if hops > 1 {
		_, err = n.openSavedWorker(t.Context(), rows[0])
		mustInference(t, err)
		rows, err = n.WorkerDirectory(t.Context())
		mustInference(t, err)
	}
	if len(rows) != 1 || rows[0].LoginMicros <= 0 || rows[0].LoginRelays != hops || rows[0].Path != "Apparat mesh" {
		t.Fatal("incorrect sign-in route sample", hops)
	}
	if v.hops != hops || v.received.IsZero() || !time.Now().Before(v.until) {
		t.Fatalf("expected %d active relays, observed %d", hops, v.hops)
	}
}

func TestMeshDocumentedFrames(t *testing.T) {
	raw, err := os.ReadFile("../../docs/api.md")
	mustInference(t, err)
	_, section, found := strings.Cut(string(raw), "## Apparat transit v1")
	if !found {
		t.Fatal("no transit examples")
	}
	_, section, _ = strings.Cut(section, "```json\n")
	request, section, _ := strings.Cut(section, "\n```")
	_, section, _ = strings.Cut(section, "```json\n")
	report, _, _ := strings.Cut(section, "\n```")
	var q meshRequest
	mustInference(t, json.Unmarshal([]byte(request), &q))
	encoded, err := json.Marshal(q)
	mustInference(t, err)
	if string(encoded) != request || len(encoded) > 4096 || q.Binding.Valid() {
		t.Fatal("request shape drift or placeholder accepted")
	}
	now := time.Unix(q.Expires-9, 0)
	r, ok := readRouteReport([]byte(report), q, "bridge-pin", now)
	if !ok || r.Hops != 1 || r.Observed != now.UnixMilli() {
		t.Fatal("guide report rejected")
	}
	_, ok = readRouteReport([]byte(report), q, "bridge-pin", now.Add(30*time.Second))
	if ok {
		t.Fatal("expired guide report accepted")
	}
	q.Expires = time.Now().Unix() + 9
	var state meshState
	if !state.admit(q, "caller-pin", "bridge-pin") || state.admit(q, "caller-pin", "bridge-pin") {
		t.Fatal("request admission or replay mismatch")
	}
}

// The outgoing hop can finish after the incoming caller loses permission.
// Alternate order to separate address selection from ordinary login and
// the protected identity read. Timing is evidence, never a CI pass limit.
func TestMeshReadPhases(t *testing.T) {
	for _, savedFirst := range []bool{true, false} {
		t.Run(fmt.Sprintf("savedFirst=%t", savedFirst), func(t *testing.T) {
			checkReadPhases(t, savedFirst)
		})
	}
}
func checkReadPhases(t *testing.T, savedFirst bool) {
	// Match the three-owner setup in TestMeshReconnect.
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	key := fixtureDevice(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	local := workerFixture(t, user, key, provider.port)
	workerFixture(t, user, key, provider.port)
	owner := workerFixture(t, user, key, provider.port)
	w := domain.ClusterDevice{Fingerprint: owner.peer.ID, Address: owner.peer.Address, Cluster: owner.c.Access.Cluster}
	n := Runtime{Keys: key, Personal: user, database: local.p.db}
	ctx := t.Context()
	var cursor uint64
	for i := range 8 {
		startSaved := (i%2 == 0) == savedFirst
		for _, saved := range []bool{startSaved, !startSaved} {
			var c *httpapi.WorkerClient
			var err error
			start := time.Now()
			if saved {
				c, err = n.openSavedWorker(ctx, w)
			} else {
				c, err = httpapi.OpenWorker(ctx, w.Address, w.Fingerprint, n.Personal, n.Keys, &n.observations)
			}
			mustInference(t, err)
			access, err := c.WhoAmI(ctx)
			elapsed := time.Since(start).Microseconds()
			mustInference(t, err)
			if access != owner.c.Access || c.Worker != owner.peer.ID {
				t.Fatal("wrong worker or reader")
			}
			capture := n.observations.Snapshot("client", "fixture", cursor)
			events := capture.Events
			if len(events) != 3 || capture.Lost != 0 {
				t.Fatal("unexpected request count", len(events), capture.Lost)
			}
			pending := elapsed
			for j, op := range []string{"http-auth", "http-auth", "http-other"} {
				if events[j].Failed || events[j].Operation != op {
					t.Fatal("unexpected operation", j)
				}
				pending -= events[j].Elapsed
			}
			cursor = events[2].Seq
			t.Logf("saved=%t total=%d challenge=%d login=%d identity=%d outside=%d us", saved, elapsed, events[0].Elapsed, events[1].Elapsed, events[2].Elapsed, pending)
		}
	}
}

// Age only the route learned during submission. The subsequent dispatch and
// receipt checks in TestMeshAgreement must use the original agreed jobs.
func checkQueuedRouteExpiry(t *testing.T, origin, relay *Runtime, nodes []inferenceFixture, jobs []domain.InferenceJob) {
	t.Helper()
	ctx := t.Context()
	peer := relay.DeviceFingerprint()
	realTime := os.Getenv("APPARAT_TEST_ROUTE_EXPIRY") == "1"
	scopes := make([]string, len(nodes))
	samples := make([]meshObservation, len(nodes))
	for i, node := range nodes {
		scope := origin.DeviceFingerprint() + "/" + origin.Personal.Fingerprint() + "/" + node.c.Access.Cluster + "/" + node.peer.ID
		scopes[i] = scope
		key := scope + "/" + peer
		origin.mesh.mu.Lock()
		report := origin.mesh.observed[key]
		origin.mesh.mu.Unlock()
		now := time.Now()
		if report.hops != 1 || !report.until.After(now) || report.sequence == 0 {
			t.Fatal("submission did not leave a live one-hop observation")
		}
		ids := []string{"unobserved", peer}
		origin.mesh.rankNeighbors(scope, ids, now)
		if ids[0] != peer {
			t.Fatal("live route lost its rank")
		}
		samples[i] = report
		if !realTime {
			origin.mesh.mu.Lock()
			report.until = now
			origin.mesh.observed[key] = report
			origin.mesh.mu.Unlock()
		}
	}
	if realTime {
		time.Sleep(30 * time.Second)
	}
	for i, node := range nodes {
		scope, report := scopes[i], samples[i]
		key := scope + "/" + peer
		ids := []string{"unobserved", peer}
		origin.mesh.rankNeighbors(scope, ids, time.Now())
		if ids[0] != "unobserved" {
			t.Fatal("expired preference survived")
		}
		roster, err := node.p.db.InferenceRoster(ctx)
		mustInference(t, err)
		for _, job := range jobs {
			row, err := node.p.db.InferenceRecord(ctx, job.Packet.Job)
			mustInference(t, err)
			if roster.Revision() != job.Revision || row.Job.Revision != job.Revision || row.Job.Owner != job.Owner || row.State != "queued" {
				t.Fatal("expired route affected the agreed job")
			}
		}
		if realTime {
			t.Log("expired one-hop route after", time.Since(report.received), "queued jobs", len(jobs))
		}
		_, err = node.c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
		mustInference(t, err)
		origin.mesh.mu.Lock()
		fresh := origin.mesh.observed[key]
		origin.mesh.mu.Unlock()
		if fresh.sequence <= report.sequence || fresh.hops != 1 || !fresh.until.After(time.Now()) {
			t.Fatal("fresh authenticated status did not renew the route")
		}
	}
}

// A relay can still return fresh, valid reports after losing the worker.
func TestMeshLostWorkerAfterAck(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	p := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, actor.person, actor.device, p.port)
	n, healthy := routeFixtureClients(t, actor.person, actor.device, p.port, &worker)
	bad := workerFixture(t, actor.person, actor.device, p.port)
	bridge := Runtime{Keys: bad.p.keys, Personal: actor.person, database: bad.p.db}
	id := bad.peer.ID
	user := actor.person.Fingerprint()
	w := domain.ClusterDevice{Cluster: worker.c.Access.Cluster, Fingerprint: worker.peer.ID, Address: "127.0.0.1:1"}
	mustInference(t, n.database.RememberGUIPeer(ctx, user, domain.PoolDevice{ID: id, Host: "broken"}))
	mustInference(t, bridge.database.RememberGUIPeer(ctx, user, domain.PoolDevice{ID: n.DeviceFingerprint(), Host: "sender"}))
	mustInference(t, bridge.database.SaveWorkerAccess(ctx, "target", worker.peer.Address, w.Fingerprint, worker.c.Access))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = l.Close()
	}()
	drop, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = drop.Close()
	}()
	bridge.mesh.fixture = map[string]string{w.Fingerprint: drop.Addr().String()}
	n.mesh.fixture[id] = l.Addr().String()
	go bridge.acceptMesh(ctx, l)
	go func() {
		for {
			c, e := drop.Accept()
			if e != nil {
				return
			}
			var hello [1]byte
			_, _ = c.Read(hello[:])
			_ = c.Close()
		}
	}()
	key := n.DeviceFingerprint() + "/" + user + "/" + w.Cluster + "/" + w.Fingerprint
	n.mesh.mu.Lock()
	clear(n.mesh.observed)
	n.mesh.mu.Unlock()
	n.mesh.remember(key, meshHint{}, meshHint{peer: id, until: time.Now().Add(30 * time.Second)})
	_, err = n.openWorkerPaths(ctx, w)
	if !domain.ContactInterrupted(err) {
		t.Fatal("expected interrupted login", err)
	}
	client, err := n.openWorkerPaths(ctx, w)
	mustInference(t, err)
	who, err := client.WhoAmI(ctx)
	mustInference(t, err)
	if who.Device != n.DeviceFingerprint() || client.Worker != w.Fingerprint {
		t.Fatal("changed login")
	}
	checkDistance(t, n, w.Cluster, w.Fingerprint, healthy.DeviceFingerprint(), 1)
}

func TestMeshLateLoginFailure(t *testing.T) {
	var m meshState
	now := time.Now()
	old := meshHint{peer: "a", until: now.Add(30 * time.Second)}
	m.remember("scope", meshHint{}, old)
	p := meshPreference{scope: "scope", hint: old, accepted: now}
	newer := routeReport{Origin: "a", Hops: 1, Sequence: 2, Expires: old.until.UnixMilli()}
	m.observeRoute("scope", newer, now, now.Add(time.Millisecond))
	m.interruptLogin(&p)
	if m.routes["scope"] != old || m.observed["scope/a"].received.IsZero() {
		t.Fatal("newer report lost before preference update")
	}
	fresh := meshHint{peer: "b", until: old.until}
	m.remember("scope", old, fresh)
	m.interruptLogin(&p)
	if m.routes["scope"] != fresh {
		t.Fatal("newer relay lost after preference update")
	}
}
