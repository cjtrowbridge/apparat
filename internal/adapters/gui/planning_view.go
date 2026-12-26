//go:build gui

// Builds the planning history, session toolbar and fixed prompt around a scrollable transcript.
// The rotating indicator distinguishes a locally staged turn from an acknowledged submission.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/domain"
	"slices"
	"sort"
	"strings"
	"time"

	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func planningColumn() *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(bodyGap))))
}

func (g *Game) planningScroll(content widget.PreferredSizeLocateableWidget) *widget.ScrollContainer {
	pane := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(createScrollContainerImage()), widget.ScrollContainerOpts.StretchContentWidth(), widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{MaxHeight: 0})))
	bounded, ok := content.(*boundedPreferredWidget)
	if ok {
		pane.GetWidget().CustomData = bounded
	}
	g.registerVerticalScroll(pane)
	return pane
}

func (g *Game) planningIcon(icon, label string, fn func()) *widget.Button {
	b := g.hudIcon(icon, fn)
	b.GetWidget().CustomData = label
	return b
}

func (g *Game) planningTitle(title string, width int) string {
	face := *g.theme.ButtonTheme.TextFace
	size, _ := text.Measure(title, face, 0)
	if size <= float64(width) {
		return title
	}
	runes := []rune(title)
	end := sort.Search(len(runes), func(i int) bool {
		w, _ := text.Measure(string(runes[:i+1])+"...", face, 0)
		return w > float64(width)
	})
	return string(runes[:end]) + "..."
}

func (g *Game) planningHeader(s *planningSession) *widget.Container {
	bar := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, 44), widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	left := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionHorizontal), widget.RowLayoutOpts.Spacing(8))))
	if !g.desktopPlanning() {
		left.AddChild(g.planningIcon("1f519", "Back to sessions", g.planningBack), g.planningIcon("2795", "New session", g.newPlanning))
	}
	room := g.hudPreferredWidth() - 2*(48+8+48+8)
	if g.desktopPlanning() {
		_, width, _ := g.planningWidths()
		room = width - 104
	}
	title := g.planningTitle(s.Description, max(1, room))
	label := widget.NewText(widget.TextOpts.Text(title, g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor.Idle), widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionCenter, VerticalPosition: widget.AnchorLayoutPositionCenter})))
	edit := g.planningIcon("270f", "Edit session title", func() {
		if g.planning.current == s && g.planning.page == "" {
			g.planningPage("rename")
		}
	})
	edit.GetWidget().LayoutData = widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionEnd}
	bar.AddChild(left, label, edit)
	return bar
}

func (g *Game) planningHistory(width int) *widget.Container {
	p := &g.planning
	body := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}))))
	head := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionHorizontal), widget.RowLayoutOpts.Spacing(bodyGap))))
	head.AddChild(g.planningIcon("2795", "New session", g.newPlanning), g.detailText("Session history"))
	list := planningColumn()
	message, busy := g.planningReadStatus(true)
	g.projectButton(list, "Refresh", g.refreshHistory)
	g.historyMessage(list, message, busy, width-40)
	for _, draft := range g.planningDrafts() {
		label := draftKey{id: draft.ID}.title()
		g.sessionRow(list, label, "", draft.Started, width-32, func() {
			g.resumePlanningDraft(draft)
		})
	}
	for i := len(p.sessions) - 1; i >= 0; i-- {
		session := p.sessions[i]

		status := session.Status
		if status == "" {
			status = session.SessionStatus()
		}
		button := g.sessionRow(list, session.Description, status, session.LastUpdate(), width-32, func() {
			if slices.Contains(p.sessions, session) {
				g.openPlanning(session)
			}
		})
		if g.desktopPlanning() && session.ID == p.current.ID {
			button.ToggleMode = true
			button.SetState(widget.WidgetChecked)
		}
	}
	pane := g.planningScroll(list)
	if g.desktopPlanning() {
		if p.historyPane != nil {
			pane.ScrollTop = p.historyPane.ScrollTop
		}
	}
	p.historyPane = pane
	body.AddChild(head, pane)
	return body
}

