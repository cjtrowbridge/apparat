//go:build gui

// Checks pull cancellation, modal state and model matrix eligibility.
// Render with the normal HUD test harness on narrow and wide viewports.
package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
)

func TestRefreshGesture(t *testing.T) {
	for _, mode := range []string{"conversation", "terminal-session", "file", "editor", "output", "commit", "result"} {
		if workspaceRead(&workspacePanel{mode: mode}) != "" {
			t.Fatal(mode)
		}
	}
	p := pullGesture{scope: "projects"}
	p.move(0, 80, true)
	if p.distance < pullThreshold {
		t.Fatal("not armed")
	}
	for _, m := range []struct {
		x, y   int
		single bool
	}{{0, 42, true}, {88, 100, true}, {0, 100, false}} {
		a := p
		a.move(m.x, m.y, m.single)
		if a.scope != "" {
			t.Fatal("did not cancel")
		}
	}
}
func TestClusterModelMatrix(t *testing.T) {
	for _, width := range []int{400, 1500} {
		g := inventoryGame(t, width, 800)
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == "decision-generation" {
				g.selectSection(hud.TabCluster, i)
			}
		}
		renderNavigation(g)
		if g.clusterTop() != nil || width == 400 && len(g.cluster.tables.panes) != 3 {
			t.Fatalf("expected three tables on parent, got %d scrolling tables", len(g.cluster.tables.panes))
		}
		g.selectNetworks("")
		g.rebuildUI(g.shell.Snapshot())
		if g.actions.networks == nil || g.actions.mode != "networks" || g.actions.panelTitle != networkTitle {
			t.Fatal("missing network page")
		}
		g.backActionScreen()
	}
	tag := "laya:latest"
	d := domain.ClusterDevice{Admin: true, Inventory: &domain.WorkerInventory{Observed: time.Now().Unix(), Version: "1", Port: 1}, Inference: &domain.InferenceStatus{Installer: true}}
	_, action, _ := modelCell(d, tag, "decision-generation")
	if action != "Download" {
		t.Fatal(action)
	}
	d.Inventory.Models = []domain.InventoryModel{{Name: tag, Decision: true, Digest: "abc"}}
	label, action, _ := modelCell(d, tag, "decision-generation")
	if label != "Installed" || action != "" {
		t.Fatal("decision metadata alone cannot prove runner support", label, action)
	}
	d.Inference.Setups = map[string]domain.ModelSetup{tag: {Phase: "Ready", Digest: "abc", Version: "1", Port: 1}}
	label, _, _ = modelCell(d, tag, "decision-generation")
	if !strings.Contains(label, "Ready") {
		t.Fatal(label)
	}
	d.Inventory.Models[0].Digest = "changed"
	label, _, _ = modelCell(d, tag, "decision-generation")
	if strings.Contains(label, "Ready") {
		t.Fatal("stale digest")
	}
}

func TestMatrixClearance(t *testing.T) {
	for _, place := range []string{"top", "bottom"} {
		g := inventoryGame(t, 400, 800)
		g.prefs.Placement = place
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == "decision-generation" {
				g.selectSection(hud.TabCluster, i)
			}
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		pane := g.detailScroll.pane
		if pane == nil || len(g.cluster.tables.panes) != 3 {
			t.Fatal("missing matrix")
		}
		pane.ScrollTop = 1
		renderNavigation(g)
		_, y := g.pttCenter()
		bottom := 0
		for _, table := range g.cluster.tables.panes {
			bottom = max(bottom, table.ViewRect().Max.Y)
		}
		if bottom <= pane.ViewRect().Min.Y || bottom > y-pttRadius {
			t.Fatalf("%s last table edge %d, PTT starts %d, viewport %v", place, bottom, y-pttRadius, pane.ViewRect())
		}
	}
}
