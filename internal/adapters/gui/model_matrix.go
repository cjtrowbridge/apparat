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

func (g *Game) matrixButton(c *widget.Container, kind string) {
	for _, k := range inferenceKinds {
		if k.id == kind {
			g.projectButton(c, "Models by Host", func() {
				g.clusterOpen(domain.ClusterRoute{Page: "models-by-host", Pool: kind})
			})
		}
	}
}
func matrixTags(devices []domain.ClusterDevice, kind string) []string {
	tags := []string{}
	for _, entry := range domain.ModelCatalog() {
		if entry.Kind == kind {
			tags = append(tags, entry.Tag)
		}
	}
	for _, d := range devices {
		if d.Inventory == nil {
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
		label = "Installed"
		if !m.Loaded {
			label = "Unloaded"
		}
		verified := status.Phase == "Ready" && m.Digest != "" && status.Digest == m.Digest && status.Version == v.Version && status.Port == v.Port && (m.Decision || m.MaxContextTokens > 0 && m.ConfiguredContext == m.MaxContextTokens)
		if verified {
			label = "✓ Ready"
		}
		label += " · " + m.Digest[:min(10, len(m.Digest))]
		action = ""
		if d.Admin && d.Inference.Installer && ref.Digest != "" && !verified {
			action = "Verify"
		}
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
		label += " · " + status.Phase
	}
	return label, action, ref
}

func (g *Game) matrixChoice(d domain.ClusterDevice, tag, kind string) (string, domain.ClusterOption) {
	label, action, ref := modelCell(d, tag, kind)
	src, ok := g.runtimeInfo.Queries.(setupSource)
	if action == "" || !ok {
		return label, domain.ClusterOption{}
	}
	q := domain.InferenceCommand{Operation: "check-model", Pool: kind, Model: ref}
	detail := tag + " on " + hostHeading(d) + ". Verification uses one worker slot and may load the model into memory. Pool access is separate."
	switch action {
	case "Download":
		q.Operation = "install-model"
		detail += fmt.Sprintf(" Downloads from Ollama. Allow at least %d GiB free. Text models use full native context and may exceed available memory.", domain.ApprovedModel(tag, kind))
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
	if g.shell.Snapshot().ActiveTab().ID() != hud.TabCluster {
		return
	}
	for _, k := range inferenceKinds {
		add("matrix", "cluster", k.id, k.title+" models by host", "Cluster / "+k.title+" / Models by Host", func() {
			g.clusterOpen(domain.ClusterRoute{Page: "models-by-host", Pool: k.id})
		})
	}
	f := g.clusterTop()
	if f == nil || f.route.Page != "models-by-host" {
		return
	}
	r := f.route
	for _, name := range matrixTags(g.serviceProjection.Devices, r.Pool) {
		path := "Cluster / " + r.Pool + " / Models by Host / " + name
		if r.Target == "" {
			add("model-hosts", r.Pool, name, name, path, func() {
				child := r
				child.Target = name
				g.clusterOpen(child)
			})
		} else if r.Target != name {
			continue
		}
		for _, d := range g.serviceProjection.Devices {
			_, opt := g.matrixChoice(d, name, r.Pool)
			if opt.Run != nil {
				add("model-confirm", d.Fingerprint, r.Pool+"/"+name+"/"+opt.Label, opt.Label+" "+name, path+" / "+hostHeading(d)+" / "+opt.Label, func() {
					g.clusterSelect(opt)
				})
			}
		}
	}
}
func (g *Game) modelMatrix(c *widget.Container, r domain.ClusterRoute) {
	devices := g.serviceProjection.Devices
	tags := matrixTags(devices, r.Pool)
	c.AddChild(g.detailText("Models by Host · " + r.Pool))
	g.projectButton(c, "Refresh", g.refreshCluster)
	if len(tags) == 0 || len(devices) == 0 {
		c.AddChild(g.detailText("No compatible workers or installer available."))
		return
	}
	wide := r.Target == "" && g.detailPanePreferredWidth() >= 180*(len(devices)+1)
	width := max(88, g.detailPanePreferredWidth()-64)
	if wide {
		width = width/(len(devices)+1) - 28
	}
	text := func(s string) *widget.Text {
		return g.detailText(wrapSelectorLabel(s, *g.theme.ButtonTheme.TextFace, width))
	}
	header := tableRow{text("Model")}
	for _, d := range devices {
		header = append(header, text(hostHeading(d)))
	}
	var rows []tableRow
	for _, tag := range tags {
		if !wide && r.Target == "" {
			g.projectButton(c, wrapSelectorLabel(tag, *g.theme.ButtonTheme.TextFace, width), func() {
				child := r
				child.Target = tag
				g.clusterOpen(child)
			})
			continue
		}
		if !wide && r.Target != tag {
			continue
		}
		row := tableRow{text(tag)}
		if !wide {
			c.AddChild(text(tag))
		}
		for _, d := range devices {
			cell := planningColumn()
			if !wide {
				cell.AddChild(text(hostHeading(d)))
			}
			label, opt := g.matrixChoice(d, tag, r.Pool)
			cell.AddChild(text(label))
			if opt.Run != nil {
				g.projectButton(cell, opt.Label, func() {
					g.clusterSelect(opt)
				})
			}
			if wide {
				row = append(row, cell)
			} else {
				c.AddChild(cell)
			}
		}
		rows = append(rows, row)
	}
	if wide {
		c.AddChild(g.borderedTable(header, rows...))
	}
}
