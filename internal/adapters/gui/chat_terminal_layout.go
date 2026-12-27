//go:build gui

// Resizes the chat split pane using mouse or touch gesture ownership.
// A chat remembers its divider position independently of the outer project selector.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"strings"
	"time"
)

func (g *Game) closeChatPermissionPage() bool {
	_, t := g.currentChatTerminal()
	if t == nil || !t.permissionPage {
		return false
	}
	t.permissionPage = false
	t.permissionReview = nil
	if t.modal != nil {
		t.modal.Close()
	}
	t.modal = nil
	if t.permissionButton != nil {
		g.ui.SetFocusedWidget(t.permissionButton)
	}
	return true
}
func (g *Game) chatSplitAvailable(a modelAddress) int {
	if g.desktopPlanning() {
		_, width, _ := g.planningWidths()
		return width
	}
	if a.project == "" {
		return g.hudPreferredWidth() - 24
	}
	return g.detailPanePreferredWidth() - 32
}
func (g *Game) chatSplitWidth(width int, t *chatTerminalPane) int {
	left := t.split
	if left == 0 {
		left = (width - planningDividerWidth - 2*windowMargin) / 2
	}
	return max(44, min(left, width-planningDividerWidth-2*windowMargin-44))
}
func (g *Game) chatDivider() *widget.Button {
	b := widget.NewButton(widget.ButtonOpts.Text("↔", g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor), widget.ButtonOpts.Image(g.theme.ButtonTheme.Image), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(44, 44)))
	g.planning.divider = b.GetWidget()
	return b
}
func (g *Game) beginChatDivider(x, y int, touch bool, id ebiten.TouchID) bool {
	if g.desktopPlanning() {
		first, second := g.planning.historyDivider, g.planning.divider
		pt := imagePoint(x, y)
		if first == nil || second == nil || !pt.In(first.Rect) && !pt.In(second.Rect) || !g.claimGesture(gestureChatDivider, touch, id) {
			return false
		}
		g.planning.draggingHistory = pt.In(first.Rect)
		g.gesture.startX = x
		return true
	}
	d := g.planning.divider
	if d == nil || !imagePoint(x, y).In(d.Rect) || !g.claimGesture(gestureChatDivider, touch, id) {
		return false
	}
	_, t := g.currentChatTerminal()
	if t == nil || g.planning.jumpPane == nil {
		g.releaseGesture(gestureChatDivider)
		return false
	}
	g.gesture.startX = x - g.planning.jumpPane.GetWidget().Rect.Dx()
	return true
}
func (g *Game) moveChatDivider(x int) {
	if g.desktopPlanning() {
		if x != g.gesture.startX {
			g.resizePlanning(g.planning.draggingHistory, x-g.gesture.startX)
			g.gesture.startX = x
			g.rebuildUI(g.shell.Snapshot())
		}
		return
	}
	a, t := g.currentChatTerminal()
	if t == nil {
		return
	}
	if g.planning.jumpPane == nil {
		return
	}
	width := g.chatSplitAvailable(a)
	left := max(44, min(x-g.gesture.startX, width-planningDividerWidth-2*windowMargin-44))
	if left != g.planning.jumpPane.GetWidget().Rect.Dx() {
		t.split = left
		g.rebuildUI(g.shell.Snapshot())
	}
}
func (g *Game) chatDividerMouse(x, y int) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.beginChatDivider(x, y, false, 0)
	}
	if g.gesture.Owner != gestureChatDivider {
		return
	}
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.releaseGesture(gestureChatDivider)
		return
	}
	g.moveChatDivider(x)
}

