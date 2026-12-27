//go:build gui

// Keeps the active line editor and detail viewport stable when a HUD layout changes.
// TextInput owns the caret and selection, including selections within a line.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"image"
	"sort"
	"strings"
)

type workspaceLayout struct {
	terminalHeader rememberedScroll
	chatBubbles    *widget.Container
	viewport       *widget.ScrollContainer
	top            float64
	mode, path     string
	chatThread     string
	folders        map[string]float64
}

func (l *workspaceLayout) begin() {
	l.chatBubbles = nil
	if l.viewport != nil {
		l.top = l.viewport.ScrollTop
		if l.mode == "files" {
			if l.folders == nil {
				l.folders = map[string]float64{}
			}
			l.folders[l.path] = l.top
		}
		l.viewport = nil
	}
}

func (g *Game) restoreWorkspaceScroll(scroll *widget.ScrollContainer, tab hud.Tab) {
	w := &g.projects.workspace
	i := g.selectedSectionIndex(tab)
	if tab.ID() != hud.TabProjects || w.id == "" || i < 0 || tab.Sections[i].ProjectID != w.id || g.projects.pending != nil {
		return
	}
	l := &w.layout
	key := w.path
	if w.mode != "conversation" {
		l.chatThread = ""
	}
	if w.mode == "files" {
		key = w.dir
		scroll.ScrollTop = l.folders[key]
	} else if w.mode == l.mode && key == l.path {
		scroll.ScrollTop = l.top
	}
	l.viewport = scroll
	l.mode, l.path = w.mode, key
}

func (g *Game) finishWorkspaceLayout() {
	w := &g.projects.workspace
	if w.surface != nil && (!g.inWorkspace() || w.mode != "file") {
		w.surface.ime.Cancel()
	}
}

func (g *Game) workspaceChatPane(scroll *widget.ScrollContainer, header *widget.Container) widget.PreferredSizeLocateableWidget {
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true, false}))), widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(g.detailLayoutData())))
	a, t := g.currentChatTerminal()
	scroll.GetWidget().LayoutData = widget.GridLayoutData{MaxHeight: 0}
	l := &g.projects.workspace.layout
	// Keep one scroll owner for project navigation and messages when a fixed
	// header would squeeze the transcript. Only the active composer stays pinned
	// at keyboard height, with a separate space for the microphone.
	compact := t != nil && l.chatBubbles != nil && (g.collapsed() || g.height < 780)
	short := compact && g.height < 660
	if short {
		g.chatOptions(header, a, t)
		g.attachRunButton(header)
	}
	if t != nil && l.chatBubbles != nil {
		g.chatViewButtons(header, t)
	}
	if compact && t.view == "" {
		thread := g.projects.workspace.thread
		scroll.ScrollTop = l.top
		if l.chatThread != thread {
			scroll.ScrollTop = 1
			l.chatThread = thread
		}
		header.AddChild(l.chatBubbles)
		l.viewport = scroll
		box.AddChild(g.chatTranscript(scroll))
	} else if t != nil && l.chatBubbles != nil {
		box = widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(g.detailLayoutData())), widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}))))
		pane := g.planningScroll(l.chatBubbles)
		pane.ScrollTop = l.top
		l.viewport = pane
		var navigation widget.PreferredSizeLocateableWidget = header
		if compact {
			scroll.GetWidget().LayoutData = widget.GridLayoutData{MaxHeight: g.terminalBarHeight(6)}
			scroll.ScrollTop = 1
			l.terminalHeader.restore(a.session, scroll, g)
			navigation = scroll
		}
		box.AddChild(navigation, g.chatWorkspace(pane, a, t))
	} else {
		box.AddChild(g.chatTranscript(scroll))
	}
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	w := &g.projects.workspace
	if t != nil {
		if short {
			g.approvalControls(header, a, t)
		} else {
			g.approvalControls(c, a, t)
		}
	}
	postLabel := "Post locally"
	if strings.HasPrefix(w.id, "worker-") {
		postLabel = "Post to project"
	}
	if w.agentThread {
		postLabel = "Send"
	}
	field, post := g.chatInput(c, "Message", postLabel, &w.message)
	w.composer = field
	if w.attachment != "" {
		c.AddChild(g.detailText(w.attachmentLabel))
	}
	canSend := func() bool {
		return g.projects.pending == nil && g.chatModelReady() && !(w.agentThread && len(w.choices) > 0 && w.choices[len(w.choices)-1].State == "pending")
	}
	field.submit = func() {
		if !field.currentDraftEditor() || w.mode != "conversation" {
			return
		}
		if w.agentThread && (g.controlPendingChat(a) || g.contextMeterOverflow()) {
			return
		}
		if !canSend() || strings.TrimSpace(w.message) == "" {
			return
		}
		w.argument = w.message
		action := "post"
		if w.attachment != "" {
			action = "post-with-run"
		}
		g.workspaceRequest(action)
	}
	if !short {
		g.attachRunButton(g.chatComposerButtons(c, a, t))
	}
	post.GetWidget().Disabled = !canSend()
	if w.agentThread {
		g.planning.meter.column = box.GetWidget()
		g.planning.meter.transcript = scroll.GetWidget()
		if l.viewport != nil {
			g.planning.meter.transcript = l.viewport.GetWidget()
		}
		g.bindComposer(a, post, &w.message, canSend, field.submit)
	}
	if short {
		box.AddChild(g.shortChatComposer(c))
	} else {
		box.AddChild(c)
	}
	return boundPreferredWidth(box, g.detailPanePreferredWidth)
}

