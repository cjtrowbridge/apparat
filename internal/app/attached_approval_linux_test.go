//go:build linux && !android

// Recover a pending terminal decision after a relay and display change.
// Real commands emit a single marker in disposable worker terminals.
package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestAttachedTerminalReconnect(t *testing.T) {
	for _, scope := range []string{"project", "global"} {
		t.Run(scope, func(t *testing.T) {
			for _, scenario := range []string{"reply", "approve", "withdraw", "callback", "remember"} {
				t.Run(scenario, func(t *testing.T) {
					checkAttachedDecision(t, scope == "global", scenario)
				})
			}
		})
	}
}

func checkAttachedDecision(t *testing.T, global bool, scenario string) {
	execute := scenario != "reply"
	ctx := t.Context()
	n, primary, owner, id, checkout, dir := meshWorkspace(t)
	root := displayRoot(t)
	first, disconnect := attachFixture(t, n, root)
	_, project, _ := strings.Cut(id, "/")
	user := n.Personal.Fingerprint()
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	server := owner.p.runtime
	address := domain.ChatAddress{Session: session, Turn: session, Project: project}
	clientAddress := domain.ChatAddress{Session: session, Project: id}
	roster := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer}}
	mustInference(t, owner.p.install(ctx, roster))
	command := "pwd"
	bindings := domain.ChatBindings{}
	if execute {
		command = "echo check''ed-marker"
		if global {
			command = "echo checked >> receipt.txt"
		}
		bindings = prepareApprovalShell(t, owner, project, session, global)
	}
	if global {
		address.Project = "global/" + user
		clientAddress.Project = ""
		g := domain.GlobalRequest{Session: session, Turn: session, Input: "Check the terminal", Title: "Fixture", Model: model, TerminalHost: owner.c.Access.Device}
		g.Bindings = domain.ChatBindings{Host: g.TerminalHost, Checkout: "local clone directory", Mode: "host-account"}
		if execute {
			g.Bindings = bindings
		}
		_, err = owner.c.Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: g})
	} else {
		_, err = first.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-post", Bindings: bindings, ProjectID: id, ID: session, Thread: session, Path: ".", Argument: "Check the terminal", Model: model})
	}
	mustInference(t, err)
	chat, err := server.DriveChat(ctx, address, "cluster", queuedProvider{})
	mustInference(t, err)
	job := chat.Turns[0].Steps[0].Job
	clientAddress.Turn = job
	call := domain.ToolCall{ID: "check", Name: "terminal_command", Arguments: `{"explanation":"Check the disposable checkout.","command":"` + command + `","timeout_seconds":"15"}`}
	_, err = server.DeliverChatOutput(ctx, address, job, domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{call}})
	mustInference(t, err)
	_, err = server.DriveChat(ctx, address, "cluster", queuedProvider{})
	mustInference(t, err)
	check := func(client *localclient.Personal) {
		t.Helper()
		var wait *domain.ChatTerminalWait
		if global {
			v, e := client.PlanningDesktopView(ctx, user, session)
			mustInference(t, e)
			if v.Session == nil || len(v.Headers) != 1 || v.Headers[0].ID != session {
				t.Fatal("missing selected session or attached history", v.SyncReason)
			}
			wait = v.Session.TerminalWait()
		} else {
			v, e := client.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-chat", ProjectID: id, Thread: session, Path: "."})
			mustInference(t, e)
			wait = v.TerminalWait
		}
		if wait == nil || wait.CallID != call.ID || wait.Job != job || wait.Command != command || wait.Dispatched {
			t.Fatal("missing or altered pending decision")
		}
	}
	check(first)
	if scenario == "callback" {
		if global {
			_, err = n.database.TerminalProject(ctx, user, session, id)
			mustInference(t, err)
		}
		q := domain.WorkspaceRequest{Action: "chat-terminal-shared-command", Thread: session, ProjectID: clientAddress.Project, ID: job, RelatedRun: session, Path: ".", Argument: command, Decision: &domain.TerminalDecision{Kind: "approve"}, Approved: true, Deadline: time.Now().Add(30 * time.Second)}
		_, err = first.ChatTerminal(ctx, q)
		mustInference(t, err)
		primary.Keys.Lock()
		n.reconcileTerminalCallbacks(ctx)
		items, e := n.database.TerminalCallbacks(ctx, user)
		mustInference(t, e)
		if len(items) != 1 || items[0].ID != job {
			t.Fatal("lost callback without a route")
		}
		backup := addBackupRelay(t, n, owner, n.Personal, dir)
		defer backup.Keys.Lock()
		disconnect()
		n.reconcileTerminalCallbacks(ctx)
		locked, err := n.database.TerminalCallbacks(ctx, user)
		mustInference(t, err)
		if len(locked) != 1 || locked[0].ID != job || n.PlanningUser() != "" {
			t.Fatal("detached session consumed the callback")
		}
		mustInference(t, n.Personal.Unlock([]byte("test password")))
		attachFixture(t, n, root)
		checkCallbackRecovery(t, n, owner, address, items[0], checkout, global)
		return
	}
	primary.Keys.Lock()
	deny := domain.TerminalDecision{Kind: "reply", Reply: "Use the project checkout instead."}
	err = first.DecideChatTerminal(ctx, clientAddress, call.ID, deny)
	if err == nil {
		t.Fatal("decision acknowledged with no available route")
	}
	backup := addBackupRelay(t, n, owner, n.Personal, dir)
	defer backup.Keys.Lock()
	disconnect()
	mustInference(t, n.Personal.Unlock([]byte("test password")))
	second, _ := attachFixture(t, n, root)
	check(second)
	approve := domain.TerminalDecision{Kind: "approve"}
	err = first.DecideChatTerminal(ctx, clientAddress, call.ID, approve)
	if err == nil {
		t.Fatal("old display lease accepted")
	}
	if execute {
		if scenario == "remember" {
			approve.Kind = "always"
		}
		for range 2 {
			mustInference(t, second.DecideChatTerminal(ctx, clientAddress, call.ID, approve))
		}
		err = second.DecideChatTerminal(ctx, clientAddress, call.ID, deny)
		if err == nil {
			t.Fatal("late denial replaced approval")
		}
		withdraw := scenario == "withdraw"
		if withdraw {
			owner.c = withdrawApproval(t, n, owner)
		}
		checkApprovedCommand(t, owner, address, checkout, n.ChatTerminalDevice(), global, withdraw, approve.Kind)
		if scenario == "remember" {
			next, e := server.DriveChat(ctx, address, "cluster", queuedProvider{})
			mustInference(t, e)
			next = finishToolReview(t, server, address, next, "The command exited successfully.")
			nextJob := next.Turns[0].PendingJob()
			if nextJob == "" || nextJob == job {
				t.Fatal("missing second job")
			}
			call.ID = "repeat"
			_, e = server.DeliverChatOutput(ctx, address, nextJob, domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{call}})
			mustInference(t, e)
			_, e = server.DriveChat(ctx, address, "cluster", queuedProvider{})
			mustInference(t, e)
			pending, e := server.Chat(ctx, address.Project, session)
			mustInference(t, e)
			wait := pending.TerminalWait()
			if wait == nil || wait.CallID != call.ID || wait.Job != nextJob || wait.Controller != n.ChatTerminalDevice() || wait.Terminal != session {
				t.Fatalf("bad repeat target, wait present %t", wait != nil)
			}
			clientAddress.Turn = nextJob
			approve.Kind = "automatic"
			for range 2 {
				mustInference(t, second.DecideChatTerminal(ctx, clientAddress, call.ID, approve))
			}
			checkApprovedCommand(t, owner, address, checkout, n.ChatTerminalDevice(), global, false, approve.Kind)
		}
		return
	}
	mustInference(t, second.DecideChatTerminal(ctx, clientAddress, call.ID, deny))
	err = second.DecideChatTerminal(ctx, clientAddress, call.ID, approve)
	if err == nil {
		t.Fatal("late approval overwrote denial")
	}
	chat, err = server.DriveChat(ctx, address, "cluster", queuedProvider{})
	mustInference(t, err)
	step := chat.Turns[0].Steps[0]
	if chat.TerminalWait() != nil || len(step.Results) != 1 || step.Decision == nil || *step.Decision != deny {
		t.Fatal("terminal decision did not resolve once")
	}
}