func (g *Game) planningChatBody() *widget.Container {
	p := &g.planning
	if p.current == nil {
		g.newPlanning()
	}
	s := p.current
	if s == nil {
		return planningColumn()
	}
	if p.page == "bubble-info" {
		c := planningColumn()
		back := g.planningIcon("1f519", "Back to conversation", g.planningBack)
		g.bubbleTable(c, p.info.bubbleDetail)
		page := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}))))
		page.AddChild(back, g.planningScroll(c))
		return g.globalChatDetail(s, page)
	}
	if p.page == "model-picker" {
		return g.globalModelPage(s)
	}
	if p.page == "history" {
		return g.planningHistory(g.hudPreferredWidth())
	}
	if p.page == "rename" {
		body := planningColumn()
		body.AddChild(g.planningIcon("1f519", "Back to conversation", g.planningBack), g.detailText("Edit session title"))
		field := g.projectField(body, "Title", &p.title)
		p.saveTitle = g.projectButton(body, "Save title", func() {
			if p.current != s || p.page != "rename" {
				return
			}
			title := strings.TrimSpace(p.title)
			if title == "" || len(title) > 512 || strings.ContainsAny(title, "\r\n") {
				return
			}
			if len(s.Turns) > 0 && !g.savePlanningOperation("global-rename", domain.GlobalRequest{Session: s.ID, Title: title, Base: s.Description}) {
				return
			}
			s.Description = title
			g.openPlanning(s)
		})
		p.titleField = field
		return body
	}
	if p.pane != nil {
		s.scroll = p.pane.ScrollTop
	}
	compact := g.height < 590
	gap := bodyGap
	if compact {
		gap = 0
	}
	body := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}), widget.GridLayoutOpts.Spacing(0, gap))))
	conversation := planningColumn()
	forkStatus := g.chatForkStatus("", s.ID)
	if forkStatus != "" {
		conversation.AddChild(g.detailText(forkStatus))
	}
	if p.sync.notice != "" {
		if p.sync.failedSend {
			g.sendChecklistFailure(conversation, p.sync.notice)
		} else {
			conversation.AddChild(widget.NewText(widget.TextOpts.Text(p.sync.notice, g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(float64(g.chatBubbleWidth()))))
		}
	}
	message, busy := g.planningReadStatus(false)
	if !busy || s.Pending() == "" {
		g.chatReadStatus(conversation, message, busy)
	}
	p.bubbles = p.info.resume(p.bubbles)
	a, t := g.currentChatTerminal()
	for _, turn := range s.Turns {
		info := bubbleDetail{job: turn.PendingJob(), id: s.ID + "/" + turn.ID, steps: turn.Measurements()}
		g.chatBubble(conversation, turn.Input, true, false, info)
		for _, step := range turn.Steps {
			if step.Output != nil {
				for _, call := range step.Output.Calls {
					reason, label, body := toolCallText(call.Name, call.Arguments)
					block := g.toolBlock(reason, label, body, g.chatBubbleWidth())
					g.toolForkCard(block, step.Job, step.ResultFor(call.ID), call.DisplayTakeaway(step.Review != nil))
					conversation.AddChild(block)
					g.decisionCard(conversation, t, step.Job, call.Name, step.Decision, s.queuedDecision == step.Job)
				}
			}
		}
		if turn.Reply != "" {
			info.fork = func() {
				g.forkReply(domain.ChatAddress{Session: s.ID, Turn: turn.ID})
			}
			info.progress, info.toggle = g.progressToggle(s, turn.ID)
			g.chatBubble(conversation, turn.Reply, false, false, info)
		}
		g.globalTurnProgress(conversation, s, turn)
	}
	if g.desktopPlanning() {
		_, width, _ := g.planningWidths()
		p.pane = g.planningScroll(boundPreferredWidth(conversation, func() int {
			return width - scrollbarGutter
		}))
	} else {
		p.pane = g.planningScroll(conversation)
	}
	p.pane.ScrollTop = s.scroll
	var workspace widget.PreferredSizeLocateableWidget
	if t != nil && !g.desktopPlanning() {
		workspace = g.chatWorkspace(p.pane, a, t)
	} else {
		workspace = g.chatTranscript(p.pane)
	}
	form := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(gap))))
	short := compact && t != nil && !g.desktopPlanning()
	if t != nil && !short {
		g.approvalControls(form, a, t)
	}
	surface, send := g.chatInput(form, "", "Send", &g.globalDraft)
	surface.submit = func() {
		if surface.currentDraftEditor() && p.current == s && p.page == "" {
			g.submitPlanning()
		}
	}
	if p.picker.restore {
		surface.caret = min(p.picker.caret, len(surface.body))
		surface.anchor = min(p.picker.anchor, len(surface.body))
		p.picker.restore = false
	}
	if compact {
		surface.GetWidget().MinHeight = max(surface.height+8, 2*pttRadius-g.prefs.Font)
	} else {
		surface.GetWidget().MinHeight = 3*surface.height + 8
	}
	g.globalField = surface.TextInput
	p.send = send
	g.bindComposer(a, send, &g.globalDraft, func() bool {
		return !s.loading && g.chatModelReady()
	}, surface.submit)
	if !short {
		g.chatComposerButtons(form, a, t)
	}
	header := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(gap))))
	header.AddChild(g.planningHeader(s))
	if t != nil && !g.desktopPlanning() {
		g.chatViewButtons(header, t)
	}
	if short {
		g.chatOptions(header, a, t)
		review := planningColumn()
		g.approvalControls(review, a, t)
		key := s.ID
		if len(review.Children()) > 0 {
			// Keep the live shell above review. Scroll the session tools and
			// shell together while the command needs the remaining space.
			workspace.GetWidget().MinHeight = max(144, g.height/3)
			workspace.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true, MaxHeight: workspace.GetWidget().MinHeight}
			header.AddChild(workspace)
			check := g.planningScroll(review)
			key += "/" + g.currentTerminalWait(a).Job
			p.reviewScroll.restore(key+"/"+t.denialJob, check, g)
			workspace = check
		} else {
			p.reviewScroll = rememberedScroll{}
		}
		bar := g.planningScroll(header)
		bar.GetWidget().LayoutData = widget.GridLayoutData{MaxHeight: g.terminalBarHeight(6)}
		if p.reviewScroll.pane != nil {
			bar.GetWidget().LayoutData = widget.GridLayoutData{MaxHeight: max(72, g.height/4)}
			bar.ScrollTop = 1
		}
		p.toolbar.restore(key, bar, g)
		body.AddChild(bar, workspace, g.shortChatComposer(form))
	} else {
		p.reviewScroll, p.toolbar = rememberedScroll{}, rememberedScroll{}
		body.AddChild(header, workspace, form)
	}
	g.updatePlanningControls()
	p.meter.column = body.GetWidget()
	p.meter.transcript = p.pane.GetWidget()
	return body
}

