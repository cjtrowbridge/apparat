// Fault-injects unreachable peers and a process loss after the provider-start receipt.
// Verifies recovery and large global transcripts against the same independent TLS workers.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func checkInferenceRecovery(t *testing.T, nodes []inferenceFixture, r domain.InferenceRoster, j domain.InferenceJob) {
	t.Helper()
	a, b := nodes[0], nodes[1]
	ctx := t.Context()
	job, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	j.Packet.Job = job
	for _, w := range nodes {
		_, err = w.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: j})
		mustInference(t, err)
	}
	unreachable, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	address := unreachable.Addr().String()
	mustInference(t, unreachable.Close())
	partition := domain.InferenceRoster{Cluster: r.Cluster, Peers: slices.Clone(r.Peers)}
	partition.Peers[1].Address = address
	mustInference(t, a.p.install(ctx, partition))
	if a.p.dispatchNext(ctx) {
		t.Fatal("dispatched during partition")
	}
	status, err := a.c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
	mustInference(t, err)
	if status.Status.Peers[b.peer.ID].Received || status.Status.Timing.Incomplete == 0 || status.Status.BlockedSince == 0 {
		t.Fatal("missing partition telemetry")
	}
	mustInference(t, a.p.install(ctx, r))
	attempt, err := domain.NewID(time.Now().Add(time.Second), nil)
	mustInference(t, err)
	c := domain.InferenceClaim{Job: job, Revision: j.Revision, Digest: domain.InferenceDigest(j), Executor: a.peer.ID, Attempt: attempt}
	for _, op := range []string{"confirm", "own"} {
		ans := a.p.fanout(ctx, r, domain.InferenceCommand{Operation: op, Claim: c})
		if len(ans) != 2 {
			t.Fatal("handoff failed")
		}
	}
	mustInference(t, a.p.db.StartInference(ctx, c, j.Packet.Model))
	reopened, err := newInferencePool(ctx, a.p.db, a.p.keys, a.p.inventory)
	mustInference(t, err)
	if !reopened.deliverPendingResults(ctx) {
		t.Fatal("did not publish interrupted dispatch")
	}
	for _, w := range nodes {
		v, e := w.c.Inference(ctx, domain.InferenceCommand{Operation: "result", ID: job})
		mustInference(t, e)
		if v.Output == nil || v.Output.Finish != "indeterminate" || v.Output.Interruption != domain.ModelRestart {
			t.Fatal("wrong crash outcome", v)
		}
	}
}
func checkGlobalChunks(t *testing.T, writer, peer inferenceFixture, user, id string) {
	t.Helper()
	ctx := t.Context()
	for _, level := range []domain.ThinkingLevel{`"high"`, ""} {
		_, err := writer.c.Inference(ctx, domain.InferenceCommand{Operation: "global-thinking", Global: domain.GlobalRequest{Session: id, ThinkingOverride: level}})
		mustInference(t, err)
		writer.p.publishGlobals(ctx)
		view, err := peer.c.Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: domain.GlobalRequest{Session: id}})
		mustInference(t, err)
		if view.Artifact == nil || view.Artifact.Session.ThinkingOverride != level {
			t.Fatal("replica lost session override change")
		}
	}
	a, err := writer.p.db.GlobalArtifact(ctx, user, id)
	mustInference(t, err)
	for range 40 {
		turn, e := domain.NewID(time.Now(), nil)
		mustInference(t, e)
		_, e = a.Session.Apply(turn, strings.Repeat("large fixture ", 2200), false)
		mustInference(t, e)
		_, e = a.Session.Apply(turn, "OK", true)
		mustInference(t, e)
	}
	a.Version++
	mustInference(t, writer.p.db.PutGlobalArtifact(ctx, a, true))
	writer.p.publishGlobals(ctx)
	v, err := peer.c.Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: domain.GlobalRequest{Session: id}})
	mustInference(t, err)
	if v.Artifact == nil || domain.InferenceDigest(v.Artifact.Session) != domain.InferenceDigest(a.Session) {
		t.Fatal("incomplete long global transcript")
	}
}

