//go:build gui

// Keeps the session title and its status in separate columns.
// The title remains the keyboard and controller activation target.
package gui

import (
	"fmt"
	"github.com/ebitenui/ebitenui/widget"
	"time"
)

func (g *Game) sessionRow(parent *widget.Container, title, status string, updated time.Time, width int, open func()) *widget.Button {
	row := widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{false, false}),
			widget.GridLayoutOpts.Spacing(8, 2),
			widget.GridLayoutOpts.Padding(&widget.Insets{Bottom: g.prefs.Font}),
		)),
	)
	parent.AddChild(row)
	slot := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(tabIconSize, 0)), widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	row.AddChild(slot)
	var icon widget.PreferredSizeLocateableWidget
	if status == "working" {
		icon = planningGear()
	} else {
		glyph := map[string]string{"done": "2705", "question": "2753", "error": "274c"}[status]
		if glyph != "" {
			icon = widget.NewGraphic(widget.GraphicOpts.Image(emojiIcon(glyph)))
		}
	}
	if icon != nil {
		icon.GetWidget().LayoutData = widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionCenter, VerticalPosition: widget.AnchorLayoutPositionCenter}
		slot.AddChild(icon)
	}
	room := max(48, width-64)
	title = wrapSelectorLabel(title, *g.formLabelFace, room)
	button := g.projectButton(row, title, open, widget.ButtonOpts.Text(title, g.formLabelFace, g.theme.ButtonTheme.TextColor), widget.ButtonOpts.TextPosition(widget.TextPositionStart, widget.TextPositionCenter))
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
	row.AddChild(widget.NewContainer(), stamp)
	return button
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
