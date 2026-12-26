// Exercise loss of the job owner or a required voter after a real provider request begins.
// Reconnect the same identity on a changed endpoint and retry only the durable result.
package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type receiptStore struct {
	Database, Keys string
	Port           int
}

func (r receiptStore) reopen(t *testing.T) *inferencePool {
	t.Helper()
	ctx := t.Context()
	keys := identity.NewSession(r.Keys)
	mustInference(t, keys.Unlock(""))
	db, err := persistence.Open(ctx, r.Database)
	mustInference(t, err)
	t.Cleanup(func() {
		_ = db.Close()
		keys.Lock()
	})
	mustInference(t, db.Migrate(ctx))
	monitor := inventory.New(r.Port, db.SaveOllamaPort, db.CPUBaseline)
	_, err = monitor.Refresh(ctx, r.Port)
	mustInference(t, err)
	p, err := newInferencePool(ctx, db, keys, monitor)
	mustInference(t, err)
	return p
}

// The child deliberately skips cleanup, leaving SQLite to recover the WAL.
func TestReceiptExecutorChild(t *testing.T) {
	if os.Getenv("APPARAT_RECEIPT_CHILD") != "1" {
		t.Skip("subprocess only")
	}
	var store receiptStore
	mustInference(t, json.NewDecoder(os.Stdin).Decode(&store))
	p := store.reopen(t)
	// A missing full-roster acknowledgement makes dispatchNext return false
	// even after the provider ran. Inspect the durable obligation directly.
	p.dispatchNext(t.Context())
	left, err := p.db.PendingInferenceResults(t.Context(), p.self, "")
	mustInference(t, err)
	if len(left) != 1 || p.deliverPendingResults(t.Context()) {
		t.Fatal("expected exactly one dispatch with incomplete delivery")
	}
	os.Exit(47)
}

func crashReceiptExecutor(t *testing.T, executor inferenceFixture) (*os.Process, <-chan error) {
	t.Helper()
	executor.stop()
	executor.p.keys.Lock()
	mustInference(t, executor.p.db.Close())
	body, err := json.Marshal(executor.store)
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestReceiptExecutorChild$")
	cmd.Env = append(os.Environ(), "APPARAT_RECEIPT_CHILD=1")
	cmd.Stdin = bytes.NewReader(body)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	mustInference(t, cmd.Start())
	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		if cmd.ProcessState.ExitCode() == 47 {
			err = nil
		} else if err == nil {
			err = errors.New("child missed crash boundary")
		}
		done <- err
	}()
	return cmd.Process, done
}

