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
	"github.com/cjtrowbridge/apparat/internal/hud"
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

func TestDeviceNameReviewWithdrawal(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, page := range []string{"rename-local", "rename"} {
			g := inventoryGame(t, width, 844)
			defer g.Close()
			worker := g.serviceProjection.Devices[0]
			worker.ReplicaRevision = 1
			local := domain.PoolDevice{ID: "local", Host: "Local"}
			worker.Roster = []domain.PoolDevice{local, {ID: worker.Fingerprint, Worker: true, Host: "Worker"}}
			g.serviceProjection.LocalDevice = local
			updates := make(chan ServiceProjection, 1)
			g.serviceUpdates = updates
			draw := func() {
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
			}
			publish := func() {
				next := g.serviceProjection
				next.Devices = []domain.ClusterDevice{worker}
				updates <- next
				g.receiveServices()
				draw()
			}
			publish()
			action := "worker-" + worker.Fingerprint
			if page == "rename-local" {
				action = "gui-" + local.ID
			}
			var route domain.ClusterRoute
			for _, opt := range g.deviceManagementLinks(action) {
				if opt.Route.Page == page {
					route = opt.Route
				}
			}
			if route.Worker != worker.Fingerprint {
				t.Fatal("missing worker-scoped command", page)
			}
			calls := make(chan string, 2)
			save := domain.ClusterOption{Label: "Save name", Input: "Device hostname", Run: func(_ context.Context, name string) error {
				calls <- name
				return domain.ErrClusterNameUnconfirmed
			}}
			g.clusterPush(clusterFrame{route: route})
			g.cluster.pending = make(chan clusterResponse, 1)
			g.cluster.pending <- clusterResponse{page: domain.ClusterPage{Title: "Rename fixture", Options: []domain.ClusterOption{save}}}
			g.pollCluster()
			f := g.clusterTop()
			f.draft = "Fixture-name"
			draw()
			button := func() *widget.Button {
				t.Helper()
				for _, target := range g.bodyTargets() {
					if focusLabel(target.w) == save.Label {
						return target.w.(*widget.Button)
					}
				}
				t.Fatal("missing rendered Save", width, page)
				return nil
			}
			if page == "rename-local" {
				before := button().GetWidget().Rect
				button().Click()
				event.ExecuteDeferred()
				end := time.Now().Add(time.Second)
				for g.cluster.pending != nil && time.Now().Before(end) {
					g.pollCluster()
					time.Sleep(time.Millisecond)
				}
				draw()
				if len(calls) != 1 || <-calls != f.draft || f.draft != "Fixture-name" || f.notice != domain.ErrClusterNameUnconfirmed.Error() || !f.retryAt.IsZero() {
					t.Fatal("lost local save confirmation or draft", width)
				}
				// The scrolling pane does not expose its widget tree. Check
				// the same content builder and the live layout independently.
				after := button().GetWidget().Rect
				if after.Min.Y <= before.Min.Y || !after.In(g.cluster.pane.ViewRect()) {
					t.Fatal("notice did not move Save within the visible pane", width, before, after, g.cluster.pane.ViewRect())
				}
				pane := widget.NewContainer()
				g.clusterContent(pane)
				if !containsLabel(collectTextLabels(pane), f.notice) {
					t.Fatal("partial result missing from form", width)
				}
			}
			held := button()
			worker.Admin = false
			worker.ReplicaRevision++
			publish()
			held.Click()
			event.ExecuteDeferred()
			if g.clusterTop() != nil || g.cluster.pending != nil || len(calls) != 0 {
				t.Fatal("demoted review submitted a name", width, page)
			}
		}
	}
}

func TestDeviceReviewLifetime(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, change := range []string{"paths", "expired", "locked", "switched", "initial-lock", "unrelated"} {
			t.Run(change, func(t *testing.T) {
				g := inventoryGame(t, width, 844)
				defer g.Close()
				g.runContext = t.Context()
				src := alertFixture{decisions: make(chan string, 2)}
				g.runtimeInfo.Queries = src
				g.serviceProjection.identity = "original"
				a := &g.cluster.devices
				deviceReviewFixture(g)
				second := a.rows[1]
				g.voiceCommand("open review identity request from office")
				renderNavigation(g)
				if len(g.actions.choices) != 2 || len(src.decisions) != 0 {
					t.Fatal(width, "expected two review choices")
				}
				key := g.actions.choices[0].Address
				if change == "initial-lock" {
					g.serviceProjection.identity = ""
				}
				if change == "unrelated" {
					g.closeActionScreen()
					g.actionNotice("Unrelated prompt", nil)
				}
				switch change {
				case "paths":
					if g.actions.choices[0].Path == g.actions.choices[1].Path {
						t.Fatal(width, "indistinguishable reviews")
					}
					g.voiceCommand("first")
					if a.selected != key.Target || len(src.decisions) != 0 {
						t.Fatal("wrong review or unsolicited decision")
					}
					return
				case "expired":
					a.rows[0].Expires = time.Now().Add(-time.Second).UnixMilli()
					g.pollDeviceAlerts()
					if len(a.rows) != 1 || a.rows[0] != second {
						t.Fatal("expiry removed another device")
					}
				default:
					a.pending = make(chan []domain.DeviceRequest, 1)
					a.pending <- a.rows
					next := g.serviceProjection
					next.identity = "other"
					if change != "switched" {
						next.identity, next.directoryLocked = "", true
					}
					updates := make(chan ServiceProjection, 1)
					g.serviceUpdates = updates
					updates <- next
					g.receiveServices()
					g.pollDeviceAlerts()
					if len(a.rows) != 0 {
						t.Fatal(width, "previous reader's requests remained")
					}
				}
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				if change == "unrelated" && (g.actions.mode != "choose" || g.actions.background != nil) {
					t.Fatal("lost unrelated prompt or retained previous background")
				}
				if len(g.actions.choices) != 0 || len(src.decisions) != 0 {
					t.Fatal(width, "withdrawn request remained in clarification")
				}
			})
		}
	}
}

func deviceReviewFixture(g *Game) {
	first := domain.DeviceRequest{ID: "first", Kind: "identity", Host: "office", OS: "linux", Address: "192.0.2.4", Device: strings.Repeat("a", 43), Expires: time.Now().Add(time.Minute).UnixMilli()}
	second := first
	second.ID, second.Device = "second", first.Device[:42]+"b"
	g.cluster.devices = deviceAlerts{rows: []domain.DeviceRequest{first, second}, next: time.Now().Add(time.Minute)}
	g.detailOpen[hud.TabCluster] = false
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
}

func captureDeviceReview(g *Game, path string) {
	if !strings.Contains(path, "device-review") {
		return
	}
	deviceReviewFixture(g)
	if strings.Contains(path, "choices") {
		g.voiceCommand("open review identity request from office")
		renderNavigation(g)
	}
}
