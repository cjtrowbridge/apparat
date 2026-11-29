//go:build gui

// Keeps the session title and its status in separate columns.
// The title remains the keyboard and controller activation target.
package gui

import (
	"github.com/ebitenui/ebitenui/widget"
)

func (g *Game) sessionRow(parent *widget.Container, title, status string, width int, open func()) {
	row := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})), widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}), widget.GridLayoutOpts.Spacing(8, 0))))
	parent.AddChild(row)
	g.projectButton(row, wrapSelectorLabel(title, *g.theme.ButtonTheme.TextFace, max(48, width-64)), open, widget.ButtonOpts.TextPosition(widget.TextPositionStart, widget.TextPositionCenter))
	if status == "working" {
		row.AddChild(planningGear())
		return
	}
	glyph := map[string]string{"done": "2705", "question": "2753", "error": "274c"}[status]
	if glyph != "" {
		row.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(emojiIcon(glyph)), widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{VerticalPosition: widget.GridLayoutPositionCenter}))))
	}
}
