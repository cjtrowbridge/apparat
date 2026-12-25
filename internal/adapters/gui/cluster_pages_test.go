//go:build gui

// Checks that the Cluster gear and Back share the responsive detail stack.
// Covers navigation with an empty cluster and retained parent scroll.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestClusterConnectionStates(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == "cluster-status" {
				g.selectSection(hud.TabCluster, i)
			}
		}
		d := &g.serviceProjection.Devices[0]
		via, latency := "—", "—"
		check := func(connection, inference, route, tip string) {
			t.Helper()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			s := g.liveServicesSection(g.serviceProjection.deviceNames())
			if !strings.Contains(s.Description, tip) || tip == "" && s.Description != "" {
				t.Fatal(width, "unexpected advice", s.Description)
			}
			for _, row := range s.DetailSections[1].Cells {
				if row[0] == d.DisplayName() {
					if row[5] != via || row[6] != latency {
						t.Fatal("incorrect sign-in evidence", width, row[5:7])
					}
					if row[1] != connection || row[2] != inference || row[3] != route || (row[4] == "—") != (d.Inventory == nil || d.Inventory.LastContact == 0) {
						t.Fatal(width, "incorrect connection report", row[1:5])
					}
					return
				}
			}
			t.Fatal("missing device")
		}
		v := d.Inventory
		check("Unknown", "Unknown", "—", "current worker contact")
		v.LastContact = time.Now().Unix()
		d.Path = "saved address"
		d.LoginMicros = 12500
		via, latency = "0", "12.50"
		check("Connected", "Text available", "Direct", "")
		v.Observed -= 180
		check("Connected", "Unknown", "Direct", "")
		v.Observed = time.Now().Unix()
		v.Problem = "offline"
		check("Connected", "Unavailable", "Direct", "")
		v.Problem = ""
		v.Models = append(v.Models, domain.InventoryModel{Decision: true})
		check("Connected", "Text and decisions available", "Direct", "")
		v.Models[0].Text = false
		check("Connected", "Decisions available", "Direct", "")
		v.Models[0].Text = true
		v.Models = v.Models[:1]
		d.ParticipationPending = true
		check("Connected", "Synchronizing", "Direct", "membership")
		d.ParticipationPending = false
		d.Path = "LAN"
		check("Connected", "Text available", "Direct (LAN)", "")
		d.Path = "alternate"
		d.Joining = true
		check("Connected", "Catching up", "Direct (alternate)", "membership")
		d.Joining = false
		d.Path = "Apparat mesh"
		via = "—"
		check("Connected", "Text available", "Apparat mesh", "")
		d.LoginRelays = 2
		via = "2"
		d.Incompatible = true
		check("Connected", "Incompatible", "Apparat mesh", "Update")
		d.Incompatible = false
		check("Connected", "Text available", "Apparat mesh", "")
		v.LastContact -= 130
		check("Stale", "Unknown", "Apparat mesh", "connectivity")
		v.Retrying = true
		check("Retrying", "Unavailable", "Apparat mesh", "network permissions")
		d.Paused = true
		via, latency = "—", "—"
		d.ParticipationPending = true
		check("Pause pending", "Awaiting confirmation", "—", "Pause requested")
		d.ParticipationPending = false
		check("Paused", "Paused", "—", "")
		d.AccessDenied, d.Inventory, d.Admin = true, nil, false
		check("Access denied", "Unavailable", "—", "administrator")
	}
}