func (game *Game) chatLayoutInsets(snapshot hud.Snapshot, title string) (string, int) {
	bottomInset := diagnosticsHeight
	if snapshot.ActiveTab().ID() == hud.TabGlobalSession && !game.debugOverlayOpen {
		bottomInset = windowMargin
	}
	if game.inWorkspace() {
		i := game.selectedSections[hud.TabProjects] - len(projectEntrySections)
		p := game.projects.rows[i]
		title = game.projectTitle(p)
		if p.Branch != "" {
			title += " · " + p.Branch
		}
		if game.projects.workspace.mode == "conversation" {
			title = game.projectChatTitle(title)
		} else {
			wrapped := wrapCaptureRecords(title, *game.pageTitleFace, game.hudPreferredWidth()-2)
			if strings.Count(wrapped, "\n") > 1 {
				wrapped = game.projectChatTitle(title)
			}
			title = wrapped
		}
		if !game.debugOverlayOpen {
			bottomInset = windowMargin
		}
	}
	return title, bottomInset
}

func (g *Game) terminalActions(add registerAction) {
	a, t := g.currentChatTerminal()
	if t == nil || g.modelPageOpen() {
		return
	}
	owner := a.project + "/" + a.session
	if g.chatAboveBottom() {
		add("chat-view", owner, "bottom", "Jump to bottom", "Chat / Jump to bottom", func() {
			if g.chatAboveBottom() {
				g.planning.jumpPane.ScrollTop = 1
			}
		})
	}
	wait := g.currentTerminalWait(a)
	current := t.approvalCurrent != nil && t.approvalCurrent()
	if current && wait != nil && t.approveButton != nil && !t.permissionPage && wait.Approver == "" && !wait.Dispatched {
		button := t.approveButton
		add("chat-terminal", owner, "review-"+wait.Job, "Review pending command", "Chat / Review pending command", func() {
			if t.approveButton == button && t.approvalCurrent != nil && t.approvalCurrent() {
				g.ui.SetFocusedWidget(button)
			}
		})
	}
	if wait != nil && wait.Job == t.decision.job && t.decision.retry != nil {
		job := wait.Job
		add("chat-terminal", owner, "retry-decision-"+job, "Retry decision delivery", "Chat / Retry decision delivery", func() {
			if t.decision.job == job && t.decision.retry != nil {
				t.decision.retry()
			}
		})
	}
	if current && wait != nil && t.denialButton != nil && !t.permissionPage && !wait.Dispatched && t.handled != wait.Job && t.tracking != wait.Job {
		button := t.denialButton
		add("chat-terminal", owner, "denial-message-"+wait.Job, "Deny with message", "Chat / Deny with message", func() {
			if t.denialButton == button && t.approvalCurrent != nil && t.approvalCurrent() {
				button.Click()
			}
		})
	}
	if current && wait != nil && !wait.Open && !wait.Observe && !t.permissionPage && t.allowButton != nil && !wait.Dispatched && t.handled != wait.Job && t.tracking != wait.Job {
		button := t.allowButton
		add("chat-terminal", owner, "review-exact-"+wait.Job, "Review exact command approval", "Chat / Review exact command approval", func() {
			if t.allowButton == button && t.approvalCurrent != nil && t.approvalCurrent() {
				g.ui.SetFocusedWidget(button)
			}
		})
	}
	if t.permissionPage {
		add("chat-terminal", owner, "back", "Back to chat", "Chat / Permissions / Back", func() {
			g.closeChatPermissionPage()
		})
		return
	}
	add("chat-terminal", owner, "permissions", "Chat permissions", "Chat / Permissions", func() {
		g.openChatPermissionModal(a, t)
	})
	if !g.desktopPlanning() {
		for _, o := range []struct{ view, name string }{{"", "Show chat bubbles"}, {"split", "Show chat and terminal"}, {"terminal", "Show chat terminal"}} {
			add("chat-terminal", owner, "view-"+o.view, o.name, "Chat / "+o.name, func() {
				t.view = o.view
				g.layoutDirty = true
			})
		}
	}
	if (t.view == "" && !g.desktopPlanning()) || t.pending != nil || a.project == "" && !g.ownsPlanningTerminal() {
		return
	}
	if a.project == "" {
		add("chat-terminal", owner, "new-host-account", "New terminal", "Chat / New terminal", func() {
			id, err := domain.NewID(time.Now(), nil)
			if err == nil {
				g.requestChatTerminal(a, t, "start", id, "")
			}
		})
	}
	add("chat-terminal", owner, "sessions", "Terminal sessions", "Chat / Terminal sessions", func() {
		t.chooser = true
		g.requestChatTerminal(a, t, "list", "", "")
		g.layoutDirty = true
	})
	if t.chooser {
		if localHostTerminalAvailable(a, t) {
			add("chat-terminal", owner, "new-host-account", "New local host-account terminal", "Chat / Terminal sessions / New local host-account terminal", func() {
				id, err := domain.NewID(time.Now(), nil)
				if err == nil {
					g.requestChatTerminal(a, t, "start", id, "host-account")
				}
			})
		}
		for _, item := range t.choices {
			add("chat-terminal-session", owner, item.ID, item.Label, "Chat / Terminal sessions / "+item.Label, func() {
				t.chooser = false
				g.requestChatTerminal(a, t, "screen", item.ID, "select")
				g.layoutDirty = true
			})
		}
	}
}

