//go:build gui

// Displays last-five completion reports for each model in text-generation detail.
// Rates come from the reporting executor. Missing measurements remain visible as dashes.
package gui

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"maps"
	"slices"
	"strings"
	"time"
)

func benchmarkRate(v *float64) string {
	if v == nil {
		return "—"
	}
	return fmt.Sprintf("%.1f", *v)
}
func gpuNames(v *domain.WorkerInventory) string {
	var names []string
	if v != nil {
		for _, gpu := range v.Resources.GPUs {
			if gpu.Name != "" {
				names = append(names, gpu.Name)
			}
		}
	}
	if len(names) == 0 {
		if v != nil && len(v.Resources.GPUs) > 0 {
			return fmt.Sprintf("%d GPU(s)", len(v.Resources.GPUs))
		}
		return "—"
	}
	return strings.Join(names, ", ")
}
func textBenchmarkCards(p ServiceProjection) []hud.Section {
	var cards []hud.Section
	add := func(host string, v *domain.WorkerInventory, status *domain.InferenceStatus, usage *domain.DeviceUsage) {
		if v == nil || !v.ReportedText() {
			return
		}
		h := v.Capacity()
		size := func(n uint64) string {
			if n == 0 {
				return "—"
			}
			return hardwareUnits(float64(n), 1024, []string{"B", "KiB", "MiB", "GiB", "TiB"})
		}
		tasks := "—"
		if v.Usage != nil && (usage == nil || v.Usage.Prompts > usage.Prompts) {
			usage = v.Usage
		}
		if usage != nil {
			tasks = fmt.Sprint(usage.Prompts)
		}
		c := hud.Section{Title: host, Description: fmt.Sprintf("%d CPU threads · RAM %s · VRAM %s · GPU %s\nTasks Completed: %s", h.Threads, size(h.RAM), size(h.VRAM), gpuNames(v), tasks), Columns: []string{"Model", "Prefill TPS", "Eval TPS"}}
		models := map[string]domain.ModelSpeed{}
		for _, m := range v.Models {
			if m.Text && !m.Decision {
				models[m.Name] = domain.ModelSpeed{}
			}
		}
		if status != nil {
			for _, b := range status.Benchmarks {
				if b.Model != "" {
					models[b.Model] = b.ModelSpeed
				}
			}
		}
		for _, model := range slices.Sorted(maps.Keys(models)) {
			speed := models[model]
			c.Cells = append(c.Cells, []string{model, benchmarkRate(speed.Prefill), benchmarkRate(speed.Eval)})
		}
		cards = append(cards, c)
	}
	for _, d := range p.Devices {
		add(d.DisplayName(), d.Inventory, d.Inference, d.Usage)
	}
	if !slices.ContainsFunc(p.Devices, func(d domain.ClusterDevice) bool {
		return d.Fingerprint == p.LocalDevice.ID || d.DisplayName() == p.LocalDevice.DisplayName("")
	}) {
		add(p.LocalDevice.DisplayName(""), &p.LocalInventory, nil, nil)
	}
	slices.SortStableFunc(cards, func(a, b hud.Section) int {
		return strings.Compare(a.Title, b.Title)
	})
	return cards
}
func (g *Game) benchmarkTable(s hud.Section) *widget.Container {
	width := max(20, (g.detailPanePreferredWidth()-60)/len(s.Columns)-2*windowMargin-2)
	cells := func(values []string, heading bool) tableRow {
		var row tableRow
		face := g.theme.ButtonTheme.TextFace
		if heading {
			face = g.formLabelFace
		}
		for _, v := range values {
			lines := strings.Split(v, "\n")
			for i, line := range lines {
				lines[i] = wrapSelectorLabel(line, *face, width)
			}
			value := strings.Join(lines, "\n")
			row = append(row, widget.NewText(widget.TextOpts.Text(value, face, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(float64(width))))
		}
		return row
	}
	var rows []tableRow
	for _, r := range s.Cells {
		rows = append(rows, cells(r, false))
	}
	return g.borderedTable(cells(s.Columns, true), rows...)
}

func decisionCard(v *domain.WorkerInventory, now time.Time) hud.Section {
	s := hud.Section{Title: "Decision Generation", Description: "No decision models reported."}
	if v == nil {
		return s
	}
	for _, m := range v.Models {
		if m.Decision {
			s.Rows = append(s.Rows, hud.Row{Label: m.Name, Detail: fmt.Sprintf("Installed · %.2f GiB", float64(m.Size)/(1<<30))})
		}
	}
	if v.HasDecision(now) {
		s.Description = "Ollama · choices, probabilities and scores"
	} else if len(s.Rows) > 0 {
		s.Description = "Last reported · availability unknown"
	}
	return s
}
