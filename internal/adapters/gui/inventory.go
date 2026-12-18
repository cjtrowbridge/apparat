//go:build gui

// Presents measured device capacity, Ollama inventory and future capability placeholders.
// The selector badge and per-type device list derive from the same fresh observation.
package gui

import (
	"context"
	"errors"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"strings"
	"time"
)

var inferenceKinds = []struct{ id, title, icon string }{
	{"text-generation", "Text Generation", "1f4ac"},
	{"decision-generation", "Decision Generation", "2705"},
	{"image-generation", "Image Generation", "1f5bc"},
	{"text-to-speech", "Text-to-Speech", "1f50a"},
	{"speech-to-text", "Speech-to-Text", "1f3a4"},
	{"video-generation", "Video Generation", "1f3ac"},
}

func (g *Game) ollamaOption(worker string) domain.ClusterOption {
	var v *domain.WorkerInventory
	if worker == "local" {
		v = &g.serviceProjection.LocalInventory
	} else {
		for _, d := range g.serviceProjection.Devices {
			if d.Fingerprint == worker {
				v = d.Inventory
				break
			}
		}
	}
	return domain.ClusterOption{Label: ollamaPortLabel(v), Route: domain.ClusterRoute{Page: "ollama", Worker: worker}}
}
func ollamaPortLabel(v *domain.WorkerInventory) string {
	if v != nil && (v.Retrying || v.Version != "" && v.Problem == "") {
		return ""
	}
	if v != nil && (v.Configured || v.Version != "") {
		return "Change Ollama port"
	}
	return "Configure Ollama port"
}
func inventoryDetail(v *domain.WorkerInventory, configure string) []hud.Section {
	now := time.Now()
	capacity := hud.Section{Title: "System resources", Description: "No authenticated resource report available."}
	if v != nil && v.Observed > 0 {
		r := v.Resources
		capacity.Description = "Observed " + time.Unix(v.Observed, 0).Local().Format("2006-01-02 15:04:05 MST")
		if !v.Fresh(now) {
			capacity.Description += " · stale"
		}
		cpu := fmt.Sprintf("%d logical CPUs · %s/%s", r.CPUs, r.OS, r.Arch)
		if r.CPUPercent != nil {
			cpu += fmt.Sprintf(" · %.0f%% used", *r.CPUPercent)
		}
		capacity.Rows = append(capacity.Rows, hud.Row{Label: "Processor", Detail: cpu})
		add := func(label string, c *domain.Capacity) {
			detail := "Unavailable"
			if c != nil && c.Total > 0 {
				const gib = 1 << 30
				detail = fmt.Sprintf("%.2f GiB used · %.2f GiB available · %.2f GiB total", float64(c.Used)/gib, float64(c.Available)/gib, float64(c.Total)/gib)
			}
			capacity.Rows = append(capacity.Rows, hud.Row{Label: label, Detail: detail})
		}
		add("RAM", r.RAM)
		add("Swap", r.Swap)
		if len(r.GPUs) == 0 {
			add("VRAM", nil)
		}
		for _, g := range r.GPUs {
			add(g.Name+" VRAM", &g)
		}
		if len(r.Disks) == 0 {
			add("Disk", nil)
		}
		for _, d := range r.Disks {
			add(d.Name, &d)
		}
	}
	details := []hud.Section{capacity}
	for _, kind := range inferenceKinds {
		s := hud.Section{Title: kind.title, Description: "Unavailable · discovery is not implemented."}
		if kind.id == "decision-generation" {
			s = decisionCard(v, now)
		}
		if kind.id == "text-generation" {
			s.Description = "Awaiting the worker’s Ollama inventory."
			if v != nil && v.Configured {
				s.Description = "Ollama configured on this device · awaiting a current health report."
			}
			if configure != "" && ollamaPortLabel(v) != "" {
				s.ActionID = "configure-ollama/" + configure
			}
			if v != nil && (v.Fresh(now) || v.LastContact > 0) {
				if v.Problem != "" {
					s.Description = v.Problem
					if v.Configured {
						s.Description = "Ollama configured · last health check failed. " + v.Problem
					}
				} else if v.Version != "" {
					s.Description = "Ollama " + v.Version + " · configured"
					if !v.ReportedText() {
						s.Description += " · no text-generation models reported"
					}
					for _, model := range v.Models {
						if !model.Text || model.Decision {
							continue
						}
						status := "Installed"
						if model.Loaded {
							status = "Loaded"
						}
						if model.Text {
							status += " · text generation"
						}
						s.Rows = append(s.Rows, hud.Row{Label: model.Name, Detail: status + fmt.Sprintf(" · %.2f GiB", float64(model.Size)/(1<<30))})
					}
				}
			}
		}
		details = append(details, s)
	}
	return details
}
func (g *Game) inventorySections(sections []hud.Section) []hud.Section {
	type source struct {
		name, configure string
		v               *domain.WorkerInventory
	}
	devices := map[string]source{}
	local := g.serviceProjection.LocalDevice
	localConfig := ""
	if g.serviceProjection.LocalInventory.Observed > 0 {
		localConfig = "local"
	}
	devices["gui-"+local.ID] = source{local.DisplayName(""), localConfig, &g.serviceProjection.LocalInventory}
	for _, d := range g.serviceProjection.Devices {
		config := ""
		if d.Admin {
			config = d.Fingerprint
		}
		devices["worker-"+d.Fingerprint] = source{d.DisplayName(), config, d.Inventory}
		if d.Paused {
			devices["worker-"+d.Fingerprint] = source{d.DisplayName() + " · Paused", "", nil}
		}
	}
	var textRows, decisionRows []hud.Row
	for i := range sections {
		s := &sections[i]
		d, ok := devices[s.ActionID]
		if ok || len(s.ActionID) > 4 && s.ActionID[:4] == "gui-" {
			s.DetailSections = inventoryDetail(d.v, d.configure)
			if local.ID != "" && s.ActionID == "gui-"+local.ID {
				services := hud.Section{Title: "Local services", Description: g.serviceProjection.State}
				for _, svc := range g.serviceProjection.Services {
					services.Rows = append(services.Rows, hud.Row{Label: svc.Name, Detail: fmt.Sprintf("%s · %s · revision %d", svc.Driver, svc.Health, svc.Revision)})
				}
				s.DetailSections = append(s.DetailSections, services)
			}
			if d.v != nil && d.v.HasDecision(time.Now()) {
				decisionRows = append(decisionRows, hud.Row{Label: d.name, Detail: "Ollama " + d.v.Version})
				s.CapabilityIcon = "2705"
			}
			contact := ""
			if d.v != nil && d.v.Retrying {
				contact = workerRetryMessage(d.name, d.v, time.Now())
				s.Description = contact
				s.DetailSections[1].Description += " · " + contact
			}
			if d.v != nil && (d.v.HasText(time.Now()) || d.v.LastContact > 0 && d.v.ReportedText()) {
				if s.CapabilityIcon == "" {
					s.CapabilityIcon = inferenceKinds[0].icon
				}
				status := "Ollama " + d.v.Version
				if contact != "" {
					status += " · " + contact
				}
				textRows = append(textRows, hud.Row{Label: d.name, Detail: status})
			}
		}
	}
	for i := range sections {
		s := &sections[i]
		for _, k := range inferenceKinds {
			if k.id != s.ActionID {
				continue
			}
			s.CenterIcon = k.icon
			s.Rows = nil
			s.Description = "Unavailable · discovery is not implemented."
			if k.id == "decision-generation" {
				s.Description = "Local Ollama models for choices, probabilities and scores."
				s.Rows = decisionRows
			}
			if k.id == "text-generation" {
				s.Description = "No device currently advertises text generation."
				if len(textRows) > 0 {
					s.Description = "Devices advertising text generation."
					s.Rows = textRows
					s.DetailSections = textBenchmarkCards(g.serviceProjection)
				}
			}
		}
	}
	return sections
}
func (g *Game) addInventoryControl(c *widget.Container, action string) {
	worker, ok := strings.CutPrefix(action, "configure-ollama/")
	if ok {
		opt := g.ollamaOption(worker)
		if opt.Label == "" {
			return
		}
		g.projectButton(c, opt.Label, func() {
			g.clusterOpen(opt.Route)
		})
	}
}
func (g *Game) applyInventoryFocus() {
	f := g.clusterTop()
	if f == nil || !f.focusInput || f.input == nil || g.nav.owner != hud.TabCluster || g.actions.mode != "" {
		return
	}
	targets := g.bodyTargets()
	for i, target := range targets {
		if target.w == f.input {
			g.focusBody(targets, i)
			f.focusInput = false
			return
		}
	}
}

