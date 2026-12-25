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

type recoveringCatalog struct {
	projectStore
}

func (recoveringCatalog) ProjectCatalog(context.Context) ([]domain.Project, domain.CatalogStatus, error) {
	return []domain.Project{{ID: "returned"}}, domain.CatalogStatus{}, nil
}

func (recoveringCatalog) ProjectDefault(context.Context) (string, error) {
	return "", nil
}

func TestProjectCatalogRecovery(t *testing.T) {
	g := NewGame()
	defer g.Close()
	selectTabThroughStrip(t, g, hud.TabProjects)
	f := &g.projects
	f.store = recoveringCatalog{}
	f.catalogInitialized = true
	f.active = true
	status := domain.CatalogStatus{Retry: true, Notice: "Worker unavailable"}
	for _, seconds := range []int{10, 20, 40, 60, 60} {
		f.scheduleCatalog(status)
		if f.catalogDelay != time.Duration(seconds)*time.Second {
			t.Fatal("unbounded catalog retry", f.catalogDelay)
		}
	}
	g.pollCatalog(true)
	if f.pending != nil {
		t.Fatal("retried before deadline")
	}
	f.catalogRetry = time.Now().Add(-time.Second)
	g.pollCatalog(false)
	f.editID = "editing"
	g.pollCatalog(true)
	if f.pending != nil {
		t.Fatal("retried off screen or during edit")
	}
	f.editID = ""
	g.detailOpen[hud.TabProjects] = false
	g.pollCatalog(true)
	if f.pending == nil {
		t.Fatal("no retry while list visible")
	}
	f.workers.Wait()
	g.pollProjects()
	if f.catalogNotice != "" || !f.catalogRetry.IsZero() || f.catalogDelay != 0 || len(f.rows) != 1 || f.rows[0].ID != "returned" {
		t.Fatal("successful recovery left stale results or scheduled another retry")
	}
	f.scheduleCatalog(domain.CatalogStatus{Notice: "Access denied"})
	if !f.catalogRetry.IsZero() {
		t.Fatal("denial scheduled a retry")
	}
}

// A temporary loss of one named owner must not redirect a saved command.
func TestProjectOwnerChoices(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		g.Layout(width, 844)
		g.projects.store = layoutRegistry{}
		g.projects.catalogInitialized = true
		selectTabThroughStrip(t, g, hud.TabProjects)
		names := domain.DistinguishDeviceNames(map[string]string{"12345678east": "studio", "12345678west": "Studio"})
		for _, id := range []string{"12345678east", "12345678west"} {
			g.projects.rows = append(g.projects.rows, domain.Project{ID: "worker-" + id + "/one", Name: "sample", RemoteHost: names[id], Location: "/tmp/sample", Available: true, NextCursor: "one"})
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		matches := g.queryActions("open project sample", true)
		if !matches.Exact || len(matches.Choices) != 2 || hud.CommandWords(matches.Choices[0].Path) == hud.CommandWords(matches.Choices[1].Path) {
			t.Fatal("ambiguous owner commands lack distinct paths", width, len(matches.Choices))
		}
		turns := g.projects.pageTurns()
		if len(turns) != 2 || turns[0].label == turns[1].label {
			t.Fatal("ambiguous pagination")
		}
		var stale hud.ActionAddress
		for _, action := range g.actionCatalog() {
			if action.Address.Kind == "workspace" && action.Address.Owner == g.projects.rows[0].ID && action.Address.Target == "files" {
				stale = action.Address
			}
		}
		if stale.Owner == "" {
			t.Fatal("missing workspace destination")
		}
		g.projects.rows = g.projects.rows[1:]
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		g.invokeAction(stale)
		if g.projects.workspace.id != "" {
			t.Fatal("retargeted an unavailable owner")
		}
		g.Close()
	}
}
