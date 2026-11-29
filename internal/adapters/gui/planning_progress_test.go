//go:build gui

// Checks the send checklist against real turn and job-state boundaries.
// Covers incomplete observations, tool continuation and terminal outcomes.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	uiinput "github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"strings"
	"testing"
)

func TestGlobalSendMilestones(t *testing.T) {
	turn := domain.ChatTurn{Model: domain.ModelRef{Name: "fixture"}}
	for _, tc := range []struct {
		received             bool
		phase                domain.PlanningPhase
		stage, marks, active string
	}{
		{false, 0, "", "done active future future future", "confirm receipt"},
		{true, 0, "", "done done active future future", "confirm the request"},
		{true, domain.PlanningQueued, "", "done done done active future", "No worker currently reports"},
		{true, domain.PlanningClaimed, "", "done done done done active", "worker-2 is working"},
		{true, domain.PlanningQueued, "Thinking", "done done done done active", "reasoning"},
		{true, domain.PlanningDispatching, "Generating reply", "done done done done active", "writing"},
	} {
		rows := sendProgress(turn, tc.received, "", domain.PlanningProgress{Phase: tc.phase, Worker: "worker-2", MissingModel: true}, tc.stage)
		var marks []string
		var active string
		for _, r := range rows {
			marks = append(marks, r.mark)
			if r.mark == "active" {
				active = r.text
			}
		}
		if strings.Join(marks, " ") != tc.marks || !strings.Contains(active, tc.active) {
			t.Fatal(rows)
		}
	}
	turn.Steps = []domain.ChatStep{{Job: "old", Output: &domain.ChatOutput{Finish: "indeterminate"}}}
	interrupted := sendProgress(turn, true, "", domain.PlanningProgress{Job: "old", Phase: domain.PlanningFinished}, "")
	wait := interrupted[len(interrupted)-1]
	if wait.mark != "active" || !strings.Contains(wait.text, "automatically") {
		t.Fatal("expected a visible automatic retry", interrupted)
	}
	turn.Steps = []domain.ChatStep{{Job: "next", Retries: 1}}
	resuming := sendProgress(turn, true, "", domain.PlanningProgress{Job: "old", Phase: domain.PlanningFinished}, "")
	if !strings.Contains(resuming[2].text, "retry 1") || resuming[3].mark != "active" {
		t.Fatal("stale worker progress hid recovery", resuming)
	}
	turn.Stopped = "Provider finished: error"
	turn.Steps = []domain.ChatStep{{Output: &domain.ChatOutput{Finish: "error"}}}
	rows := sendProgress(turn, true, "", domain.PlanningProgress{}, "")
	for i, r := range rows {
		if i == len(rows)-1 && r.mark != "failed" || i < len(rows)-1 && r.mark != "done" {
			t.Fatal(rows)
		}
	}
	turn.Stopped = ""
	turn.Steps[0].Output.Finish = "tool_calls"
	rows = sendProgress(turn, true, "", domain.PlanningProgress{}, "")
	last := rows[len(rows)-2]
	if last.mark != "active" || !strings.Contains(last.text, "tool result") || rows[len(rows)-1].mark != "future" {
		t.Fatal(rows)
	}
	turn.Steps = nil
	turn.Reply = "Command result"
	rows = sendProgress(turn, true, "", domain.PlanningProgress{}, "")
	if len(rows) != 3 || rows[2].mark != "done" {
		t.Fatal(rows)
	}
}
func TestCompletedTurnProgressToggle(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		s := g.planning.current
		s.Turns = []domain.ChatTurn{{ID: "first", Input: "A question", Reply: "The answer"}}
		for _, label := range []string{"Show progress", "Hide progress"} {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			var bubble widget.Focuser
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == label {
					t.Fatal("progress visible before revealing reply toolbar")
				}
				if focusLabel(target.w) == "The answer" {
					bubble = target.w
				}
			}
			if bubble == nil {
				t.Fatal("reply missing")
			}
			before := bubble.GetWidget().Rect
			bubble.(interface{ Click() }).Click()
			event.ExecuteDeferred()
			renderNavigation(g)
			if bubble.GetWidget().Rect != before {
				t.Fatal("toolbar reveal moved the reply")
			}
			found := false
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == label {
					found = true
					target.w.(*widget.Button).Click()
					event.ExecuteDeferred()
					break
				}
			}
			if !found || (s.expandedProgress == "first") != (label == "Show progress") {
				t.Fatal(width, label, s.expandedProgress)
			}
		}
		g.Close()
	}
}

type jumpPointer struct {
	uiinput.CursorUpdater
	pos  image.Point
	down bool
}

func (p *jumpPointer) Update()      {}
func (p *jumpPointer) AfterUpdate() {}
func (p *jumpPointer) CursorPosition() (int, int) {
	return p.pos.X, p.pos.Y
}
func (p *jumpPointer) MouseButtonPressed(b ebiten.MouseButton) bool {
	return p.down && b == ebiten.MouseButtonLeft
}
func (p *jumpPointer) MouseButtonJustPressed(b ebiten.MouseButton) bool {
	return p.MouseButtonPressed(b)
}
func (p *jumpPointer) MouseButtonJustReleased(b ebiten.MouseButton) bool {
	return !p.down && b == ebiten.MouseButtonLeft
}