func TestClusterSettingsNavigation(t *testing.T) {
	for _, width := range []int{460, 1200} {
		g := NewGame()
		g.width = width
		selectTabThroughStrip(t, g, hud.TabCluster)
		g.openClusterSettings()
		g.rebuildUI(g.shell.Snapshot())
		parent := g.clusterTop()
		if parent == nil || parent.page.Title != "Cluster settings" || g.cluster.gear == nil || !g.detailOpen[hud.TabCluster] {
			t.Fatalf("settings unavailable at width %d", width)
		}
		g.cluster.pane.ScrollTop = .4
		g.clusterPush(clusterFrame{page: domain.ClusterPage{Title: "Pools"}})
		g.clusterBack()
		if g.clusterTop().scroll != .4 {
			t.Fatal("lost parent scroll")
		}
		g.clusterBack()
		if g.clusterTop() != nil || g.detailOpen[hud.TabCluster] {
			t.Fatal("back did not restore list")
		}
	}
}

func TestDeviceDirectoryPoolNavigation(t *testing.T) {
	g := NewGame()
	roster := []domain.PoolDevice{{ID: "d", Host: "Phone", OS: "android", Pools: []string{"Chat Pool"}}, {ID: "w", Worker: true, Pools: []string{"Chat Pool"}}}
	g.serviceProjection.Devices = []domain.ClusterDevice{{Fingerprint: "w", Host: "Worker", Admin: true, Roster: roster}}
	g.serviceProjection.LocalDevice = roster[0]
	g.serviceProjection.Peers = []domain.PoolDevice{{ID: "d", Host: "localhost"}, {ID: "other", Host: "Phone"}}
	rows := g.personalSections()
	if len(rows) != 2 || rows[0].SelectorIcon != "1f4f1" || !rows[0].CurrentDevice || rows[1].CurrentDevice || rows[0].Title != "Phone" {
		t.Fatal(rows)
	}
	opts := g.deviceManagementLinks(rows[0].ActionID)
	if len(opts) != 2 || opts[1].Route.Page != "performance" || opts[0].Label != "Rename Phone" || opts[0].Route.Page != "rename-local" || opts[0].Route.Target != "d" || opts[0].Route.Worker != "w" {
		t.Fatal(opts)
	}
	section := g.routingMembers(hud.Section{ActionID: "chat-pool"})
	if len(section.Rows) != 2 || section.Rows[1].Detail != "Worker" {
		t.Fatal(section)
	}
	g.serviceProjection.Devices[0].Admin = false
	opts = g.deviceManagementLinks("gui-d")
	if len(opts) != 2 || opts[1].Route.Page != "performance" || opts[0].Route.Worker != "" || opts[0].Route.Page != "rename-local" || len(g.deviceManagementLinks("worker-w")) != 0 {
		t.Fatal("nonadmin pool editor")
	}
}

