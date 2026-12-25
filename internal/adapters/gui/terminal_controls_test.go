//go:build gui

// Exercise stale and deferred terminal controls with an inert request recorder.
// Keys, resizing and control changes must never follow a replacement shell.
package gui

import (
	"context"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

type terminalControlRecorder struct {
	*planningTestStore
	request domain.WorkspaceRequest
	calls   int
}

func (s *terminalControlRecorder) ChatTerminal(_ context.Context, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	s.request = q
	s.calls++
	return domain.WorkspaceView{}, nil
}

func TestTerminalControlTarget(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			g := renderedChatFixture(t, width, project)
			store := &terminalControlRecorder{planningTestStore: attachPlanningTestStore(g)}
			g.runtimeInfo.Queries = store
			_, pane := g.currentChatTerminal()
			pane.selected, pane.host, pane.environment, pane.state, pane.view = "first", "origin", "isolated", "Running", "terminal"
			pane.controls = true
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			button := func(name string) *widget.Button {
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				for _, target := range g.bodyTargets() {
					if focusLabel(target.w) == name {
						return target.w.(*widget.Button)
					}
				}
				t.Fatal("missing terminal control", name)
				return nil
			}
			click := func(b *widget.Button) {
				b.Click()
				event.ExecuteDeferred()
			}
			check := func(label string) {
				if pane.pending != nil {
					<-pane.pending
					pane.pending = nil
					t.Errorf("stale terminal control dispatched after %s", label)
				}
			}
			for _, name := range []string{"Interrupt", "Left", "Take control", "End terminal", "80x24", "Retained output"} {
				pane.controls = true
				b := button(name)
				pane.selected = "other"
				click(b)
				check(name)
				pane.selected = "first"
			}
			pane.controls = true
			pane.historyCursor, pane.readingHistory, pane.controls = "older", true, false
			older := button("Older output")
			pane.historyCursor = "changed"
			click(older)
			check("changed cursor")
			pane.readingHistory, pane.controls = false, true
			pane.pending = make(chan workspaceReply)
			click(button("Interrupt"))
			if pane.deferred == nil {
				t.Fatal("screen poll lost the deferred interrupt")
			}
			pane.pending = nil
			pane.host = "replacement"
			g.pollChatTerminal()
			check("host handoff")
			pane.host = "origin"
			var previous catalogAction
			for _, action := range g.actionCatalog() {
				if action.Address.Kind == "terminal-key" && action.Name == "Interrupt" {
					previous = action
				}
			}
			if previous.open == nil || previous.Address.Operation != "task" {
				t.Fatal("missing interrupt task")
			}
			pane.environment = "host-account"
			previous.open()
			check("shell environment")
			for _, choice := range g.queryActions("open interrupt", true).Choices {
				if choice.Address.Kind == "terminal-key" {
					t.Fatal("input offered as navigation")
				}
			}
			match := g.queryActions("interrupt", false)
			if !match.Exact || len(match.Choices) != 1 || match.Choices[0].Address.Operation != "task" {
				t.Fatal("missing directory entry")
			}
			g.invokeAction(previous.Address)
			check("old task address")
			g.closeActionScreen()
			click(button("Interrupt"))
			if pane.pending == nil {
				t.Fatal("current interrupt missing")
			}
			<-pane.pending
			pane.pending = nil
			if store.calls != 1 || store.request.ID != pane.selected || store.request.Argument != "\x03" || store.request.Action != "chat-terminal-input" {
				t.Fatal("wrong dispatch")
			}
		}
	}
}

func TestTerminalHitTestPreservesRows(t *testing.T) {
	m := literalTerminalLayout("long first row\nx\n\n\tend", 400, 14, false)
	line := float64(terminalLineHeight(14))
	for _, c := range []struct {
		x, y float64
		want int
	}{{300, line + 1, 16}, {300, 2*line + 1, 17}, {0, 3*line + 1, 18}, {50, 3*line + 1, 19}} {
		got := m.position(c.x, c.y)
		if got != c.want {
			t.Errorf("position(%v,%v)=%d, want %d", c.x, c.y, got, c.want)
		}
	}
}