func checkPersonalResume(t *testing.T, writer, replica inferenceFixture, user *identity.Personal, id string, model domain.ModelRef) {
	t.Helper()
	ctx := t.Context()
	key := identity.NewSession(t.TempDir())
	mustInference(t, key.Install(nil, "", "plain", "", "", true))
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "phone.db"))
	mustInference(t, err)
	defer func() {
		_ = db.Close()
	}()
	mustInference(t, db.Migrate(ctx))
	mustInference(t, db.SaveWorkerAccess(ctx, "replica", replica.peer.Address, replica.peer.ID, replica.c.Access))
	gui := &Runtime{database: db, Keys: key, Personal: user, state: "ready"}
	view, err := gui.PlanningView(ctx, user.Fingerprint(), id)
	mustInference(t, err)
	if view.Session == nil || view.Session.Turns[0].Reply != "OK" || !view.Acknowledged {
		t.Fatal("second device missed global reply")
	}
	turn, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	q := domain.GlobalRequest{Session: id, Turn: turn, Title: view.Session.Description, Input: "list projects", Model: model}
	mustInference(t, gui.SavePlanning(ctx, user.Fingerprint(), "global-post", q))
	saved, err := gui.SavedPlanningView(ctx, user.Fingerprint(), id, true)
	mustInference(t, err)
	if len(saved.Headers) == 0 || saved.Session == nil || saved.Session.Turns[0].Reply != "OK" || saved.Session.Pending() != turn {
		t.Fatal("local snapshot lost saved history, transcript or queued turn")
	}
	_, err = gui.SavedPlanningView(ctx, "another-user", id, true)
	if err == nil {
		t.Fatal("returned another identity’s snapshot")
	}
	entries, err := db.PlanningEntries(ctx, user.Fingerprint())
	mustInference(t, err)
	roster, clients, _ := gui.planningClients(ctx, user.Fingerprint())
	gui.syncPlanning(ctx, user.Fingerprint(), entries, roster, clients)
	replica.p.applyReceipts(ctx)
	writer.p.applyReceipts(ctx)
	gui.syncPlanning(ctx, user.Fingerprint(), entries, roster, clients)
	delayed := entries
	entries, err = db.PlanningEntries(ctx, user.Fingerprint())
	mustInference(t, err)
	if len(entries) != 0 {
		t.Fatal("could not continue session through its enrolled writer")
	}
	writer.p.publishGlobals(ctx)
	view, err = gui.PlanningView(ctx, user.Fingerprint(), id)
	mustInference(t, err)
	last := view.Session.Turns[len(view.Session.Turns)-1]
	if last.ID != turn || !strings.Contains(last.Reply, "Acceptance project") || len(last.Steps) != 0 {
		t.Fatal("deterministic resumed turn failed")
	}
	// Another observer can still be polling the old accepted turn after
	// the first observer removed it and the user queued a new message.
	if len(delayed) != 1 {
		t.Fatal("unexpected resume queue")
	}
	delayed[0].Received = true
	q.Turn, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	mustInference(t, gui.SavePlanning(ctx, user.Fingerprint(), "global-post", q))
	gui.syncPlanning(ctx, user.Fingerprint(), delayed, roster, clients)
	entries, err = db.PlanningEntries(ctx, user.Fingerprint())
	mustInference(t, err)
	if len(entries) != 1 || entries[0].Received || entries[0].Request.Turn != q.Turn {
		t.Fatal("old replica receipt acknowledged a newer message")
	}
}

