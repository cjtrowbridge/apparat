// Exercise routed workspace saves on Linux and Android with disposable peers.
// A Linux display may supply a private connection to the same recovery checks.
package app

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func meshWorkspace(t *testing.T) (*Runtime, *Runtime, inferenceFixture, string, string, string) {
	t.Helper()
	dir := t.TempDir()
	user := identity.NewPersonal(dir)
	mustInference(t, user.Create("Fixture", []byte("test password")))
	key := fixtureDevice(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	owner := workerFixture(t, user, key, provider.port)
	t.Cleanup(owner.p.runtime.pages.Close)
	t.Cleanup(owner.p.runtime.terminals.Close)
	origin, relay := routeFixtureClients(t, user, key, provider.port, &owner)
	project, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	root := t.TempDir()
	mustInference(t, owner.p.db.RegisterProject(t.Context(), domain.Project{ID: project, Location: root, Name: "Test checkout"}))
	return origin, relay, owner, "worker-" + owner.peer.ID + "/" + project, root, dir
}

type workspaceCall func(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)

func TestMeshWorkspaceSaveRecovery(t *testing.T) {
	checkMeshWorkspaceSave(t, t.TempDir(), nil)
}

type workspaceAttach func(*testing.T, *Runtime, string) (workspaceCall, func())

func checkMeshWorkspaceSave(t *testing.T, clientRoot string, attach workspaceAttach) {
	connect := func(n *Runtime) (workspaceCall, func()) {
		if attach == nil {
			return n.Workspace, func() {}
		}
		return attach(t, n, clientRoot)
	}
	n, relay, owner, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	clientPath := filepath.Join(clientRoot, "reader.db")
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
	workspace, closeClient := connect(n)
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
	workspace, _ = connect(n)
	if attach != nil {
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
	checkWorkspaceReply(t, "runtime", func(t *testing.T, n *Runtime) (workspaceCall, func()) {
		return n.Workspace, func() {}
	})
}

func checkWorkspaceReply(t *testing.T, prefix string, connect func(*testing.T, *Runtime) (workspaceCall, func())) {
	for _, mode := range []string{prefix, prefix + "-delay"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			n, primary, owner, id, checkout, dir := meshWorkspace(t)
			file := filepath.Join(checkout, "marker")
			mustInference(t, os.WriteFile(file, []byte("initial"), 0600))
			call, disconnect := connect(t, n)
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
			retry, closeRetry := connect(t, n)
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

func checkWorkspaceConflict(t *testing.T, remote bool, connect workspaceAttach, root string) {
	ctx := t.Context()
	n, _, _, id, checkout, _ := meshWorkspace(t)
	if !remote {
		_, id, _ = strings.Cut(id, "/")
		mustInference(t, n.database.RegisterProject(ctx, domain.Project{ID: id, Location: checkout, Name: "Local fixture"}))
	}
	file := filepath.Join(checkout, "marker")
	mustInference(t, os.WriteFile(file, []byte("start"), 0600))
	call, closeDisplay := connect(t, n, root)
	defer closeDisplay()
	q := domain.WorkspaceRequest{ProjectID: id, Path: "marker", Action: "read"}
	v, err := call(ctx, q)
	mustInference(t, err)
	q.Base, q.Text, q.Action = v.Base, "draft", "save"
	q.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	mustInference(t, os.WriteFile(file, []byte("winner"), 0600))
	checkConflict := func() {
		t.Helper()
		got, e := call(ctx, q)
		if !errors.Is(e, httpapi.ErrWorkspaceConflict) || got.Text != "" || got.Report != "" {
			t.Fatalf("expected a conflict without payload for %s (remote=%t), got %v", q.Action, remote, e)
		}
	}
	checkConflict()
	checkConflict()
	q.Action = "compare"
	v, err = call(ctx, q)
	mustInference(t, err)
	if v.Text != "draft" || !strings.Contains(v.Report, "winner") {
		t.Fatal("comparison lost the saved file or draft")
	}
	q.Action, q.Argument = "rebase", v.ComparedBase
	mustInference(t, os.WriteFile(file, []byte("newer"), 0600))
	checkConflict()
	data, err := os.ReadFile(file)
	mustInference(t, err)
	if string(data) != "newer" {
		t.Fatal("stale revision replaced the next edit")
	}
}
