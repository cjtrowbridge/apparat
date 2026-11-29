//go:build gui

// Checks the recovery facts shown for a request and the history row's time format.
// Fixtures use a fixed clock and synthetic model receipts.
package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

func TestSessionUpdateLabel(t *testing.T) {
	stamp := time.Date(2026, 11, 29, 9, 30, 45, 0, time.Local)
	if sessionUpdateLabel(stamp, stamp.Add(time.Hour)) != "Last Update: (1 hour ago) 2026-11-29-09-30-45" {
		t.Fatal("unexpected session update format")
	}
}

func TestRecoveredRequestStatus(t *testing.T) {
	var turn domain.ChatTurn
	turn.Steps = []domain.ChatStep{{Job: "old", Output: &domain.ChatOutput{Finish: "indeterminate"}}}
	interrupted := sendProgress(turn, true, "", domain.PlanningProgress{Job: "old", Phase: domain.PlanningFinished}, "")
	wait := interrupted[len(interrupted)-1]
	if wait.mark != "active" || !strings.Contains(wait.text, "automatically") {
		t.Fatal("expected a visible automatic retry", interrupted)
	}
	turn.Steps = []domain.ChatStep{{Job: "next", Retries: 1, LastInterruption: domain.ModelRestart}}
	resuming := sendProgress(turn, true, "", domain.PlanningProgress{Job: "old", Phase: domain.PlanningFinished}, "")
	if !strings.Contains(resuming[2].text, "restarted") || !strings.Contains(resuming[2].text, "retry 1") || resuming[3].mark != "active" {
		t.Fatal("stale worker progress hid recovery", resuming)
	}
	turn.Steps = append(turn.Steps, domain.ChatStep{Job: "later"})
	later := sendProgress(turn, true, "", domain.PlanningProgress{}, "")
	if !strings.Contains(later[2].text, "restarted") {
		t.Fatal("lost recovery explanation on a subsequent tool step")
	}
}

func TestDesktopPlanningSessionSelectionAndResize(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.Layout(1280, 800)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	attachPlanningTestStore(g)
	first := g.planning.current
	first.Description = "First chat"
	g.globalDraft = "first draft"
	g.newPlanning()
	second := g.planning.current
	second.Description = "Second chat"
	g.globalDraft = "second draft"
	g.planning.sessions = []*planningSession{first, second}
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	_, secondTerm := g.currentChatTerminal()
	history := g.planning.historyDivider.Rect
	chat := g.planning.divider.Rect
	if !g.beginChatDivider(history.Min.X+8, history.Min.Y+12, false, 0) {
		t.Fatal("first divider missed drag")
	}
	g.moveChatDivider(history.Min.X + 48)
	g.releaseGesture(gestureChatDivider)
	renderNavigation(g)
	if g.planning.historyDivider.Rect.Min.X != history.Min.X+40 || g.planning.divider.Rect != chat {
		t.Fatal("first divider moved the terminal")
	}
	selectRow := func(name string) {
		for _, target := range g.bodyTargets() {
			if focusLabel(target.w) == name {
				target.w.(*widget.Button).Click()
				event.ExecuteDeferred()
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				return
			}
		}
		t.Fatal("missing selectable session", name)
	}
	selectRow("First chat")
	a, term := g.currentChatTerminal()
	if a.session != first.ID || term == secondTerm || g.globalDraft != "first draft" {
		t.Fatal("session selection did not restore chat and terminal")
	}
	selectRow("Second chat")
	a, term = g.currentChatTerminal()
	if a.session != second.ID || term != secondTerm || g.globalDraft != "second draft" || g.planning.historyDivider.Rect.Min.X != history.Min.X+40 {
		t.Fatal("lost terminal, draft or desktop column widths on return")
	}
}
