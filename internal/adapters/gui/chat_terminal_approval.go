//go:build gui

// Shows the exact pending terminal action, sends a single human decision and polls for exit.
// The transcript owner fences stale callbacks and resumes its model loop independently.
package gui

import (
	"context"
	"image/color"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cjtrowbridge/apparat/internal/domain"
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

func (g *Game) ownsPlanningTerminal() bool {
	store, ok := g.runtimeInfo.Queries.(interface{ ChatTerminalDevice() string })
	s := g.planning.current
	return ok && s != nil && s.TerminalHost != "" && store.ChatTerminalDevice() == s.TerminalHost
}

func (g *Game) currentTerminalWait(a modelAddress) *domain.ChatTerminalWait {
	if a.project == "" {
		if g.planning.current == nil {
			return nil
		}
		return g.planning.current.TerminalWait()
	}
	return g.projects.workspace.terminalWait
}

func (g *Game) terminalResult(a modelAddress, t *chatTerminalPane, job, content string, failed bool) {
	if len(content) > 4096 {
		content = strings.ToValidUTF8(content[:4088], "") + "…"
	}
	if !utf8.ValidString(content) {
		content = strings.ToValidUTF8(content, "�")
	}
	d := t.decisionFor(job)
	if d != nil {
		g.sendDecisionResult(a, t, job, content, failed)
		return
	}
	if a.project == "" {
		base := "ok"
		if failed {
			base = "failed"
		}
		if g.savePlanningOperation("global-terminal-result", domain.GlobalRequest{Session: a.session, Turn: job, Input: content, Base: base}) {
			t.handled = job
		}
		return
	}
	store, ok := g.runtimeInfo.Queries.(workspaceStore)
	if !ok {
		return
	}
	q := domain.WorkspaceRequest{ProjectID: a.project, Path: ".", Thread: a.session, ID: job, Action: "agent-terminal-result", Approved: !failed, Argument: content}
	q.Bindings.Mode = domain.ChatShellMode(t.environment)
	ch := make(chan workspaceReply, 1)
	t.pending = ch
	g.projects.workers.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		v, e := store.Workspace(ctx, q)
		ch <- workspaceReply{q, v, e}
	})
}

func (g *Game) applyChatTerminalCallback(a modelAddress, t *chatTerminalPane, w *domain.ChatTerminalWait, r workspaceReply) bool {
	switch r.request.Action {
	case "chat-terminal-permissions", "chat-terminal-permission-set":
		if r.err != nil {
			t.notice = r.err.Error()
			t.permission = "unavailable"
		} else {
			if !t.initialized && domain.ValidID(r.view.Text) {
				t.selected = r.view.Text
			}
			t.exactCommands = map[string]bool{}
			for _, rule := range r.view.Choices {
				t.exactCommands[rule.ID] = true
			}
			t.permission = r.view.Detail
			t.host = r.view.Base
			t.notice = ""
		}
	case "shared-decision":
		t.decision = terminalDecisionState{}
		if r.err != nil {
			g.actionNotice("Could not save decision. Reopen the pending request to retry. "+r.err.Error(), nil)
		} else {
			t.handled = r.request.ID
		}
		g.planning.sync.next = time.Time{}
	case "decision-result":
		if r.request.ID != t.decision.job {
			return true
		}
		if r.err != nil {
			t.decision.status = "Couldn’t deliver"
			t.decision.retry = func() {
				g.sendDecisionResult(a, t, r.request.ID, r.request.Argument, !r.request.Approved)
			}
		} else {
			t.handled = r.request.ID
			t.decision.status = ""
			if a.project == "" {
				t.decision.status = "Waiting for session host"
				g.planning.sync.next = time.Time{}
			}
		}
	case "agent-terminal-result":
		if r.err != nil {
			t.notice = r.err.Error()
		} else {
			t.handled = r.request.ID
		}
	case "chat-terminal-repeat-command", "chat-terminal-remember-command", "chat-terminal-open", "chat-terminal-shared-command", "chat-terminal-result", "chat-terminal-observe":
		if w == nil || w.Job != r.request.Correlation && w.Job != r.request.ID {
			return true
		}
		if r.err == nil && domain.ChatShellMode(r.view.ComparedBase) != "" {
			t.environment = r.view.ComparedBase
		}
		if r.err == nil && r.request.Action == "chat-terminal-remember-command" {
			if t.exactCommands == nil {
				t.exactCommands = map[string]bool{}
			}
			t.exactCommands[domain.TerminalCommandKey(r.request.RelatedRun, r.request.Argument)] = true
		}
		if r.request.Decision != nil && t.decision.job != w.Job {
			t.decision = terminalDecisionState{job: w.Job, value: *r.request.Decision}
		}
		if r.err != nil {
			g.terminalResult(a, t, w.Job, r.err.Error(), true)
		} else if w.Open {
			t.selected, t.state, t.screen = w.Job, r.view.Detail, r.view.Report
			t.queue, t.size, t.notice = "", "", ""
			t.environment, t.chooser, t.readingHistory = r.view.ComparedBase, false, false
			g.terminalResult(a, t, w.Job, "Opened a fresh shell on the selected host. "+t.environment+". The terminal is running.", false)
		} else if w.Observe || r.view.Detail != "Running" {
			g.terminalResult(a, t, w.Job, r.view.Detail+"\n"+r.view.Report, !w.Observe && r.view.Detail != "Exited 0")
		} else {
			t.tracking = w.Job
		}
	default:
		return false
	}
	g.layoutDirty = true
	return true
}

