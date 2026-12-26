//go:build gui

// Builds the inference host matrix from current authenticated reports.
// Peer copies and cancellations run inline. Registry downloads require confirmation.
package gui

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

type setupSource interface {
	ModelOperation(context.Context, string, domain.InferenceCommand) error
}

func currentModelReport(d domain.ClusterDevice, now time.Time) bool {
	v := d.Inventory
	return providerVisible(d) && v != nil && v.Version != "" && v.Problem == "" && !v.Retrying && v.Fresh(now)
}

func matrixTags(devices []domain.ClusterDevice, kind string) []string {
	tags := domain.RecommendedModels(kind)
	recommended := len(tags)
	for _, d := range devices {
		if !currentModelReport(d, time.Now()) {
			continue
		}
		for _, m := range d.Inventory.Models {
			if kind == "decision-generation" && m.Decision || kind == "text-generation" && m.SupportsText() {
				name := domain.CatalogTag(m.Name)
				if !slices.Contains(tags[:recommended], name) {
					tags = append(tags, name)
				}
			}
		}
	}
	slices.Sort(tags[recommended:])
	return slices.Compact(tags)
}
func modelCell(d domain.ClusterDevice, tag, kind string) (string, string, domain.ModelRef) {
	label, action, ref, _ := observedModelCell(d, tag, kind)
	return label, action, ref
}

// Return an attempt only when its phase is eligible for this inventory row.
func observedModelCell(d domain.ClusterDevice, tag, kind string) (string, string, domain.ModelRef, domain.ModelSetup) {
	ref := domain.ModelRef{Provider: "ollama", Name: tag, Worker: d.Fingerprint}
	v := d.Inventory
	if d.Paused {
		return "Paused", "", ref, domain.ModelSetup{}
	}
	if !providerVisible(d) {
		return "Unavailable", "", ref, domain.ModelSetup{}
	}
	if d.Joining || d.ParticipationPending || v == nil || v.Retrying || !v.Fresh(time.Now()) || v.Problem != "" || v.Version == "" || d.Inference == nil || d.Inference.OfflineSince != 0 {
		if d.Inference != nil && d.Inference.Setups[tag].LastSeenTransfer() {
			return "Last seen · " + transferLabel(d.Inference.Setups[tag]), "", ref, d.Inference.Setups[tag]
		}
		return "Unknown", "", ref, domain.ModelSetup{}
	}
	status := d.Inference.Setups[tag]
	action := ""
	label := "Missing"
	switch {
	case !d.Admin:
		label = "Admin required"
	case domain.ApprovedModel(tag, kind) == 0:
		label = "Local only"
	case !d.Inference.CanInstall(tag, kind):
		label = "Update worker"
	default:
		action = "Download"
	}
	for _, m := range v.Models {
		if domain.CatalogTag(m.Name) != tag {
			continue
		}
		if m.Decision != (kind == "decision-generation") || !m.Decision && !m.Text {
			return "Incompatible", "", ref, domain.ModelSetup{}
		}
		ref.Digest = m.Digest
		label = "✓ Ready"
		if m.Digest == "" || status.Phase == "Ready" && status.Digest != m.Digest || m.Decision && !m.Loaded && status.Phase == "" {
			label = "Installed"
		}
		if m.MaxContextTokens > 0 && m.ConfiguredContext != m.MaxContextTokens {
			label = "Context limited"
		}
		action = ""

	}
	if ref.Digest != "" && status.Digest != "" && ref.Digest != status.Digest {
		return label, action, ref, domain.ModelSetup{}
	}
	if status.Active() {
		action = ""
		if d.Admin && status.ID != "" {
			action = "Cancel setup"
		}
		return transferLabel(status), action, ref, status
	}
	if d.Admin && d.Inference.RepairTextCopy && d.Inference.CanInstall(tag, kind) && status.RetryTextCopy(ref, kind) {
		action = "Download"
	}
	if status.Phase == "Ready" && ref.Digest == "" && status.Revision > time.Now().Add(-15*time.Second).UnixMilli() {
		return "Refreshing inventory", "", ref, domain.ModelSetup{}
	}
	if status.Phase != "" && status.Phase != "Ready" {
		return status.Phase, action, ref, status
	}
	return label, action, ref, domain.ModelSetup{}
}

func transferLabel(state domain.ModelSetup) string {
	if state.Total <= 0 || state.Completed < 0 || state.Completed > state.Total {
		return state.Phase
	}
	return fmt.Sprintf("%s %d%%", state.Phase, int(100*float64(state.Completed)/float64(state.Total)))
}

