//go:build gui

// Keeps the global session directory, selected conversation and terminal side by side.
// The divider positions are shared across sessions and scale with the desktop viewport.
package gui

import (
	"math"
	"runtime"

	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

const planningDividerWidth = 44

func (g *Game) desktopPlanning() bool {
	return runtime.GOOS != "android" && runtime.GOOS != "ios" && !g.collapsed() && g.shell.Snapshot().ActiveTab().ID() == hud.TabGlobalSession
}

func (g *Game) planningWidths() (int, int, int) {
	room := g.hudPreferredWidth() - 2*planningDividerWidth - 4*windowMargin
	left, right := g.planning.historyShare, g.planning.endChatShare
	if left == 0 {
		left = 1.0 / 3
	}
	if right == 0 {
		right = 2.0 / 3
	}
	first := int(math.Round(left * float64(room)))
	end := int(math.Round(right * float64(room)))
	first = max(180, min(first, room-360))
	end = max(first+180, min(end, room-180))
	return first, end - first, room - end
}

func (g *Game) resizePlanning(history bool, delta int) {
	left, chat, term := g.planningWidths()
	room := float64(left + chat + term)
	end := left + chat
	if history {
		left = max(180, min(left+delta, end-180))
	} else {
		end = max(left+180, min(end+delta, int(room)-180))
	}
	g.planning.historyShare = float64(left) / room
	g.planning.endChatShare = float64(end) / room
}

func (g *Game) focusPlanningHistory() {
	targets := g.bodyTargets()
	for i, target := range targets {
		if focusLabel(target.w) == "New session" {
			g.focusBody(targets, i)
			return
		}
	}
}

func (g *Game) globalSessionBody(_ hud.Tab) *widget.Container {
	if !g.desktopPlanning() {
		return g.planningChatBody()
	}
	if g.planning.page == "history" {
		g.planning.page = ""
	}
	chat := g.planningChatBody()
	left, middle, last := g.planningWidths()
	history := g.planningHistory(left)
	a, t := g.currentChatTerminal()
	var terminal widget.PreferredSizeLocateableWidget = planningColumn()
	if t != nil {
		terminal = g.chatTerminalWorkspace(a, t)
	}
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(5), widget.GridLayoutOpts.Spacing(windowMargin, 0), widget.GridLayoutOpts.Stretch([]bool{false, false, false, false, true}, []bool{true}))))
	first := g.chatDivider()
	g.planning.historyDivider = first.GetWidget()
	first.GetWidget().CustomData = "Resize sessions and chat"
	second := g.chatDivider()
	second.GetWidget().CustomData = "Resize chat and terminal"
	fixed := func(child widget.PreferredSizeLocateableWidget, width int) *boundedPreferredWidget {
		return &boundedPreferredWidget{child: child, fixed: true, maxWidth: func() int {
			return width
		}}
	}
	row.AddChild(fixed(history, left), first, fixed(chat, middle), second, fixed(terminal, last))
	return row
}
