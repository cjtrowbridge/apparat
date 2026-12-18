//go:build gui

// Manages bounded vertical widget scrolling.
// Dependencies: github.com/ebitenui/ebitenui/widget, github.com/hajimehoshi/ebiten/v2, github.com/hajimehoshi/ebiten/v2/inpututil.
package gui

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	bodyScrollDragThreshold      = 18
	bodyScrollCancelUpdateFrames = 2
)

type rememberedScroll struct {
	key  string
	pane *widget.ScrollContainer
}

func (s *rememberedScroll) restore(key string, pane *widget.ScrollContainer, game *Game) {
	if s.pane != nil && key == s.key {
		pane.ScrollTop = s.pane.ScrollTop
		if game.bodyScroll == s.pane {
			game.bodyScroll = pane
		}
	}
	s.key, s.pane = key, pane
}

func (game *Game) registerVerticalScroll(scroll *widget.ScrollContainer) {
	widget.ScrollContainerOpts.Padding(&widget.Insets{Right: scrollbarGutter})(scroll)
	game.verticalScrolls = append(game.verticalScrolls, scroll)
}

func (game *Game) verticalScrollAt(x int, y int) *widget.ScrollContainer {
	point := imagePoint(x, y)
	panes := game.activeScrollPanes()
	for index := len(panes) - 1; index >= 0; index-- {
		scroll := panes[index]
		if scroll.GetWidget().IsVisible() && point.In(scroll.GetWidget().Rect) {
			return scroll
		}
	}
	return nil
}

func (game *Game) updateBodyScrollMouse(x int, y int) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !game.pointInPTT(x, y) && !game.pointInDebugOverlay(x, y) {
		{
			scroll := game.verticalScrollAt(x, y)
			if scroll != nil && game.claimGesture(gestureBody, false, 0) {
				game.bodyScroll = scroll
				game.beginPull(x, y)
				game.startTableDrag(x, y)
				// One owner captures the complete press/drag/release sequence.
				game.bodyScrollLastY = y
				game.bodyScrollDragDistance = 0
				game.bodyScrollDragMoved = false
				game.lockBodyTabScroll()
			}
		}
	}
	if game.gesture.Owner == gestureBody && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if game.moveTableDrag(x, y) {
			return
		}
		game.pull.move(x, y, len(ebiten.AppendTouchIDs(nil)) <= 1 && ebiten.IsFocused())
		game.moveVerticalPointer(y)
	}
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		game.releasePull()
		game.finishBodyScroll()
	}
	{
		scroll := game.verticalScrollAt(x, y)
		if scroll != nil {
			_, wheelY := ebiten.Wheel()
			if wheelY != 0 {
				game.nav.active = false
				moveBodyScroll(scroll, wheelY*48)
			}
		}
	}
}

func (game *Game) beginBodyTouch(id ebiten.TouchID, x int, y int) bool {
	scroll := game.verticalScrollAt(x, y)
	if scroll == nil || !game.claimGesture(gestureBody, true, id) {
		return false
	}
	game.bodyScroll = scroll
	game.beginPull(x, y)
	game.startTableDrag(x, y)

	game.bodyScrollLastY = y
	game.bodyScrollDragDistance = 0
	game.bodyScrollDragMoved = false
	game.lockBodyTabScroll()
	return true
}

func (game *Game) updateBodyTouch() {
	if inpututil.IsTouchJustReleased(game.gesture.ID) || game.bodyScroll == nil {
		game.releasePull()
		game.finishBodyScroll()
		game.releaseGesture(gestureBody)
		return
	}
	x, y := ebiten.TouchPosition(game.gesture.ID)
	if game.moveTableDrag(x, y) {
		return
	}
	game.pull.move(x, y, len(ebiten.AppendTouchIDs(nil)) <= 1 && ebiten.IsFocused())
	game.moveVerticalPointer(y)
}

func (game *Game) scrollBodyBy(dy int) {
	if game.bodyScroll == nil {
		return
	}
	if dy < 0 {
		game.bodyScrollDragDistance -= dy
	} else {
		game.bodyScrollDragDistance += dy
	}
	if game.bodyScrollDragDistance >= bodyScrollDragThreshold {
		game.bodyScrollDragMoved = true
		game.nav.active = false
	}
	moveBodyScroll(game.bodyScroll, float64(dy))
}

func scrollFraction(current, delta float64, overflow int) float64 {
	if overflow <= 0 {
		return 0
	}
	return min(1, max(0, current-delta/float64(overflow)))
}
func moveBodyScroll(s *widget.ScrollContainer, delta float64) {
	if s.ViewRect().Dy() > 0 && s.ContentRect() != (image.Rectangle{}) {
		s.ScrollTop = scrollFraction(s.ScrollTop, delta, s.ContentRect().Dy()-s.ViewRect().Dy())
	}
}
func (game *Game) finishBodyScroll() {
	game.cluster.tables.drag = nil
	game.pull = pullGesture{}
	if game.bodyScrollDragMoved {
		game.bodyScrollCancelUpdates = bodyScrollCancelUpdateFrames
	} else {
		game.bodyTabScrollLocked = false
	}
	game.scrollbarGrab = 0
	game.bodyScroll = nil
	game.releaseGesture(gestureBody)
	game.bodyScrollDragDistance = 0
	game.bodyScrollDragMoved = false
}

func (game *Game) bodySelectionSuppressed() bool {
	return game.gesture.Owner == gestureDebug || game.gesture.Owner == gesturePTT || game.bodyScrollDragMoved || game.bodyScrollCancelUpdates > 0
}

func (game *Game) advanceBodyScrollCancellation() {
	if game.bodyScrollCancelUpdates > 0 {
		game.bodyScrollCancelUpdates--
		if game.bodyScrollCancelUpdates == 0 {
			game.bodyTabScrollLocked = false
		}
	}
}

func (game *Game) lockBodyTabScroll() {
	if game.tabScroll == nil {
		return
	}
	game.bodyTabScrollLeft = game.tabScroll.ScrollLeft
	game.bodyTabScrollLocked = true
}

func (game *Game) enforceBodyTabScrollLock() {
	if game.bodyTabScrollLocked && game.tabScroll != nil {
		game.tabScroll.ScrollLeft = game.bodyTabScrollLeft
	}
}

func (game *Game) restoreDetailPane(tabData hud.Tab, scroll *widget.ScrollContainer, child bool) {
	game.registerVerticalScroll(scroll)
	if tabData.ID() == hud.TabProjects && game.inWorkspace() {
		game.detailScroll = rememberedScroll{pane: scroll}
		return
	}
	key := string(tabData.ID())
	selected := game.selectedSectionIndex(tabData)
	if selected >= 0 {
		key += "/" + tabData.Sections[selected].ActionID
	}
	if child {
		key += fmt.Sprintf("/%v", game.clusterTop().route)
	}
	previous := game.detailScroll.key
	game.detailScroll.restore(key, scroll, game)
	if child {
		game.cluster.pane = scroll
		if previous != key {
			scroll.ScrollTop = game.clusterTop().scroll
		}
	}
}
