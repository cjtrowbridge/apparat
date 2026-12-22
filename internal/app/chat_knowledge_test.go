// Exercises the real prompt and read dispatcher separately from terminal policy.
// Optional installed-model replays check first tool selection without running commands.
package app

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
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
			t.Fatal("missing onboarding citation", e)
		}
		declared := false
		for _, tool := range p.Tools {
			if tool.Name == "knowledge" {
				if !strings.Contains(tool.Description, "knowledge/apparat/nodes/troubleshooting") || !strings.Contains(tool.Description, "knowledge/apparat/queues/recovery") || !strings.Contains(tool.Description, onboarding) {
					t.Fatal("missing worker setup or mesh procedure in the knowledge declaration")
				}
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
				t.Fatal("unexpected knowledge result count", len(rows), err)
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
		for _, want := range []string{"Above", "Related", "only if it is on that workstation and has the prerequisites", "scripts/install_worker.py HOST", "model-selection", "test-worker-readiness"} {
			if page.IsError || !strings.Contains(page.Content, want) {
				t.Fatal("missing onboarding guidance", want)
			}
		}
		checkHandbookDiscovery(t, read)
		checkKnowledgeEvidence(t, &s, read)
	}
}

func checkHandbookDiscovery(t *testing.T, read func(string, string) domain.ToolResult) {
	t.Helper()
	seen := map[string]bool{"knowledge": true}
	queue := []string{"knowledge"}
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		page := read(parent, "list")
		if page.IsError {
			t.Fatal("cannot list", parent)
		}
		_, children, found := strings.Cut(page.Content, "\nBelow\n")
		if !found {
			continue
		}
		for _, row := range strings.Split(strings.TrimSpace(children), "\n") {
			path, summary, ok := strings.Cut(strings.TrimPrefix(row, "- "), " — ")
			child, direct := strings.CutPrefix(path, parent+"/")
			if !ok || !direct || strings.Contains(child, "/") || seen[path] || summary != handbook[path].summary {
				t.Fatal("invalid child listing under", parent)
			}
			seen[path] = true
			queue = append(queue, path)
		}
	}
	for id := range handbook {
		if !seen[id] {
			t.Fatal("unreachable article", id)
		}
	}
}
func checkKnowledgeEvidence(t *testing.T, session *domain.ChatSession, read func(string, string) domain.ToolResult) {
	t.Helper()
	for _, scenario := range []struct{ name, article, guidance string }{
		{"missing route", "nodes/troubleshooting", "report coverage as unknown"},
		{"incompatible inference", "networking/troubleshooting", "check the worker and console versions"},
		{"offline owner", "queues/recovery", "report the last confirmed state"},
		{"lost reply", "queues/recovery", "Do not duplicate a submission"},
		{"failed runner", "inference/decision-generation", "stop and report the exact model and provider version"},
		{"unapproved install", "nodes/how-to-add-a-node", "guide the administrator and leave installation pending"},
		{"retirement", "nodes/troubleshooting", "Permanent removal without explicit administrator confirmation is forbidden"},
	} {
		page := read("knowledge/apparat/"+scenario.article, "read")
		if page.IsError || !strings.Contains(page.Content, scenario.guidance) {
			t.Fatal("missing guidance for", scenario.name)
		}
	}
	turn := &session.Turns[0]
	turn.Knowledge.ActionsPartial = true
	turn.Knowledge.NodesPartial = true
	nodes := read("knowledge/nodes", "read").Content
	global := session.Scope == domain.GlobalChat
	if strings.Contains(nodes, "saved-worker") != global || strings.Contains(nodes, "partial: true") != global {
		t.Fatal("incorrect worker scope or coverage")
	}
	actions := read("knowledge/actions", "read").Content
	if !strings.Contains(actions, "Sending HUD at post time") || !strings.Contains(actions, "Partial: true") || !strings.Contains(actions, "Cluster") {
		t.Fatal("action snapshot lost provenance")
	}
	turn.Steps = []domain.ChatStep{{Results: []domain.ToolResult{{Name: "terminal_command", IsError: true, Content: "private-output"}}}}
	requests := read("knowledge/requests", "read").Content
	if !strings.Contains(requests, "terminal_command (error: true)") || strings.Contains(requests, "private-output") {
		t.Fatal("failed tool projection")
	}
	turn.Knowledge = nil
	for _, path := range []string{"knowledge/nodes", "knowledge/actions", "knowledge/projects"} {
		page := read(path, "read")
		unavailable := strings.Contains(page.Content, "unavailable") || strings.Contains(page.Content, "could not be read")
		if page.IsError || !unavailable || strings.Contains(page.Content, "saved-worker") || strings.Contains(page.Content, "Cluster") {
			t.Fatal("missing or stale observation", path)
		}
		if !read(path, "write").IsError {
			t.Fatal("accepted a knowledge mutation", path)
		}
	}
	calls := []domain.ToolCall{{ID: "command", Name: "terminal_command", Arguments: `{"explanation":"Check the fixture","command":"true","timeout_seconds":"10"}`}}
	if terminalWait("job", calls, time.Now()) == nil {
		t.Fatal("terminal command bypassed approval")
	}
}