func prepareApprovalShell(t *testing.T, owner inferenceFixture, project, session string, global bool) domain.ChatBindings {
	t.Helper()
	ctx := t.Context()
	access := owner.c.Access
	root := filepath.Join(owner.p.runtime.config.RootDir, "terminal")
	prefix, mode := "chat-terminal-", "isolated"
	grants := []string{"terminal-view", "terminal-control"}
	if global {
		prefix, mode = "global-chat-terminal-", "host-account"
		root = filepath.Join(root+"-host-account", access.Device)
		grants = append(grants, "host-account")
	} else {
		requireMeshTerminal(t)
	}
	for _, grant := range grants {
		mustInference(t, owner.p.db.WorkspaceGrant(ctx, project, access.User, grant, true))
	}
	q := domain.WorkspaceRequest{ProjectID: project, ID: session, Thread: session, Path: ".", Action: prefix + "start"}
	_, err := owner.c.Workspace(ctx, q)
	mustInference(t, err)
	q.Action, q.Argument = prefix+"permission-set", "always-ask"
	_, err = owner.c.Workspace(ctx, q)
	mustInference(t, err)
	ready := filepath.Join(root, project, access.User, "chats", session, session, "integration", "ready")
	end := time.Now().Add(5 * time.Second)
	for time.Now().Before(end) {
		data, _ := os.ReadFile(ready)
		if len(data) > 0 {
			return domain.ChatBindings{Host: owner.peer.ID, Checkout: project, Terminal: session, Mode: mode, Permission: "always-ask"}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("fixture terminal did not reach prompt")
	return domain.ChatBindings{}
}

func checkApprovedCommand(t *testing.T, owner inferenceFixture, a domain.ChatAddress, checkout, approver string, global, withdraw bool, kind string) {
	t.Helper()
	n := owner.p.runtime
	ctx := t.Context()
	pool := "Project Pool"
	if global {
		pool = "Chat Pool"
	}
	work := persistence.ChatWork{ChatAddress: a, User: owner.c.Access.User, Pool: pool}
	s, err := n.Chat(ctx, a.Project, a.Session)
	mustInference(t, err)
	pending := s.TerminalWait()
	if pending == nil || pending.Approver != approver {
		t.Fatal("wrong approver")
	}
	end := time.Now().Add(8 * time.Second)
	for s.TerminalWait() != nil && time.Now().Before(end) {
		n.driveApprovedTerminal(ctx, work, s)
		s, err = n.Chat(ctx, a.Project, a.Session)
		mustInference(t, err)
		time.Sleep(20 * time.Millisecond)
	}
	steps := s.Turns[0].Steps
	step := steps[len(steps)-1]
	if len(step.Results) != 1 || step.Results[0].IsError != withdraw || step.Results[0].CallID != pending.CallID || step.Decision == nil || step.Decision.Kind != kind || s.TerminalWait() != nil {
		t.Fatal("unexpected terminal result or decision after handoff")
	}
	count := 1
	if kind == "automatic" {
		count = 2
		if len(steps) != 2 || steps[0].Decision == nil || steps[0].Decision.Kind != "always" || len(steps[0].Results) != 1 || steps[0].Job == step.Job {
			t.Fatal("first receipt replaced")
		}
	}
	if withdraw {
		count = 0
	}
	checkShellMarker(t, owner, a, checkout, global, count)
}
func checkShellMarker(t *testing.T, owner inferenceFixture, a domain.ChatAddress, checkout string, global bool, expected int) {
	t.Helper()
	ctx := t.Context()
	n := owner.p.runtime
	if !global {
		q := domain.WorkspaceRequest{Action: "chat-terminal-screen", ProjectID: a.Project, Path: ".", Thread: a.Session, ID: a.Session}
		screen, e := n.ownerTerminal(ctx, owner.c.Access, q)
		mustInference(t, e)
		if strings.Count(screen.Report, "checked-marker") != expected {
			t.Fatal("unexpected marker count in the isolated shell")
		}
		return
	}
	data, err := os.ReadFile(filepath.Join(checkout, "receipt.txt"))
	if expected == 0 {
		if !os.IsNotExist(err) {
			t.Fatal("withdrawn command touched checkout")
		}
		return
	}
	mustInference(t, err)
	if string(data) != strings.Repeat("checked\n", expected) {
		t.Fatal("unexpected marker count in the host checkout")
	}
}

// A second installation of the same disposable identity withdraws the
// approving device after the decision commits and before the worker resumes.
func withdrawApproval(t *testing.T, n *Runtime, owner inferenceFixture) *httpapi.WorkerClient {
	t.Helper()
	ctx := t.Context()
	pin := owner.peer.ID
	a := owner.c.Access
	admin, err := httpapi.OpenWorker(ctx, owner.peer.Address, pin, n.Personal, n.Keys)
	mustInference(t, err)
	handoff := identity.PolicyEdit{Cluster: a.Cluster, ID: "handoff", Kind: "order_on_worker", Target: pin, Value: a.User, Service: a.Device}
	_, err = admin.ChangePolicy(ctx, n.Personal, n.Keys, handoff, "")
	mustInference(t, err)
	key := fixtureDevice(t)
	second, err := httpapi.OpenWorker(ctx, owner.peer.Address, pin, n.Personal, key)
	mustInference(t, err)
	v, err := second.Governance(ctx)
	mustInference(t, err)
	edit := identity.PolicyEdit{Cluster: a.Cluster, ID: "withdraw", Kind: "revoke_device", Target: a.Device, Epoch: &v.Epoch, Base: v.Head.Revision}
	_, err = second.ChangePolicy(ctx, n.Personal, key, edit, v.Head.Hash)
	mustInference(t, err)
	_, err = admin.Governance(ctx)
	if err == nil {
		t.Fatal("revoked approver still admitted")
	}
	return second
}

func checkCallbackRecovery(t *testing.T, n *Runtime, owner inferenceFixture, a domain.ChatAddress, item persistence.TerminalCallback, checkout string, global bool) {
	t.Helper()
	ctx := t.Context()
	user := n.PlanningUser()
	for replay := range 2 {
		if replay == 1 {
			n.finishTerminalCallback(ctx, user, item)
		}
		end := time.Now().Add(10 * time.Second)
		for {
			n.reconcileTerminalCallbacks(ctx)
			if global {
				n.syncPersonalPlanning(ctx)
			}
			items, err := n.database.TerminalCallbacks(ctx, user)
			mustInference(t, err)
			entries, err := n.database.PlanningEntries(ctx, user)
			mustInference(t, err)
			if len(items) == 0 && len(entries) == 0 {
				break
			}
			if time.Now().After(end) {
				t.Fatal("pending callbacks or planning entries", len(items), len(entries))
			}
			time.Sleep(30 * time.Millisecond)
		}
		s, err := owner.p.runtime.Chat(ctx, a.Project, a.Session)
		mustInference(t, err)
		step := s.Turns[0].Steps[0]
		if len(step.Results) != 1 || step.Results[0].CallID != "check" || step.Results[0].IsError || step.Decision == nil || step.Decision.Kind != "approve" || s.TerminalWait() != nil {
			t.Fatal("lost command completion after reconnect", replay)
		}
		checkShellMarker(t, owner, a, checkout, global, 1)
	}
}