func TestChatJumpReturnsToLatest(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.Layout(390, 740)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	s := g.planning.current
	s.Turns = []domain.ChatTurn{{ID: "turn", Input: "Question", Reply: strings.Repeat("Line of text.\n\n", 50)}}
	s.scroll = 0
	g.planning.pane = nil
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	g.updateChatJump()
	b := g.planning.jumpButton
	if b.GetWidget().GetVisibility() != widget.Visibility_Show {
		t.Fatal("missing jump control above bottom")
	}
	renderNavigation(g)
	rect := b.GetWidget().Rect
	click := &jumpPointer{pos: rect.Min.Add(rect.Max).Div(2), down: true}
	uiinput.SetCursorUpdater(click)
	defer uiinput.SetCursorUpdater(nil)
	b.Update(&widget.UpdateObject{})
	event.ExecuteDeferred()
	click.down = false
	b.Update(&widget.UpdateObject{})
	event.ExecuteDeferred()
	uiinput.SetCursorUpdater(nil)
	g.updateChatJump()
	renderNavigation(g)
	if g.planning.pane.ContentRect().Max.Y != g.planning.pane.ViewRect().Max.Y {
		t.Fatal("last line is outside the rendered viewport", rect, g.planning.pane.ScrollTop, g.planning.pane.ContentRect(), g.planning.pane.ViewRect())
	}
	if g.planning.pane.ScrollTop != 1 || b.GetWidget().GetVisibility() != widget.Visibility_Hide_Blocking {
		t.Fatal("jump did not reach the bottom and hide")
	}
}

func TestToolCallTextPreservesShellSyntax(t *testing.T) {
	raw := `{"timeout_seconds":"60","explanation":"Check where the shell started.","command":"echo \"ready\"\nprintf '%s\\n' \"$HOME\" \u0026\u0026 pwd"}`
	label, body := toolCallText("terminal_command", raw)
	if label != "Check where the shell started.\nterminal_command · timeout_seconds = 60" || body != "echo \"ready\"\n"+`printf '%s\n' "$HOME" && pwd` {
		t.Fatal(label, body)
	}
	_, body = toolCallText("projects", `{"project":"test \"project\""}`)
	if body != `project = test "project"` {
		t.Fatal(body)
	}
}

type exactApprovalStore struct{ *planningTestStore }

func (*exactApprovalStore) ChatTerminal(_ context.Context, _ domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	return domain.WorkspaceView{Detail: "Running"}, nil
}

func TestExactCommandApproval(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		store := attachPlanningTestStore(g)
		g.runtimeInfo.Queries = &exactApprovalStore{store}
		s := g.planning.current
		s.TerminalHost = "test-device"
		a, pane := g.currentChatTerminal()
		pane.selected, pane.permission = s.ID, "always-ask"
		w := &domain.ChatTerminalWait{Job: "first", CallID: "tool", Command: "pwd", TimeoutSeconds: 10}
		s.Turns = []domain.ChatTurn{{ID: "turn", Input: "test", Steps: []domain.ChatStep{{Job: w.Job, Wait: w}}}}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		button := pane.allowButton
		if button == nil || button.GetWidget().Rect.Empty() || button.GetWidget().Rect.Max.X > width {
			t.Fatal("missing or clipped exact approval", width)
		}
		button.Click()
		event.ExecuteDeferred()
		if pane.decisionPending == nil {
			t.Fatal("approval did not dispatch")
		}
		r := <-pane.decisionPending
		pane.decisionPending = nil
		if !r.request.Approved || r.request.Action != "chat-terminal-remember-command" {
			t.Fatal("incorrect approval", r.request.Action)
		}
		g.applyChatTerminalCallback(a, pane, w, r)
		w.Job = "second"
		if !g.serviceChatTerminalWait(a, pane, w) || pane.decisionPending == nil {
			t.Fatal("saved command prompted again")
		}
		r = <-pane.decisionPending
		pane.decisionPending = nil
		if r.request.Approved || r.request.Action != "chat-terminal-repeat-command" || r.request.RelatedRun != pane.selected {
			t.Fatal("repeat bypassed saved-rule check")
		}
		w.Command += " "
		if g.serviceChatTerminalWait(a, pane, w) {
			t.Fatal("changed command skipped approval")
		}
		g.Close()
	}
}

func TestChatSendAlignment(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		renderNavigation(g)
		send := g.planning.send.GetWidget().Rect
		model := g.planning.modelButton.GetWidget().Rect
		slot := g.planning.pttSlot.Rect
		if send.Max.X != slot.Max.X || send.Min.Y >= slot.Min.Y || send.Max.Y > slot.Min.Y || model.Max.X > slot.Min.X || send.Dy() != slot.Dy() || slot.Dy() != 2*pttRadius {
			t.Fatal("composer button geometry", width, send, model)
		}
		g.Close()
	}
}

