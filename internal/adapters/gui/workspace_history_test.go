//go:build gui

// A delayed selection must still identify the same history page and project.
// Simulate a fresh owner result between layout and deferred input dispatch.
package gui

import (
	"context"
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

func TestWorkspaceConfirmationTarget(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, tc := range []struct {
			mode, label, action string
		}{
			{"file-options", "Delete sample", "delete"},
			{"file-options", "Discard draft", "discard"},
			{"branch", "Switch branch", "switch"},
			{"conflict", "Resolve using saved file", "resolve"},
		} {
			t.Run(tc.action, func(t *testing.T) {
				g := renderedChatFixture(t, width, "p")
				g.projects.store = confirmationRegistry{}
				w := &g.projects.workspace
				*w = workspacePanel{id: "p", mode: tc.mode, path: "sample", base: "revision", argument: "branch"}
				recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
				g.runtimeInfo.Queries = recorder
				find := func(label string) *widget.Button {
					t.Helper()
					g.rebuildUI(g.shell.Snapshot())
					renderNavigation(g)
					for _, target := range g.bodyTargets() {
						if focusLabel(target.w) == label {
							return target.w.(*widget.Button)
						}
					}
					t.Fatal("missing confirmation control", width, label)
					return nil
				}
				find(tc.label)
				review := w.reviewControls()
				name := review[len(review)-1].review
				if tc.action == "delete" {
					name = review[0].review
				}
				result := g.queryActions(name, false)
				if !result.Exact || len(result.Choices) != 1 {
					t.Fatal("missing workspace review", width, tc.action)
				}
				address := result.Choices[0].Address
				g.invokeAction(address)
				if focusLabel(g.nav.target.w) != tc.label || w.confirmation != "" || g.projects.pending != nil {
					t.Fatal("review did not focus without acting", focusLabel(g.nav.target.w), w.confirmation != "", g.projects.pending != nil, g.actions.prompt != "")
				}
				first := find(tc.label)
				first.Click()
				first.Click()
				event.ExecuteDeferred()
				if g.projects.pending != nil || w.confirmation == "" {
					t.Fatal("double click bypassed visible confirmation")
				}
				confirm := find("Confirm " + tc.label)
				idle := func() {
					t.Helper()
					confirm.Click()
					event.ExecuteDeferred()
					if g.projects.pending != nil {
						t.Fatal("old confirmation reached owner")
					}
				}
				w.path = "replacement"
				g.invokeAction(address)
				if g.actions.prompt == "" {
					t.Fatal("address survived a path change")
				}
				g.closeActionScreen()
				idle()
				w.path = "sample"
				if tc.mode == "branch" {
					w.argument = "different"
					idle()
					w.argument = "branch"
				}
				w.base = "changed"
				idle()
				w.base = "revision"
				g.projects.withdrawnProject = "p"
				idle()
				g.projects.withdrawnProject = ""
				w.confirmation = ""
				idle()
				if w.confirmation != "" {
					t.Fatal("old confirmation rearmed a cancelled action")
				}
				find(tc.label).Click()
				event.ExecuteDeferred()
				valid := find("Confirm " + tc.label)
				valid.Click()
				valid.Click()
				event.ExecuteDeferred()
				g.projects.workers.Wait()
				if len(recorder.requests) != 1 {
					t.Fatal("expected one confirmed action")
				}
				q := recorder.requests[0]
				if q.ProjectID != "p" || q.Path != "sample" || q.Action != tc.action || q.Base != "revision" || q.Argument != "branch" {
					t.Fatal("changed confirmed target")
				}
			})
		}
	}
}

type confirmationRegistry struct {
	layoutRegistry
}

func (confirmationRegistry) Projects(context.Context) ([]domain.Project, error) {
	return nil, nil
}

func (confirmationRegistry) ProjectDefault(context.Context) (string, error) {
	return "", nil
}

func TestDocumentCancelConfirmation(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		*w = workspacePanel{id: "p", mode: "file", path: "sample", base: "revision", editing: true, lines: []string{"changed"}, original: "before", originalBase: "revision"}
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		find := func(label string) *widget.Button {
			t.Helper()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == label {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing document action", width, label)
			return nil
		}
		find("Cancel")
		review := g.queryActions("Review edit cancellation", false)
		if !review.Exact || len(review.Choices) != 1 {
			t.Fatal("missing edit review")
		}
		g.invokeAction(review.Choices[0].Address)
		if focusLabel(g.nav.target.w) != "Cancel" || w.confirmation != "" {
			t.Fatal("command cancelled editing")
		}
		cancel := find("Cancel")
		cancel.Click()
		cancel.Click()
		event.ExecuteDeferred()
		if !w.editing || w.confirmation != "cancel-edit" || len(recorder.requests) != 0 {
			t.Fatal("second Cancel discarded a dirty buffer without showing confirmation")
		}
		old := find("Discard changes?")
		w.surface.insert("later")
		before := len(recorder.requests)
		old.Click()
		event.ExecuteDeferred()
		if w.confirmation != "" || !w.editing || len(recorder.requests) != before {
			t.Fatal("stale discard affected changed document")
		}
		find("Cancel").Click()
		event.ExecuteDeferred()
		find("Discard changes?").Click()
		event.ExecuteDeferred()
		if w.editing || len(recorder.requests) != before+1 || recorder.requests[before].Text != "before" {
			t.Fatal("fresh discard did not restore original draft")
		}
	}
}

func TestWorkspaceGitSelection(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		recorder := &outputRecorder{ServiceQueries: g.runtimeInfo.Queries}
		g.runtimeInfo.Queries = recorder
		first := strings.Repeat("a", 40)
		second := strings.Repeat("a", 39) + "b"
		history := first + " Same\n" + second + " Same\nNo commits yet"
		*w = workspacePanel{id: "p", mode: "history", report: history}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		rows := w.gitRows()
		if len(rows) != 3 || rows[2].id != "" {
			t.Fatal("incorrect history notice")
		}
		if rows[0].label == rows[1].label || !strings.Contains(rows[0].label, first) {
			t.Fatal("colliding history rows have indistinguishable labels")
		}
		match := g.queryActions("Same · aaaaaaaa", false)
		if match.Exact || len(match.Choices) != 2 {
			t.Fatal("duplicate titles and prefixes lost distinct choices")
		}
		addr := match.Choices[0].Address
		w.report = "No commits yet"
		g.invokeAction(addr)
		g.openGitRow(rows[0])
		if g.actions.prompt == "" || g.projects.pending != nil {
			t.Fatal("missing commit still selectable")
		}
		g.closeActionScreen()
		w.report = history
		g.invokeAction(addr)
		g.projects.workers.Wait()
		if len(recorder.requests) != 1 || recorder.requests[0].Argument != addr.Target || recorder.requests[0].Action != "commit-detail" || len(addr.Target) != 40 {
			t.Fatal("detail did not request full selected ID")
		}
		g.pollProjects()
		w.mode = "branches"
		w.report = "sample\nother"
		branch := g.queryActions("sample", false)
		if !branch.Exact || len(branch.Choices) != 1 {
			t.Fatal("missing branch choice")
		}
		g.invokeAction(branch.Choices[0].Address)
		if w.mode != "branch" || w.argument != "sample" || w.confirmation != "" || len(recorder.requests) != 1 {
			t.Fatal("branch navigation did not stop at review")
		}
	}
}
