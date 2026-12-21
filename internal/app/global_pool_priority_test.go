// Exercises worker availability and pool order against independent pinned worker APIs.
// A blocked provider keeps each occupied slot live while an incompatible worker polls.
package app

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type priorityProvider struct {
	port    int
	calls   atomic.Int32
	entered chan struct{}
	release func()
}

func newPriorityProvider(t *testing.T, tag, digest string) *priorityProvider {
	gate := make(chan struct{})
	p := &priorityProvider{entered: make(chan struct{}), release: sync.OnceFunc(func() {
		close(gate)
	})}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprint(w, `{"version":"fixture"}`)
		case "/api/ps":
			_, _ = fmt.Fprint(w, `{"models":[]}`)
		case "/api/tags":
			_, _ = fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q}]}`, tag, digest)
		case "/api/show":
			_, _ = fmt.Fprint(w, `{"capabilities":["completion"]}`)
		case "/api/chat":
			var request struct{ Model string }
			err := json.NewDecoder(r.Body).Decode(&request)
			if err != nil || request.Model != tag {
				t.Errorf("unexpected provider tag %q, want %q", request.Model, tag)
				http.Error(w, "wrong model", 400)
				return
			}
			if p.calls.Add(1) == 1 {
				close(p.entered)
				select {
				case <-gate:
				case <-r.Context().Done():
					return
				}
			}
			_, _ = fmt.Fprint(w, `{"message":{"role":"assistant","content":"OK"},"done_reason":"stop","done":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	p.port = server.Listener.Addr().(*net.TCPAddr).Port
	t.Cleanup(server.Close)
	t.Cleanup(p.release)
	return p
}

func TestNextFreeWorkerTakesGlobalChat(t *testing.T) {
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	device := identity.NewSession(t.TempDir())
	mustInference(t, device.Install(nil, "", "plain", "", "", true))
	var workers []inferenceFixture
	var providers []*priorityProvider
	var roster domain.InferenceRoster
	for _, m := range []struct{ tag, digest string }{{"fixture", "different"}, {"local-alias", "chosen"}, {"unrelated", "different"}} {
		p := newPriorityProvider(t, m.tag, m.digest)
		providers = append(providers, p)
		w := workerFixture(t, user, device, p.port)
		workers = append(workers, w)
		roster.Cluster = w.c.Access.Cluster
		roster.Peers = append(roster.Peers, w.peer)
	}
	for _, w := range workers {
		_, err := w.c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: roster})
		mustInference(t, err)
	}
	ref := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	newID := func() string {
		id, err := domain.NewID(time.Now(), nil)
		mustInference(t, err)
		return id
	}
	queueProject := func() string {
		id := newID()
		job := domain.InferenceJob{Revision: roster.Revision(), Owner: workers[0].c.Access.Device, User: user.Fingerprint(), Pool: "Project Pool", Packet: domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: ref, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}}
		for _, w := range workers {
			_, err := w.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
			mustInference(t, err)
		}
		return id
	}
	var finished [2]chan bool
	for i := range 2 {
		queueProject()
		finished[i] = make(chan bool, 1)
		go func() {
			finished[i] <- workers[i].p.dispatchNext(ctx)
		}()
		select {
		case <-providers[i].entered:
		case <-time.After(10 * time.Second):
			t.Fatal("worker never started its project job", i)
		}
		defer providers[i].release()
	}
	waiting := queueProject()
	id := newID()
	home := workers[slices.Index(roster.IDs(), roster.GlobalWriter(user.Fingerprint(), id))]
	q := domain.InferenceCommand{Operation: "global-post", Global: domain.GlobalRequest{Session: id, Turn: id, Title: "Priority", Input: "Reply OK.", Model: ref}}
	_, err := home.c.Inference(ctx, q)
	mustInference(t, err)
	work, err := home.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 1 || work[0].Pool != "Chat Pool" {
		t.Fatal("missing global work", work)
	}
	home.p.runtime.reconcileChatWork(ctx, work[0])
	providers[2].release()
	if workers[2].p.dispatchNext(ctx) || providers[2].calls.Load() != 0 {
		t.Fatal("incompatible worker claimed the selected model")
	}
	providers[1].release()
	if !<-finished[1] || !workers[1].p.dispatchNext(ctx) {
		t.Fatal("next free worker failed to claim chat")
	}
	home.p.runtime.reconcileChatWork(ctx, work[0])
	v, err := home.c.Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: domain.GlobalRequest{Session: id}})
	mustInference(t, err)
	if v.Artifact == nil || len(v.Artifact.Session.Turns) != 1 || v.Artifact.Session.Turns[0].Reply != "OK" || providers[1].calls.Load() != 2 || providers[0].calls.Load() != 1 {
		t.Fatal("global turn was not completed once on the freed worker")
	}
	row, err := home.p.db.InferenceRecord(ctx, waiting)
	mustInference(t, err)
	if row.State != "queued" {
		t.Fatal("older project work took priority")
	}
	providers[0].release()
	if !<-finished[0] {
		t.Fatal("occupied worker lost its original job")
	}
}

