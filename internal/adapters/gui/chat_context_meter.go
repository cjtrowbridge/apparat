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
	selected, capacity, maximum int
	displayed                   string
	column                      *widget.Widget
	transcript                  *widget.Widget
	draft                       *string
}

func (m *contextMeter) draftCost() int {
	return domain.EstimatedChatTokens(len(*m.draft))
}
func (m *contextMeter) used() int {
	return m.Tokens + m.draftCost()
}
func (m *contextMeter) total() int {
	return m.used() + domain.ChatReplyReserve
}
func (m *contextMeter) limit() int {
	if m.selected > 0 && (m.maximum == 0 || m.selected < m.maximum) {
		return m.selected
	}
	if m.maximum > 0 {
		return m.maximum
	}
	return m.capacity
}
func (m *contextMeter) overflow() bool {
	return m.Reported && m.limit() > 0 && m.total() > m.limit()
}
func (m *contextMeter) details() string {
	capacity := m.capacityText()
	if m.selected > 0 {
		capacity += fmt.Sprintf(" Selected context: %d tokens.", m.limit())
	}
	if !m.Reported {
		return capacity + " Measured token usage is unavailable."
	}
	status := ""
	if m.overflow() {
		status = " Compaction required before the next prompt."
	}
	return fmt.Sprintf("%s Latest reported tokens (blue): %d. Estimated draft (amber): %d. Response reserve (purple): %d. Total: %d.%s", capacity, m.Tokens, m.draftCost(), domain.ChatReplyReserve, m.total(), status)
}
func (m *contextMeter) capacityText() string {
	capacity := "No context limit is available in the worker catalog for this model."
	if m.capacity > 0 {
		capacity = fmt.Sprintf("Worker runtime window: %d tokens.", m.capacity)
	}
	if m.capacity == 0 && m.maximum > 0 {
		capacity = fmt.Sprintf("Model context limit: %d tokens.", m.maximum)
	} else if m.maximum > 0 {
		capacity += fmt.Sprintf(" Model maximum: %d tokens.", m.maximum)
	}
	return capacity
}
func compactTokens(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%.1fk", float64(n)/1000)
}
func (m *contextMeter) label() string {
	if !m.Reported {
		label := "Context"
		if m.limit() > 0 {
			label += " · " + compactTokens(m.limit())
		}
		return label
	}
	capacity := "?"
	if m.limit() > 0 {
		capacity = compactTokens(m.limit())
	}
	return fmt.Sprintf("(%s + %s) / %s", compactTokens(m.used()), compactTokens(domain.ChatReplyReserve), capacity)
}
func (m *contextMeter) Render(dst *ebiten.Image) {
	m.Button.Render(dst)
	if !m.Reported {
		return
	}
	r := m.GetWidget().Rect
	x := float32(r.Min.X + 3)
	y := float32(r.Max.Y - 9)
	width := float32(max(0, r.Dx()-6))
	m.drawBar(dst, x, y, width, 6)
}
func (m *contextMeter) drawBar(dst *ebiten.Image, x, y, width, height float32) {
	vector.DrawFilledRect(dst, x, y, width, height, color.RGBA{45, 48, 60, 255}, false)
	if !m.Reported {
		return
	}
	left := x
	end := x + width
	scale := float32(max(1, m.limit(), m.total()))
	for _, part := range []struct {
		tokens int
		c      color.RGBA
	}{{m.Tokens, color.RGBA{67, 151, 232, 255}}, {m.draftCost(), color.RGBA{251, 184, 70, 255}}, {domain.ChatReplyReserve, color.RGBA{185, 123, 243, 255}}} {
		w := min(end-x, width*float32(part.tokens)/scale)
		vector.DrawFilledRect(dst, x, y, w, height, part.c, false)
		x += w
	}
	if m.overflow() {
		vector.DrawFilledRect(dst, left, y+height-2, width, 2, color.RGBA{255, 72, 76, 255}, false)
	}
}
func (m *contextMeter) readCapacity(p *modelPicker, a modelAddress) {
	m.capacity, m.maximum = 0, 0
	if p.address != a {
		return
	}
	for _, option := range p.options {
		if p.settings.Session.MatchRank(option.Model) == 0 || a.project != "" && p.settings.Session != option.Model {
			continue
		}
		if option.ContextTokens > 0 && (m.capacity == 0 || option.ContextTokens < m.capacity) {
			m.capacity = option.ContextTokens
		}
		for _, worker := range option.Offerings {
			sameDigest := option.Model.Digest != "" && option.Model.Digest == p.settings.Session.Digest
			if (worker.Fresh || sameDigest) && worker.MaxContextTokens > 0 && (m.maximum == 0 || worker.MaxContextTokens < m.maximum) {
				m.maximum = worker.MaxContextTokens
			}
		}
	}
}
func (g *Game) addContextMeter(c *widget.Container, a modelAddress) {
	m := &contextMeter{selected: g.chatContextSize(a), draft: g.composerDraft(a)}
	m.readCapacity(&g.planning.picker, a)
	if a.project != "" {
		m.ContextUsage = g.projects.workspace.contextUsage
	} else if g.planning.current != nil {
		m.ContextUsage = g.planning.current.LastContextUsage()
	}
	show := func() {
		g.showContext(m)
	}
	m.displayed = m.label()
	m.Button = widget.NewButton(widget.ButtonOpts.TextPadding(&widget.Insets{Left: 8, Right: 8}), widget.ButtonOpts.Text(m.displayed, g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor), widget.ButtonOpts.Image(g.theme.ButtonTheme.Image), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(86, 44)), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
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
	g.actions.panelTitle = "Context"
	g.actions.panelDescription = "See how much of the model’s token window the next message is expected to use."
	g.actions.panelBody = func(c *widget.Container) {
		g.contextBreakdown(c, m)
	}
	g.actions.contextBounds = m.bounds
	address, _ := g.modelAddress()
	g.actions.contextDetails = func() string {
		m.readCapacity(&g.planning.picker, address)
		return m.details()
	}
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
