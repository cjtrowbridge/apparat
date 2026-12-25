//go:build gui

// Activate the actual view controls in both chat workspaces. Never dispatch
// queued fixture input or consult a real project, user or terminal.
package gui

import (
	"os"
	"strconv"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestChatTerminalFocus(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			checkChatTerminalFocus(t, width, project)
		}
	}
}

func renderedChatFixture(t *testing.T, width int, project string) *Game {
	t.Helper()
	g := horizontalGame()
	t.Cleanup(g.Close)
	g.Layout(width, 844)
	if project == "" {
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		attachPlanningTestStore(g)
		g.planning.current.TerminalHost = "test-device"
	} else {
		g.projects.store = layoutRegistry{}
		g.projects.rows = []domain.Project{{ID: project, Name: "fixture", Available: true}}
		selectTabThroughStrip(t, g, hud.TabProjects)
		g.projects.workspace = workspacePanel{id: project, thread: "01M7QZQGAVAVCRGVB7ET1A5QGV", agentThread: true, mode: "conversation"}
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
	}
	return g
}

func checkChatTerminalFocus(t *testing.T, width int, project string) {
	t.Helper()
	g := renderedChatFixture(t, width, project)
	a, pane := g.currentChatTerminal()
	pane.selected, pane.state, pane.screen, pane.view = "selected", "Running", "fixture output", ""
	wideGlobal := project == "" && g.desktopPlanning()
	if wideGlobal {
		pane.view = "split"
	}
	draft := g.composerDraft(a)

	refresh := func() {
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if *draft != "unsent draft" {
			t.Fatal("lost draft", project, width, pane.view)
		}
	}
	activate := func(label string) {
		t.Helper()
		targets := g.bodyTargets()
		// Projects also has standalone Chat and Terminal destinations.
		// Restrict activation to the controls beside Split in this chat.
		for i, target := range targets {
			if focusLabel(target.w) != "Split chat and terminal" || i == 0 || i+1 >= len(targets) {
				continue
			}
			if label == "Chat" {
				i--
			} else if label == "Terminal" {
				i++
			}
			if focusLabel(targets[i].w) == label {
				g.focusBody(targets, i)
				g.activateFocus()
				event.ExecuteDeferred()
				return
			}
		}
		t.Fatal("missing view control", label, project, width)
	}
	edit := func(typeDraft bool) {
		t.Helper()
		targets := g.bodyTargets()
		for i, target := range targets {
			field, ok := target.w.(*documentSurface)
			if ok && field.draft == draft {
				g.focusBody(targets, i)
				g.activateFocus()
				if typeDraft {
					field.insert("unsent draft")
				}
				if g.ui.GetFocusedWidget() != field.TextInput || g.terminalHasFocus() || field.body != *draft {
					t.Fatalf("composer lost input scope=%s width=%d mode=%s focused=%T matches=%t terminal=%t body=%t owns=%t", project, width, pane.view, g.ui.GetFocusedWidget(), g.ui.GetFocusedWidget() == field.TextInput, g.terminalHasFocus(), field.body == *draft, g.ownsFocus(target.w))
				}
				return
			}
		}
		t.Fatal("missing composer", project, width, pane.view)
	}
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	edit(true)
	refresh()
	edit(false)
	for _, view := range []struct{ label, mode string }{{"Split chat and terminal", "split"}, {"Terminal", "terminal"}, {"Chat", ""}} {
		if wideGlobal {
			if g.planning.historyPane == nil || g.planning.divider.Rect.Empty() {
				t.Fatal("wide workspace missing history or terminal divider")
			}
		} else {
			activate(view.label)
		}
		refresh()
		if pane.view != view.mode {
			t.Fatal("wrong view", view.label, project, width)
		}
		if view.mode == "" {
			edit(false)
			continue
		}
		live := pane.surface
		if live == nil || live.GetWidget().Rect.Empty() || g.terminalOutput == nil {
			t.Fatal("missing live terminal", project, width)
		}
		point := g.terminalOutput.passage.view.Rect.Min
		if !g.beginBubble(point.X+5, point.Y+5, true, 0) {
			t.Fatal("terminal touch missed", project, width, view.mode)
		}
		g.finishBubble()
		targets := g.bodyTargets()
		for i, target := range targets {
			if target.w.GetWidget() == live.GetWidget() {
				g.focusBody(targets, i)
				g.activateFocus()
				break
			}
		}
		if !g.terminalHasFocus() {
			t.Fatal("terminal did not receive keyboard focus", project, width, view.mode)
		}
		live.enqueue("x")
		if pane.queueTarget.session != pane.selected || pane.queue != "x" || *draft != "unsent draft" {
			t.Fatal("input reached wrong destination", project, width)
		}
		pane.queue = ""
		g.openChatPermissionModal(a, pane)
		g.closeChatPermissionPage()
		if pane.permissionButton == nil || g.ui.GetFocusedWidget() != pane.permissionButton || g.terminalHasFocus() {
			t.Fatal("modal focus lost", project, width, view.mode)
		}
		if wideGlobal {
			edit(false)
			break
		}
	}
}

