//go:build gui

// Selects the next turn's context window through the shared action chooser.
// A zero override inherits the scope default. Minus one explicitly requests model maximum.
package gui

import (
	"context"
	"fmt"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func contextSizeLabel(size int) string {
	if size <= 0 {
		return "Model maximum"
	}
	return fmt.Sprintf("%dK", size/1024)
}
func (g *Game) contextOverride(a modelAddress) int {
	if a.project != "" {
		return g.projects.workspace.contextOverride
	}
	if g.planning.current != nil {
		return g.planning.current.ContextOverride
	}
	return 0
}
func (g *Game) chatContextSize(a modelAddress) int {
	size := g.contextOverride(a)
	if size == 0 {
		size = g.planning.picker.settings.Default.ContextSize
	}
	return max(0, size)
}
func (g *Game) saveContextOverride(a modelAddress, size int) {
	current, ok := g.modelAddress()
	if !ok || current != a {
		return
	}
	if a.project != "" {
		w := &g.projects.workspace
		if g.projects.pending != nil {
			g.actionNotice("Wait for the project update and try again.", nil)
			return
		}
		w.contextOverride = size
		if !w.chatDraft {
			g.projects.chatRead = nil
			g.workspaceRequest("agent-context")
		}
	} else {
		s := g.planning.current
		if len(s.Turns) > 0 {
			id, err := domain.NewID(time.Now(), nil)
			if err != nil || !g.savePlanningOperation("global-context", domain.GlobalRequest{Session: a.session, Turn: id, ContextOverride: size}) {
				return
			}
		}
		s.ContextOverride = size
	}
	g.layoutDirty = true
}
func (g *Game) saveContextDefault(a modelAddress, size int) {
	p := &g.planning.picker
	queries := g.runtimeInfo.Queries
	store, ok := queries.(modelStore)
	if !ok || p.saving || p.address != a || !(p.settings.CanDefault || p.settings.CanDefaultContext) {
		return
	}
	size = max(0, size)
	id, err := domain.NewID(time.Now(), nil)
	if err != nil {
		return
	}
	e := domain.ModelEdit{Project: a.project, Session: a.session, Default: true, Expected: p.settings.Default, Operation: id, ContextSize: &size}
	ch := make(chan modelReply, 1)
	p.pending, p.saving = ch, true
	ctx := g.runContext
	if ctx == nil {
		ctx = context.Background()
	}
	savedChat := a.project != "" && !g.projects.workspace.chatDraft || a.project == "" && g.planning.current != nil && len(g.planning.current.Turns) > 0
	user := g.planning.sync.user
	g.projects.workers.Go(func() {
		s, err := store.SaveChatModel(ctx, e)
		if err == nil && savedChat && a.project != "" {
			workspace, ok := queries.(workspaceStore)
			if !ok {
				err = domain.ErrUnavailable
			} else {
				_, err = workspace.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-context", Path: ".", ProjectID: a.project, Thread: a.session})
			}
		}
		if err == nil && savedChat && a.project == "" {
			planning, ok := queries.(planningStore)
			if !ok {
				err = domain.ErrUnavailable
			} else {
				err = planning.SavePlanning(ctx, user, "global-context", domain.GlobalRequest{Session: a.session, Turn: id})
			}
		}
		ch <- modelReply{settings: s, saved: err == nil, err: err, contextDefault: true}
	})
}
func (g *Game) addContextSizePicker(row *widget.Container, a modelAddress) {
	p := &g.planning.picker
	scope := "global chat"
	if a.project != "" {
		scope = "project"
	}
	capacity := contextMeter{}
	capacity.readCapacity(p, a)
	snapshot := p.target()
	snapshot.Selected = snapshot.Session
	key := snapshot.key("default")
	current := func(size int) bool {
		addr, active := g.modelAddress()
		if !active || addr != a || p.address != a || p.saving || g.modelPageOpen() || p.settings.Session != snapshot.Session || p.settings.Default != snapshot.Default {
			return false
		}
		var now contextMeter
		now.readCapacity(p, a)
		return size <= now.limit()
	}
	add := func(kind, target, label string, run func()) hud.Destination {
		if kind != "chat-context" || target == "inherit" {
			target += "/" + key
		}
		d := hud.Destination{Address: hud.ActionAddress{Operation: "select", Kind: kind, Owner: a.project + "/" + a.session, Target: target}, Name: label, Path: "Chat / Context size / " + label}
		g.planning.resultActions = append(g.planning.resultActions, catalogAction{d, run})
		return d
	}
	show := func(body string, choices []hud.Destination) {
		g.actions.panelTitle = "Context size"
		g.actions.panelDescription = "Choose the token window for the next turn."
		if g.planning.meter != nil && g.planning.meter.column != nil && !g.planning.meter.bounds().Empty() {
			g.actions.contextBounds = g.planning.meter.bounds
		}
		g.actionNotice(body, choices)
	}
	inherit := "Use " + scope + " default (" + contextSizeLabel(p.settings.Default.ContextSize) + ")"
	if g.contextOverride(a) == 0 {
		inherit += " ✓"
	}
	choices := []hud.Destination{add("chat-context", "inherit", inherit, func() {
		if current(0) {
			g.saveContextOverride(a, 0)
		}
	})}
	for _, size := range []int{-1, 8192, 16384, 32768, 65536, 98304, 131072, 262144, 524288, 1048576} {
		if size > 0 && capacity.limit() < size {
			continue
		}
		label := contextSizeLabel(size)
		target := fmt.Sprint(size)
		saves := []hud.Destination{add("chat-context-save", target, "Save "+label+" for this chat", func() {
			if current(size) {
				g.saveContextOverride(a, size)
			}
		})}
		if p.settings.CanDefault || p.settings.CanDefaultContext {
			saves = append(saves, add("chat-context-default", target, "Set "+label+" as "+scope+" default", func() {
				if current(size) {
					g.saveContextDefault(a, size)
				}
			}))
		}
		if size == g.contextOverride(a) {
			label += " ✓"
		}
		choices = append(choices, add("chat-context", target, label, func() {
			show("Selected window: "+contextSizeLabel(size), saves)
		}))
	}
	open := func() {
		show("Current window: "+contextSizeLabel(g.chatContextSize(a)), choices)
	}
	if g.chatSplitAvailable(a) < 600 {
		label := contextSizeLabel(g.chatContextSize(a))
		if g.chatContextSize(a) == 0 {
			label = "Max"
		}
		b := g.projectButton(row, label, open)
		b.GetWidget().CustomData = "Context size"
	} else {
		g.projectButton(row, "Context size · "+contextSizeLabel(g.chatContextSize(a)), open)
	}
	d := hud.Destination{Address: hud.ActionAddress{Operation: "open", Kind: "context-size-picker", Owner: a.project, Target: a.session}, Name: "Context size", Path: "Chat / Context size"}
	g.planning.resultActions = append(g.planning.resultActions, catalogAction{d, open})
}
