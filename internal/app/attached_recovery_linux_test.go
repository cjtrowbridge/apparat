//go:build linux && !android

// Drive the real local display protocol around a disposable routed console.
// Only the native dialog response is supplied by the fixture.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
)

func displayRoot(t *testing.T) string {
	t.Helper()
	root, err := os.MkdirTemp("", "app-view-")
	mustInference(t, err)
	t.Cleanup(func() {
		_ = os.RemoveAll(root)
	})
	return root
}

func attachFixture(t *testing.T, n *Runtime, root string) (*localclient.Personal, func()) {
	t.Helper()
	ctx := t.Context()
	n.config.DesktopService = true
	n.config.RootDir = root
	f := &fixtureConsent{Runtime: n}
	server, err := localclient.Publish(ctx, root, realDisplay{n, f})
	mustInference(t, err)
	t.Cleanup(server.Close)
	client, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	_, err = client.Unlock(ctx)
	if err == nil {
		t.Fatal("replacement service inherited display approval")
	}
	f.approved.Store(true)
	lease, err := client.Unlock(ctx)
	mustInference(t, err)
	return lease, server.Close
}

func TestAttachedMeshSaveRecovery(t *testing.T) {
	checkMeshWorkspaceSave(t, true)
}

type workspaceCall func(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)

func workspaceConnection(t *testing.T, n *Runtime, attached bool, root string) (workspaceCall, func()) {
	t.Helper()
	if !attached {
		return n.Workspace, func() {}
	}
	if n.Personal.Fingerprint() == "" {
		mustInference(t, n.Personal.Unlock([]byte("test password")))
	}
	client, closeClient := attachFixture(t, n, root)
	return client.Workspace, closeClient
}

func TestMeshWorkspaceSaveRecovery(t *testing.T) {
	checkMeshWorkspaceSave(t, false)
}

func checkMeshWorkspaceSave(t *testing.T, attached bool) {
	n, relay, owner, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	clientPath := filepath.Join(displayRoot(t), "reader.db")
	open := func() *Runtime {
		db, err := persistence.Open(ctx, clientPath)
		mustInference(t, err)
		mustInference(t, db.Migrate(ctx))
		t.Cleanup(func() {
			_ = db.Close()
		})
		client := &Runtime{database: db, Personal: n.Personal, Keys: n.Keys}
		client.mesh.fixture = n.mesh.fixture
		return client
	}
	n = open()
	mustInference(t, n.database.SaveWorkerAccess(ctx, "owner", "127.0.0.1:1", owner.peer.ID, owner.c.Access))
	for peer := range n.mesh.fixture {
		mustInference(t, n.database.RememberGUIPeer(ctx, n.Personal.Fingerprint(), domain.PoolDevice{ID: peer, Host: "relay"}))
	}
	file := filepath.Join(root, "marker")
	mustInference(t, os.WriteFile(file, []byte("initial"), 0600))
	read := domain.WorkspaceRequest{ProjectID: id, Path: "marker", Action: "read"}
	workspace, closeClient := workspaceConnection(t, n, attached, filepath.Dir(clientPath))
	first, err := workspace(ctx, read)
	mustInference(t, err)
	if first.Text != "initial" || first.ReadOnly {
		t.Fatal("wrong initial read")
	}
	operation, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	save := domain.WorkspaceRequest{ProjectID: id, Path: read.Path, Base: first.Base, ID: operation, Text: strings.Repeat("&", domain.WorkspaceTextLimit-4) + "🌐", Action: "save"}
	relay.Keys.Lock()
	_, err = workspace(ctx, save)
	if err == nil {
		t.Fatal("saved without a route")
	}
	data, err := os.ReadFile(file)
	mustInference(t, err)
	if string(data) != "initial" {
		t.Fatal("failed save mutated owner checkout")
	}
	tooLarge := save
	tooLarge.Text += "x"
	tooLarge.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	mustInference(t, relay.Keys.Unlock(""))
	_, err = workspace(ctx, tooLarge)
	if err == nil {
		t.Fatal("oversize edit accepted")
	}
	data, err = os.ReadFile(file)
	mustInference(t, err)
	if string(data) != "initial" {
		t.Fatal("oversize edit changed the checkout")
	}
	closeClient()
	mustInference(t, n.database.Close())
	n = open()
	old := workspace
	workspace, _ = workspaceConnection(t, n, attached, filepath.Dir(clientPath))
	if attached {
		_, err = old(ctx, save)
		if err == nil {
			t.Fatal("retired desktop session saved pending edit")
		}
	}
	base, body, pending, found, err := n.database.RemoteDraft(ctx, n.Personal.Fingerprint(), id, read.Path)
	mustInference(t, err)
	if !found || base != first.Base || body != save.Text || pending != operation {
		t.Fatal("pending edit changed across rejection and reopen")
	}
	draft, err := workspace(ctx, read)
	mustInference(t, err)
	if draft.Text != save.Text || !draft.Editing {
		t.Fatal("lost the local draft")
	}
	retry := save
	retry.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = workspace(ctx, retry)
	mustInference(t, err)
	_, _, _, found, err = n.database.RemoteDraft(ctx, n.Personal.Fingerprint(), id, read.Path)
	mustInference(t, err)
	if found {
		t.Fatal("completed edit remained pending")
	}
	data, err = os.ReadFile(file)
	mustInference(t, err)
	if string(data) != save.Text {
		t.Fatal("owner did not receive edit")
	}
	mustInference(t, os.WriteFile(file, []byte("later"), 0600))
	_, project, _ := strings.Cut(id, "/")
	save.ProjectID = project
	_, err = owner.c.Workspace(ctx, save)
	mustInference(t, err)
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = owner.c.Workspace(ctx, save)
	if !errors.Is(err, httpapi.ErrWorkspaceConflict) {
		t.Fatal("new operation with stale base did not conflict")
	}
	current, err := workspace(ctx, read)
	mustInference(t, err)
	if current.Text != "later" {
		t.Fatal("retry overwrote later edit or returned stale text")
	}
	save.ProjectID = id
	save.Base = current.Base
	save.Text = first.Text
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = workspace(ctx, save)
	mustInference(t, err)
	data, err = os.ReadFile(file)
	mustInference(t, err)
	if string(data) != first.Text {
		t.Fatal("reversible edit failed")
	}
}

