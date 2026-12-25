//go:build gui

// Reveals actions for a single conversation bubble and presents its per-call counters.
// Copy uses the original message, independently of wrapping and display typography.
package gui

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"maps"
	"slices"
	"strings"
	"time"
)

type bubbleDetail struct {
	fork     func()
	progress string
	toggle   func()
	job      string
	id       string
	user     bool
	steps    []domain.ChatMeasurement
}
type bubbleTools struct {
	play       *widget.Button
	speak      func()
	row        *widget.Container
	info       bubbleDetail
	copy, open func()
	passage    *selectablePassage
}

// Each scope owns its information page. Keep measurements, never callbacks
// into a detached transcript. Resolve the message again on the first return.
type bubbleInspector struct {
	bubbleDetail
	top       float64
	returning bool
}

func (i *bubbleInspector) resume(previous bubbleSelection) bubbleSelection {
	var selection bubbleSelection
	if i.returning {
		selection.restoreID, selection.pinnedID, selection.top = i.id, i.id, i.top
	} else if previous.pinned && previous.current != nil && previous.current.info.id == previous.pinnedID {
		// A refresh can immediately follow Back. Keep only the stable ID,
		// leaving focus and scrolling to the normal redraw path.
		selection.pinnedID = previous.pinnedID
	}
	*i = bubbleInspector{}
	return selection
}

type bubbleSelection struct {
	restoreID string
	pinnedID  string
	top       float64
	focus     *widget.Button
	current   *bubbleTools
	pinned    bool
}

func (s *bubbleSelection) show(next *bubbleTools, pin bool) {
	if next == nil || next.info.id != s.pinnedID {
		s.pinnedID = ""
	}
	if s.current != nil && s.current != next {
		s.current.row.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
	}
	s.current = next
	s.pinned = pin
	if next != nil {
		next.row.GetWidget().SetVisibility(widget.Visibility_Show)
	}
}

func (g *Game) bubbleControls(b *widget.Container, source string, width int, user, waiting bool, detail bubbleDetail) {
	detail.user = user
	if user {
		detail.id += "/user"
	} else {
		detail.id += "/reply"
	}
	tools := &bubbleTools{info: detail, copy: func() {
		g.copyDocument(source)
	}}
	tools.open = func() {
		page := bubbleInspector{bubbleDetail: bubbleDetail{id: detail.id, steps: detail.steps, user: detail.user}}
		pane := g.planning.jumpPane
		if pane != nil {
			page.top = pane.ScrollTop
		}
		if g.inWorkspace() {
			g.projects.workspace.info = page
			g.projects.workspace.mode = "bubble-info"
			g.layoutDirty = true
			return
		}
		g.planning.info = page
		g.planningPage("bubble-info")
	}
	selectBubble := func() {
		if g.bodySelectionSuppressed() {
			return
		}
		s := &g.planning.bubbles
		if s.current == tools && s.pinned {
			s.show(nil, false)
		} else {
			s.show(tools, true)
		}
	}
	color := panelColor
	if user {
		color = activeTabColor
	}
	skin := tabButtonImage()
	skin.Idle = uiimage.NewNineSliceColor(color)
	label := ""
	if waiting {
		label = wrapSelectorLabel(source, *g.theme.ButtonTheme.TextFace, width-24)
	}
	face := widget.NewButton(widget.ButtonOpts.Text(label, g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor), widget.ButtonOpts.TextPadding(&widget.Insets{}), widget.ButtonOpts.Image(skin), widget.ButtonOpts.TextPosition(widget.TextPositionStart, widget.TextPositionCenter), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
		selectBubble()
	}))
	if waiting && detail.job != "" {
		g.attachChatPreview(b, detail.job, face, label)
	}
	content := controlRow(b)
	if waiting {
		content.AddChild(planningGear(), face)
	} else {
		face.GetWidget().CustomData = source
		view := &markdownButton{face, layoutMarkdown(source, width, g.prefs.Font)}
		tools.passage = &selectablePassage{view: view.GetWidget(), layout: view.layout, tools: tools}
		g.bubbleText.views = append(g.bubbleText.views, tools.passage)
		content.AddChild(view)
	}
	tools.row = planningColumn()
	b.AddChild(tools.row)
	buttons := controlRow(tools.row)
	information := g.planningIcon("2139", "Message information", tools.open)
	buttons.AddChild(g.planningIcon("1f4cb", "Copy message", tools.copy), information)
	g.messageSpeechButton(buttons, tools, source)
	if detail.toggle != nil {
		g.projectButton(tools.row, detail.progress, detail.toggle)
	}
	if detail.fork != nil {
		g.projectButton(tools.row, "Fork here", detail.fork)
	}
	p := tools.passage
	if p != nil {
		p.row = tools.row
		p.copy = g.projectButton(buttons, "Copy selection", func() {
			g.copyDocument(p.selected())
		})
		p.copy.GetWidget().SetVisibility(widget.Visibility_Hide)
	}
	tools.row.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
	selection := &g.planning.bubbles
	if selection.restoreID == detail.id {
		selection.focus = information
		selection.show(tools, true)
	} else if selection.pinnedID == detail.id || tools.play != nil && g.planning.speech.id == detail.id {
		g.planning.bubbles.show(tools, true)
	}
	b.GetWidget().CursorEnterEvent.AddHandler(func(any) {
		s := &g.planning.bubbles
		if s.current != tools && g.bubbleText.active == nil {
			s.show(tools, false)
		}
	})
	b.GetWidget().CursorExitEvent.AddHandler(func(any) {
		s := &g.planning.bubbles
		if s.current == tools && !s.pinned {
			s.show(nil, false)
		}
	})
}