func TestWorkspaceTerminalTarget(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		*w = workspacePanel{id: "p", mode: "terminal-session", runID: "first", terminalDraft: "draft"}
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		button := func(name string) *widget.Button {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == name {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing workspace terminal control", name)
			return nil
		}
		click := func(b *widget.Button) {
			b.Click()
			event.ExecuteDeferred()
			g.projects.workers.Wait()
		}
		stale := button("Send line")
		w.runID = "other"
		click(stale)
		if len(recorder.requests) != 0 || w.argument != "" {
			t.Fatal("draft followed another run")
		}
		end := button("End session")
		click(end)
		click(end)
		if len(recorder.requests) != 0 || w.confirmation == "" {
			t.Fatal("first press bypassed review")
		}
		confirm := button("Confirm End session")
		w.runID = "first"
		click(confirm)
		if len(recorder.requests) != 0 {
			t.Fatal("confirmation followed another run")
		}
		w.runID = "other"
		click(button("Confirm End session"))
		if len(recorder.requests) != 1 || recorder.requests[0].ID != "other" || recorder.requests[0].Action != "terminal-stop" {
			t.Fatal("wrong session control")
		}
	}
}

func TestWorkspaceTerminalIsolation(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		*w = workspacePanel{id: "p", mode: "terminal-session", runID: "first", message: "unsent chat", thread: "history", path: "edited", base: "revision", lines: []string{"unsaved edit"}}
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		task := func(label string) domain.WorkspaceRequest {
			t.Helper()
			for _, action := range g.workspaceTerminalTasks() {
				if action.Name != label {
					continue
				}
				action.open()
				g.projects.workers.Wait()
				g.pollProjects()
				return recorder.requests[len(recorder.requests)-1]
			}
			t.Fatal("missing terminal action", label)
			return domain.WorkspaceRequest{}
		}
		q := task("Send line")
		if q.Argument != "\r" || q.Text != "" || q.Thread != "" || q.Base != "" || q.Path != "." || w.message != "unsent chat" {
			t.Errorf("width %d: terminal received chat=%v file=%v thread=%v, chat lost=%v", width, q.Argument != "\r", q.Text != "", q.Thread != "", w.message == "")
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		for _, target := range g.bodyTargets() {
			field, ok := target.w.GetWidget().CustomData.(*documentSurface)
			if ok && field.draft == &w.terminalDraft {
				if field.body != "" {
					t.Fatal("terminal editor inherited text")
				}
				field.insert("shell")
				break
			}
		}
		if task("Refresh screen").Argument != "" || w.terminalDraft != "shell" {
			t.Error("passive refresh disturbed input")
		}
		if task("Send text without Enter").Argument != "shell" || w.terminalDraft != "" || w.message != "unsent chat" {
			t.Error("explicit input crossed drafts")
		}
		w.terminalDraft = "next"
		for _, size := range []string{"40x20", "80x24", "120x40"} {
			q = task(size)
			if q.ID != "first" || q.Action != "terminal-resize" || q.Argument != size || w.terminalDraft != "next" {
				t.Fatal("resize changed the session or input")
			}
		}
		task("Retained output")
		w.cursor = "page"
		q = task("Older output")
		if q.Action != "terminal-history" || q.Argument != "page" || w.cursor != "" || w.terminalDraft != "next" {
			t.Fatal("history lost cursor or draft")
		}
		g.workspaceBack()
		g.projects.workers.Wait()
		g.pollProjects()
		if w.mode != "terminal-session" || w.terminalDraft != "next" {
			t.Fatal("back from output lost draft")
		}
		for _, action := range []string{"terminal-input", "terminal-history"} {
			g.applyWorkspace(&workspaceReply{request: domain.WorkspaceRequest{Action: action, ProjectID: w.id, ID: w.runID}, err: domain.ErrWorkerDenied})
			if action == "terminal-input" && (w.terminalDraft != "next" || w.runID != "first") {
				t.Fatal("control denial removed view")
			}
		}
		if w.mode != "terminal" || w.runID != "" || w.terminalDraft != "" || w.message != "unsent chat" || len(g.workspaceTerminalTasks()) != 0 {
			t.Fatal("terminal withdrawal crossed draft boundary")
		}
	}
}

