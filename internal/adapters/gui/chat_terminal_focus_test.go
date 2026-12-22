//go:build gui

// Activate the actual view controls in both chat workspaces. Never dispatch
// queued fixture input or consult a real project, user or terminal.
package gui

import (
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
)

func TestChatTerminalFocus(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			checkChatTerminalFocus(t, width, project)
		}
	}
}

func checkChatTerminalFocus(t *testing.T, width int, project string) {
	t.Helper()
	g := horizontalGame()
	defer g.Close()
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
		if pane.queueID != pane.selected || pane.queue != "x" || *draft != "unsent draft" {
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
