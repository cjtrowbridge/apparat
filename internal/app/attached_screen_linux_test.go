//go:build linux && !android

// Exercise screen loss and authorization withdrawal on the real private
// client transport. Check local and remote save outcomes separately.
// All cases use synthetic identities and disposable state.
package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestAttachedTerminalScreenRecovery(t *testing.T) {
	for _, scope := range []string{"project", "global"} {
		t.Run(scope, func(t *testing.T) {
			ctx := t.Context()
			n, primary, owner, id, _, dir := meshWorkspace(t)
			display, _ := attachFixture(t, n, displayRoot(t))
			_, project, _ := strings.Cut(id, "/")
			session, err := domain.NewID(time.Now(), nil)
			mustInference(t, err)
			prepareApprovalShell(t, owner, project, session, scope == "global")
			q := domain.WorkspaceRequest{Action: "chat-terminal-screen", Thread: session, ID: session, ProjectID: id}
			if scope == "global" {
				_, err = n.database.TerminalProject(ctx, n.PlanningUser(), session, id)
				mustInference(t, err)
				q.ProjectID = ""
			}
			screen := func() {
				t.Helper()
				v, e := display.ChatTerminal(ctx, q)
				mustInference(t, e)
				if v.Detail != "Running" || scope == "global" && v.Base != id {
					t.Fatal("wrong shell after display refresh")
				}
			}
			screen()
			primary.Keys.Lock()
			lost, e := display.ChatTerminal(ctx, q)
			if !errors.Is(e, domain.ErrUnavailable) || lost.Report != "" || lost.Base != "" {
				t.Fatalf("route outage returned %v, nonempty host %v", e, lost.Base != "")
			}
			backup := addBackupRelay(t, n, owner, n.Personal, dir)
			defer backup.Keys.Lock()
			screen()
			if scope == "global" {
				mustInference(t, owner.p.db.WorkspaceGrant(ctx, project, owner.c.Access.User, "host-account", false))
			} else {
				// The fixture admin retains terminal-view until the checkout is removed.
				mustInference(t, owner.p.db.RemoveProject(ctx, project))
			}
			denied, e := display.ChatTerminal(ctx, q)
			if e == nil || errors.Is(e, domain.ErrUnavailable) || denied.Report != "" || denied.Base != "" {
				t.Fatal("denial exposed a target or became a retryable failure")
			}
		})
	}
}

func TestAttachedDeviceRenameRecovery(t *testing.T) {
	checkRoutedDeviceRename(t, func(n *Runtime) workerControlPages {
		display, _ := attachFixture(t, n, displayRoot(t))
		return display
	})
}

func TestAttachedPagedHistoryHandoff(t *testing.T) {
	ctx := t.Context()
	n, primary, owner, _, _, dir := meshWorkspace(t)
	root := displayRoot(t)
	first, disconnect := attachFixture(t, n, root)
	user := n.Personal.Fingerprint()
	roster := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer}}
	mustInference(t, owner.p.install(ctx, roster))
	// A separate direct client can update the owner during the display outage.
	writer, err := httpapi.OpenWorker(ctx, owner.peer.Address, owner.peer.ID, n.Personal, n.Keys)
	mustInference(t, err)
	model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	start := time.Now().Add(-time.Minute)
	var ids []string
	post := func() {
		t.Helper()
		id, e := domain.NewID(start.Add(time.Duration(len(ids))*time.Second), nil)
		mustInference(t, e)
		q := domain.GlobalRequest{Session: id, Turn: id, Input: "Synthetic history", Title: "Same title", Model: model}
		_, e = writer.Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: q})
		mustInference(t, e)
		ids = append(ids, id)
	}
	for range 33 {
		post()
	}
	selected := ids[0]
	check := func(display *localclient.Personal, title string) {
		t.Helper()
		v, e := display.PlanningDesktopView(ctx, user, selected)
		mustInference(t, e)
		if v.ReadNotice != "" || !v.Acknowledged || v.Session == nil || v.Session.ID != selected || v.Session.Description != title || len(v.Session.Turns) != 1 || v.Session.Turns[0].ID != selected {
			t.Fatal("missing or stale selected transcript")
		}
		seen := map[string]bool{}
		for _, h := range v.Headers {
			if seen[h.ID] || h.Home != owner.peer.ID || h.ID == selected && h.Description != title {
				t.Fatal("duplicate, foreign or stale header")
			}
			seen[h.ID] = true
		}
		if len(seen) != len(ids) {
			t.Fatal("wrong history size", len(seen))
		}
		for _, id := range ids {
			if !seen[id] {
				t.Fatal("lost session across history pages")
			}
		}
	}
	check(first, "Same title")
	primary.Keys.Lock()
	post()
	change := domain.GlobalRequest{Session: selected, Base: "Same title", Title: "Updated remotely"}
	_, err = writer.Inference(ctx, domain.InferenceCommand{Operation: "global-rename", Global: change})
	mustInference(t, err)
	saved, err := first.SavedPlanningView(ctx, user, selected, true)
	mustInference(t, err)
	if saved.Session == nil || saved.Session.Description != change.Base || len(saved.Headers) != 1 || saved.Headers[0].ID != selected {
		t.Fatal("saved view included uncached remote history")
	}
	offline, err := first.PlanningDesktopView(ctx, user, selected)
	mustInference(t, err)
	if offline.ReadNotice == "" || offline.Session == nil || offline.Session.Description != change.Base || len(offline.Headers) != 1 {
		t.Fatal("unreachable owner appeared current or lost the cached selection")
	}
	backup := addBackupRelay(t, n, owner, n.Personal, dir)
	defer backup.Keys.Lock()
	disconnect()
	mustInference(t, n.Personal.Unlock([]byte("test password")))
	second, _ := attachFixture(t, n, root)
	old, err := first.PlanningDesktopView(ctx, user, selected)
	if err == nil || old.Session != nil || len(old.Headers) != 0 {
		t.Fatal("closed display retained personal history")
	}
	check(second, change.Title)
	// Return to the first relay without replacing the new display. A new
	// owner revision distinguishes a live read from the just-saved snapshot.
	backup.Keys.Lock()
	mustInference(t, primary.Keys.Unlock(""))
	post()
	change.Base, change.Title = change.Title, "Restored route"
	_, err = writer.Inference(ctx, domain.InferenceCommand{Operation: "global-rename", Global: change})
	mustInference(t, err)
	check(second, change.Title)
	cached, err := second.SavedPlanningView(ctx, user, selected, true)
	mustInference(t, err)
	if cached.Session == nil || cached.Session.Description != change.Title || len(cached.Headers) != 1 || cached.Headers[0].Description != change.Title {
		t.Fatal("restored owner revision did not reach the saved projection")
	}
	other, err := second.SavedPlanningView(ctx, "foreign", selected, true)
	if err == nil || other.Session != nil || len(other.Headers) != 0 {
		t.Fatal("different owner received saved history")
	}
}