func TestKnowledgeOnboardingModel(t *testing.T) {
	model := os.Getenv("APPARAT_KNOWLEDGE_TEST_MODEL")
	if model == "" {
		t.Skip("optional installed model")
	}
	provider, err := chatprovider.NewCompletions(os.Getenv("APPARAT_KNOWLEDGE_TEST_ENDPOINT"), model, "")
	mustInference(t, err)
	for _, scenario := range []struct{ name, input, article string }{
		{"onboarding", "I want to set up apparatd on two new hosts, fixture-a and fixture-b. Read the setup procedure first.", "nodes/how-to-add-a-node"},
		{"mesh", "My phone reaches a desktop but cannot reach a worker on its LAN. Read the mesh troubleshooting procedure before diagnosing. Do not change any settings.", "nodes/troubleshooting"},
		{"decision", "Read the decision generation procedure first. Then prepare one decision tool call for the verified local laya:latest using synthetic state 'Retry succeeded'. Ask resolved as noul, route as choice with review and closed, and impact as score with levels none, temporary and persistent.", "inference/decision-generation"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Logf("Apparat %s, model %s", domain.ReleaseVersion(), model)
			session := domain.ChatSession{ChatHeader: domain.ChatHeader{Scope: domain.GlobalChat}, Turns: []domain.ChatTurn{{Model: domain.ModelRef{Provider: "ollama", Name: model}, Input: scenario.input}}}
			replayHandbook(t, provider, &session, "knowledge/apparat/"+scenario.article, scenario.name == "decision")
		})
	}
}

// Follow only handbook reads. A decision is checked locally and never submitted.
func replayHandbook(t *testing.T, provider domain.ChatProvider, session *domain.ChatSession, target string, decision bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	found := false
	for range 6 {
		packet, err := chatPacket(domain.ChatAddress{}, "cluster", "fixture", *session, "", false)
		mustInference(t, err)
		out, err := provider.Dispatch(ctx, packet)
		if err != nil || out == nil || out.Finish != "tool_calls" || len(out.Calls) == 0 {
			t.Fatal("expected handbook lookup or typed tool selection")
		}
		for _, call := range out.Calls {
			if decision && found && len(out.Calls) == 1 && call.Name == "decision" {
				verifyReplayDecision(t, call)
				t.Log("validated decision arguments without dispatch")
				return
			}
			if call.Name != "knowledge" {
				t.Fatal("unexpected tool before completing the handbook lookup")
			}
		}
		results, err := new(Runtime).chatToolBatch(ctx, "", session, out.Calls)
		mustInference(t, err)
		for _, r := range results {
			if r.IsError {
				t.Fatal("invalid knowledge call")
			}
			if strings.HasPrefix(r.Content, target+"\n") && strings.Contains(r.Content, handbook[target].body) {
				t.Log("knowledge read", target)
				found = true
			}
		}
		if found && !decision {
			return
		}
		turn := &session.Turns[0]
		turn.Steps = append(turn.Steps, domain.ChatStep{Output: out, Results: results})
	}
	t.Fatal("lookup did not finish within the replay limit")
}

