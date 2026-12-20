//go:build linux && !android

// Verify the owner workspace through an unreachable saved endpoint and real
// relay sockets. All files, sessions, grants and identities are disposable.
package app

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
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

func TestMeshWorkspaceSaveRecovery(t *testing.T) {
	n, relay, owner, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	clientPath := filepath.Join(t.TempDir(), "reader.db")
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
	first, err := n.Workspace(ctx, read)
	mustInference(t, err)
	if first.Text != "initial" || first.ReadOnly {
		t.Fatal("wrong initial read")
	}
	operation, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	save := domain.WorkspaceRequest{ProjectID: id, Path: read.Path, Base: first.Base, ID: operation, Text: "edited", Action: "save"}
	relay.Keys.Lock()
	_, err = n.Workspace(ctx, save)
	if err == nil {
		t.Fatal("saved without a route")
	}
	data, err := os.ReadFile(file)
	mustInference(t, err)
	if string(data) != "initial" {
		t.Fatal("failed save mutated owner checkout")
	}
	mustInference(t, relay.Keys.Unlock(""))
	mustInference(t, n.database.Close())
	n = open()
	draft, err := n.Workspace(ctx, read)
	mustInference(t, err)
	if draft.Text != save.Text || !draft.Editing {
		t.Fatal("lost the local draft")
	}
	_, err = n.Workspace(ctx, save)
	mustInference(t, err)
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
	current, err := n.Workspace(ctx, read)
	mustInference(t, err)
	if current.Text != "later" {
		t.Fatal("retry overwrote later edit or returned stale text")
	}
	save.ProjectID = id
	save.Base = current.Base
	save.Text = first.Text
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = n.Workspace(ctx, save)
	mustInference(t, err)
	data, err = os.ReadFile(file)
	mustInference(t, err)
	if string(data) != first.Text {
		t.Fatal("reversible edit failed")
	}
}

func requireMeshTerminal(t *testing.T) {
	t.Helper()
	probe := exec.Command("/usr/bin/bwrap", "--unshare-all", "--unshare-user", "--disable-userns", "--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "/usr/bin/true")
	if probe.Run() != nil {
		t.Skip("isolated terminal namespaces unavailable")
	}
}

func TestMeshTerminalResume(t *testing.T) {
	requireMeshTerminal(t)
	n, primary, owner, id, _, dir := meshWorkspace(t)
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
	defer cancel()
	call := func(action, argument string) domain.WorkspaceView {
		t.Helper()
		v, err := n.Workspace(ctx, domain.WorkspaceRequest{ProjectID: id, ID: session, Path: ".", Action: action, Argument: argument})
		mustInference(t, err)
		return v
	}
	call("terminal-start", "")
	backup := addBackupRelay(t, n, owner, n.Personal, dir)
	backupID := identity.Fingerprint(backup.Keys.Public())
	frames := make(chan string, 32)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = n.WatchDirectory(ctx, id, ".", session, func(v *domain.WorkspaceView) {
			if v != nil {
				select {
				case frames <- v.Report:
				case <-ctx.Done():
				}
			}
		})
	}()
	defer func() {
		cancel()
		<-done
	}()
	wait := func(marker string, requireBackup bool) {
		t.Helper()
		for {
			select {
			case text := <-frames:
				n.mesh.mu.Lock()
				viaBackup := false
				for _, hint := range n.mesh.routes {
					viaBackup = viaBackup || hint.peer == backupID
				}
				n.mesh.mu.Unlock()
				if strings.Contains(text, marker) && viaBackup == requireBackup {
					return
				}
			case <-ctx.Done():
				t.Fatal("missing terminal frame", marker, requireBackup)
			}
		}
	}
	wait("", false)
	call("terminal-input", "printf 'receipt-%d\\n' $((++seen))\r")
	wait("receipt-1", false)
	primary.Keys.Lock()
	wait("receipt-1", true)
	call("terminal-input", "printf 'retained-%d\\n' \"$seen\"\r")
	wait("retained-1", true)
	call("terminal-stop", "")
}

