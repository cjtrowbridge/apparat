// Exercises decision-only inventory and actual authenticated queue dispatch.
// Synthetic answers cover result persistence, duplicate submission and setup checks.
package app

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestDecisionAgreement(t *testing.T) {
	var starts atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprint(w, `{"version":"0.40.21"}`)
		case "/api/tags":
			_, _ = fmt.Fprint(w, `{"models":[{"name":"laya:latest","digest":"abc"}]}`)
		case "/api/ps":
			_, _ = fmt.Fprint(w, `{"models":[]}`)
		case "/api/show":
			_, _ = fmt.Fprint(w, `{"capabilities":["completion","decision"]}`)
		case "/v1/systemone":
			starts.Add(1)
			_, _ = fmt.Fprint(w, `{"model":"laya:latest","answers":{"passed":{"type":"noul","noul":0.84}},"usage":{"input_tokens":112,"output_tokens":0}}`)
		default:
			t.Error("unexpected endpoint", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	device := identity.NewSession(t.TempDir())
	mustInference(t, device.Install(nil, "", "plain", "", "", true))
	a := workerFixture(t, user, device, provider.Listener.Addr().(*net.TCPAddr).Port)
	roster := domain.InferenceRoster{Cluster: a.c.Access.Cluster, Peers: []domain.InferencePeer{a.peer}}
	_, err := a.c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: roster})
	mustInference(t, err)
	if a.p.inventory.Snapshot().HasText(time.Now()) {
		t.Fatal("decision model exposed as chat")
	}
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	ref := domain.ModelRef{Provider: "ollama", Name: "laya:latest"}
	d := domain.DecisionRequest{Model: ref.Name, State: []byte(`"OK"`), Questions: map[string]domain.DecisionQuestion{"passed": {Type: "noul", Instructions: "Did it pass?"}}}
	packet := domain.ChatRequest{Job: id, ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Model: ref, Route: domain.DecisionGeneration, Decision: &d}
	j := domain.InferenceJob{Revision: roster.Revision(), Pool: domain.DefaultPools()[0].Name, Owner: a.c.Access.Device, User: a.c.Access.User, Packet: packet}
	for range 2 {
		_, err = a.c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: j})
		mustInference(t, err)
	}
	if !a.p.dispatchNext(ctx) || starts.Load() != 1 {
		t.Fatal("expected one decision start", starts.Load())
	}
	result, err := a.c.Inference(ctx, domain.InferenceCommand{Operation: "result", ID: id})
	mustInference(t, err)
	if result.State != "finished" || result.Output == nil || result.Output.Decision == nil || !d.Accepts(*result.Output.Decision) {
		t.Fatal("invalid result", result.State, result.Output)
	}
	work := persistence.ChatWork{ChatAddress: packet.ChatAddress, User: j.User, Pool: j.Pool}
	if !a.p.runtime.canDecide(ctx, work, ref) || a.p.runtime.canDecide(ctx, work, domain.ModelRef{Name: "missing", Provider: "ollama"}) {
		t.Fatal("decision preflight did not distinguish installed tag")
	}
	ref.Worker = a.peer.ID
	ref.Digest = "abc"
	q := domain.InferenceCommand{ID: commandID(), Model: ref, Operation: "check-model", Pool: "decision-generation"}
	for range 2 {
		_, err = a.c.Inference(ctx, q)
		mustInference(t, err)
	}
	if !a.p.nextSetup(ctx) || a.p.nextSetup(ctx) || starts.Load() != 2 || a.p.setup.snapshot()[ref.Name].Phase != "Ready" {
		t.Fatal("verification", a.p.setup.snapshot(), starts.Load())
	}
	q.Operation = "install-model"
	q.Model.Name = "https://example.invalid/arbitrary"
	q.ID = commandID()
	_, err = a.c.Inference(ctx, q)
	if err == nil {
		t.Fatal("accepted arbitrary model source")
	}
}
