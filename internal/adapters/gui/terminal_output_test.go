//go:build gui

// Exercises terminal clipboard operations through the rendered chat controls.
// Verifies literal bytes, frozen display, view changes and stale session callbacks.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestTerminalOutputClipboard(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		attachPlanningTestStore(g)
		g.planning.current.TerminalHost = "test-device"
		_, pane := g.currentChatTerminal()
		pane.selected = "session-a"
		pane.state = "Running"
		pane.view = "terminal"
		value := "  café\tλ\n  tail"
		pane.screen = value
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		o := g.terminalOutput
		p := &o.passage
		origin := p.view.Rect.Min
		if !g.beginBubble(origin.X+5, origin.Y+5, false, 0) {
			t.Fatal("live terminal did not receive mouse selection")
		}
		g.selectPassage(0, len(value))
		g.finishBubble()
		o.live.enqueue("")
		pane.screen = "new revision"
		renderNavigation(g)
		if p.selected() != value || p.copy.GetWidget().Disabled {
			t.Fatal("lost selection on refresh")
		}
		var copied string
		g.runtimeInfo.CopyText = func(s string) error {
			copied = s
			return nil
		}
		g.bodyScrollCancelUpdates = 0
		p.copy.Click()
		event.ExecuteDeferred()
		if copied != value {
			t.Fatal("copy changed terminal bytes", copied)
		}
		pane.view = "split"
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if g.terminalOutput != o || p.selected() != value {
			t.Fatal("same terminal lost snapshot")
		}
		g.runtimeInfo.PasteText = func() (string, error) {
			return "echo café", nil
		}
		cPressed := func(key ebiten.Key) bool {
			return key == ebiten.KeyC
		}
		copied = ""
		o.live.controlKeys(true, cPressed)
		if copied != value || pane.queue != "" {
			t.Fatal("copy chord sent shell input")
		}
		o.live.controlKeys(false, cPressed)
		if pane.queue != "\x03" {
			t.Fatal("interrupt chord did not send ETX")
		}
		pane.queue = ""
		o.live.controlKeys(true, func(key ebiten.Key) bool {
			return key == ebiten.KeyV
		})
		if pane.queue != "echo café" || p.selected() != "" {
			t.Fatal("paste added bytes or kept frozen output")
		}
		stale := o.live
		pane.selected = "session-b"
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		stale.paste()
		if pane.queue != "echo café" || g.terminalOutput == o {
			t.Fatal("stale paste reached new terminal")
		}
		pane.history = value
		pane.readingHistory = true
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		h := g.terminalOutput
		if h.live != nil || h.source != value || h.id.page != "history" {
			t.Fatal("history source")
		}
		g.bubbleText.pending = &h.passage
		g.selectPassage(2, len("  café"))
		h.copySelection()
		if copied != "café" {
			t.Fatal("history copy")
		}
		pane.readingHistory = false
		pane.view = ""
		if g.desktopPlanning() {
			g.newPlanning()
			g.planning.current.TerminalHost = "other-device"
		}
		g.rebuildUI(g.shell.Snapshot())
		if g.terminalOutput != nil || len(g.terminalClipboardActions()) != 0 {
			t.Fatal("stale terminal actions")
		}
		g.Close()
	}
}

