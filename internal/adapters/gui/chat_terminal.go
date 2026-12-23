//go:build gui

// Associates terminal selection, drafts and asynchronous owner requests with one chat.
// Terminal operations keep their own request state so they never replace the chat composer.
package gui

import (
	"context"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
)

type chatTerminalStore interface {
	ChatTerminal(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)
}

type chatTerminalPane struct {
	decision                                             terminalDecisionState
	decisionPending                                      chan workspaceReply
	denialJob, denialDraft, denialError                  string
	denialField                                          *widget.TextInput
	denialButton                                         *widget.Button
	exactCommands                                        map[string]bool
	approvalCurrent                                      func() bool
	approveButton, allowButton                           *widget.Button
	deferred                                             func()
	modal                                                *widget.Window
	permissionButton                                     *widget.Button
	caret, environment                                   string
	surface                                              *chatTerminalSurface
	queueTarget                                          terminalOutputID
	queue, size                                          string
	controls                                             bool
	history, historyCursor                               string
	readingHistory                                       bool
	hosts                                                bool
	host                                                 string
	split                                                int
	view, selected, draft, screen, state, notice, cursor string
	permissionJob, permission, handled, tracking         string
	permissionPage                                       bool
	chooser, initialized                                 bool
	choices                                              []domain.WorkspaceChoice
	pending                                              chan workspaceReply
	next                                                 time.Time
}

func (g *Game) requestChatTerminal(a modelAddress, t *chatTerminalPane, action, id, arg string) {
	dispatch := action == "approved" || action == "remember-command" || action == "repeat-command"
	if t.pending != nil && t.deferred == nil && !dispatch && action != "result" && action != "observe" {
		t.deferred = func() {
			g.requestChatTerminal(a, t, action, id, arg)
		}
		return
	}
	if t.pending != nil {
		t.notice = "Terminal busy. Try again when the request finishes."
		g.layoutDirty = true
		return
	}
	store, ok := g.runtimeInfo.Queries.(chatTerminalStore)
	if !ok {
		t.notice = "Terminal host unavailable."
		if dispatch && t.decisionFor(id) != nil {
			g.terminalResult(a, t, id, t.notice, true)
		}
		return
	}
	q := domain.WorkspaceRequest{Action: "chat-terminal-" + action, Thread: a.session, ProjectID: a.project, ID: id, Argument: arg}
	if a.project == "" && (action == "input" || action == "resize") {
		q.Base = "terminal/" + t.host
	}
	wait := g.currentTerminalWait(a)
	if wait != nil {
		q.Correlation = wait.Job
	}
	if wait != nil && (dispatch || action == "result") {
		q.Approved = (action == "approved" || action == "remember-command") && t.permission == "always-ask"
		q.Deadline = wait.Deadline
		q.RelatedRun = t.selected
		if dispatch {
			if action == "approved" {
				q.Action = "chat-terminal-shared-command"
			}
			if wait.Open {
				q.Action = "chat-terminal-open"
			}
			if wait.TimeoutSeconds > 0 {
				q.Deadline = time.Now().Add(time.Duration(wait.TimeoutSeconds) * time.Second)
			}
		}
	}
	result := make(chan workspaceReply, 1)
	if dispatch {
		if t.decisionPending != nil {
			return
		}
		q.Decision = t.decisionFor(id)
		if action == "repeat-command" {
			q.Decision = &domain.TerminalDecision{Kind: "automatic"}
		}
		t.decisionPending = result
	} else {
		t.pending = result
	}
	parent := g.runContext
	if parent == nil {
		parent = context.Background()
	}
	g.projects.workers.Go(func() {
		ctx, cancel := context.WithTimeout(parent, 10*time.Second)
		defer cancel()
		v, err := store.ChatTerminal(ctx, q)
		result <- workspaceReply{q, v, err}
	})
}

