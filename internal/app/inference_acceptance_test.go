// Exercises independent worker databases, real pinned TLS, the scheduler and Ollama transport.
// An optional forwarded loopback port replaces the fixture provider for live qualification.
package app

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type inferenceFixture struct {
	p     *inferencePool
	c     *httpapi.WorkerClient
	peer  domain.InferencePeer
	stop  func()
	store receiptStore
}

func mustInference(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func workerFixture(t *testing.T, owner *identity.Personal, device *identity.Session, port int) inferenceFixture {
	t.Helper()
	return workerWithUpdateMode(t, owner, device, port, false)
}
func workerWithUpdateMode(t *testing.T, owner *identity.Personal, device *identity.Session, port int, managed bool) inferenceFixture {
	t.Helper()
	ctx := t.Context()
	keyDir := t.TempDir()
	key := identity.NewSession(keyDir)
	mustInference(t, key.Install(nil, "", "plain", "", "", true))
	mustInference(t, key.SetHostname("fixture-worker"))
	path := filepath.Join(t.TempDir(), "queue.db")
	db, err := persistence.Open(ctx, path)
	mustInference(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})
	mustInference(t, db.Migrate(ctx))
	if managed {
		db.SelectManagedUpdates()
	}
	self := identity.Fingerprint(key.Public())
	mustInference(t, db.ConfirmOwner(ctx, self, owner.Fingerprint()))
	monitor := inventory.New(port, db.SaveOllamaPort, db.CPUBaseline)
	_, err = monitor.Refresh(ctx, port)
	mustInference(t, err)
	p, err := newInferencePool(ctx, db, key, monitor)
	mustInference(t, err)
	p.runtime = &Runtime{database: db, inference: p, Keys: key, state: "ready"}
	p.runtime.config.RootDir = t.TempDir()
	p.runtime.config.ArtifactsDir = filepath.Join(p.runtime.config.RootDir, "data", "artifacts")
	mustInference(t, os.MkdirAll(p.runtime.config.ArtifactsDir, 0700))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	peer := domain.InferencePeer{ID: self, Address: l.Addr().String()}
	server := httpapi.ServeWorkerListener(l, p.runtime.config.ArtifactsDir, db, key, httpapi.WorkerSurface{Inference: p, Inventory: monitor, Workspace: p.runtime.serveWorkspace, Metrics: &p.runtime.observations})
	stop := sync.OnceFunc(func() {
		mustInference(t, server.Close())
	})
	t.Cleanup(stop)
	client, err := httpapi.OpenWorker(ctx, peer.Address, self, owner, device)
	mustInference(t, err)
	return inferenceFixture{p, client, peer, stop, receiptStore{path, keyDir, port}}
}
func TestInferenceAgreement(t *testing.T) {
	exerciseAgreement(t, false)
}