// Stall a runtime reader while an attached display follows the same PTY.
// The next update on release must be the latest screen, never a backlog.
func TestAttachedTerminalSlowReader(t *testing.T) {
	requireMeshTerminal(t)
	n, _, _, id, _, _ := meshWorkspace(t)
	display, _ := attachFixture(t, n, displayRoot(t))
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()
	call := func(action, arg string) {
		t.Helper()
		_, e := n.Workspace(ctx, domain.WorkspaceRequest{ProjectID: id, ID: session, Path: ".", Action: action, Argument: arg})
		mustInference(t, e)
	}
	call("terminal-start", "")
	slow, fast := make(chan string), make(chan string)
	release := make(chan struct{})
	send := func(ch chan string, frame *domain.WorkspaceView) {
		if frame == nil {
			return
		}
		select {
		case ch <- frame.Report:
		case <-ctx.Done():
		}
	}
	next := func(ch chan string) string {
		t.Helper()
		select {
		case report := <-ch:
			return report
		case <-ctx.Done():
			t.Fatal("reader stalled")
			return ""
		}
	}
	wg.Go(func() {
		_ = n.WatchDirectory(ctx, id, ".", session, func(v *domain.WorkspaceView) {
			send(slow, v)
			select {
			case <-release:
			case <-ctx.Done():
			}
		})
	})
	next(slow)
	wg.Go(func() {
		_ = display.WatchDirectory(ctx, id, ".", session, func(v *domain.WorkspaceView) {
			send(fast, v)
		})
	})
	next(fast)
	step := func(i int) {
		t.Helper()
		call("terminal-input", "printf 'screen-%d\\n' $((++seen))\r")
		for !strings.Contains(next(fast), fmt.Sprintf("screen-%d", i)) {
		}
	}
	for i := 1; i <= 5; i++ {
		step(i)
	}
	close(release)
	if !strings.Contains(next(slow), "screen-5") {
		t.Fatal("slow reader received superseded output")
	}
	step(6)
	for !strings.Contains(next(slow), "screen-6") {
	}
	call("terminal-stop", "")
}

func TestAttachedWorkspaceReplyAfterCommit(t *testing.T) {
	checkWorkspaceReply(t, "attached", func(t *testing.T, n *Runtime) (workspaceCall, func()) {
		return attachWorkspace(t, n, displayRoot(t))
	})
}

