//go:build gui

// Overlays the jump control on the transcript viewport and styles tool requests as literal text.
// Visibility follows the existing scroll position without rebuilding the composer or stealing focus.
package gui

import (
	"encoding/json"
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"image/color"
	"strings"
)

func (g *Game) chatTranscript(p *widget.ScrollContainer) widget.PreferredSizeLocateableWidget {
	selection := &g.planning.bubbles
	if selection.focus != nil {
		p.ScrollTop = selection.top
	}
	layer := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	p.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	layer.AddChild(p)
	b := g.projectButton(layer, "↓", func() {
		p.ScrollTop = 1
	}, widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(44, 44), widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionCenter, VerticalPosition: widget.AnchorLayoutPositionEnd, Padding: &widget.Insets{Bottom: 4}})))
	b.GetWidget().CustomData = "Jump to bottom"
	b.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
	g.planning.jumpPane = p
	g.planning.jumpButton = b
	return layer
}

func (g *Game) chatAboveBottom() bool {
	p := g.planning.jumpPane
	return p != nil && p.ViewRect().Dy() > 0 && float64(p.ContentRect().Dy()-p.ViewRect().Dy())*(1-p.ScrollTop) > 1
}
func (g *Game) updateChatJump() {
	b := g.planning.jumpButton
	if b == nil {
		return
	}
	state := widget.Visibility_Hide_Blocking
	if g.chatAboveBottom() {
		state = widget.Visibility_Show
	}
	if b.GetWidget().GetVisibility() != state {
		// The scroll content owns a blocking input layer underneath this overlay.
		b.GetWidget().ElevateLayer = state == widget.Visibility_Show
		b.GetWidget().SetVisibility(state)
	}
}

// Decode the arguments once at the transcript boundary. Approval bodies are already literal.
func toolCallText(name, raw string) (string, string, string) {
	if !json.Valid([]byte(raw)) {
		return "", name, raw
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	start, _ := dec.Token()
	if start != json.Delim('{') {
		return "", name, raw
	}
	var fields []string
	var command, explanation string
	seen := map[string]bool{}
	for dec.More() {
		key, _ := dec.Token()
		k := key.(string)
		var encoded json.RawMessage
		err := dec.Decode(&encoded)
		if err != nil || seen[k] {
			return "", name, raw
		}
		var v string
		if len(encoded) > 0 && encoded[0] == '"' {
			_ = json.Unmarshal(encoded, &v)
		} else {
			v = string(encoded)
		}
		seen[k] = true
		if k == "explanation" {
			explanation = v
		} else if name == "terminal_command" && k == "command" {
			command = v
		} else {
			fields = append(fields, k+" = "+v)
		}
	}

	if seen["command"] && command != "" {
		if len(fields) > 0 {
			name += " · " + strings.Join(fields, ", ")
		}
		return explanation, name, command
	}
	return explanation, name, strings.Join(fields, "\n")
}

func (g *Game) toolBlock(reason, label, body string, width int) *widget.Container {
	c := widget.NewContainer(widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(color.Black)), widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)), widget.RowLayoutOpts.Spacing(4))))
	if reason != "" {
		c.AddChild(widget.NewText(widget.TextOpts.Text(reason, g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(float64(max(48, width-16)))))
	}
	c.AddChild(g.formLabel("Tool Call"))
	face := mdStyle{mono: true, size: float64(max(14, g.prefs.Font))}.face()
	ink := color.NRGBA{R: 72, G: 255, B: 116, A: 255}
	for _, line := range []string{label, body} {
		c.AddChild(widget.NewText(widget.TextOpts.Text(line, &face, ink), widget.TextOpts.MaxWidth(float64(max(48, width-16)))))
	}
	return c
}

func (g *Game) toolTakeaway(block *widget.Container, note string) {
	if note == "" {
		return
	}
	block.AddChild(g.formLabel("Takeaway"), widget.NewText(widget.TextOpts.Text(note, g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(float64(max(48, g.chatBubbleWidth()-16)))))
}

func (g *Game) chatInput(parent *widget.Container, label, sendLabel string, draft *string) (*documentSurface, *widget.Button) {
	row := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})), widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}), widget.GridLayoutOpts.Spacing(8, 0))))
	parent.AddChild(row)
	field := g.multilineInput(row, label, draft)
	size := 2 * pttRadius
	send := g.projectButton(row, sendLabel, func() {
		field.submit()
	},
		widget.ButtonOpts.Image(chatSendImage()),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(size, size), widget.WidgetOpts.LayoutData(widget.GridLayoutData{MaxHeight: size, VerticalPosition: widget.GridLayoutPositionCenter})))
	return field, send
}

// Preserve the visible line of a message when a rebuild rewraps text or changes the height of earlier rows.
type chatReadingPosition struct {
	message string
	offset  int
	y       int
}

func (g *Game) prepareScrollRebuild() {
	g.resetTables()
	defer g.bubbleText.reset()
	g.reading = chatReadingPosition{}
	p := g.planning.jumpPane
	if p == nil || p.ScrollTop <= 0 || !g.chatAboveBottom() || g.actions.mode != "" {
		return
	}
	view := p.ViewRect()
	for _, passage := range g.bubbleText.views {
		if passage.tools == nil || passage.layout == nil || !passage.view.Rect.Overlaps(view) {
			continue
		}
		for _, run := range passage.layout.runs {
			y := passage.view.Rect.Min.Y + int(run.y)
			if run.value != "" && y+int(run.style.size*1.35) > view.Min.Y && y < view.Max.Y {
				g.reading = chatReadingPosition{passage.tools.info.id, run.start, y - view.Min.Y}
				return
			}
		}
	}
}

func (g *Game) restoreChatReadingPosition() {
	anchor := g.reading
	if anchor.message == "" {
		return
	}
	g.reading = chatReadingPosition{}
	p := g.planning.jumpPane
	if p == nil || p.ScrollTop >= 1 || g.actions.mode != "" {
		return
	}
	for _, passage := range g.bubbleText.views {
		if passage.tools == nil || passage.tools.info.id != anchor.message || passage.layout == nil {
			continue
		}
		for _, run := range passage.layout.runs {
			if anchor.offset >= run.start && anchor.offset < run.start+len(run.value) {
				delta := passage.view.Rect.Min.Y + int(run.y) - p.ViewRect().Min.Y - anchor.y
				moveBodyScroll(p, -float64(delta))
				return
			}
		}
	}
}

// A short Global review already scrolls. Keep the exact command immediately
// above its decision buttons so the outer pane can reveal both together.
func (g *Game) showApprovalTool(c *widget.Container, a modelAddress, block *widget.Container) {
	if a.project == "" && !g.desktopPlanning() && g.height < 590 {
		c.AddChild(block)
		return
	}
	command := planningColumn()
	command.AddChild(block)
	pane := g.planningScroll(command)
	pane.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true, MaxHeight: max(48, g.height/7)}
	c.AddChild(pane)
}