func (g *Game) modelSource(d domain.ClusterDevice, tag string) (domain.ClusterDevice, int64) {
	var pending, installed domain.ClusterDevice
	required := d.Inference.Setups[tag]
	for _, peer := range g.serviceProjection.Devices {
		if required.Digest != "" && required.Source != "" && required.Source != peer.Fingerprint {
			continue
		}
		if peer.Cluster != d.Cluster || peer.Fingerprint == "" || peer.Fingerprint == d.Fingerprint || !providerVisible(peer) || peer.Joining || peer.ParticipationPending || peer.Inventory == nil || peer.Inventory.Retrying || !peer.Inventory.Fresh(time.Now()) || peer.Inference == nil || peer.Inference.OfflineSince != 0 {
			continue
		}
		if slices.Contains(peer.Inference.CheckingPackages, tag) {
			pending = peer
		}
		for _, m := range peer.Inventory.Models {
			if domain.CatalogTag(m.Name) == tag {
				installed = peer
			}
		}
		size := peer.Inference.Offers[tag]
		if size > 0 {
			return peer, size
		}
	}
	if pending.Fingerprint == "" && installed.Fingerprint != "" {
		return installed, -1
	}
	return pending, 0
}

func (g *Game) matrixChoice(d domain.ClusterDevice, tag, kind string) (string, domain.ClusterOption) {
	return g.namedMatrixChoice(d, tag, kind, g.serviceProjection.deviceNames())
}

func (g *Game) namedMatrixChoice(d domain.ClusterDevice, tag, kind string, names map[string]string) (string, domain.ClusterOption) {
	label, action, ref := modelCell(d, tag, kind)
	return g.matrixAction(d, tag, kind, names, label, action, ref)
}

func (g *Game) matrixAction(d domain.ClusterDevice, tag, kind string, names map[string]string, label, action string, ref domain.ModelRef) (string, domain.ClusterOption) {
	if action == "" {
		return label, domain.ClusterOption{}
	}
	notice, pending := g.modelActionState(d, tag, action)
	if pending {
		return notice, domain.ClusterOption{}
	}
	if action == "Download" {
		for other, state := range d.Inference.Setups {
			if other != tag && state.Active() {
				return "Busy · " + other, domain.ClusterOption{}
			}
		}
	}
	if notice != "" {
		label = notice
	}
	src, ok := g.runtimeInfo.Queries.(setupSource)
	if !ok {
		return label, domain.ClusterOption{}
	}
	q := domain.InferenceCommand{Operation: "install-model", Pool: kind, Model: ref}
	detail := tag + " on " + hostHeading(d, names) + ". Setup uses one worker slot and may load the model into memory. Pool access is separate."
	switch action {
	case "Download":
		q.Operation = "install-model"
		source := "the Ollama library"
		if tag == domain.Clef2Tag {
			source = "Hugging Face via Ollama (Clef-2-Q4_K_M.gguf)"
		}
		disk := domain.ApprovedModel(tag, kind)
		peer, size := g.modelSource(d, tag)
		if size > 0 {
			if !d.Inference.PeerInstall {
				return "Update worker", domain.ClusterOption{}
			}
			q.Registry = peer.Inference.VersionedCopies && d.Inference.VersionedCopies
			q.Variant = peer.Inference.OfferVersions[tag]
			if ref.Digest != "" && q.Variant != "" && q.Variant != d.Inference.Setups[tag].Manifest {
				return label, domain.ClusterOption{}
			}
			if q.Variant != "" && !d.Inference.VersionedCopies {
				return "Update worker", domain.ClusterOption{}
			}
			action = "Copy"
			q.Source = peer.Fingerprint
			if label == "Missing" {
				label = "From " + names[peer.Fingerprint]
			}
			if q.Variant != "" {
				detail += " Revision " + q.Variant + "."
			}
			disk += uint64(size>>30) + 1
			detail += fmt.Sprintf(" Copy %.2f GiB over the LAN from %s. Verify every component before local import. No internet fallback.", float64(size)/(1<<30), hostHeading(peer, names))
		} else {
			if size < 0 {
				return "Source unavailable · " + names[peer.Fingerprint], domain.ClusterOption{}
			}
			if peer.Fingerprint != "" {
				return "Checking source · " + names[peer.Fingerprint], domain.ClusterOption{}
			}
			if notice != "" || d.Inference.Setups[tag].Source != "" {
				return label + " · No source", domain.ClusterOption{}
			}
			detail += fmt.Sprintf(" Download from %s over the internet.", source)
		}
		detail += fmt.Sprintf(" Allow at least %d GiB free. Full native context may exceed memory.", disk)
	case "Cancel setup":
		q.Operation = "cancel-model"
		q.ID = d.Inference.Setups[tag].ID
		detail = tag + " on " + hostHeading(d, names) + ". Partial files may remain for a verified retry."
	}
	// Capture the identity at render time. The device may share its mutable
	// inference snapshot with the next refresh.
	revision := domain.InferenceDigest([]any{d.Cluster, d.Inference.Setups[tag].ID, q})
	if q.Operation == "install-model" {
		q.ID = q.SetupOrderID(d.Cluster, d.Inference.Setups[tag].ID)
	}
	route := domain.ClusterRoute{Worker: d.Fingerprint, Target: tag, Pool: kind}
	return label, domain.ClusterOption{ModelRevision: revision, Route: route, Label: action, Confirm: detail, Run: func(ctx context.Context, _ string) error {
		return src.ModelOperation(ctx, d.Fingerprint, q)
	}}
}
func hostHeading(d domain.ClusterDevice, names map[string]string) string {
	name := names[d.Fingerprint]
	if name != "" && name != d.DisplayName() {
		return name
	}
	return d.DisplayName() + " · " + d.Fingerprint[:min(8, len(d.Fingerprint))]
}
func (g *Game) matrixActions(add registerAction) {
	tab := g.shell.Snapshot().ActiveTab()
	if tab.ID() != hud.TabCluster || g.clusterTop() != nil {
		return
	}
	tab = g.presentedTab(tab)
	for i, s := range tab.Sections {
		for _, k := range inferenceKinds {
			if s.ActionID != k.id {
				continue
			}
			path := "Cluster / " + k.title + " / Models by Host"
			add("matrix", "cluster", k.id, k.title+" models by host", path, func() {
				g.selectSection(hud.TabCluster, i)
			})
			if g.selectedSectionIndex(tab) != i {
				continue
			}
			names := g.serviceProjection.deviceNames()
			devices := domain.ActiveWorkers(g.serviceProjection.Devices)
			for _, name := range matrixTags(devices, k.id) {
				for _, d := range devices {
					_, opt := g.namedMatrixChoice(d, name, k.id, names)
					if opt.Run != nil {
						operation := "model-confirm"
						switch opt.Label {
						case "Copy":
							operation = "model-copy"
						case "Cancel setup":
							operation = "model-cancel"
						}
						add(operation, d.Fingerprint, k.id+"/"+name+"/"+opt.Label+"/"+opt.ModelRevision, opt.Label+" "+name, path+" / "+name+" / "+hostHeading(d, names)+" / "+opt.Label, func() {
							g.activateModel(d, name, k.id, opt)
						})
					}
				}
			}
		}
	}
}

