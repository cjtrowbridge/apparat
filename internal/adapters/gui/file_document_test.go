//go:build gui

// Exercises view-first document transitions and scoped saves from the canvas.
// Includes external working-copy import, permission gating, cancellation and undo.
package gui

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"os"
	"path/filepath"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
)

type documentFixture struct {
	ServiceQueries
	root string
	last domain.WorkspaceRequest
}

func (f *documentFixture) Workspace(ctx context.Context, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	if q.Action == "save" {
		f.last = q
	}
	if q.Action == "draft" {
		return domain.WorkspaceView{}, nil
	}
	return projectgit.Files(f.root, q)
}
func TestDocumentViewEditSave(t *testing.T) {
	g := NewGame()
	defer g.Close()
	root := t.TempDir()
	q := domain.WorkspaceRequest{Action: "read", ProjectID: "worker-fixture/project", Path: "folder/note"}
	err := os.Mkdir(filepath.Join(root, "folder"), 0700)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "folder", "note")
	err = os.WriteFile(path, []byte("original"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	store := &documentFixture{root: root}
	g.runtimeInfo.Queries = store
	w := &g.projects.workspace
	w.id = q.ProjectID
	v, err := store.Workspace(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	g.applyWorkspace(&workspaceReply{request: q, view: v})
	w.surface = g.newDocumentSurface(w)
	e := w.surface
	e.insert("oops")
	if w.mode != "file" || w.editing || e.body != "original" || g.projects.pending != nil {
		t.Fatal("opening file must only view")
	}
	g.beginDocumentEdit(w)
	e.caret = len(e.body)
	e.anchor = e.caret
	e.insert("\nsecond")
	e.history(&e.undo, &e.redo)
	if e.body != "original" {
		t.Fatal("undo")
	}
	e.history(&e.redo, &e.undo)
	g.cancelDocumentEdit(w)
	if w.confirmation != "cancel-edit" || !w.editing {
		t.Fatal("dirty cancel skipped confirmation")
	}
	g.cancelDocumentEdit(w)
	if w.editing || w.lines[0] != "original" {
		t.Fatal("cancel failed")
	}
	w.surface = g.newDocumentSurface(w)
	g.beginDocumentEdit(w)
	w.surface.caret = len(w.surface.body)
	w.surface.insert("one\ntwo")
	g.workspaceRequest("save")
	result := <-g.projects.pending
	g.projects.pending = nil
	if result.workspace.err != nil {
		t.Fatal(result.workspace.err)
	}
	g.applyWorkspace(result.workspace)
	if store.last.ProjectID != q.ProjectID || store.last.Path != q.Path || store.last.Base != v.Base || w.mode != "files" || w.dir != "folder" {
		t.Fatal("save lost checkout identity, opening revision or directory")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "one\ntwo" {
		t.Fatal("incorrect saved text", err)
	}
	// A returned copy must retain the opening revision even if another writer saved meanwhile.
	listing := <-g.projects.pending
	g.projects.pending = nil
	g.applyWorkspace(listing.workspace)
	v, err = store.Workspace(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	g.applyWorkspace(&workspaceReply{request: q, view: v})
	copy, err := newExternalCopy("returned", v.Base)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(copy.dir)
	err = os.WriteFile(path, []byte("concurrent"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	g.importDocument(w, [2]string{w.id, w.path}, copy)
	g.workspaceRequest("save")
	result = <-g.projects.pending
	g.projects.pending = nil
	if result.workspace.err == nil {
		t.Fatal("stale external copy overwrote the checkout")
	}
	g.applyWorkspace(result.workspace)
	if !w.editing || w.report == "" || w.lines[0] != "returned" {
		t.Fatal("conflicting import lost the editable draft")
	}
	data, err = os.ReadFile(path)
	if err != nil || string(data) != "concurrent" {
		t.Fatal("concurrent edit was lost", err)
	}

}
func TestExternalDocumentRoundTrip(t *testing.T) {
	copy, err := newExternalCopy("original", "opening-revision")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(copy.dir)
	path := filepath.Join(copy.dir, "document.txt")
	err = os.WriteFile(path, []byte("external\nchange"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	s, err := copy.read()
	if err != nil || s != "external\nchange" || copy.base != "opening-revision" {
		t.Fatal("incorrect returned draft", err)
	}
	err = os.WriteFile(path, []byte{0xff}, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = copy.read()
	if err == nil {
		t.Fatal("invalid working copy accepted")
	}
}

type outputRecorder struct {
	ServiceQueries
	requests []domain.WorkspaceRequest
}

func (r *outputRecorder) Workspace(_ context.Context, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	r.requests = append(r.requests, q)
	return domain.WorkspaceView{}, nil
}

func checkOutputConfirmation(t *testing.T, g *Game, project, run string) {
	t.Helper()
	recorder := &outputRecorder{}
	g.runtimeInfo.Queries = recorder
	key := g.queryActions("Review output deletion", false)
	if !key.Exact || len(key.Choices) != 1 {
		t.Fatal("missing local review")
	}
	for _, label := range []string{"Delete output", "Confirm Delete output"} {
		g.invokeAction(key.Choices[0].Address)
		if focusLabel(g.nav.target.w) != label {
			t.Fatal("incorrect review target")
		}
		button := g.nav.target.w.(*widget.Button)
		button.Click()
		button.Click()
		event.ExecuteDeferred()
		g.projects.workers.Wait()
		if label == "Delete output" && len(recorder.requests) != 0 {
			t.Fatal("repeated first click bypassed confirmation")
		}
	}
	if len(recorder.requests) != 1 {
		t.Fatal("unexpected output request count", len(recorder.requests))
	}
	q := recorder.requests[0]
	if q.Action != "delete-artifact" || q.ProjectID != project || q.ID != run {
		t.Fatal("wrong output request")
	}
}

func TestDocumentReviewRetry(t *testing.T) {
	g := NewGame()
	defer g.Close()
	for _, width := range []int{360, 1280} {
		g.Layout(width, 680)
		for _, action := range []string{"save", "rebase"} {
			w := &g.projects.workspace
			*w = workspacePanel{id: "worker-test/project", mode: "file", path: "marker.txt", base: "original", editing: true, lines: []string{"live draft"}, compared: "outdated"}
			w.surface = g.newDocumentSurface(w)
			q := domain.WorkspaceRequest{ProjectID: w.id, Path: w.path, Action: action, Base: w.base, Text: w.lines[0]}
			failure := httpapi.ErrWorkspaceConflict
			if width == 1280 {
				failure = errors.New("local operation unavailable")
			}
			g.applyWorkspace(&workspaceReply{request: q, err: failure})
			pane := widget.NewContainer()
			g.fileDocument(pane, w)
			pane.Validate()
			if findButtonByLabel(pane, "Compare with saved file") == nil || findButtonByLabel(pane, "Keep draft against reviewed revision") != nil {
				t.Fatalf("%s at %d retained stale comparison", action, width)
			}
			q.Action = "compare"
			view := domain.WorkspaceView{Editing: true, Text: "earlier draft", Base: "older base", ComparedBase: "latest", Report: "Current checkout contents\nnew owner edit"}
			stale := q
			stale.Path = "earlier.txt"
			g.applyWorkspace(&workspaceReply{request: stale, view: view})
			if w.compared != "" {
				t.Fatal("comparison belonging to a previous file became actionable")
			}
			g.applyWorkspace(&workspaceReply{request: q, view: view})
			if w.compared != "latest" || w.base != "original" || w.lines[0] != "live draft" || !w.editing || w.surface.body != w.lines[0] {
				t.Fatal("comparison replaced the current edit or its base")
			}
			q.Action = "rebase"
			q.Argument = w.compared
			view.Base = "latest"
			view.Text = q.Text
			g.applyWorkspace(&workspaceReply{request: q, view: view})
			if w.compared != "" || w.base != "latest" || w.lines[0] != "live draft" {
				t.Fatal("review did not bind the draft to the updated owner revision")
			}
		}
	}
}

func TestDocumentReviewDemotion(t *testing.T) {
	g := NewGame()
	defer g.Close()
	for _, width := range []int{390, 1280} {
		g.Layout(width, 700)
		for _, action := range []string{"compare", "rebase"} {
			w := &g.projects.workspace
			*w = workspacePanel{id: "worker-a/p", mode: "file", path: "note", base: "opening", editing: true, lines: []string{"private draft"}, compared: "previous"}
			w.surface = g.newDocumentSurface(w)
			q := domain.WorkspaceRequest{ProjectID: w.id, Action: action, Path: w.path, Base: w.base}
			v := domain.WorkspaceView{Editing: true, ReadOnly: true, Base: "new", Text: "owner"}
			g.applyWorkspace(&workspaceReply{request: q, view: v})
			c := widget.NewContainer()
			g.fileDocument(c, w)
			c.Validate()
			for _, label := range []string{"Save", "Edit", "Keep draft against reviewed revision", "Compare with saved file", "Paste", "Undo", "Redo"} {
				if findButtonByLabel(c, label) != nil {
					t.Fatalf("%s survived %s demotion at %d", label, action, width)
				}
			}
			if w.editing || !w.readOnly || w.compared != "" || w.surface.body != "private draft" || w.base != "opening" || w.report == "" {
				t.Fatal("role change lost or rebased the private buffer")
			}
		}
	}
}

func TestTaskRunRetry(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		t.Cleanup(g.Close)
		g.Layout(width, 844)
		g.projects.store = layoutRegistry{}
		selectTabThroughStrip(t, g, hud.TabProjects)
		const project = "01M00000000000000000000001"
		recorder := &outputRecorder{}
		g.projects.rows = []domain.Project{{ID: project, Name: "fixture", Available: true}}
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		g.runtimeInfo.Queries = recorder
		w := &g.projects.workspace
		hash := projectgit.Digest("fixture")
		open := func() *widget.Button {
			*w = workspacePanel{id: project, mode: "tasks", dir: "."}
			item := domain.WorkspaceChoice{ID: "snapshot", Label: "Snapshot"}
			g.applyWorkspace(&workspaceReply{request: domain.WorkspaceRequest{Action: "tasks", ProjectID: project}, view: domain.WorkspaceView{Base: hash, Choices: []domain.WorkspaceChoice{item}}})
			g.openTaskReview(item)
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			g.voiceCommand("open review task run")
			if focusLabel(g.nav.target.w) != "Run" || g.projects.pending != nil {
				t.Fatal("review should only focus Run", width)
			}
			return g.nav.target.w.(*widget.Button)
		}
		old := open()
		key := g.queryActions("review task run", false).Choices[0].Address
		w.selected.State = "definition"
		if g.queryActions("review task run", false).Exact {
			t.Fatal("external definition offered a run")
		}
		button := open()
		g.invokeAction(key)
		if g.actions.prompt == "" || g.projects.pending != nil {
			t.Fatal("dismissed task review remained available")
		}
		g.closeActionScreen()
		old.Click()
		event.ExecuteDeferred()
		if g.projects.pending != nil {
			t.Fatal("dismissed task ran")
		}
		run := func(b *widget.Button) domain.WorkspaceRequest {
			b.Click()
			b.Click()
			event.ExecuteDeferred()
			g.projects.workers.Wait()
			if g.projects.pending == nil {
				t.Fatal("missing task request", width)
			}
			result := <-g.projects.pending
			g.projects.pending = nil
			result.workspace.err = errors.New("reply lost")
			g.applyWorkspace(result.workspace)
			return result.workspace.request
		}
		first := run(button)
		retry := run(button)
		if len(recorder.requests) != 2 || !domain.ValidID(first.ID) || first.ID != retry.ID || first.Known != hash || retry.Known != hash || retry.Argument != "snapshot" || !retry.Approved {
			t.Fatal("retry changed approved request", width)
		}
		again := run(open())
		if again.ID == first.ID {
			t.Fatal("new review reused a previous task run")
		}
	}
}

func TestRunAttachmentSelection(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		t.Cleanup(g.Close)
		g.Layout(width, 844)
		f := &g.projects
		f.store = layoutRegistry{}
		const project = "worker-fixture/project"
		f.rows = []domain.Project{{ID: project, Name: "fixture", Available: true}}
		selectTabThroughStrip(t, g, hud.TabProjects)
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		w := &f.workspace
		row := domain.WorkspaceChoice{ID: "01M00000000000000000000001", Label: "Snapshot"}
		picker := func() *widget.Button {
			*w = workspacePanel{id: project, mode: "attachments", thread: "01M00000000000000000000002", chatDraft: true, agentThread: true, message: "draft", choices: []domain.WorkspaceChoice{row}}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == row.Label {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing attachment", width)
			return nil
		}
		for _, change := range []string{"thread", "page", "withdrawal", "select"} {
			button := picker()
			switch change {
			case "thread":
				w.thread = "01M00000000000000000000003"
			case "page":
				w.choices = nil
			case "withdrawal":
				f.live = liveDirectory{project: project, cancel: func() {}, withdrawn: make(chan struct{}, 1)}
				f.live.withdrawn <- struct{}{}
				g.applyLiveDirectory()
			}
			button.Click()
			event.ExecuteDeferred()
			if change == "select" {
				if w.mode != "conversation" || w.attachment != row.ID || w.message != "draft" {
					t.Error("selection lost draft or run", width)
				}
			} else if w.attachment != "" || w.mode == "conversation" {
				t.Error("stale selection", change, width)
			}
			f.withdrawnProject = ""
		}
	}
}
