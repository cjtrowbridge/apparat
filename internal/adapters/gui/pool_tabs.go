//go:build gui

// Presents pool tabs and preserves their filters when opening a device or task.
// Worker rows use the same detail renderer as the Cluster Devices list.
package gui

import (
	"cmp"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"slices"
	"strings"
	"time"
)

var poolViews = []struct{ name, icon string }{{"Devices", "1f5a7"}, {"Tasks", "2611"}, {"Authorized users", "1f465"}}
var taskFilters = []string{"Completed", "Queued", "Running", "Cancelled", "All"}

func sectionPool(s hud.Section) string {
	for _, p := range domain.DefaultPools() {
		if s.ActionID == strings.ReplaceAll(strings.ToLower(p.Name), " ", "-") {
			return p.Name
		}
	}
	if strings.HasPrefix(s.ActionID, "routing-pool-") {
		return strings.TrimPrefix(s.ActionID, "routing-pool-")
	}
	return ""
}
func (g *Game) poolDeviceDetail(c *widget.Container, id string) {
	for _, tab := range g.shell.Snapshot().Tabs {
		if tab.ID() != hud.TabCluster {
			continue
		}
		for _, s := range g.presentedTab(tab).Sections {
			if s.ActionID == id {
				g.sectionDetail(c, hud.TabCluster, s)
				return
			}
		}
	}
	c.AddChild(g.detailText("Device no longer available."))
}
func controlRow(c *widget.Container) *widget.Container {
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionHorizontal), widget.RowLayoutOpts.Spacing(4))))
	c.AddChild(row)
	return row
}
func (g *Game) selectPoolView(f *clusterFrame, name string) {
	f.poolTab = name
	f.choosingFilter = false
	f.scroll = 0
	g.layoutDirty = true
}
func (g *Game) poolTabs(c *widget.Container, f *clusterFrame) {
	p := f.page.Overview
	row := controlRow(c)
	active := cmp.Or(f.poolTab, poolViews[0].name)
	for _, v := range poolViews {
		b := g.hudIcon(v.icon, func() {
			g.selectPoolView(f, v.name)
		})
		b.ToggleMode = true
		if v.name == active {
			b.SetState(widget.WidgetChecked)
		}
		row.AddChild(b)
	}
	c.AddChild(g.detailText(active))
	switch active {
	case "Devices":
		if f.route.Pool == "Chat Pool" {
			g.poolSpeedTable(c, p)
		} else {
			for _, opt := range p.Devices {
				row := controlRow(c)
				row.AddChild(g.poolToggle(opt))
				g.projectButton(row, opt.Label, func() {
					g.clusterOpen(opt.Route)
				})
			}
		}
		if len(p.Devices) == 0 {
			c.AddChild(g.detailText("No workers assigned."))
		}
	case "Authorized users":
		add := g.hudIcon("2795", func() {
			g.openPoolAdd(f)
		})
		add.GetWidget().Disabled = len(p.Add) == 0
		c.AddChild(add)
		for _, name := range p.Users {
			c.AddChild(g.detailText(name))
		}
		if len(p.Users) == 0 {
			c.AddChild(g.detailText("No authorized users visible."))
		}
	default:
		g.poolTaskRows(c, f)
	}
	for _, opt := range p.Policy {
		if active == "Authorized users" {
			g.projectButton(c, opt.Label, func() {
				g.clusterOpen(opt.Route)
			})
		}
	}
	g.projectButton(c, "Refresh", g.clusterLoad)
}
func (g *Game) openPoolAdd(f *clusterFrame) {
	opts := f.page.Overview.Add
	if len(opts) == 1 {
		g.clusterOpen(opts[0].Route)
		return
	}
	g.clusterPush(clusterFrame{page: domain.ClusterPage{Title: "Choose a worker", Detail: f.route.Pool, Options: opts}})
}
func poolTaskMatches(state, filter string) bool {
	if filter == "" || filter == "Completed" {
		return state == "succeeded" || state == "finished"
	}
	if filter == "Running" && (state == "owned" || state == "dispatching") {
		return true
	}
	return filter == "All" || strings.EqualFold(filter, state)
}
func (g *Game) poolTaskRows(c *widget.Container, f *clusterFrame) {
	filter := f.taskFilter
	if filter == "" {
		filter = "Completed"
	}
	row := controlRow(c)
	g.projectButton(row, filter, func() {
		f.choosingFilter = !f.choosingFilter
		g.layoutDirty = true
	})
	order := "Newest first"
	if f.oldestFirst {
		order = "Oldest first"
	}
	g.projectButton(row, order, func() {
		f.oldestFirst = !f.oldestFirst
		g.layoutDirty = true
	})
	if f.choosingFilter {
		for _, choice := range taskFilters {
			g.projectButton(c, choice, func() {
				f.taskFilter = choice
				f.choosingFilter = false
				g.layoutDirty = true
			})
		}
	}
	tasks := f.page.Overview.Tasks
	if f.oldestFirst {
		tasks = slices.Clone(tasks)
		slices.Reverse(tasks)
	}
	count := 0
	names := g.serviceProjection.deviceNames()
	for _, t := range tasks {
		if !poolTaskMatches(t.State, filter) {
			continue
		}
		count++
		label := time.UnixMilli(t.Changed).Local().Format("2006-01-02 15:04") + " · " + t.State + " · " + poolTaskLabel(t, names)
		g.projectButton(c, wrapSelectorLabel(label, *g.theme.ButtonTheme.TextFace, max(1, g.detailPanePreferredWidth()-52)), func() {
			g.clusterOpen(domain.ClusterRoute{Page: poolTaskPage(t), Pool: f.route.Pool, Worker: t.Worker, Target: t.ID})
		})
	}
	if count == 0 {
		c.AddChild(g.detailText("No matching tasks."))
	}
}

