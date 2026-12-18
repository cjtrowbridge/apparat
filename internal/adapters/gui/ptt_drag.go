//go:build gui

// Owns pointer capture before the active HUD or game surface receives input.
// Intersecting equal-radius targets share gesture transitions on mouse and touch.
package gui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

const pttTravel = 3 * pttRadius / 2

func (g *Game) pttDisplayCenter() (int, int) {
	x, y := g.pttCenter()
	if g.voice.tap.slideLocked {
		x, y = g.voice.tap.originX, g.voice.tap.originY
	}
	if g.voice.tap.global {
		return x - pttTravel, y
	}
	if g.voice.tap.slideLocked {
		return x, y - pttTravel
	}
	return x, y
}

func (g *Game) drawPTTTargets(screen *ebiten.Image) {
	if g.gesture.Owner != gesturePTT && !g.voice.tap.slideLocked {
		return
	}
	x, y := g.pttCenter()
	if g.voice.tap.slideLocked {
		x, y = g.voice.tap.originX, g.voice.tap.originY
	}
	target := func(cx, cy int, label string) {
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), pttRadius, color.RGBA{42, 53, 75, 225}, true)
		vector.StrokeCircle(screen, float32(cx), float32(cy), pttRadius, 2, color.White, true)
		ebitenutil.DebugPrintAt(screen, label, cx-len(label)*3, cy-8)
	}
	target(x, y, "PTT")
	target(x, y-pttTravel, "Lock")
	target(x-pttTravel, y, "Agent")
}

func (g *Game) pressPTTPointer(x, y int, touch bool, id ebiten.TouchID) bool {
	if !g.pointInPTT(x, y) || !g.claimGesture(gesturePTT, touch, id) {
		return false
	}
	g.gesture.startX, g.gesture.startY = x, y
	if g.voice.tap.slideLocked {
		g.pttHeld = true
	} else {
		g.setPTTHeld(true)
	}
	return true
}

func (g *Game) dragPTTPointer(x, y int) {
	dx, dy := x-g.gesture.startX, y-g.gesture.startY
	originX, originY := g.pttCenter()
	lock := &g.voice.tap
	if lock.slideLocked {
		x -= lock.originX
		y -= lock.originY
		if lock.global {
			x, y, dy = y, x, dx
		}
		if dy >= 10 && y >= -pttTravel/2 && x >= -pttRadius && x <= pttRadius {
			*lock = pttLock{}
			g.endPTT()
			g.pttHeld = false
		}
		return
	}
	if !g.pttHeld {
		return
	}
	x, y = x-originX, y-originY
	if dx <= -10 && x <= -pttTravel/2 && y >= -pttRadius && y <= pttRadius && x < y {
		if !g.gesture.globalOpened {
			g.enterPlanningVoice()
			g.gesture.globalOpened = true
		}
		if lock.source == "floating-ptt" {
			lock.global = true
		} else {
			return
		}
	} else if dy > -10 || y > -pttTravel/2 || x < -pttRadius || x > pttRadius || lock.source != "floating-ptt" {
		return
	}

	lock.locked = true
	lock.slideLocked = true
	lock.originX, lock.originY = originX, originY
	g.gesture.startX, g.gesture.startY = originX+x, originY+y
}

func (g *Game) updatePTTPointer() bool {
	if !ebiten.IsFocused() {
		g.cancelPointer()
		return false
	}
	if g.gesture.Owner == gestureNone {
		for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
			x, y := ebiten.TouchPosition(id)
			if g.pressPTTPointer(x, y, true, id) {
				return true
			}
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			return g.pressPTTPointer(x, y, false, 0)
		}
	}
	if g.gesture.Owner != gesturePTT {
		return false
	}
	x, y := ebiten.CursorPosition()
	released := inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)
	if g.gesture.Touch {
		released = inpututil.IsTouchJustReleased(g.gesture.ID)
		if released {
			x, y = inpututil.TouchPositionInPreviousTick(g.gesture.ID)
		} else {
			x, y = ebiten.TouchPosition(g.gesture.ID)
		}
	}
	g.dragPTTPointer(x, y)
	if released {
		g.setPTTHeld(false)
		g.releaseGesture(gesturePTT)
	}
	return true
}