func TestInferenceReceiptPartition(t *testing.T) {
	for _, role := range []string{"worker-owner", "client-voter", "during-provider"} {
		t.Run(role, func(t *testing.T) {
			ctx := t.Context()
			actor := fixtureActor(t, "Owner")
			provider := newPriorityProvider(t, "fixture", "chosen")
			executor := workerFixture(t, actor.person, actor.device, provider.port)
			lost := workerFixture(t, actor.person, actor.device, provider.port)
			other := workerFixture(t, actor.person, actor.device, provider.port)
			nodes := []inferenceFixture{executor, lost, other}
			roster := domain.InferenceRoster{Cluster: executor.c.Access.Cluster, Peers: []domain.InferencePeer{executor.peer, lost.peer, other.peer}}
			owner := lost.peer.ID
			if role == "client-voter" {
				owner = executor.c.Access.Device
			}
			id, err := domain.NewID(time.Now(), nil)
			mustInference(t, err)
			model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
			packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
			job := domain.InferenceJob{Revision: roster.Revision(), Owner: owner, User: actor.person.Fingerprint(), Pool: "Chat Pool", Packet: packet}
			for _, n := range nodes {
				mustInference(t, n.p.install(ctx, roster))
				mustInference(t, n.p.admit(ctx, job))
			}
			child, done := crashReceiptExecutor(t, executor)
			defer provider.release()
			select {
			case <-provider.entered:
			case e := <-done:
				t.Fatal("dispatch returned before provider start", e)
			case <-time.After(10 * time.Second):
				t.Fatal("no provider request")
			}
			granted, err := lost.p.db.InferenceRecord(ctx, id)
			mustInference(t, err)
			if granted.State != "owned" || granted.Claim.Executor != executor.peer.ID {
				t.Fatal("missing independent ownership grant")
			}
			l, err := net.Listen("tcp", "127.0.0.1:0")
			mustInference(t, err)
			defer func() {
				_ = l.Close()
			}()
			lost.stop()
			interrupted := role == "during-provider"
			if interrupted {
				mustInference(t, child.Kill())
			} else {
				provider.release()
			}
			select {
			case e := <-done:
				if interrupted {
					var exit *exec.ExitError
					if !errors.As(e, &exit) || exit.Success() {
						t.Fatal("executor did not die during provider execution")
					}
					provider.release()
				} else {
					mustInference(t, e)
				}
			case <-time.After(15 * time.Second):
				t.Fatal("dispatch stalled after disconnect")
			}
			recovered := executor.store.reopen(t)
			if recovered.self != executor.peer.ID || recovered.votingRoster().Revision() != job.Revision {
				t.Fatal("executor lost its identity or roster")
			}
			pending, err := recovered.db.PendingInferenceResults(ctx, executor.peer.ID, "")
			mustInference(t, err)
			valid := func(out *domain.ChatOutput) bool {
				if interrupted {
					return out != nil && out.Finish == "indeterminate" && out.Interruption == domain.ModelRestart && out.Text == ""
				}
				return out != nil && out.Text == "OK"
			}
			if len(pending) != 1 || pending[0].Claim != granted.Claim || !valid(pending[0].Output) {
				t.Fatal("missing sealed result")
			}
			if recovered.dispatchNext(ctx) || recovered.deliverPendingResults(ctx) || provider.calls.Load() != 1 {
				t.Fatal("restarted scheduler replayed work or lost pending receipt")
			}
			p := lost.p
			server := httpapi.ServeWorkerListener(l, p.runtime.config.ArtifactsDir, p.db, p.keys, httpapi.WorkerSurface{Inference: p, Inventory: p.inventory, Workspace: p.runtime.serveWorkspace, Metrics: &p.runtime.observations})
			defer func() {
				_ = server.Close()
			}()
			moved := domain.InferenceRoster{Cluster: roster.Cluster, Peers: []domain.InferencePeer{executor.peer, {ID: lost.peer.ID, Address: l.Addr().String()}, other.peer}}
			if moved.Revision() != job.Revision {
				t.Fatal("address changed voting revision")
			}
			for _, pool := range []*inferencePool{p, other.p, recovered} {
				mustInference(t, pool.install(ctx, moved))
			}
			if !recovered.deliverPendingResults(ctx) || recovered.deliverPendingResults(ctx) {
				t.Fatal("receipt did not drain exactly once")
			}
			for _, pool := range []*inferencePool{p, other.p, recovered} {
				row, e := pool.db.InferenceRecord(ctx, id)
				mustInference(t, e)
				if row.State != "finished" || !valid(row.Output) || row.Claim != granted.Claim || pool.dispatchNext(ctx) {
					t.Fatal("replica disagreed or dispatched completed job")
				}
			}
			mustInference(t, recovered.db.Close())
			drained := executor.store.reopen(t)
			left, err := drained.db.PendingInferenceResults(ctx, drained.self, "")
			mustInference(t, err)
			if len(left) != 0 || drained.dispatchNext(ctx) || drained.deliverPendingResults(ctx) {
				t.Fatal("delivered receipt became pending on restart")
			}
			if provider.calls.Load() != 1 {
				t.Fatal("provider started more than once")
			}
		})
	}
}

func TestInferenceStopWithoutExecutor(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	a := workerFixture(t, actor.person, actor.device, provider.port)
	b := workerFixture(t, actor.person, actor.device, provider.port)
	r := domain.InferenceRoster{Cluster: a.c.Access.Cluster, Peers: []domain.InferencePeer{a.peer, b.peer}}
	id, e := domain.NewID(time.Now(), nil)
	mustInference(t, e)
	model := domain.ModelRef{Provider: "ollama", Name: "absent", Digest: "absent"}
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	job := domain.InferenceJob{Revision: r.Revision(), Owner: a.c.Access.Device, User: a.c.Access.User, Pool: "Chat Pool", Packet: packet}
	for _, n := range []inferenceFixture{a, b} {
		mustInference(t, n.p.install(ctx, r))
		_, e = n.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
		mustInference(t, e)
		if n.p.dispatchNext(ctx) {
			t.Fatal("unavailable model dispatched")
		}
		for range 2 {
			ack, e := n.c.Inference(ctx, domain.InferenceCommand{Operation: "cancel-generation", ID: id})
			mustInference(t, e)
			if ack.State != "cancelled" {
				t.Fatal("Stop was not acknowledged")
			}
		}
		again, e := newInferencePool(ctx, n.p.db, n.p.keys, n.p.inventory)
		mustInference(t, e)
		mustInference(t, again.install(ctx, r))
		for _, op := range []string{"job-state", "task", "result"} {
			q := domain.InferenceCommand{Operation: op, ID: id}
			live, e := n.c.Inference(ctx, q)
			mustInference(t, e)
			reopened, e := again.InferenceUser(ctx, n.c.Access, q)
			mustInference(t, e)
			for _, reply := range []domain.InferenceReply{live, reopened} {
				if reply.State != "cancelled" || reply.Output != nil || len(reply.Status.Awaiting) != 0 || (op == "task" && (reply.Task == nil || reply.Task.State != "cancelled")) {
					t.Fatalf("%s reports %q after acknowledged Stop", op, reply.State)
				}
			}
		}
		if again.dispatchNext(ctx) || provider.calls.Load() != 0 {
			t.Fatal("Stop allowed provider start")
		}
	}
}

