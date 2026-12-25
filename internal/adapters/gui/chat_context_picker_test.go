//go:build gui

// Exercises context selection in the rendered chooser at phone and desktop widths.
// Optional PNG evidence captures the same modal used for keyboard and touch.
package gui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestRenderedContextSelection(t *testing.T) {
	for _, width := range []int{390, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			g := horizontalGame()
			defer g.Close()
			g.Layout(width, 844)
			selectTabThroughStrip(t, g, hud.TabGlobalSession)
			a, pane := g.currentChatTerminal()
			if width == 390 {
				pane.view = ""
			}
			model := domain.ModelRef{Provider: "ollama", Name: "fixture"}
			g.planning.picker = modelPicker{address: a, loaded: true, settings: domain.ModelSettings{Session: model, CanDefault: true, Default: domain.ModelDefault{ContextSize: 16384}}, options: []domain.ModelOption{{Model: model, ContextTokens: 65536}}}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			open := hud.ActionAddress{Operation: "open", Kind: "context-size-picker", Target: a.session}
			g.invokeAction(open)
			renderNavigation(g)
			if g.actions.panelTitle != "Context size" || !g.actions.pane.GetWidget().Rect.In(g.choiceBounds()) {
				t.Fatal("context chooser outside chat")
			}
			sizeFound := false
			for _, choice := range g.actions.choices {
				if choice.Address.Target == "32768" {
					g.invokeAction(choice.Address)
					sizeFound = true
					break
				}
			}
			if !sizeFound || len(g.actions.choices) != 2 {
				t.Fatal("missing scope choices")
			}
			g.invokeAction(g.actions.choices[0].Address)
			g.rebuildUI(g.shell.Snapshot())
			if g.chatContextSize(a) != 32768 || g.planning.meter.limit() != 32768 {
				t.Fatal("chat context override did not reach meter")
			}
			renderNavigation(g)
			g.invokeAction(open)
			renderNavigation(g)
			if g.choiceBounds().Empty() {
				t.Fatal("empty context chooser")
			}
			capture := os.Getenv("APPARAT_CONTEXT_PICKER_PNG")
			if capture != "" {
				ebiten.SetWindowSize(width, 844)
				frame := &inventoryCapture{g: g, path: capture}
				err := ebiten.RunGame(frame)
				if err != nil || frame.err != nil {
					t.Fatal(err, frame.err)
				}
			}
			g.invokeAction(g.actions.choices[0].Address)
			g.planning.picker.settings.Default.ContextSize = 65536
			if g.chatContextSize(a) != 65536 {
				t.Fatal("restored inheritance missed scope default change")
			}
		})
	}
}

func (s *planningTestStore) DecideChatTerminal(_ context.Context, a domain.ChatAddress, call string, d domain.TerminalDecision) error {
	s.saved = domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Input: call, Decision: &d}
	return nil
}