func (g *Game) chatComposerButtons(parent *widget.Container, a modelAddress, t *chatTerminalPane) *widget.Container {
	row := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})), widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{false}))))
	parent.AddChild(row)
	left := planningColumn()
	row.AddChild(left)
	g.chatOptions(left, a, t)
	g.chatPTTSlot(row)
	return left
}

func (g *Game) chatPTTSlot(row *widget.Container) {
	size := 2 * pttRadius
	slot := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(size, size), widget.WidgetOpts.LayoutData(widget.GridLayoutData{MaxHeight: size, VerticalPosition: widget.GridLayoutPositionEnd})))
	row.AddChild(slot)
	g.planning.pttSlot = slot.GetWidget()
}

func (g *Game) chatOptions(left *widget.Container, a modelAddress, t *chatTerminalPane) {
	controls := controlRow(left)
	g.addModelButton(controls, t != nil)
	g.chatPermissionButton(controls, a, t)
	if a.project == "" || g.projects.workspace.agentThread {
		levels := g.thinkingLevels(a)
		if len(levels) > 0 || g.thinkingOverride(a) != "" {
			if g.chatSplitAvailable(a) < 600 {
				controls = controlRow(left)
			}
			g.addThinkingPicker(controls, a, levels)
		}
		g.addContextSizePicker(controls, a)
		g.addContextMeter(controls, a)
		// Measure with the final button padding before the row joins the UI.
		controls.GetWidget().SetTheme(g.theme)
		controls.Validate()
		width, _ := controls.PreferredSize()
		available := g.chatSplitAvailable(a)
		if g.collapsed() {
			available = g.hudPreferredWidth()
		}
		if width+2*pttRadius > available {
			controls.RemoveChild(g.planning.meter)
			controlRow(left).AddChild(g.planning.meter)
		}
	}
}

func (g *Game) chatWorkspace(bubbles *widget.ScrollContainer, a modelAddress, t *chatTerminalPane) widget.PreferredSizeLocateableWidget {
	if t.view == "" {
		return g.chatTranscript(bubbles)
	}
	term := g.chatTerminalWorkspace(a, t)
	if t.view == "terminal" {
		return term
	}
	width := g.chatSplitAvailable(a)
	left := g.chatSplitWidth(width, t)
	bubbles.GetWidget().MinWidth = left
	split := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(3), widget.GridLayoutOpts.Spacing(windowMargin, 0), widget.GridLayoutOpts.Stretch([]bool{t.split == 0, false, true}, []bool{true}))))
	split.AddChild(&boundedPreferredWidget{child: g.chatTranscript(bubbles), fixed: true, maxWidth: func() int {
		return left
	}}, g.chatDivider(), boundPreferredWidth(term, func() int {
		return max(44, width-left-planningDividerWidth-2*windowMargin)
	}))
	return split
}

func (g *Game) chatTerminalLabel(a modelAddress, t *chatTerminalPane, value string) *widget.Text {
	width := g.terminalPaneWidth(a, t)
	label := g.detailText(wrapSelectorLabel(value, *g.theme.ButtonTheme.TextFace, width))
	label.MaxWidth = float64(width)
	return label
}

