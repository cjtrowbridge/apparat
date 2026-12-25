//go:build gui

// Exercises Cluster navigation separately from signed participation changes.
// The recording source never reaches a real worker or alters its enrollment.
package gui

import (
	"context"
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