func TestRunAttachmentComposer(t *testing.T) {
	for _, size := range [][2]int{{390, 462}, {390, 844}, {1280, 900}} {
		g := horizontalGame()
		t.Cleanup(g.Close)
		g.Layout(size[0], size[1])
		f := &g.projects
		f.store = layoutRegistry{}
		const project = "worker-fixture/project"
		f.rows = []domain.Project{{ID: project, Name: "fixture", Available: true}}
		selectTabThroughStrip(t, g, hud.TabProjects)
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		g.runtimeInfo.Queries = &outputRecorder{}
		w := &f.workspace
		const thread = "01M00000000000000000000002"
		*w = workspacePanel{id: project, mode: "conversation", dir: ".", thread: thread, chatDraft: true, agentThread: true, message: "draft"}
		find := func(label string) *widget.Button {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == label {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing button", size, label)
			return nil
		}
		receive := func(action string) *workspaceReply {
			f.workers.Wait()
			if f.pending == nil {
				t.Fatal("missing request", size, action)
			}
			r := (<-f.pending).workspace
			f.pending = nil
			if r == nil || r.request.Action != action || r.request.ProjectID != project || r.request.Thread != thread {
				t.Fatal("wrong conversation or operation", size, action)
			}
			return r
		}
		button := find("Attach a run")
		query := g.queryActions("attach a run", false)
		if !query.Exact || len(query.Choices) != 1 {
			t.Fatal("missing picker action", size)
		}
		w.thread = "01M00000000000000000000003"
		button.Click()
		event.ExecuteDeferred()
		g.invokeAction(query.Choices[0].Address)
		if f.pending != nil || g.actions.prompt == "" {
			t.Fatal("stale conversation entered picker")
		}
		g.closeActionScreen()
		w.thread = thread
		g.voiceCommand("open attach a run")
		row := domain.WorkspaceChoice{ID: "01M00000000000000000000001", Label: "Snapshot"}
		r := receive("runs")
		r.view.Choices = []domain.WorkspaceChoice{row}
		g.applyWorkspace(r)
		snapshot := find("Snapshot")
		center, _ := g.pttCenter()
		if snapshot.GetWidget().Rect.Max.X > center-pttRadius {
			t.Error("run row enters microphone column", size, snapshot.GetWidget().Rect, center)
		}
		snapshot.Click()
		event.ExecuteDeferred()
		if w.attachment != row.ID || w.message != "draft" || f.pending != nil {
			t.Fatal("selection changed draft or posted", size)
		}
		find("Send").Click()
		event.ExecuteDeferred()
		r = receive("agent-post")
		if r.request.RelatedRun != row.ID || r.request.Argument != "draft" || r.request.ID != thread {
			t.Fatal("wrong run or turn", size)
		}
		r.err = context.DeadlineExceeded
		g.applyWorkspace(r)
		if w.attachment != row.ID || w.message != "draft" {
			t.Fatal("temporary outage lost selection", size)
		}
		f.chatRead = make(chan workspaceReply, 1)
		f.chatRead <- workspaceReply{request: r.request, view: domain.WorkspaceView{Choices: []domain.WorkspaceChoice{row}}}
		r.err = httpapi.ErrDenied
		g.applyWorkspace(r)
		if w.attachment != "" || w.attachmentLabel != "" || w.message != "draft" || f.chatRead != nil {
			t.Error("denied submission retained a protected run or lost draft", size)
		}
		w.chatDraft = false
		w.attachment, w.attachmentLabel = row.ID, row.Label
		w.choices = []domain.WorkspaceChoice{row}
		w.threadTitle = "private"
		f.chatRead = make(chan workspaceReply, 1)
		f.chatRead <- workspaceReply{request: domain.WorkspaceRequest{Action: "agent-chat", ProjectID: project, Thread: thread}, err: httpapi.ErrDenied}
		g.pollProjectConversation()
		if w.threadTitle != "" || len(w.choices) != 0 || w.attachmentLabel != "" || w.message != "draft" || w.readIssue == "" {
			t.Error("background denial did not remove owner data or retain the draft", size)
		}
	}
}

// A slow owner can acknowledge a previous post while the user edits the next draft.
func TestProjectDraftDuringPost(t *testing.T) {
	for _, action := range []string{"post", "agent-post"} {
		t.Run(action, func(t *testing.T) {
			g := horizontalGame()
			defer g.Close()
			w := &g.projects.workspace
			q := domain.WorkspaceRequest{ProjectID: "p", Thread: "saved", ID: "turn", Action: action, Argument: "first", RelatedRun: "before"}
			for _, changed := range []bool{false, true} {
				*w = workspacePanel{id: q.ProjectID, mode: "conversation", thread: q.Thread, message: q.Argument, argument: q.Argument, attachment: q.RelatedRun, attachmentLabel: "previous", lastChatRequest: q}
				if changed {
					w.message = "next\nline"
					w.attachment, w.attachmentLabel = "after", "new"
				}
				g.applyWorkspace(&workspaceReply{request: q, err: context.DeadlineExceeded})
				if w.message == "" || w.lastChatRequest.ID != q.ID || w.attachment == "" {
					t.Fatal("lost pending draft or retry identity")
				}
				g.applyWorkspace(&workspaceReply{request: q})
				if changed && (w.message != "next\nline" || w.attachment != "after" || w.attachmentLabel != "new") {
					t.Fatal("acknowledgement cleared later edits")
				}
				if !changed && (w.message != "" || w.attachment != "" || w.attachmentLabel != "") {
					t.Fatal("submitted text or attachment stayed selected")
				}
				if w.lastChatRequest.ID != "" || w.argument != "" {
					t.Fatal("completed request retained staged text")
				}
			}
		})
	}
}

func TestProjectDraftHistory(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		first := domain.WorkspaceChoice{ID: w.thread, State: "session", Label: "Same title"}
		second := domain.WorkspaceChoice{ID: "01M7QZQGAVAVCRGVB7ET1A5QGW", State: "session", Label: first.Label}
		g.runtimeInfo.Queries = &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		open := func(item domain.WorkspaceChoice) {
			g.openProjectConversation(item)
			g.projects.workers.Wait()
			g.pollProjects()
		}
		w.message, w.attachment, w.attachmentLabel = "first draft", "run", "sample"
		open(second)
		if w.message != "" || w.attachment != "" {
			t.Fatal("draft crossed threads")
		}
		w.message = "second draft"
		open(first)
		if w.message != "first draft" || w.attachment != "run" || w.attachmentLabel != "sample" {
			t.Fatal("lost first draft after switching sessions")
		}
		open(second)
		if w.message != "second draft" {
			t.Fatal("lost second draft")
		}
		g.clearDeniedWorkspaceRows()
		open(first)
		if w.message != "first draft" || w.attachment != "" || w.attachmentLabel != "" {
			t.Fatal("denial restored run metadata or lost typed text")
		}
	}
}