func (t *chatTerminalPane) allowsExact(w *domain.ChatTerminalWait) bool {
	return t.permission == "always-ask" && !w.Open && !w.Observe && t.exactCommands[domain.TerminalCommandKey(t.selected, w.Command)]
}

func (g *Game) serviceChatTerminalWait(a modelAddress, t *chatTerminalPane, w *domain.ChatTerminalWait) bool {
	if w == nil || w.Approver != "" || a.project == "" && g.planning.current.queuedDecision == w.Job || t.handled == w.Job || w.Observe && !time.Now().Before(w.Deadline) {
		return false
	}
	device, ok := g.runtimeInfo.Queries.(interface{ ChatTerminalDevice() string })
	if w.Controller != "" && ok && device.ChatTerminalDevice() != w.Controller {
		return false
	}
	if w.Observe {
		id := t.selected
		if id == "" {
			id = a.session
		}
		g.requestChatTerminal(a, t, "observe", id, "")
		return true
	}
	if t.tracking == w.Job || w.Dispatched || t.decision.job == w.Job {
		return false
	}
	if t.allowsExact(w) {
		store, ok := g.runtimeInfo.Queries.(sharedDecisionStore)
		if !ok {
			return false
		}
		t.decision = terminalDecisionState{job: w.Job, value: domain.TerminalDecision{Kind: "automatic"}, status: "Waiting for session host"}
		g.submitChatDecision(store, a, t, w)
		return true
	}
	if t.permission == "yolo" {
		g.requestChatTerminal(a, t, "approved", w.Job, w.Command)
		return true
	}
	if t.permission != "always-ask" {
		g.terminalResult(a, t, w.Job, "Read-Only. The terminal action was denied.", true)
		return true
	}
	return false
}

func (g *Game) chatPermissionButton(row *widget.Container, a modelAddress, t *chatTerminalPane) {
	if t == nil {
		return
	}
	icon := "1f512"
	if t.permission == "always-ask" {
		icon = "1f50d"
	} else if t.permission == "yolo" {
		icon = "1f985"
	}
	b := g.planningIcon(icon, "Chat permissions", func() {
		g.openChatPermissionModal(a, t)
	})
	t.permissionButton = b
	row.AddChild(b)
}

