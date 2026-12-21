// Exercises decision-only inventory and actual authenticated queue dispatch.
// Synthetic answers cover result persistence, duplicate submission and setup checks.
package app

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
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
	routeFixtureClients(t, user, device, provider.Listener.Addr().(*net.TCPAddr).Port, &a)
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
	if a.p.setup.snapshot()[ref.Name].Phase != "Ready" {
		t.Fatal("a validated decision did not establish readiness")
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
	saved, err := a.p.db.LoadModelSetups(ctx)
	mustInference(t, err)
	if saved[ref.Name].Phase != "Ready" || saved[ref.Name].Digest != ref.Digest {
		t.Fatal("lost completed setup")
	}
	if modelSpace([]domain.Capacity{{Available: 1 << 30}, {Available: 128 << 30}}, 24) {
		t.Fatal("unrelated volume admitted a large download")
	}
	q.Operation = "install-model"
	q.Model.Name = "https://example.invalid/arbitrary"
	q.ID = commandID()
	_, err = a.c.Inference(ctx, q)
	if err == nil {
		t.Fatal("accepted arbitrary model source")
	}
}

func TestDecisionGuide(t *testing.T) {
	raw, err := os.ReadFile("../../docs/decision-generation.md")
	mustInference(t, err)
	blocks := strings.Split(string(raw), "```jsonl\n")[1:]
	if len(blocks) != 4 {
		t.Fatal("expected four examples")
	}
	examples := handbook["knowledge/apparat/inference/decision-generation/examples"].body
	if strings.Count(examples, "```jsonl\n") != len(blocks) {
		t.Fatal("embedded decision example count differs from guide")
	}
	for _, block := range blocks {
		lines := strings.SplitN(block, "\n", 4)
		if len(lines) != 4 {
			t.Fatal("incomplete example")
		}
		if !strings.Contains(examples, "```jsonl\n"+strings.Join(lines[:3], "\n")+"\n```") {
			t.Fatal("handbook examples differ from validated guide")
		}
		var tool map[string]string
		var req, decoded domain.DecisionRequest
		var answer domain.DecisionResult
		mustInference(t, json.Unmarshal([]byte(lines[0]), &tool))
		mustInference(t, json.Unmarshal([]byte(lines[1]), &req))
		mustInference(t, json.Unmarshal([]byte(lines[2]), &answer))
		decoded.Model = tool["model"]
		decoded.State, err = json.Marshal(tool["state"])
		mustInference(t, err)
		mustInference(t, json.Unmarshal([]byte(tool["questions"]), &decoded.Questions))
		if !reflect.DeepEqual(req, decoded) || tool["explanation"] == "" || !req.Accepts(answer) {
			t.Fatal("inconsistent decision example")
		}
	}
}
