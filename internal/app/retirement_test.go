// Verifies permanent retirement through the authenticated production worker service.
// A stale pause or higher-generation resume cannot restore the removed voter.
package app

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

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

// Only the surviving peer sees the signed change while the owner is down.
// Start the owner's normal participation watcher without exposing a listener.
func TestStaleOwnerParticipation(t *testing.T) {
	for _, state := range []string{"watcher", "queued", "owned", "removed-owner"} {
		t.Run(state, func(t *testing.T) {
			checkStaleOwner(t, state)
		})
	}
}

func checkStaleOwner(t *testing.T, state string) {
	t.Helper()
	hasJob := state != "watcher"
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	owner := workerFixture(t, actor.person, actor.device, provider.port)
	witness := workerFixture(t, actor.person, actor.device, provider.port)
	gone := workerFixture(t, actor.person, actor.device, provider.port)
	old := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, witness.peer, gone.peer}}
	mustInference(t, owner.p.install(ctx, old))
	mustInference(t, witness.p.install(ctx, old))
	var sealed domain.InferenceClaim
	if hasJob {
		provider.release()
		sealed = admitRestoredJob(t, owner, old, state != "queued")
	}
	owner.stop()
	gone.stop()
	snapshot := filepath.Join(t.TempDir(), "owner.db")
	mustInference(t, owner.p.db.Backup(ctx, snapshot))
	mustInference(t, owner.p.db.Close())
	owner.p.keys.Lock()

	target := gone.peer.ID
	if state == "removed-owner" {
		target = owner.peer.ID
	}
	edit := identity.PolicyEdit{Kind: "device_participation", Cluster: old.Cluster, Target: target, ID: commandID(), Base: 1, Value: "retired"}
	change, err := actor.person.Propose(actor.device, edit)
	mustInference(t, err)
	_, err = witness.c.Participation(ctx, &change)
	mustInference(t, err)
	current := witness.p.votingRoster()
	if len(current.Peers) != 2 || current.Revision() == old.Revision() {
		t.Fatal("witness did not record the new membership")
	}

	store := owner.store
	store.Database = filepath.Join(t.TempDir(), "recovered.db")
	mustInference(t, persistence.RestoreBackup(ctx, snapshot, store.Database))
	p := store.reopen(t)
	if p.votingRoster().Revision() != old.Revision() {
		t.Fatal("expected a stale snapshot")
	}
	if state == "removed-owner" {
		checkRemovedOwner(t, p, store, sealed, provider)
		return
	}
	var starts int32
	if hasJob {
		isolated := old
		isolated.Peers = []domain.InferencePeer{owner.peer, witness.peer, gone.peer}
		isolated.Peers[1].Address = owner.peer.Address
		mustInference(t, p.install(ctx, isolated))
		if p.dispatchNext(ctx) || provider.calls.Load() != 0 || p.votingRoster().Revision() != old.Revision() {
			t.Fatal("isolated owner provider calls and membership change", provider.calls.Load(), p.votingRoster().Revision() != old.Revision())
		}
		mustInference(t, p.install(ctx, old))
		if p.dispatchNext(ctx) || provider.calls.Load() != 0 || p.votingRoster().Revision() != current.Revision() {
			t.Fatal("expected membership refresh without execution")
		}
		if !p.dispatchNext(ctx) || provider.calls.Load() != 1 {
			t.Fatal("expected one start after convergence")
		}
		starts = 1
	} else {
		watch, cancel := context.WithTimeout(ctx, 10*time.Second)
		done := make(chan struct{})
		go func() {
			defer close(done)
			p.watchParticipation(watch)
		}()
		for watch.Err() == nil && p.votingRoster().Revision() != current.Revision() {
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
		<-done
	}
	for attempt := range 2 {
		if attempt == 1 {
			p = store.reopen(t)
		}
		if p.votingRoster().Revision() != current.Revision() {
			t.Fatal("membership failed to converge", attempt)
		}
		changes, err := p.db.DeviceParticipation(ctx, old.Cluster)
		mustInference(t, err)
		if len(changes) != 1 || changes[0].Edit != edit || !changes[0].Valid() {
			t.Fatal("signed withdrawal did not survive recovery")
		}
		mustInference(t, p.install(ctx, old))
		if p.votingRoster().Revision() != current.Revision() || p.dispatchNext(ctx) || provider.calls.Load() != starts {
			t.Fatal("an old registration revived a withdrawn peer or ran work")
		}
		if state == "owned" {
			checkRestoredGrant(t, p, sealed)
		}
		mustInference(t, p.db.Integrity(ctx))
		mustInference(t, p.db.Close())
		p.keys.Lock()
	}
}

