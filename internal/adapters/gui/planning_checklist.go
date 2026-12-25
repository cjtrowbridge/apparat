//go:build gui

// Renders the global turn checklist with a single animated in-progress marker.
// Completed replies expose their progress through the same toggle in the HUD and action directory.
package gui

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var sendMarks = map[string]*ebiten.Image{}

func sendMark(mark string) *widget.Graphic {
	icon := sendMarks[mark]
	if icon == nil {
		icon = ebiten.NewImage(24, 24)
		switch mark {
		case "done":
			vector.FillRect(icon, 2, 2, 20, 20, color.RGBA{53, 149, 75, 255}, true)
			vector.StrokeLine(icon, 5, 12, 10, 17, 3, color.White, true)
			vector.StrokeLine(icon, 10, 17, 19, 7, 3, color.White, true)
		case "failed":
			red := color.RGBA{246, 85, 85, 255}
			vector.StrokeLine(icon, 5, 5, 19, 19, 4, red, true)
			vector.StrokeLine(icon, 5, 19, 19, 5, 4, red, true)
		default:
			vector.StrokeRect(icon, 4, 4, 16, 16, 2, mutedTextColor, true)
		}
		sendMarks[mark] = icon
	}
	return widget.NewGraphic(widget.GraphicOpts.Image(icon))
}
func (g *Game) sendChecklist(list *widget.Container, rows []sendRow) {
	list.RemoveChildren()
	for _, item := range rows {
		row := controlRow(list)
		mark, child := strings.CutPrefix(item.mark, "sub-")
		if child {
			row.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(24, 1))))
		}
		if mark == "active" {
			row.AddChild(planningGear())
		} else {
			row.AddChild(sendMark(mark))
		}
		width := max(48, g.chatBubbleWidth()-32)
		if child {
			width = max(48, width-24)
		}
		label := wrapSelectorLabel(item.text, *g.theme.ButtonTheme.TextFace, width)
		row.AddChild(widget.NewText(widget.TextOpts.Text(label, g.theme.ButtonTheme.TextFace, color.White), widget.TextOpts.MaxWidth(float64(width))))
	}
}
func (g *Game) progressToggle(s *planningSession, turn string) (string, func()) {
	label := "Show progress"
	if s.expandedProgress == turn {
		label = "Hide progress"
	}
	return label, func() {
		g.planning.bubbles.pinnedID = ""
		if s.expandedProgress == turn {
			s.expandedProgress = ""
		} else {
			s.expandedProgress = turn
		}
		g.layoutDirty = true
	}
}
func (g *Game) progressActions(add registerAction, index int, s *planningSession) {
	for i, t := range s.Turns {
		if t.Reply == "" {
			continue
		}
		label, toggle := g.progressToggle(s, t.ID)
		operation := "show"
		if s.expandedProgress == t.ID {
			operation = "hide"
		}
		add("planning-progress", s.ID+"/"+t.ID, operation, label, fmt.Sprintf("Global chat / %s / Message %d / %s", s.Description, i+1, label), func() {
			g.selectTab(index, nil)
			toggle()
		})
	}
}
func (g *Game) statusBox(parent *widget.Container, title string) *widget.Container {
	box := widget.NewContainer(widget.ContainerOpts.BackgroundImage(tableBorderImage(panelColor)), widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)), widget.RowLayoutOpts.Spacing(6))))
	box.AddChild(widget.NewText(widget.TextOpts.Text(title, g.formLabelFace, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(float64(max(80, g.chatBubbleWidth()-16)))))
	parent.AddChild(box)
	return box
}

func (g *Game) globalTurnProgress(parent *widget.Container, s *planningSession, t domain.ChatTurn) {
	pending := t.Reply == "" && t.Stopped == ""
	obs := domain.PlanningProgress{}
	if pending {
		obs = s.progress
	}
	if t.Reply != "" {
		if s.expandedProgress != t.ID {
			var recoveries []sendRow
			for _, step := range t.Steps {
				note := step.RecoveryNote()
				if note != "" {
					recoveries = append(recoveries, sendRow{"done", note})
				}
			}
			if len(recoveries) > 0 {
				list := planningColumn()
				g.sendChecklist(list, recoveries)
				g.statusBox(parent, "Current Request Status").AddChild(list)
			}
			return
		}
	}
	list := planningColumn()
	paint := func(stage string) {
		rows := sendProgress(t, s.acknowledged, s.syncReason, obs, stage)
		_, pane := g.currentChatTerminal()
		wait := s.TerminalWait()
		if t.ID == s.Pending() && wait != nil && !wait.Observe && !wait.Dispatched && pane != nil && pane.permission == "always-ask" && !g.allowsExact(pane, wait) && pane.handled != wait.Job && pane.tracking != wait.Job && len(rows) >= 2 {
			rows[len(rows)-2].text = "Waiting for your approval."
		}
		rows = hostChecklistRows(rows, t, s.checks)
		if t.Stopped != "" {
			g.sendChecklist(list, rows[:len(rows)-1])
			row := controlRow(list)
			row.AddChild(sendMark("failed"))
			g.chatBubble(row, rows[len(rows)-1].text, false, false, bubbleDetail{id: s.ID + "/" + t.ID, steps: t.Measurements()})
			return
		}
		g.sendChecklist(list, rows)
	}
	job := t.PendingJob()
	if job != "" {
		p := &g.preview
		p.updateChecklist = paint
		p.lastChecklistStage = "initial"
		g.attachChatPreview(parent, job, nil, "")
	} else {
		paint("")
	}
	g.statusBox(parent, "Current Request Status").AddChild(list)
}

func (g *Game) sendChecklistFailure(parent *widget.Container, reason string) {
	list := planningColumn()
	g.sendChecklist(list, []sendRow{{"failed", "This device could not save your message. " + reason + " Your draft is still here."}})
	g.statusBox(parent, "Current Request Status").AddChild(list)
}
