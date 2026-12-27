// Exercise the session home, remote executor and another roster member while
// the submitting console loses both of its independently authorized GUI paths.
package app

import (
	"context"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMeshChatHandoff(t *testing.T) {
	for _, pool := range []string{"Chat Pool", "Project Pool", "Client cancellation"} {
		t.Run(pool, func(t *testing.T) {
			exerciseChatHandoff(t, pool, false, false)
		})
		if pool == "Client cancellation" {
			continue
		}
		t.Run(pool+" Stop", func(t *testing.T) {
			exerciseChatHandoff(t, pool, true, false)
		})
	}
}

func exerciseChatHandoff(t *testing.T, pool string, stop, installed bool) {
	ctx := t.Context()
	dir := t.TempDir()
	user := workspaceActor{person: identity.NewPersonal(dir), device: fixtureDevice(t)}
	mustInference(t, user.person.Create("Owner", []byte("fixture password")))
	provider, ref, timeout, completed := handoffProvider(t, installed)
	var nodes []inferenceFixture
	var roster domain.InferenceRoster
	for range 3 {
		w := workerFixture(t, user.person, user.device, provider.port)
		nodes = append(nodes, w)
		roster.Cluster = w.c.Access.Cluster
		roster.Peers = append(roster.Peers, w.peer)
	}
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	for i, node := range nodes {
		if node.peer.ID == roster.GlobalWriter(user.person.Fingerprint(), id) {
			nodes[0], nodes[i] = nodes[i], nodes[0]
			break
		}
	}
	home, executor, observer := &nodes[0], &nodes[1], &nodes[2]
	origin, relay := routeFixtureClients(t, user.person, user.device, provider.port, home, executor, observer)
	for _, node := range nodes {
		_, err = node.c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: roster})
		mustInference(t, err)
	}
	if pool == "Client cancellation" {
		backup := addBackupRelay(t, origin, *executor, user.person, dir)
		exerciseClientVotes(t, nodes, roster, provider, relay, backup, id, ref)
		return
	}
	verifyTraffic := traceHandoff(t, nodes)
	if pool == "Chat Pool" {
		q := domain.GlobalRequest{Session: id, Turn: id, Title: "Handoff", Input: "Reply OK.", Model: ref}
		_, err = home.c.Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: q})
	} else {
		project, e := domain.NewID(time.Now(), nil)
		mustInference(t, e)
		mustInference(t, home.p.db.RegisterProject(ctx, domain.Project{ID: project, Name: "Handoff", Location: t.TempDir()}))
		_, err = home.c.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-post", ProjectID: project, Path: ".", ID: id, Thread: id, Argument: "Reply OK.", Model: ref, TitleModel: ref})
	}
	mustInference(t, err)
	work, err := home.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 1 || work[0].Pool != pool {
		t.Fatal("wrong session owner or pool")
	}
	n := home.p.runtime
	n.reconcileChatWork(ctx, work[0])
	session, err := n.Chat(ctx, work[0].Project, id)
	mustInference(t, err)
	if len(session.Turns) != 1 || len(session.Turns[0].Steps) != 1 {
		t.Fatal("expected one pending generation")
	}
	job := session.Turns[0].Steps[0].Job
	backup := addBackupRelay(t, origin, *home, user.person, dir)
	done := make(chan bool, 1)
	go func() {
		done <- executor.p.dispatchNext(ctx)
	}()
	defer provider.release()
	select {
	case <-provider.entered:
	case <-done:
		t.Fatal("no provider start")
	case <-time.After(timeout):
		t.Fatal("provider timed out")
	}
	running, err := executor.p.db.InferenceRecord(ctx, job)
	mustInference(t, err)
	if running.Job.Owner != home.peer.ID || running.Claim.Executor != executor.peer.ID || running.Claim.Revision != roster.Revision() {
		t.Fatal("wrong admission or dispatch")
	}
	relay.Keys.Lock()
	q := domain.InferenceCommand{Operation: "task", ID: job}
	check := func(state string) {
		t.Helper()
		task, e := home.c.Inference(ctx, q)
		mustInference(t, e)
		if task.Task == nil || task.Task.Claim != running.Claim || task.State != state {
			t.Fatal("route change altered the attempt", task.State)
		}
	}
	check("owned")
	backup.Keys.Lock()
	_, err = home.c.Inference(ctx, q)
	if err == nil {
		t.Fatal("task reachable without either bridge")
	}
	wantText, wantStop, state, label, finish := "OK", "", "assistant", "OK", "stop"
	if stop {
		stopRoutedTurn(t, nodes, roster, running.Job, relay, backup, done)
		relay.Keys.Lock()
		wantText, wantStop, state, label, finish = "", domain.UserStopped, "stopped", domain.UserStopped, "cancelled"
	} else {
		provider.release()
		if !<-done {
			t.Fatal("dispatch failed during path loss")
		}
		n.reconcileChatWork(ctx, work[0])
		n.reconcileChatWork(ctx, work[0])
	}
	if installed {
		result := completed(t, stop)
		if !stop {
			wantText, label = result, result
		}
	}
	transcript := func() {
		t.Helper()
		if pool == "Chat Pool" {
			q := domain.InferenceCommand{Operation: "global-get", Global: domain.GlobalRequest{Session: id}}
			reply, e := home.c.Inference(ctx, q)
			mustInference(t, e)
			if reply.Artifact == nil || len(reply.Artifact.Session.Turns) != 1 || reply.Artifact.Session.Turns[0].Reply != wantText || reply.Artifact.Session.Turns[0].Stopped != wantStop {
				t.Fatal("routed global transcript mismatch")
			}
			return
		}
		reply, e := home.c.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-chat", ProjectID: work[0].Project, Path: ".", ID: id, Thread: id})
		mustInference(t, e)
		if len(reply.Choices) != 2 || reply.Choices[1].State != state || reply.Choices[1].Label != label {
			t.Fatal("routed project transcript mismatch")
		}
	}
	mustInference(t, backup.Keys.Unlock(""))
	check("finished")
	transcript()
	backup.Keys.Lock()
	mustInference(t, relay.Keys.Unlock(""))
	check("finished")
	transcript()
	// The nonvoting replica still has an old admission. It must not start a
	// second generation before the executor's periodic delivery runs.
	behind, err := observer.p.db.InferenceRecord(ctx, job)
	mustInference(t, err)
	if behind.State != "queued" || observer.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("stale replica dispatched after completion", behind.State, provider.calls.Load())
	}
	if !executor.p.deliverPendingResults(ctx) || executor.p.deliverPendingResults(ctx) {
		t.Fatal("expected exactly one pending delivery")
	}
	for i, w := range nodes {
		record, e := w.p.db.InferenceRecord(ctx, job)
		mustInference(t, e)
		if record.State != "finished" || record.Claim != running.Claim || record.Output == nil || record.Output.Text != wantText || record.Output.Finish != finish {
			t.Fatal("receipt", i, record.State, record.Claim == running.Claim, record.Output != nil, provider.calls.Load())
		}
		if w.p.dispatchNext(ctx) {
			t.Fatal("duplicate dispatch", i, provider.calls.Load())
		}
	}
	session, err = n.Chat(ctx, work[0].Project, id)
	mustInference(t, err)
	verifyTraffic(running.Claim, stop)
	if len(session.Turns) != 1 || session.Turns[0].Reply != wantText || session.Turns[0].Stopped != wantStop || provider.calls.Load() != 1 {
		t.Fatal("unexpected transcript or provider count", provider.calls.Load())
	}
}