func (g *Game) chatBubble(parent *widget.Container, body string, user, waiting bool, details ...bubbleDetail) {
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	position := widget.AnchorLayoutPositionStart
	color := panelColor
	if user {
		position = widget.AnchorLayoutPositionEnd
		color = activeTabColor
	}
	b := widget.NewContainer(widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(color)), widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(4), widget.RowLayoutOpts.Padding(&widget.Insets{Left: 12, Right: 12, Top: 8, Bottom: 8}))), widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: position})))

	width := g.chatBubbleWidth()
	if len(details) > 0 {
		g.bubbleControls(b, body, width, user, waiting, details[0])
	} else {
		content := controlRow(b)
		if waiting {
			content.AddChild(planningGear())
		}
		content.AddChild(g.markdownText(body, width))
	}
	row.AddChild(b)
	parent.AddChild(row)
}

type spinningGear struct{ *widget.Graphic }

var gearTexture *ebiten.Image

func planningGear() *spinningGear {
	if gearTexture == nil {
		source := ebiten.NewImageFromImage(appIconImages()[0])
		gearTexture = ebiten.NewImage(24, 24)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(24/float64(source.Bounds().Dx()), 24/float64(source.Bounds().Dy()))
		gearTexture.DrawImage(source, op)
		source.Deallocate()
	}
	return &spinningGear{widget.NewGraphic(widget.GraphicOpts.Image(gearTexture))}
}
func (s *spinningGear) Render(dst *ebiten.Image) {
	r := s.GetWidget().Rect
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-12, -12)
	op.GeoM.Rotate(float64(time.Now().UnixMilli()%6000) * 6.283185307 / 6000)
	op.GeoM.Translate(float64(r.Min.X+12), float64(r.Min.Y+r.Dy()/2))
	dst.DrawImage(gearTexture, op)
}