// The scroll pane owns each card so its background and gutters span the same width.
func (g *Game) addInventoryCards(pane *widget.Container, sections []hud.Section) {
	for _, s := range sections {
		card := g.detailCard()
		card.AddChild(widget.NewText(widget.TextOpts.Text(s.Title, g.pageTitleFace, g.theme.ButtonTheme.TextColor.Idle)))
		if s.Description != "" {
			card.AddChild(g.detailText(s.Description))
		}
		if s.ContentKind == "cluster-devices" && g.detailPanePreferredWidth() < 680 {
			for _, cells := range s.Cells {
				card.AddChild(widget.NewText(widget.TextOpts.Text(cells[0], g.formLabelFace, g.theme.ButtonTheme.TextColor.Idle), widget.TextOpts.MaxWidth(g.detailTextMaxWidth())))
				card.AddChild(g.detailText(strings.Join(cells[1:], "\n")))
			}
		} else if len(s.Columns) > 0 {
			card.AddChild(g.benchmarkTable(s))
		}
		if s.ContentKind == "cluster-hardware" {
			card.AddChild(g.hardwareGrid(s.Rows))
			pane.AddChild(card)
			continue
		}
		g.addInventoryControl(card, s.ActionID)
		for _, row := range s.Rows {
			label := wrapSelectorLabel(row.Label, *g.formLabelFace, int(g.detailTextMaxWidth()))
			card.AddChild(widget.NewText(widget.TextOpts.Text(label, g.formLabelFace, g.theme.ButtonTheme.TextColor.Idle)))
			card.AddChild(widget.NewText(widget.TextOpts.Text(row.Detail, g.theme.ButtonTheme.TextFace, mutedTextColor), widget.TextOpts.MaxWidth(g.detailTextMaxWidth())))
		}
		pane.AddChild(card)
	}
}
func workerRetryMessage(host string, v *domain.WorkerInventory, now time.Time) string {
	if host == "" {
		host = "worker"
	}
	if v == nil || v.LastContact == 0 {
		return "Waiting for contact with " + host + ". Retrying automatically."
	}
	elapsed := max(time.Duration(0), now.Sub(time.Unix(v.LastContact, 0))).Truncate(time.Second)
	return fmt.Sprintf("Last heard from %s %s ago. Retrying automatically.", host, elapsed)
}

