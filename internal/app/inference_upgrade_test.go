// Exercises a pre-upgrade GUI outbox against an automatically discovered singleton.
// Verifies immediate queue visibility, retry identity and maintenance handback.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAutomaticWorkerAndStrandedTurn(t *testing.T) {
	ctx := t.Context()
	entered := make(chan struct{}, 2)
	firstChunk := make(chan struct{})
	finish := make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprint(w, `{"version":"local"}`)
		case "/api/tags":
			_, _ = fmt.Fprint(w, `{"models":[{"name":"fixture","digest":"test"}]}`)
		case "/api/ps":
			_, _ = fmt.Fprint(w, `{"models":[]}`)
		case "/api/show":
			_, _ = fmt.Fprint(w, `{"capabilities":["completion"]}`)
		case "/api/chat":
			entered <- struct{}{}
			select {
			case <-firstChunk:
			case <-time.After(6 * time.Second):
				return
			}
			_, _ = fmt.Fprintln(w, `{"message":{"role":"assistant","content":"one "},"done":false}`)
			w.(http.Flusher).Flush()
			select {
			case <-finish:
			case <-time.After(6 * time.Second):
				return
			}
			_, _ = fmt.Fprint(w, `{"message":{"role":"assistant","content":"reply"},"done_reason":"stop","done":true,"eval_count":2,"eval_duration":100000000}`)
		}
	}))
	defer provider.Close()
	port := provider.Listener.Addr().(*net.TCPAddr).Port
	owner := identity.NewPersonal(t.TempDir())
	mustInference(t, owner.Create("owner", []byte("test-password")))
	device := identity.NewSession(t.TempDir())
	mustInference(t, device.Install(nil, "", "plain", "", "", true))
	node := workerFixture(t, owner, device, port)
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "client.db"))
	mustInference(t, err)
	defer func() {
		_ = db.Close()
	}()
	mustInference(t, db.Migrate(ctx))
	mustInference(t, db.SaveWorkerAccess(ctx, "worker", node.peer.Address, node.peer.ID, node.c.Access))
	gui := &Runtime{database: db, Keys: device, Personal: owner, state: "ready"}
	user := owner.Fingerprint()
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	g := domain.GlobalRequest{Session: id, Turn: id, Title: "Earlier chat", Input: "Resume the original turn", Model: domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "test"}}
	mustInference(t, gui.SavePlanning(ctx, user, "global-post", g))
	entries, err := db.PlanningEntries(ctx, user)
	mustInference(t, err)
	r, clients, _ := gui.planningClients(ctx, user)
	if len(r.Peers) != 1 {
		t.Fatal("ordinary registration did not initialize singleton")
	}
	for range 2 {
		gui.syncPlanning(ctx, user, entries, r, clients)
	}
	page, err := node.c.Inference(ctx, domain.InferenceCommand{Operation: "tasks", Pool: "Chat Pool"})
	mustInference(t, err)
	if len(page.Tasks) != 1 || page.Tasks[0].ID != id || page.Tasks[0].State != "queued" {
		t.Fatal("lost or duplicated durable receipt")
	}
	receipt, err := gui.PlanningView(ctx, user, id)
	mustInference(t, err)
	if !receipt.Acknowledged || receipt.Progress.Phase != domain.PlanningAwaitQueue {
		t.Fatal("intake receipt must precede pool admission", receipt.Progress)
	}
	node.p.applyReceipts(ctx)
	work, err := node.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 1 {
		t.Fatal("expected one owner turn")
	}
	node.p.runtime.reconcileChatWork(ctx, work[0])
	gui.syncPersonalPlanning(ctx)
	entries, err = db.PlanningEntries(ctx, user)
	mustInference(t, err)
	if len(entries) != 0 {
		t.Fatal("worker did not acknowledge the pending turn")
	}
	session, err := node.p.runtime.Chat(ctx, work[0].Project, id)
	mustInference(t, err)
	job := session.Turns[0].PendingJob()
	queued, err := gui.PlanningView(ctx, user, id)
	mustInference(t, err)
	if queued.Progress.Job != job || queued.Progress.Phase != domain.PlanningQueued {
		t.Fatal("missing confirmed admission", queued.Progress)
	}
	dispatched := make(chan bool, 1)
	go func() {
		dispatched <- node.p.dispatchNext(ctx)
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("provider not started")
	}
	active, err := gui.PlanningView(ctx, user, id)
	mustInference(t, err)
	if active.Progress.Worker == "" || active.Progress.Phase != domain.PlanningDispatching {
		t.Fatal("missing confirmed executor", active.Progress)
	}
	checkLivePreview(t, gui, user, job, firstChunk, finish)
	if !<-dispatched {
		t.Fatal("singleton did not dispatch")
	}
	node.p.runtime.reconcileChatWork(ctx, work[0])
	gui.syncPersonalPlanning(ctx)
	cached, err := db.GlobalArtifact(ctx, user, id)
	mustInference(t, err)
	if cached.Session.Turns[0].Reply != "one reply" {
		t.Fatal("reply missing from originating device with chat closed")
	}
	measurements := cached.Session.Turns[0].Measurements()
	if len(measurements) != 1 || measurements[0].Metrics["eval_count"] != 2 {
		t.Fatal("provider measurements missing from originating device")
	}
	view, err := gui.PlanningView(ctx, user, id)
	mustInference(t, err)
	if view.Session == nil || len(view.Session.Turns) != 1 || view.Session.Turns[0].Reply != "one reply" || !view.Acknowledged {
		t.Fatal("missing original turn result")
	}
	peer := workerFixture(t, owner, device, port)
	mustInference(t, db.SaveWorkerAccess(ctx, "second", peer.peer.Address, peer.peer.ID, peer.c.Access))
	r, _, _ = gui.planningClients(ctx, user)
	if len(r.Peers) != 2 {
		t.Fatal("joining worker did not participate automatically")
	}
	if !peer.p.runtime.PrepareInferenceUpdate(ctx) {
		t.Fatal("could not withdraw idle worker")
	}
	checkMaintenanceDispatch(t, ctx, node, peer, r, g)
}