func TestDenyWithMessage(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.Layout(390, 844)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	store := attachPlanningTestStore(g)
	s := g.planning.current
	s.TerminalHost = "test-device"
	_, p := g.currentChatTerminal()
	p.permission = "always-ask"
	w := &domain.ChatTerminalWait{Job: "pending-job", CallID: "request", Command: "pwd"}
	s.Turns = []domain.ChatTurn{{ID: "turn", Input: "inspect", Steps: []domain.ChatStep{{Job: w.Job, Wait: w}}}}
	g.rebuildUI(g.shell.Snapshot())
	open := func() {
		t.Helper()
		p.denialButton.Click()
		event.ExecuteDeferred()
		renderNavigation(g)
		if p.denialField == nil || g.ui.GetFocusedWidget() != p.denialField {
			t.Fatal("missing focused denial editor")
		}
	}
	open()
	editor := p.denialField.GetWidget().CustomData.(*documentSurface)
	editor.submit()
	if store.saved.Input != "" || p.denialError == "" {
		t.Fatal("empty denial submitted")
	}
	for _, target := range g.bodyTargets() {
		if focusLabel(target.w) == "Cancel" {
			target.w.(*widget.Button).Click()
			event.ExecuteDeferred()
			break
		}
	}
	if p.denialField != nil || p.handled != "" || store.saved.Input != "" {
		t.Fatal("cancel did not return to pending approval")
	}
	open()
	editor = p.denialField.GetWidget().CustomData.(*documentSurface)
	p.pending = make(chan workspaceReply) // Stall an unrelated screen refresh.
	editor.insert("Use the project checkout instead.")
	editor.submit()
	editor.submit()
	if p.decisionPending == nil || p.decision.value.Kind != "reply" || !g.layoutDirty {
		t.Fatal("missing immediate decision")
	}
	r := <-p.decisionPending
	p.decisionPending = nil
	g.applyChatTerminalCallback(modelAddress{session: s.ID}, p, w, r)
	if store.saved.Turn != w.Job || store.saved.Base != "failed" || store.saved.Input != "Denied by user. Message: Use the project checkout instead." || p.handled != w.Job {
		t.Fatal("missing denial and reply in tool result", store.saved)
	}
}

func captureDecisionFixture(g *Game) {
	decision := &domain.TerminalDecision{Kind: "reply", Reply: "Use the project checkout instead."}
	call := domain.ToolCall{ID: "call", Name: "terminal_command", Arguments: `{"command":"pwd"}`}
	if g.inWorkspace() {
		g.projects.workspace.choices = []domain.WorkspaceChoice{{State: "user", Label: "Check the working directory."}, {State: "tool", Job: "job", Label: call.Name, Detail: call.Arguments, Decision: decision}}
	} else {
		g.planning.current.Turns = []domain.ChatTurn{{ID: "turn", Input: "Check the working directory.", Steps: []domain.ChatStep{{Job: "job", Output: &domain.ChatOutput{Calls: []domain.ToolCall{call}}, Decision: decision}}}}
	}
	_, pane := g.currentChatTerminal()
	pane.view = ""
}

type planningTestStore struct {
	ServiceQueries
	planningStore
	saved domain.GlobalRequest
}

func (s *planningTestStore) ChatTerminalDevice() string {
	return "test-device"
}

func (s *planningTestStore) PlanningUser() string {
	return "test-user"
}

func (s *planningTestStore) SavePlanning(_ context.Context, _ string, _ string, q domain.GlobalRequest) error {
	s.saved = q
	return nil
}

func attachPlanningTestStore(g *Game) *planningTestStore {
	store := &planningTestStore{}
	g.runtimeInfo.Queries = store
	g.planning.sync.user = store.PlanningUser()
	return store
}

type forkTestStore struct {
	*planningTestStore
	requests chan domain.ChatAddress
}

func (s *forkTestStore) ForkChat(_ context.Context, a domain.ChatAddress, id string) (domain.ChatHeader, error) {
	s.requests <- a
	return domain.ChatHeader{ID: id, Description: "Forked: original"}, nil
}

func TestOpenForkFromReply(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.Layout(390, 844)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	store := &forkTestStore{attachPlanningTestStore(g), make(chan domain.ChatAddress, 1)}
	g.runtimeInfo.Queries = store
	source := g.planning.current
	source.Turns = []domain.ChatTurn{{ID: "turn", Input: "Question", Reply: "Answer"}}
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	for _, target := range g.bodyTargets() {
		if focusLabel(target.w) == "Answer" {
			target.w.(interface{ Click() }).Click()
			event.ExecuteDeferred()
			break
		}
	}
	matches := g.queryActions("Fork here", false)
	if len(matches.Choices) != 1 {
		t.Fatal("fork unavailable on reply")
	}
	g.invokeAction(matches.Choices[0].Address)
	g.projects.workers.Wait()
	g.pollChatFork()
	if g.planning.current == source || g.planning.current.Description != "Forked: original" {
		t.Fatal("fork did not open")
	}
	a := <-store.requests
	if a.Session != source.ID || a.Turn != "turn" {
		t.Fatal("wrong fork point", a)
	}
}