func (g *Game) chatTerminalWorkspace(a modelAddress, t *chatTerminalPane) widget.PreferredSizeLocateableWidget {
	head := planningColumn()
	g.chatTerminalContent(head, a, t)
	if t.state == "Running" && !t.hosts && !t.controls && !t.chooser && !t.readingHistory && (a.project != "" || g.ownsPlanningTerminal()) {
		live := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}))))
		id := t.liveTarget(a)
		t.discardChangedInput(a)
		if t.surface == nil || t.surface.output == nil || t.surface.output.id != id {
			t.size = ""
			t.surface = g.newChatTerminalSurface(a, t)
		} else {
			reattachEditor(t.surface.TextInput)
		}
		e := t.surface
		row := controlRow(head)
		e.output = g.bindOutput(id, e.GetWidget(), row, float64(max(10, min(16, g.prefs.Font))), e)
		width := g.chatSplitAvailable(a)
		if g.desktopPlanning() {
			_, _, width = g.planningWidths()
		}
		e.output.update(t.screen, width)
		if g.terminalPaneWidth(a, t) < 152 {
			row = controlRow(head)
		}
		g.projectButton(row, "Paste", e.paste)
		if (a.project != "" || !g.desktopPlanning() && (t.view == "split" || g.height < 590)) && (g.collapsed() || g.height < 780) {
			tools := g.planningScroll(head)
			tools.GetWidget().LayoutData = widget.GridLayoutData{MaxHeight: g.terminalBarHeight(5)}
			tools.ScrollTop = 1
			g.terminalScroll.restore(a.project+"/"+a.session+"/"+t.selected+"/live", tools, g)
			live.AddChild(tools, t.surface)
		} else {
			live.AddChild(head, t.surface)
			g.terminalScroll = rememberedScroll{}
		}
		return live
	}
	page := "screen"
	switch {
	case t.hosts:
		page = "hosts"
	case t.chooser:
		page = "sessions"
	case t.readingHistory:
		page = "history/" + t.historyCursor
	case t.controls:
		page = "controls"
	}
	pane := g.planningScroll(head)
	key := a.project + "/" + a.session + "/" + t.host + "/" + t.selected + "/" + page
	g.terminalScroll.restore(key, pane, g)
	return pane
}

func (g *Game) openChatPermissionModal(a modelAddress, t *chatTerminalPane) {
	t.permissionPage = true
	contents := widget.NewContainer(widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(panelColor)), widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(bodyGap), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))))
	g.chatPermissionPage(contents, a, t)
	width := min(g.chatSplitAvailable(a), 620)
	x := g.width - windowMargin - width
	if g.sideRail() == "right_rail" {
		x -= railGutter
	}
	y := max(tabTop, (g.height-440)/2)
	pane := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(contents), widget.ScrollContainerOpts.StretchContentWidth(), widget.ScrollContainerOpts.Image(createScrollContainerImage()), widget.ScrollContainerOpts.Padding(&widget.Insets{Right: scrollbarGutter}), widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true})))
	frame := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	frame.AddChild(pane)
	g.modalScroll = pane
	modal := widget.NewWindow(widget.WindowOpts.Modal(), widget.WindowOpts.Contents(frame), widget.WindowOpts.Location(image.Rect(x, y, x+width, min(g.height-windowMargin, y+440))), widget.WindowOpts.CloseMode(widget.CLICK_OUT), widget.WindowOpts.ClosedHandler(func(*widget.WindowClosedEventArgs) {
		g.modalScroll = nil
		t.modal = nil
		t.permissionPage = false
		t.permissionReview = nil
		if t.permissionButton != nil {
			g.ui.SetFocusedWidget(t.permissionButton)
		}
	}))
	t.modal = modal
	g.ui.AddWindow(modal)
	focus := contents.GetFocusers()
	if len(focus) > 0 {
		g.ui.SetFocusedWidget(focus[0])
	}
}