// Retry only the active page read. Submission callbacks remain explicit user actions.
func (g *Game) tickWorkerPresence(now time.Time) {
	if now.Before(g.cluster.statusTick) {
		return
	}
	g.cluster.statusTick = now.Add(5 * time.Second)
	if g.shell.Snapshot().ActiveTab().ID() != hud.TabCluster {
		return
	}
	f := g.clusterTop()
	if f != nil && !f.retryAt.IsZero() && !now.Before(f.retryAt) && g.cluster.pending == nil {
		g.clusterLoad()
	}

	if f != nil && !f.retryAt.IsZero() {
		g.layoutDirty = true
		return
	}
	for _, d := range g.serviceProjection.Devices {
		if d.Inventory != nil && d.Inventory.Retrying {
			g.layoutDirty = true
			return
		}
	}
}
func (g *Game) clusterRetryMessage(worker string) string {
	for _, d := range g.serviceProjection.Devices {
		if d.Fingerprint == worker {
			return workerRetryMessage(d.DisplayName(), d.Inventory, time.Now())
		}
	}
	return workerRetryMessage("worker", nil, time.Now())
}
func (g *Game) participationLink(action string) domain.ClusterOption {
	for _, w := range g.serviceProjection.Devices {
		if action == "worker-"+w.Fingerprint && w.Admin {
			label := "Pause device"
			if w.Paused {
				label = "Resume device"
			}
			if w.Joining {
				label = "Cancel resume · Pending"
			} else if w.ParticipationPending {
				label += " · Pending sync"
			}
			desired := "paused"
			if w.Paused && !w.Joining {
				desired = "joining"
			}
			return domain.ClusterOption{Label: label, Route: domain.ClusterRoute{Page: "device-participation", Worker: w.Fingerprint, Target: desired}}
		}
	}
	return domain.ClusterOption{}
}
func (g *Game) applyParticipation(opt domain.ClusterOption) {
	source, ok := g.runtimeInfo.Queries.(clusterSource)
	if !ok || g.cluster.pending != nil {
		return
	}
	target := "worker-" + opt.Route.Worker
	top := g.clusterTop()
	if top == nil || top.route.Page != "device-detail" || top.route.Target != target {
		g.clusterPush(clusterFrame{route: domain.ClusterRoute{Page: "device-detail", Target: target}})
	}
	g.clusterRequest(func(ctx context.Context) clusterResponse {
		page, err := source.ClusterPage(ctx, opt.Route)
		if err != nil {
			return clusterResponse{err: err}
		}
		if len(page.Options) == 0 {
			return clusterResponse{edited: true}
		}
		if page.Options[0].Run == nil {
			return clusterResponse{err: errors.New("device control unavailable")}
		}
		return clusterResponse{edited: true, err: page.Options[0].Run(ctx, "")}
	})
}
func (g *Game) workerPage(action, page string, admin bool) func() {
	for _, d := range g.serviceProjection.Devices {
		if action == "worker-"+d.Fingerprint && (page == "worker-settings" || d.ReplicaRevision > 0) && (admin && d.Admin || !admin && d.PoolCount > 0) {
			return func() {
				g.clusterOpen(domain.ClusterRoute{Worker: d.Fingerprint, Page: page})
			}
		}
	}
	return nil
}
func (g *Game) deviceParticipationControl(parent *widget.Container, opt domain.ClusterOption) {
	for _, w := range g.serviceProjection.Devices {
		if w.Fingerprint != opt.Route.Worker {
			continue
		}
		icon, status := "25b6", "Serving requests."
		switch {
		case w.Joining:
			icon, status = "23f8", "Not serving requests. Waiting for replica catch-up."
		case w.Paused:
			icon, status = "23f8", "Not serving requests."
		case w.Inference != nil && w.Inference.OfflineSince > 0:
			status = "Enabled. Waiting for the worker to reconnect."
		}
		if w.ParticipationPending && !w.Joining {
			status += " Synchronizing with active workers."
		}
		row := controlRow(parent)
		row.AddChild(g.hudIcon(icon, func() {
			g.applyParticipation(opt)
		}), g.detailText(status))
		return
	}
}
