// Recover older worker-owned jobs after another peer received their outcome.
// Temporary databases and loopback peers keep the rollback off the live cluster.
package app

import (
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestDeliveredOwnerRollback(t *testing.T) {
	for _, state := range []string{"queued", "owned"} {
		t.Run(state, func(t *testing.T) {
			ctx := t.Context()
			actor := fixtureActor(t, "Owner")
			provider := newPriorityProvider(t, "fixture", "chosen")
			provider.release()
			owner := workerFixture(t, actor.person, actor.device, provider.port)
			peer := workerFixture(t, actor.person, actor.device, provider.port)
			r := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, peer.peer}}
			mustInference(t, owner.p.install(ctx, r))
			mustInference(t, peer.p.install(ctx, r))
			admitRestoredJob(t, owner, r, state == "owned")
			var before domain.InferenceRecord
			mustInference(t, owner.p.db.InferenceRecords(ctx, func(row domain.InferenceRecord) error {
				before = row
				return nil
			}))
			if before.State != state {
				t.Fatal("incorrect backup state", before.State)
			}
			id := before.Job.Packet.Job
			backup := filepath.Join(t.TempDir(), "before.db")
			mustInference(t, owner.p.db.Backup(ctx, backup))
			if !owner.p.dispatchNext(ctx) || !owner.p.deliverPendingResults(ctx) || provider.calls.Load() != 1 {
				t.Fatal("expected one completed and delivered job", provider.calls.Load())
			}
			row, err := peer.p.db.InferenceRecord(ctx, id)
			mustInference(t, err)
			if row.State != "finished" || row.Output == nil || row.Output.Text != "OK" {
				t.Fatal("missing replicated result")
			}
			owner.stop()
			mustInference(t, owner.p.db.Close())
			owner.p.keys.Lock()
			store := owner.store
			store.Database = filepath.Join(t.TempDir(), "restored.db")
			mustInference(t, persistence.RestoreBackup(ctx, backup, store.Database))
			for range 2 {
				p := store.reopen(t)
				if p.dispatchNext(ctx) || provider.calls.Load() != 1 {
					t.Fatal("duplicate provider call after owner rollback", provider.calls.Load())
				}
				pending, err := p.db.InferenceRecord(ctx, id)
				mustInference(t, err)
				if pending.State != state || pending.Claim != before.Claim || pending.Output != nil {
					t.Fatal("replica changed the restored owner's grant or result")
				}
				checkRestoredGrant(t, peer.p, row.Claim)
				mustInference(t, p.db.Integrity(ctx))
				mustInference(t, p.db.Close())
				p.keys.Lock()
			}
		})
	}
}

// The only safe retry is delivery of the original executor's sealed output.
func TestRollbackRemoteDelivery(t *testing.T) {
	checkRemoteRollback(t, false)
}

func TestRollbackPausedExecutor(t *testing.T) {
	checkRemoteRollback(t, true)
}

