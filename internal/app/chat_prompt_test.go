// Checks byte-stable priming, legacy reconstruction and repository instruction selection.
// These fixtures exercise request construction without a model or persistent KV backend.
package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestChatPrimingPrefix(t *testing.T) {
	dir := t.TempDir()
	read := func() string {
		t.Helper()
		policy, err := readChatInstructions(dir)
		if err != nil {
			t.Fatal(err)
		}
		return policy
	}
	if read() != "" {
		t.Fatal("unexpected project instructions")
	}
	for _, name := range []string{"agents.md", "AGENTS.md"} {
		err := os.WriteFile(filepath.Join(dir, name), []byte("Follow "+name), 0600)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(read(), "Follow "+name) {
			t.Fatal("missing policy", name)
		}
	}
	session := domain.ChatSession{}
	build := func(route, job, policy string, legacy bool) domain.ChatRequest {
		t.Helper()
		p, err := chatPacket(domain.ChatAddress{}, route, job, session, policy, legacy)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	first := build("cluster", "first", read(), false)
	second := build("cluster", "second", read(), false)
	if first.System != second.System || !strings.HasSuffix(first.System, primeInstruction) ||
		!strings.Contains(first.System, "Follow AGENTS.md") || strings.Contains(first.System, "Follow agents.md") {
		t.Fatal("unstable or incomplete project prefix")
	}
	if first.Messages[0].Text != domain.ChatReadyReply || len(first.Tools) != len(chatTools) {
		t.Fatal("incomplete primed request")
	}
	legacy := build("one", "old", "", true)
	if len(legacy.Messages) != 0 || strings.Contains(legacy.System, primeInstruction) {
		t.Fatal("legacy request changed")
	}
}

func TestPermissionProfilesInBothChatPrompts(t *testing.T) {
	for _, project := range []string{"global/test", "project"} {
		packet, err := chatPacket(domain.ChatAddress{Project: project}, "cluster", "fixture", domain.ChatSession{}, "", false)
		if err != nil {
			t.Fatal(err)
		}
		for _, rule := range []string{"Read-Only allows terminal_screen", "Always Ask lets the user approve or deny", "Yolo automatically permits", "Ask them to select Always Ask", "Changing profiles does not grant host-account access", "call knowledge alone first", "Wait for the article before answering", "knowledge/apparat/networking/troubleshooting", "knowledge/apparat/nodes/troubleshooting", "direct-hash-text leases or pool assignments read knowledge/apparat/queues.", "knowledge/apparat/queues/recovery", "Reconcile the original job ID"} {
			if !strings.Contains(packet.System, rule) {
				t.Fatalf("%s prompt missing %q", project, rule)
			}
		}
	}
}

// A changed digest requires an intentional cache-prefix migration.
func TestSharedChatPrefixFingerprint(t *testing.T) {
	p := domain.ChatRequest{Route: "cluster"}
	p.System = chatSystem(&p, "", false)
	prefix, err := json.Marshal([]any{p.System, p.Tools, domain.ChatReadyReply})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("shared system, tools and ready reply use %d JSON bytes", len(prefix))
	got := fmt.Sprintf("%x", sha256.Sum256(prefix))
	if got != "1deacd23d399ba9dd1b244b061253ef1332ddf3dc80976a939376298d7e558fa" {
		t.Fatalf("shared prefix changed: %s", got)
	}
}

func TestToolsRequireExplanation(t *testing.T) {
	for _, tool := range chatTools {
		var schema struct{ Required []string }
		err := json.Unmarshal(tool.declaration().Parameters, &schema)
		if err != nil || len(schema.Required) < 1 || schema.Required[0] != "explanation" {
			t.Fatal(tool.name, schema)
		}
		for _, raw := range []string{"{}", `{"explanation":"  "}`, `{"explanation":"one","explanation":"two"}`} {
			_, valid := tool.arguments(raw)
			if valid {
				t.Fatal(tool.name, "accepted missing or ambiguous explanation")
			}
		}
	}
}

// This replay contains synthetic IDs and tool receipts. An optional local model can answer
// the packet for human review; model-requested tools are never executed by this fixture.
func TestGlobalShellPlacement(t *testing.T) {
	gui := strings.Repeat("A", 43)
	writer := strings.Repeat("B", 42) + "A"
	executor := strings.Repeat("C", 42) + "A"
	session := domain.ChatSession{ChatHeader: domain.ChatHeader{Scope: domain.GlobalChat, Home: writer, TerminalHost: gui, Bindings: domain.ChatBindings{Sender: gui, Host: gui, Checkout: "local clone directory", Mode: "host-account"}}}
	turn := domain.ChatTurn{Input: "I want to set up apparatd on two new hosts. Use the existing project called steam-machine as a reference. What does the terminal survey establish, and what is the next useful step?"}
	receipt := func(name, args, content string) {
		id := fmt.Sprint(len(turn.Steps))
		turn.Steps = append(turn.Steps, domain.ChatStep{Output: &domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{{ID: id, Name: name, Arguments: args}}}, Results: []domain.ToolResult{{CallID: id, Name: name, Content: content}}})
	}
	receipt("projects", `{"explanation":"Identify the registered checkout owner."}`, `{"projects":[{"name":"steam-machine","owner":"`+writer+`"}]}`)
	receipt("terminal_open", `{"explanation":"Recover the ended shell."}`, "Opened a fresh shell on the selected host. Host account. The terminal is running.")
	receipt("terminal_command", `{"command":"pwd; ls -A; command -v apparatd","timeout_seconds":"10","explanation":"Inspect the current checkout."}`, "Exited 1\n/home/fixture/apparat/data/repos\n")
	session.Turns = []domain.ChatTurn{turn}
	n := &Runtime{}
	packet, err := n.chatPacket(t.Context(), domain.ChatAddress{Project: "global/" + gui}, "cluster", "fixture", session, false)
	if err != nil {
		t.Fatal(err)
	}
	before := packet.System
	packet = executorPacket(packet, executor)
	for _, fact := range []string{roleMap, "no selected worker checkout", `"selected_terminal_host":"` + gui + `"`, `"transcript_writer":"` + writer + `"`, `"inference_executor":"` + executor + `"`, `"last_observed_shell_mode":"host-account"`} {
		if !strings.Contains(packet.System, fact) {
			t.Fatal("missing role or binding", fact)
		}
	}
	if !strings.Contains(before, `"inference_executor":"unknown"`) {
		t.Fatal("claimed executor before dispatch")
	}
	model := os.Getenv("APPARAT_ROLE_TEST_MODEL")
	if model == "" {
		return
	}
	provider, err := chatprovider.NewCompletions(os.Getenv("APPARAT_ROLE_TEST_ENDPOINT"), model, "")
	if err != nil {
		t.Fatal(err)
	}
	reply, err := provider.Dispatch(t.Context(), packet)
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil || reply.Finish != "stop" || strings.TrimSpace(reply.Text) == "" || len(reply.Calls) != 0 {
		t.Fatal("expected a scoped answer from the existing receipts", reply)
	}
	t.Log(reply.Text)
}