func TestMeshTerminalRevocation(t *testing.T) {
	requireMeshTerminal(t)
	n, _, owner, id, _, _ := meshWorkspace(t)
	_, project, _ := strings.Cut(id, "/")
	ctx := t.Context()
	member := fixtureActor(t, "Member")
	login := func() *httpapi.WorkerClient {
		c, err := httpapi.OpenWorker(ctx, owner.peer.Address, owner.peer.ID, member.person, member.device)
		mustInference(t, err)
		return c
	}
	user := login().Access.User
	admin := owner.c.Access
	order := identity.PolicyEdit{Cluster: admin.Cluster, ID: "order", Kind: "order_on_worker", Target: owner.peer.ID, Value: admin.User, Service: admin.Device}
	receipt, err := owner.c.ChangePolicy(ctx, n.Personal, n.Keys, order, "")
	mustInference(t, err)
	approve := identity.PolicyEdit{Cluster: admin.Cluster, ID: "approve", Base: 1, Kind: "user_role", Target: user, Value: "approved"}
	_, err = owner.c.ChangePolicy(ctx, n.Personal, n.Keys, approve, receipt.Hash())
	mustInference(t, err)
	target := inferenceFixture{c: login(), peer: owner.peer}
	provider := newPriorityProvider(t, "fixture", "chosen")
	client, _ := routeFixtureClients(t, member.person, member.device, provider.port, &target)
	reader := target.c
	grant := func(scope string, allow bool) {
		mustInference(t, owner.p.db.WorkspaceGrant(ctx, project, user, scope, allow))
	}
	grant("terminal-view", true)
	grant("terminal-control", true)
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	call := func(action, arg string) (domain.WorkspaceView, error) {
		return reader.Workspace(ctx, domain.WorkspaceRequest{ProjectID: project, ID: session, Path: ".", Action: action, Argument: arg})
	}
	_, err = call("terminal-start", "")
	mustInference(t, err)
	screen, err := call("terminal-screen", "")
	mustInference(t, err)
	if screen.Detail == "Ended" {
		t.Fatal("shell exited before withdrawal")
	}
	grant("terminal-control", false)
	_, err = call("terminal-input", "true\r")
	if !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("expected control denial", err)
	}
	deadline := time.Now().Add(6 * time.Second)
	for screen.Detail != "Ended" {
		if time.Now().After(deadline) {
			t.Fatal("session survived control withdrawal")
		}
		time.Sleep(100 * time.Millisecond)
		screen, err = call("terminal-screen", "")
		mustInference(t, err)
	}
	watch, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	started, withdrawn := make(chan struct{}, 1), make(chan error, 1)
	cleared := false
	go func() {
		withdrawn <- client.WatchDirectory(watch, id, ".", session, func(v *domain.WorkspaceView) {
			if v != nil && v.AccessRevoked {
				cleared = true
			} else if v != nil {
				select {
				case started <- struct{}{}:
				default:
				}
			}
		})
	}()
	select {
	case <-started:
	case <-watch.Done():
		t.Fatal("missing terminal snapshot")
	}
	grant("terminal-view", false)
	err = <-withdrawn
	if !cleared || !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("terminal withdrawal did not clear the routed view", err)
	}
	_, err = call("terminal-screen", "")
	if !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("expected view denial", err)
	}
}

