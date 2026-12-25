//go:build linux && !android

// Two independent owners can use the same project ID and short host name.
// Check catalog labels and file routing before and after losing one owner.
package app

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	git "github.com/go-git/go-git/v5"
)

type catalogReader interface {
	ProjectCatalog(context.Context) ([]domain.Project, domain.CatalogStatus, error)
	ProjectPage(context.Context, string, string) ([]domain.Project, error)
	Workspace(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)
}

func TestMeshCatalogOwners(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	a := workerFixture(t, actor.person, actor.device, provider.port)
	b := workerFixture(t, actor.person, actor.device, provider.port)
	n, _ := routeFixtureClients(t, actor.person, actor.device, provider.port, &a, &b)
	n.ResolveSaved = func(context.Context, string, string) (string, error) {
		return "", domain.ErrUnavailable
	}
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	roots := map[string]string{}
	for i, w := range []inferenceFixture{a, b} {
		name := []string{"studio.east", "studio.west"}[i]
		addr := []string{"127.0.0.1:1", "127.0.0.1:2"}[i]
		mustInference(t, n.database.SaveWorkerAccess(ctx, name, addr, w.peer.ID, w.c.Access))
		root := filepath.Join(t.TempDir(), "sample")
		_, err = git.PlainInit(root, false)
		mustInference(t, err)
		roots[w.peer.ID] = root
		mustInference(t, os.WriteFile(filepath.Join(root, "marker"), []byte(name), 0600))
		mustInference(t, w.p.db.RegisterProject(ctx, domain.Project{ID: id, Location: root, Name: "sample"}))
	}
	display, _ := attachFixture(t, n, displayRoot(t))
	catalog := func(reader catalogReader, partial bool) {
		t.Helper()
		rows, status, e := reader.ProjectCatalog(ctx)
		mustInference(t, e)
		want := 2
		if partial {
			want = 1
		}
		if len(rows) != want || status.Retry != partial || (status.Notice != "") != partial {
			t.Fatal("unexpected partial catalog", len(rows), status)
		}
		if partial && !strings.Contains(status.Notice, a.peer.ID[:8]) {
			t.Error("notice missing unavailable owner")
		}
		seen := map[string]bool{}
		for _, p := range rows {
			host, local, _ := strings.Cut(p.ID, "/")
			pin := strings.TrimPrefix(host, "worker-")
			if local != id || roots[pin] != p.Location || !p.Available || partial && pin != b.peer.ID {
				t.Fatal("wrong registration")
			}
			if seen[p.RemoteHost] || !strings.Contains(p.RemoteHost, pin[:8]) {
				t.Error("ambiguous owner label", p.RemoteHost)
			}
			seen[p.RemoteHost] = true
			page, e := reader.ProjectPage(ctx, host, "")
			mustInference(t, e)
			if len(page) != 1 || page[0].ID != p.ID || page[0].RemoteHost != p.RemoteHost {
				t.Fatal("page changed owner")
			}
		}
	}
	catalog(n, false)
	catalog(display, false)
	a.stop()
	catalog(display, true)
	read := domain.WorkspaceRequest{Action: "read", ProjectID: "worker-" + b.peer.ID + "/" + id, Path: "marker"}
	view, err := display.Workspace(ctx, read)
	mustInference(t, err)
	if view.Text != "studio.west" {
		t.Fatal("wrong read target")
	}
	save := read
	save.Action, save.Base, save.Text = "save", view.Base, "updated"
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = display.Workspace(ctx, save)
	mustInference(t, err)
	listener, err := net.Listen("tcp", a.peer.Address)
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(listener, a.p.runtime.config.ArtifactsDir, a.p.db, a.p.keys, httpapi.WorkerSurface{Workspace: a.p.runtime.serveWorkspace})
	t.Cleanup(func() {
		mustInference(t, server.Close())
	})
	catalog(n, false)
	catalog(display, false)
	for pin, want := range map[string]string{a.peer.ID: "studio.east", b.peer.ID: "updated"} {
		data, e := os.ReadFile(filepath.Join(roots[pin], "marker"))
		mustInference(t, e)
		if string(data) != want {
			t.Fatal("save crossed owners")
		}
	}
}

// The owner must reject an edited definition before reserving the run ID.
// Leave the original review intact for the subsequent lost-reply test.
func checkTaskRevision(t *testing.T, n *Runtime, q domain.WorkspaceRequest, root, spec string) {
	t.Helper()
	ctx := t.Context()
	config := filepath.Join(root, ".apparat", "tasks.json")
	changed := strings.Replace(spec, "input.txt", "other.txt", 1)
	mustInference(t, os.WriteFile(filepath.Join(root, "other.txt"), []byte("different"), 0600))
	mustInference(t, os.WriteFile(config, []byte(changed), 0600))
	if len(q.Known) != 64 {
		t.Fatal("catalog missing revision")
	}
	for _, attached := range []bool{false, true} {
		workspace, closeClient := workspaceConnection(t, n, attached, displayRoot(t))
		t.Cleanup(closeClient)
		_, err := workspace(ctx, q)
		if !errors.Is(err, domain.ErrTaskChanged) {
			t.Fatalf("task change not reported, attached=%v, err=%v", attached, err)
		}
		history, err := workspace(ctx, domain.WorkspaceRequest{ProjectID: q.ProjectID, Path: ".", Action: "runs"})
		mustInference(t, err)
		if len(history.Choices) != 0 {
			t.Fatal("superseded task reserved a run")
		}
	}
	mustInference(t, os.WriteFile(config, []byte(spec), 0600))
}

func TestMeshAttachmentWithdrawal(t *testing.T) {
	for _, attached := range []bool{false, true} {
		n, _, owner, id, _, _ := meshWorkspace(t)
		ctx := t.Context()
		_, project, _ := strings.Cut(id, "/")
		run, err := domain.NewID(time.Now(), nil)
		mustInference(t, err)
		mustInference(t, owner.p.db.AddProjectEntry(ctx, project, run, "run", `{"Task":"snapshot","State":"completed"}`))
		workspace, closeClient := workspaceConnection(t, n, attached, displayRoot(t))
		t.Cleanup(closeClient)
		q := domain.WorkspaceRequest{ProjectID: id, Path: ".", Action: "runs"}
		page, err := workspace(ctx, q)
		mustInference(t, err)
		if len(page.Choices) != 1 || page.Choices[0].ID != run {
			t.Fatal("missing attachment candidate")
		}
		mustInference(t, owner.p.db.RemoveProject(ctx, project))
		q.Thread, err = domain.NewID(time.Now(), nil)
		mustInference(t, err)
		q.ID, q.RelatedRun, q.Argument = q.Thread, run, "review"
		for _, action := range []string{"agent-post", "agent-chat", "runs"} {
			q.Action = action
			view, err := workspace(ctx, q)
			if !errors.Is(err, httpapi.ErrDenied) || len(view.Choices) != 0 {
				t.Errorf("lost denial after checkout removal, attached=%v action=%s err=%v", attached, action, err)
			}
		}
		work, err := owner.p.db.ChatWork(ctx)
		mustInference(t, err)
		if len(work) > 0 {
			t.Fatal("revoked attachment queued work")
		}
	}
}