func TestOllamaMatchPreference(t *testing.T) {
	wanted := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	inventory := domain.WorkerInventory{Models: []domain.InventoryModel{
		{Text: true, Name: "fixture", Digest: "other"},
		{Text: true, Name: "local-z", Digest: "chosen"},
		{Text: false, Name: "fixture", Digest: "chosen"},
		{Text: true, Name: "local-a", Digest: "chosen"},
	}}
	if inventory.OllamaModel(wanted).Name != "local-a" {
		t.Fatal("prefer digest and deterministic local alias")
	}
	inventory.Models = append(inventory.Models, domain.InventoryModel{Text: true, Name: "fixture", Digest: "chosen"})
	if inventory.OllamaModel(wanted) != wanted {
		t.Fatal("prefer both matches")
	}
	wanted.Digest = ""
	if inventory.OllamaModel(wanted).Name != "fixture" {
		t.Fatal("tag alone is sufficient")
	}
	wanted.Name = "missing"
	if inventory.OllamaModel(wanted).Valid() {
		t.Fatal("empty digests do not match")
	}
}

func TestGlobalChatSkipsUnreachableReplica(t *testing.T) {
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	device := identity.NewSession(t.TempDir())
	mustInference(t, device.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	owner := workerFixture(t, user, device, provider.port)
	replica := workerFixture(t, user, device, provider.port)
	roster := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, replica.peer}}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	offline := listener.Addr().String()
	mustInference(t, listener.Close())
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	job := domain.InferenceJob{Owner: owner.peer.ID, User: user.Fingerprint(), Revision: roster.Revision(), Pool: "Chat Pool", Packet: domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}}
	for i, w := range []inferenceFixture{owner, replica} {
		partition := domain.InferenceRoster{Cluster: roster.Cluster, Peers: slices.Clone(roster.Peers)}
		partition.Peers[1-i].Address = offline
		mustInference(t, w.p.install(ctx, partition))
		mustInference(t, w.p.admit(ctx, job))
	}
	if replica.p.dispatchNext(ctx) {
		t.Fatal("partitioned replica started without the job owner's grant")
	}
	status, err := replica.c.Inference(ctx, domain.InferenceCommand{Operation: "job-state", ID: id})
	mustInference(t, err)
	if !slices.Equal(status.Status.Awaiting, []string{owner.peer.ID}) {
		t.Fatal("queued job did not identify the unavailable owner")
	}
	// An old proposer vanished after reserving but before receiving an ownership grant.
	attempt, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	stale := domain.InferenceClaim{Job: id, Executor: replica.peer.ID, Attempt: attempt, Revision: job.Revision, Digest: domain.InferenceDigest(job)}
	reply, err := owner.p.InferencePeer(ctx, replica.peer.ID, domain.InferenceCommand{Operation: "confirm", Claim: stale})
	mustInference(t, err)
	if reply.Answer.State != "reserved" || owner.p.dispatchNext(ctx) {
		t.Fatal("expected one recheck of the disconnected proposer")
	}
	if owner.p.dispatchNext(ctx) {
		t.Fatal("isolated executor authorized itself before administrative pause")
	}
	change := identity.PolicyEdit{Kind: "device_participation", Cluster: roster.Cluster, Target: replica.peer.ID, ID: commandID(), Base: 1, Value: "paused"}
	pause, err := user.Propose(device, change)
	mustInference(t, err)
	_, err = owner.c.Participation(ctx, &pause)
	mustInference(t, err)
	if !owner.p.dispatchNext(ctx) {
		t.Fatal("explicit pause did not release the remaining worker")
	}
	_ = owner.p.deliverPendingResults(ctx)
	change.ID = commandID()
	change.Base++
	change.Value = "joining"
	gone := domain.InferencePeer{ID: strings.Repeat("x", 43), Address: offline}
	peers, err := json.Marshal([]domain.InferencePeer{gone, owner.peer})
	mustInference(t, err)
	change.Service = string(peers)
	join, err := user.Propose(device, change)
	mustInference(t, err)
	for _, w := range []inferenceFixture{owner, replica} {
		_, err = w.c.Participation(ctx, &join)
		mustInference(t, err)
	}
	later, err := user.Propose(device, identity.PolicyEdit{Kind: "device_participation", Cluster: roster.Cluster, Target: gone.ID, ID: commandID(), Base: 1, Value: "paused"})
	mustInference(t, err)
	_, err = owner.c.Participation(ctx, &later)
	mustInference(t, err)
	change.Value = "active"
	change.Base++
	change.Service = join.Edit.ID
	change.ID = "play-" + join.Edit.ID
	play, err := user.Propose(device, change)
	mustInference(t, err)
	for _, w := range []inferenceFixture{replica, owner} {
		_, err = w.c.Participation(ctx, &play)
		mustInference(t, err)
	}
	if provider.calls.Load() != 1 {
		t.Fatal("owner must finish locally and retain the undelivered receipt")
	}
	mustInference(t, owner.p.install(ctx, roster))
	mustInference(t, replica.p.install(ctx, roster))
	if !owner.p.deliverPendingResults(ctx) || replica.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("returning replica must receive the existing result without another invocation")
	}
	row, err := replica.p.db.InferenceRecord(ctx, id)
	mustInference(t, err)
	if row.Output == nil || row.Output.Text != "OK" {
		t.Fatal("returning peer missed the result")
	}
}

