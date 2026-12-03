// Exercises a phone decision against the session writer and a separate terminal host.
// The desktop starts the Bash shell, then drops out before the phone answers.
package app

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func checkWorkerApprovalHandoff(t *testing.T, nodes []inferenceFixture, user *identity.Personal) {
	if runtime.GOOS != "linux" {
		return
	}
	ctx := t.Context()
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	writer, host := nodes[0], nodes[1]
	if writer.p.votingRoster().GlobalWriter(user.Fingerprint(), session) != writer.p.self {
		writer, host = host, writer
	}
	project, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	dir := t.TempDir()
	host.p.runtime.config.RootDir = t.TempDir()
	t.Cleanup(host.p.runtime.terminals.Close)
	mustInference(t, host.p.db.RegisterProject(ctx, domain.Project{ID: project, Name: "Fixture", Location: dir}))
	for _, grant := range []string{"terminal-view", "terminal-control", "host-account"} {
		mustInference(t, host.p.db.WorkspaceGrant(ctx, project, user.Fingerprint(), grant, true))
	}
	term := domain.WorkspaceRequest{Action: "global-chat-terminal-start", ProjectID: project, ID: session, Thread: session, Path: "."}
	_, err = host.c.Workspace(ctx, term)
	mustInference(t, err)
	term.Action, term.Argument = "global-chat-terminal-permission-set", "always-ask"
	_, err = host.c.Workspace(ctx, term)
	mustInference(t, err)
	access := host.c.Access
	ready := filepath.Join(host.p.runtime.config.RootDir, "terminal-host-account", access.Device, project, access.User, "chats", session, session, "integration", "ready")
	deadline := time.Now().Add(4 * time.Second)
	for {
		data, _ := os.ReadFile(ready)
		if len(data) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("terminal did not reach prompt")
		}
		time.Sleep(10 * time.Millisecond)
	}
	address := domain.ChatAddress{Project: "global/" + access.User, Session: session, Turn: session}
	g := domain.GlobalRequest{Session: session, Turn: session, Title: "Handoff", Input: "Check this terminal", TerminalHost: access.Device, Model: domain.ModelRef{Provider: "ollama", Name: "fixture"}, Bindings: domain.ChatBindings{Host: host.p.self, Checkout: project, Terminal: session, Mode: "host-account", Permission: "always-ask"}}
	_, err = writer.c.Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: g})
	mustInference(t, err)
	n := writer.p.runtime
	s, err := n.DriveChat(ctx, address, "cluster", queuedProvider{})
	mustInference(t, err)
	job := s.Turns[0].Steps[0].Job
	call := domain.ToolCall{ID: "handoff", Name: "terminal_command", Arguments: `{"explanation":"Record a single marker in the temporary test checkout.","command":"echo checked >> receipt.txt","timeout_seconds":"10"}`}
	_, err = n.DeliverChatOutput(ctx, address, job, domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{call}})
	mustInference(t, err)
	_, err = n.DriveChat(ctx, address, "cluster", queuedProvider{})
	mustInference(t, err)
	phone := fixtureDevice(t)
	viewer, err := httpapi.OpenWorker(ctx, writer.peer.Address, writer.p.self, user, phone)
	mustInference(t, err)
	view, err := viewer.Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: g})
	mustInference(t, err)
	wait := view.Artifact.Session.TerminalWait()
	if wait == nil || wait.Job != job {
		t.Fatal("new viewer missed pending approval")
	}
	choice := domain.InferenceCommand{Operation: "global-terminal-decide", Global: domain.GlobalRequest{Session: session, Turn: job, Input: wait.CallID, Decision: &domain.TerminalDecision{Kind: "approve"}}}
	view, err = viewer.Inference(ctx, choice)
	mustInference(t, err)
	s = view.Artifact.Session
	_, err = viewer.Inference(ctx, choice)
	mustInference(t, err)
	choice.Global.Decision = &domain.TerminalDecision{Kind: "deny"}
	_, err = writer.c.Inference(ctx, choice)
	if err == nil {
		t.Fatal("late denial replaced approval")
	}
	mustInference(t, host.p.receiveGlobal(ctx, writer.p.self, view.Artifact))
	work := persistence.ChatWork{ChatAddress: address, User: access.User, Pool: "Chat Pool"}
	deadline = time.Now().Add(5 * time.Second)
	for s.TerminalWait() != nil && time.Now().Before(deadline) {
		n.driveApprovedTerminal(ctx, work, s)
		s, err = n.Chat(ctx, address.Project, session)
		mustInference(t, err)
		time.Sleep(20 * time.Millisecond)
	}
	step := s.Turns[0].Steps[0]
	if len(step.Results) != 1 || step.Results[0].IsError {
		t.Fatalf("missing successful receipt: %+v", step.Results)
	}
	data, err := os.ReadFile(filepath.Join(dir, "receipt.txt"))
	mustInference(t, err)
	if string(data) != "checked\n" {
		t.Fatal("command executed more than once")
	}
}

// A simulated provider stays blocked until its context is cancelled by the owner.
type blockingProvider chan struct{}

func (p blockingProvider) Dispatch(ctx context.Context, _ domain.ChatRequest) (*domain.ChatOutput, error) {
	close(p)
	<-ctx.Done()
	return nil, ctx.Err()
}
