//go:build gui

// Routes the live composer to its session and exact pending turn.
// A lost acknowledgement can be retried with the same steering ID.
package gui

import (
	"context"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

type composerControl struct {
	address  domain.ChatAddress
	id, text string
	size     int
	thinking domain.ThinkingLevel
	pending  chan error
}

func (g *Game) pendingComposerTurn(a modelAddress) string {
	if a.project == "" {
		s := g.planning.current
		if s != nil && s.ID == a.session {
			return s.Pending()
		}
		return ""
	}
	w := &g.projects.workspace
	if w.id == a.project && w.thread == a.session && w.agentThread && len(w.choices) > 0 {
		last := w.choices[len(w.choices)-1]
		if last.State == "pending" {
			return last.ID
		}
	}
	return ""
}
func (g *Game) composerDraft(a modelAddress) *string {
	if a.project == "" {
		return &g.globalDraft
	}
	return &g.projects.workspace.message
}
func (g *Game) composerLabel(a modelAddress) string {
	if g.pendingComposerTurn(a) == "" {
		return "Send"
	}
	if strings.TrimSpace(*g.composerDraft(a)) != "" {
		return "Steer"
	}
	return "Stop"
}
func (g *Game) controlPendingChat(a modelAddress) bool {
	target := g.pendingComposerTurn(a)
	if target == "" {
		return false
	}
	store, ok := g.runtimeInfo.Queries.(interface {
		ControlChat(context.Context, domain.ChatAddress, string, string, domain.ThinkingLevel, int) error
	})
	if !ok {
		g.actionNotice("Chat controls are unavailable on this device.", nil)
		return true
	}
	c := &g.planning.control
	if c.pending != nil {
		return true
	}
	addr := domain.ChatAddress{Session: a.session, Project: a.project, Turn: target}
	text := *g.composerDraft(a)
	if strings.TrimSpace(text) == "" {
		text = ""
	}
	if text != "" && g.contextMeterOverflow() {
		return true
	}
	level := g.chatThinking(a, g.planning.picker.settings.Session)
	if text == "" {
		level = ""
	}
	size := g.chatContextSize(a)
	if size != c.size || addr != c.address || text != c.text || level != c.thinking {
		*c = composerControl{address: addr, text: text, size: size, thinking: level}
		if text != "" {
			var err error
			c.id, err = domain.NewID(time.Now(), nil)
			if err != nil {
				return true
			}
		}
	}
	id := c.id
	reply := make(chan error, 1)
	c.pending = reply
	g.projects.workers.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		reply <- store.ControlChat(ctx, addr, id, text, level, size)
	})
	return true
}
func (g *Game) pollComposerControl() {
	c := &g.planning.control
	select {
	case err := <-c.pending:
		c.pending = nil
		a := modelAddress{project: c.address.Project, session: c.address.Session}
		current, active := g.modelAddress()
		if err != nil {
			if active && current == a {
				g.actionNotice("Could not update the turn. Your draft is saved. "+err.Error(), nil)
			}
			return
		}
		if active && current == a {
			if *g.composerDraft(a) == c.text {
				*g.composerDraft(a) = ""
			}
			if a.project == "" {
				_, _ = g.planning.current.ControlTurn(c.address.Turn, c.id, c.text, c.thinking, c.size)
				g.planning.current.draft = g.globalDraft
				g.planning.sync.pending = nil
				g.planning.sync.next = time.Time{}
			} else {
				g.projects.chatRead = nil
				g.projects.nextChatRead = time.Time{}
				g.workspaceRequest("chat")
			}
			g.layoutDirty = true
		}
		*c = composerControl{}
	default:
	}
}
func (g *Game) bindComposer(a modelAddress, button *widget.Button, draft *string, ready func() bool, submit func()) {
	g.planning.refreshComposer = func() {
		label := g.composerLabel(a)
		button.SetText(label)
		button.GetWidget().Disabled = g.planning.control.pending != nil || label == "Send" && (!ready() || strings.TrimSpace(*draft) == "")
	}
	g.planning.refreshComposer()
	g.planning.composerAction = func() catalogAction {
		name := g.composerLabel(a)
		target := g.pendingComposerTurn(a)
		if target == "" {
			target = a.session
		}
		return catalogAction{hud.Destination{Address: hud.ActionAddress{Operation: strings.ToLower(name), Kind: "chat-composer", Owner: a.session, Target: target}, Name: name, Path: "Chat / " + name}, submit}
	}
	g.planning.composerButton = button
}

func (g *Game) resetComposerActions() {
	g.planning.refreshComposer, g.planning.composerAction, g.planning.meter = nil, nil, nil
	g.tabButtons, g.planning.resultActions = nil, nil
}