func (g *Game) pollChatTerminal() {
	a, t := g.currentChatTerminal()
	if t == nil {
		return
	}
	wait := g.currentTerminalWait(a)
	if t.decisionPending != nil {
		select {
		case r := <-t.decisionPending:
			t.decisionPending = nil
			g.applyChatTerminalCallback(a, t, wait, r)
		default:
		}
		return
	}
	if a.project == "" && !g.ownsPlanningTerminal() {
		t.queue = ""
		return
	}
	if t.pending != nil {
		select {
		case r := <-t.pending:
			t.pending = nil
			t.next = time.Now().Add(120 * time.Millisecond)
			if g.applyChatTerminalCallback(a, t, wait, r) {
				return
			}
			if r.err != nil {
				t.failedRequest(r.request)
				t.notice = r.err.Error()
				g.layoutDirty = true
				return
			}
			v := r.view
			if r.request.Action == "chat-terminal-history" {
				t.history, t.historyCursor, t.readingHistory = v.Report, v.Cursor, true
				g.layoutDirty = true
				return
			}
			if r.request.Action == "chat-terminal-hosts" {
				t.choices, t.notice, t.hosts = v.Choices, v.Report, true
				g.layoutDirty = true
				return
			}
			if r.request.Action == "chat-terminal-bind" {
				t.environment, t.queue, t.state, t.screen = "", "", "", ""
				t.host, t.hosts, t.initialized, t.chooser, t.notice = v.Detail, false, false, false, ""
				g.layoutDirty = true
				return
			}
			if v.Base != "" && t.host != v.Base {
				g.layoutDirty = true
				t.host = v.Base
			}
			if r.request.Action == "chat-terminal-list" {
				if r.request.Argument == "" {
					t.choices = nil
				}
				t.choices = append(t.choices, v.Choices...)
				t.cursor = v.Cursor
				t.notice = v.Report
				g.layoutDirty = true
				return
			}
			t.screen = v.Report
			t.caret = v.Text
			if t.environment != v.ComparedBase {
				g.layoutDirty = true
			}
			t.environment = v.ComparedBase
			if t.selected != r.request.ID {
				t.size = ""
				t.queue = ""
			}
			if t.state != v.Detail || t.notice != "" || t.selected != r.request.ID {
				t.screen, t.state, t.notice, t.selected = v.Report, v.Detail, "", r.request.ID
				g.layoutDirty = true
			}
			if r.request.Action == "chat-terminal-start" {
				t.size = ""
				t.chooser = false
				g.layoutDirty = true
			}
		default:
		}
		return
	}
	if t.deferred != nil {
		send := t.deferred
		t.deferred = nil
		send()
		return
	}
	if t.permission == "" || wait != nil && wait.Job != t.permissionJob {
		if wait != nil {
			t.permissionJob = wait.Job
		}
		g.requestChatTerminal(a, t, "permissions", "", "")
		return
	}
	if t.permissionPage {
		return
	}
	if !t.initialized {
		t.initialized = true
		if t.selected == "" || t.selected == a.session {
			t.selected = a.session
			g.requestChatTerminal(a, t, "start", t.selected, "")
		} else {
			g.requestChatTerminal(a, t, "screen", t.selected, "")
		}
		return
	}
	if g.serviceChatTerminalWait(a, t, wait) || t.view == "" && !g.desktopPlanning() {
		return
	}
	t.discardChangedInput(a)
	if t.queue != "" {
		chunk := min(4096, len(t.queue))
		for chunk < len(t.queue) && !utf8.RuneStart(t.queue[chunk]) {
			chunk--
		}
		g.requestChatTerminal(a, t, "input", t.selected, t.queue[:chunk])
		t.queue = t.queue[chunk:]
		return
	}
	if !t.chooser && !t.readingHistory && t.notice == "" && t.state == "Running" && time.Now().After(t.next) {
		g.requestChatTerminal(a, t, "screen", t.selected, "")
	}
}

func (g *Game) chatViewButtons(c *widget.Container, t *chatTerminalPane) {
	row := controlRow(c)
	for _, option := range []struct{ icon, label, view string }{
		{"1f4ac", "Chat", ""}, {"2194", "Split chat and terminal", "split"}, {"1f5a5", "Terminal", "terminal"},
	} {
		b := g.planningIcon(option.icon, option.label, func() {
			t.view = option.view
			g.layoutDirty = true
		})
		row.AddChild(b)
	}
}

