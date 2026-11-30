//go:build gui

// Draws proportional scrollbars and captures drags within their dedicated gutters.
// Uses the same ScrollTop as wheel, touch scrolling, focus reveal and transcript navigation.
package gui

import (
	"image"
	"math"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type scrollbarState struct {
	terminalScroll rememberedScroll
	reading        chatReadingPosition
	modalScroll    *widget.ScrollContainer
	scrollbarGrab  int
}

const scrollbarGutter = 16

func (g *Game) activeScrollPanes() []*widget.ScrollContainer {
	if g.modalScroll != nil && g.actions.mode == "" {
		return []*widget.ScrollContainer{g.modalScroll}
	}
	return g.verticalScrolls
}

func scrollbarRects(p *widget.ScrollContainer) (track, thumb image.Rectangle) {
	view := p.ViewRect()
	height := view.Dy()
	content := p.ContentRect().Dy()
	if view.Empty() || content <= height || height < 2 || !p.GetWidget().IsVisible() {
		return
	}
	track = image.Rect(view.Max.X, view.Min.Y, p.GetWidget().Rect.Max.X, view.Max.Y)
	length := min(height-1, max(24, int(float64(height)*float64(height)/float64(content))))
	travel := height - length
	offset := int(math.Round(float64(travel) * max(0, min(1, p.ScrollTop))))
	thumb = image.Rect(track.Min.X, track.Min.Y+offset, track.Max.X, track.Min.Y+offset+length)
	return
}

func (g *Game) drawScrollbars(screen *ebiten.Image) {
	g.restoreChatReadingPosition()
	for _, pane := range g.activeScrollPanes() {
		track, thumb := scrollbarRects(pane)
		if track.Empty() {
			continue
		}
		x := float32(track.Min.X + 4)
		vector.FillRect(screen, x, float32(track.Min.Y), scrollbarGutter-8, float32(track.Dy()), panelColor, false)
		vector.FillRect(screen, x, float32(thumb.Min.Y), scrollbarGutter-8, float32(thumb.Dy()), mutedTextColor, false)
	}
}

func (g *Game) beginScrollbar(x, y int, touch bool, id ebiten.TouchID) bool {
	if g.pointInPTT(x, y) || g.pointInDebugOverlay(x, y) {
		return false
	}
	p := g.verticalScrollAt(x, y)
	if p == nil {
		return false
	}
	track, thumb := scrollbarRects(p)
	if !image.Pt(x, y).In(track) || !g.claimGesture(gestureBody, touch, id) {
		return false
	}
	g.bodyScroll = p
	g.bodyScrollDragMoved = true
	g.nav.active = false
	g.lockBodyTabScroll()
	if image.Pt(x, y).In(thumb) {
		g.scrollbarGrab = y - thumb.Min.Y + 1
	} else {
		g.scrollbarGrab = -1
		distance := track.Dy()
		if y >= thumb.Max.Y {
			distance = -distance
		}
		moveBodyScroll(p, float64(distance))
	}
	return true
}

func (g *Game) moveVerticalPointer(y int) {
	if g.scrollbarGrab == 0 {
		g.scrollBodyBy(y - g.bodyScrollLastY)
	} else if g.scrollbarGrab > 0 && g.bodyScroll != nil {
		track, thumb := scrollbarRects(g.bodyScroll)
		travel := track.Dy() - thumb.Dy()
		if travel > 0 {
			top := y - track.Min.Y - g.scrollbarGrab + 1
			g.bodyScroll.ScrollTop = max(0, min(1, float64(top)/float64(travel)))
		}
	}
	g.bodyScrollLastY = y
}
