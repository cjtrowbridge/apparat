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
		*w = workspacePanel{id: "p", mode: "terminal-session", runID: "first", message: "draft"}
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