// A client-owned job needs every admitted worker, including the third member.
// No relay may cast the missing vote or acknowledge a disconnected stop.
func exerciseClientVotes(t *testing.T, nodes []inferenceFixture, roster domain.InferenceRoster, provider *priorityProvider, relay, backup *Runtime, id string, ref domain.ModelRef) {
	ctx := t.Context()
	requester := nodes[0].c.Access
	executor := nodes[1]
	packet := domain.ChatRequest{
		ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: ref,
		MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}},
	}
	job := domain.InferenceJob{Revision: roster.Revision(), Owner: requester.Device, User: requester.User, Pool: "Chat Pool", Packet: packet}
	submit := domain.InferenceCommand{Operation: "submit", Job: job}
	for _, w := range nodes[:2] {
		_, err := w.c.Inference(ctx, submit)
		mustInference(t, err)
	}
	relay.Keys.Lock()
	_, err := nodes[2].c.Inference(ctx, submit)
	if err == nil {
		t.Fatal("executor-only relay admitted the missing voter")
	}
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	dispatched := executor.p.dispatchNext(probe)
	probeErr := probe.Err()
	cancel()
	if dispatched || probeErr != nil || provider.calls.Load() != 0 {
		t.Fatal("provider started before third admission")
	}
	query := domain.InferenceCommand{Operation: "job-state", ID: id}
	pending, err := executor.c.Inference(ctx, query)
	mustInference(t, err)
	if pending.State != "queued" || len(pending.Status.Awaiting) != 1 || pending.Status.Awaiting[0] != nodes[2].peer.ID {
		t.Fatal("missing admission not shown as an outstanding confirmation", pending.State, len(pending.Status.Awaiting))
	}
	mustInference(t, relay.Keys.Unlock(""))
	for _, w := range nodes {
		_, err = w.c.Inference(ctx, submit)
		mustInference(t, err)
	}
	done := make(chan bool, 1)
	defer provider.release()
	go func() {
		done <- executor.p.dispatchNext(ctx)
	}()
	select {
	case <-provider.entered:
	case <-done:
		t.Fatal("dispatch ended before provider entry")
	case <-time.After(10 * time.Second):
		t.Fatal("missing provider start after final admission")
	}
	running, err := executor.p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	live, err := executor.c.Inference(ctx, query)
	mustInference(t, err)
	if live.State != "dispatching" || len(live.Status.Awaiting) != 0 {
		t.Fatal("confirmation remained after dispatch")
	}
	for _, w := range nodes {
		record, e := w.p.db.InferenceRecord(ctx, id)
		mustInference(t, e)
		if record.Claim != running.Claim || record.Job.Owner != requester.Device || record.Claim.Revision != roster.Revision() {
			t.Fatal("client voter lost the claim")
		}
	}
	relay.Keys.Lock()
	backup.Keys.Lock()
	verifyMeshCancellation(t, executor.c, executor, relay, backup, job, done, provider)
	for _, w := range nodes {
		result, e := w.c.Inference(ctx, domain.InferenceCommand{Operation: "task", ID: id})
		mustInference(t, e)
		if result.State != "finished" || result.Task == nil || result.Task.Claim != running.Claim || result.Task.Output == nil || result.Task.Output.Finish != "cancelled" {
			t.Fatal("inconsistent cancellation receipt")
		}
	}
}