// Keep a full scheduler page of incompatible work ahead of a mixed backlog.
// Every observation crosses a relay, including reads after the route changes.
func TestMeshPoolBacklog(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	user := identity.NewPersonal(dir)
	mustInference(t, user.Create("Fixture", []byte("test password")))
	device := fixtureDevice(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, user, device, provider.port)
	origin, primary := routeFixtureClients(t, user, device, provider.port, &worker)
	roster := domain.InferenceRoster{Cluster: worker.c.Access.Cluster, Peers: []domain.InferencePeer{worker.peer}}
	_, err := worker.c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: roster})
	mustInference(t, err)
	base := time.Now()
	seq := 0
	submit := func(pool, tag string) domain.InferenceJob {
		t.Helper()
		seq++
		id, e := domain.NewID(base.Add(time.Duration(seq)*time.Millisecond), nil)
		mustInference(t, e)
		packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: domain.ModelRef{Provider: "ollama", Name: tag, Digest: tag}, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
		job := domain.InferenceJob{Revision: roster.Revision(), Owner: worker.c.Access.Device, User: user.Fingerprint(), Pool: pool, Packet: packet}
		_, e = worker.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
		mustInference(t, e)
		return job
	}
	var incompatible, eligible []domain.InferenceJob
	for range 17 {
		incompatible = append(incompatible, submit("Chat Pool", "absent"))
	}
	for i := range 20 {
		eligible = append(eligible, submit(domain.DefaultPools()[3-i%4].Name, "fixture"))
	}
	invalid := eligible[0]
	invalid.Pool = "private custom pool"
	invalid.Packet.Job, err = domain.NewID(base.Add(time.Second), nil)
	mustInference(t, err)
	_, err = worker.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: invalid})
	if err == nil {
		t.Fatal("unsupported inference pool accepted")
	}
	domain.OrderInferenceJobs(eligible)
	backup := addBackupRelay(t, origin, worker, user, dir)
	finished := make(chan bool, 1)
	go func() {
		finished <- worker.p.dispatchNext(ctx)
	}()
	defer provider.release()
	select {
	case <-provider.entered:
	case <-finished:
		t.Fatal("scheduler stopped at incompatible page")
	case <-time.After(10 * time.Second):
		t.Fatal("provider stalled")
	}
	primary.Keys.Lock()
	provider.release()
	if !<-finished {
		t.Fatal("failed first dispatch")
	}
	for i, job := range eligible {
		if i == 10 {
			mustInference(t, primary.Keys.Unlock(""))
			backup.Keys.Lock()
		}
		if i > 0 && !worker.p.dispatchNext(ctx) {
			t.Fatal("scheduler stopped", i)
		}
		reply, e := worker.c.Inference(ctx, domain.InferenceCommand{Operation: "task", ID: job.Packet.Job})
		mustInference(t, e)
		if reply.Task == nil || reply.State != "finished" || reply.Task.Claim.Executor != worker.peer.ID || reply.Task.Claim.Job != job.Packet.Job || provider.calls.Load() != int32(i+1) {
			t.Fatal("wrong task order, executor or invocation count", i)
		}
	}
	if worker.p.dispatchNext(ctx) || provider.calls.Load() != int32(len(eligible)) {
		t.Fatal("extra provider invocation")
	}
	for _, job := range incompatible {
		reply, e := worker.c.Inference(ctx, domain.InferenceCommand{Operation: "job-state", ID: job.Packet.Job})
		mustInference(t, e)
		if reply.State != "queued" {
			t.Fatal("incompatible job left queue")
		}
	}
}