func TestAttachedLostProjectPostReply(t *testing.T) {
	ctx := t.Context()
	n, _, owner, id, _, _ := meshWorkspace(t)
	first, wait, release := holdMutationReply(t, n)
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	post := domain.WorkspaceRequest{Action: "agent-post", ProjectID: id, Path: ".", Thread: session, ID: session,
		Argument: "Synthetic question", Model: domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}}
	call, cancel := context.WithCancel(ctx)
	defer cancel()
	answer := make(chan error, 1)
	go func() {
		_, err := first.Workspace(call, post)
		answer <- err
	}()
	wait(answer)
	cancel()
	if <-answer == nil {
		t.Fatal("cancelled client received confirmation")
	}
	release()
	display, err := localclient.Attach(ctx, n.config.RootDir)
	mustInference(t, err)
	second, err := display.Unlock(ctx)
	mustInference(t, err)
	read := domain.WorkspaceRequest{Action: "agent-chat", ProjectID: id, Path: ".", Thread: session}
	check := func(state string) {
		t.Helper()
		v, err := second.Workspace(ctx, read)
		mustInference(t, err)
		if v.Base != session || len(v.Choices) != 2 || v.Choices[0].State != "user" || v.Choices[0].ID != session ||
			v.Choices[0].Label != post.Argument || v.Choices[1].State != state || v.Choices[1].ID != session {
			t.Fatal("display did not recover exactly one original turn")
		}
		if state == "assistant" && v.Choices[1].Label != "Synthetic answer" {
			t.Fatal("replay changed the completed reply")
		}
	}
	check("pending")
	_, err = second.Workspace(ctx, post)
	mustInference(t, err)
	conflict := post
	conflict.Argument = "Different question"
	_, err = second.Workspace(ctx, conflict)
	if err == nil {
		t.Fatal("accepted changed input under the same turn ID")
	}
	check("pending")
	_, project, _ := strings.Cut(id, "/")
	work, err := owner.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 1 || work[0].Project != project || work[0].Session != session || work[0].Turn != session ||
		work[0].User != n.Personal.Fingerprint() || work[0].Pool != "Project Pool" {
		t.Fatal("expected one owner work item for the authenticated user")
	}
	_, err = owner.p.runtime.CompleteChatTurn(ctx, project, session, session, "Synthetic answer")
	mustInference(t, err)
	mustInference(t, owner.p.db.CompleteChatWork(ctx, work[0]))
	_, err = second.Workspace(ctx, post)
	mustInference(t, err)
	check("assistant")
	work, err = owner.p.db.ChatWork(ctx)
	mustInference(t, err)
	if len(work) != 0 {
		t.Fatal("replay queued a completed turn again")
	}
}

func TestAttachedLostGlobalPostReply(t *testing.T) {
	ctx := t.Context()
	n, _, owner, _, _, _ := meshWorkspace(t)
	roster := domain.InferenceRoster{Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer}}
	mustInference(t, owner.p.install(ctx, roster))
	first, wait, release := holdMutationReply(t, n)
	user := n.Personal.Fingerprint()
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	post := domain.GlobalRequest{Session: session, Turn: session, Input: "list projects", Title: "Synthetic history",
		Model: domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}}
	call, cancel := context.WithCancel(ctx)
	defer cancel()
	answer := make(chan error, 1)
	go func() {
		answer <- first.SavePlanning(call, user, "global-post", post)
	}()
	wait(answer)
	cancel()
	if <-answer == nil {
		t.Fatal("cancelled display received confirmation")
	}
	release()
	display, err := localclient.Attach(ctx, n.config.RootDir)
	mustInference(t, err)
	second, err := display.Unlock(ctx)
	mustInference(t, err)
	check := func(ack bool) string {
		t.Helper()
		v, err := second.SavedPlanningView(ctx, user, session, true)
		mustInference(t, err)
		if v.Acknowledged != ack || len(v.Headers) != 1 || v.Session == nil || len(v.Session.Turns) != 1 {
			t.Fatal("unexpected local history or acknowledgement", ack)
		}
		turn := v.Session.Turns[0]
		if turn.ID != session || turn.Input != post.Input || (turn.Reply != "") != ack {
			t.Fatal("unexpected turn or reply")
		}
		return turn.Reply
	}
	check(false)
	workers, err := n.database.KnownWorkers(ctx, user)
	mustInference(t, err)
	if len(workers) != 1 || workers[0].Fingerprint != owner.peer.ID {
		t.Fatal("expected the routed registration")
	}
	mustInference(t, n.database.SaveWorkerAccess(ctx, "renamed", workers[0].Address, owner.peer.ID, owner.c.Access))
	mustInference(t, second.SavePlanning(ctx, user, "global-post", post))
	check(false)
	entries, err := n.database.PlanningEntries(ctx, user)
	mustInference(t, err)
	if len(entries) != 1 || entries[0].Received {
		t.Fatal("expected one unacknowledged outbox entry")
	}
	current, clients, _ := n.planningClients(ctx, user)
	if clients[owner.peer.ID] == nil {
		t.Fatal("missing routed owner")
	}
	syncPost := func() {
		n.syncPlanning(ctx, user, entries, current, clients)
		owner.p.applyReceipts(ctx)
		n.syncPlanning(ctx, user, entries, current, clients)
		rows, err := n.database.PlanningEntries(ctx, user)
		mustInference(t, err)
		if len(rows) != 0 {
			t.Fatal("outbox retained the acknowledged entry")
		}
	}
	syncPost()
	reply := check(true)
	syncPost()
	if check(true) != reply {
		t.Fatal("stale retry changed acknowledged history")
	}
}