// Catch up a recovered replica before activating it. Only the original owner serves.
func TestRestoredReplicaRejoin(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	owner := workerFixture(t, actor.person, actor.device, provider.port)
	replica := workerFixture(t, actor.person, actor.device, provider.port)
	r := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, replica.peer}}
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	job := domain.InferenceJob{Owner: owner.peer.ID, User: actor.person.Fingerprint(), Revision: r.Revision(), Pool: "Chat Pool", Packet: packet}
	for _, w := range []inferenceFixture{owner, replica} {
		mustInference(t, w.p.install(ctx, r))
		mustInference(t, w.p.admit(ctx, job))
	}
	replica.stop()
	snapshot := filepath.Join(t.TempDir(), "old.db")
	mustInference(t, replica.p.db.Backup(ctx, snapshot))
	mustInference(t, replica.p.db.Close())
	replica.p.keys.Lock()
	change := identity.PolicyEdit{Kind: "device_participation", Cluster: r.Cluster, Target: replica.peer.ID, ID: commandID(), Base: 1, Value: "paused"}
	pause, err := actor.person.Propose(actor.device, change)
	mustInference(t, err)
	_, err = owner.c.Participation(ctx, &pause)
	mustInference(t, err)
	if !owner.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("owner did not finish alone")
	}
	original, err := owner.p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	peers, err := json.Marshal([]domain.InferencePeer{owner.peer})
	mustInference(t, err)
	change.ID, change.Base, change.Value, change.Service = commandID(), 2, "joining", string(peers)
	join, err := actor.person.Propose(actor.device, change)
	mustInference(t, err)
	_, err = owner.c.Participation(ctx, &join)
	mustInference(t, err)
	change.ID, change.Base, change.Value, change.Service = "play-"+join.Edit.ID, 3, "active", join.Edit.ID
	play, err := actor.person.Propose(actor.device, change)
	mustInference(t, err)
	store := replica.store
	store.Database = filepath.Join(t.TempDir(), "recovered.db")
	mustInference(t, persistence.RestoreBackup(ctx, snapshot, store.Database))
	p := store.reopen(t)
	mustInference(t, p.db.SaveParticipation(ctx, join, true))
	mustInference(t, p.RefreshParticipation(ctx))
	owner.p.keys.Lock()
	if p.PrepareRejoin(ctx, play) == nil || p.db.SaveParticipation(ctx, play, true) == nil || p.dispatchNext(ctx) {
		t.Fatal("replica activated without the ledger")
	}
	mustInference(t, p.db.Close())
	p.keys.Lock()
	mustInference(t, owner.p.keys.Unlock(""))
	p = store.reopen(t)
	pending, err := p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	if pending.State != "queued" || pending.Output != nil || p.db.SaveParticipation(ctx, play, true) == nil {
		t.Fatal("interrupted catch-up lost the job or permitted activation after reopen")
	}
	mustInference(t, p.PrepareRejoin(ctx, play))
	for step := range 3 {
		if step > 0 {
			p = store.reopen(t)
		}
		if step == 1 {
			mustInference(t, p.db.SaveParticipation(ctx, play, true))
			mustInference(t, p.RefreshParticipation(ctx))
			_, err = owner.c.Participation(ctx, &play)
			mustInference(t, err)
		}
		paused, e := p.db.IsPaused(ctx, r.Cluster, replica.peer.ID)
		mustInference(t, e)
		if paused != (step == 0) || step > 0 && p.votingRoster().Revision() != owner.p.votingRoster().Revision() {
			t.Fatal("unexpected participation after catch-up", step)
		}
		row, e := p.db.InferenceRecord(ctx, id)
		mustInference(t, e)
		if row.State != "finished" || row.Claim != original.Claim || row.Output == nil || domain.InferenceDigest(row.Output) != domain.InferenceDigest(original.Output) || p.dispatchNext(ctx) || provider.calls.Load() != 1 {
			t.Fatal("recovered receipt lost or replayed", step)
		}
		mustInference(t, p.db.Integrity(ctx))
		mustInference(t, p.db.Close())
		p.keys.Lock()
	}
}
