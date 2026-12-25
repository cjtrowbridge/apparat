//go:build gui

// Presents the last synchronized directory and routes edits to the reporting worker.
// The fingerprint identifies a device across multiple worker snapshots.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"slices"
	"strings"
)

func (g *Game) personalSections() []hud.Section {
	seen := map[string]bool{}
	var rows []hud.Section
	var peers []domain.PoolDevice
	for _, w := range g.serviceProjection.Devices {
		peers = append(peers, w.Roster...)
	}
	if g.serviceProjection.LocalDevice.ID != "" {
		peers = append(peers, g.serviceProjection.LocalDevice)
	}
	peers = append(peers, g.serviceProjection.Peers...)
	for _, d := range peers {
		if d.Worker || seen[d.ID] {
			continue
		}
		seen[d.ID] = true
		if d.ID == g.serviceProjection.LocalDevice.ID && !domain.ValidDeviceName(d.Host) {
			d = g.serviceProjection.LocalDevice
		}
		icon, platform := "1f5a7", "Platform not reported"
		switch d.OS {
		case "android", "ios":
			icon, platform = "1f4f1", d.OS
		case "darwin", "linux", "windows", "freebsd", "openbsd", "netbsd":
			icon, platform = "1f4bb", d.OS
		}
		rows = append(rows, hud.Section{ActionID: "gui-" + d.ID, Title: d.DisplayName(""), SelectorColor: hud.SelectorPalette[2], SelectorIcon: icon, CurrentDevice: d.ID != "" && d.ID == g.serviceProjection.LocalDevice.ID, ContentKind: hud.ContentStandard, Rows: []hud.Row{{Label: "App device", Detail: platform}, {Label: "Device fingerprint", Detail: d.ID}}})
	}
	slices.SortStableFunc(rows, func(a, b hud.Section) int {
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	return rows
}

func (g *Game) deviceManagementLinks(action string) []domain.ClusterOption {
	var options []domain.ClusterOption
	for _, w := range g.serviceProjection.Devices {
		if !w.Admin {
			continue
		}
		for _, d := range w.Roster {
			id := "gui-" + d.ID
			if d.Worker {
				id = "worker-" + d.ID
			}
			if id == action {
				if d.Worker {
					options = append(options, domain.ClusterOption{Label: "Select pools", Route: domain.ClusterRoute{Worker: w.Fingerprint, Page: "device-pools", Target: d.ID}})
				}
				page := "rename"
				if action == "gui-"+g.serviceProjection.LocalDevice.ID {
					page = "rename-local"
				}
				label := "Rename " + d.DisplayName(w.Host)
				if len(g.serviceProjection.Devices) > 1 {
					label += " via " + w.DisplayName()
				}
				options = append(options, domain.ClusterOption{Label: label, Route: domain.ClusterRoute{Worker: w.Fingerprint, Page: page, Target: d.ID}})
			}
		}
	}
	local := g.serviceProjection.LocalDevice
	if len(options) == 0 && local.ID != "" && action == "gui-"+local.ID {
		options = append(options, domain.ClusterOption{Label: "Rename " + local.DisplayName(""), Route: domain.ClusterRoute{Page: "rename-local", Target: local.ID}})
	}
	if local.ID != "" && action == "gui-"+local.ID {
		options = append(options, domain.ClusterOption{Label: "Performance", Route: domain.ClusterRoute{Page: "performance"}})
	}
	for _, w := range g.serviceProjection.Devices {
		if w.Admin && action == "worker-"+w.Fingerprint {
			opt := g.ollamaOption(w.Fingerprint)
			if opt.Label != "" {
				options = append(options, opt)
			}
		}
	}
	if action == "gui-"+local.ID && local.ID != "" && g.serviceProjection.LocalInventory.Observed > 0 {
		opt := g.ollamaOption("local")
		if opt.Label != "" {
			options = append(options, opt)
		}
	}
	for _, w := range g.serviceProjection.Devices {
		if action == "worker-"+w.Fingerprint && w.Admin && w.Fingerprint != local.ID {
			if !w.Paused {
				options = append(options, domain.ClusterOption{Label: "Alternate endpoint", Route: domain.ClusterRoute{Page: "worker-endpoint", Worker: w.Fingerprint, Target: w.Cluster}})
			}
			options = append(options, domain.ClusterOption{Label: "Remove from cluster", Route: domain.ClusterRoute{Page: "remove-worker", Worker: w.Fingerprint, Target: w.Cluster}})
		}
	}
	return options
}

func (g *Game) routingMembers(section hud.Section) hud.Section {
	for _, pool := range domain.DefaultPools() {
		if section.ActionID != strings.ReplaceAll(strings.ToLower(pool.Name), " ", "-") {
			continue
		}
		return g.poolSection(section, pool.Name, pool.Priority)
	}
	return section
}

func (g *Game) poolSection(section hud.Section, name, priority string) hud.Section {
	section.Description = "Devices assigned to this pool at the last synchronization."
	section.Rows = nil
	if priority != "" {
		section.Rows = append(section.Rows, hud.Row{Label: "Priority", Detail: priority})
	}
	seen := map[string]bool{}
	for _, w := range g.serviceProjection.Devices {
		for _, d := range w.Roster {
			if d.Worker && !seen[d.ID] && slices.Contains(d.Pools, name) {
				section.Rows = append(section.Rows, hud.Row{Label: "Device", Detail: d.DisplayName(w.Host)})
				seen[d.ID] = true
			}
		}
	}
	if len(seen) == 0 {
		section.Rows = append(section.Rows, hud.Row{Label: "Devices", Detail: "No synchronized assignments."})
	}
	return section
}

func (g *Game) customPools() []hud.Section {
	seen := map[string]bool{}
	for _, p := range domain.DefaultPools() {
		seen[p.Name] = true
	}
	var names []string
	for _, w := range g.serviceProjection.Devices {
		for _, name := range w.PoolNames {
			if !seen[name] && !domain.RetiredPool(name) {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	var sections []hud.Section
	for _, name := range names {
		section := hud.Section{Title: name, ActionID: "routing-pool-" + name, SelectorColor: hud.SelectorPalette[1], ContentKind: hud.ContentStandard}
		sections = append(sections, g.poolSection(section, name, ""))
	}
	return sections
}

func (g *Game) discoveryLabel(host string) string {
	for _, w := range g.serviceProjection.Devices {
		if strings.EqualFold(w.Host, host) {
			return w.DisplayName()
		}
	}
	if domain.ValidDeviceName(host) {
		return host
	}
	return "Unnamed device"
}

// A permission refresh can arrive behind a settings page, its confirmation
// or an in-flight read. Drop that stack and detach its buffered reply.
// Commands already accepted by the owner continue under its own checks.
func (g *Game) dismissWithdrawnPages(next ServiceProjection) {
	if len(g.cluster.stack) == 0 && g.actions.networks == nil {
		return
	}
	for _, prior := range g.serviceProjection.Devices {
		id := prior.Fingerprint
		if id == "" {
			continue
		}
		editingProvider := slices.ContainsFunc(g.cluster.stack, func(f clusterFrame) bool {
			return f.route.Worker == id && f.route.Page == "ollama"
		})
		// Aggregate pools include every reader-visible worker. Their first
		// response may still be in flight, before any rows exist to inspect.
		poolPage := func(f clusterFrame) bool {
			return f.route.Pool != "" && (f.route.Worker == id || f.route.Worker == "" && f.route.Page == "pool")
		}
		retained := slices.ContainsFunc(next.Devices, func(d domain.ClusterDevice) bool {
			if d.Fingerprint != id || d.Cluster != prior.Cluster || d.AccessDenied && !prior.AccessDenied {
				return false
			}
			for _, f := range g.cluster.stack {
				if poolPage(f) && (d.Paused && !prior.Paused ||
					slices.Contains(prior.PoolNames, f.route.Pool) && !slices.Contains(d.PoolNames, f.route.Pool)) {
					return false
				}
			}
			return (!editingProvider || canConfigureProvider(d)) &&
				(!prior.Admin || d.Admin) && (prior.ReplicaRevision == 0 || d.ReplicaRevision != 0)
		})
		if retained && next.identity == g.serviceProjection.identity {
			continue
		}
		if g.actions.networks != nil && g.actions.networks.worker == id {
			g.closeActionScreen()
		}
		for _, f := range g.cluster.stack {
			affected := poolPage(f) || f.route.Worker == id || f.form != nil && f.form.Route.Worker == id
			if !affected && !slices.ContainsFunc(f.page.Options, func(o domain.ClusterOption) bool {
				return o.Route.Worker == id
			}) {
				continue
			}
			g.cluster.pending = nil
			g.cluster.stack = nil
			g.detailOpen[hud.TabCluster] = g.cluster.previousDetail
			delete(g.nav.memory, hud.TabCluster)
			if g.shell.Snapshot().ActiveTab().ID() == hud.TabCluster && g.actions.mode == "" {
				g.ui.ClearFocus()
				g.nav.target = focusTarget{}
			}
			g.layoutDirty = true
			break
		}
	}
}

// Name collisions must not merge reports or make two paths indistinguishable.
// Use longer public identifiers only when the usual short form also collides.
func (p ServiceProjection) deviceNames() map[string]string {
	names := map[string]string{}
	for _, peer := range p.Peers {
		names[peer.ID] = peer.DisplayName("")
	}
	for _, d := range p.Devices {
		for _, peer := range d.Roster {
			names[peer.ID] = peer.DisplayName(d.Host)
		}
	}
	for _, d := range p.Devices {
		names[d.Fingerprint] = d.DisplayName()
	}
	if p.LocalDevice.ID != "" {
		names[p.LocalDevice.ID] = p.LocalDevice.DisplayName("")
	}
	delete(names, "")
	count := map[string]int{}
	short := map[string]int{}
	for id, name := range names {
		key := hud.CommandWords(name)
		count[key]++
		short[key+"/"+hud.CommandWords(id[:min(8, len(id))])]++
	}
	for id, name := range names {
		key := hud.CommandWords(name)
		if count[key] < 2 {
			continue
		}
		pin := id[:min(8, len(id))]
		if short[key+"/"+hud.CommandWords(pin)] > 1 {
			pin = id
		}
		names[id] = name + " · " + pin
	}
	return names
}

func sectionCommandPath(tab hud.Tab, s hud.Section) string {
	path := tab.Title() + " / " + s.Title
	if tab.ID() == hud.TabCluster && s.SelectorSubtitle != "" {
		path += " · " + s.SelectorSubtitle
	}
	return path
}
