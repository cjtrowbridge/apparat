//go:build gui

// Keeps the session title and its status in separate columns.
// The title remains the keyboard and controller activation target.
package gui

import (
	"fmt"
	"github.com/ebitenui/ebitenui/widget"
	"time"
)

func (g *Game) sessionRow(parent *widget.Container, title, status string, updated time.Time, width int, open func()) {
	row := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})), widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}), widget.GridLayoutOpts.Spacing(8, 0))))
	parent.AddChild(row)
	column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(2))))
	row.AddChild(column)
	room := max(48, width-64)
	title = wrapSelectorLabel(title, *g.formLabelFace, room)
	g.projectButton(column, title, open, widget.ButtonOpts.Text(title, g.formLabelFace, g.theme.ButtonTheme.TextColor), widget.ButtonOpts.TextPosition(widget.TextPositionStart, widget.TextPositionCenter), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	now := time.Now()
	stamp := widget.NewText(widget.TextOpts.Text(sessionUpdateLabel(updated, now), g.theme.ButtonTheme.TextFace, mutedTextColor), widget.TextOpts.MaxWidth(float64(room)))
	next := now.Add(time.Minute)
	stamp.GetWidget().OnUpdate = func(widget.HasWidget) {
		now := time.Now()
		if now.Before(next) {
			return
		}
		next = now.Add(time.Minute)
		label := sessionUpdateLabel(updated, now)
		if stamp.Label != label {
			stamp.Label = label
			parent.RequestRelayout()
		}
	}
	column.AddChild(stamp)
	if status == "working" {
		row.AddChild(planningGear())
		return
	}
	glyph := map[string]string{"done": "2705", "question": "2753", "error": "274c"}[status]
	if glyph != "" {
		row.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(emojiIcon(glyph)), widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{VerticalPosition: widget.GridLayoutPositionCenter}))))
	}
}

func sessionUpdateLabel(updated, now time.Time) string {
	if updated.IsZero() {
		return "Last Update: unknown"
	}
	age := now.Sub(updated)
	unit, interval := "minute", time.Minute
	if age >= 24*time.Hour {
		unit, interval = "day", 24*time.Hour
	} else if age >= time.Hour {
		unit, interval = "hour", time.Hour
	}
	relative := "just now"
	n := int(age / interval)
	if n > 0 {
		if n > 1 {
			unit += "s"
		}
		relative = fmt.Sprintf("%d %s ago", n, unit)
	}
	return fmt.Sprintf("Last Update: (%s) %s", relative, updated.Local().Format("2006-01-02-15-04-05"))
}
