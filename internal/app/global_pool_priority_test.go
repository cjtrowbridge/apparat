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
			fmt.Fprint(w, `{"version":"fixture"}`)
		case "/api/ps":
			fmt.Fprint(w, `{"models":[]}`)
		case "/api/tags":
			fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q}]}`, tag, digest)
		case "/api/show":
			fmt.Fprint(w, `{"capabilities":["completion"]}`)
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
			fmt.Fprint(w, `{"message":{"role":"assistant","content":"OK"},"done_reason":"stop","done":true}`)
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
