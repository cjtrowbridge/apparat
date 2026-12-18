//go:build gui

// Keeps real table columns on touch screens and exposes horizontal travel to controllers.
// Off-screen controls are revealed on focus. A vertical drag still belongs to the detail pane.
package gui

import (
	"github.com/ebitenui/ebitenui/widget"
	"image"
	"math"
)

type tableViewport struct {
	panes      map[string]*widget.ScrollContainer
	offsets    map[string]float64
	drag       *widget.ScrollContainer
	x, y       int
	horizontal bool
}

func (g *Game) resetTables() {
	t := &g.cluster.tables
	if t.offsets == nil {
		t.offsets = map[string]float64{}
	}
	for key, pane := range t.panes {
		t.offsets[key] = pane.ScrollLeft
	}
	t.panes = map[string]*widget.ScrollContainer{}
	t.drag = nil
}

func (g *Game) tableViewport(c *widget.Container, key string, table *widget.Container, columns int) {
	t := &g.cluster.tables
	if t.panes == nil {
		g.resetTables()
	}
	width := max(100, g.detailPanePreferredWidth()-70)
	if columns*155 <= width {
		c.AddChild(table)
		return
	}
	table.GetWidget().MinWidth = columns * 155
	pane := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(table), widget.ScrollContainerOpts.Image(createScrollContainerImage()), widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	pane.ScrollLeft = t.offsets[key]
	t.panes[key] = pane
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(8))))
	g.projectButton(row, "←", func() {
		shiftTable(pane, -max(115, pane.ViewRect().Dx()*3/4))
	})
	g.projectButton(row, "→", func() {
		shiftTable(pane, max(115, pane.ViewRect().Dx()*3/4))
	})
	row.AddChild(g.detailText("Columns"))
	c.AddChild(row, boundPreferredWidth(pane, func() int {
		return width
	}))
}
func shiftTable(p *widget.ScrollContainer, dx int) {
	overflow := p.ContentRect().Dx() - p.ViewRect().Dx()
	if overflow > 0 {
		p.ScrollLeft = clampScrollLeft(p.ScrollLeft + float64(dx)/float64(overflow))
	}
}
func (g *Game) startTableDrag(x, y int) {
	t := &g.cluster.tables
	t.drag = nil
	t.horizontal = false
	if g.bodyScroll != g.detailScroll.pane {
		return
	}
	for _, p := range t.panes {
		if image.Pt(x, y).In(p.ViewRect()) {
			t.x, t.y, t.drag = x, y, p
			return
		}
	}
}
func (g *Game) moveTableDrag(x, y int) bool {
	t := &g.cluster.tables
	if t.drag == nil {
		return false
	}
	if !t.horizontal {
		if math.Abs(float64(y-t.y)) > 12 {
			t.drag = nil
			return false
		}
		if math.Abs(float64(x-t.x)) < 10 {
			return false
		}
		t.horizontal = true
		g.bodyScrollDragMoved = true
		g.pull = pullGesture{}
	}
	shiftTable(t.drag, t.x-x)
	t.x = x
	return true
}
func (g *Game) revealCell(f widget.Focuser) {
	for _, p := range g.cluster.tables.panes {
		for _, item := range p.GetFocusers() {
			if item == f {
				r := item.GetWidget().Rect
				v := p.ViewRect()
				shiftTable(p, min(0, r.Min.X-v.Min.X-8)+max(0, r.Max.X-v.Max.X+8))
				return
			}
		}
	}
}
