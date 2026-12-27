//go:build gui

// Projects live local services into Cluster Routing without HTTP or SQL.
// Selection remains local and projections rebuild only when displayed data changes.
package gui

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)

func (game *Game) Close() {
	game.preview.stop()
	for _, copy := range game.projects.externalCopies {
		os.RemoveAll(copy.dir)
	}
	game.stopLAN()
	game.closeDesktopUpdates()
	if game.projects.close != nil {
		game.projects.close()
		game.projects.workers.Wait()
	}
	if game.voice.engine != nil {
		game.voice.engine.Close()
	}
	game.flushPlacement()
	if game.cancelQueries != nil {
		game.cancelQueries()
		game.cancelQueries = nil
	}
}
func (game *Game) receiveServices() {
	select {
	case projection, ok := <-game.serviceUpdates:
		if !ok {
			game.serviceUpdates = nil
			return
		}
		previousThinking := game.defaultThinking()
		if game.serviceProjection.identity != "" && game.serviceProjection.identity != projection.identity {
			game.projects.workspace.clearConversationDrafts()
			game.layoutDirty = true
		}
		if projection.directoryLocked || game.serviceProjection.identity != projection.identity {
			game.resetDeviceAlerts()
		}
		hostChanged := game.serviceProjection.ProjectHostname != projection.ProjectHostname || game.serviceProjection.LocalDevice.Host != projection.LocalDevice.Host
		nameChanged := game.serviceProjection.ScreenName != projection.ScreenName || game.serviceProjection.Desktop != projection.Desktop
		for _, tab := range game.shell.Snapshot().Tabs {
			if tab.ID() != hud.TabCluster {
				continue
			}
			old := game.presentedTab(tab)
			selected := game.selectedSectionIndex(old)
			game.dismissWithdrawnPages(projection)
			var hosts []setupChoice
			setup := game.selectedSections[hud.TabProjects] == 1
			if setup {
				hosts = game.projectHosts()
			}
			w := &game.projects.wizard
			changed := game.serviceProjection.canCloneOn(w.host) != projection.canCloneOn(w.host)
			game.serviceProjection = projection
			if changed {
				w.accessRevision++
				w.accountHost, w.remoteAccount, w.enrollmentHelp, w.providerError = "", "", "", ""
				w.providers = nil
				// Keep the original request ID for an identical retry after access returns.
			}
			if setup && (changed || !slices.Equal(hosts, game.projectHosts())) {
				hostChanged = true
			}
			if game.lan.claim == nil && game.lan.selected != "" && !slices.Contains(game.discoverableNames(), game.lan.selected) {
				game.leavePeer()
			}
			if selected >= 0 {
				delete(game.selectedSections, hud.TabCluster)
				for i, s := range game.presentedTab(tab).Sections {
					if s.ActionID == old.Sections[selected].ActionID {
						game.selectedSections[hud.TabCluster] = i
						break
					}
				}
			}
			break
		}
		active := game.shell.Snapshot().ActiveTab().ID()
		if previousThinking != game.defaultThinking() || active == hud.TabCluster || active == hud.TabSettings && nameChanged || active == hud.TabProjects && hostChanged {
			game.layoutDirty = true
		}
	default:
	}
}
func (game *Game) liveServicesSection(names map[string]string) hud.Section {
	section := hud.Section{ActionID: "cluster-status", Title: "Cluster Status"}
	section.Description = game.serviceProjection.directoryNotice()
	if len(game.serviceProjection.Devices) == 0 && section.Description == "" {
		section.Description = "No saved inference workers."
	}
	now := time.Now()
	if len(game.serviceProjection.Devices) > 0 {
		section.Description = strings.TrimSpace(section.Description + " " + statusGuidance(game.serviceProjection.Devices, now))
	}
	members := hardwareMembers(game.serviceProjection, now)
	section.DetailSections = []hud.Section{hardwareCard(members), deviceUsageCard(game.serviceProjection, members, names), workerPerformanceCard(game.serviceProjection, now, names)}
	return section
}