// Optional smoke test of the production review packet with synthetic, scoped evidence.
func TestToolTakeawayModel(t *testing.T) {
	model := os.Getenv("APPARAT_TAKEAWAY_TEST_MODEL")
	if model == "" {
		t.Skip("optional installed model")
	}
	step := domain.ChatStep{Output: &domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{
		{ID: "lookup", Name: "projects", Arguments: `{"project":"Cedar","explanation":"Identify the registered checkout owner before deciding which node to inspect."}`},
		{ID: "screen", Name: "terminal_screen", Arguments: `{"explanation":"Find out whether this shell is ready for the planned inspection."}`},
	}}, Results: []domain.ToolResult{
		{CallID: "lookup", Name: "projects", Content: `{"projects":[{"name":"Cedar","owner":"node-B"}]}`},
		{CallID: "screen", Name: "terminal_screen", Content: "Ended. Last visible prompt: $"},
	}}
	session := domain.ChatSession{Turns: []domain.ChatTurn{{Input: "Where should I inspect Cedar, and is the terminal ready?", Model: domain.ModelRef{Provider: "ollama", Name: model}}}}
	q := takeawayPacket(domain.ChatAddress{}, "cluster", "fixture", session, step)
	provider, err := chatprovider.NewCompletions(os.Getenv("APPARAT_TAKEAWAY_TEST_ENDPOINT"), model, "")
	if err != nil {
		t.Fatal(err)
	}
	out, err := provider.Dispatch(t.Context(), q)
	if err != nil || out == nil {
		t.Fatal("model returned no review", err)
	}
	applyTakeaways(&step, q.Job, *out)
	for _, call := range step.Output.Calls {
		if call.Takeaway == "" {
			t.Fatal("missing takeaway", call.ID)
		}
		t.Log(call.Name, call.Takeaway)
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