func checkRemoteRollback(t *testing.T, paused bool) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	owner := workerFixture(t, actor.person, actor.device, provider.port)
	executor := workerFixture(t, actor.person, actor.device, provider.port)
	spare := workerFixture(t, actor.person, actor.device, provider.port)
	r := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, executor.peer, spare.peer}}
	for _, w := range []inferenceFixture{owner, executor, spare} {
		mustInference(t, w.p.install(ctx, r))
	}
	admitRestoredJob(t, owner, r, false)
	var job domain.InferenceJob
	mustInference(t, owner.p.db.InferenceRecords(ctx, func(row domain.InferenceRecord) error {
		job = row.Job
		return nil
	}))
	for _, w := range []inferenceFixture{executor, spare} {
		mustInference(t, w.p.admit(ctx, job))
	}
	backup := filepath.Join(t.TempDir(), "before.db")
	mustInference(t, owner.p.db.Backup(ctx, backup))
	if !executor.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("original executor did not run")
	}
	row, err := executor.p.db.InferenceRecord(ctx, job.Packet.Job)
	mustInference(t, err)
	checkRestoredGrant(t, owner.p, row.Claim)
	if paused {
		if !executor.p.deliverPendingResults(ctx) {
			t.Fatal("executor did not deliver to the surviving replica")
		}
		checkRestoredGrant(t, spare.p, row.Claim)
	}
	owner.stop()
	mustInference(t, owner.p.db.Close())
	owner.p.keys.Lock()
	store := owner.store
	store.Database = filepath.Join(t.TempDir(), "restored.db")
	mustInference(t, persistence.RestoreBackup(ctx, backup, store.Database))
	p := store.reopen(t)
	if paused {
		pause, err := actor.person.Propose(actor.device, identity.PolicyEdit{Kind: "device_participation", Cluster: r.Cluster, Target: executor.peer.ID, ID: commandID(), Base: 1, Value: "paused"})
		mustInference(t, err)
		for _, node := range []*inferencePool{p, spare.p} {
			mustInference(t, node.db.SaveParticipation(ctx, pause, true))
			mustInference(t, node.RefreshParticipation(ctx))
			if len(node.votingRoster().Peers) != 2 || node.table.Member(executor.peer.ID) {
				t.Fatal("paused executor still active")
			}
		}
		for pass := range 2 {
			if pass == 1 {
				mustInference(t, p.db.Close())
				p.keys.Lock()
				p = store.reopen(t)
			}
			if !p.confirmParticipation(ctx, p.votingRoster()) {
				t.Fatal("active peers did not agree")
			}
			if p.dispatchNext(ctx) || provider.calls.Load() != 1 {
				t.Fatal("delivered job executed after the executor paused", provider.calls.Load())
			}
			pending, err := p.db.InferenceRecord(ctx, row.Claim.Job)
			mustInference(t, err)
			if pending.State != "queued" || pending.Output != nil {
				t.Fatal("surviving replica replaced the owner's missing result")
			}
			checkRestoredGrant(t, spare.p, row.Claim)
		}
		owner.p = p
		fresh := admitRestoredJob(t, owner, p.votingRoster(), true)
		if !p.dispatchNext(ctx) || provider.calls.Load() != 2 {
			t.Fatal("historical claim prevented unrelated work")
		}
		checkRestoredGrant(t, p, fresh)
		return
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(l, t.TempDir(), p.db, p.keys, httpapi.WorkerSurface{Inference: p, Inventory: p.inventory})
	defer func() {
		_ = server.Close()
	}()
	moved := domain.InferenceRoster{Cluster: r.Cluster, Peers: []domain.InferencePeer{{ID: p.self, Address: l.Addr().String()}, executor.peer, spare.peer}}
	for _, node := range []*inferencePool{p, executor.p, spare.p} {
		mustInference(t, node.install(ctx, moved))
	}
	if spare.p.dispatchNext(ctx) || p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("rolled-back owner authorized a competing start")
	}
	wrong := row.Claim
	wrong.Attempt, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	client, err := executor.p.peerClient(moved.Peers[0])
	mustInference(t, err)
	reply, err := client.Call(ctx, domain.InferenceCommand{Operation: "confirm", Claim: wrong})
	if err == nil && reply.Answer.Holder == wrong {
		t.Fatal("right executor obtained a different attempt")
	}
	if !executor.p.deliverPendingResults(ctx) || executor.p.deliverPendingResults(ctx) {
		t.Fatal("original delivery did not drain exactly once")
	}
	for _, node := range []*inferencePool{p, executor.p, spare.p} {
		checkRestoredGrant(t, node, row.Claim)
		if node.dispatchNext(ctx) || provider.calls.Load() != 1 {
			t.Fatal("completed job ran again")
		}
	}
}

