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
			PoolStatus:    "enabled", PoolToggle: domain.ClusterOption{Label: "Disable fixture", Run: func(context.Context, string) error {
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
		if g.cluster.pending == nil {
			t.Fatal("Back left the old ordering prerequisite on screen")
		}
		deadline = time.Now().Add(time.Second)
		for g.cluster.pending != nil && time.Now().Before(deadline) {
			g.pollCluster()
			time.Sleep(time.Millisecond)
		}
		if g.cluster.pending != nil || g.clusterTop().page.Detail == page.Detail || g.clusterTop().route.Worker != target.Worker || g.clusterTop().route.Pool != page.Title {
			t.Fatal("Back did not refresh the original worker and pool")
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

func TestPoolOverviewWithdrawal(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		updates := make(chan ServiceProjection, 1)
		g.serviceUpdates = updates
		worker := g.serviceProjection.Devices[0]
		worker.ReplicaRevision = 3
		worker.PoolNames = []string{"Project Pool", "Other"}
		publish := func(items ...domain.ClusterDevice) {
			next := g.serviceProjection
			next.Devices = items
			updates <- next
			g.receiveServices()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		route := domain.ClusterRoute{Page: "pool", Pool: "Project Pool"}
		option := domain.ClusterOption{Label: "Pool settings", Route: domain.ClusterRoute{Page: "pool-policy", Worker: worker.Fingerprint, Pool: route.Pool}}
		page := domain.ClusterPage{Title: route.Pool, Overview: &domain.PoolOverview{
			Policy: []domain.ClusterOption{option}, Users: []string{"Fixture"},
			Tasks: []domain.PoolTaskRow{{ID: "sample", Worker: worker.Fingerprint}},
		}}
		for _, change := range []string{"demoted", "denied", "paused", "removed", "pool lost", "pending first read"} {
			publish(worker)
			g.clusterPush(clusterFrame{route: route, page: page, poolTab: "Authorized users"})
			next := worker
			next.ReplicaRevision++
			next.PoolNames = []string{route.Pool}
			publish(next)
			if g.clusterTop() == nil {
				t.Fatal("unrelated update dismissed active pool")
			}
			var address hud.ActionAddress
			for _, a := range g.actionCatalog() {
				if a.Address.Kind == "pool-policy" {
					address = a.Address
				}
			}
			if address.Target == "" {
				t.Fatal("missing authorized command")
			}
			late := make(chan clusterResponse, 1)
			g.cluster.pending = late
			switch change {
			case "demoted":
				next.Admin = false
			case "denied":
				next.AccessDenied = true
			case "paused":
				next.Paused = true
			case "removed":
				next.Fingerprint = "other"
			case "pool lost":
				next.PoolNames = nil
			case "pending first read":
				g.clusterTop().page = domain.ClusterPage{}
				next.Admin = false
			}
			publish(next)
			late <- clusterResponse{page: page}
			g.pollCluster()
			if g.clusterTop() != nil || g.cluster.pending != nil {
				t.Fatalf("%s left a stale aggregate page at width %d", change, width)
			}
			g.invokeAction(address)
			if g.clusterTop() != nil || g.actions.mode == "" {
				t.Fatal("obsolete policy link survived", change)
			}
			g.closeActionScreen()
		}
		g.Close()
	}
}

func TestPoolIdentifierBounds(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		for _, sample := range []struct{ page, text string }{
			{"user", "Sam · " + strings.Repeat("W", 43)},
			{"sync", "Ordering device: " + strings.Repeat("W", 43)},
			{"task", strings.Repeat("a", 26) + "\nVerified SHA-256 result\n" + strings.Repeat("e", 64)},
			{"inference-task", "Executor " + strings.Repeat("M", 43) + "\nInput\n" + strings.Repeat("Δ  data", 32)},
		} {
			route := domain.ClusterRoute{Worker: "fixture", Page: sample.page}
			f := clusterFrame{route: route, page: domain.ClusterPage{Detail: sample.text}}
			label := g.clusterPageDetail(&f)
			label.Validate()
			w, _ := label.PreferredSize()
			if w > int(g.detailTextMaxWidth())+1 {
				t.Error("clipped identifier", sample.page, width, w)
			}
			if strings.ReplaceAll(label.Label, "\n", "") != strings.ReplaceAll(sample.text, "\n", "") ||
				f.page.Detail != sample.text || f.route != route {
				t.Fatal("render changed data or owner")
			}
		}
		g.Close()
	}
}

func TestPoolTaskAddresses(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		hash := domain.PoolTaskRow{ID: strings.Repeat("1", 26), Worker: "fixture", Host: "Worker", State: "queued", Changed: 101}
		model := hash
		model.Inference = true
		other := hash
		other.Worker = "other"
		g.serviceProjection.Devices = []domain.ClusterDevice{{Host: hash.Host, Fingerprint: hash.Worker}, {Host: other.Host, Fingerprint: other.Worker}}
		p := &domain.PoolOverview{Tasks: []domain.PoolTaskRow{hash, model, other}}
		route := domain.ClusterRoute{Page: "pool", Pool: "Chat Pool"}
		g.clusterPush(clusterFrame{route: route, page: domain.ClusterPage{Title: route.Pool, Overview: p}, poolTab: "Tasks", taskFilter: "Queued", oldestFirst: true})
		commands := func() []catalogAction {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			var out []catalogAction
			for _, a := range g.actionCatalog() {
				if a.Address.Kind == "pool-task" {
					out = append(out, a)
				}
			}
			return out
		}
		choices := commands()
		if len(choices) != 3 || choices[0].Address == choices[1].Address || choices[0].Path == choices[1].Path ||
			choices[0].Address == choices[2].Address || choices[0].Path == choices[2].Path {
			t.Fatal("separate queue records share one command")
		}
		p.Tasks = p.Tasks[1:]
		g.invokeAction(choices[0].Address)
		if g.actions.mode == "" || g.clusterTop().route != route {
			t.Fatal("old hash task opened the inference record")
		}
		g.closeActionScreen()
		g.invokeAction(choices[1].Address)
		got := g.clusterTop().route
		if got.Page != "inference-task" || got.Pool != route.Pool || got.Worker != hash.Worker || got.Target != hash.ID {
			t.Fatal("changed task identity")
		}
		g.clusterBack()
		f := g.clusterTop()
		if f == nil || f.taskFilter != "Queued" || !f.oldestFirst || f.poolTab != "Tasks" {
			t.Fatal("lost task selection")
		}
		f.taskFilter = "Completed"
		if len(commands()) != 0 {
			t.Fatal("hidden task retained its command")
		}
		g.Close()
	}
}

func TestPoolTaskListBounds(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		label := "succeeded · " + strings.Repeat("a9", 16)
		f := &clusterFrame{route: domain.ClusterRoute{Page: "tasks", Worker: "fixture", Pool: "Project Pool"}}
		visible := g.clusterOptionLabel(f, label)
		if strings.Join(strings.Fields(visible), "") != strings.Join(strings.Fields(label), "") || width == 390 && !strings.Contains(visible, "\n") {
			t.Fatal("task label truncated or not wrapped", width, visible)
		}
		g.Close()
	}
}