// Use the real history and directory methods, not the consent fixture's
// canned responses used for transport tests.
type realDisplay struct {
	*Runtime
	dialog *fixtureConsent
}

func (d realDisplay) BeginDesktopSession(ctx context.Context, pid int) (string, func(), error) {
	return d.dialog.BeginDesktopSession(ctx, pid)
}

func TestAttachedTerminalReconnect(t *testing.T) {
	for _, scope := range []string{"project", "global"} {
		t.Run(scope, func(t *testing.T) {
			checkAttachedDecision(t, scope == "global")
		})
	}
}

func checkAttachedDecision(t *testing.T, global bool) {
	t.Helper()
	ctx := t.Context()
	n, primary, owner, id, _, dir := meshWorkspace(t)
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
	if global {
		address.Project = "global/" + user
		clientAddress.Project = ""
		g := domain.GlobalRequest{Session: session, Turn: session, Input: "Check the terminal", Title: "Fixture", Model: model, TerminalHost: owner.c.Access.Device}
		g.Bindings = domain.ChatBindings{Host: g.TerminalHost, Checkout: "local clone directory", Mode: "host-account"}
		_, err = owner.c.Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: g})
	} else {
		_, err = first.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-post", ProjectID: id, ID: session, Thread: session, Path: ".", Argument: "Check the terminal", Model: model})
	}
	mustInference(t, err)
	chat, err := server.DriveChat(ctx, address, "cluster", queuedProvider{})
	mustInference(t, err)
	job := chat.Turns[0].Steps[0].Job
	clientAddress.Turn = job
	call := domain.ToolCall{ID: "check", Name: "terminal_command", Arguments: `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"15"}`}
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
		if wait == nil || wait.CallID != call.ID || wait.Job != job || wait.Command != "pwd" || wait.Dispatched {
			t.Fatal("missing or altered pending decision")
		}
	}
	check(first)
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

func TestAttachedDraftLock(t *testing.T) {
	checkDraftAccessLoss(t, false)
}

func TestAttachedDraftExpiry(t *testing.T) {
	if os.Getenv("APPARAT_TEST_DISPLAY_EXPIRY") != "1" {
		t.Skip("optional 30-minute display lease")
	}
	checkDraftAccessLoss(t, true)
}

func checkDraftAccessLoss(t *testing.T, timed bool) {
	t.Helper()
	n, _, _, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	path := filepath.Join(root, "marker")
	mustInference(t, os.WriteFile(path, []byte("initial"), 0600))
	n.config.DesktopService = true
	n.config.RootDir = displayRoot(t)
	f := &fixtureConsent{Runtime: n}
	server, err := localclient.Publish(ctx, n.config.RootDir, realDisplay{n, f})
	mustInference(t, err)
	defer server.Close()
	display, err := localclient.Attach(ctx, n.config.RootDir)
	mustInference(t, err)
	f.approved.Store(true)
	started := time.Now()
	first, err := display.Unlock(ctx)
	mustInference(t, err)
	read := domain.WorkspaceRequest{ProjectID: id, Path: "marker", Action: "read"}
	file, err := first.Workspace(ctx, read)
	mustInference(t, err)
	draft := domain.WorkspaceRequest{ProjectID: id, Path: read.Path, Action: "draft", Base: file.Base, Text: "unsaved"}
	_, err = first.Workspace(ctx, draft)
	mustInference(t, err)
	f.approved.Store(false)
	wait := 5 * time.Second
	if timed {
		wait = 31 * time.Minute
		t.Log("draft stored, waiting for real display expiry")
	} else {
		n.Personal.Lock()
	}
	select {
	case <-first.Context().Done():
	case <-time.After(wait):
		t.Fatal("display remained active")
	}
	if timed {
		elapsed := time.Since(started)
		t.Log("display disconnected after", elapsed)
		if elapsed < 30*time.Minute || elapsed > 31*time.Minute {
			t.Fatal("unexpected display lifetime")
		}
	}
	mustInference(t, n.Personal.Unlock([]byte("test password")))
	_, err = display.Unlock(ctx)
	if err == nil {
		t.Fatal("display recovered without fresh consent")
	}
	f.approved.Store(true)
	next, err := display.Unlock(ctx)
	mustInference(t, err)
	save := draft
	save.Action = "save"
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = first.Workspace(ctx, save)
	if !errors.Is(err, localclient.ErrPeer) {
		t.Fatal("old display recovered access")
	}
	got, err := next.Workspace(ctx, read)
	mustInference(t, err)
	data, err := os.ReadFile(path)
	mustInference(t, err)
	if got.Text != draft.Text || got.Base != draft.Base || string(data) != "initial" {
		t.Fatal("lock lost the edit or changed the checkout")
	}
}
