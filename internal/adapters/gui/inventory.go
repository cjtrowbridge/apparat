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

func providerVisible(d domain.ClusterDevice) bool {
	return !d.Paused && !d.AccessDenied && !d.Incompatible
}

func canConfigureProvider(d domain.ClusterDevice) bool {
	return d.Fingerprint != "" && d.Admin && providerVisible(d)
}

func (g *Game) ollamaOption(worker string) domain.ClusterOption {
	option := func(v *domain.WorkerInventory) domain.ClusterOption {
		return domain.ClusterOption{Label: ollamaPortLabel(v), Route: domain.ClusterRoute{Page: "ollama", Worker: worker}}
	}
	if worker == "local" {
		if g.serviceProjection.LocalInventory.Observed > 0 && g.serviceProjection.LocalDevice.ID != "" {
			return option(&g.serviceProjection.LocalInventory)
		}
		return domain.ClusterOption{}
	}
	for _, d := range g.serviceProjection.Devices {
		if d.Fingerprint == worker && canConfigureProvider(d) {
			return option(d.Inventory)
		}
	}
	return domain.ClusterOption{}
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
		resourceCells(&capacity, r)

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
						if !model.SupportsText() {
							continue
						}
						modelRow(&s, model)

					}
				}
			}
		}
		details = append(details, s)
	}
	return details
}
func (g *Game) inventorySections(sections []hud.Section, names map[string]string) []hud.Section {
	type source struct {
		name, configure string
		v               *domain.WorkerInventory
	}
	devices := map[string]source{}
	local := g.serviceProjection.LocalDevice
	localConfig := ""
	if local.ID != "" && g.serviceProjection.LocalInventory.Observed > 0 {
		localConfig = "local"
	}
	devices["gui-"+local.ID] = source{names[local.ID], localConfig, &g.serviceProjection.LocalInventory}
	for _, d := range g.serviceProjection.Devices {
		config := ""
		if canConfigureProvider(d) {
			config = d.Fingerprint
		}
		devices["worker-"+d.Fingerprint] = source{names[d.Fingerprint], config, d.Inventory}
		if !providerVisible(d) {
			devices["worker-"+d.Fingerprint] = source{name: names[d.Fingerprint]}
		}
	}
	var textRows, decisionRows []hud.Row
	for i := range sections {
		s := &sections[i]
		d, ok := devices[s.ActionID]
		if ok || len(s.ActionID) > 4 && s.ActionID[:4] == "gui-" {
			id, personal := strings.CutPrefix(s.ActionID, "gui-")
			if !personal {
				id = strings.TrimPrefix(s.ActionID, "worker-")
			}
			_, s.SelectorSubtitle, _ = strings.Cut(names[id], " · ")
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
				} else if s.SelectorIcon == "" {
					s.SelectorIcon = inferenceKinds[0].icon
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
					s.DetailSections = textBenchmarkCards(g.serviceProjection, names)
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
			current := g.ollamaOption(worker)
			if current.Label == opt.Label {
				g.clusterOpen(current.Route)
			}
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
		if len(s.Columns) > 0 {
			g.tableViewport(card, s.Title, g.benchmarkTable(s), len(s.Columns))
		}
		if s.ContentKind == "cluster-hardware" {
			card.AddChild(g.hardwareGrid(s.Rows))
			pane.AddChild(card)
			continue
		}
		g.addInventoryControl(card, s.ActionID)
		if len(s.Columns) > 0 {
			pane.AddChild(card)
			continue
		}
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
type participationControl struct {
	Label   string
	Route   domain.ClusterRoute
	address string
}

func (g *Game) participationLink(action string) participationControl {
	for _, w := range g.serviceProjection.Devices {
		if action == "worker-"+w.Fingerprint && w.Admin && !w.AccessDenied {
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
			operation := desired
			if w.Joining {
				operation = "cancel-resume"
			}
			return participationControl{address: action + "/" + w.Cluster + "/" + operation, Label: label, Route: domain.ClusterRoute{Page: "device-participation", Worker: w.Fingerprint, Target: desired}}
		}
	}
	return participationControl{}
}
func (g *Game) applyParticipation(opt participationControl) {
	current := g.participationLink("worker-" + opt.Route.Worker)
	if current.address == "" || current.address != opt.address {
		return
	}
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
func (g *Game) deviceParticipationControl(parent *widget.Container, opt participationControl) {
	for _, w := range g.serviceProjection.Devices {
		if w.Fingerprint != opt.Route.Worker {
			continue
		}
		icon, status := "25b6", "Serving requests."
		switch {
		case w.Joining:
			icon, status = "23f8", "Not serving requests. Waiting for replica catch-up."
		case w.Paused && w.ParticipationPending:
			icon, status = "23f8", "Pause requested. Waiting for confirmation."
		case w.Paused:
			icon, status = "23f8", "Not serving requests."
		case w.Inference != nil && w.Inference.OfflineSince > 0:
			status = "Enabled. Waiting for the worker to reconnect."
		}
		if w.ParticipationPending && !w.Joining && !w.Paused {
			status += " Synchronizing with active workers."
		}
		row := controlRow(parent)
		row.AddChild(g.hudIcon(icon, func() {
			g.applyParticipation(opt)
		}), g.detailText(status))
		return
	}
}