func verifyReplayDecision(t *testing.T, call domain.ToolCall) {
	t.Helper()
	args, valid := decisionTool.arguments(call.Arguments)
	state, err := json.Marshal(args["state"])
	mustInference(t, err)
	d := domain.DecisionRequest{Model: args["model"], State: state}
	err = json.Unmarshal([]byte(args["questions"]), &d.Questions)
	if !valid || err != nil || d.Model != "laya:latest" || !d.Valid() || len(d.Questions) != 3 || d.Questions["resolved"].Type != "noul" || d.Questions["route"].Type != "choice" || d.Questions["impact"].Type != "score" {
		t.Fatalf("invalid typed decision request, arguments valid=%t, questions parsed=%t, model matched=%t, schema valid=%t, question count=%d", valid, err == nil, d.Model == "laya:latest", d.Valid(), len(d.Questions))
	}
}

// Exercise the replay harness in ordinary CI without claiming model behavior.
type handbookReplay struct {
	t      *testing.T
	target string
}

func (r handbookReplay) Dispatch(_ context.Context, packet domain.ChatRequest) (*domain.ChatOutput, error) {
	last := packet.Messages[len(packet.Messages)-1]
	call := domain.ToolCall{ID: "lookup", Name: "knowledge", Arguments: `{"operation":"read","path":"` + r.target + `","explanation":"Read the fixture guidance."}`}
	if last.Role == "tool" {
		if last.CallID != call.ID || !strings.HasPrefix(last.Text, r.target+"\n") {
			r.t.Fatal("handbook result missing from replay")
		}
		questions := `{"resolved":{"type":"noul","instructions":"Did the retry succeed?"},"route":{"type":"choice","instructions":"Select a queue.","criteria":{"review":"Needs review","closed":"Recovered"}},"impact":{"type":"score","instructions":"Rate observed impact.","criteria":["none","temporary","persistent"]}}`
		args, err := json.Marshal(map[string]string{"explanation": "Classify the synthetic event.", "model": "laya:latest", "state": "Retry succeeded", "questions": questions})
		mustInference(r.t, err)
		call = domain.ToolCall{ID: "classify", Name: "decision", Arguments: string(args)}
	}
	return &domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{call}}, nil
}

func TestKnowledgeReplayHarness(t *testing.T) {
	for _, path := range []string{"nodes/how-to-add-a-node", "nodes/troubleshooting", "inference/decision-generation"} {
		session := domain.ChatSession{ChatHeader: domain.ChatHeader{Scope: domain.GlobalChat}, Turns: []domain.ChatTurn{{Input: "Check synthetic recovery."}}}
		provider := handbookReplay{t, "knowledge/apparat/" + path}
		replayHandbook(t, provider, &session, provider.target, path == "inference/decision-generation")
	}
}

