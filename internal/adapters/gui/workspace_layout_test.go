//go:build gui

// Exercises layout rebuilds while a project draft has keyboard focus.
// Checks that scroll and edit state follow the selected file across the pane breakpoint.
package gui

import (
	"errors"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
)

type layoutRegistry struct{ projectStore }

func TestWorkspaceResizePreservesPresentation(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.projects.store = layoutRegistry{}
	g.projects.rows = []domain.Project{{ID: "p", Name: "workspace", Available: true}}
	selectTabThroughStrip(t, g, hud.TabProjects)
	w := &g.projects.workspace
	*w = workspacePanel{id: "p", mode: "file", editing: true, path: "sample.txt", lines: []string{"draft text"}, report: "Conflict: file changed"}
	g.detailOpen[hud.TabProjects] = true
	g.selectSection(hud.TabProjects, len(projectEntrySections))
	l := &w.layout
	editor := w.surface.TextInput
	g.ui.SetFocusedWidget(editor)
	w.surface.caret = len(w.surface.body)
	l.viewport.ScrollTop = 0.45
	for _, width := range []int{640, 1024, 720} {
		g.Layout(width, 600)
		g.rebuildUI(g.shell.Snapshot())
		if g.ui.GetFocusedWidget() != editor || w.surface.body[w.surface.anchor:w.surface.caret] != "draft text" || l.viewport == nil || l.viewport.ScrollTop != 0.45 {
			t.Fatalf("lost editor selection, focus or detail scroll at width %d", width)
		}
		if w.path != "sample.txt" || w.report != "Conflict: file changed" || w.lines[0] != "draft text" {
			t.Fatalf("resize changed draft or conflict state at width %d", width)
		}
	}
	g.applyWorkspace(&workspaceReply{request: domain.WorkspaceRequest{ProjectID: w.id, Action: "read", Path: "another.txt"}, view: domain.WorkspaceView{Editing: true, Text: "next"}})
	g.rebuildUI(g.shell.Snapshot())
	if w.surface.TextInput == editor || l.viewport.ScrollTop != 0 || g.ui.GetFocusedWidget() != nil {
		t.Fatal("new file inherited presentation from a different file")
	}
}

func TestDirectoryItemsIncludeDirectChangesAndMissingSubtrees(t *testing.T) {
	entries := []domain.WorkspaceEntry{{Name: "clean"}, {Name: "new"}, {Name: "edited"}}
	changes := []domain.WorkspaceChange{{Path: "new", Marker: "U"}, {Path: "edited", Marker: "C", Staged: true}, {Path: "old/gone", Marker: "D"}, {Path: "gone", Marker: "D"}}
	items := directoryItems(".", entries, changes)
	if len(items) != 5 || items[0].Name != "old" || !items[0].Directory || !items[0].missing || items[1].change.Marker != "" || items[2].change.Marker != "C" || items[3].change.Marker != "D" || items[4].change.Marker != "U" {
		t.Fatal(items)
	}
	nested := directoryItems("old", nil, changes)
	if len(nested) != 1 || nested[0].Directory || !nested[0].missing || nested[0].change.Path != "old/gone" {
		t.Fatal(nested)
	}
}

func TestOwnerTitleAndCatalogNavigation(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.serviceProjection.ProjectHostname = "pixel-4a"
	local := domain.Project{ID: "a", Name: "sample"}
	peer := domain.Project{ID: "worker-test/r", Name: "sample", RemoteHost: "trashcan0", NextCursor: "r"}
	if g.projectTitle(local) != "pixel-4a://sample" || g.projectTitle(peer) != "trashcan0://sample" {
		t.Fatal("incorrect title while identity is locked")
	}
	g.projects.rows = []domain.Project{local, peer}
	g.serviceProjection.ProjectHostname = ""
	g.runtimeInfo.DeviceName = "Pixel 4a"
	if g.projectTitle(local) != "Pixel-4a://sample" {
		t.Fatal("missing Android display name fallback")
	}
	turns := g.projects.pageTurns()
	if len(turns) != 1 || turns[0].host != "worker-test" || turns[0].cursor != "r" {
		t.Fatal(turns)
	}
	for _, width := range []int{360, 1200} {
		g.Layout(width, 640)
		for _, dst := range workspaceDestinations {
			g.openWorkspaceTab(dst.mode, "")
			mode := dst.mode
			if mode == "chat" {
				mode = "conversation"
				w := &g.projects.workspace
				if !w.chatDraft || !domain.ValidID(w.thread) || len(w.choices) != 0 || w.message != "" {
					t.Fatal("Chat must open an empty draft directly")
				}
				id := w.thread
				g.workspaceBack()
				if w.mode != "chat" {
					t.Fatal("Back must open session history")
				}
				g.newProjectChat()
				if w.thread == id {
					t.Fatal("New conversation reused a draft ID")
				}
			}
			if g.projects.workspace.mode != mode || emojiIcon(dst.icon) == nil {
				t.Fatal(dst)
			}
		}
	}
}

