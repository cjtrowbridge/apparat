//go:build gui

// Displays last-five completion reports in the cluster overview and text-generation detail.
// Rates come from the reporting executor. Missing measurements remain visible as dashes.
package gui

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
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
func workerPerformanceCard(devices []domain.ClusterDevice, now time.Time) hud.Section {
	card := hud.Section{Title: "Worker performance", Description: "Rates use up to five recent successful calls with over 100 uncached prefill tokens and over 100 generated tokens each.", Columns: []string{"GPU", "Hostname", "Prefill TPS", "Eval TPS", "Samples", "Last qualifying call"}}
	for _, d := range devices {
		var b domain.WorkerBenchmark
		if d.Inference != nil && len(d.Inference.Benchmarks) > 0 {
			b = d.Inference.Benchmarks[0]
		}
		since := "—"
		if b.CompletedMS > 0 {
			since = max(time.Duration(0), now.Sub(time.UnixMilli(b.CompletedMS))).Truncate(time.Second).String() + " ago"
		}
		card.Cells = append(card.Cells, []string{gpuNames(d.Inventory), d.DisplayName(), benchmarkRate(b.Prefill), benchmarkRate(b.Eval), fmt.Sprint(b.Tasks), since})
	}
	slices.SortStableFunc(card.Cells, func(a, b []string) int {
		return strings.Compare(a[1], b[1])
	})
	return card
}

func textBenchmarkCards(p ServiceProjection) []hud.Section {
	var cards []hud.Section
	add := func(host string, v *domain.WorkerInventory, status *domain.InferenceStatus) {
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
		c := hud.Section{Title: host, Description: fmt.Sprintf("%d CPU threads · RAM %s · VRAM %s · GPU %s", h.Threads, size(h.RAM), size(h.VRAM), gpuNames(v)), Columns: []string{"Model", "Tasks", "Prefill TPS", "Eval TPS"}}
		if status != nil {
			for _, b := range status.Benchmarks {
				model := b.Model
				if model == "" {
					model = "Last five"
				}
				c.Cells = append(c.Cells, []string{model, fmt.Sprint(b.Tasks), benchmarkRate(b.Prefill), benchmarkRate(b.Eval)})
			}
		}
		if len(c.Cells) == 0 {
			c.Cells = [][]string{{"Awaiting samples", "—", "—", "—"}}
		}
		cards = append(cards, c)
	}
	for _, d := range p.Devices {
		add(d.DisplayName(), d.Inventory, d.Inference)
	}
	if !slices.ContainsFunc(p.Devices, func(d domain.ClusterDevice) bool {
		return d.Fingerprint == p.LocalDevice.ID || d.DisplayName() == p.LocalDevice.DisplayName("")
	}) {
		add(p.LocalDevice.DisplayName(""), &p.LocalInventory, nil)
	}
	slices.SortStableFunc(cards, func(a, b hud.Section) int {
		return strings.Compare(a.Title, b.Title)
	})
	return cards
}
func (g *Game) benchmarkTable(s hud.Section) *widget.Container {
	width := max(20, (g.detailPanePreferredWidth()-60)/len(s.Columns)-8)
	cells := func(values []string, heading bool) tableRow {
		var row tableRow
		face := g.theme.ButtonTheme.TextFace
		if heading {
			face = g.formLabelFace
		}
		for _, v := range values {
			value := wrapSelectorLabel(v, *face, width)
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
