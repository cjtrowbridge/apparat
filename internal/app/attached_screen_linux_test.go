//go:build linux && !android

// Exercise screen loss and authorization withdrawal on the real private
// client transport. Check local and remote save outcomes separately.
// All cases use synthetic identities and disposable state.
package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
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

// Drop or delay the first response bytes after the fixture file changes. The
// connection carries TLS throughout and no request content is inspected.
type lostSaveReply struct {
	net.Conn
	file    string
	dropped *atomic.Bool
	hold    chan struct{}
	resume  chan struct{}
}

func (c *lostSaveReply) Read(buf []byte) (int, error) {
	n, err := c.Conn.Read(buf)
	if n > 0 {
		data, e := os.ReadFile(c.file)
		if e == nil && string(data) == "applied" {
			if c.hold != nil {
				if c.dropped.CompareAndSwap(false, true) {
					close(c.hold)
					<-c.resume
				}
				return n, err
			}
			c.dropped.Store(true)
			_ = c.Close()
			return 0, net.ErrClosed
		}
	}
	return n, err
}

func TestWorkspaceReplyAfterCommit(t *testing.T) {
	for _, mode := range []string{"runtime", "attached", "runtime-delay", "attached-delay"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			n, primary, owner, id, checkout, dir := meshWorkspace(t)
			file := filepath.Join(checkout, "marker")
			mustInference(t, os.WriteFile(file, []byte("initial"), 0600))
			call, disconnect := workspaceConnection(t, n, strings.HasPrefix(mode, "attached"), displayRoot(t))
			read := domain.WorkspaceRequest{Action: "read", ProjectID: id, Path: "marker"}
			before, err := call(ctx, read)
			mustInference(t, err)
			var dropped atomic.Bool
			var hold chan struct{}
			resume := make(chan struct{})
			if strings.HasSuffix(mode, "-delay") {
				hold = make(chan struct{})
			}
			dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
				conn, e := n.meshDial(ctx, owner.c.Access.Cluster, owner.peer.ID)
				if e != nil {
					return nil, e
				}
				return &lostSaveReply{conn, file, &dropped, hold, resume}, nil
			}
			client, err := httpapi.OpenRoutedWorker(ctx, "127.0.0.1:1", owner.peer.ID, n.Personal, n.Keys, dial)
			mustInference(t, err)
			cache := &n.workspaceConnection
			cache.mu.Lock()
			for key, item := range cache.entries {
				if item.client.Worker == owner.peer.ID {
					item.client = client
					cache.entries[key] = item
				}
			}
			cache.mu.Unlock()
			save := read
			save.Action, save.Base, save.Text = "save", before.Base, "applied"
			save.ID, err = domain.NewID(time.Now(), nil)
			mustInference(t, err)
			if hold != nil {
				defer disconnect()
				release := sync.OnceFunc(func() {
					close(resume)
				})
				defer release()
				done := make(chan error, 1)
				go func() {
					_, e := call(ctx, save)
					done <- e
				}()
				select {
				case <-hold:
				case e := <-done:
					t.Fatalf("response not held: %v", e)
				case <-time.After(8 * time.Second):
					t.Fatal("missing save response")
				}
				n.invalidateWorkerClient(client)
				later := save
				later.Action, later.Text = "draft", "different"
				_, err = n.Workspace(ctx, later)
				mustInference(t, err)
				later = save
				later.ID, err = domain.NewID(time.Now(), nil)
				mustInference(t, err)
				_, err = n.Workspace(ctx, later)
				if !errors.Is(err, httpapi.ErrWorkspaceConflict) {
					t.Fatalf("expected conflict: %v", err)
				}
				check := func() {
					t.Helper()
					_, body, op, found, e := n.database.RemoteDraft(ctx, client.Access.User, id, read.Path)
					mustInference(t, e)
					if !found || op != later.ID || body != later.Text {
						t.Fatal("missing second pending operation")
					}
				}
				check()
				release()
				mustInference(t, <-done)
				check()
				return
			}
			_, err = call(ctx, save)
			if err == nil || !dropped.Load() {
				t.Fatal("expected lost reply after owner write")
			}
			disconnect()
			user := client.Access.User
			_, body, op, found, err := n.database.RemoteDraft(ctx, user, id, read.Path)
			mustInference(t, err)
			if !found || body != save.Text || op != save.ID {
				t.Fatal("lost pending save")
			}
			retry, closeRetry := workspaceConnection(t, n, strings.HasPrefix(mode, "attached"), displayRoot(t))
			defer closeRetry()
			n.invalidateWorkerClient(client)
			primary.Keys.Lock()
			backup := addBackupRelay(t, n, owner, n.Personal, dir)
			defer backup.Keys.Lock()
			mustInference(t, os.WriteFile(file, []byte("independent"), 0600))
			save.ID, err = domain.NewID(time.Now(), nil)
			mustInference(t, err)
			reply, err := retry(ctx, save)
			mustInference(t, err)
			data, err := os.ReadFile(file)
			mustInference(t, err)
			_, _, _, found, err = n.database.RemoteDraft(ctx, user, id, read.Path)
			mustInference(t, err)
			if found || string(data) != "independent" || reply.Base != projectgit.Digest(save.Text) {
				t.Fatal("pending, changed, wrong receipt digest", found, string(data) != "independent", reply.Base != projectgit.Digest(save.Text))
			}
		})
	}
}