func TestFailedFolderReplacesPreviousListing(t *testing.T) {
	g := NewGame()
	defer g.Close()
	w := &g.projects.workspace
	*w = workspacePanel{id: "worker-fixture/project", dir: "sub", mode: "files", cursor: "previous", entries: []domain.WorkspaceEntry{{Name: "from-parent"}}, changes: []domain.WorkspaceChange{{Path: "from-parent"}}}
	g.applyWorkspace(&workspaceReply{request: domain.WorkspaceRequest{ProjectID: w.id, Path: w.dir, Action: "list"}, err: errors.New("folder is unavailable")})
	if len(w.entries) != 0 || len(w.changes) != 0 || w.cursor != "" || w.report != "folder is unavailable" {
		t.Fatal("failed navigation retained the previous directory")
	}
}

func TestMemberOpensRemoteFileReadOnly(t *testing.T) {
	g := NewGame()
	defer g.Close()
	w := &g.projects.workspace
	w.id = "worker-fixture/project"
	g.applyWorkspace(&workspaceReply{request: domain.WorkspaceRequest{ProjectID: w.id, Action: "read", Path: "README.md"}, view: domain.WorkspaceView{ReadOnly: true, Editing: true, Text: "welcome"}})
	if w.mode != "file" || !w.readOnly || w.editing || len(w.lines) != 1 || w.lines[0] != "welcome" || g.projects.pending != nil {
		t.Fatal("member did not open the file in read-only mode")
	}
}

func TestVisibleWorkspaceWithdrawal(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		t.Cleanup(g.Close)
		g.Layout(width, 844)
		f := &g.projects
		f.store = layoutRegistry{}
		const id = "worker-fixture/project"
		f.rows = []domain.Project{{ID: id, Name: "fixture", Available: true}}
		selectTabThroughStrip(t, g, hud.TabProjects)
		w := &f.workspace
		*w = workspacePanel{id: id, mode: "files", dir: ".", entries: []domain.WorkspaceEntry{{Name: "hidden.txt"}}}
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		hasFile := func() bool {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == "hidden.txt" {
					return true
				}
			}
			return false
		}
		if !hasFile() {
			t.Fatal("fixture file was not visible", width)
		}
		withdraw := func(session string) {
			stopped := false
			f.live = liveDirectory{project: id, session: session, cancel: func() {
				stopped = true
			}, withdrawn: make(chan struct{}, 1), listing: make(chan workspaceReply, 1)}
			f.live.withdrawn <- struct{}{}
			g.applyLiveDirectory()
			if !stopped || f.live.listing != nil || !g.layoutDirty {
				t.Fatal("old stream or listing survived withdrawal")
			}
		}
		f.pending = make(chan projectResult, 1)
		f.pending <- projectResult{workspace: &workspaceReply{request: domain.WorkspaceRequest{Action: "list", ProjectID: id}, view: domain.WorkspaceView{Entries: w.entries}}}
		withdraw("")
		g.pollProjects()
		if hasFile() || len(w.entries) != 0 || w.report == "" || f.discardWorkspaceReply {
			t.Fatal("late reply restored a protected row", width)
		}
		g.applyWorkspace(&workspaceReply{request: domain.WorkspaceRequest{ProjectID: id, Action: "list"}, view: domain.WorkspaceView{Entries: []domain.WorkspaceEntry{{Name: "hidden.txt"}}}})
		if !hasFile() || f.live.cancel != nil {
			t.Fatal("successful re-grant did not allow a fresh watch")
		}
		w.mode, w.runID, w.report = "terminal-session", "session", "visible output"
		if hasFile() || g.terminalOutput == nil {
			t.Fatal("missing terminal fixture")
		}
		withdraw("session")
		if hasFile() || w.mode != "terminal" || w.report == "visible output" || w.runID != "" || g.terminalOutput != nil {
			t.Fatal("terminal output survived withdrawal", width)
		}
	}
}