func TestWorkspaceChatReturn(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, saved := range []bool{false, true} {
			for _, draft := range [][2]string{{"unsent", ""}, {"", "run"}, {"unsent", "run"}} {
				g := renderedChatFixture(t, width, "p")
				w := &g.projects.workspace
				*w = workspacePanel{id: "p", dir: "."}
				recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
				g.runtimeInfo.Queries = recorder
				g.newProjectChat()
				id := w.thread
				w.chatDraft = !saved
				w.message = draft[0]
				w.attachment = draft[1]
				g.openWorkspaceTab("terminal", "terminal-list")
				g.projects.workers.Wait()
				g.pollProjects()
				g.openWorkspaceTab("chat", "threads")
				if g.projects.pending != nil {
					g.projects.workers.Wait()
					g.pollProjects()
				}
				if w.mode != "conversation" || w.thread != id || w.message != draft[0] || w.attachment != draft[1] || w.chatDraft == saved {
					t.Errorf("Chat lost draft on return width=%d saved=%v", width, saved)
				}
				if saved {
					if len(recorder.requests) != 2 || recorder.requests[1].Action != "agent-chat" || recorder.requests[1].Thread != id {
						t.Error("missing history read for original conversation")
					}
				} else if len(recorder.requests) != 1 {
					t.Error("unposted draft triggered a remote request")
				}
				g.newProjectChat()
				if w.thread == id || w.message != "" || w.attachment != "" {
					t.Error("new conversation inherited another draft")
				}
			}
		}
	}
}

func TestNativeTerminalWithdrawal(t *testing.T) {
	for _, outcome := range []string{"accept", "cancel", "withdraw"} {
		g := renderedChatFixture(t, 390, "worker-fixture/shell")
		f := &g.projects
		w := &f.workspace
		w.mode, w.runID, w.terminalDraft, w.message = "terminal-session", "session", "before", "unsent"
		g.runtimeInfo.PromptValue = func(label, value string, single bool) (string, bool) {
			if label != "Terminal input" || value != "before" || single {
				t.Error("wrong native terminal field")
			}
			return "after", outcome != "cancel"
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		for _, target := range g.bodyTargets() {
			if focusLabel(target.w) == "before" {
				target.w.(*widget.Button).Click()
				event.ExecuteDeferred()
				break
			}
		}
		if f.pending == nil {
			t.Fatal("missing native terminal prompt")
		}
		f.workers.Wait()
		want := "after"
		switch outcome {
		case "cancel":
			want = "before"
		case "withdraw":
			f.live = liveDirectory{project: w.id, session: w.runID, cancel: func() {}, withdrawn: make(chan struct{}, 1)}
			f.live.withdrawn <- struct{}{}
			g.applyLiveDirectory()
			want = ""
		}
		g.pollProjects()
		if w.terminalDraft != want || w.message != "unsent" || f.discardWorkspaceReply {
			t.Errorf("%s: native completion escaped terminal ownership", outcome)
		}
	}
}

func TestChatTerminalLabelBounds(t *testing.T) {
	for _, project := range []string{"", "p"} {
		for _, width := range []int{360, 390, 1280} {
			g := renderedChatFixture(t, width, project)
			a, pane := g.currentChatTerminal()
			pane.view = "split"
			pane.host = "fixture-host-with-a-long-display-name"
			pane.environment = "Isolated shell · read-only checkout · offline"
			limit := g.terminalPaneWidth(a, pane)
			messages := planningColumn()
			g.chatReadStatus(messages, "New project conversation. Send a message to start this session.", false)
			messages.Validate()
			textWidth, _ := messages.PreferredSize()
			if textWidth > g.chatPaneWidth() {
				t.Errorf("message exceeds pane at %d", width)
			}
			if width < 500 {
				pane.selected, pane.state = "fixture", "Running"
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				for _, label := range []string{"Terminal sessions", "Terminal controls", "Paste"} {
					checkProjectBarFocus(t, g, label)
				}
			}
			for _, label := range []*widget.Text{g.terminalHeading(a, pane), g.chatTerminalLabel(a, pane, "Terminal unavailable. Reopen it from Terminal sessions.")} {
				label.Validate()
				w, _ := label.PreferredSize()
				if w > limit {
					t.Errorf("width %d project=%v text width %d exceeds pane %d", width, project != "", w, limit)
				}
			}
		}
	}
}