func (g *Game) chatPermissionPage(c *widget.Container, a modelAddress, t *chatTerminalPane) {
	c.AddChild(g.planningIcon("1f519", "Back to chat", func() {
		g.closeChatPermissionPage()
	}), g.detailText("Chat permissions"))
	for _, o := range []struct{ label, icon, mode, help string }{
		{"Read-Only", "1f512", "read-only", "You control the terminal. The agent can observe its screen."},
		{"Always Ask", "1f50d", "always-ask", "Review commands before they run. You can remember an exact command for this terminal."},
		{"Yolo", "1f985", "yolo", "Run agent commands automatically in this chat’s selected terminal without per-command approval. Global chat uses the terminal host account’s privileges and network."},
	} {
		row := controlRow(c)
		b := g.planningIcon(o.icon, o.label, func() {
			g.requestChatTerminal(a, t, "permission-set", "", o.mode)
			g.closeChatPermissionPage()
		})
		b.GetWidget().Disabled = o.mode == "" || a.project == "" && !g.ownsPlanningTerminal()
		row.AddChild(b, g.detailText(o.label))
		c.AddChild(widget.NewText(widget.TextOpts.Text(o.help, g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor.Idle), widget.TextOpts.MaxWidth(float64(min(g.chatSplitAvailable(a), 620)-24))))
	}
}