func TestInferenceExpandedReceipt(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	a := workerFixture(t, actor.person, actor.device, provider.port)
	b := workerFixture(t, actor.person, actor.device, provider.port)
	c := workerFixture(t, actor.person, actor.device, provider.port)
	roster := domain.InferenceRoster{Cluster: a.c.Access.Cluster, Peers: []domain.InferencePeer{a.peer, b.peer}}
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	job := domain.InferenceJob{Revision: roster.Revision(), Owner: a.c.Access.Device, User: a.c.Access.User, Pool: "Chat Pool", Packet: packet}
	for _, node := range []inferenceFixture{a, b} {
		mustInference(t, node.p.install(ctx, roster))
		_, err = node.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
		mustInference(t, err)
	}
	if !a.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("two-worker result missing")
	}
	original, err := a.p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	expanded := domain.InferenceRoster{Cluster: roster.Cluster, Peers: []domain.InferencePeer{a.peer, b.peer, c.peer}}
	for _, node := range []inferenceFixture{a, b, c} {
		mustInference(t, node.p.install(ctx, expanded))
	}
	q := domain.InferenceCommand{Operation: "restore-result", Claim: original.Claim, Job: job, Output: original.Output}
	other, e := b.p.peerClient(c.peer)
	mustInference(t, e)
	_, e = other.Call(ctx, q)
	if e == nil {
		t.Fatal("nonexecutor restored another worker's claim")
	}
	client, e := a.p.peerClient(c.peer)
	mustInference(t, e)
	damaged := q
	damaged.Claim.Digest = "incorrect"
	_, e = client.Call(ctx, damaged)
	if e == nil {
		t.Fatal("damaged receipt acknowledged")
	}
	_, e = c.p.db.InferenceRecord(ctx, id)
	if !errors.Is(e, sql.ErrNoRows) {
		t.Fatal("rejected receipt created runnable work")
	}

	for range 2 {
		ack, e := client.Call(ctx, q)
		mustInference(t, e)
		if ack.State != "finished" {
			t.Fatal("missing late receipt acknowledgement")
		}
	}
	q.Output = &domain.ChatOutput{Finish: "stop", Text: "conflict"}
	_, e = client.Call(ctx, q)
	if e == nil {
		t.Fatal("conflicting result accepted")
	}
	for _, node := range []inferenceFixture{a, b, c} {
		row, e := node.p.db.InferenceRecord(ctx, id)
		mustInference(t, e)
		if row.Claim != original.Claim || row.State != "finished" || row.Output == nil || row.Output.Text != "OK" || row.Claim.Revision != roster.Revision() || node.p.dispatchNext(ctx) {
			t.Fatal("old result changed after expansion")
		}
	}
	if provider.calls.Load() != 1 {
		t.Fatal("late receipt replayed work")
	}
}

func admitRestoredJob(t *testing.T, owner inferenceFixture, old domain.InferenceRoster, seal bool) domain.InferenceClaim {
	t.Helper()
	ctx := t.Context()
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	job := domain.InferenceJob{Owner: owner.peer.ID, User: owner.c.Access.User, Revision: old.Revision(), Pool: "Chat Pool", Packet: packet}
	mustInference(t, owner.p.admit(ctx, job))
	if seal {
		return sealLocalGrant(t, owner, old, job)
	}
	return domain.InferenceClaim{}
}

// The survivor refuses the removed fingerprint. An unanswered request
// cannot authorize even a local grant that predates the removal.
func checkRemovedOwner(t *testing.T, p *inferencePool, store receiptStore, sealed domain.InferenceClaim, provider *priorityProvider) {
	t.Helper()
	ctx := t.Context()
	for attempt := range 2 {
		if attempt == 1 {
			p = store.reopen(t)
		}
		for range 2 {
			if p.dispatchNext(ctx) || provider.calls.Load() != 0 {
				t.Fatal("removed owner dispatched a local grant")
			}
		}
		row, err := p.db.InferenceRecord(ctx, sealed.Job)
		mustInference(t, err)
		if row.State != "owned" || row.Claim != sealed || row.Output != nil {
			t.Fatal("unconfirmed grant was replaced or completed")
		}
		mustInference(t, p.db.Integrity(ctx))
		mustInference(t, p.db.Close())
		p.keys.Lock()
	}
}
