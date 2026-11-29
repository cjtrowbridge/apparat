//go:build gui

// Exercises foreground read indicators and completed empty or partial results.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"strings"
	"testing"
	"time"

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

type delayedPlanningStore struct {
	*planningTestStore
	release chan struct{}
	session domain.ChatSession
}

func (s *delayedPlanningStore) SavedPlanningView(_ context.Context, _, id string, history bool) (domain.PlanningView, error) {
	var v domain.PlanningView
	if history {
		v.Headers = []domain.ChatHeader{s.session.ChatHeader}
	}
	if id == s.session.ID {
		v.Session = &s.session
	}
	return v, nil
}

func (s *delayedPlanningStore) PlanningView(ctx context.Context, _, id string) (domain.PlanningView, error) {
	select {
	case <-ctx.Done():
		return domain.PlanningView{}, ctx.Err()
	case <-s.release:
		updated := s.session
		updated.Description = "Updated title"
		return domain.PlanningView{Headers: []domain.ChatHeader{updated.ChatHeader}, Session: &updated}, nil
	}
}

func TestPlanningContentDuringClusterRead(t *testing.T) {
	g := horizontalGame()
	g.Layout(390, 844)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	s := &delayedPlanningStore{attachPlanningTestStore(g), make(chan struct{}), domain.ChatSession{ChatHeader: domain.ChatHeader{ID: "saved", Description: "Saved title"}, Turns: []domain.ChatTurn{{Input: "Saved question"}}}}
	g.runtimeInfo.Queries = s
	defer g.resetPlanningRead()
	poll := func(ready func() bool) {
		t.Helper()
		end := time.Now().Add(2 * time.Second)
		for !ready() {
			g.pollPlanning()
			if time.Now().After(end) {
				t.Fatal("planning view did not update")
			}
			time.Sleep(time.Millisecond)
		}
	}
	g.planningPage("history")
	poll(func() bool {
		return len(g.planning.sessions) == 1
	})
	if g.planning.sync.checked {
		t.Fatal("expected history before cluster completion")
	}
	g.openPlanning(g.planning.sessions[0])
	poll(func() bool {
		return !g.planning.current.loading
	})
	if g.planning.sync.checked || g.planning.current.Turns[0].Input != "Saved question" {
		t.Fatal("expected cached transcript before cluster completion")
	}
	close(s.release)
	poll(func() bool {
		return g.planning.sync.checked
	})
	if g.planning.current.Description != "Updated title" {
		t.Fatal("cluster refresh did not update the open conversation")
	}
}