func (g *Game) chatTerminalContent(c *widget.Container, a modelAddress, t *chatTerminalPane) {
	if a.project == "" && !g.ownsPlanningTerminal() {
		message := "Open this terminal on the device where its global chat was created."
		if g.planning.current.TerminalHost == "" {
			message = "Send a message from this device to assign the terminal for this existing chat."
		}
		c.AddChild(g.chatTerminalLabel(message))
		return
	}
	host := a.project
	if host == "" {
		host = t.host
	}
	if host == "" {
		host = "This device · local clone directory"
	}
	if t.environment != "" {
		host += " · " + t.environment
	}
	c.AddChild(g.chatTerminalLabel(host))
	toolbar := controlRow(c)
	toolbar.AddChild(g.planningIcon("1f519", "Terminal sessions", func() {
		t.chooser, t.readingHistory, t.hosts = true, false, false
		g.requestChatTerminal(a, t, "list", "", "")
		g.layoutDirty = true
	}), g.planningIcon("2795", "New terminal", func() {
		id, err := domain.NewID(time.Now(), nil)
		if err == nil {
			g.requestChatTerminal(a, t, "start", id, "")
		}
	}))
	if !t.chooser && !t.controls && !t.hosts && !t.readingHistory {
		toolbar.AddChild(g.planningIcon("2699", "Terminal controls", func() {
			t.controls = true
			g.layoutDirty = true
		}))
	}
	if t.notice != "" {
		c.AddChild(g.chatTerminalLabel(t.notice))
	}
	if t.hosts {
		for _, p := range t.choices {
			g.projectButton(c, p.Label, func() {
				g.requestChatTerminal(a, t, "bind", "", p.ID)
			})
		}
		return
	}
	if a.project == "" && t.host == "" && t.notice != "" {
		g.projectButton(c, "Choose worker terminal host", func() {
			g.requestChatTerminal(a, t, "hosts", "", "")
		})
	}
	if t.chooser {
		if localHostTerminalAvailable(a, t) {
			g.projectButton(c, "New local host-account terminal", func() {
				id, err := domain.NewID(time.Now(), nil)
				if err == nil {
					g.requestChatTerminal(a, t, "start", id, "host-account")
				}
			})
		}
		for _, item := range t.choices {
			g.projectButton(c, item.Label, func() {
				t.chooser = false
				t.selected, t.screen, t.state, t.environment = item.ID, "", "", ""
				g.requestChatTerminal(a, t, "screen", item.ID, "select")
				g.layoutDirty = true
			})
		}
		if t.cursor != "" {
			g.projectButton(c, "More sessions", func() {
				g.requestChatTerminal(a, t, "list", "", t.cursor)
			})
		}
		return
	}
	if t.readingHistory {
		g.terminalTranscript(c, terminalOutputID{chat: a, session: t.selected, host: t.host, page: "history", cursor: t.historyCursor}, t.history)
		g.projectButton(c, "Return to live screen", func() {
			t.readingHistory = false
			g.requestChatTerminal(a, t, "screen", t.selected, "")
			g.layoutDirty = true
		})
		if t.historyCursor != "" {
			g.projectButton(c, "Older output", func() {
				g.requestChatTerminal(a, t, "history", t.selected, t.historyCursor)
			})
		}
		return
	}
	if t.controls {
		g.projectButton(c, "Back to terminal", func() {
			t.controls = false
			g.layoutDirty = true
		})
		g.chatTerminalKeys(c, a, t)
		return
	}
	if t.state != "Running" {
		c.AddChild(g.chatTerminalLabel(t.state))
		if t.screen != "" {
			g.terminalTranscript(c, terminalOutputID{chat: a, session: t.selected, host: t.host, page: "ended"}, t.screen)
		}
	}

}
func (g *Game) chatTerminalKeys(c *widget.Container, a modelAddress, t *chatTerminalPane) {
	g.projectButton(c, "Retained output", func() {
		t.controls = false
		g.requestChatTerminal(a, t, "history", t.selected, "")
	})
	for _, key := range []struct{ name, bytes string }{{"Tab", "\t"}, {"Escape", "\x1b"}, {"Interrupt", "\x03"}, {"Up", "\x1b[A"}, {"Down", "\x1b[B"}, {"Left", "\x1b[D"}, {"Right", "\x1b[C"}} {
		g.projectButton(c, key.name, func() {
			g.requestChatTerminal(a, t, "input", t.selected, key.bytes)
		})
	}
	for _, size := range []string{"40x20", "80x24", "120x40"} {
		g.projectButton(c, size, func() {
			g.requestChatTerminal(a, t, "resize", t.selected, size)
		})
	}
	g.projectButton(c, "Take control", func() {
		g.requestChatTerminal(a, t, "take", t.selected, "")
	})
	g.projectButton(c, "End terminal", func() {
		g.requestChatTerminal(a, t, "stop", t.selected, "")
	})
}

func localHostTerminalAvailable(a modelAddress, t *chatTerminalPane) bool {
	return runtime.GOOS == "linux" && a.project != "" && !strings.HasPrefix(a.project, "worker-") && t.host == ""
}
