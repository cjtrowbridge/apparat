// Exercises the real prompt and read dispatcher separately from terminal policy.
// An optional installed-model replay checks the first decision on the two-host request.
package app

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestKnowledge(t *testing.T) {
	const onboarding = "knowledge/apparat/nodes/how-to-add-a-node"
	if strings.Count(knowledgeText, "\n## ") != len(handbook) {
		t.Fatal("duplicate article")
	}
	for source, page := range handbook {
		if strings.TrimSpace(page.summary) == "" || strings.TrimSpace(page.body) == "" {
			t.Fatal("missing article summary or body", source)
		}
		if strings.Contains(source, "/") {
			parent := source[:strings.LastIndexByte(source, '/')]
			_, exists := handbook[parent]
			if !exists {
				t.Fatal(source, parent)
			}
		}
		for _, path := range articlePath.FindAllString(page.body, -1) {
			_, ok := handbook[path]
			if !ok {
				t.Fatal(source, path)
			}
		}
	}
	for _, scope := range []domain.ChatScope{domain.GlobalChat, domain.ProjectChat} {
		s := domain.ChatSession{ChatHeader: domain.ChatHeader{Scope: scope}, Turns: []domain.ChatTurn{{Input: "Set up apparatd on r720-p40-0 and r720-v100-0.", Knowledge: &domain.ChatKnowledge{Actions: []string{"Cluster"}, Nodes: []string{"saved-worker"}, NodesKnown: true}}}}
		p, e := chatPacket(domain.ChatAddress{}, "cluster", "fixture", s, "", false)
		if e != nil || !strings.Contains(p.System, onboarding) {
			t.Fatal(p.System, e)
		}
		declared := false
		for _, tool := range p.Tools {
			if tool.Name == "knowledge" {
				declared = strings.Contains(string(tool.Parameters), `"enum":["list","read"]`)
			}
		}
		if !declared {
			t.Fatal("missing read-only native tool")
		}
		for _, id := range articlePath.FindAllString(p.System, -1) {
			_, ok := handbook[id]
			if !ok {
				t.Fatal("unresolved system citation", id)
			}
		}
		read := func(path, op string) domain.ToolResult {
			calls := []domain.ToolCall{{ID: "read", Name: "knowledge", Arguments: `{"explanation":"Check the supported procedure","operation":"` + op + `","path":"` + path + `"}`}}
			if terminalWait("job", calls, time.Now()) != nil {
				t.Fatal("reader requested terminal approval")
			}
			rows, err := new(Runtime).chatToolBatch(t.Context(), "", &s, calls)
			if err != nil || len(rows) != 1 {
				t.Fatal(rows, err)
			}
			return rows[0]
		}
		for path, want := range map[string]string{
			"installation/first-run/provider":          "loopback",
			"architecture/local-clients/authorization": "join-only",
			"lifecycle/update/managed":                 "peer acknowledgement",
			"installation/desktop":                     "Local daemon",
			"installation/headless":                    "boot policy",
			"installation/inference-server":            "model volumes",
			"installation/first-run":                   "ambiguity",
			"installation/first-run/linux":             "Empty grants",
			"architecture/local-clients/personal":      "personal connection",
			"lifecycle/update/catalog":                 "expiry",
			"installation/android":                     "Never clear app data",
			"identity":                                 "setup from scratch",
			"security":                                 "client locators",
			"projects":                                 "checkout identity",
			"tasks":                                    "accepted work ID",
			"ui":                                       "drag to lock",
			"lifecycle":                                "offline generation selection",
			"nodes/mesh":                               "One selection per interface enables incoming connections and authenticated Apparat transit",
			"nodes/troubleshooting":                    "setup from scratch",
			"queues":                                   "eligible executor",
			"queues/recovery":                          "Do not duplicate",
		} {
			id := "knowledge/apparat/" + path
			parent := id[:strings.LastIndexByte(id, '/')]
			if !strings.Contains(read(parent, "list").Content, id) || !strings.Contains(read(id, "read").Content, want) {
				t.Fatal("missing guidance", id)
			}
		}
		page := read(onboarding, "read")
		for _, want := range []string{"Above", "Related", "scripts/install_worker.py HOST", "model-selection", "test-worker-readiness"} {
			if page.IsError || !strings.Contains(page.Content, want) {
				t.Fatal(page)
			}
		}
		if !strings.Contains(read("knowledge", "list").Content, "Below") || !read(onboarding, "write").IsError {
			t.Fatal("invalid reader contract")
		}
		if strings.Contains(read("knowledge/nodes", "read").Content, "saved-worker") != (scope == domain.GlobalChat) {
			t.Fatal("directory scope")
		}
		if !strings.Contains(read("knowledge/actions", "read").Content, "Cluster") {
			t.Fatal("missing actions")
		}
	}
}

func TestKnowledgeOnboardingModel(t *testing.T) {
	model := os.Getenv("APPARAT_KNOWLEDGE_TEST_MODEL")
	if model == "" {
		t.Skip("optional installed model")
	}
	s := domain.ChatSession{ChatHeader: domain.ChatHeader{Scope: domain.GlobalChat}, Turns: []domain.ChatTurn{{Model: domain.ModelRef{Provider: "ollama", Name: model}, Input: "I want to set up apparatd on two new hosts, r720-p40-0 and r720-v100-0. Let's try, and add what is missing as we go."}}}
	p, err := chatPacket(domain.ChatAddress{}, "cluster", "fixture", s, "", false)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := chatprovider.NewCompletions(os.Getenv("APPARAT_KNOWLEDGE_TEST_ENDPOINT"), model, "")
	if err != nil {
		t.Fatal(err)
	}
	out, err := provider.Dispatch(t.Context(), p)
	if err != nil || out == nil {
		t.Fatal(err)
	}
	for _, c := range out.Calls {
		if c.Name == "knowledge" && strings.Contains(c.Arguments, "knowledge/apparat/nodes/how-to-add-a-node") {
			results, e := new(Runtime).chatToolBatch(t.Context(), "", &s, []domain.ToolCall{c})
			if e == nil && len(results) == 1 && !results[0].IsError && strings.Contains(results[0].Content, "scripts/install_worker.py HOST") {
				return
			}
		}
	}
	t.Fatalf("onboarding lookup missing: %+v", out.Calls)
}
