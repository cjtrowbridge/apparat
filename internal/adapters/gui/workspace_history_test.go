//go:build gui

// A delayed selection must still identify the same history page and project.
// Simulate a fresh owner result between layout and deferred input dispatch.
package gui

import (
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

func TestProjectHistorySelection(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		f := &g.projects
		w := &f.workspace
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		row := domain.WorkspaceChoice{ID: w.thread, Label: "Owner row", State: "session"}
		w.mode = "chat"
		w.choices = []domain.WorkspaceChoice{row}
		w.cursor = row.ID
		find := func(label string) *widget.Button {
			t.Helper()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, target := range g.bodyTargets() {
				if strings.Join(strings.Fields(focusLabel(target.w)), " ") == label {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing history control", label, width)
			return nil
		}
		click := func(b *widget.Button) {
			t.Helper()
			b.Click()
			event.ExecuteDeferred()
			if w.mode != "chat" || f.pending != nil {
				t.Fatal("stale history control changed view or contacted owner", width)
			}
		}
		older := find("Older sessions")
		page := g.queryActions("Older sessions", false)
		if !page.Exact || len(page.Choices) != 1 {
			t.Fatal("missing page command")
		}
		saved := find(row.Label)
		create := find("New conversation")
		w.cursor = "01M7QZQGAVAVCRGVB7ET1A5QGW"
		w.choices = []domain.WorkspaceChoice{{ID: w.cursor, Label: row.Label, State: "session"}}
		click(saved)
		click(older)
		g.invokeAction(page.Choices[0].Address)
		if f.pending != nil || g.actions.prompt == "" {
			t.Fatal("old page address read replacement cursor")
		}
		g.closeActionScreen()
		w.cursor = ""
		w.choices = nil
		general := find("General")
		f.rows[0].Threads = []domain.WorkspaceChoice{row}
		w.readIssue = "Access was denied."
		click(general)
		if g.queryActions(row.Label, false).Exact || g.queryActions("General", false).Exact {
			t.Fatal("failed history read exposed cached rows")
		}
		w.readIssue = ""
		f.withdrawnProject = "p"
		click(create)
		f.withdrawnProject = ""
		w.id = "replacement"
		click(create)
		click(general)
		w.id = "p"
		w.choices = []domain.WorkspaceChoice{row}
		saved.Click()
		event.ExecuteDeferred()
		f.workers.Wait()
		if w.mode != "conversation" || w.thread != row.ID || len(recorder.requests) != 1 || recorder.requests[0].Action != "agent-chat" {
			t.Fatal("fresh row failed to open")
		}
	}
}

func TestProjectTitleSelection(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		w.threadTitle = "Original"
		old := w.thread
		match := g.queryActions("Edit session title", false)
		if !match.Exact || len(match.Choices) != 1 {
			t.Fatal("missing title command")
		}
		w.thread = "01M7QZQGAVAVCRGVB7ET1A5QGW"
		g.invokeAction(match.Choices[0].Address)
		if w.mode != "conversation" || g.actions.prompt == "" {
			t.Fatal("rename command followed the wrong session")
		}
		g.closeActionScreen()
		g.renameProjectChat()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		var save *widget.Button
		for _, target := range g.bodyTargets() {
			if focusLabel(target.w) == "Save title" {
				save = target.w.(*widget.Button)
			}
		}
		if save == nil {
			t.Fatal("missing save control")
		}
		w.argument = "Revised"
		next := w.thread
		w.thread = old
		save.Click()
		event.ExecuteDeferred()
		if g.projects.pending != nil {
			t.Fatal("stale save reached owner")
		}
		w.thread = next
		save.Click()
		event.ExecuteDeferred()
		g.projects.workers.Wait()
		if len(recorder.requests) != 1 {
			t.Fatal("expected one save")
		}
		q := recorder.requests[0]
		if q.Action != "agent-rename" || q.ProjectID != "p" || q.Thread != next || q.Argument != "Revised" || q.Base != "Original" {
			t.Fatal("incorrect title request")
		}
	}
}