func (g *Game) approvalControls(c *widget.Container, a modelAddress, t *chatTerminalPane) {
	t.approvalCurrent = nil
	t.approveButton, t.allowButton, t.denialButton, t.denialField = nil, nil, nil, nil
	w := g.currentTerminalWait(a)
	remote := a.project == "" && !g.ownsPlanningTerminal()
	ask := t.permission == "always-ask"
	if remote {
		ask = g.planning.current.Bindings.Permission == "always-ask" || g.planning.current.Bindings.Permission == ""
	}
	if w == nil || w.Approver != "" || a.project == "" && g.planning.current.queuedDecision == w.Job || w.Observe || t.allowsExact(w) || t.handled == w.Job || t.decision.job == w.Job || !ask {
		return
	}
	if t.denialJob != w.Job {
		t.denialJob, t.denialDraft, t.denialError = "", "", ""
	}
	host := a.project
	var bindings domain.ChatBindings
	var terminalHost string
	if a.project == "" {
		bindings, terminalHost = g.planning.current.Bindings, g.planning.current.TerminalHost
	}
	if remote {
		host = bindings.Host
		if host == "" {
			host = terminalHost
		}
	}
	if host == "" {
		host = t.host
	}
	if host == "" {
		host = "This device · local clone directory"
	}
	layer := func(parent *widget.Container, bg color.Color, padding int) *widget.Container {
		child := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})), widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(bg)), widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(padding)), widget.RowLayoutOpts.Spacing(4))))
		parent.AddChild(child)
		return child
	}
	border := layer(c, color.NRGBA{R: 179, G: 118, B: 255, A: 255}, 4)
	c = layer(border, panelColor, 8)
	selected, boundHost, environment := t.selected, t.host, t.environment
	shown := *w
	currentApproval := func() bool {
		current, pane := g.currentChatTerminal()
		live := g.currentTerminalWait(a)
		if current != a || pane != t || live == nil || *live != shown || live.Dispatched || t.selected != selected || t.host != boundHost || t.environment != environment || t.tracking == shown.Job || t.handled == shown.Job || t.decision.job == shown.Job || t.decisionPending != nil || t.allowsExact(live) {
			return false
		}
		if a.project == "" {
			s := g.planning.current
			if s.Bindings != bindings || s.TerminalHost != terminalHost || s.queuedDecision == shown.Job || remote == g.ownsPlanningTerminal() {
				return false
			}
			if remote {
				return bindings.Permission == "always-ask" || bindings.Permission == ""
			}
		}
		return t.permission == "always-ask"
	}
	t.approvalCurrent = currentApproval
	decide := func(kind, reply string) {
		if !currentApproval() {
			return
		}
		store, ok := g.runtimeInfo.Queries.(sharedDecisionStore)
		if !ok {
			g.actionNotice("Chat approval service unavailable.", nil)
			return
		}
		t.decision = terminalDecisionState{job: w.Job, value: domain.TerminalDecision{Kind: kind, Reply: reply}, status: "Waiting for session host"}
		g.layoutDirty = true
		g.submitChatDecision(store, a, t, w)
	}
	if t.denialJob == w.Job && !w.Dispatched && t.tracking != w.Job {
		editor := g.multilineInput(c, "Message to agent", &t.denialDraft)
		t.denialField = editor.TextInput
		send := func() {
			body := strings.TrimSpace(t.denialDraft)
			const prefix = "Denied by user. Message: "
			switch {
			case body == "":
				t.denialError = "Enter a message to send with the denial."
			case len(prefix)+len(t.denialDraft) > 4096:
				t.denialError = "Shorten the message before sending."
			default:
				decide("reply", t.denialDraft)
				return
			}
			g.layoutDirty = true
		}
		if t.denialError != "" {
			c.AddChild(g.detailText(t.denialError))
		}
		editor.submit = send
		row := controlRow(c)
		g.decisionButton(row, "reply", "Deny and send", send)
		g.projectButton(row, "Cancel", func() {
			t.denialJob, t.denialDraft, t.denialError = "", "", ""
			g.rebuildUI(g.shell.Snapshot())
			if t.denialButton != nil {
				g.nav.target = focusTarget{w: t.denialButton}
				g.ui.SetFocusedWidget(t.denialButton)
			}
		})
		return
	}
	title, tool, body := "Terminal command needs your approval", "terminal_command", w.Command
	if w.Open {
		title, tool, body = "Open a new terminal?", "terminal_open", "Start a fresh isolated project shell."
		if a.project == "" {
			body = "Start a fresh Bash shell as the selected host’s OS account."
		}
	}
	if t.tracking != w.Job && !w.Dispatched {
		face := mdStyle{bold: true, size: float64(max(16, g.prefs.Font))}.face()
		c.AddChild(widget.NewText(widget.TextOpts.Text(title, &face, color.White), widget.TextOpts.MaxWidth(float64(max(120, g.chatSplitAvailable(a)-32)))))
	}
	terminal := t.selected
	if remote {
		terminal = g.planning.current.Bindings.Terminal
		if terminal == "" {
			terminal = a.session
		}
	}
	if w.Terminal != "" {
		terminal = w.Terminal
	}
	c.AddChild(g.detailText(host + " · " + terminal))
	command := planningColumn()
	command.AddChild(g.toolBlock(w.Explanation, tool, body, g.chatSplitAvailable(a)-32))
	pane := g.planningScroll(command)
	pane.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true, MaxHeight: max(48, g.height/7)}
	c.AddChild(pane)
	if t.tracking == w.Job || w.Dispatched {
		c.AddChild(g.detailText("Waiting for command exit"))
		return
	}
	buttons := controlRow(c)
	t.approveButton = g.decisionButton(buttons, "approve", "Approve once", func() {
		decide("approve", "")
	})
	g.decisionButton(buttons, "deny", "Deny", func() {
		decide("deny", "")
	})
	t.denialButton = g.decisionButton(c, "reply", "Deny with message…", func() {
		if !currentApproval() {
			return
		}
		t.denialJob = w.Job
		g.rebuildUI(g.shell.Snapshot())
		if t.denialField != nil {
			g.nav.target = focusTarget{w: t.denialField.GetWidget().CustomData.(*documentSurface)}
			g.ui.SetFocusedWidget(t.denialField)
		}
	})
	if !w.Open {
		t.allowButton = g.decisionButton(c, "always", "Always allow this exact command", func() {
			decide("always", "")
		})
	}
	c.AddChild(g.detailText("Waiting for your decision. You can return to this chat later."))
}
