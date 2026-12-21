//go:build gui

// Unifies keyboard and first-standard-controller input at the HUD boundary.
// Native text editing and active embedded games retain their own input.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/hud"
	"image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var directions = [...]struct {
	delta  image.Point
	key    ebiten.Key
	button ebiten.StandardGamepadButton
}{
	{image.Pt(-1, 0), ebiten.KeyArrowLeft, ebiten.StandardGamepadButtonLeftLeft},
	{image.Pt(1, 0), ebiten.KeyArrowRight, ebiten.StandardGamepadButtonLeftRight},
	{image.Pt(0, -1), ebiten.KeyArrowUp, ebiten.StandardGamepadButtonLeftTop},
	{image.Pt(0, 1), ebiten.KeyArrowDown, ebiten.StandardGamepadButtonLeftBottom},
}

func navigationRepeat(frames int) bool {
	return frames == 1 || frames >= 24 && (frames-24)%6 == 0
}

func (g *Game) navigateInputs() {
	pad := ebiten.GamepadID(-1)
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			pad = id
			break
		}
	}
	pressed := func(b ebiten.StandardGamepadButton) bool {
		return pad >= 0 && inpututil.IsStandardGamepadButtonJustPressed(pad, b)
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 {
		g.nav.resizing = false
		g.nav.active = false
		g.nav.gallery = false
	}
	back := inpututil.IsKeyJustPressed(ebiten.KeyEscape) || pressed(ebiten.StandardGamepadButtonRightRight)
	activate := pressed(ebiten.StandardGamepadButtonRightBottom)
	keyActivate := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	tab := inpututil.IsKeyJustPressed(ebiten.KeyTab)
	delta := image.Point{}
	modified := ebiten.IsKeyPressed(ebiten.KeyAlt) || ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	for _, d := range directions {
		if !modified && navigationRepeat(inpututil.KeyPressDuration(d.key)) || pad >= 0 && navigationRepeat(inpututil.StandardGamepadButtonPressDuration(pad, d.button)) {
			delta = d.delta
			break
		}
	}
	step := 0
	if tab {
		step = 1
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			step = -1
		}
	}
	if g.planning.pane != nil && g.nav.owner == hud.TabGlobalSession && g.actions.mode == "" && g.planning.page == "" {
		_, editing := g.ui.GetFocusedWidget().(*widget.TextInput)
		if !editing {
			distance := float64(g.planning.pane.ViewRect().Dy()) * 0.8
			if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
				moveBodyScroll(g.planning.pane, distance)
			} else if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
				moveBodyScroll(g.planning.pane, -distance)
			}
			if pad >= 0 {
				axis := ebiten.StandardGamepadAxisValue(pad, ebiten.StandardGamepadAxisRightStickVertical)
				if axis < -0.2 || axis > 0.2 {
					moveBodyScroll(g.planning.pane, -axis*12)
				}
			}
		}
	}
	g.routeNavigation(delta, back, activate, keyActivate, step)
}

func (g *Game) routeNavigation(delta image.Point, back, activate, keyActivate bool, step int) {
	tab := step != 0
	if !back && !activate && !keyActivate && !tab && delta == (image.Point{}) {
		return
	}
	_, pane := g.currentChatTerminal()
	if pane != nil && pane.permissionPage && pane.modal != nil {
		targets := pane.modal.GetContainer().GetFocusers()
		if back {
			g.closeChatPermissionPage()
		} else if len(targets) > 0 {
			index := 0
			for i, target := range targets {
				if target == g.ui.GetFocusedWidget() {
					index = i
				}
			}
			if activate {
				btn, ok := targets[index].(*widget.Button)
				if ok {
					btn.Click()
				}
			} else if !keyActivate {
				index = (index + step + delta.Y + delta.X + len(targets)) % len(targets)
				g.ui.SetFocusedWidget(targets[index])
			}
		}
		return
	}
	if g.actions.mode == "" && g.galleryInput(delta, back, activate || keyActivate, tab) {
		return
	}
	f := g.ui.GetFocusedWidget()
	// A modal owns its input, including before it has assigned initial focus.
	if g.ui.HasFocus() && (f == nil || !g.ownsFocus(f)) {
		return
	}
	field, editing := f.(*widget.TextInput)
	if editing {
		if !back && !tab {
			return
		}
		g.setNavTarget(field)
		if back {
			return
		}
	} else if f != nil {
		if keyActivate {
			return // EbitenUI already dispatched this key to its focused control.
		}
		g.setNavTarget(f)
	}
	if g.nav.resizing {
		if back || activate || keyActivate || tab {
			g.nav.resizing = false
		} else if delta.X != 0 {
			if g.desktopPlanning() && g.nav.target.w != nil {
				g.resizePlanning(g.nav.target.w.GetWidget() == g.planning.historyDivider, delta.X*16)
			} else if g.nav.target.w != nil && g.nav.target.w.GetWidget() == g.planning.divider {
				a, t := g.currentChatTerminal()
				if t != nil {
					t.split = g.chatSplitWidth(g.chatSplitAvailable(a), t) + delta.X*16
				}
			} else {
				g.splitWidth += delta.X * 16
				g.clampSplitWidth()
			}
			g.layoutDirty = true
		}
		return
	}
	if tab {
		g.stepFocus(step)
	} else if back {
		id := g.shell.Snapshot().ActiveTab().ID()
		if g.actions.mode != "" {
			g.backActionScreen()
		} else if g.planningBackAvailable() {
			g.planningBack()
		} else if id == hud.TabCluster && g.clusterTop() != nil {
			g.clusterBack()
		} else if id == hud.TabCluster && g.lan.selected != "" {
			g.leavePeer()
		} else if g.inWorkspace() {
			g.workspaceBack()
		} else if g.collapsed() && g.detailOpen[id] {
			g.showList(id)
		} else {
			g.focusStrip()
		}
	} else if delta != (image.Point{}) {
		g.moveFocus(delta)
	} else if activate || keyActivate {
		g.activateFocus()
	}
}

// Android queries availability off the HUD thread. Dispatch on the HUD thread
// through the same focus, modal and detail hierarchy as Escape and D-pad Back.
func (g *Game) handleDeviceBack() {
	id := g.shell.Snapshot().ActiveTab().ID()
	clusterChild := id == hud.TabCluster && (g.clusterTop() != nil || g.lan.selected != "")
	detail := g.collapsed() && g.detailOpen[id]
	available := g.actions.mode != "" || g.inWorkspace() || clusterChild || detail || g.planningBackAvailable()
	g.workspaceBackEnabled.Store(available)
	if g.workspaceBackRequested.Swap(false) && available {
		g.routeNavigation(image.Point{}, true, false, false, 0)
	}
}