// New jobs still need the usual membership majority. Jobs from an older
// ledger must first hear from the peer that could have a newer receipt.
func TestRollbackPeerUnavailable(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	owner := workerFixture(t, actor.person, actor.device, provider.port)
	online := workerFixture(t, actor.person, actor.device, provider.port)
	away := workerFixture(t, actor.person, actor.device, provider.port)
	r := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, online.peer, away.peer}}
	for _, w := range []inferenceFixture{owner, online, away} {
		mustInference(t, w.p.install(ctx, r))
	}
	old := admitRestoredJob(t, owner, r, true)
	owner.stop()
	mustInference(t, owner.p.db.Close())
	owner.p.keys.Lock()
	p := owner.store.reopen(t)
	isolated := domain.InferenceRoster{Cluster: r.Cluster, Peers: []domain.InferencePeer{owner.peer, online.peer, {ID: away.peer.ID, Address: owner.peer.Address}}}
	mustInference(t, p.install(ctx, isolated))
	if p.dispatchNext(ctx) || provider.calls.Load() != 0 {
		t.Fatal("used a bare majority to clear pending recovery")
	}
	owner.p = p
	fresh := admitRestoredJob(t, owner, r, true)
	if !p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("unavailable third peer blocked fresh work")
	}
	checkRestoredGrant(t, p, fresh)
	mustInference(t, p.install(ctx, r))
	if !p.dispatchNext(ctx) || provider.calls.Load() != 2 {
		t.Fatal("did not recover the old local job after the peer returned")
	}
	checkRestoredGrant(t, p, old)
}

// A roster revision must not hide an active provider from an older owner.
func TestRollbackActiveExecutor(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	owner := workerFixture(t, actor.person, actor.device, provider.port)
	executor := workerFixture(t, actor.person, actor.device, provider.port)
	spare := workerFixture(t, actor.person, actor.device, provider.port)
	r := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, executor.peer, spare.peer}}
	for _, w := range []inferenceFixture{owner, executor, spare} {
		mustInference(t, w.p.install(ctx, r))
	}
	admitRestoredJob(t, owner, r, false)
	var job domain.InferenceJob
	mustInference(t, owner.p.db.InferenceRecords(ctx, func(row domain.InferenceRecord) error {
		job = row.Job
		return nil
	}))
	mustInference(t, executor.p.admit(ctx, job))
	backup := filepath.Join(t.TempDir(), "before.db")
	mustInference(t, owner.p.db.Backup(ctx, backup))
	done := make(chan struct{})
	go func() {
		defer close(done)
		executor.p.dispatchNext(ctx)
	}()
	defer func() {
		provider.release()
		<-done
	}()
	select {
	case <-provider.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("provider did not start")
	}
	row, err := executor.p.db.InferenceRecord(ctx, job.Packet.Job)
	mustInference(t, err)
	if row.State != "dispatching" {
		t.Fatal("missing active dispatch")
	}
	owner.stop()
	mustInference(t, owner.p.db.Close())
	owner.p.keys.Lock()
	store := owner.store
	store.Database = filepath.Join(t.TempDir(), "restored.db")
	mustInference(t, persistence.RestoreBackup(ctx, backup, store.Database))
	p := store.reopen(t)
	pause, err := actor.person.Propose(actor.device, identity.PolicyEdit{Kind: "device_participation", Cluster: r.Cluster, Target: spare.peer.ID, ID: commandID(), Base: 1, Value: "paused"})
	mustInference(t, err)
	for _, node := range []*inferencePool{p, executor.p} {
		mustInference(t, node.db.SaveParticipation(ctx, pause, true))
	}
	mustInference(t, p.RefreshParticipation(ctx))
	if executor.p.RefreshParticipation(ctx) == nil || executor.p.votingRoster().Revision() != r.Revision() {
		t.Fatal("changed the executor's roster during dispatch")
	}
	if p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("restored owner raced the running provider", provider.calls.Load())
	}
	provider.release()
	<-done
	mustInference(t, executor.p.RefreshParticipation(ctx))
	if !p.confirmParticipation(ctx, p.votingRoster()) || p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("lost the completion while applying the deferred pause")
	}
	finished, err := executor.p.db.InferenceRecord(ctx, job.Packet.Job)
	mustInference(t, err)
	_, err = p.InferencePeer(ctx, executor.peer.ID, domain.InferenceCommand{Operation: "restore-result", Claim: row.Claim, Job: job, Output: finished.Output})
	mustInference(t, err)
	checkRestoredGrant(t, p, row.Claim)
	if p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("retried after accepting the original completion")
	}
}
