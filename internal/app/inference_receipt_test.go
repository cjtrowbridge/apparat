// Exercise loss of the job owner or a required voter after a real provider request begins.
// Reconnect the same identity on a changed endpoint and retry only the durable result.
package app

import (
	"database/sql"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestInferenceReceiptPartition(t *testing.T) {
	for _, role := range []string{"worker-owner", "client-voter"} {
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
			done := make(chan bool, 1)
			go func() {
				done <- executor.p.dispatchNext(ctx)
			}()
			defer provider.release()
			select {
			case <-provider.entered:
			case <-done:
				t.Fatal("dispatch returned before provider start")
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
			provider.release()
			select {
			case <-done:
			case <-time.After(15 * time.Second):
				t.Fatal("dispatch stalled after disconnect")
			}
			if executor.p.deliverPendingResults(ctx) {
				t.Fatal("marked delivered with one peer offline")
			}
			pending, err := executor.p.db.PendingInferenceResults(ctx, executor.peer.ID, "")
			mustInference(t, err)
			if len(pending) != 1 || pending[0].Claim != granted.Claim || pending[0].Output == nil || pending[0].Output.Text != "OK" {
				t.Fatal("missing sealed result")
			}
			recovered, err := newInferencePool(ctx, executor.p.db, executor.p.keys, executor.p.inventory)
			mustInference(t, err)
			mustInference(t, recovered.install(ctx, roster))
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
				if row.State != "finished" || row.Output == nil || row.Output.Text != "OK" || row.Claim != granted.Claim || pool.dispatchNext(ctx) {
					t.Fatal("replica disagreed or dispatched completed job")
				}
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
