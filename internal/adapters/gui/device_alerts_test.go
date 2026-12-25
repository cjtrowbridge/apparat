//go:build gui

// Exercise the inline review controls on both navigation layouts.
// Review commands never release an identity or decide a replaced request.
package gui

import (
	"context"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

type alertFixture struct {
	ServiceQueries
	decisions chan string
}

func (f alertFixture) DeviceRequests(context.Context) ([]domain.DeviceRequest, error) {
	return nil, nil
}
func (f alertFixture) DecideDevice(_ context.Context, id, decision string) error {
	f.decisions <- id + "/" + decision
	return nil
}

func TestClusterDeviceAlerts(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := horizontalGame()
		if width > 500 {
			g.prefs.Placement = "left_rail"
		}
		g.Layout(width, 844)
		g.runContext = t.Context()
		src := alertFixture{decisions: make(chan string, 3)}
		g.runtimeInfo.Queries = src
		selectTabThroughStrip(t, g, hud.TabCluster)
		for title, choice := range map[string]string{"Deny": "deny", "Approve": "approve", "Block device": "block"} {
			r := domain.DeviceRequest{ID: "request", Kind: "relay", Device: strings.Repeat("x", 43), Host: "relay-test", OS: "linux", Address: "192.0.2.4", Expires: time.Now().Add(5 * time.Minute).UnixMilli()}
			if title == "Approve" {
				r.Kind = "identity"
			}
			g.cluster.devices = deviceAlerts{rows: []domain.DeviceRequest{r}}
			key := hud.ActionAddress{Operation: "open", Kind: "device-request", Owner: "cluster", Target: r.ID}
			g.invokeAction(key)
			if len(src.decisions) != 0 {
				t.Fatal("navigation decided a request")
			}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			targets := g.bodyTargets()
			found := -1
			for idx, target := range targets {
				button, ok := target.w.(*widget.Button)
				if ok && button.Text() != nil && button.Text().Label == title {
					found = idx
					break
				}
			}
			if found < 0 {
				t.Fatal("missing control", width, title)
			}
			g.focusBody(targets, found)
			g.routeNavigation(image.Point{}, false, width == 390, width != 390, 0)
			event.ExecuteDeferred()
			select {
			case got := <-src.decisions:
				if got != r.ID+"/"+choice {
					t.Fatal("wrong decision")
				}
			case <-time.After(time.Second):
				t.Fatal("no decision", title)
			}
			if len(g.cluster.devices.rows) != 0 {
				t.Fatal("handled request still visible")
			}
			g.cluster.devices.decision = nil
			g.invokeAction(key)
			g.decideDevice(r, choice)
			if g.cluster.devices.decision != nil {
				t.Fatal("stale action dispatched")
			}
		}
		g.Close()
	}
}

func TestClusterDirectoryGuidance(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		for _, tc := range []struct {
			view            ServiceProjection
			status, heading string
		}{
			{ServiceProjection{directoryUnavailable: true}, "personal display", "personal display"},
			{ServiceProjection{directoryLocked: true}, "Unlock your personal identity", "Unlock your personal identity"},
			{ServiceProjection{DeviceError: true}, "Could not load", "Could not load"},
			{ServiceProjection{DeviceError: true, Devices: g.serviceProjection.Devices}, "refresh incomplete", "refresh incomplete"},
			{ServiceProjection{identity: "authorized"}, "No saved inference workers", "Use Add New Device"},
		} {
			g.serviceProjection = tc.view
			tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
			found := false
			for i, s := range tab.Sections {
				if s.ActionID == "cluster-status" {
					g.selectSection(hud.TabCluster, i)
					if !strings.Contains(s.Description, tc.status) {
						t.Fatal(width, "incorrect directory status", s.Description)
					}
				}
				if s.Title == "Cluster Devices" && s.IsSelectorHeading() {
					found = strings.Contains(s.Description, tc.heading)
				}
			}
			if !found {
				t.Fatal(width, "missing directory guidance", tc.heading)
			}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
	}
}

func TestClusterHardwareFreshness(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		for i, section := range g.presentedTab(g.shell.Snapshot().ActiveTab()).Sections {
			if section.ActionID == "cluster-status" {
				g.selectSection(hud.TabCluster, i)
			}
		}
		p := &g.serviceProjection
		d := &p.Devices[0]
		v := d.Inventory
		now := time.Now()
		check := func(stale bool, threads string) {
			t.Helper()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			card := g.liveServicesSection().DetailSections[0]
			if strings.Contains(card.Description, "may be stale") != stale || len(card.Rows) != 6 || card.Rows[1].Detail != threads {
				t.Fatal(width, stale, threads, card.Description)
			}
		}
		check(true, "12")
		v.LastContact = now.Unix()
		check(false, "12")
		v.Observed = now.Unix() - 121
		check(true, "12")
		v.Observed = now.Unix()
		v.Retrying = true
		check(true, "12")
		v.Retrying = false
		d.Paused = true
		check(true, "12")
		d.Paused = false
		p.DeviceError = true
		check(true, "12")
		p.DeviceError = false
		d.RosterHardware = map[string]domain.HardwareCapacity{d.Fingerprint: {Threads: 4}}
		check(false, "12")
		d.Inventory = nil
		check(true, "4")
		d.Inventory = v
		d.RosterHardware["other"] = domain.HardwareCapacity{Threads: 8}
		check(true, "20")
		delete(d.RosterHardware, "other")
		p.Peers = []domain.PoolDevice{{ID: "waiting"}}
		check(false, "12")
		if !strings.Contains(g.liveServicesSection().DetailSections[0].Description, "awaiting hardware") {
			t.Fatal("missing report confused with stale capacity")
		}
		p.LocalInventory = domain.WorkerInventory{Observed: now.Unix() - 121, Resources: domain.NodeResources{CPUs: 2}}
		check(true, "14")
		p.LocalInventory.Observed = now.Unix()
		check(false, "14")
		g.Close()
	}
}