func (game *Game) presentedTab(tab hud.Tab) hud.Tab {
	if tab.ID() == hud.TabSettings {
		return game.desktopSettings(tab)
	}
	if tab.ID() == hud.TabProjects && game.projects.store != nil {
		return game.projectTab(tab)
	}
	if tab.ID() == hud.TabCluster && game.runtimeInfo.Queries != nil {
		tab.Summary = "Browse saved devices and pool assignments. Inference types show current worker advertisements."
		names := game.serviceProjection.deviceNames()
		sections := []hud.Section{game.liveServicesSection(names)}
		for _, s := range tab.Sections {
			if s.Title == "Cluster Devices" && s.IsSelectorHeading() {
				switch {
				case game.serviceProjection.directoryNotice() != "":
					s.Description = game.serviceProjection.directoryNotice()
				case len(game.serviceProjection.Devices) == 0 && len(game.serviceProjection.Peers) == 0 && game.serviceProjection.LocalDevice.ID == "":
					s.Description = "Use Add New Device to find a worker."
				default:
					s.Description = "Personal app devices appear above headless workers."
				}
			}
			if s.Title == "Tasks" && s.IsSelectorHeading() {
				sections = append(sections, game.customPools()...)
			}
			s = game.routingMembers(s)
			sections = append(sections, s)
			if s.ActionID == "add-new-device" {
				sections = append(sections, game.personalSections()...)
				for _, d := range game.serviceProjection.Devices {
					rows := []hud.Row{{Label: "Last known endpoint", Detail: d.Address}, {Label: "Worker fingerprint", Detail: d.Fingerprint}, {Label: "Cluster", Detail: d.Cluster}}
					if d.ReplicaRevision > 0 {
						rows = append(rows, hud.Row{Label: "Last applied worker view", Detail: fmt.Sprintf("Revision %d · %d available pools · checks every %d seconds", d.ReplicaRevision, d.PoolCount, d.PollSeconds)})
						if d.Admin {
							rows = append(rows, hud.Row{Label: "Worker policy at last sync", Detail: fmt.Sprintf("Revision %d", d.PolicyRevision)})
						}
					} else {
						rows = append(rows, hud.Row{Label: "Synchronization", Detail: "Awaiting first authorized worker view."})
					}
					sections = append(sections, hud.Section{ActionID: "worker-" + d.Fingerprint, Title: d.DisplayName(), SelectorColor: s.SelectorColor, ContentKind: hud.ContentStandard, Rows: rows})
				}
			}
		}
		tab.Sections = game.inventorySections(sections, names)
	}
	return tab
}

func (g *Game) workerAction(action string, callback func(string)) func() {
	for _, d := range g.serviceProjection.Devices {
		if callback != nil && action == "worker-"+d.Fingerprint {
			return func() {
				go callback(d.Fingerprint)
			}
		}
	}
	return nil
}

func deviceUsageCard(p ServiceProjection, members map[string]hardwareReport, names map[string]string) hud.Section {
	card := hud.Section{ContentKind: "cluster-devices", Title: "Devices", Description: "Connection, inference availability, installed hardware and lifetime totals. Via and sign-in time describe the last successful login."}
	now := time.Now()
	status := map[string]domain.ClusterDevice{}
	details := map[string]domain.DeviceUsage{}
	indirect := map[string]domain.DeviceUsage{}
	for _, d := range p.Devices {
		for id, usage := range d.RosterUsage {
			prior, ok := indirect[id]
			if !ok || usage.Prompts > prior.Prompts {
				indirect[id] = usage
			}
		}
	}
	for id, usage := range indirect {
		details[id] = usage
	}
	for _, d := range p.Devices {
		status[d.Fingerprint] = d
		usage := d.Usage
		if d.Inventory != nil && d.Inventory.Usage != nil && (usage == nil || usage.Prompts < d.Inventory.Usage.Prompts) {
			usage = d.Inventory.Usage
		}
		if usage != nil {
			details[d.Fingerprint] = *usage
		}

	}
	ids := slices.Sorted(maps.Keys(members))
	for _, id := range ids {
		h := members[id].capacity
		name := names[id]
		if name == "" {
			name = "Device " + id[:min(8, len(id))]
		}
		connection, route, age, available := "Unknown", "—", "—", "No direct report"
		d, known := status[id]
		if known {
			presence := workerPresence(d, now)
			connection, available, _ = strings.Cut(presence, " · ")
			connection, _, _ = strings.Cut(connection, " via ")
			switch d.Path {
			case "saved address":
				route = "Direct"
			case "LAN":
				route = "Direct (LAN)"
			case "alternate":
				route = "Direct (alternate)"
			case "Apparat mesh":
				route = "Apparat mesh"
			}
			if d.Inventory != nil && d.Inventory.LastContact > 0 {
				age = time.Duration(max(int64(0), now.Unix()-d.Inventory.LastContact) * int64(time.Second)).String()
			}
			if d.AccessDenied {
				route, age = "—", "—"
			} else if d.Paused {
				connection = "Paused"
				if d.ParticipationPending && !d.Joining {
					connection = "Pause pending"
				}
				route = "—"
			}
		}
		if id == p.LocalDevice.ID || p.LocalDevice.ID == "" && id == "local" {
			connection = "This device"
			available = inferenceAvailability(&p.LocalInventory, now)
		}
		via, latency := "—", "—"
		if route != "—" && d.LoginMicros > 0 {
			latency = fmt.Sprintf("%.2f", float64(d.LoginMicros)/1000)
			if d.Path == "Apparat mesh" && d.LoginRelays > 0 {
				via = fmt.Sprint(d.LoginRelays)
			} else if d.Path != "Apparat mesh" {
				via = "0"
			}
		}
		row := []string{name, connection, available, route, age, via, latency}
		if h == (domain.HardwareCapacity{}) {
			row = append(row, "—", "—", "—", "—", "—", "—", "—")
		} else {
			row = append(row, fmt.Sprint(h.Cores), fmt.Sprint(h.Threads), fmt.Sprint(max(h.GPUs, h.UnratedGPUs)), fmt.Sprint(h.UnratedGPUs), capacityGiB(h.RAM), capacityGiB(h.VRAM), capacityGiB(h.Disk))
		}
		usage, reported := details[id]
		if reported {
			row = append(row, fmt.Sprint(usage.Tokens), fmt.Sprint(usage.Prompts))
		} else {
			row = append(row, "—", "—")
		}
		card.Cells = append(card.Cells, row)
	}
	card.Columns = []string{"Device", "Connection", "Inference", "Route", "Last contact", "Via (relays)", "Sign-in ms", "CPU cores", "CPU threads", "GPUs", "GPUs unrated", "RAM GiB", "VRAM GiB", "Disk GiB", "Tokens generated", "Prompts served"}
	slices.SortStableFunc(card.Cells, func(a, b []string) int {
		return strings.Compare(a[0], b[0])
	})
	return card
}

