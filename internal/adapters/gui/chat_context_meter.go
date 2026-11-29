//go:build gui

// Displays reported response usage with a draft estimate and reply reserve once counts arrive.
// The detailed token counts are accessible through the same focusable control on touch and desktop.
package gui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type contextMeter struct {
	*widget.Button
	domain.ContextUsage
	capacity   int
	column     *widget.Widget
	transcript *widget.Widget
	draft      *string
}

func (m *contextMeter) draftCost() int {
	return domain.EstimatedChatTokens(len(*m.draft))
}
func (m *contextMeter) total() int {
	return m.Tokens + m.draftCost() + domain.ChatReplyReserve
}
func (m *contextMeter) overflow() bool {
	return m.Reported && m.capacity > 0 && m.total() > m.capacity
}
func (m *contextMeter) details() string {
	if !m.Reported {
		return "Context usage is unavailable until a model response reports token counts."
	}
	capacity := "unknown until the worker reports a loaded or configured context window"
	if m.capacity > 0 {
		capacity = fmt.Sprintf("%d tokens", m.capacity)
	}
	status := ""
	if m.overflow() {
		status = " Compaction required before the next prompt."
	}
	return fmt.Sprintf("Context capacity: %s. Latest reported tokens (blue): %d. Estimated draft (amber): %d. Response reserve (purple): %d. Total: %d.%s", capacity, m.Tokens, m.draftCost(), domain.ChatReplyReserve, m.total(), status)
}
func compactTokens(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%.1fk", float64(n)/1000)
}
func (m *contextMeter) Render(dst *ebiten.Image) {
	if !m.Reported {
		m.SetText("Context")
		m.Button.Render(dst)
		return
	}
	capacity := "?"
	if m.capacity > 0 {
		capacity = compactTokens(m.capacity)
	}
	label := "≈" + compactTokens(m.total()) + "/" + capacity
	if m.overflow() {
		label = "Over limit"
	}
	m.SetText(label)
	m.Button.Render(dst)
	r := m.GetWidget().Rect
	x := float32(r.Min.X + 3)
	y := float32(r.Max.Y - 9)
	width := float32(max(0, r.Dx()-6))
	vector.DrawFilledRect(dst, x, y, width, 6, color.RGBA{45, 48, 60, 255}, false)
	end := x + width
	scale := float32(max(1, m.capacity, m.total()))
	for _, part := range []struct {
		tokens int
		c      color.RGBA
	}{{m.Tokens, color.RGBA{67, 151, 232, 255}}, {m.draftCost(), color.RGBA{251, 184, 70, 255}}, {domain.ChatReplyReserve, color.RGBA{185, 123, 243, 255}}} {
		w := min(end-x, width*float32(part.tokens)/scale)
		vector.DrawFilledRect(dst, x, y, w, 6, part.c, false)
		x += w
	}
	if m.overflow() {
		vector.DrawFilledRect(dst, float32(r.Min.X+3), y+6, width, 2, color.RGBA{255, 72, 76, 255}, false)
	}
}
func (g *Game) addContextMeter(c *widget.Container, a modelAddress) {
	m := &contextMeter{draft: g.composerDraft(a)}
	p := g.planning.picker
	for _, option := range p.options {
		if p.settings.Session.MatchRank(option.Model) > 0 && option.ContextTokens > 0 && (m.capacity == 0 || option.ContextTokens < m.capacity) {
			m.capacity = option.ContextTokens
		}
	}
	if a.project != "" {
		m.ContextUsage = g.projects.workspace.contextUsage
	} else if g.planning.current != nil {
		m.ContextUsage = g.planning.current.LastContextUsage()
	}
	show := func() {
		g.showContext(m)
	}
	m.Button = widget.NewButton(widget.ButtonOpts.Text("Context", g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor), widget.ButtonOpts.Image(g.theme.ButtonTheme.Image), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(86, 44)), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
		if !g.bodySelectionSuppressed() {
			show()
		}
	}))
	m.GetWidget().CustomData = "Context usage"
	c.AddChild(m)
	g.planning.meter = m
	g.planning.resultActions = append(g.planning.resultActions, catalogAction{hud.Destination{Address: hud.ActionAddress{Operation: "open", Kind: "context-meter", Owner: a.project, Target: a.session}, Name: "Context usage", Path: "Chat / Context usage"}, show})
}
func (g *Game) contextMeterOverflow() bool {
	m := g.planning.meter
	if m == nil || !m.overflow() {
		return false
	}
	g.showContext(m)
	return true
}

func (g *Game) showContext(m *contextMeter) {
	g.actions.contextBounds = m.bounds
	g.actionNotice(m.details(), nil)
}

func (m *contextMeter) bounds() image.Rectangle {
	bounds := m.column.Rect
	if m.transcript != nil && !m.transcript.Rect.Empty() {
		bounds.Min.X = max(bounds.Min.X, m.transcript.Rect.Min.X)
		bounds.Max.X = min(bounds.Max.X, m.transcript.Rect.Max.X)
	}
	return bounds
}