func TestPoolSelectionSaveAndCancel(t *testing.T) {
	for _, button := range []string{"Cancel", "Save changes"} {
		g := NewGame()
		saved := make(chan []string, 1)
		page := domain.ClusterPage{Pools: []string{"Chat", "Research"}, Assigned: []string{"Chat"}, SavePools: func(_ context.Context, p []string) error {
			saved <- p
			return nil
		}}
		selectTabThroughStrip(t, g, hud.TabCluster)
		g.clusterPush(clusterFrame{route: domain.ClusterRoute{Page: "device-pools"}, page: page, selectedPools: map[string]bool{"Chat": true}})
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		var checks []*widget.Checkbox
		for _, w := range g.cluster.pane.GetFocusers() {
			c, ok := w.(*widget.Checkbox)
			if ok {
				checks = append(checks, c)
			}
		}
		if len(checks) != 2 || checks[0].State() != widget.WidgetChecked || checks[1].State() == widget.WidgetChecked {
			t.Fatal("expected saved pool checks")
		}
		iw, _ := g.theme.CheckboxTheme.Image.Unchecked.MinSize()
		if iw < 16 {
			t.Fatal("invisible checkbox")
		}
		checks[0].SetState(widget.WidgetUnchecked)
		checks[1].SetState(widget.WidgetChecked)
		event.ExecuteDeferred()
		if len(saved) != 0 || g.cluster.pending != nil {
			t.Fatal("checkbox submitted a change")
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		var action *widget.Button
		for _, w := range g.cluster.pane.GetFocusers() {
			b, ok := w.(*widget.Button)
			if ok && b.Text() != nil && b.Text().Label == button {
				action = b
			}
		}
		if action == nil {
			t.Fatal("missing action", button)
		}
		action.Click()
		event.ExecuteDeferred()
		if button == "Cancel" {
			if g.clusterTop() != nil || len(saved) != 0 {
				t.Fatal("cancel submitted or retained draft")
			}
		} else {
			select {
			case p := <-saved:
				if !slices.Equal(p, []string{"Research"}) {
					t.Fatal("wrong saved selection", p)
				}
			case <-time.After(time.Second):
				t.Fatal("save did not submit")
			}
		}
	}
}

func TestPoolTabsAndDirectoryReturn(t *testing.T) {
	for _, width := range []int{360, 1200} {
		g := NewGame()
		g.width = width
		g.runtimeInfo.Queries = &projectionSource{}
		selectTabThroughStrip(t, g, hud.TabCluster)
		opt := domain.ClusterOption{Label: "Worker", Route: domain.ClusterRoute{Page: "device-detail", Target: "worker-w"}}
		g.serviceProjection.Devices = []domain.ClusterDevice{{Host: "worker", Fingerprint: "w"}}
		g.clusterPush(clusterFrame{route: domain.ClusterRoute{Page: "pool", Pool: "Chat Pool"}, page: domain.ClusterPage{Title: "Chat Pool", Overview: &domain.PoolOverview{GlobalModel: domain.ModelRef{Provider: "ollama", Name: "test-model"}, Devices: []domain.PoolDeviceRow{{ClusterOption: opt}}}}})
		f := g.clusterTop()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		workerAvailable := false
		for _, action := range g.actionCatalog() {
			if action.Address.Kind == "pool-worker" && action.Address.Target == opt.Route.Target {
				workerAvailable = true
			}
			if action.Address.Kind == "pool-filter" {
				t.Fatal("task filters exposed before selecting Tasks")
			}
		}
		if !workerAvailable || poolViews[0].name != "Devices" || poolViews[1].name != "Tasks" {
			t.Fatal("pool must open on Devices with Tasks second")
		}
		if !poolTaskMatches("succeeded", f.taskFilter) || poolTaskMatches("running", f.taskFilter) || f.oldestFirst {
			t.Fatal("unexpected initial task filter or sort order")
		}
		for _, view := range []string{"Tasks", "Authorized users", "Devices"} {
			g.selectPoolView(f, view)
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		g.clusterOpen(opt.Route)
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if g.clusterTop().route.Target != "worker-w" {
			t.Fatal("wrong device")
		}
		g.clusterBack()
		if g.clusterTop().poolTab != "Devices" || g.clusterTop().route.Pool != "Chat Pool" {
			t.Fatal("lost pool destination on Back")
		}
		g.serviceProjection.Peers = []domain.PoolDevice{{Host: "Phone.local."}}
		g.receiveLAN(`["Worker","phone","fresh"]`)
		if !slices.Equal(g.discoverableNames(), []string{"fresh"}) {
			t.Fatal(g.discoverableNames())
		}
		g.openPeer("Worker")
		if g.lan.selected != "" {
			t.Fatal("known worker reopened in discovery")
		}
	}
}

func TestDiscoveryDeviceBack(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabCluster)
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, s := range tab.Sections {
			if s.ActionID == "add-new-device" {
				g.selectSection(tab.ID(), i)
			}
		}
		stopped := 0
		g.runtimeInfo.BrowseLAN = func(open bool) string {
			if !open {
				stopped++
				return ""
			}
			return `{"network":"wlan0","hosts":["fixture"],"revisions":{"fixture":2}}`
		}
		g.pollLAN()
		if !g.lan.active {
			t.Fatal("discovery did not start")
		}
		g.openPeer("fixture")
		g.rebuildUI(g.shell.Snapshot())
		g.handleDeviceBack()
		if !g.WorkspaceBackAvailable() {
			t.Fatal("missing Back from peer")
		}
		g.RequestWorkspaceBack()
		g.handleDeviceBack()
		g.pollLAN()
		g.rebuildUI(g.shell.Snapshot())
		g.handleDeviceBack()
		if g.lan.selected != "" || stopped != 0 || g.WorkspaceBackAvailable() != (width == 390) {
			t.Fatal("wrong parent after peer Back", width, g.lan.selected, stopped, g.WorkspaceBackAvailable())
		}
		if width == 390 {
			g.RequestWorkspaceBack()
			g.handleDeviceBack()
			g.pollLAN()
			g.handleDeviceBack()
			if g.WorkspaceBackAvailable() || g.detailOpen[hud.TabCluster] || stopped != 1 || g.lan.active {
				t.Fatal("discovery did not yield to the cluster list")
			}
		}
		g.Close()
	}
}