func TestMeshProjectTaskRecovery(t *testing.T) {
	n, relay, owner, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	mustInference(t, os.Mkdir(filepath.Join(root, ".apparat"), 0700))
	spec := `{"version":1,"tasks":[{"id":"snapshot","label":"Save fixture","enabled":true,"action":"snapshot-text","path":"input.txt"}]}`
	mustInference(t, os.WriteFile(filepath.Join(root, ".apparat", "tasks.json"), []byte(spec), 0600))
	input := filepath.Join(root, "input.txt")
	mustInference(t, os.WriteFile(input, []byte("original"), 0600))
	q := domain.WorkspaceRequest{ProjectID: id, Path: ".", Action: "tasks"}
	catalog, err := n.Workspace(ctx, q)
	mustInference(t, err)
	if len(catalog.Choices) != 1 || catalog.Choices[0].ID != "snapshot" {
		t.Fatal("remote entrypoint unavailable")
	}
	q.Action, q.Argument = "run", "snapshot"
	q.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = n.Workspace(ctx, q)
	if err == nil {
		t.Fatal("unapproved task accepted")
	}
	history := domain.WorkspaceRequest{ProjectID: id, Path: ".", Action: "runs"}
	before, err := n.Workspace(ctx, history)
	mustInference(t, err)
	if len(before.Choices) != 0 {
		t.Fatal("unapproved task reserved a run")
	}
	q.Approved = true
	_, err = n.Workspace(ctx, q)
	mustInference(t, err)
	relay.Keys.Lock()
	artifact := domain.WorkspaceRequest{ProjectID: id, Path: ".", Action: "artifact", ID: q.ID}
	_, err = n.Workspace(ctx, artifact)
	if err == nil {
		t.Fatal("client returned an unverified result without a route")
	}
	mustInference(t, os.WriteFile(input, []byte("later"), 0600))
	mustInference(t, relay.Keys.Unlock(""))
	recovered, err := n.Workspace(ctx, q)
	mustInference(t, err)
	stored, err := n.Workspace(ctx, artifact)
	mustInference(t, err)
	if recovered.Report != "Verified input.txt\noriginal" || stored.Report != recovered.Report || stored.Detail != recovered.Detail {
		t.Fatal("retry did not recover the original immutable artifact")
	}
	q.Argument = "other"
	_, err = n.Workspace(ctx, q)
	if err == nil {
		t.Fatal("conflicting task reused the run ID")
	}
	after, err := n.Workspace(ctx, history)
	mustInference(t, err)
	if len(after.Choices) != 1 || after.Choices[0].ID != q.ID || after.Choices[0].State != "completed" {
		t.Fatal("unexpected task history")
	}
	_, project, _ := strings.Cut(id, "/")
	kind, _, err := owner.p.db.ProjectEntry(ctx, project, q.ID)
	mustInference(t, err)
	if kind != "run" {
		t.Fatal("owner did not retain the run")
	}
}

func TestMeshWatchWorkerRestart(t *testing.T) {
	n, _, owner, id, root, _ := meshWorkspace(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	events := make(chan struct{}, 4)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = n.WatchDirectory(ctx, id, ".", "", func(*domain.WorkspaceView) {
			select {
			case events <- struct{}{}:
			case <-ctx.Done():
			}
		})
	}()
	defer func() {
		cancel()
		<-done
	}()
	wait := func(phase string) {
		t.Helper()
		select {
		case <-events:
		case <-time.After(6 * time.Second):
			t.Fatal("missing directory update", phase)
		}
	}
	wait("initial subscription")
	owner.stop()
	listener, err := net.Listen("tcp", owner.peer.Address)
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(listener, owner.p.runtime.config.ArtifactsDir, owner.p.db, owner.p.keys, httpapi.WorkerSurface{Workspace: owner.p.runtime.serveWorkspace})
	t.Cleanup(func() {
		mustInference(t, server.Close())
	})
	wait("fresh session after worker restart")
	mustInference(t, os.WriteFile(filepath.Join(root, "changed"), []byte("fixture"), 0600))
	wait("new event after worker restart")
	host, _, _ := strings.Cut(id, "/")
	active, err := n.workspaceClient(ctx, host)
	mustInference(t, err)
	cancel()
	<-done
	shared, err := n.workspaceClient(t.Context(), host)
	mustInference(t, err)
	if shared != active {
		t.Fatal("leaving the view discarded a healthy worker session")
	}
}