func checkMaintenanceDispatch(t *testing.T, ctx context.Context, node, peer inferenceFixture, r domain.InferenceRoster, g domain.GlobalRequest) {
	t.Helper()
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	j := domain.InferenceJob{Revision: r.Revision(), Owner: node.c.Access.Device, User: node.c.Access.User, Pool: "Chat Pool", Packet: domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: g.Session, Turn: g.Turn}, Job: id, Model: g.Model, MaxOutputTokens: 128}}
	_, err = node.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: j})
	mustInference(t, err)
	if peer.p.dispatchNext(ctx) || !node.p.dispatchNext(ctx) {
		t.Fatal("remaining worker did not serve during update")
	}
	peer.p.runtime.CancelInferenceUpdate(ctx)
	if len(peer.p.votingRoster().Peers) != 2 {
		t.Fatal("worker did not rejoin")
	}
	record, err := peer.p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	if record.State != "finished" || peer.p.dispatchNext(ctx) {
		t.Fatal("missing completion fence after rejoin")
	}
}

func checkLivePreview(t *testing.T, gui *Runtime, user, job string, generate, finish chan struct{}) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	watch, leave := context.WithCancel(ctx)
	defer leave()
	frames := make(chan domain.PreviewFrame, 8)
	done := make(chan error, 1)
	start := func(watch context.Context) {
		go func() {
			done <- gui.WatchChatPreview(watch, user, job, func(f domain.PreviewFrame) {
				frames <- f
			})
		}()
	}
	next := func() domain.PreviewFrame {
		select {
		case f := <-frames:
			return f
		case e := <-done:
			t.Fatalf("preview ended early: %v", e)
		case <-ctx.Done():
			t.Fatal("preview timed out")
		}
		return domain.PreviewFrame{}
	}
	start(watch)
	f := next()
	if f.Stage != "Working on your prompt" || f.Text != "" {
		t.Fatal("incorrect initial stage", f.Stage)
	}
	close(generate)
	f = next()
	if f.Stage != "Generating reply" || f.Text != "one " {
		t.Fatal("missing partial output")
	}
	leave()
	<-done
	start(ctx)
	f = next()
	if f.Text != "one " {
		t.Fatal("late subscriber missing prefix")
	}
	close(finish)
	err := <-done
	mustInference(t, err)
}

