//go:build gui

// Checks pull cancellation, modal state and model matrix eligibility.
// Render with the normal HUD test harness on narrow and wide viewports.
package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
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
		r := domain.ClusterRoute{Page: "models-by-host", Pool: "decision-generation"}
		g.clusterOpen(r)
		g.rebuildUI(g.shell.Snapshot())
		g.clusterBack()
		g.selectNetworks("")
		g.rebuildUI(g.shell.Snapshot())
		if g.actions.networks == nil || g.actions.mode != "choose" || g.actions.panelTitle != networkTitle {
			t.Fatal("missing network modal")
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
	d.Inference.Setups = map[string]domain.ModelSetup{tag: {Phase: "Ready", Digest: "abc", Version: "1", Port: 1}}
	label, _, _ := modelCell(d, tag, "decision-generation")
	if !strings.Contains(label, "Ready") {
		t.Fatal(label)
	}
	d.Inventory.Models[0].Digest = "changed"
	label, _, _ = modelCell(d, tag, "decision-generation")
	if strings.Contains(label, "Ready") {
		t.Fatal("stale digest")
	}
}
