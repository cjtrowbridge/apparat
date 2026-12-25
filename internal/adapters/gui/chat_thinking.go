//go:build gui

// Offers the selected model's worker-advertised controls in the chat column.
// Session overrides survive device changes. Each submitted turn freezes the resolved value.
package gui

import (
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func (g *Game) thinkingOverride(a modelAddress) domain.ThinkingLevel {
	if a.project != "" {
		return g.projects.workspace.thinkingOverride
	}
	s := g.planning.current
	if s != nil && s.ID == a.session {
		return s.ThinkingOverride
	}
	return ""
}
func (g *Game) selectChatThinking(a modelAddress, level domain.ThinkingLevel) {
	if a.project != "" {
		w := &g.projects.workspace
		if g.projects.pending != nil {
			g.actionNotice("Wait for the project update and try again.", nil)
			return
		}
		if w.chatDraft {
			w.thinkingOverride = level
		} else {
			g.projects.chatRead = nil
			g.workspaceRequestWithThinking("agent-thinking", level)
		}
	} else {
		s := g.planning.current
		if s == nil || s.ID != a.session {
			return
		}
		if len(s.Turns) > 0 {
			op, err := domain.NewID(time.Now(), nil)
			if err != nil || !g.savePlanningOperation("global-thinking", domain.GlobalRequest{Session: a.session, Turn: op, ThinkingOverride: level}) {
				return
			}
		}
		s.ThinkingOverride = level
	}
	g.layoutDirty = true
}
func (g *Game) chatThinking(a modelAddress, model domain.ModelRef) domain.ThinkingLevel {
	override := g.thinkingOverride(a)
	if override != "" {
		return domain.ResolveThinkingDefault(override, g.thinkingLevels(a))
	}
	return domain.ResolveThinkingDefault(g.defaultThinking(), g.thinkingLevels(a))
}
func (g *Game) thinkingLevels(a modelAddress) []domain.ThinkingLevel {
	p := &g.planning.picker
	if p.address != a {
		return nil
	}
	var levels []domain.ThinkingLevel
	for _, option := range p.options {
		if p.settings.Session.MatchRank(option.Model) == 0 || a.project != "" && p.settings.Session != option.Model {
			continue
		}
		for _, worker := range option.Offerings {
			if !worker.Fresh || worker.Thinking == nil {
				continue
			}
			for _, v := range worker.Thinking.Values {
				level := domain.ThinkingLevel(v)
				if level != "" && level.Valid() && !slices.Contains(levels, level) {
					levels = append(levels, level)
				}
			}
		}
	}
	if len(levels) == 1 && levels[0] == "false" {
		return nil
	}
	return levels
}

func (g *Game) addThinkingPicker(row *widget.Container, a modelAddress, levels []domain.ThinkingLevel) {
	model := g.planning.picker.settings.Session
	key := pickerTarget{Address: a, Session: model}.key("thinking")
	current := func() bool {
		addr, active := g.modelAddress()
		p := &g.planning.picker
		return active && addr == a && !g.modelPageOpen() && !p.saving && p.address == a && p.settings.Session == model
	}
	if len(levels) == 0 && g.thinkingOverride(a) == "" {
		return
	}
	dest := func(op, kind, target, name string) hud.Destination {
		return hud.Destination{Address: hud.ActionAddress{Operation: op, Kind: kind, Owner: a.project + "/" + a.session, Target: key + "/" + target}, Name: name, Path: "Chat / Thinking / " + name}
	}
	var choices []hud.Destination
	for _, level := range append([]domain.ThinkingLevel{""}, levels...) {
		d := dest("select", "chat-thinking", string(model.Name)+"/"+string(level), level.Label())
		if level == g.thinkingOverride(a) {
			d.Name += " ✓"
		}
		choices = append(choices, d)
		g.planning.resultActions = append(g.planning.resultActions, catalogAction{d, func() {
			if current() && (level == "" || slices.Contains(g.thinkingLevels(a), level)) {
				g.selectChatThinking(a, level)
			}
		}})
	}
	open := func() {
		if !current() || g.planning.meter == nil {
			return
		}
		g.actions.contextBounds = g.planning.meter.bounds
		g.actions.panelTitle = "Thinking"
		g.actions.panelDescription = "Choose how much reasoning the model uses before answering. Higher levels can take longer. Change the global default in Settings → Default thinking level."
		g.actions.contextDetails = func() string {
			choices[0].Name = "Use global default (" + g.defaultThinking().Label() + ")"
			if g.thinkingOverride(a) == "" {
				choices[0].Name += " ✓"
			}
			return "Current level: " + g.chatThinking(a, model).Label() + " · " + model.Name
		}
		g.actionNotice(g.actions.contextDetails(), choices)
	}
	g.projectButton(row, "Thinking", open)
	g.planning.resultActions = append(g.planning.resultActions, catalogAction{dest("open", "thinking-picker", a.session, "Thinking"), open})
}