func (g *Game) attachRunButton(parent *widget.Container) {
	w := &g.projects.workspace
	project, thread := w.id, w.thread
	button := g.projectButton(parent, "Attach a run", func() {
		g.openRunPicker(project, thread)
	})
	button.GetWidget().Disabled = !g.canAttachRun(project, thread)
}

func (g *Game) canAttachRun(project, thread string) bool {
	w := &g.projects.workspace
	return g.inWorkspace() && g.projects.pending == nil && g.projects.withdrawnProject != project &&
		w.mode == "conversation" && w.id == project && w.thread == thread
}

func (g *Game) openRunPicker(project, thread string) {
	if g.canAttachRun(project, thread) {
		g.workspaceGo("attachments", "runs")
	}
}

func (g *Game) clampBodyScroll() {
	for _, pane := range g.verticalScrolls {
		moveBodyScroll(pane, 0)
	}
}

func (g *Game) workspaceRow(c *widget.Container, label string, click func()) {
	width := g.detailPanePreferredWidth() - 68
	switch g.projects.workspace.mode {
	case "tasks", "runs", "attachments":
		// Run rows can stop beside the floating microphone at any scroll offset.
		const inset = 2 * pttRadius
		width -= inset
		row := widget.NewContainer(
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Padding(&widget.Insets{Right: inset}),
			)),
		)
		c.AddChild(row)
		c = row
	}
	label = wrapSelectorLabel(label, *g.theme.ButtonTheme.TextFace, max(80, width))
	c.AddChild(widget.NewButton(widget.ButtonOpts.Text(label, g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor),
		widget.ButtonOpts.TextPosition(widget.TextPositionStart, widget.TextPositionCenter), widget.ButtonOpts.Image(g.theme.ButtonTheme.Image),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, 44), widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
			if !g.bodySelectionSuppressed() && g.projects.pending == nil {
				click()
			}
		})))
}
func (g *Game) workspaceNavButton(c *widget.Container, label, icon string, active bool, click func()) {
	images := tabButtonImage()
	if active {
		images.Idle = images.Pressed
	}
	button := widget.NewButton(widget.ButtonOpts.TextAndImage(label, g.theme.ButtonTheme.TextFace, &widget.GraphicImage{Idle: emojiIcon(icon)}, g.theme.ButtonTheme.TextColor), widget.ButtonOpts.TextPadding(&widget.Insets{Left: 8, Right: 8}), widget.ButtonOpts.Image(images), widget.ButtonOpts.GraphicPadding(widget.Insets{Right: 8}), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(44, 44)), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
		if !g.bodySelectionSuppressed() && g.projects.pending == nil {
			click()
		}
	}))
	button.GetWidget().SetTheme(&widget.Theme{})
	c.AddChild(button)
}

func reattachEditor(editor *widget.TextInput) {
	// AddChild installs these four parent forwarding handlers on every attachment.
	// This input has no application subscriptions on those events.
	v := editor.GetWidget()
	v.FocusEvent = &event.Event{}
	v.ContextMenuEvent = &event.Event{}
	v.ToolTipEvent = &event.Event{}
	v.DragAndDropEvent = &event.Event{}
}

