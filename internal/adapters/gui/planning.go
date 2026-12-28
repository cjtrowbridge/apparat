//go:build gui

// Owns planning-session navigation, local drafts and durable submission staging.
// All state changes run on the HUD thread; session and turn IDs survive navigation.
package gui

import (
	"slices"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

const newPlanningTitle = "New planning session"

type planningSession struct {
	queuedDecision                     string
	retryTurn, retryInput, retryParent string
	domain.ChatSession
	checks           []domain.PlanningCheck
	progress         domain.PlanningProgress
	expandedProgress string
	syncReason       string
	draft            string
	scroll           float64
	acknowledged     bool
	loading          bool
}
type planningUI struct {
	reviewScroll               rememberedScroll
	toolbar                    rememberedScroll
	speech                     messageSpeech
	control                    composerControl
	refreshComposer            func()
	composerButton             *widget.Button
	composerAction             func() catalogAction
	meter                      *contextMeter
	resultActions              []catalogAction
	expandedTool               string
	historyDivider             *widget.Widget
	historyPane                *widget.ScrollContainer
	historyShare, endChatShare float64
	draggingHistory            bool
	fork                       forkRequest
	jumpButton                 *widget.Button
	pttSlot                    *widget.Widget
	jumpPane                   *widget.ScrollContainer
	divider                    *widget.Widget
	terminals                  map[modelAddress]*chatTerminalPane
	bubbles                    bubbleSelection
	info                       bubbleInspector
	sync                       planningSync
	modelButton                *widget.Button
	picker                     modelPicker
	sessions                   []*planningSession
	unsent                     []*planningSession
	current                    *planningSession
	page, title                string
	pane                       *widget.ScrollContainer
	send, saveTitle            *widget.Button
	titleField                 widget.Focuser
	focusTitle                 bool
}

func (g *Game) newPlanning() {
	p := &g.planning
	if p.current != nil && p.current.Description == newPlanningTitle && len(p.current.Turns) == 0 && g.globalDraft == "" {
		g.openPlanning(p.current)
		return
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	id, err := domain.NewID(now, nil)
	if err != nil {
		return
	}
	s := &planningSession{ChatSession: domain.ChatSession{ChatHeader: domain.ChatHeader{Version: 1, ID: id, Scope: domain.GlobalChat, Started: now, Description: newPlanningTitle}}, scroll: 1}
	device, ok := g.runtimeInfo.Queries.(interface{ ChatTerminalDevice() string })
	if ok {
		s.TerminalHost = device.ChatTerminalDevice()
	}
	g.openPlanning(s)
}

func (g *Game) detachPlanning() {
	p := &g.planning
	if g.globalField != nil && g.voice.canvas != nil && g.voice.field == g.globalField {
		g.cancelPTT()
	}
	if p.current != nil {
		p.current.draft = g.globalDraft
		p.rememberDraft()
		if p.pane != nil {
			p.current.scroll = p.pane.ScrollTop
		}
	}
	if g.globalField != nil {
		g.globalField.GetWidget().CustomData.(*documentSurface).ime.Confirm()
		g.ui.ClearFocus()
		g.globalField = nil
	}
	p.pane = nil
	p.send = nil
	p.titleField = nil
	p.saveTitle = nil
}

func (g *Game) openPlanning(s *planningSession) {
	g.detachPlanning()
	g.planning.current = s
	g.resetPlanningRead()
	g.globalDraft = s.draft
	g.planning.page = ""
	g.layoutDirty = true
}
func (g *Game) planningPage(page string) {
	if page == "history" && g.desktopPlanning() {
		g.focusPlanningHistory()
		return
	}
	g.detachPlanning()
	g.resetPlanningRead()
	g.planning.page = page
	if page == "rename" {
		g.planning.title = g.planning.current.Description
		g.planning.focusTitle = true
	}
	g.layoutDirty = true
}
func (g *Game) planningBackAvailable() bool {
	if g.shell.Snapshot().ActiveTab().ID() != hud.TabGlobalSession || g.planning.page == "history" {
		return false
	}
	if g.desktopPlanning() && g.planning.page == "" {
		_, t := g.currentChatTerminal()
		return t != nil && t.permissionPage
	}
	return true
}
func (g *Game) planningBack() {
	if g.closeChatPermissionPage() {
		return
	}
	if g.planning.page == "model-picker" {
		g.closeModels()
		return
	}
	if g.planning.page == "rename" || g.planning.page == "bubble-info" {
		g.planning.info.returning = g.planning.page == "bubble-info"
		g.openPlanning(g.planning.current)
		return
	}
	g.planningPage("history")
}

func (g *Game) enterPlanningVoice() {
	if g.shell.Snapshot().ActiveTab().ID() != hud.TabGlobalSession || g.planning.page != "" {
		g.newPlanning()
	}
	g.openGlobalPrompt()
}

func (g *Game) submitPlanning() {
	s := g.planning.current
	if s != nil && g.controlPendingChat(modelAddress{session: s.ID}) {
		return
	}
	if g.contextMeterOverflow() {
		return
	}
	if s == nil || s.loading || !g.chatModelReady() || s.Pending() != "" || strings.TrimSpace(g.globalDraft) == "" {
		return
	}
	id, err := domain.NewID(time.Now(), nil)
	if err != nil {
		return
	}
	model := g.planning.picker.settings.Session
	parent := ""
	if len(s.Turns) > 0 {
		parent = s.Turns[len(s.Turns)-1].ID
	}
	if s.retryTurn != "" && s.retryInput == g.globalDraft && s.retryParent == parent {
		id = s.retryTurn
	}
	title := s.Description
	if parent == "" && title == newPlanningTitle {
		title = domain.PromptTitle(g.globalDraft, 512)
	}
	level := g.chatThinking(modelAddress{session: s.ID}, model)
	if !g.savePlanningOperation("global-post", domain.GlobalRequest{Parent: &parent, Session: s.ID, Turn: id, Input: g.globalDraft, Title: title, Model: model, Thinking: level, ContextSize: g.chatContextSize(modelAddress{"", s.ID}), ContextOverride: s.ContextOverride, ThinkingOverride: s.ThinkingOverride}) {
		s.retryTurn, s.retryInput, s.retryParent = id, g.globalDraft, parent
		return
	}
	s.retryTurn, s.retryInput, s.retryParent = "", "", ""
	s.Description = title
	s.Status = "working"
	s.Model = model
	_, err = s.Apply(id, g.globalDraft, false)
	if err != nil {
		return
	}
	s.Turns[len(s.Turns)-1].Thinking = level
	if len(s.Turns) == 1 && !slices.Contains(g.planning.sessions, s) {
		g.planning.forgetDraft(s)
		g.planning.sessions = append(g.planning.sessions, s)
	}
	g.clearSubmittedDraft(s)
	s.scroll = 1
	s.progress = domain.PlanningProgress{}
	s.syncReason = ""
	s.acknowledged = false
	g.planning.pane = nil
	g.layoutDirty = true
}

func (g *Game) clearSubmittedDraft(s *planningSession) {
	g.globalDraft = ""
	s.draft = ""
	if g.globalField != nil {
		g.ui.ClearFocus()
		g.globalField.GetWidget().CustomData.(*documentSurface).load("")
	}
	g.layoutDirty = true
}

func (g *Game) planningActions(add registerAction, index int, tab hud.Tab) {
	owner := string(tab.ID())
	register := func(id, name string, open func()) {
		add("planning", owner, id, name, tab.Title()+" / "+name, func() {
			g.selectTab(index, nil)
			open()
		})
	}
	if g.desktopPlanning() {
		for _, divider := range []struct {
			id, label string
			target    *widget.Widget
		}{
			{"resize-sessions", "Resize sessions and chat", g.planning.historyDivider},
			{"resize-terminal", "Resize chat and terminal", g.planning.divider},
		} {
			if divider.target != nil {
				register(divider.id, divider.label, func() {
					targets := g.bodyTargets()
					for i, target := range targets {
						if focusLabel(target.w) == divider.label {
							g.focusBody(targets, i)
							g.nav.resizing = true
							return
						}
					}
				})
			}
		}
	}
	register("new", "New planning session", g.newPlanning)
	register("history", "Planning session history", func() {
		g.planningPage("history")
	})
	for _, draft := range g.planningDrafts() {
		label := draftKey{id: draft.ID}.title()
		add("planning-draft", owner, draft.ID, label, tab.Title()+" / "+label, func() {
			g.selectTab(index, nil)
			g.resumePlanningDraft(draft)
		})
	}
	for _, session := range g.planning.sessions {
		add("planning-session", owner, session.ID, "Resume "+session.Description, tab.Title()+" / "+session.Description+" / "+session.Started.Local().Format("Jan 2 15:04:05"), func() {
			g.selectTab(index, nil)
			g.openPlanning(session)
		})
	}
	if g.planning.current != nil && g.planning.page == "" {
		g.progressActions(add, index, g.planning.current)
		register("model", "Choose chat model", g.openModels)
		register("rename/"+g.planning.current.ID, "Edit planning session title", func() {
			g.planningPage("rename")
		})
	}
}
func (g *Game) updatePlanningControls() {
	g.pollMessageSpeech()
	g.pollComposerControl()
	if g.planning.refreshComposer != nil {
		g.planning.refreshComposer()
	}
	p := &g.planning
	if p.meter != nil && g.actions.mode == "" {
		label := p.meter.label()
		if label != p.meter.displayed {
			p.meter.displayed = label
			p.meter.SetText(label)
			g.ui.Container.RequestRelayout()
		}
	}
	if g.shell.Snapshot().ActiveTab().ID() != hud.TabGlobalSession || g.actions.mode != "" {
		return
	}

	if p.saveTitle != nil {
		title := strings.TrimSpace(p.title)
		p.saveTitle.GetWidget().Disabled = title == "" || len(title) > 512 || strings.ContainsAny(title, "\r\n")
	}
	if p.focusTitle && p.titleField != nil {
		g.setNavTarget(p.titleField)
		g.ui.SetFocusedWidget(p.titleField)
		p.focusTitle = false
	}
}

// Detached, never-submitted prompts belong only to the current display.
// Keep these separate from replicated headers and the durable outbox.
func (p *planningUI) forgetDraft(s *planningSession) {
	p.unsent = slices.DeleteFunc(p.unsent, func(d *planningSession) bool {
		return d.ID == s.ID
	})
}

func (p *planningUI) rememberDraft() {
	s := p.current
	p.forgetDraft(s)
	if s.draft != "" && !s.loading && len(s.Turns) == 0 && domain.ValidID(s.ID) {
		p.unsent = append(p.unsent, s)
	}
}

func (g *Game) planningDrafts() []*planningSession {
	p := &g.planning
	if p.sync.user == "" || len(p.unsent) == 0 {
		return nil
	}
	saved := make(map[string]bool, len(p.sessions))
	for _, s := range p.sessions {
		saved[s.ID] = true
	}
	var rows []*planningSession
	for i := len(p.unsent) - 1; i >= 0; i-- {
		d := p.unsent[i]
		if !saved[d.ID] && (d != p.current || p.page == "history") {
			rows = append(rows, d)
		}
	}
	return rows
}

func (g *Game) resumePlanningDraft(s *planningSession) {
	if slices.Contains(g.planningDrafts(), s) {
		g.openPlanning(s)
	}
}
