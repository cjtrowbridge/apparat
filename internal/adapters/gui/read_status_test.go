//go:build gui

// Exercises foreground read indicators and completed empty or partial results.
package gui

import (
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
)

func TestCatalogAndConversationReadStatus(t *testing.T) {
	for _, width := range []int{390, 1100} {
		g := horizontalGame()
		g.Layout(width, 844)
		attachPlanningTestStore(g)
		check := func(text string, busy bool, want string, rotating bool) {
			t.Helper()
			if !strings.Contains(text, want) || busy != rotating {
				t.Fatalf("width %d: got %q (busy %t), want %q (busy %t)", width, text, busy, want, rotating)
			}
			pane := planningColumn()
			g.readStatus(pane, text, busy, width-48)
			row := pane.Children()[0].(*widget.Container)
			_, gear := row.Children()[0].(*spinningGear)
			if gear != rotating {
				t.Fatalf("gear visible %t, want %t", gear, rotating)
			}
		}
		message, busy := g.projectCatalogStatus()
		check(message, busy, "checking saved cluster workers", true)
		g.projects.catalogInitialized = true
		g.projects.catalogLoaded = true
		message, busy = g.projectCatalogStatus()
		check(message, busy, "No projects found", false)
		g.projects.catalogNotice = "Worker A: could not reach the host."
		message, busy = g.projectCatalogStatus()
		check(message, busy, "Worker A", false)
		message, busy = g.planningReadStatus(true)
		check(message, busy, "Loading session history", true)
		g.planning.sync.checked = true
		message, busy = g.planningReadStatus(true)
		check(message, busy, "No saved planning sessions", false)
		g.planning.current = &planningSession{loading: true}
		message, busy = g.planningReadStatus(false)
		check(message, busy, "No transcript found", false)
		g.planning.sync.readNotice = "Worker B: access denied."
		message, busy = g.planningReadStatus(false)
		check(message, busy, "Worker B", false)
		w := &g.projects.workspace
		w.readingChat = "threads"
		message, busy = g.projectChatStatus()
		check(message, busy, "saved session list", true)
		w.readingChat = "agent-chat"
		message, busy = g.projectChatStatus()
		check(message, busy, "selected conversation", true)
		w.readingChat = ""
		w.mode = "chat"
		message, busy = g.projectChatStatus()
		check(message, busy, "No saved sessions", false)
	}
}
