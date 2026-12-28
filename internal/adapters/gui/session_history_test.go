//go:build gui

// Checks the recovery facts shown for a request and the history row's time format.
// Fixtures use a fixed clock and synthetic model receipts.
package gui

import (
	"context"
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

type lockedPlanningStore struct {
	*planningTestStore
}

func (*lockedPlanningStore) PlanningUser() string {
	return ""
}

func TestPlanningUnsentHistory(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "")
		store := attachPlanningTestStore(g)
		first := g.planning.current
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		editor := g.globalField.GetWidget().CustomData.(*documentSurface)
		editor.insert("private prompt")
		g.newPlanning()
		second := g.planning.current
		if first == second || g.globalDraft != "" {
			t.Fatal("new session did not start clean")
		}
		g.globalDraft = "other prompt"
		g.planningPage("history")
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		var row *widget.Button
		var title string
		for _, target := range g.bodyTargets() {
			label := strings.Join(strings.Fields(focusLabel(target.w)), " ")
			if strings.HasPrefix(label, "Unsent draft") && strings.HasSuffix(label, first.ID[len(first.ID)-5:]) {
				title = label
				row = target.w.(*widget.Button)
			}
		}
		if row == nil || strings.Contains(title, "private") || len(g.planning.sessions) != 0 {
			t.Fatal("missing private unsent history row", width)
		}
		match := g.queryActions(title, false)
		if !match.Exact || len(match.Choices) != 1 {
			t.Fatal("missing draft destination")
		}
		address := match.Choices[0].Address
		row.Click()
		event.ExecuteDeferred()
		if g.planning.current != first || g.globalDraft != "private prompt" || store.saved.Turn != "" {
			t.Fatal("wrong draft or unintended submission")
		}
		editor.insert("late")
		editor.enter(false)
		if g.globalDraft != "private prompt" || store.saved.Turn != "" {
			t.Fatal("detached field affected active conversation")
		}
		g.submitPlanning()
		if len(g.planning.sessions) != 1 || store.saved.Session != first.ID {
			t.Fatal("first submission did not promote the draft exactly once")
		}
		g.invokeAction(address)
		if g.actions.prompt == "" {
			t.Fatal("submitted draft still offered")
		}
		g.closeActionScreen()
		g.mergePlanning(domain.PlanningView{Headers: []domain.ChatHeader{first.ChatHeader}}, false)
		if len(g.planning.sessions) != 1 || len(g.planningDrafts()) != 1 {
			t.Fatal("refresh duplicated a submitted row or displaced the other draft")
		}
		other := g.queryActions(draftKey{id: second.ID}.title(), false)
		if !other.Exact || len(other.Choices) != 1 {
			t.Fatal("second draft unavailable after refresh")
		}
		g.invokeAction(other.Choices[0].Address)
		if g.planning.current != second || g.globalDraft != "other prompt" || store.saved.Session != first.ID {
			t.Fatal("wrong session or unexpected post when resuming by command")
		}
		g.planningPage("rename")
		g.rebuildUI(g.shell.Snapshot())
		save := g.planning.saveTitle
		g.runtimeInfo.Queries = &lockedPlanningStore{store}
		g.pollPlanning()
		save.Click()
		row.Click()
		event.ExecuteDeferred()
		if g.planning.current == first || g.planning.current == second || g.globalDraft != "" || g.queryActions(title, false).Exact {
			t.Fatal("draft available after personal lock")
		}
	}
}

type uncertainPlanningStore struct {
	*planningTestStore
}

func (s uncertainPlanningStore) SavePlanning(_ context.Context, _, _ string, q domain.GlobalRequest) error {
	s.saved = q
	return domain.ErrUnavailable
}

func TestPlanningLostConfirmation(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, edited := range []bool{false, true} {
			g := renderedChatFixture(t, width, "")
			store := attachPlanningTestStore(g)
			g.runtimeInfo.Queries = uncertainPlanningStore{store}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			g.globalDraft = "first"
			g.submitPlanning()
			q := store.saved
			if !domain.ValidID(q.Turn) || g.globalDraft != q.Input || !g.planning.sync.failedSend {
				t.Fatal("failed send lost its draft")
			}
			g.submitPlanning()
			if store.saved.Turn != q.Turn {
				t.Fatal("retry changed its identity")
			}
			want := ""
			if edited {
				want = "unrelated next draft"
				g.globalDraft = want
			}
			s := g.planning.current
			confirmed := s.ChatSession
			_, err := confirmed.Apply(q.Turn, q.Input, false)
			if err != nil {
				t.Fatal(err)
			}
			view := domain.PlanningView{Headers: []domain.ChatHeader{confirmed.ChatHeader}, Session: &confirmed}
			if edited {
				g.newPlanning()
				g.mergePlanning(domain.PlanningView{Headers: view.Headers}, true)
				if len(g.planning.sessions) != 1 || g.planning.sessions[0] != s || !s.loading {
					t.Fatal("history refresh replaced an unconfirmed draft")
				}
				g.openPlanning(s)
			}
			g.mergePlanning(view, true)
			g.mergePlanning(view, false)
			if len(g.planning.sessions) != 1 || g.planning.sessions[0] != s || s.Pending() != q.Turn || s.retryTurn != "" ||
				g.globalDraft != want || g.planning.sync.notice != "" || g.planning.sync.failedSend {
				t.Fatal("late confirmation lost the draft or duplicated history")
			}
			g.newPlanning()
			g.globalDraft = "retry"
			g.submitPlanning()
			first := store.saved.Turn
			g.globalDraft = "changed"
			g.runtimeInfo.Queries = store
			g.submitPlanning()
			if first == store.saved.Turn || g.planning.current.Pending() != store.saved.Turn {
				t.Fatal("edited prompt reused a different turn")
			}
		}
	}
}