// Reconstruct the boundary where one voter may already have sealed ownership
// but the executor has not. A missing third voter must still prevent dispatch.
func TestClientClaimRestart(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	a := workerFixture(t, actor.person, actor.device, provider.port)
	b := workerFixture(t, actor.person, actor.device, provider.port)
	c := workerFixture(t, actor.person, actor.device, provider.port)
	nodes := []inferenceFixture{a, b, c}
	r := domain.InferenceRoster{Cluster: a.c.Access.Cluster, Peers: []domain.InferencePeer{a.peer, b.peer, c.peer}}
	for _, node := range nodes {
		mustInference(t, node.p.install(ctx, r))
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	partition := domain.InferenceRoster{Cluster: r.Cluster, Peers: slices.Clone(r.Peers)}
	partition.Peers[2].Address = l.Addr().String()
	mustInference(t, l.Close())
	for _, state := range []string{"reserved", "owned", "missing-packet", "conflicting"} {
		t.Run(state, func(t *testing.T) {
			before := provider.calls.Load()
			id, e := domain.NewID(time.Now(), nil)
			mustInference(t, e)
			model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
			packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
			job := domain.InferenceJob{Revision: r.Revision(), Owner: a.c.Access.Device, User: a.c.Access.User, Pool: "Chat Pool", Packet: packet}
			present := r
			if state == "missing-packet" {
				present.Peers = r.Peers[:2]
			}
			for _, node := range nodes[:len(present.Peers)] {
				_, e = node.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
				mustInference(t, e)
			}
			claim := domain.InferenceClaim{Job: id, Revision: r.Revision(), Digest: domain.InferenceDigest(job), Executor: a.peer.ID, Attempt: id}
			replies := a.p.fanout(ctx, present, domain.InferenceCommand{Operation: "confirm", Claim: claim})
			if !allReplies(present, replies, claim, "reserved") {
				t.Fatal("initial reservation failed")
			}
			if state == "owned" || state == "missing-packet" {
				one := domain.InferenceRoster{Cluster: r.Cluster, Peers: []domain.InferencePeer{b.peer}}
				replies = a.p.fanout(ctx, one, domain.InferenceCommand{Operation: "own", Claim: claim})
				if !allReplies(one, replies, claim, "owned") {
					t.Fatal("remote grant missing")
				}
			}
			if state == "conflicting" {
				one := domain.InferenceRoster{Cluster: r.Cluster, Peers: []domain.InferencePeer{c.peer}}
				a.p.fanout(ctx, one, domain.InferenceCommand{Operation: "withdraw", Claim: claim})
				different := claim
				different.Attempt, e = domain.NewID(time.Now().Add(time.Second), nil)
				mustInference(t, e)
				replies = a.p.fanout(ctx, one, domain.InferenceCommand{Operation: "confirm", Claim: different})
				if !allReplies(one, replies, different, "reserved") {
					t.Fatal("conflicting reservation not established")
				}
			}
			restarted, e := newInferencePool(ctx, a.p.db, a.p.keys, a.p.inventory)
			mustInference(t, e)
			offline := partition
			offline.Peers = slices.Clone(partition.Peers)
			offline.Peers[1].Address = offline.Peers[2].Address
			mustInference(t, restarted.install(ctx, offline))
			if restarted.dispatchNext(ctx) || provider.calls.Load() != before {
				t.Fatal("started without either validator")
			}
			query := domain.InferenceCommand{Operation: "job-state", ID: id}
			status, e := restarted.InferenceUser(ctx, a.c.Access, query)
			mustInference(t, e)
			want := []string{b.peer.ID, c.peer.ID}
			slices.Sort(want)
			if !slices.Equal(status.Status.Awaiting, want) {
				t.Fatal("missing both outstanding confirmations")
			}
			checkValidatorChecklist(t, a, id, want)
			mustInference(t, restarted.install(ctx, partition))
			if restarted.dispatchNext(ctx) || provider.calls.Load() != before {
				t.Fatal("started without third voter")
			}
			status, e = restarted.InferenceUser(ctx, a.c.Access, query)
			mustInference(t, e)
			if !slices.Equal(status.Status.Awaiting, []string{c.peer.ID}) {
				t.Fatal("missing remaining confirmation")
			}
			mustInference(t, restarted.install(ctx, r))
			for range 3 {
				if restarted.dispatchNext(ctx) {
					break
				}
			}
			if state == "conflicting" {
				if provider.calls.Load() != before {
					t.Fatal("conflicting reservations started provider")
				}
				return
			}
			if provider.calls.Load() != before+1 {
				t.Fatal("reconnected executor failed to dispatch exactly once")
			}
			for _, node := range nodes {
				row, readErr := node.p.db.InferenceRecord(ctx, id)
				mustInference(t, readErr)
				if row.State != "finished" || row.Claim != claim || row.Output == nil || row.Output.Text != "OK" {
					t.Fatal("changed attempt or missing terminal receipt")
				}
			}
			if restarted.dispatchNext(ctx) || b.p.dispatchNext(ctx) || c.p.dispatchNext(ctx) || provider.calls.Load() != before+1 {
				t.Fatal("replayed completed provider call")
			}
		})
		if t.Failed() {
			return
		}
	}
}

func checkValidatorChecklist(t *testing.T, a inferenceFixture, id string, waiting []string) {
	t.Helper()
	turn := domain.ChatTurn{ID: id, Steps: []domain.ChatStep{{Job: id}}}
	view := domain.PlanningView{Session: &domain.ChatSession{ChatHeader: domain.ChatHeader{ID: id}, Turns: []domain.ChatTurn{turn}}, Progress: domain.PlanningProgress{Job: id, Phase: domain.PlanningQueued}}
	names := map[string]string{waiting[0]: "First", waiting[1]: "Second"}
	missing := map[string]bool{waiting[0]: true, waiting[1]: true}
	for _, state := range []string{"active", "done"} {
		err := a.p.runtime.planningChecks(t.Context(), a.c.Access.User, &view, names, nil, missing, "")
		mustInference(t, err)
		count := 0
		for _, check := range view.Checks {
			if check.Task == "claim" && check.Job == id && check.State == state && names[check.Host] != "" {
				count++
			}
		}
		if count != 2 {
			t.Fatal("incorrect confirmation checklist", state, count)
		}
		view.Progress.Phase = domain.PlanningClaimed
	}
}

// Keep the original endpoint alive. Only a new subscription to the saved
// replacement can receive its distinct initial slot observation.
func TestModelWatchMigration(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	local := workerFixture(t, actor.person, actor.device, provider.port)
	remote := workerFixture(t, actor.person, actor.device, provider.port)
	n := Runtime{database: local.p.db, Personal: actor.person, Keys: actor.device}
	err := n.database.SaveWorkerAccess(ctx, "moving", remote.peer.Address, remote.peer.ID, remote.c.Access)
	mustInference(t, err)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	newPool, err := newInferencePool(ctx, remote.p.db, remote.p.keys, remote.p.inventory)
	mustInference(t, err)
	newPool.observer.slot(true)
	server := httpapi.ServeWorkerListener(l, remote.p.runtime.config.ArtifactsDir, remote.p.db, remote.p.keys, httpapi.WorkerSurface{Inference: newPool})
	defer func() {
		mustInference(t, server.Close())
	}()
	n.discoveryWorkers.Go(func() {
		n.watchModelWorkers(ctx)
	})
	defer func() {
		cancel()
		n.discoveryWorkers.Wait()
	}()
	key := actor.person.Fingerprint() + "/" + remote.peer.ID
	wait := func(busy bool, limit time.Duration) {
		t.Helper()
		deadline := time.Now().Add(limit)
		for time.Now().Before(deadline) {
			value, ok := n.peerInference.Load(key)
			if ok && value.(domain.InferenceStatus).Busy == busy {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("missing authenticated status at saved address, expected busy", busy)
	}
	wait(false, 4*time.Second)
	row := domain.ClusterDevice{Host: "moving", Fingerprint: remote.peer.ID, Address: remote.peer.Address, Cluster: remote.c.Access.Cluster}
	verified, err := httpapi.OpenWorker(ctx, l.Addr().String(), row.Fingerprint, actor.person, actor.device)
	mustInference(t, err)
	err = n.database.MoveWorkerAddress(ctx, row, verified.Access, l.Addr().String())
	mustInference(t, err)
	wait(true, 13*time.Second)
	newPool.observer.slot(false)
	wait(false, 3*time.Second)
}

// Stop between the durable local ownership grant and the first provider call.
func sealLocalGrant(t *testing.T, owner inferenceFixture, roster domain.InferenceRoster, job domain.InferenceJob) domain.InferenceClaim {
	t.Helper()
	id := job.Packet.Job
	c := domain.InferenceClaim{Job: id, Revision: roster.Revision(), Digest: domain.InferenceDigest(job), Executor: owner.peer.ID, Attempt: id}
	voters := claimVoters(roster, job.Owner, owner.peer.ID)
	for _, step := range []struct{ op, state string }{{"confirm", "reserved"}, {"own", "owned"}} {
		replies := owner.p.fanout(t.Context(), voters, domain.InferenceCommand{Operation: step.op, Claim: c})
		if !allReplies(voters, replies, c, step.state) {
			t.Fatal("missing local grant", step.op)
		}
	}
	return c
}

func checkRestoredGrant(t *testing.T, p *inferencePool, claim domain.InferenceClaim) {
	t.Helper()
	row, err := p.db.InferenceRecord(t.Context(), claim.Job)
	mustInference(t, err)
	if row.Claim != claim || row.Output == nil || row.Output.Text != "OK" {
		t.Fatal("restored owner lost the sealed grant or result", row.State)
	}
}