func TestUnpostedProjectDrafts(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		history := func() {
			g.workspaceBack()
			g.projects.workers.Wait()
			g.pollProjects()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		g.newProjectChat()
		first := draftKey{w.thread, w.agentThread}
		w.message = "private text"
		w.lastChatRequest = domain.WorkspaceRequest{Action: "agent-post", Thread: first.id, ID: first.id, Argument: w.message, Text: "unrelated"}
		g.newProjectChat()
		second := draftKey{w.thread, w.agentThread}
		w.message = "another draft"
		history()
		if len(g.unpostedThreads("p")) != 2 {
			t.Fatal("missing unposted conversation")
		}
		match := g.queryActions(first.title(), false)
		if !match.Exact || len(match.Choices) != 1 || match.Choices[0].Address.Kind != "chat-draft" {
			t.Fatal("missing draft action")
		}
		address := match.Choices[0].Address
		before := len(recorder.requests)
		g.invokeAction(address)
		if w.thread != first.id || !w.chatDraft || w.message != "private text" || w.lastChatRequest.ID != first.id || w.lastChatRequest.Text != "" || g.projects.pending != nil || len(recorder.requests) != before {
			t.Fatal("draft navigation submitted work or lost retry identity")
		}
		history()
		var selected *widget.Button
		for _, target := range g.bodyTargets() {
			if strings.Join(strings.Fields(focusLabel(target.w)), " ") == second.title() {
				selected, _ = target.w.(*widget.Button)
			}
		}
		if selected == nil || selected.GetWidget().Rect.Max.X > width {
			t.Fatal("missing rendered draft row", width)
		}
		w.choices = []domain.WorkspaceChoice{{ID: second.id, State: "session"}}
		selected.Click()
		event.ExecuteDeferred()
		if w.mode != "chat" || len(g.unpostedThreads("p")) != 1 {
			t.Fatal("stale draft overrode owner confirmation")
		}
		w.choices = nil
		selected.Click()
		event.ExecuteDeferred()
		if w.thread != second.id || w.message != "another draft" || !w.chatDraft || g.projects.pending != nil {
			t.Fatal("draft row opened wrong session")
		}
		history()
		g.projects.withdrawnProject = "p"
		if len(g.unpostedThreads("p")) != 0 {
			t.Fatal("withdrawn workspace offered draft")
		}
		g.projects.withdrawnProject = ""
		*w = workspacePanel{id: "other", mode: "chat"}
		g.invokeAction(address)
		if w.message != "" || w.thread != "" || len(w.drafts) != 0 {
			t.Fatal("old draft action escaped workspace")
		}
		for _, req := range recorder.requests {
			if req.Action != "threads" {
				t.Fatal("draft activation reached owner", req.Action)
			}
		}
	}
}

func TestProjectDraftLock(t *testing.T) {
	g := renderedChatFixture(t, 390, "p")
	w := &g.projects.workspace
	g.serviceProjection.identity = "first"
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	old := w.composer
	if old == nil {
		t.Fatal("missing composer")
	}
	g.ui.SetFocusedWidget(old.TextInput)
	old.insert("saved")
	g.newProjectChat()
	old.insert("late")
	old.submit()
	if w.message != "" || g.projects.pending != nil {
		t.Fatal("detached composer changed the new session")
	}
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	if w.composer == old || w.composer.body != "" || len(w.drafts) != 1 {
		t.Fatal("reused the old editor")
	}
	active := w.composer
	active.insert("new")
	if w.message != "new" {
		t.Fatal("new composer not editable")
	}
	updates := make(chan ServiceProjection, 1)
	g.serviceUpdates = updates
	updates <- ServiceProjection{directoryLocked: true}
	g.receiveServices()
	active.insert("after lock")
	if w.message != "" || len(w.drafts) != 0 || w.composer != nil {
		t.Fatal("previous drafts available after personal lock")
	}
}
