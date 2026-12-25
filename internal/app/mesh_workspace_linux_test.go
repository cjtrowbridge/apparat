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
	n, _, owner, id, root, _ := meshWorkspace(t)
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
	watch, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	files := make(chan bool, 8)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = client.WatchDirectory(watch, id, ".", "", func(v *domain.WorkspaceView) {
			select {
			case files <- v != nil && v.AccessRevoked:
			case <-watch.Done():
			}
		})
	}()
	defer func() {
		cancel()
		<-finished
	}()
	expectFiles := func() {
		t.Helper()
		select {
		case lost := <-files:
			if lost {
				t.Fatal("terminal withdrawal revoked Files")
			}
		case <-watch.Done():
			t.Fatal("Files did not recover")
		}
	}
	expectFiles()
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
	expectFiles()
	grant("terminal-view", false)
	err = <-withdrawn
	if !cleared || !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("terminal withdrawal did not clear the routed view", err)
	}
	expectFiles()
	mustInference(t, os.WriteFile(filepath.Join(root, "after"), nil, 0600))
	expectFiles()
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
	q.Approved, q.Known = true, catalog.Base
	checkTaskRevision(t, n, q, root, spec)
	q.Correlation, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = n.Workspace(ctx, q)
	mustInference(t, err)
	relay.Keys.Lock()
	artifact := domain.WorkspaceRequest{ProjectID: id, Path: ".", Action: "artifact", ID: q.ID}
	_, err = n.Workspace(ctx, artifact)
	if err == nil {
		t.Fatal("client returned an unverified result without a route")
	}
	mustInference(t, os.WriteFile(input, []byte("later"), 0600))
	mustInference(t, os.WriteFile(filepath.Join(root, ".apparat", "tasks.json"), []byte(`{"version":1,"tasks":[]}`), 0600))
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
	var phases []string
	for _, e := range owner.p.runtime.observations.Snapshot("worker", "fixture", 0).Events {
		if e.Operation != "task-admission" && e.Operation != "task-completion" {
			continue
		}
		if e.Correlation != q.Correlation || e.Failed || e.Elapsed < 0 || e.Sent != 0 || e.Received != 0 {
			t.Fatal("invalid task timing")
		}
		phases = append(phases, e.Operation)
		t.Log(e.Operation, e.Elapsed, "us")
	}
	if strings.Join(phases, ",") != "task-admission,task-completion" {
		t.Fatal("expected one measured run across rejection, route loss and replay", phases)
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

func TestMeshWatchMissingDirectory(t *testing.T) {
	n, _, _, id, _, _ := meshWorkspace(t)
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	host, project, _ := strings.Cut(id, "/")
	c, err := n.workspaceClient(ctx, host)
	mustInference(t, err)
	done := make(chan error, 1)
	ready := make(chan struct{}, 4)
	go func() {
		done <- n.workspaceConnection.follow(ctx, c, httpapi.Watch{Project: project, Directory: "."}, func(httpapi.Notice) {
			ready <- struct{}{}
		})
	}()
	wait := func() {
		t.Helper()
		select {
		case <-ready:
		case <-ctx.Done():
			t.Fatal("healthy view lost")
		case e := <-done:
			t.Fatal("healthy view failed", e)
		}
	}
	wait()
	err = n.workspaceConnection.follow(ctx, c, httpapi.Watch{Project: project, Directory: "missing"}, func(httpapi.Notice) {
		t.Error("unexpected snapshot")
	})
	if !errors.Is(err, domain.ErrUnavailable) {
		t.Fatal(err)
	}
	wait()
	cancel()
	<-done
}