func TestChatTerminalHandoff(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			g := renderedChatFixture(t, width, project)
			_, pane := g.currentChatTerminal()
			pane.selected, pane.state, pane.view = "session", "Running", "terminal"
			pane.host, pane.environment = "first", "isolated"
			reads := 0
			g.runtimeInfo.PasteText = func() (string, error) {
				reads++
				return "fixture", nil
			}
			refresh := func() catalogAction {
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				for _, action := range g.terminalClipboardActions() {
					if action.Address.Target == "paste" {
						return action
					}
				}
				t.Fatal("missing paste", width, project)
				return catalogAction{}
			}
			current := refresh()
			for _, change := range []string{"host", "environment"} {
				previous := current
				old := pane.surface
				reads = 0
				old.enqueue("pending")
				if pane.queue != "pending" {
					t.Fatal("initial input unavailable")
				}
				if change == "host" {
					pane.host = "second"
				} else {
					pane.environment = "Host account"
				}
				previous.open()
				old.enqueue("late")
				if reads != 0 || len(g.terminalClipboardActions()) != 0 || pane.queue != "pending" {
					t.Fatal("stale terminal still accepted input before refresh", change, width, project)
				}
				current = refresh()
				previous.open()
				old.enqueue("late")
				if current.Address == previous.Address || reads != 0 || pane.queue != "" {
					t.Fatal("old terminal input survived handoff", change, width, project)
				}
				current.open()
				if reads != 1 || pane.queue != "fixture" {
					t.Fatal("fresh paste unavailable", change, width, project)
				}
				pane.queue = ""
			}
			for _, op := range []string{"screen", "input", "resize"} {
				previous := current
				reads = 0
				pane.surface.enqueue("pending")
				pane.failedRequest(domain.WorkspaceRequest{Action: "chat-terminal-" + op, ID: pane.selected})
				previous.open()
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				if pane.queue != "" || reads != 0 || pane.surface != nil || len(g.terminalClipboardActions()) != 0 {
					t.Fatal("unavailable shell still accepted input", op, width, project)
				}
				pane.state = "Running"
				current = refresh()
				previous.open()
				if reads != 0 {
					t.Fatal("reconnected shell accepted stale callback", op)
				}
				current.open()
				if reads != 1 || pane.queue != "fixture" {
					t.Fatal("reconnected shell did not accept fresh paste", op)
				}
				pane.queue = ""
			}
		}
	}
}

func TestProjectTerminalViewport(t *testing.T) {
	g := renderedChatFixture(t, 390, "worker-0123456789012345678901234567890123456789012/01M7QZQGAVAVCRGVB7ET1A5QGV")
	a, pane := g.currentChatTerminal()
	g.projects.rows[0].RemoteHost = "fixture-host"
	pane.selected, pane.state, pane.screen = "trial", "Running", "fixture output"
	pane.environment = "Isolated shell · read-only checkout · offline"
	draft := g.composerDraft(a)
	*draft = "keep draft"
	for _, view := range []string{"terminal", "split"} {
		pane.view = view
		for _, size := range [][2]int{{390, 796}, {390, 462}, {360, 520}, {390, 844}, {1280, 900}} {
			g.Layout(size[0], size[1])
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			path := os.Getenv("APPARAT_PROJECT_TERMINAL_PNG")
			if path != "" && os.Getenv("APPARAT_PROJECT_TERMINAL_VIEW") == view && os.Getenv("APPARAT_PROJECT_TERMINAL_HEIGHT") == strconv.Itoa(size[1]) {
				capture := &inventoryCapture{g: g, path: path}
				err := ebiten.RunGame(capture)
				if err != nil || capture.err != nil {
					t.Fatal(err, capture.err)
				}
				return
			}
			rect := pane.surface.GetWidget().Rect
			limit := min(130, size[1]/5)
			if rect.Dy() < limit || rect.Dx() < 44 || rect.Min.Y < 0 || rect.Max.Y > g.planning.pttSlot.Rect.Min.Y {
				t.Errorf("%s %v terminal %v PTT %v", view, size, rect, g.planning.pttSlot.Rect)
			}
			if size[0] < 500 {
				for _, label := range []string{"Terminal sessions", "Terminal controls", "Paste", "Split chat and terminal"} {
					checkProjectBarFocus(t, g, label)
				}
			}
			if *draft != "keep draft" {
				t.Fatal("resize lost composer draft")
			}
		}
	}
}