func TestPolicyChooserTargets(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		g.serviceProjection.Devices = []domain.ClusterDevice{
			{Host: "studio.east", Fingerprint: "12345678east", Admin: true},
			{Host: "studio.west", Fingerprint: "12345678west", Admin: true, Incompatible: true},
			{Host: "blocked", Fingerprint: "denied", Admin: true, AccessDenied: true},
		}
		g.openClusterSettings()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		seen := map[string]bool{}
		for _, a := range g.actionCatalog() {
			if a.Address.Kind == "cluster-page" {
				seen[hud.CommandWords(a.Path)] = true
			}
		}
		if len(g.clusterTop().page.Options) != 2 || len(seen) != 2 {
			t.Error("worker chooser did not distinguish eligible workers")
		}
		for _, page := range []string{"group", "user", "access", "people", "pool-add-user"} {
			label := "Sam · " + strings.Repeat("W", 43)
			f := &clusterFrame{route: domain.ClusterRoute{Page: page}, page: domain.ClusterPage{Title: label}}
			visible := g.clusterOptionLabel(f, label)
			if strings.Join(strings.Fields(visible), "") != strings.Join(strings.Fields(label), "") || width == 390 && !strings.Contains(visible, "\n") {
				t.Error("unwrapped policy option", page)
			}
		}
		g.Close()
	}
}

func TestPolicyWords(t *testing.T) {
	for _, width := range []int{360, 390, 1280} {
		g := inventoryGame(t, width, 844)
		f := clusterFrame{route: domain.ClusterRoute{Page: "settings"}, page: domain.ClusterPage{Title: "Cluster settings", Detail: "Choose an authenticated worker with administrator access to configure cluster policy."}}
		if strings.Join(strings.Fields(g.clusterPageTitle(&f).Label), " ") != f.page.Title ||
			strings.Join(strings.Fields(g.clusterPageDetail(&f).Label), " ") != f.page.Detail {
			t.Error("split policy words", width)
		}
		g.Close()
	}
}