func statusGuidance(devices []domain.ClusterDevice, now time.Time) string {
	var tips []string
	for _, d := range devices {
		presence := workerPresence(d, now)
		var tip string
		switch {
		case d.AccessDenied:
			tip = "Access denied. Ask a cluster administrator to review membership."
		case d.Paused && d.ParticipationPending && !d.Joining:
			tip = "Pause requested. Wait for confirmation before assuming service has stopped."
		case d.Paused:
			continue
		case strings.HasPrefix(presence, "Retrying"):
			tip = "Retrying. Check the worker and network permissions. The route shows the last successful connection."
		case strings.HasPrefix(presence, "Stale"):
			tip = "Stale. No recent worker contact. Check connectivity before relying on cached data."
		case d.Incompatible:
			tip = "Incompatible inference protocol. Update the worker and console."
		case d.Joining || d.ParticipationPending:
			tip = "Wait for membership to synchronize before submitting work."
		case strings.HasPrefix(presence, "Unknown"):
			tip = "Waiting for current worker contact. Check network access if this persists."
		}
		if tip != "" && !slices.Contains(tips, tip) {
			tips = append(tips, tip)
		}
	}
	return strings.Join(tips, "\n")
}

func workerPresence(d domain.ClusterDevice, now time.Time) string {
	if d.AccessDenied {
		return "Access denied · Unavailable"
	}
	v := d.Inventory
	connection := "Unknown"
	available := "Unknown"
	switch {
	case v != nil && v.Retrying:
		connection = "Retrying"
		available = "Unavailable"
	case v != nil && v.LastContact > 0:
		if recentWorkerContact(v, now) {
			connection = "Connected"

			available = inferenceAvailability(v, now)
		} else {
			connection = "Stale"
		}
	}
	switch {
	case d.Incompatible && !d.Paused:
		available = "Incompatible"
	case d.Joining:
		available = "Catching up"
	case d.Paused && d.ParticipationPending:
		available = "Awaiting confirmation"
	case d.Paused:
		available = "Paused"
	case d.ParticipationPending:
		available = "Synchronizing"
	case d.Inference != nil && d.Inference.OfflineSince > 0:
		available = "Unavailable"
	}
	return connection + " · " + available
}

func inferenceAvailability(v *domain.WorkerInventory, now time.Time) string {
	if !v.Fresh(now) || v.Retrying {
		return "Unknown"
	}
	if v.HasDecision(now) && v.HasText(now) {
		return "Text and decisions available"
	}
	if v.HasDecision(now) {
		return "Decisions available"
	}
	if v.HasText(now) {
		return "Text available"
	}
	return "Unavailable"
}

func (g *Game) desktopSettings(tab hud.Tab) hud.Tab {
	_, attached := g.runtimeInfo.Queries.(desktopSource)
	if !attached {
		return tab
	}
	summary := g.serviceProjection.Desktop
	if summary == "" {
		summary = "Connecting to the local daemon…"
	}
	sections := []hud.Section{{ActionID: "local-daemon", Title: "Local daemon", Description: summary}}
	for _, section := range tab.Sections {
		switch section.ActionID {
		case "updates":
			section.Description = "The installer manages this display and daemon together."
		case "api-configuration":
			if g.displayOnly() {
				section.Description = "This display can read connection status. Changing network permissions requires a local administrator."
			}
		case "personal-identity":
			if g.displayOnly() {
				section.Description = "This display has no personal session."
			} else {
				section.Description = "Personal access active. Close this client to end the session."
			}
		case "thinking-default", "session-names":
			if g.displayOnly() {
				continue
			}
		case "speech-recognition":
			if g.displayOnly() {
				continue
			}
		}
		sections = append(sections, section)
	}
	tab.Sections = sections
	return tab
}

func (g *Game) displayOnly() bool {
	_, attached := g.runtimeInfo.Queries.(desktopSource)
	_, personal := g.runtimeInfo.Queries.(networkSource)
	return attached && !personal
}
