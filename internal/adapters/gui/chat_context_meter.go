//go:build gui

// Displays estimated history, live draft and reply reserve against the observed model window.
// The detailed token counts are accessible through the same focusable control on touch and desktop.
package gui

import (
	"fmt"
	"image/color"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type contextMeter struct {
	*widget.Button
	used, capacity int
	draft          *string
}

func (m *contextMeter) draftCost() int {
	return domain.EstimatedChatTokens(len(*m.draft))
}
func (m *contextMeter) total() int {
	return m.used + m.draftCost() + domain.ChatReplyReserve
}
func (m *contextMeter) overflow() bool {
	return m.capacity > 0 && m.total() > m.capacity
}
func (m *contextMeter) details() string {
	capacity := "unknown until the worker reports a loaded or configured context window"
	if m.capacity > 0 {
		capacity = fmt.Sprintf("%d tokens", m.capacity)
	}
	status := ""
	if m.overflow() {
		status = " Compaction required before the next prompt."
	}
	return fmt.Sprintf("Context capacity: %s. Estimated history and instructions (blue): %d. Draft (amber): %d. Response reserve (purple): %d. Total: %d.%s", capacity, m.used, m.draftCost(), domain.ChatReplyReserve, m.total(), status)
}
func compactTokens(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%.1fk", float64(n)/1000)
}
func (m *contextMeter) Render(dst *ebiten.Image) {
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
	}{{m.used, color.RGBA{67, 151, 232, 255}}, {m.draftCost(), color.RGBA{251, 184, 70, 255}}, {domain.ChatReplyReserve, color.RGBA{185, 123, 243, 255}}} {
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
		m.used = g.projects.workspace.contextUsed
	}
	if m.used == 0 {
		estimator, ok := g.runtimeInfo.Queries.(interface{ GlobalContextUsed(domain.ChatSession) int })
		if ok {
			var s domain.ChatSession
			if a.project == "" && g.planning.current != nil {
				s = g.planning.current.ChatSession
			}
			m.used = estimator.GlobalContextUsed(s)
		}
	}
	show := func() {
		g.actionNotice(m.details(), nil)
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
	g.actionNotice(m.details(), nil)
	return true
}
