// Restore a private worker before its participation watcher starts.
// Check local grants and client submissions against the surviving voter.
package app

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

// Only the surviving peer sees the signed change while the owner is down.
// Start the owner's normal participation watcher without exposing a listener.
func TestStaleOwnerParticipation(t *testing.T) {
	for _, state := range []string{"watcher", "queued", "owned", "removed-owner", "client", "removed-voter"} {
		t.Run(state, func(t *testing.T) {
			checkStaleOwner(t, state)
		})
	}
}

func checkStaleOwner(t *testing.T, state string) {
	t.Helper()
	client := state == "client" || state == "removed-voter"
	hasJob := !client && state != "watcher"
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
	if state == "removed-owner" || state == "removed-voter" {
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
	if client {
		provider.release()
		checkRestoredSubmit(t, p, store, actor, witness, old, current, provider, state == "removed-voter")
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

func checkRestoredSubmit(t *testing.T, p *inferencePool, store receiptStore, actor workspaceActor, witness inferenceFixture, old, current domain.InferenceRoster, provider *priorityProvider, removed bool) {
	t.Helper()
	ctx := t.Context()
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	user := witness.c.Access
	job := domain.InferenceJob{Owner: user.Device, User: user.User, Revision: old.Revision(), Pool: "Chat Pool", Packet: packet}
	submit := domain.InferenceCommand{Operation: "submit", Job: job}
	read := domain.InferenceCommand{Operation: "job-state", ID: id}
	_, err = witness.c.Inference(ctx, submit)
	mustInference(t, err)
	for attempt := range 2 {
		if attempt == 1 {
			p = store.reopen(t)
			saved, e := p.db.InferenceRecord(ctx, id)
			mustInference(t, e)
			if saved.State != "queued" || saved.Output != nil || domain.InferenceDigest(saved.Job) != domain.InferenceDigest(job) {
				t.Fatal("lost queued submission across restart")
			}
		}
		client, wrong, clientAddress, closeServer := openRestoredVoter(t, p, actor)
		_, denied := wrong.Inference(ctx, submit)
		if !errors.Is(denied, httpapi.ErrDenied) {
			t.Fatal("accepted another device's submission")
		}
		if attempt == 1 {
			target := inferenceFixture{p: p, c: client, peer: domain.InferencePeer{ID: p.self, Address: clientAddress}}
			_, relay := routeFixtureClients(t, actor.person, actor.device, store.Port, &target)
			client = target.c
			relay.Keys.Lock()
			_, blocked := client.Inference(ctx, read)
			if blocked == nil {
				t.Fatal("routed read bypassed the locked bridge")
			}
			mustInference(t, relay.Keys.Unlock(""))
		}
		_, err = client.Inference(ctx, submit)
		mustInference(t, err)
		status, e := client.Inference(ctx, read)
		mustInference(t, e)
		if status.State != "queued" || status.Output != nil {
			t.Fatal("submission was not durably queued", attempt, status.State)
		}
		closeServer()
		if p.dispatchNext(ctx) || provider.calls.Load() != 0 {
			t.Fatal("started before agreement", attempt)
		}
		if removed && p.confirmParticipation(ctx, old) {
			t.Fatal("withdrawn voter confirmed old membership")
		}
		if attempt == 0 || removed {
			mustInference(t, p.db.Integrity(ctx))
			mustInference(t, p.db.Close())
			p.keys.Lock()
		}
	}
	if removed {
		return
	}
	p.confirmParticipation(ctx, old)
	if p.votingRoster().Revision() != current.Revision() {
		t.Fatal("no convergence")
	}
	if !p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("missing completion after reconciliation", provider.calls.Load())
	}
	finished, err := p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	if finished.State != "finished" || finished.Claim.Revision != current.Revision() || finished.Claim.Executor != p.self {
		t.Fatal("wrong execution authority after reconciliation")
	}
	mustInference(t, p.db.Close())
	p.keys.Lock()
	p = store.reopen(t)
	client, _, _, _ := openRestoredVoter(t, p, actor)
	_, err = client.Inference(ctx, submit)
	mustInference(t, err)
	result, err := client.Inference(ctx, domain.InferenceCommand{Operation: "result", ID: id})
	mustInference(t, err)
	reopened, err := p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	if reopened.Claim != finished.Claim || domain.InferenceDigest(reopened.Output) != domain.InferenceDigest(finished.Output) {
		t.Fatal("retry changed the completed attempt")
	}
	other, err := witness.c.Inference(ctx, domain.InferenceCommand{Operation: "result", ID: id})
	mustInference(t, err)
	if result.State != "finished" || other.State != result.State || result.Output == nil || domain.InferenceDigest(result.Output) != domain.InferenceDigest(other.Output) || p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("replayed or divergent client result")
	}
	mustInference(t, p.db.Integrity(ctx))
}

// Authenticate both installations over a fresh, pinned loopback listener.
func openRestoredVoter(t *testing.T, p *inferencePool, actor workspaceActor) (*httpapi.WorkerClient, *httpapi.WorkerClient, string, func()) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(l, t.TempDir(), p.db, p.keys, httpapi.WorkerSurface{Inference: p, Inventory: p.inventory})
	closeServer := sync.OnceFunc(func() {
		mustInference(t, server.Close())
	})
	t.Cleanup(closeServer)
	open := func(key *identity.Session) *httpapi.WorkerClient {
		c, e := httpapi.OpenWorker(t.Context(), l.Addr().String(), p.self, actor.person, key)
		mustInference(t, e)
		return c
	}
	return open(actor.device), open(fixtureDevice(t)), l.Addr().String(), closeServer
}
