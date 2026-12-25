//go:build gui

// Exercises Cluster navigation separately from signed participation changes.
// The recording source never reaches a real worker or alters its enrollment.
package gui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
)

type participationRecorder struct {
	*projectionSource
	changes chan domain.ClusterRoute
}

func (r participationRecorder) ClusterPage(_ context.Context, route domain.ClusterRoute) (domain.ClusterPage, error) {
	return domain.ClusterPage{Options: []domain.ClusterOption{{Run: func(context.Context, string) error {
		r.changes <- route
		return nil
	}}}}, nil
}

func TestParticipationNavigation(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		r := participationRecorder{&projectionSource{}, make(chan domain.ClusterRoute, 4)}
		g.runtimeInfo.Queries = r
		d := &g.serviceProjection.Devices[0]
		lookup := func() hud.ActionAddress {
			for _, a := range g.actionCatalog() {
				if a.Address.Kind == "device-participation" {
					return a.Address
				}
			}
			return hud.ActionAddress{}
		}
		var prior hud.ActionAddress
		var previous participationControl
		for _, state := range []string{"active", "paused", "joining", "active"} {
			d.Paused, d.Joining = state != "active", state == "joining"
			current := lookup()
			if current.Kind == "" || current == prior {
				t.Fatal("missing or reused participation command", state)
			}
			if prior.Kind != "" {
				g.invokeAction(prior)
				if g.actions.mode == "" {
					t.Fatal("accepted stale navigation")
				}
				g.closeActionScreen()
				g.applyParticipation(previous)
			}
			g.invokeAction(current)
			if g.cluster.pending != nil || g.clusterTop() != nil || len(r.changes) != 0 {
				t.Fatal("navigation submitted a participation change", state)
			}
			tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
			if tab.Sections[g.selectedSectionIndex(tab)].ActionID != "worker-fixture" {
				t.Fatal("wrong destination")
			}
			previous = g.participationLink("worker-fixture")
			prior = current
		}
		d.Admin = false
		g.applyParticipation(previous)
		if lookup().Kind != "" || g.cluster.pending != nil {
			t.Fatal("control survived demotion")
		}
		d.Admin = true
		g.applyParticipation(g.participationLink("worker-fixture"))
		select {
		case change := <-r.changes:
			if change.Worker != "fixture" || change.Target != "paused" {
				t.Fatal("wrong explicit action")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no explicit action")
		}
		g.Close()
	}
}

func TestPoolCommandDirection(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		row := domain.PoolDeviceRow{
			ClusterOption: domain.ClusterOption{Label: "Fixture", Route: domain.ClusterRoute{Page: "device-detail", Target: "worker-fixture"}},
			PoolStatus: "enabled", PoolToggle: domain.ClusterOption{Label: "Disable fixture", Run: func(context.Context, string) error {
				return nil
			}},
		}
		p := &domain.PoolOverview{Devices: []domain.PoolDeviceRow{row}}
		g.clusterPush(clusterFrame{route: domain.ClusterRoute{Page: "pool", Pool: "Project Pool"}, page: domain.ClusterPage{Title: "Project Pool", Overview: p}})
		lookup := func() hud.ActionAddress {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, a := range g.actionCatalog() {
				if a.Address.Kind == "pool-enrollment" {
					return a.Address
				}
			}
			return hud.ActionAddress{}
		}
		disable := lookup()
		p.Devices[0].PoolStatus = "disabled"
		p.Devices[0].PoolToggle.Label = "Enable fixture"
		enable := lookup()
		if disable.Kind == "" || enable.Kind == "" || disable == enable {
			t.Fatal("pool command did not distinguish enable and disable")
		}
		g.invokeAction(disable)
		if g.actions.mode == "" || g.cluster.pending != nil {
			t.Fatal("stale command could change the opposite state")
		}
		g.closeActionScreen()
		p.Devices[0].PoolToggle.Run = nil
		if lookup().Kind != "" {
			t.Fatal("pool toggle survived authority withdrawal")
		}
	}
}

func TestPoolOrderingNavigation(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		source := participationRecorder{&projectionSource{}, make(chan domain.ClusterRoute, 1)}
		g.runtimeInfo.Queries = source
		target := domain.ClusterRoute{Worker: "fixture", Page: "sync"}
		page := domain.ClusterPage{Title: "Project Pool", Detail: "Review policy ordering.", Options: []domain.ClusterOption{{Label: "Synchronization", Route: target}}}
		g.clusterPush(clusterFrame{route: domain.ClusterRoute{Worker: "fixture", Page: "pool-policy", Pool: page.Title}, page: page})
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		var address hud.ActionAddress
		for _, a := range g.actionCatalog() {
			if a.Address.Kind == "cluster-page" && a.Name == "Synchronization" && a.Address.Owner == target.Worker {
				address = a.Address
			}
		}
		if address.Target == "" {
			t.Fatal("missing ordering review")
		}
		g.invokeAction(address)
		if g.clusterTop() == nil || g.clusterTop().route != target || len(source.changes) > 0 {
			t.Fatal("review did not navigate safely")
		}
		deadline := time.Now().Add(time.Second)
		for g.cluster.pending != nil && time.Now().Before(deadline) {
			g.pollCluster()
			time.Sleep(time.Millisecond)
		}
		g.clusterBack()
		if g.clusterTop() == nil || g.clusterTop().route.Page != "pool-policy" {
			t.Fatal("Back lost the pool policy page")
		}
		g.clusterBack()
		g.invokeAction(address)
		if g.actions.mode == "" {
			t.Fatal("stale ordering review survived Back")
		}
		for _, name := range []string{"", strings.Repeat("longmodel", 9)} {
			m := domain.ModelRef{Provider: "ollama", Name: name}
			desc := g.poolModelDescription(&domain.PoolOverview{GlobalModel: m, ProjectModel: m})
			if !strings.Contains(desc, "\nDefault for") {
				t.Fatal("model defaults merged")
			}
		}
	}
}