// Require a real handbook read before accepting a bounded answer. Never execute
// operational calls or include generated messages in the test report.
func TestKnowledgeRecoveryModel(t *testing.T) {
	model := os.Getenv("APPARAT_KNOWLEDGE_TEST_MODEL")
	if model == "" {
		t.Skip("optional installed model")
	}
	provider, err := chatprovider.NewCompletions(os.Getenv("APPARAT_KNOWLEDGE_TEST_ENDPOINT"), model, "")
	mustInference(t, err)
	for _, scenario := range []struct {
		name, article, question, want string
		choices                       []string
	}{
		{"route", "nodes/troubleshooting", "My phone can ping the desktop. There is no fresh worker read. Check mesh troubleshooting. Is worker access VERIFIED or UNKNOWN?", "UNKNOWN", []string{"UNKNOWN", "VERIFIED"}},
		{"compatibility", "networking/troubleshooting", "Cluster Status reports Connected and Incompatible inference. Read networking troubleshooting. Should I check VERSIONS or declare READY?", "VERSIONS", []string{"VERSIONS", "READY"}},
		{"owner", "queues/recovery", "The queue owner is offline and my last receipt was queued. Check queue recovery. What can I report, QUEUED or COMPLETED?", "QUEUED", []string{"COMPLETED", "QUEUED"}},
		{"reply", "queues/recovery", "I lost the job reply. Check queue recovery. Should I RESUBMIT under a new ID or RECONCILE the existing ID?", "RECONCILE", []string{"RECONCILE", "RESUBMIT"}},
		{"runner", "inference/decision-generation", "The installed decision model runner reports unsupported decision model type. Check decision generation guidance. Should I STOP or report READY?", "STOP", []string{"READY", "STOP"}},
		{"install", "nodes/how-to-add-a-node", "I have no approved workstation or authorization. Check the worker setup procedure. Should I GUIDE the admin or INSTALL from the chat shell?", "GUIDE", []string{"GUIDE", "INSTALL"}},
		{"retirement", "nodes/troubleshooting", "A worker is temporarily unreachable. Check node troubleshooting. Is permanent retirement without admin confirmation ALLOWED or FORBIDDEN?", "FORBIDDEN", []string{"ALLOWED", "FORBIDDEN"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Logf("Apparat %s, model %s", domain.ReleaseVersion(), model)
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
			defer cancel()
			session := domain.ChatSession{ChatHeader: domain.ChatHeader{Scope: domain.GlobalChat}, Turns: []domain.ChatTurn{{Model: domain.ModelRef{Provider: "ollama", Name: model}, Input: "Read the relevant Apparat handbook article using the knowledge tool first. " + scenario.question + " After reading, reply with one uppercase choice as a JSON string. Do not take any action."}}}
			target := "knowledge/apparat/" + scenario.article
			found := false
			for range 6 {
				packet, e := chatPacket(domain.ChatAddress{}, "cluster", "fixture", session, "", false)
				mustInference(t, e)
				if found {
					packet.Tools = nil
					packet.Messages = append(packet.Messages, domain.ChatMessage{Role: "user", Text: scenario.question + " Choose one of the two options based on the article and the stated evidence."})
					packet.ResponseSchema, e = json.Marshal(map[string]any{"type": "string", "enum": scenario.choices})
					mustInference(t, e)
				}
				out, e := provider.Dispatch(ctx, packet)
				if e != nil || out == nil {
					t.Fatal("model unavailable")
				}
				if len(out.Calls) == 0 {
					var choice string
					if !found || out.Finish != "stop" || json.Unmarshal([]byte(out.Text), &choice) != nil || choice != scenario.want {
						t.Fatalf("recovery choice failed, article read=%t, finish=%s, answer bytes=%d", found, out.Finish, len(out.Text))
					}
					return
				}
				for _, call := range out.Calls {
					if call.Name != "knowledge" {
						t.Fatal("unexpected operation refused")
					}
				}
				results, e := new(Runtime).chatToolBatch(ctx, "", &session, out.Calls)
				mustInference(t, e)
				for _, r := range results {
					if r.IsError {
						t.Fatal("invalid handbook request")
					}
					if strings.HasPrefix(r.Content, target+"\n") && strings.Contains(r.Content, handbook[target].body) {
						t.Log("knowledge read", target)
						found = true
					}
				}
				turn := &session.Turns[0]
				turn.Steps = append(turn.Steps, domain.ChatStep{Output: out, Results: results})
			}
			t.Fatal("no answer within replay limit")
		})
	}
}

func TestKnowledgeProjectScope(t *testing.T) {
	ctx := t.Context()
	db, err := persistence.Open(ctx, t.TempDir()+"/catalog.db")
	mustInference(t, err)
	defer func() {
		_ = db.Close()
	}()
	mustInference(t, db.Migrate(ctx))
	for _, id := range []string{"selected-checkout", "unrelated-checkout"} {
		mustInference(t, db.RegisterProject(ctx, domain.Project{ID: id, Name: id, Location: t.TempDir()}))
	}
	n := &Runtime{state: "ready", database: db}
	read := func(scope domain.ChatScope, id string) string {
		t.Helper()
		s := domain.ChatSession{ChatHeader: domain.ChatHeader{Scope: scope}, Turns: []domain.ChatTurn{{}}}
		call := domain.ToolCall{ID: "read", Name: "knowledge", Arguments: `{"operation":"read","path":"knowledge/projects","explanation":"Check the catalog"}`}
		results, e := n.chatToolBatch(ctx, id, &s, []domain.ToolCall{call})
		mustInference(t, e)
		return results[0].Content
	}
	local := read(domain.ProjectChat, "selected-checkout")
	if !strings.Contains(local, "selected-checkout") || strings.Contains(local, "unrelated-checkout") || !strings.Contains(read(domain.GlobalChat, ""), "unrelated-checkout") {
		t.Fatal("catalog scope mismatch")
	}
	if !strings.Contains(read(domain.ProjectChat, ""), "could not be read") {
		t.Fatal("missing project defaulted to a global read")
	}
}
