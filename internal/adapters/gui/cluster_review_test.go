//go:build gui

// Exercise delayed buttons against replacement pages in the same stack slot.
// All actions are inert recorders. No policy or registration can be changed.
package gui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

func TestClusterReviewReplacement(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		defer g.Close()
		calls := make(chan int, 3)
		open := func(index int) {
			opt := domain.ClusterOption{Label: "Confirm removal", Run: func(context.Context, string) error {
				calls <- index
				return nil
			}}
			page := domain.ClusterPage{Title: "Remove fixture from cluster?", Detail: "Worker " + strings.Repeat("W", 43) + "\nSet up from scratch to return.", Options: []domain.ClusterOption{opt}}
			g.clusterPush(clusterFrame{route: domain.ClusterRoute{Page: "remove-worker", Worker: "fixture"}, page: page})
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		button := func(name string) *widget.Button {
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == name {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing review control", name)
			return nil
		}
		click := func(b *widget.Button) {
			b.Click()
			event.ExecuteDeferred()
		}
		open(1)
		old := button("Confirm removal")
		click(button("Cancel"))
		if g.clusterTop() != nil || g.cluster.pending != nil {
			t.Fatal("cancellation retained a review")
		}
		open(2)
		click(old)
		if g.cluster.pending != nil {
			t.Fatal("a cancelled review executed after reopening")
		}
		if len(calls) != 0 {
			t.Fatal("cancel reached recorder")
		}
		click(button("Confirm removal"))
		select {
		case i := <-calls:
			if i != 2 {
				t.Fatal("wrong review")
			}
		case <-time.After(time.Second):
			t.Fatal("current confirmation unavailable")
		}
	}
}