func (g *Game) modelMatrix(c *widget.Container, r domain.ClusterRoute) {
	names := g.serviceProjection.deviceNames()
	devices := domain.ActiveWorkers(g.serviceProjection.Devices)
	tags := matrixTags(devices, r.Pool)
	recommended := domain.RecommendedModels(r.Pool)
	for _, kind := range inferenceKinds {
		if kind.id == r.Pool {
			c.AddChild(g.hudText(kind.title))
		}
	}
	g.projectButton(c, "Refresh", g.refreshCluster)
	text := func(s string) *widget.Text {
		return g.detailText(wrapSelectorLabel(s, *g.theme.ButtonTheme.TextFace, 142))
	}
	for phase, title := range []string{"Models by Host", "Prefill TPS", "Eval TPS"} {
		card := g.detailCard()
		card.AddChild(widget.NewText(widget.TextOpts.Text(title, g.pageTitleFace, g.theme.ButtonTheme.TextColor.Idle)))
		header := tableRow{text("Model")}
		for _, d := range devices {
			header = append(header, text(names[d.Fingerprint]))
		}
		var rows []tableRow
		for _, tag := range tags {
			name := tag
			if slices.Contains(recommended, tag) {
				name = "Recommended · " + tag
			}
			row := tableRow{text(name)}
			for _, d := range devices {
				if phase != 0 {
					row = append(row, text(matrixRate(d, tag, r.Pool, phase)))
					continue
				}
				cell := g.setupCell(d, tag, r.Pool, names, text)
				row = append(row, cell)
			}
			rows = append(rows, row)
		}
		if len(tags) == 0 {
			card.AddChild(g.detailText("No supported models reported."))
		} else if len(devices) == 0 {
			card.AddChild(g.detailText("No active workers available for setup."))
		} else if phase > 0 {
			card.AddChild(g.detailText("—  No qualifying token measurements"))
		}
		g.tableViewport(card, r.Pool+title, g.borderedTable(header, rows...), len(header))
		c.AddChild(card)
	}
}

func matrixRate(d domain.ClusterDevice, tag, kind string, phase int) string {
	if currentModelReport(d, time.Now()) && d.Inference != nil {
		for _, m := range d.Inventory.Models {
			if domain.CatalogTag(m.Name) != tag || m.Decision != (kind == "decision-generation") {
				continue
			}
			for _, b := range d.Inference.Benchmarks {
				if domain.CatalogTag(b.Model) == tag {
					if phase == 1 {
						return benchmarkRate(b.Prefill)
					}
					return benchmarkRate(b.Eval)
				}
			}
		}
	}
	return "—"
}

func (g *Game) setupCell(d domain.ClusterDevice, tag, kind string, names map[string]string, text func(string) *widget.Text) *widget.Container {
	base, action, ref, state := observedModelCell(d, tag, kind)
	label, opt := g.matrixAction(d, tag, kind, names, base, action, ref)
	cell := planningColumn()
	if opt.Run != nil {
		g.projectButton(cell, opt.Label, func() {
			g.activateModel(d, tag, kind, opt)
		})
	}
	if label != "Missing" {
		cell.AddChild(text(label))
	}

	if state.ID != "" {
		if label != base && label != base+" · No source" {
			cell.AddChild(text(base))
		}
		detail := g.attemptDetails(d, state, names)
		if detail != "" {
			cell.AddChild(text(detail))
		}
	}
	return cell
}