func TestClusterRoleWithdrawal(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		if width > 500 {
			g.prefs.Placement = "left_rail"
		}
		updates := make(chan ServiceProjection, 1)
		g.serviceUpdates = updates
		worker := g.serviceProjection.Devices[0]
		worker.ReplicaRevision = 2
		publish := func(d domain.ClusterDevice) {
			projection := g.serviceProjection
			projection.Devices = []domain.ClusterDevice{d}
			updates <- projection
			g.receiveServices()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		publish(worker)
		route := domain.ClusterRoute{Worker: worker.Fingerprint, Page: "settings"}
		link := domain.ClusterOption{Label: "Test policy", Route: domain.ClusterRoute{Worker: worker.Fingerprint, Page: "people"}}
		page := domain.ClusterPage{Title: "Policy", Options: []domain.ClusterOption{link}}
		g.clusterPush(clusterFrame{route: route, page: page})
		publish(worker)
		var address hud.ActionAddress
		for _, entry := range g.actionCatalog() {
			if entry.Name == link.Label {
				address = entry.Address
			}
		}
		if address.Target == "" {
			t.Fatal("missing authorized page after ordinary refresh")
		}
		g.clusterPush(clusterFrame{form: &link})
		late := make(chan clusterResponse, 1)
		g.cluster.pending = late
		member := worker
		member.Admin = false
		member.ReplicaRevision++
		publish(member)
		late <- clusterResponse{page: page}
		g.pollCluster()
		if g.clusterTop() != nil || g.cluster.pending != nil {
			t.Fatal("obsolete policy stack survived demotion", width)
		}
		g.invokeAction(address)
		if g.clusterTop() != nil || g.actions.mode == "" {
			t.Fatal("stale policy command reopened the page")
		}
		g.closeActionScreen()
		publish(worker)
		g.selectNetworks(worker.Fingerprint)
		publish(member)
		if g.actions.networks != nil {
			t.Fatal("worker interface editor survived demotion")
		}
		g.focusStrip()
		g.moveFocus(g.inward())
		renderNavigation(g)
		if g.nav.strip {
			t.Fatal("withdrawal prevented reentry into Cluster", width)
		}
		g.runtimeInfo.Queries = &matrixSetupFixture{projectionSource: &projectionSource{}}
		worker.Inference = &domain.InferenceStatus{Installer: true}
		publish(worker)
		_, download := g.matrixChoice(worker, "laya:latest", "decision-generation")
		if download.Run == nil || download.Label != "Download" {
			t.Fatal("expected administrator download")
		}
		g.clusterSelect(download)
		if g.clusterTop() == nil {
			t.Fatal("missing confirmation")
		}
		member.Inference = worker.Inference
		publish(member)
		if g.clusterTop() != nil || g.currentDownload(download) {
			t.Fatal("stale download confirmation survived demotion")
		}
		g.Close()
	}
}
