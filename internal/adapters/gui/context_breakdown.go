//go:build gui

// Presents the composer meter at reading size with separate explanations for each segment.
// Both views use the same segment widths and capacity calculation.
package gui

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"image/color"
)

type contextBar struct {
	*widget.Container
	meter *contextMeter
}

func (b *contextBar) Render(dst *ebiten.Image) {
	r := b.GetWidget().Rect
	b.meter.drawBar(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()))
}
func (g *Game) contextBreakdown(c *widget.Container, m *contextMeter) {
	width := float64(max(48, g.choiceBounds().Dx()-40))
	paragraph := func(value string) {
		c.AddChild(widget.NewText(widget.TextOpts.Text(value, g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(width)))
	}
	paragraph(m.capacityText())
	c.AddChild(&contextBar{widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(1, 28), widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}))), m})
	if m.Reported {
		paragraph(fmt.Sprintf("Estimated use · %d used + %d reserved = %d tokens", m.used(), domain.ChatReplyReserve, m.total()))
	}
	if m.overflow() {
		paragraph("Compaction required before the next prompt.")
	}
	section := func(title, detail string, ink color.Color) {
		c.AddChild(widget.NewText(widget.TextOpts.Text(title, g.formLabelFace, ink), widget.TextOpts.MaxWidth(width)))
		paragraph(detail)
	}
	usage := "No token count has been reported for this conversation."
	if m.Reported {
		usage = fmt.Sprintf("%d tokens from the latest measured model response, including its input and output.", m.Tokens)
	}
	section("Blue · Reported usage", usage, color.RGBA{110, 185, 255, 255})
	section("Amber · Current draft", fmt.Sprintf("%d estimated tokens for the text in the input box.", m.draftCost()), color.RGBA{251, 184, 70, 255})
	section("Purple · Reply reserve", fmt.Sprintf("%d tokens set aside for the model’s next reply.", domain.ChatReplyReserve), color.RGBA{200, 154, 255, 255})
}