// Simulate an executor recovering a queued copy before the session home has
// the packet. An explicit missing response is different from a grant.
func TestMissingOwnerConfirmation(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	home := workerFixture(t, actor.person, actor.device, provider.port)
	executor := workerFixture(t, actor.person, actor.device, provider.port)
	roster := domain.InferenceRoster{Cluster: home.c.Access.Cluster, Peers: []domain.InferencePeer{home.peer, executor.peer}}
	for _, node := range []inferenceFixture{home, executor} {
		mustInference(t, node.p.install(ctx, roster))
	}
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	packet := domain.ChatRequest{
		ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id,
		Model:    domain.ModelRef{Name: "fixture", Digest: "chosen", Provider: "ollama"},
		Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}, MaxOutputTokens: 128,
	}
	job := domain.InferenceJob{Revision: roster.Revision(), Owner: home.peer.ID, User: home.c.Access.User, Pool: "Chat Pool", Packet: packet}
	mustInference(t, executor.p.admit(ctx, job))
	if executor.p.dispatchNext(ctx) || provider.calls.Load() != 0 {
		t.Fatal("missing owner granted a start")
	}
	query := domain.InferenceCommand{Operation: "job-state", ID: id}
	status, err := executor.c.Inference(ctx, query)
	mustInference(t, err)
	if status.State != "queued" || len(status.Status.Awaiting) != 1 || status.Status.Awaiting[0] != home.peer.ID {
		t.Fatal("missing owner confirmation was invisible")
	}
	mustInference(t, home.p.admit(ctx, job))
	if !executor.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("owner confirmation did not allow exactly one start")
	}
	status, err = executor.c.Inference(ctx, query)
	mustInference(t, err)
	if status.State != "finished" || len(status.Status.Awaiting) != 0 {
		t.Fatal("finished task still waiting")
	}
}

