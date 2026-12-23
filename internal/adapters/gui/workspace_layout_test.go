//go:build gui

// Exercises layout rebuilds while a project draft has keyboard focus.
// Checks that scroll and edit state follow the selected file across the pane breakpoint.
package gui

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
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

func TestProjectChatViewport(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.projects.store = layoutRegistry{}
	g.projects.rows = []domain.Project{{ID: "p", Name: "Workspace-on-a-long-hostname", RemoteHost: "test-host", Branch: "main", Available: true}}
	g.Layout(390, 844)
	selectTabThroughStrip(t, g, hud.TabProjects)
	g.detailOpen[hud.TabProjects] = true
	w := &g.projects.workspace
	*w = workspacePanel{id: "p", mode: "conversation", agentThread: true, thread: "01M00000000000000000000000", threadTitle: "Recovery", message: "draft"}
	w.contextUsage = domain.ContextUsage{Tokens: 2800, Reported: true}
	w.contextOverride = 262144
	w.choices = []domain.WorkspaceChoice{{State: "user", Label: "question"}, {State: "assistant", Label: "response"}}
	g.selectSection(hud.TabProjects, len(projectEntrySections))
	_, terminal := g.currentChatTerminal()
	if terminal == nil {
		t.Fatal("missing project terminal")
	}
	terminal.view = ""
	var editor *widget.TextInput
	for _, size := range [][2]int{{390, 844}, {390, 462}, {360, 520}, {390, 844}, {1280, 900}} {
		g.Layout(size[0], size[1])
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		pane := g.planning.jumpPane
		if pane == nil {
			t.Fatal("missing transcript")
		}
		path := os.Getenv("APPARAT_PROJECT_CHAT_PNG")
		if path != "" && os.Getenv("APPARAT_PROJECT_CHAT_HEIGHT") == strconv.Itoa(size[1]) {
			capture := &inventoryCapture{g: g, path: path}
			err := ebiten.RunGame(capture)
			if err != nil || capture.err != nil {
				t.Fatal(err, capture.err)
			}
			return
		}
		rect := pane.ViewRect()
		slot := g.planning.pttSlot.Rect
		if pane.ScrollTop != 1 && size[0] < 500 && pane.ContentRect().Dy() > rect.Dy() {
			t.Error("lost the latest reply", size, pane.ScrollTop)
		}
		if rect.Dy() < 120 || rect.Min.Y < 0 || rect.Max.Y > slot.Min.Y || slot.Max.Y > g.height {
			t.Errorf("layout %v transcript %v PTT %v", size, rect, slot)
		}
		if editor == nil {
			for _, target := range g.bodyTargets() {
				field, ok := target.w.GetWidget().CustomData.(*documentSurface)
				if ok && field.draft == &w.message {
					editor = field.TextInput
					g.ui.SetFocusedWidget(editor)
					break
				}
			}
		}
		if editor == nil || g.ui.GetFocusedWidget() != editor || w.message != "draft" {
			t.Fatal("lost draft focus", size)
		}
		if editor.GetWidget().Rect.Overlaps(rect) || editor.GetWidget().Rect.Overlaps(slot) {
			t.Fatal("overlapping composer", size, editor.GetWidget().Rect, rect, slot)
		}
	}
}

func TestWithdrawnProjectCatalog(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		t.Cleanup(g.Close)
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabProjects)
		f := &g.projects
		f.store = recoveringCatalog{}
		f.active, f.catalogInitialized, f.catalogLoaded = true, true, true
		const id = "worker-fixture/removed"
		f.rows = []domain.Project{{ID: id, Name: "Fixture", Available: true}}
		f.workspace = workspacePanel{id: id, mode: "files", dir: "."}
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		hasTarget := func() bool {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, item := range g.actionCatalog() {
				if item.Address.Target == id || item.Address.Owner == id {
					return true
				}
			}
			return false
		}
		if !hasTarget() {
			t.Fatal("fixture action unavailable", width)
		}
		f.pending = make(chan projectResult, 1)
		f.catalogReading = true
		f.pending <- projectResult{reload: true, rows: []domain.Project{{ID: id, Name: "Stale"}}}
		f.live = liveDirectory{project: id, cancel: func() {
		}, withdrawn: make(chan struct{}, 1)}
		f.live.withdrawn <- struct{}{}
		g.applyLiveDirectory()
		if hasTarget() {
			t.Fatal("withdrawn command remained available during refresh", width)
		}
		g.pollProjects()
		if len(f.rows) > 0 && f.rows[0].Name == "Stale" {
			t.Fatal("accepted pre-withdrawal catalog", width)
		}
		g.pollProjects()
		f.workers.Wait()
		g.pollProjects()
		if len(f.rows) != 1 || f.rows[0].ID != "returned" || g.detailOpen[hud.TabProjects] || f.workspace.id != "" || hasTarget() {
			t.Fatal("withdrawn project remained selectable", width)
		}
		g.pollProjects()
		if f.pending != nil {
			t.Fatal("catalog refresh loop")
		}
	}
}

func TestTaskOutputControls(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		t.Cleanup(g.Close)
		g.Layout(width, 844)
		g.projects.store = layoutRegistry{}
		selectTabThroughStrip(t, g, hud.TabProjects)
		w := &g.projects.workspace
		const run = "01M00000000000000000000000"
		const local = "01M00000000000000000000001"
		show := func(id string) {
			g.projects.rows = []domain.Project{{ID: id, Name: "fixture", Available: true}}
			*w = workspacePanel{id: id, mode: "output-options", runID: run, outputDetails: "fixture"}
			g.detailOpen[hud.TabProjects] = true
			g.selectSection(hud.TabProjects, len(projectEntrySections))
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		visible := func(label string) bool {
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == label {
					return true
				}
			}
			return false
		}
		show("worker-fixture/" + local)
		if visible("Delete output") || g.queryActions("open review output deletion", true).Exact {
			t.Fatal("remote output offered local deletion", width)
		}
		show(local)
		if !visible("Delete output") {
			t.Fatal("local output missing deletion", width)
		}

		match := g.queryActions("open review output deletion", true)
		if !match.Exact || len(match.Choices) != 1 {
			t.Fatal("missing output review", width)
		}
		key := match.Choices[0].Address
		g.voiceCommand("open review output deletion")
		if focusLabel(g.nav.target.w) != "Delete output" || w.confirmation != "" || g.projects.pending != nil {
			t.Fatal("review must only focus", width, focusLabel(g.nav.target.w), len(g.bodyTargets()), g.actions.mode, g.projects.pending != nil, g.inWorkspace(), w.mode)
		}
		b := g.nav.target.w.(*widget.Button)
		b.Click()
		event.ExecuteDeferred()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if !visible("Confirm Delete output") || g.projects.pending != nil {
			t.Fatal("first activation must require confirmation", width)
		}
		g.invokeAction(key)
		if focusLabel(g.nav.target.w) != "Confirm Delete output" || g.projects.pending != nil {
			t.Fatal("review confirmed deletion", width)
		}
		old := g.nav.target.w.(*widget.Button)
		w.runID = "01M00000000000000000000002"
		old.Click()
		event.ExecuteDeferred()
		g.invokeAction(key)
		if !strings.Contains(g.actions.prompt, "no longer available") || g.projects.pending != nil || w.readIssue != "" {
			t.Fatal("stale output action survived", width)
		}
		g.closeActionScreen()
		g.workspaceBack()
		if w.mode != "result" || w.confirmation != "" {
			t.Fatal("Back retained confirmation", width)
		}
		show(local)
		checkOutputConfirmation(t, g, local, run)
	}
}
