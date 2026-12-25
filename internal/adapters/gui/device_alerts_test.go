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
			card := g.liveServicesSection(g.serviceProjection.deviceNames()).DetailSections[0]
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
		if !strings.Contains(g.liveServicesSection(g.serviceProjection.deviceNames()).DetailSections[0].Description, "awaiting hardware") {
			t.Fatal("missing report confused with stale capacity")
		}
		p.LocalInventory = domain.WorkerInventory{Observed: now.Unix() - 121, Resources: domain.NodeResources{CPUs: 2}}
		check(true, "14")
		p.LocalInventory.Observed = now.Unix()
		check(false, "14")
		g.Close()
	}
}

func TestPerformanceCommandTargets(t *testing.T) {
	for _, size := range []image.Point{{390, 844}, {1280, 800}} {
		g := inventoryGame(t, size.X, size.Y)
		calls := make(chan string, 2)
		option := func(label, operation, worker, file string) domain.ClusterOption {
			return domain.ClusterOption{Label: label, Route: domain.ClusterRoute{Page: operation, Worker: worker, Target: file}, Run: func(context.Context, string) error {
				calls <- worker + file
				return nil
			}}
		}
		a, b := option("Save capture with lab", "capture-pair", "first", ""), option("Save capture with lab", "capture-pair", "second", "")
		g.clusterPush(clusterFrame{route: domain.ClusterRoute{Page: "performance"}, page: domain.ClusterPage{Title: "Performance", Options: []domain.ClusterOption{a, b}}})
		f := g.clusterTop()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		choices := g.queryActions("open "+a.Label, true)
		if !choices.Exact || len(choices.Choices) != 2 || choices.Choices[0].Address == choices.Choices[1].Address || choices.Choices[0].Path == choices.Choices[1].Path {
			t.Fatal("same-name capture commands collide")
		}
		old := choices.Choices[0].Address
		f.page.Options[0].Label += " · first"
		f.page.Options[1].Label += " · second"
		named := g.queryActions("open "+a.Label, true)
		if !named.Exact || len(named.Choices) != 2 || named.Choices[0].Address != old || named.Choices[0].Path == named.Choices[1].Path {
			t.Fatal("worker suffix changed the address or suppressed clarification")
		}
		f.page.Options = []domain.ClusterOption{b}
		g.invokeAction(old)
		if g.cluster.pending != nil {
			t.Fatal("replacement worker invoked")
		}
		f.route.Target = "first.ndjson"
		f.page.Options = []domain.ClusterOption{option("Export capture", "capture-export", "", f.route.Target)}
		export := g.queryActions("open export capture", true)
		if !export.Exact || len(export.Choices) != 1 {
			t.Fatal("missing export")
		}
		f.route.Target = "second.ndjson"
		f.page.Options = []domain.ClusterOption{option("Export capture", "capture-export", "", f.route.Target)}
		g.invokeAction(export.Choices[0].Address)
		if g.cluster.pending != nil {
			t.Fatal("replacement file exported")
		}
		g.invokeAction(g.queryActions("open export capture", true).Choices[0].Address)
		select {
		case got := <-calls:
			if got != "second.ndjson" {
				t.Fatal("incorrect export")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no export")
		}
		if len(g.queryActions("open export capture", true).Choices) > 0 {
			t.Fatal("busy command still available")
		}
	}
}

func TestTextBenchmarkLifetimeAndModelRows(t *testing.T) {
	g := inventoryGame(t, 390, 844)
	d := &g.serviceProjection.Devices[0]
	d.Usage = &domain.DeviceUsage{Prompts: 87}
	rate := 1.6
	d.Inference = &domain.InferenceStatus{Benchmarks: []domain.WorkerBenchmark{
		{Tasks: 5}, {Model: d.Inventory.Models[0].Name, Tasks: 2, ModelSpeed: domain.ModelSpeed{Eval: &rate}},
	}}
	c := textBenchmarkCards(g.serviceProjection, g.serviceProjection.deviceNames())[0]
	if !strings.Contains(c.Description, "Tasks Completed: 87") || len(c.Cells) != 1 || c.Cells[0][2] != "1.6" {
		t.Fatal("expected lifetime count and one model row", c)
	}
	g.Close()
}

func diagnosticFixture(g *Game, records bool) {
	page := domain.ClusterPage{Title: "Performance", Detail: "Local hash queue · 0 queued · 0 eligible · 0 running · 0 expired leases"}
	for _, id := range []string{"aaaaaaaa1", "aaaaaaaa2"} {
		page.Options = append(page.Options, domain.ClusterOption{Label: "Save capture with shared-diagnostic-worker · " + id, Route: domain.ClusterRoute{Page: "capture-pair", Worker: id}, Run: func(context.Context, string) error {
			return nil
		}})
	}
	route := domain.ClusterRoute{Page: "performance"}
	if records {
		route.Target = "session-705859190.ndjson"
		page = domain.ClusterPage{Title: route.Target, Detail: `{"hash_queue":{"ObservedMS":1000,"Queued":0,"Eligible":0,"Running":0,"Expired":0},"schema":1,"role":"headless","build":"fixture-end"}` + "\n" + `{"operation":"read","duration_us":100,"rows":42}`}
	}
	g.clusterPush(clusterFrame{route: route, page: page})
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
}

func TestCaptureRecordLayout(t *testing.T) {
	for _, size := range []image.Point{{390, 844}, {1280, 800}} {
		g := inventoryGame(t, size.X, size.Y)
		diagnosticFixture(g, true)
		f := g.clusterTop()
		source := f.page
		title := g.clusterPageTitle(f)
		detail := g.clusterPageDetail(f)
		for _, label := range []*widget.Text{title, detail} {
			label.Validate()
			width, _ := label.PreferredSize()
			if width > int(g.detailTextMaxWidth())+1 {
				t.Fatal("diagnostic text overflow", size, width)
			}
		}
		plain := func(s string) string {
			return strings.ReplaceAll(s, "\n", "")
		}
		if plain(title.Label) != source.Title || plain(detail.Label) != plain(source.Detail) || !strings.Contains(detail.Label, "}\n{") {
			t.Fatal("lost filename or record data")
		}
		line := `{"worker":"` + strings.Repeat("a", 65537) + `","note":"Δ  state","last":1}`
		f.page.Detail = line
		f.route.Pool = "1337"
		large := g.clusterPageDetail(f)
		large.Validate()
		width, height := large.PreferredSize()
		if plain(large.Label) != line || width > int(g.detailTextMaxWidth())+1 || height <= size.Y || f.page.Detail != line || f.route.Pool != "1337" || f.route.Target != source.Title {
			t.Fatal("record contents, cursor or bounds changed", size, width, height)
		}
		g.clusterBack()
		if g.clusterTop() != nil {
			t.Fatal("record Back failed")
		}
		g.Close()
	}
}

func TestProviderControlWithdrawal(t *testing.T) {
	for _, size := range []image.Point{{390, 844}, {1280, 800}} {
		g := inventoryGame(t, size.X, size.Y)
		g.serviceProjection.Devices[0].Inventory.Problem = "unavailable"
		find := func() hud.ActionAddress {
			for _, a := range g.actionCatalog() {
				if a.Address.Kind == "configure-ollama" && strings.Contains(a.Address.Target, "fixture") {
					return a.Address
				}
			}
			return hud.ActionAddress{}
		}
		key := find()
		if key.Kind == "" {
			t.Fatal("missing port action")
		}
		before := g.serviceProjection
		for _, state := range []string{"paused", "denied", "incompatible", "demoted"} {
			next := before
			d := before.Devices[0]
			d.Paused, d.AccessDenied, d.Admin = state == "paused", state == "denied", state != "demoted"
			d.Incompatible = state == "incompatible"
			next.Devices = []domain.ClusterDevice{d}
			d.Inventory.Problem = ""
			if (len(textBenchmarkCards(next, next.deviceNames())) != 0) != (state == "demoted") {
				t.Fatal(state, "unexpected provider usage visibility")
			}
			d.Inventory.Problem = "unavailable"
			g.clusterPush(clusterFrame{route: g.ollamaOption(d.Fingerprint).Route})
			g.cluster.pending = make(chan clusterResponse, 1)
			g.dismissWithdrawnPages(next)
			g.serviceProjection = next
			if find().Kind != "" || g.ollamaOption(d.Fingerprint).Label != "" {
				t.Fatal(state, "still offers provider settings")
			}
			g.invokeAction(key)
			if g.clusterTop() != nil || g.cluster.pending != nil {
				t.Fatal(state, "retained or reopened port editor")
			}
			g.serviceProjection = before
			if find() != key {
				t.Fatal(state, "missing after recovery")
			}
		}
	}
}

func matchingDeviceNames(p *ServiceProjection) {
	p.LocalDevice = domain.PoolDevice{ID: "01234567a", Host: "shared"}
	d := &p.Devices[0]
	d.Host, d.Fingerprint = "shared", "01234567b"
	p.LocalInventory = *d.Inventory
	p.LocalInventory.Usage = &domain.DeviceUsage{Prompts: 7}
	d.Usage = &domain.DeviceUsage{Prompts: 22}
}

func deviceNameCapture(g *Game, path string) {
	if !strings.Contains(path, "same-name") {
		return
	}
	matchingDeviceNames(&g.serviceProjection)
	g.detailOpen[hud.TabCluster] = false
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	if strings.Contains(path, "choices") {
		g.voiceCommand("open section shared")
		renderNavigation(g)
	}
}

func verifyDeviceSelection(t *testing.T, g *Game, worker string) {
	t.Helper()
	updates := make(chan ServiceProjection, 1)
	g.serviceUpdates = updates
	next := g.serviceProjection
	next.Peers = []domain.PoolDevice{{ID: "another", Host: "earlier"}}
	updates <- next
	g.receiveServices()
	tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
	if tab.Sections[g.selectedSectionIndex(tab)].ActionID != worker {
		t.Fatal("directory reorder changed selection")
	}
	next.Devices = nil
	updates <- next
	g.receiveServices()
}