// Keep both ends of a long project address visible in one heading line.
func (g *Game) projectChatTitle(title string) string {
	fits := func(value string) bool {
		width, _ := text.Measure(value, *g.pageTitleFace, 0)
		return width <= float64(g.hudPreferredWidth()-2*windowMargin)
	}
	if fits(title) {
		return title
	}
	r := []rune(title)
	short := func(n int) string {
		return string(r[:(n+1)/2]) + "…" + string(r[len(r)-n/2:])
	}
	n := sort.Search(len(r), func(i int) bool {
		return !fits(short(i + 1))
	})
	return short(n)
}

// Each toolbar needs a full tap target while the keyboard is open.
// Leave the remaining height to the live shell and the pinned composer.
func (g *Game) terminalBarHeight(divisor int) int {
	return max(56, min(g.height/divisor, (g.height-335)/2))
}

func (g *Game) terminalPaneWidth(a modelAddress, pane *chatTerminalPane) int {
	if g.desktopPlanning() {
		_, _, width := g.planningWidths()
		return max(44, width-scrollbarGutter)
	}
	width := g.chatSplitAvailable(a)
	if pane.view == "split" {
		width -= g.chatSplitWidth(width, pane) + planningDividerWidth + 2*windowMargin
	}
	return max(44, width-scrollbarGutter)
}

func (g *Game) terminalHeading(a modelAddress, pane *chatTerminalPane) *widget.Text {
	host := pane.host
	if a.project != "" {
		host = "Project checkout"
		for _, project := range g.projects.rows {
			if project.ID == a.project {
				host = project.Name
				if project.RemoteHost != "" {
					host = project.RemoteHost + "://" + host
				}
				break
			}
		}
	} else if host == "" {
		host = "This device · local clone directory"
	}
	if pane.environment != "" {
		host += " · " + pane.environment
	}
	return g.chatTerminalLabel(a, pane, host)
}

func (g *Game) shortChatComposer(c *widget.Container) *widget.Container {
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Spacing(8, 0), widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}))))
	row.AddChild(c)
	g.chatPTTSlot(row)
	return row
}

// Android landscape can leave only 102 logical pixels above the IME.
// Resolve the editor against the rebuilt body first, so a removed terminal,
// revoked checkout or replaced draft cannot keep input through a resize.
func (g *Game) fitChatKeyboard(root *widget.Container, body widget.PreferredSizeLocateableWidget, old widget.Focuser) (*widget.Container, widget.PreferredSizeLocateableWidget) {
	field, ok := old.(*widget.TextInput)
	if !ok || !g.runtimeInfo.CanvasFitsKeyboard || g.height >= 280 || g.width <= g.height {
		return root, body
	}
	a, t := g.currentChatTerminal()
	if t == nil || t.permissionPage || g.modelPageOpen() {
		return root, body
	}
	var targets []focusTarget
	collectTargets(body, &targets)
	found := false
	for _, target := range targets {
		if target.w.GetWidget() == field.GetWidget() {
			found = true
			break
		}
	}
	if !found {
		return root, body
	}
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(3),
		widget.GridLayoutOpts.Stretch([]bool{true, false, false}, []bool{true}),
		widget.GridLayoutOpts.Spacing(bodyGap, 0),
		widget.GridLayoutOpts.Padding(&widget.Insets{Left: windowMargin, Right: windowMargin}),
	)))
	switch e := field.GetWidget().CustomData.(type) {
	case *chatTerminalSurface:
		if t.surface != e || !e.currentInput() {
			return root, body
		}
		g.bubbleText.reset()
		reattachEditor(field)
		row.AddChild(e)
		tools := planningColumn()
		row.AddChild(tools)
		e.output = g.bindOutput(t.liveTarget(a), e.GetWidget(), tools, e.output.size, e)
		g.projectButton(tools, "Paste", e.paste)
		if g.globalField != nil {
			g.globalField.GetWidget().Rect = image.Rectangle{}
		}
	case *documentSurface:
		if e.draft != g.composerDraft(a) || !e.currentDraftEditor() || g.planning.composerAction == nil {
			return root, body
		}
		g.bubbleText.reset()
		reattachEditor(field)
		row.AddChild(e, g.planning.composerButton)
	default:
		return root, body
	}
	g.chatPTTSlot(row)
	g.planning.modelButton = nil
	g.planning.jumpButton, g.planning.jumpPane = nil, nil
	g.verticalScrolls, g.divider, g.planning.divider = nil, nil, nil
	// Keep button identities for a keyboard return to the strip during IME dismissal.
	g.tabScroll, g.tabButtonCount, g.tabStripContentWidth = nil, 0, 0
	return row, row
}
