// Exercises the native verification prompt contract without displaying or reading real identities.
// Verifies explicit consent on first contact and safe handling of an unavailable dialog.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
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
	c, err := n.openSavedWorker(ctx, w)
	mustInference(t, err)
	access, err := c.WhoAmI(ctx)
	mustInference(t, err)
	if access.Device != target.c.Access.Device || access.User != target.c.Access.User || rows().Address != target.peer.Address || count != 2 {
		t.Fatal("name recovery lost caller or endpoint")
	}
	if len(wrong.p.runtime.observations.Snapshot("worker", "", 0).Events) != before {
		t.Fatal("wrong candidate received HTTP")
	}
	_, err = n.openSavedWorker(ctx, rows())
	mustInference(t, err)
	if count != 2 {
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