// Interrupt the third worker before Stop reaches the session home. The home
// must keep the cancellation until the same peer returns at a new address.
func stopRoutedTurn(t *testing.T, nodes []inferenceFixture, roster domain.InferenceRoster, job domain.InferenceJob, relay, backup *Runtime, done <-chan bool) {
	t.Helper()
	ctx := t.Context()
	home, observer := nodes[0], nodes[2]
	a := job.Packet.ChatAddress
	stop := func() error {
		if a.Project == "global/"+job.User {
			g := domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Thinking: "false"}
			_, err := home.c.Inference(ctx, domain.InferenceCommand{Operation: "global-control", Global: g})
			return err
		}
		_, err := home.c.Workspace(ctx, domain.WorkspaceRequest{ProjectID: a.Project, Path: ".", Action: "agent-control", Thread: a.Session, Base: a.Turn, Thinking: "false"})
		return err
	}
	if stop() == nil {
		t.Fatal("accepted Stop without a bridge")
	}
	work, err := home.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 1 || work[0].ChatAddress != a {
		t.Fatal("missing pending turn")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	t.Cleanup(func() {
		_ = l.Close()
	})
	observer.stop()
	mustInference(t, backup.Keys.Unlock(""))
	mustInference(t, stop())
	mustInference(t, stop())
	n := home.p.runtime
	n.reconcileChatWork(ctx, work[0])
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("executor failed to return cancellation")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("remote provider still running")
	}
	pending, err := home.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(pending) != 1 || pending[0].ChatAddress != a {
		t.Fatal("lost cancellation before the last acknowledgement")
	}
	for i, w := range nodes {
		got, e := w.p.db.GenerationCancelled(ctx, job)
		mustInference(t, e)
		if got != (i != 2) {
			t.Fatal("wrong cancellation before recovery", i)
		}
	}
	backup.Keys.Lock()
	mustInference(t, relay.Keys.Unlock(""))
	mustInference(t, stop())
	p := observer.p
	server := httpapi.ServeWorkerListener(l, p.runtime.config.ArtifactsDir, p.db, p.keys, httpapi.WorkerSurface{Inference: p, Inventory: p.inventory, Workspace: p.runtime.serveWorkspace, Metrics: &p.runtime.observations})
	t.Cleanup(func() {
		_ = server.Close()
	})
	roster.Peers = slices.Clone(roster.Peers)
	for i, peer := range roster.Peers {
		if peer.ID == p.self {
			roster.Peers[i].Address = l.Addr().String()
		}
	}
	if roster.Revision() != job.Revision {
		t.Fatal("address change altered membership")
	}
	for _, node := range nodes {
		mustInference(t, node.p.install(ctx, roster))
	}
	n.reconcileChatWork(ctx, pending[0])
	left, err := home.p.db.ChatWork(ctx)
	mustInference(t, err)
	got, err := p.db.GenerationCancelled(ctx, job)
	mustInference(t, err)
	if len(left) != 0 || !got {
		t.Fatal("pending cancellation did not drain")
	}
	_, err = n.DeliverChatOutput(ctx, a, job.Packet.Job, domain.ChatOutput{Finish: "stop", Text: "late"})
	if err == nil {
		t.Fatal("late answer accepted for stopped turn")
	}
}