func TestMeshAgreement(t *testing.T) {
	exerciseAgreement(t, true)
}
func exerciseAgreement(t *testing.T, routed bool) {
	var starts atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprint(w, `{"version":"fixture"}`)
		case "/api/tags":
			_, _ = fmt.Fprint(w, `{"models":[{"name":"fixture","digest":"fixture-digest"}]}`)
		case "/api/ps":
			_, _ = fmt.Fprint(w, `{"models":[]}`)
		case "/api/show":
			_, _ = fmt.Fprint(w, `{"capabilities":["completion"]}`)
		case "/api/chat":
			starts.Add(1)
			_, _ = fmt.Fprint(w, `{"message":{"role":"assistant","content":"OK"},"done_reason":"stop","done":true,"prompt_eval_count":240,"prompt_eval_cached_count":40,"prompt_eval_duration":1000000000,"eval_count":120,"eval_duration":2000000000}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()
	port := provider.Listener.Addr().(*net.TCPAddr).Port
	var peerPort int
	model := "fixture"
	live := os.Getenv("APPARAT_QUALIFY_OLLAMA_PORT")
	if routed {
		live = ""
	}
	if live != "" {
		var err error
		port, err = strconv.Atoi(live)
		mustInference(t, err)
		model = os.Getenv("APPARAT_QUALIFY_OLLAMA_MODEL")
		peerPort = port
	} else {
		other := httptest.NewServer(provider.Config.Handler)
		defer other.Close()
		peerPort = other.Listener.Addr().(*net.TCPAddr).Port
	}
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	device := fixtureDevice(t)
	a := workerFixture(t, user, device, port)
	b := workerFixture(t, user, device, peerPort)
	var origin, bridge *Runtime
	if routed {
		origin, bridge = routeFixtureClients(t, user, device, port, &a, &b)
	}
	nodes := []inferenceFixture{a, b}
	verifyLive := traceLiveAgreement(t, nodes, live)
	r := domain.InferenceRoster{Cluster: a.c.Access.Cluster, Peers: []domain.InferencePeer{a.peer, b.peer}}
	for _, w := range nodes {
		_, err := w.c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: r})
		mustInference(t, err)
	}
	ref := domain.ModelRef{Provider: "ollama", Name: model}
	for _, item := range a.p.inventory.Snapshot().Models {
		if item.Name == model {
			ref.Digest = item.Digest
		}
	}
	if ref.Digest == "" {
		t.Fatal("requested model unavailable")
	}
	var jobs []domain.InferenceJob
	for i := range 8 {
		id, err := domain.NewID(time.Now().Add(time.Duration(i)*time.Millisecond), nil)
		mustInference(t, err)
		pool := domain.DefaultPools()[3-i%4].Name
		j := domain.InferenceJob{Revision: r.Revision(), Owner: a.c.Access.Device, User: a.c.Access.User, Pool: pool, Packet: domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: ref, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply with only OK."}}, MaxOutputTokens: 256}}
		jobs = append(jobs, j)
		_, err = a.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: j})
		mustInference(t, err)
	}
	if a.p.dispatchNext(ctx) {
		t.Fatal("started before peer admitted any job")
	}
	for _, j := range jobs {
		_, err := b.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: j})
		mustInference(t, err)
	}
	if routed {
		checkQueuedRouteExpiry(t, origin, bridge, nodes, jobs)
	}
	domain.OrderInferenceJobs(jobs)
	for i, j := range jobs {
		if !nodes[i%2].p.dispatchNext(ctx) {
			t.Fatal("no progress at priority", j.Pool)
		}
		for _, node := range nodes {
			v, err := node.c.Inference(ctx, domain.InferenceCommand{Operation: "result", ID: j.Packet.Job})
			mustInference(t, err)
			if v.State != "finished" || v.Output == nil || v.Output.Finish != "stop" || v.Output.Text == "" || v.Output.Metrics["eval_duration"] <= 0 {
				t.Fatal("missing provider completion at priority", j.Pool, v.State, v.Output)
			}
		}
		if live != "" {
			verifyLive(j.Packet.Job)
			t.Log("live ordered completion", j.Pool)
			break
		}
	}
	if live != "" {
		return
	}
	if starts.Load() != 8 {
		t.Fatal("unexpected provider start count", starts.Load())
	}
	for _, node := range nodes {
		checkExecutorStats(t, node, ref)
	}
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	j := jobs[0]
	j.Packet.Job = id
	for _, w := range nodes {
		_, err = w.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: j})
		mustInference(t, err)
	}
	for range 10 {
		var group sync.WaitGroup
		for _, w := range nodes {
			group.Go(func() {
				w.p.dispatchNext(ctx)
			})
		}
		group.Wait()
		if starts.Load() > 8 {
			break
		}
	}
	if starts.Load() != 9 {
		t.Fatal("contending providers failed exactly-one start", starts.Load())
	}
	for _, w := range nodes {
		recovered, e := newInferencePool(ctx, w.p.db, w.p.keys, w.p.inventory)
		mustInference(t, e)
		if recovered.dispatchNext(ctx) {
			t.Fatal("dispatched completed job after restart")
		}
	}
	checkInferenceRecovery(t, nodes, r, jobs[0])
	exerciseProjectQueue(t, nodes, ref, bridge)
	writer := r.GlobalWriter(user.Fingerprint(), id)
	idx := slices.Index(r.IDs(), writer)
	q := domain.InferenceCommand{Operation: "global-post", Global: domain.GlobalRequest{Session: id, Turn: id, Title: "Qualification", Input: "Reply with OK.", Model: ref}}
	_, err = nodes[idx].c.Inference(ctx, q)
	mustInference(t, err)
	work, err := nodes[idx].p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 1 || work[0].Pool != "Chat Pool" {
		t.Fatal("global turn not queued")
	}
	n := nodes[idx].p.runtime
	n.reconcileChatWork(ctx, work[0])
	if !nodes[1-idx].p.dispatchNext(ctx) {
		t.Fatal("global request unavailable to peer")
	}
	n.reconcileChatWork(ctx, work[0])
	nodes[idx].p.publishGlobals(ctx)
	v, err := nodes[1-idx].c.Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: domain.GlobalRequest{Session: id}})
	mustInference(t, err)
	if v.Artifact == nil || v.Artifact.Session.Turns[0].Reply != "OK" {
		t.Fatal("global reply failed replication")
	}
	checkPersonalResume(t, nodes[idx], nodes[1-idx], user, id, ref)
	checkGlobalChunks(t, nodes[idx], nodes[1-idx], user.Fingerprint(), id)
	for _, node := range nodes {
		node.p.runtime.mirrorGlobalMarkdown(ctx)
		name, e := projectgit.ChatFile(id)
		mustInference(t, e)
		b, e := os.ReadFile(filepath.Join(node.p.runtime.config.ArtifactsDir, "global", user.Fingerprint(), ".apparat", "chats", name))
		mustInference(t, e)
		if !strings.Contains(string(b), "OK") {
			t.Fatal("missing global Markdown reply")
		}
	}
	checkClusterTerminalToolContinuation(t, nodes, r, user, device, func(waiting inferenceFixture) {
		if live == "" {
			verifySlotDuringWait(t, nodes, waiting, r, ref)
		}
	})
	checkWorkerApprovalHandoff(t, nodes, user)
}

func exerciseProjectQueue(t *testing.T, nodes []inferenceFixture, model domain.ModelRef, bridge *Runtime) {
	t.Helper()
	a, b := nodes[0], nodes[1]
	ctx := t.Context()
	project, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	repo := t.TempDir()
	mustInference(t, a.p.db.RegisterProject(ctx, domain.Project{ID: project, Name: "Acceptance project", Location: repo}))
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	q := domain.WorkspaceRequest{Path: ".", ProjectID: project, Action: "agent-post", ID: id, Thread: id, Argument: "Review project. Reply with OK", Model: model, TitleModel: model}
	other, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	mustInference(t, a.p.db.RegisterProject(ctx, domain.Project{ID: other, Name: "Other project", Location: t.TempDir()}))
	q.RelatedRun, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	const run = `{"Task":"snapshot","State":"completed"}`
	mustInference(t, a.p.db.AddProjectEntry(ctx, other, q.RelatedRun, "run", run))
	_, err = a.c.Workspace(ctx, q)
	if err == nil {
		t.Fatal("accepted a run from another checkout")
	}
	mustInference(t, a.p.db.AddProjectEntry(ctx, project, q.RelatedRun, "run", run))
	for range 2 {
		view, err := a.c.Workspace(ctx, q)
		mustInference(t, err)
		if view.Detail != "Review project." || len(view.Choices) != 2 {
			t.Fatal("first submission or retry lost the title or duplicated the turn")
		}
		if view.Choices[0].Label != q.Argument+"\nAttached run: "+q.RelatedRun {
			t.Fatal("submission or retry lost or repeated the attachment")
		}
	}
	work, err := a.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 1 || work[0].Pool != "Project Pool" {
		t.Fatal("missing project task")
	}
	a.p.runtime.reconcileChatWork(ctx, work[0])
	if bridge != nil {
		bridge.Keys.Lock()
	}
	if !b.p.dispatchNext(ctx) {
		t.Fatal("peer failed to dispatch the project turn")
	}
	a.p.runtime.reconcileChatWork(ctx, work[0])
	a.p.runtime.reconcileChatWork(ctx, work[0])
	q.Action = "agent-chat"
	if bridge != nil {
		_, err = a.c.Workspace(ctx, q)
		if err == nil {
			t.Fatal("project reply bypassed the locked bridge")
		}
		mustInference(t, bridge.Keys.Unlock(""))
	}
	view, err := a.c.Workspace(ctx, q)
	mustInference(t, err)
	if len(view.Choices) != 2 || view.Choices[1].State != "assistant" || view.Choices[1].Label != "OK" {
		t.Fatal("project transcript missing provider reply")
	}
	a.p.runtime.reconcileSessionTitles(ctx)
	if !b.p.dispatchNext(ctx) {
		t.Fatal("title did not dispatch independently")
	}
	a.p.runtime.reconcileSessionTitles(ctx)
	view, err = a.c.Workspace(ctx, q)
	mustInference(t, err)
	if view.Detail != "OK" || len(view.Choices) != 2 {
		t.Fatal("generated title was not applied outside the conversation", view.Detail)
	}

}

func checkExecutorStats(t *testing.T, node inferenceFixture, model domain.ModelRef) {
	t.Helper()
	ctx := t.Context()
	status, err := node.c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
	mustInference(t, err)
	rows := status.Status.Benchmarks
	if status.Protocol != 2 || len(rows) != 1 || rows[0].Model != model.Name || rows[0].Tasks != 4 {
		t.Fatal("executor benchmark included peer jobs or lost local completions")
	}
	speed, err := node.c.Inference(ctx, domain.InferenceCommand{Operation: "model-speed", Model: model})
	mustInference(t, err)
	if speed.Speed == nil {
		t.Fatal("missing model measurements")
	}
	for _, sample := range []domain.ModelSpeed{rows[0].ModelSpeed, *speed.Speed} {
		if sample.Prefill == nil || *sample.Prefill != 200 || sample.Eval == nil || *sample.Eval != 60 {
			t.Fatal("incorrect measured rate or cached input counted")
		}
	}
	model.Digest = "different"
	other, err := node.c.Inference(ctx, domain.InferenceCommand{Operation: "model-speed", Model: model})
	mustInference(t, err)
	if other.Speed == nil || other.Speed.Prefill != nil || other.Speed.Eval != nil {
		t.Fatal("unmeasured model inherited another digest's sample")
	}
}

// The owner must still execute a different job before a terminal result
// arrives. Run only against the isolated providers, never a live model.
func verifySlotDuringWait(t *testing.T, nodes []inferenceFixture, owner inferenceFixture, roster domain.InferenceRoster, model domain.ModelRef) {
	t.Helper()
	ctx := t.Context()
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	job := domain.InferenceJob{Revision: roster.Revision(), Pool: "Chat Pool", Owner: owner.c.Access.Device, User: owner.c.Access.User, Packet: packet}
	for _, node := range nodes {
		_, err = node.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
		mustInference(t, err)
	}
	if !owner.p.dispatchNext(ctx) {
		t.Fatal("no slot while waiting for terminal result")
	}
	for _, node := range nodes {
		result, e := node.c.Inference(ctx, domain.InferenceCommand{Operation: "task", ID: id})
		mustInference(t, e)
		if result.Task == nil || result.Task.Claim.Executor != owner.peer.ID || result.State != "finished" || result.Output == nil || result.Output.Text != "OK" {
			t.Fatal("other job did not finish on the waiting owner")
		}
	}
}
