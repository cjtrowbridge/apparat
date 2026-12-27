// Exercise a lost save response across two real installations with disposable state.
// The operator forwards only the fixture socket and copies the two public records.
package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type savePeer struct {
	User, Worker, Project string
}

func (p *savePeer) exchange(t *testing.T, ctx context.Context, dir, role, other string) {
	t.Helper()
	data, err := json.Marshal(p)
	mustInference(t, err)
	path := filepath.Join(dir, role)
	mustInference(t, os.WriteFile(path+".tmp", data, 0600))
	mustInference(t, os.Rename(path+".tmp", path))
	for ctx.Err() == nil {
		raw, err := os.ReadFile(filepath.Join(dir, other))
		if os.IsNotExist(err) {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		mustInference(t, err)
		mustInference(t, json.Unmarshal(raw, p))
		return
	}
	t.Fatal("missing fixture record")
}

func TestTwoHostSave(t *testing.T) {
	dir := os.Getenv("APPARAT_TEST_SAVE_DIR")
	if dir == "" {
		t.Skip("needs two isolated processes and a private forwarded socket")
	}
	info, err := os.Lstat(dir)
	mustInference(t, err)
	entries, err := os.ReadDir(dir)
	mustInference(t, err)
	if !info.IsDir() || info.Mode().Perm() != 0700 || len(entries) != 0 {
		t.Fatal("expected a fresh private exchange directory")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	socket := filepath.Join(dir, "save.sock")
	if runtime.GOOS == "android" {
		socket = "@" + socket
	}
	switch os.Getenv("APPARAT_TEST_SAVE_ROLE") {
	case "editor":
		checkSaveEditor(t, ctx, dir, socket)
	case "owner":
		checkSaveOwner(t, ctx, dir, socket)
	default:
		t.Fatal("select an editor or owner")
	}
}

func checkSaveOwner(t *testing.T, ctx context.Context, dir, socket string) {
	keys := fixtureDevice(t)
	pin := identity.Fingerprint(keys.Public())
	project, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	node := openWindow(t, filepath.Join(t.TempDir(), "owner.db"))
	node.config.RootDir = t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "marker")
	mustInference(t, os.WriteFile(path, []byte("initial"), 0600))
	mustInference(t, node.database.RegisterProject(ctx, domain.Project{ID: project, Location: root, Name: "Temporary"}))
	listener, err := net.Listen("unix", socket)
	mustInference(t, err)
	defer func() {
		_ = listener.Close()
	}()
	peer := savePeer{Worker: pin, Project: project}
	peer.exchange(t, ctx, dir, "owner", "editor")
	mustInference(t, node.database.ConfirmOwner(ctx, pin, peer.User))
	var mu sync.Mutex
	var first string
	var count int
	result := make(chan bool, 1)
	handler := func(ctx context.Context, a persistence.Access, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
		mu.Lock()
		defer mu.Unlock()
		v, err := node.serveWorkspace(ctx, a, q)
		if err == nil && q.Action == "save" {
			count++
			if count == 1 {
				first = q.ID
				data, readErr := os.ReadFile(path)
				if readErr != nil || string(data) != "applied" || os.WriteFile(path, []byte("independent"), 0600) != nil {
					t.Error("failed to verify and replace the committed marker")
				}
				// Close the HTTP stream before any acknowledgement bytes.
				panic(http.ErrAbortHandler)
			}
			if q.ID != first || count != 2 {
				t.Error("retry did not reuse the pending operation")
			}
		}
		if q.Action == "read" && count == 2 {
			select {
			case result <- err == nil && v.Text == "independent":
			default:
			}
		}
		return v, err
	}
	server := httpapi.ServeWorkerListener(listener, root, node.database, keys, httpapi.WorkerSurface{Workspace: handler})
	defer func() {
		_ = server.Close()
	}()
	select {
	case good := <-result:
		if !good {
			t.Fatal("independent edit lost")
		}
	case <-ctx.Done():
		t.Fatal("no completed retry")
	}
}

func checkSaveEditor(t *testing.T, ctx context.Context, dir, socket string) {
	actor := fixtureActor(t, "Editor")
	user := actor.person.Fingerprint()
	peer := savePeer{User: user}
	peer.exchange(t, ctx, dir, "editor", "owner")
	path := filepath.Join(t.TempDir(), "reader.db")
	host := "worker-" + peer.Worker
	connect := func() *Runtime {
		n := openWindow(t, path)
		n.Personal, n.Keys = actor.person, actor.device
		dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", socket)
		}
		c, err := n.cachedWorker(ctx, host, func() (*httpapi.WorkerClient, error) {
			return httpapi.OpenRoutedWorker(ctx, "127.0.0.1:1", peer.Worker, n.Personal, n.Keys, dial)
		})
		mustInference(t, err)
		mustInference(t, n.database.SaveWorkerAccess(ctx, "fixture", "127.0.0.1:1", peer.Worker, c.Access))
		return n
	}
	n := connect()
	read := domain.WorkspaceRequest{ProjectID: host + "/" + peer.Project, Path: "marker", Action: "read"}
	view, err := n.Workspace(ctx, read)
	mustInference(t, err)
	if view.Text != "initial" || view.ReadOnly {
		t.Fatal("missing editable marker")
	}
	save := read
	save.Action, save.Base, save.Text = "save", view.Base, "applied"
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = n.Workspace(ctx, save)
	if err == nil {
		t.Fatal("lost acknowledgement incorrectly succeeded")
	}
	mustInference(t, n.database.Close())
	n = connect()
	base, text, op, found, err := n.database.RemoteDraft(ctx, user, read.ProjectID, read.Path)
	mustInference(t, err)
	if !found || base != save.Base || text != save.Text || op != save.ID {
		t.Fatal("missing pending save after restart")
	}
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	receipt, err := n.Workspace(ctx, save)
	mustInference(t, err)
	_, _, _, found, err = n.database.RemoteDraft(ctx, user, read.ProjectID, read.Path)
	mustInference(t, err)
	if found || receipt.Base != projectgit.Digest(save.Text) {
		t.Fatal("pending draft or incorrect save receipt")
	}
	current, err := n.Workspace(ctx, read)
	mustInference(t, err)
	if current.Text != "independent" {
		t.Fatal("stale checkout after retry")
	}
}
