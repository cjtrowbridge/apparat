// Synthetic requests exercise route ranking and expiry without changing a
// network interface, trusting an advertised endpoint or opening a listener.
package app

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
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
