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
func textBenchmarkCards(p ServiceProjection, names map[string]string) []hud.Section {
	var cards []hud.Section
	add := func(host string, v *domain.WorkerInventory, status *domain.InferenceStatus, usage *domain.DeviceUsage) {
		if v == nil || !v.HasText(time.Now()) {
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
			if m.SupportsText() {
				models[m.Name] = domain.ModelSpeed{}
			}
		}
		if status != nil {
			for _, b := range status.Benchmarks {
				_, present := models[b.Model]
				if present {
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
		if providerVisible(d) {
			add(names[d.Fingerprint], d.Inventory, d.Inference, d.Usage)
		}
	}
	if !slices.ContainsFunc(p.Devices, func(d domain.ClusterDevice) bool {
		return providerVisible(d) && d.Fingerprint == p.LocalDevice.ID
	}) {
		name := names[p.LocalDevice.ID]
		if name == "" {
			name = p.LocalDevice.DisplayName("")
		}
		add(name, &p.LocalInventory, nil, nil)
	}
	slices.SortStableFunc(cards, func(a, b hud.Section) int {
		return strings.Compare(a.Title, b.Title)
	})
	return cards
}
func (g *Game) benchmarkTable(s hud.Section) *widget.Container {
	width := max(124, (g.detailPanePreferredWidth()-60)/len(s.Columns)-2*windowMargin-2)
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
			modelRow(&s, m)
		}
	}
	if v.HasDecision(now) {
		s.Description = "Ollama · choices, probabilities and scores"
	} else if len(s.Rows) > 0 {
		s.Description = "Last reported · availability unknown"
	}
	return s
}

func capacityGiB(n uint64) string {
	if n == 0 {
		return "—"
	}
	return fmt.Sprintf("%.2f", float64(n)/(1<<30))
}

func resourceCells(s *hud.Section, r domain.NodeResources) {
	s.Columns = []string{"Resource", "Used GiB", "Available GiB", "Total GiB"}
	s.Description += fmt.Sprintf(" · %d logical CPUs · %s/%s", r.CPUs, r.OS, r.Arch)
	if r.CPUPercent != nil {
		s.Description += fmt.Sprintf(" · %.0f%% CPU used", *r.CPUPercent)
	}
	add := func(label string, c *domain.Capacity) {
		row := []string{label, "—", "—", "—"}
		if c != nil && c.Total > 0 {
			row = []string{label, fmt.Sprintf("%.2f", float64(c.Used)/(1<<30)), fmt.Sprintf("%.2f", float64(c.Available)/(1<<30)), capacityGiB(c.Total)}
		}
		s.Cells = append(s.Cells, row)
	}
	add("RAM", r.RAM)
	add("Swap", r.Swap)
	for _, gpu := range r.GPUs {
		add(gpu.Name+" VRAM", &gpu)
	}
	for _, disk := range r.Disks {
		add(disk.Name, &disk)
	}
}

func modelRow(s *hud.Section, m domain.InventoryModel) {
	state := "Installed"
	if m.Loaded {
		state = "Loaded"
	}
	s.Columns = []string{"Model", "Status", "Size GiB", "Default context", "Native context", "Loaded context"}
	count := func(n int) string {
		if n <= 0 {
			return "—"
		}
		return fmt.Sprint(n)
	}
	loaded := "—"
	if m.Loaded {
		loaded = count(m.ContextTokens)
	}
	s.Cells = append(s.Cells, []string{m.Name, state, capacityGiB(uint64(max(0, m.Size))), count(m.ConfiguredContext), count(m.MaxContextTokens), loaded})
	s.Rows = append(s.Rows, hud.Row{Label: m.Name, Detail: state})
}

func workerPerformanceCard(p ServiceProjection, now time.Time, names map[string]string) hud.Section {
	card := hud.Section{Title: "Worker performance", Description: "Up to five recent successful executions per model with more than 100 uncached input and 100 generated tokens.", Columns: []string{"Hostname", "GPU", "Model", "Prefill TPS", "Eval TPS", "Samples", "Last qualifying call"}}
	for _, d := range domain.ActiveWorkers(p.Devices) {
		if !providerVisible(d) {
			continue
		}
		before := len(card.Cells)
		if currentModelReport(d, now) && d.Inference != nil {
			for _, b := range d.Inference.Benchmarks {
				if !slices.ContainsFunc(d.Inventory.Models, func(m domain.InventoryModel) bool {
					return m.Name == b.Model
				}) {
					continue
				}
				since := "—"
				if b.CompletedMS > 0 {
					since = max(time.Duration(0), now.Sub(time.UnixMilli(b.CompletedMS))).Truncate(time.Second).String() + " ago"
				}
				card.Cells = append(card.Cells, []string{names[d.Fingerprint], gpuNames(d.Inventory), b.Model, benchmarkRate(b.Prefill), benchmarkRate(b.Eval), fmt.Sprint(b.Tasks), since})
			}
		}
		if before == len(card.Cells) {
			card.Cells = append(card.Cells, []string{names[d.Fingerprint], gpuNames(d.Inventory), "—", "—", "—", "—", "—"})
		}
	}
	return card
}