func checkProjectBarFocus(t *testing.T, g *Game, label string) {
	t.Helper()
	targets := g.bodyTargets()
	for i, item := range targets {
		if focusLabel(item.w) != label || item.pane == nil {
			continue
		}
		g.focusBody(targets, i)
		renderNavigation(g)
		r := item.w.GetWidget().Rect
		v := item.pane.ViewRect()
		if !r.In(v.Inset(-1)) || r.Dy() < 44 {
			t.Errorf("%s focus %v outside %v", label, r, v)
		}
		return
	}
	t.Fatalf("missing scroll target %s", label)
}

func TestTerminalRuleScope(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			g := renderedChatFixture(t, width, project)
			store := &terminalApprovalRecorder{exactApprovalStore: &exactApprovalStore{attachPlanningTestStore(g)}}
			g.runtimeInfo.Queries = store
			a, pane := g.currentChatTerminal()
			pane.selected, pane.permission = a.session, "always-ask"
			w := &domain.ChatTerminalWait{Job: "one", CallID: "check", Command: "pwd", Controller: "test-device", Terminal: a.session, TimeoutSeconds: 10}
			if project == "" {
				g.planning.current.Turns = []domain.ChatTurn{{ID: "turn", Input: "test", Steps: []domain.ChatStep{{Job: w.Job, Wait: w}}}}
			} else {
				g.projects.workspace.terminalWait = w
			}
			pane.exactCommands = map[string]bool{domain.TerminalCommandKey(a.session, w.Command): true}
			render := func() {
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
			}
			for _, change := range []string{"shell", "controller", "whitespace"} {
				w.Controller, w.Terminal, w.Command = "test-device", a.session, "pwd"
				switch change {
				case "shell":
					w.Terminal = "01M7QZQGAVAVCRGVB7ET1A5QGW"
				case "controller":
					w.Controller = "another-device"
				case "whitespace":
					w.Command += " "
				}
				render()
				if pane.approveButton == nil || pane.allowButton == nil || pane.denialButton == nil {
					t.Errorf("wrong rule hid approval after %s change at %d, project %q", change, width, project)
				}
				if g.serviceChatTerminalWait(a, pane, w) || pane.decisionPending != nil {
					t.Errorf("unexpected automatic decision after %s change", change)
					if pane.decisionPending != nil {
						<-pane.decisionPending
						pane.decisionPending = nil
					}
					pane.decision = terminalDecisionState{}
				}
			}
			saved := pane.approveButton
			pane.denialButton.Click()
			event.ExecuteDeferred()
			if pane.denialField == nil {
				t.Fatal("missing denial editor")
			}
			saved.Click()
			event.ExecuteDeferred()
			if pane.decisionPending != nil {
				<-pane.decisionPending
				t.Error("old approval dispatched from the denial editor")
				pane.decisionPending = nil
				pane.decision = terminalDecisionState{}
			}
			w.Job = "two"
			w.Command = "pwd"
			render()
			if pane.approveButton != nil || !g.serviceChatTerminalWait(a, pane, w) || pane.decisionPending == nil {
				t.Fatal("matching rule did not reach host review")
			}
			reply := <-pane.decisionPending
			pane.decisionPending = nil
			if reply.err != nil || store.saved.Decision == nil || store.saved.Decision.Kind != "automatic" || store.address.Turn != w.Job {
				t.Fatal("incorrect repeat")
			}
		}
	}
}