func (g *Game) bubbleActions(add registerAction) {
	t := g.planning.bubbles.current
	if t == nil {
		return
	}
	global := g.shell.Snapshot().ActiveTab().ID() == hud.TabGlobalSession && g.planning.page == "" && g.planning.current != nil && strings.HasPrefix(t.info.id, g.planning.current.ID+"/")
	w := &g.projects.workspace
	project := g.inWorkspace() && w.mode == "conversation" && strings.HasPrefix(t.info.id, w.id+"/"+w.thread+"/")
	if global || project {
		if t.info.fork != nil {
			add("chat-message", t.info.id, "fork", "Fork here", "Chat / Selected reply / Fork here", t.info.fork)
		}
		add("chat-message", t.info.id, "copy", "Copy message", "Chat / Selected message / Copy", t.copy)
		g.messageSpeechAction(t, add)
		p := t.passage
		if p != nil && p.selected() != "" {
			add("chat-message", t.info.id, "copy-selection", "Copy selection", "Chat / Selected message / Copy selection", func() {
				g.copyDocument(p.selected())
			})
		}
		add("chat-message", t.info.id, "info", "Message information", "Chat / Selected message / Information", t.open)
	}
}

func (g *Game) bubbleTable(c *widget.Container, info bubbleDetail) {
	width := int(g.detailTextMaxWidth())
	if g.desktopPlanning() {
		_, pane, _ := g.planningWidths()
		width = min(width, pane-scrollbarGutter-16)
	}
	wrap := func(value string, limit int) *widget.Text {
		return g.detailText(wrapSelectorLabel(value, *g.theme.ButtonTheme.TextFace, limit))
	}
	line := func(value string) *widget.Text {
		return wrap(value, width)
	}
	c.AddChild(line("Message information"))
	if info.user && len(info.steps) == 0 {
		c.AddChild(line("No inference measurements have been recorded for this prompt."))
		return
	}
	if len(info.steps) == 0 {
		c.AddChild(line("No inference measurements were recorded for this reply."))
		return
	}
	for _, s := range info.steps {
		c.AddChild(line(fmt.Sprintf("Model call %d · %s", s.Step, s.Finish)))
		m := s.Metrics
		if len(m) == 0 {
			c.AddChild(line("No provider measurements recorded."))
			continue
		}
		grid := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Spacing(12, 4))))
		c.AddChild(grid)
		row := func(k, v string) {
			cell := min(320, (width-12)/2)
			key := wrapSelectorLabel(k, *g.formLabelFace, cell)
			txt := widget.NewText(widget.TextOpts.Text(key, g.formLabelFace, mutedTextColor))
			grid.AddChild(txt, wrap(v, cell))
		}
		for _, k := range []string{"prompt_eval", "eval"} {
			count, ok := m[k+"_count"]
			if k == "prompt_eval" {
				count = max(0, count-m["prompt_eval_cached_count"])
			}
			ns := m[k+"_duration"]
			if ok && ns > 0 {
				title := "Eval"
				if k == "prompt_eval" {
					title = "Prefill"
				}
				row(title+" tok/s", fmt.Sprintf("%.2f", count*1e9/ns))
			}
		}
		for _, k := range slices.Sorted(maps.Keys(m)) {
			v := fmt.Sprintf("%g", m[k])
			if strings.HasSuffix(k, "_duration") {
				v = time.Duration(m[k]).String()
			}
			row(strings.ReplaceAll(k, "_", " "), v)
		}
	}
}
