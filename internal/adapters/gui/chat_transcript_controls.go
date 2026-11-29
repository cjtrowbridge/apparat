//go:build gui

// Overlays the jump control on the transcript viewport and styles tool requests as literal text.
// Visibility follows the existing scroll position without rebuilding the composer or stealing focus.
package gui

import (
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"image/color"
)

func (g *Game) chatTranscript(p *widget.ScrollContainer) widget.PreferredSizeLocateableWidget {
	layer := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	p.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	layer.AddChild(p)
	b := g.projectButton(layer, "↓ Latest", func() {
		p.ScrollTop = 1
	}, widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionCenter, VerticalPosition: widget.AnchorLayoutPositionEnd, Padding: &widget.Insets{Bottom: 4}})))
	b.GetWidget().CustomData = "Jump to bottom"
	b.GetWidget().SetVisibility(widget.Visibility_Hide)
	g.planning.jumpPane = p
	g.planning.jumpButton = b
	return layer
}

func (g *Game) chatAboveBottom() bool {
	p := g.planning.jumpPane
	return p != nil && p.ViewRect().Dy() > 0 && float64(p.ContentRect().Dy()-p.ViewRect().Dy())*(1-p.ScrollTop) > 1
}
func (g *Game) updateChatJump() {
	b := g.planning.jumpButton
	if b == nil {
		return
	}
	state := widget.Visibility_Hide
	if g.chatAboveBottom() {
		state = widget.Visibility_Show
	}
	if b.GetWidget().GetVisibility() != state {
		b.GetWidget().SetVisibility(state)
	}
}

func (g *Game) toolBlock(label, body string, width int) *widget.Container {
	c := widget.NewContainer(widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(color.Black)), widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)), widget.RowLayoutOpts.Spacing(4))))
	face := mdStyle{mono: true, size: float64(max(14, g.prefs.Font))}.face()
	ink := color.NRGBA{R: 72, G: 255, B: 116, A: 255}
	for _, line := range []string{label, body} {
		c.AddChild(widget.NewText(widget.TextOpts.Text(line, &face, ink), widget.TextOpts.MaxWidth(float64(max(48, width-16)))))
	}
	return c
}

func (g *Game) chatInput(parent *widget.Container, label string, draft *string) *documentSurface {
	row := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})), widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}), widget.GridLayoutOpts.Spacing(8, 0))))
	parent.AddChild(row)
	field := g.multilineInput(row, label, draft)
	slot := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(2*pttRadius, 2*pttRadius)))
	row.AddChild(slot)
	g.planning.pttSlot = slot.GetWidget()
	return field
}