func (g *Game) poolActions(add registerAction, index int, f *clusterFrame) {
	p := f.page.Overview
	if p == nil {
		return
	}
	path := "Cluster / " + f.route.Pool
	owner := f.route.Worker + "/" + f.route.Pool
	nav := func(kind, id, name string, open func()) {
		add(kind, owner, id, name, path+" / "+name, func() {
			g.selectTab(index, nil)
			open()
		})
	}
	for _, v := range poolViews {
		nav("pool-tab", v.icon, v.name, func() {
			g.selectPoolView(f, v.name)
		})
	}
	switch cmp.Or(f.poolTab, poolViews[0].name) {
	case "Devices":
		for _, o := range p.Devices {
			if o.PoolToggle.Run != nil && (o.PoolStatus == "enabled" || o.PoolStatus == "disabled") {
				// A delayed choice must expire when the toggle reverses.
				nav("pool-enrollment", o.Route.Target+"/from-"+o.PoolStatus, o.PoolToggle.Label, func() {
					g.clusterSelect(o.PoolToggle)
				})
			}
			nav("pool-worker", o.Route.Target, o.Label, func() {
				g.clusterOpen(o.Route)
			})
		}
	case "Authorized users":
		if len(p.Add) > 0 {
			nav("pool-add-user", "add", "Add authorized user", func() {
				g.openPoolAdd(f)
			})
		}
		for _, o := range p.Policy {
			nav("pool-policy", o.Route.Worker, o.Label, func() {
				g.clusterOpen(o.Route)
			})
		}
	default:
		for _, filter := range taskFilters {
			nav("pool-filter", filter, filter+" tasks", func() {
				f.taskFilter = filter
				f.choosingFilter = false
				g.layoutDirty = true
			})
		}
		sort := "Oldest first"
		if f.oldestFirst {
			sort = "Newest first"
		}
		nav("pool-sort", sort, sort, func() {
			f.oldestFirst = !f.oldestFirst
			g.layoutDirty = true
		})
		names := g.serviceProjection.deviceNames()
		for _, t := range p.Tasks {
			if poolTaskMatches(t.State, f.taskFilter) {
				nav("pool-task", t.Worker+"/"+poolTaskPage(t)+"/"+t.ID, poolTaskLabel(t, names), func() {
					g.clusterOpen(domain.ClusterRoute{Page: poolTaskPage(t), Worker: t.Worker, Pool: f.route.Pool, Target: t.ID})
				})
			}
		}
	}
}

func poolTaskLabel(t domain.PoolTaskRow, names map[string]string) string {
	kind := "Hash task"
	if t.Inference {
		kind = "Inference task"
	}
	return kind + " " + t.ID + " · " + cmp.Or(names[t.Worker], t.Host, t.Worker)
}

func poolTaskPage(t domain.PoolTaskRow) string {
	if t.Inference {
		return "inference-task"
	}
	return "task"
}

func (g *Game) poolModelDescription(p *domain.PoolOverview) string {
	name := func(m domain.ModelRef) string {
		if !m.Valid() {
			return "unavailable"
		}
		return m.Name
	}
	face, width := *g.theme.ButtonTheme.TextFace, int(g.detailTextMaxWidth())
	return wrapSelectorLabel("Global chat default · "+name(p.GlobalModel), face, width) + "\n" +
		wrapSelectorLabel("Default for projects without an override · "+name(p.ProjectModel), face, width)
}

func (g *Game) poolSpeedTable(c *widget.Container, p *domain.PoolOverview) {
	c.AddChild(g.detailText(g.poolModelDescription(p)))
	format := func(v *float64) string {
		if v == nil {
			return "—"
		}
		return fmt.Sprintf("%.1f", *v)
	}
	var rows []tableRow
	for _, d := range p.Devices {
		cell := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
		label := wrapSelectorLabel(d.Label, *g.theme.ButtonTheme.TextFace, max(60, g.detailPanePreferredWidth()/3-24))
		button := g.projectButton(cell, label, func() {
			g.clusterOpen(d.Route)
		})
		button.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
		rows = append(rows, tableRow{g.poolToggle(d), cell, g.detailText(format(d.Speed.Prefill) + " / " + format(d.Speed.Eval)), g.detailText(format(d.ProjectSpeed.Prefill) + " / " + format(d.ProjectSpeed.Eval))})
	}
	c.AddChild(g.borderedTable(tableRow{g.detailText("Enabled"), g.detailText("Device"), g.detailText("tps prefill/eval\nGlobal default"), g.detailText("tps prefill/eval\nProject default")}, rows...))
}

func (g *Game) poolToggle(d domain.PoolDeviceRow) widget.PreferredSizeLocateableWidget {
	var icon string
	switch d.PoolStatus {
	case "enabled":
		icon = "2705"
	case "disabled":
		icon = "274c"
	default:
		return g.detailText("—")
	}
	b := g.hudIcon(icon, func() {
		g.clusterSelect(d.PoolToggle)
	})
	b.GetWidget().Disabled = d.PoolToggle.Run == nil
	return b
}
