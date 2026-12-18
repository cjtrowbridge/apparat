//go:build gui

// Builds the inference host matrix from current authenticated reports.
// All operations enter a confirmation page before sending a worker command.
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

func matrixTags(devices []domain.ClusterDevice, kind string) []string {
	tags := []string{}
	for _, entry := range domain.ModelCatalog() {
		if entry.Kind == kind {
			tags = append(tags, entry.Tag)
		}
	}
	for _, d := range devices {
		if d.Paused || d.Inventory == nil || d.Inventory.Retrying || !d.Inventory.Fresh(time.Now()) {
			continue
		}
		for _, m := range d.Inventory.Models {
			if kind == "decision-generation" && m.Decision || kind == "text-generation" && m.Text && !m.Decision {
				tags = append(tags, m.Name)
			}
		}
	}
	slices.Sort(tags)
	return slices.Compact(tags)
}
func modelCell(d domain.ClusterDevice, tag, kind string) (string, string, domain.ModelRef) {
	ref := domain.ModelRef{Provider: "ollama", Name: tag, Worker: d.Fingerprint}
	v := d.Inventory
	if d.Paused {
		return "Paused", "", ref
	}
	if d.Joining || d.ParticipationPending || v == nil || v.Retrying || !v.Fresh(time.Now()) || v.Problem != "" || v.Version == "" || d.Inference == nil || d.Inference.OfflineSince != 0 {
		return "Unknown", "", ref
	}
	status := d.Inference.Setups[tag]
	action := ""
	label := "Missing"
	if !d.Admin {
		label = "Admin required"
	} else if !d.Inference.Installer {
		label = "Update worker"
	} else if domain.ApprovedModel(tag, kind) == 0 {
		label = "Local only"
	}
	if d.Admin && d.Inference.Installer && domain.ApprovedModel(tag, kind) > 0 {
		action = "Download"
	}
	for _, m := range v.Models {
		if m.Name != tag {
			continue
		}
		if m.Decision != (kind == "decision-generation") || !m.Decision && !m.Text {
			return "Incompatible", "", ref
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
		return label, action, ref
	}
	switch status.Phase {
	case "Queued", "Downloading", "Verifying":
		action = ""
		if d.Admin {
			action = "Cancel setup"
		}
		return status.Phase, action, ref
	case "", "Ready":
	default:
		label = status.Phase
	}
	return label, action, ref
}

func (g *Game) matrixChoice(d domain.ClusterDevice, tag, kind string) (string, domain.ClusterOption) {
	label, action, ref := modelCell(d, tag, kind)
	src, ok := g.runtimeInfo.Queries.(setupSource)
	if action == "" || !ok {
		return label, domain.ClusterOption{}
	}
	q := domain.InferenceCommand{Operation: "install-model", Pool: kind, Model: ref}
	detail := tag + " on " + hostHeading(d) + ". Setup uses one worker slot and may load the model into memory. Pool access is separate."
	switch action {
	case "Download":
		q.Operation = "install-model"
		detail += fmt.Sprintf(" Downloads from Ollama. Allow at least %d GiB free. Models use full native context and may exceed available memory.", domain.ApprovedModel(tag, kind))
	case "Cancel setup":
		q.Operation = "cancel-model"
		q.ID = d.Inference.Setups[tag].ID
		detail = tag + " on " + hostHeading(d) + ". Partial data may remain in the Ollama cache."
	}
	return label, domain.ClusterOption{Label: action, Confirm: detail, Run: func(ctx context.Context, _ string) error {
		return src.ModelOperation(ctx, d.Fingerprint, q)
	}}
}
func hostHeading(d domain.ClusterDevice) string {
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
			for _, name := range matrixTags(g.serviceProjection.Devices, k.id) {
				for _, d := range g.serviceProjection.Devices {
					_, opt := g.matrixChoice(d, name, k.id)
					if opt.Run != nil {
						add("model-confirm", d.Fingerprint, k.id+"/"+name+"/"+opt.Label, opt.Label+" "+name, path+" / "+name+" / "+hostHeading(d)+" / "+opt.Label, func() {
							g.clusterSelect(opt)
						})
					}
				}
			}
		}
	}
}

func (g *Game) modelMatrix(c *widget.Container, r domain.ClusterRoute) {
	devices := domain.ActiveWorkers(g.serviceProjection.Devices)
	tags := matrixTags(devices, r.Pool)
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
			header = append(header, text(d.DisplayName()))
		}
		var rows []tableRow
		for _, tag := range tags {
			row := tableRow{text(tag)}
			for _, d := range devices {
				if phase != 0 {
					row = append(row, text(matrixRate(d, tag, r.Pool, phase)))
					continue
				}
				label, opt := g.matrixChoice(d, tag, r.Pool)
				cell := planningColumn()
				if opt.Run != nil {
					g.projectButton(cell, opt.Label, func() {
						g.clusterSelect(opt)
					})
				}
				if opt.Label != "Download" {
					cell.AddChild(text(label))
				}
				row = append(row, cell)
			}
			rows = append(rows, row)
		}
		if len(tags) == 0 || len(devices) == 0 {
			card.AddChild(g.detailText("No supported models or active hosts reported."))
		} else if phase > 0 {
			card.AddChild(g.detailText("—  No qualifying token measurements"))
		}
		g.tableViewport(card, r.Pool+title, g.borderedTable(header, rows...), len(header))
		c.AddChild(card)
	}
}

func matrixRate(d domain.ClusterDevice, tag, kind string, phase int) string {
	if d.Inference != nil && d.Inventory != nil {
		for _, m := range d.Inventory.Models {
			if m.Name != tag || m.Decision != (kind == "decision-generation") {
				continue
			}
			for _, b := range d.Inference.Benchmarks {
				if b.Model == tag {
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