func TestTerminalLiteralWrap(t *testing.T) {
	value := "\t git **café**\n\n    two repeated repeated\n"
	for _, width := range []int{44, 400} {
		m := literalTerminalLayout(value, width, 14, true)
		if m.plain.String() != value {
			t.Fatal("literal output changed", m.plain.String())
		}
		for _, r := range m.runs {
			if value[r.start:r.start+len(r.value)] != r.value {
				t.Fatal("bad hit-test range")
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

func TestProjectTerminalClipboardViews(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.projects.store = layoutRegistry{}
	g.projects.rows = []domain.Project{{ID: "p", Name: "workspace", Available: true}}
	selectTabThroughStrip(t, g, hud.TabProjects)
	w := &g.projects.workspace
	*w = workspacePanel{id: "p", thread: "01M7QZQGAVAVCRGVB7ET1A5QGV", agentThread: true, mode: "conversation"}
	g.detailOpen[hud.TabProjects] = true
	g.selectSection(hud.TabProjects, len(projectEntrySections))
	_, pane := g.currentChatTerminal()
	pane.view, pane.state, pane.selected, pane.screen = "split", "Running", "s", "clipboard"
	for _, page := range []string{"split", "terminal", "ended", "history", "terminal-session", "terminal-history"} {
		switch page {
		case "split", "terminal":
			pane.view = page
		case "ended":
			pane.state = "Ended"
		case "history":
			pane.readingHistory = true
			pane.history = "clipboard"
		default:
			w.mode, w.runID, w.report = page, "standalone", "clipboard"
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		o := g.terminalOutput
		if o == nil || o.source != "clipboard" || o.id.chat.project != "p" {
			t.Fatal("missing project terminal", page)
		}
		origin := o.passage.view.Rect.Min
		if !g.beginBubble(origin.X+5, origin.Y+5, true, 0) {
			t.Fatal("touch did not reach terminal", page, origin)
		}
		g.selectPassage(0, 4)
		g.finishBubble()
		var copied string
		g.runtimeInfo.CopyText = func(value string) error {
			copied = value
			return nil
		}
		o.copySelection()
		if copied != "clip" {
			t.Fatal("project clipboard", page)
		}
	}
}

func TestTerminalHistoryScrollSurvivesRefresh(t *testing.T) {
	for _, width := range []int{390, 1800} {
		g := horizontalGame()
		g.Layout(width, 720)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		attachPlanningTestStore(g)
		g.planning.current.TerminalHost = "test-device"
		_, terminal := g.currentChatTerminal()
		terminal.view, terminal.selected = "terminal", "session-a"
		terminal.readingHistory = true
		terminal.history = strings.Repeat("terminal output\n", 200)
		rebuild := func() *widget.ScrollContainer {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, pane := range g.verticalScrolls {
				if pane.ContentRect().Dy() > pane.ViewRect().Dy() && pane.ViewRect().Overlaps(g.terminalOutput.passage.view.Rect) {
					return pane
				}
			}
			t.Fatal("missing scrollable terminal", width)
			return nil
		}
		pane := rebuild()
		for _, top := range []float64{0.45, 0.8, 1} {
			pane.ScrollTop = top
			g.bodyScroll = pane
			pane = rebuild()
			if pane.ScrollTop != top || g.bodyScroll != pane {
				t.Fatal("terminal refresh lost reading position or drag", width, top, pane.ScrollTop)
			}
		}
		terminal.historyCursor = "older-page"
		if rebuild().ScrollTop != 0 {
			t.Fatal("new output page inherited previous position")
		}
		g.Close()
	}
}

type terminalApprovalRecorder struct {
	*exactApprovalStore
	address domain.ChatAddress
}

func (s *terminalApprovalRecorder) DecideChatTerminal(ctx context.Context, a domain.ChatAddress, call string, d domain.TerminalDecision) error {
	s.address = a
	return s.exactApprovalStore.DecideChatTerminal(ctx, a, call, d)
}

func TestTerminalPermissionRefresh(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			g := horizontalGame()
			g.Layout(width, 844)
			w := &domain.ChatTerminalWait{Job: "first", CallID: "tool", Command: "pwd", TimeoutSeconds: 10}
			if project == "" {
				selectTabThroughStrip(t, g, hud.TabGlobalSession)
				s := g.planning.current
				s.TerminalHost = "test-device"
				s.Turns = []domain.ChatTurn{{ID: "turn", Input: "test", Steps: []domain.ChatStep{{Job: w.Job, Wait: w}}}}
			} else {
				g.projects.store = layoutRegistry{}
				g.projects.rows = []domain.Project{{ID: project, Name: "workspace", Available: true}}
				selectTabThroughStrip(t, g, hud.TabProjects)
				g.projects.workspace = workspacePanel{id: project, thread: "01M7QZQGAVAVCRGVB7ET1A5QGV", agentThread: true, mode: "conversation", terminalWait: w}
				g.detailOpen[hud.TabProjects] = true
				g.selectSection(hud.TabProjects, len(projectEntrySections))
			}
			store := &terminalApprovalRecorder{exactApprovalStore: &exactApprovalStore{attachPlanningTestStore(g)}}
			g.runtimeInfo.Queries = store
			a, pane := g.currentChatTerminal()
			pane.selected = a.session
			show := func() *widget.Button {
				pane.permission = "always-ask"
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				b := pane.allowButton
				if b == nil || b.GetWidget().Rect.Empty() || b.GetWidget().Rect.Max.X > width {
					t.Fatal("missing or clipped approval", project, width)
				}
				return b
			}
			review := func() func() {
				var open func()
				g.terminalActions(func(kind, owner, id, name, path string, run func()) {
					if id == "review-exact-"+w.Job {
						open = run
					}
				})
				return open
			}
			pane.environment = "isolated"
			stale := func(change func(), label string) {
				t.Helper()
				button := show()
				old := review()
				if old == nil {
					t.Fatal("missing initial review", label)
				}
				change()
				old()
				button.Click()
				event.ExecuteDeferred()
				if pane.decisionPending != nil {
					<-pane.decisionPending
					pane.decisionPending = nil
					t.Errorf("stale approval dispatched after %s changed, width %d", label, width)
				}
				if review() != nil {
					t.Error("stale review available", label, width)
				}
				pane.decision = terminalDecisionState{}
			}
			stale(func() {
				pane.environment = "host-account"
			}, "shell mode")
			pane.environment = "isolated"
			if project == "" {
				s := g.planning.current
				s.TerminalHost = "other-host"
				s.Bindings = domain.ChatBindings{Host: "other-host", Terminal: "session-1", Checkout: "first", Permission: "always-ask"}
				stale(func() {
					s.Bindings.Terminal = "session-2"
				}, "remote terminal")
				stale(func() {
					s.Bindings.Checkout = "second"
				}, "remote checkout")
				stale(func() {
					s.Bindings.Mode = "isolated"
				}, "remote mode")
				fresh := show()
				open := review()
				if open == nil {
					t.Fatal("missing new remote target")
				}
				open()
				if pane.decisionPending != nil || g.ui.GetFocusedWidget() != fresh {
					t.Fatal("review must only focus the updated approval")
				}
				fresh.Click()
				event.ExecuteDeferred()
				if pane.decisionPending == nil {
					t.Fatal("fresh remote approval did not dispatch")
				}
				reply := <-pane.decisionPending
				if reply.err != nil || store.address.Session != a.session || store.address.Turn != w.Job {
					t.Fatal("wrong remote approval")
				}
				pane.decisionPending = nil
				pane.decision = terminalDecisionState{}
				s.TerminalHost = "test-device"
				s.Bindings = domain.ChatBindings{}
			}
			b := show()
			oldReview := review()
			if oldReview == nil {
				t.Fatal("missing approval action")
			}
			pane.permission = "read-only"
			if review() != nil {
				t.Fatal("stale approval action")
			}
			oldReview()
			b.Click()
			event.ExecuteDeferred()
			if pane.decisionPending != nil {
				<-pane.decisionPending
				pane.decisionPending = nil
				t.Error("old button authorized a command after permission changed", project, width)
				g.Close()
				continue
			}
			b = show()
			w.Command = "date"
			b.Click()
			event.ExecuteDeferred()
			if pane.decisionPending != nil || review() != nil {
				t.Fatal("edited command retained old approval")
			}
			b = show()
			b.Click()
			event.ExecuteDeferred()
			pending := pane.decisionPending
			b.Click()
			event.ExecuteDeferred()
			if pending == nil || pane.decisionPending != pending {
				t.Fatal("expected exactly one decision")
			}
			r := <-pending
			pane.decisionPending = nil
			if r.err != nil || store.address.Project != project || store.address.Session != a.session || store.address.Turn != w.Job || store.saved.Input != w.CallID || store.saved.Decision == nil || store.saved.Decision.Kind != "always" {
				t.Fatal("wrong decision scope", project, width)
			}
			g.applyChatTerminalCallback(a, pane, w, r)
			g.Close()
		}
	}
}
