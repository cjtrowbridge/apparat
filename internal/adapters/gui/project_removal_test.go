//go:build gui

// Exercise the actual removal controls with a recording store and no checkout.
package gui

import (
	"context"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

type removalStore struct {
	projectStore
	removed []string
}

func (s *removalStore) RemoveProject(_ context.Context, id string) error {
	s.removed = append(s.removed, id)
	return nil
}

func (*removalStore) Projects(context.Context) ([]domain.Project, error) {
	return nil, nil
}

func (*removalStore) ProjectDefault(context.Context) (string, error) {
	return "", nil
}

func TestRegistrationRemoval(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		t.Cleanup(g.Close)
		g.Layout(width, 844)
		store := new(removalStore)
		f := &g.projects
		f.store = store
		f.catalogInitialized, f.catalogLoaded = true, true
		const id = "01M00000000000000000000001"
		f.rows = []domain.Project{{ID: id, Name: "Sample"}, {ID: "01M00000000000000000000002", Name: "Other"}}
		selectTabThroughStrip(t, g, hud.TabProjects)
		selectRow := func(i int) {
			g.selectSection(hud.TabProjects, len(projectEntrySections)+i)
			renderNavigation(g)
		}
		button := func(label string) *widget.Button {
			t.Helper()
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == label {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing registration control", width, label)
			return nil
		}
		click := func(b *widget.Button) {
			b.Click()
			event.ExecuteDeferred()
		}
		review := func() *widget.Button {
			t.Helper()
			click(button("Remove from list"))
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			return button("Confirm removal of project records")
		}
		selectRow(0)
		old := review()
		selectRow(1)
		selectRow(0)
		button("Remove from list")
		click(old)
		if f.pending != nil || f.removeID != "" {
			t.Fatal("previous confirmation survived navigation", width)
		}
		g.voiceCommand("open review project removal")
		renderNavigation(g)
		if focusLabel(g.nav.target.w) != "Remove from list" || f.removeID != "" || f.pending != nil {
			t.Fatal("review should only focus", width)
		}
		match := g.queryActions("open review project removal", true)
		if !match.Exact || len(match.Choices) != 1 {
			t.Fatal("expected one review address", width)
		}
		address := match.Choices[0].Address
		selectRow(1)
		g.invokeAction(address)
		if g.actions.mode == "" || f.pending != nil || f.removeID != "" {
			t.Fatal("reused a stale registration command", width)
		}
		g.closeActionScreen()
		f.rows[1].RemoteHost = "worker"
		selectRow(1)
		if f.removeButton != nil || g.queryActions("open review project removal", true).Exact {
			t.Fatal("remote project offered local removal", width)
		}
		selectRow(0)
		old = review()
		if width == 390 {
			g.showList(hud.TabProjects)
			click(old)
			if f.removeID != "" || f.pending != nil {
				t.Fatal("Back retained confirmation")
			}
			selectRow(0)
			old = review()
		}
		g.replaceProjects(f.rows)
		click(old)
		if f.removeID != "" || f.pending != nil {
			t.Fatal("catalog replacement retained review", width)
		}
		selectRow(0)
		review()
		selectTabThroughStrip(t, g, hud.TabSettings)
		selectTabThroughStrip(t, g, hud.TabProjects)
		if f.removeID != "" {
			t.Fatal("tab switch retained review", width)
		}
		selectRow(0)
		review()
		click(button("Edit registration"))
		g.rebuildUI(g.shell.Snapshot())
		if f.removeID != "" || f.removeButton != nil {
			t.Fatal("editing retained confirmation", width)
		}
		f.editID = ""
		selectRow(0)
		first := button("Remove from list")
		click(first)
		click(first)
		if f.removeID != id || f.pending != nil {
			t.Fatal("first button confirmed removal", width)
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		confirm := button("Confirm removal of project records")
		click(confirm)
		click(confirm)
		f.workers.Wait()
		if len(store.removed) != 1 || store.removed[0] != id {
			t.Fatal("expected one confirmed local removal", width)
		}
	}
}

func TestProjectDisappearsDuringChat(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		a, _ := g.currentChatTerminal()
		draft := g.composerDraft(a)
		*draft = "unsent"
		other := domain.Project{ID: "second", Name: "Other", Available: true}
		g.replaceProjects([]domain.Project{other, g.projects.rows[0]})
		if !g.inWorkspace() || g.selectedSections[hud.TabProjects] != len(projectEntrySections)+1 {
			t.Fatal("reorder changed target", width)
		}
		g.replaceProjects([]domain.Project{other})
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		_, ok := g.selectedSections[hud.TabProjects]
		if ok || g.detailOpen[hud.TabProjects] || g.inWorkspace() {
			t.Fatal("vanished row left an empty detail pane", width)
		}
		if *draft != "unsent" || g.projects.workspace.id == "second" {
			t.Fatal("missing row lost draft or selected unrelated project", width)
		}
		found := false
		for _, target := range g.bodyTargets() {
			if focusLabel(target.w) == "Refresh" {
				found = true
			}
		}
		if !found {
			t.Fatal("project list has no refresh route", width)
		}
	}
}