// A snapshot taken during withdrawal is already fenced. Reconciliation has
// to finish before voting, including after an interrupted return.
func TestWithdrawnSnapshotRecovery(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	survivor := workerFixture(t, actor.person, actor.device, provider.port)
	away := workerFixture(t, actor.person, actor.device, provider.port)
	roster := domain.InferenceRoster{Cluster: survivor.c.Access.Cluster, Peers: []domain.InferencePeer{survivor.peer, away.peer}}
	for _, n := range []inferenceFixture{survivor, away} {
		mustInference(t, n.p.install(ctx, roster))
	}
	if !away.p.runtime.PrepareInferenceUpdate(ctx) {
		t.Fatal("withdrawal failed")
	}
	backup := filepath.Join(t.TempDir(), "away.db")
	away.stop()
	mustInference(t, away.p.db.Backup(ctx, backup))
	mustInference(t, away.p.db.Close())
	away.p.keys.Lock()
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	job := domain.InferenceJob{Revision: roster.Revision(), Owner: survivor.c.Access.Device, User: actor.person.Fingerprint(), Pool: "Chat Pool", Packet: packet}
	_, err = survivor.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
	mustInference(t, err)
	if !survivor.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("survivor did not execute once")
	}
	result, err := survivor.p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	if result.State != "finished" || result.Output == nil || result.Output.Text != "OK" {
		t.Fatal("missing result")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = l.Close()
	}()
	survivor.stop()
	restore := func() receiptStore {
		store := away.store
		store.Database = filepath.Join(t.TempDir(), "restored.db")
		mustInference(t, persistence.RestoreBackup(ctx, backup, store.Database))
		return store
	}
	store := restore()
	p := store.reopen(t)
	fenced := func(node *inferencePool) {
		t.Helper()
		if len(node.votingRoster().Peers) != 0 || node.dispatchNext(ctx) || provider.calls.Load() != 1 {
			t.Fatal("unreconciled voter became active")
		}
	}
	fenced(p)
	p.recoverMaintenance(ctx)
	fenced(p)
	mustInference(t, p.db.Close())
	p.keys.Lock()
	p = store.reopen(t)
	fenced(p)
	active := survivor.p
	server := httpapi.ServeWorkerListener(l, active.runtime.config.ArtifactsDir, active.db, active.keys, httpapi.WorkerSurface{Inference: active, Inventory: active.inventory})
	defer func() {
		_ = server.Close()
	}()
	moved := domain.InferenceRoster{Cluster: roster.Cluster, Peers: []domain.InferencePeer{{ID: survivor.peer.ID, Address: l.Addr().String()}, away.peer}}
	mustInference(t, active.install(ctx, moved))
	mustInference(t, p.install(ctx, moved))
	p.recoverMaintenance(ctx)
	check := func(node *inferencePool) {
		t.Helper()
		row, e := node.db.InferenceRecord(ctx, id)
		mustInference(t, e)
		if node.votingRoster().Revision() != job.Revision || row.State != "finished" || row.Claim != result.Claim || row.Output == nil || row.Output.Text != "OK" || node.dispatchNext(ctx) || provider.calls.Load() != 1 {
			t.Fatal("receipt or roster changed on rejoin")
		}
		mustInference(t, node.db.Integrity(ctx))
	}
	check(active)
	check(p)
	mustInference(t, p.db.Close())
	p.keys.Lock()
	p = store.reopen(t)
	check(p)
	mustInference(t, p.db.Close())
	p.keys.Lock()
	stale := restore().reopen(t)
	mustInference(t, stale.install(ctx, moved))
	stale.recoverMaintenance(ctx)
	fenced(stale)
	check(active)
}

// A page from a different snapshot cannot complete a partial read.
func TestRecoveryPageIdentity(t *testing.T) {
	ctx := t.Context()
	const id = "01M7QZQGAVAVCRGVB7ET1A5QGV"
	started, err := domain.ChatTime(id)
	mustInference(t, err)
	history, err := json.Marshal(domain.ChatSession{ChatHeader: domain.ChatHeader{ID: id, Scope: domain.GlobalChat, Version: 1, Started: started, Description: "sample"}, Turns: []domain.ChatTurn{{Input: strings.Repeat("x", domain.GlobalChunkBytes)}}})
	mustInference(t, err)
	record, err := json.Marshal(domain.InferenceRecord{Job: domain.InferenceJob{Packet: domain.ChatRequest{Job: id, System: strings.Repeat("x", domain.GlobalChunkBytes)}}})
	mustInference(t, err)
	for _, op := range []string{"global-chunk", "maintenance-ledger", "rejoin-ledger"} {
		for _, fault := range []string{"", "length", "offset", "identity", "missing", "short", "revision"} {
			global := op == "global-chunk"
			if !global && fault == "revision" {
				continue
			}
			t.Run(op+"/"+fault, func(t *testing.T) {
				data := record
				if global {
					data = history
				}
				calls := 0
				fetch := func(_ context.Context, q domain.InferenceCommand) (domain.InferenceReply, error) {
					calls++
					offset := q.Chunk.Offset
					if calls > 2 || q.Operation != op || offset != (calls-1)*domain.GlobalChunkBytes {
						t.Fatal("unexpected chunk request")
					}
					part := &domain.GlobalChunk{Total: len(data), Offset: offset, Bytes: data[offset:min(offset+domain.GlobalChunkBytes, len(data))]}
					reply := domain.InferenceReply{State: id, Chunk: part}
					if global {
						part.User = "owner"
						part.Revision = 3
					}
					if calls == 1 && fault == "length" {
						part.Total++
					}
					if calls == 1 && !global && fault == "identity" {
						reply.State = "01M7QZQGAVAVCRGVB7ET1A5QGW"
					}
					if calls == 2 {
						switch fault {
						case "short":
							part.Bytes = nil
						case "revision":
							part.Revision++
						case "offset":
							part.Offset--
						case "identity":
							if global {
								part.User = "different"
							}
						case "missing":
							reply.Chunk = nil
						}
					}
					return reply, nil
				}
				var readErr error
				if global {
					_, readErr = httpapi.ReadGlobal(ctx, id, "owner", fetch)
				} else {
					_, readErr = readLedgerRecord(ctx, fetch, domain.InferenceCommand{Operation: op})
				}
				if (fault == "") != (readErr == nil) {
					t.Fatal("incorrect recovery result")
				}
			})
		}
	}
}
