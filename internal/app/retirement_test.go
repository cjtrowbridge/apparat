// Verifies permanent retirement through the authenticated production worker service.
// A stale pause or higher-generation resume cannot restore the removed voter.
package app

import (
	"path/filepath"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestPermanentWorkerRetirement(t *testing.T) {
	t.Run("direct", func(t *testing.T) {
		checkPermanentWithdrawal(t, false)
	})
	t.Run("routed", func(t *testing.T) {
		checkPermanentWithdrawal(t, true)
	})
}

func checkPermanentWithdrawal(t *testing.T, routed bool) {
	t.Helper()
	ctx := t.Context()
	u := identity.NewPersonal(t.TempDir())
	mustInference(t, u.Create("Owner", []byte("test password")))
	k := identity.NewSession(t.TempDir())
	mustInference(t, k.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	a := workerFixture(t, u, k, provider.port)
	b := workerFixture(t, u, k, provider.port)
	r := domain.InferenceRoster{Cluster: a.c.Access.Cluster, Peers: []domain.InferencePeer{a.peer, b.peer}}
	mustInference(t, a.p.install(ctx, r))
	mustInference(t, a.p.db.SaveWorkerAccess(ctx, "gone", b.peer.Address, b.peer.ID, a.c.Access))
	e := identity.PolicyEdit{Kind: "device_participation", Cluster: r.Cluster, Target: b.peer.ID, ID: commandID(), Base: 1, Value: "retired"}
	if routed {
		_, relay := routeFixtureClients(t, u, k, provider.port, &a)
		e.Value = "paused"
		pause, err := u.Propose(k, e)
		mustInference(t, err)
		_, err = a.c.Participation(ctx, &pause)
		mustInference(t, err)
		relay.Keys.Lock()
		_, err = a.c.Participation(ctx, nil)
		if err == nil {
			t.Fatal("participation read bypassed locked relay")
		}
		mustInference(t, relay.Keys.Unlock(""))
		changes, err := a.c.Participation(ctx, nil)
		mustInference(t, err)
		if len(changes) != 1 || changes[0].Edit.ID != pause.Edit.ID || changes[0].Edit.Value != "paused" {
			t.Fatal("pause missing after recovery")
		}
		e.Value = "retired"
		e.Base++
		e.ID = commandID()
	}
	before := filepath.Join(t.TempDir(), "older.db")
	mustInference(t, a.p.db.Backup(ctx, before))
	p, err := u.Propose(k, e)
	mustInference(t, err)
	for range 2 {
		_, err = a.c.Participation(ctx, &p)
		mustInference(t, err)
	}
	e.Value = "active"
	e.Base = 100
	e.ID = commandID()
	stale, err := u.Propose(k, e)
	mustInference(t, err)
	_, err = a.c.Participation(ctx, &stale)
	mustInference(t, err)
	mustInference(t, a.p.install(ctx, r))
	got, err := a.p.db.InferenceRoster(ctx)
	mustInference(t, err)
	if len(got.Peers) != 1 || got.Peers[0].ID != a.peer.ID || len(got.Inactive) != 0 {
		t.Fatal("retired voter returned")
	}
	rows, err := a.p.db.WorkerSummaries(ctx, a.c.Access.User, "")
	mustInference(t, err)
	if len(rows) != 0 || a.p.db.SaveWorkerAccess(ctx, "gone", b.peer.Address, b.peer.ID, a.c.Access) == nil {
		t.Fatal("retired registration was visible or accepted")
	}
	pin, err := a.p.db.WorkerPin(ctx, "gone", b.peer.Address)
	mustInference(t, err)
	if pin != "" {
		t.Fatal("retired address remains reserved")
	}
	blocked, err := a.p.db.RetiredPin(ctx, b.peer.ID)
	mustInference(t, err)
	if !blocked {
		t.Fatal("retired pin no longer protected")
	}
	after := filepath.Join(t.TempDir(), "current.db")
	mustInference(t, a.p.db.Backup(ctx, after))
	checkOfflineMarker(t, a, b, r, before, after, p, stale)
	e.Target = a.peer.ID
	e.ID = commandID()
	e.Value = "retired"
	self, err := u.Propose(k, e)
	mustInference(t, err)
	_, err = a.c.Participation(ctx, &self)
	if err == nil {
		t.Fatal("worker accepted self retirement")
	}
}

func TestOverlayFallback(t *testing.T) {
	ctx := t.Context()
	u := identity.NewPersonal(t.TempDir())
	mustInference(t, u.Create("Owner", []byte("test password")))
	k := identity.NewSession(t.TempDir())
	mustInference(t, k.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	a := workerFixture(t, u, k, provider.port)
	b := workerFixture(t, u, k, provider.port)
	n := Runtime{Keys: k, Personal: u, database: a.p.db}
	w := domain.ClusterDevice{Fingerprint: b.peer.ID, Address: "127.0.0.1:1", Cluster: b.c.Access.Cluster, Alternate: b.peer.Address}
	mustInference(t, n.database.SaveWorkerAccess(ctx, "peer", w.Address, w.Fingerprint, b.c.Access))
	_, err := b.c.Sync(ctx, n.database)
	mustInference(t, err)
	saved, err := n.KnownWorkers(ctx)
	mustInference(t, err)
	mustInference(t, n.database.SaveAlternate(ctx, u.Fingerprint(), b.c.Access.Device, saved[0], w.Alternate))
	rows, err := n.KnownWorkers(ctx)
	mustInference(t, err)
	if len(rows) != 1 || rows[0].Alternate != w.Alternate {
		t.Fatal("alternate lost")
	}
	client, err := n.openSavedWorker(ctx, rows[0])
	mustInference(t, err)
	if client.Worker != b.peer.ID {
		t.Fatal("wrong worker")
	}
	rows, err = n.KnownWorkers(ctx)
	mustInference(t, err)
	if len(rows) != 1 || rows[0].Path != "alternate" || rows[0].LoginMicros <= 0 || rows[0].LoginRelays != 0 {
		t.Fatal("missing direct alternate sign-in sample")
	}
	w.Address = a.peer.Address
	_, err = n.openSavedWorker(ctx, w)
	if err == nil {
		t.Fatal("changed pin must stop fallback")
	}
	for _, input := range []string{"", "host:0", "host:65536", "http://host:80", "[::]:1"} {
		_, err = endpointAddresses(ctx, input)
		if err == nil {
			t.Fatal(input)
		}
	}
	_, err = endpointAddresses(ctx, "[::1]:44571")
	mustInference(t, err)
}

// Restore databases only. Neither copy starts a worker or uses a signing key.
func checkOfflineMarker(t *testing.T, a, b inferenceFixture, r domain.InferenceRoster, before, after string, removal, resume identity.Proposal) {
	t.Helper()
	ctx := t.Context()
	for _, snapshot := range []string{before, after} {
		path := filepath.Join(t.TempDir(), "restore.db")
		mustInference(t, persistence.RestoreBackup(ctx, snapshot, path))
		for attempt := range 2 {
			db, err := persistence.Open(ctx, path)
			mustInference(t, err)
			mustInference(t, db.Migrate(ctx))
			blocked, err := db.RetiredPin(ctx, b.peer.ID)
			mustInference(t, err)
			if blocked != (snapshot == after || attempt > 0) {
				t.Fatal("unexpected marker before reconciliation")
			}
			if !blocked {
				mustInference(t, db.SaveParticipation(ctx, removal, true))
			}
			mustInference(t, db.SaveParticipation(ctx, resume, true))
			changes, err := db.DeviceParticipation(ctx, r.Cluster)
			mustInference(t, err)
			if len(changes) != 1 || changes[0].Edit.ID != removal.Edit.ID || changes[0].Edit.Value != "retired" {
				t.Fatal("withdrawal receipt changed on stale replay")
			}
			pool := inferencePool{self: a.peer.ID, db: db}
			filtered, err := pool.filterMembership(ctx, r)
			mustInference(t, err)
			if len(filtered.Peers) != 1 || filtered.Peers[0].ID != a.peer.ID || len(filtered.Inactive) != 0 {
				t.Fatal("old roster restored removed member")
			}
			if db.SaveWorkerAccess(ctx, "replacement", b.peer.Address, b.peer.ID, a.c.Access) == nil {
				t.Fatal("restored database accepted a removed worker")
			}
			mustInference(t, db.Integrity(ctx))
			mustInference(t, db.Close())
		}
	}
}
