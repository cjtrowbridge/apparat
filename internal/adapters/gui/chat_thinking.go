//go:build gui

// Offers the selected model's worker-advertised controls in the chat column.
// Draft choices are scoped to a session and model. Sent choices reload from its transcript.
package gui

import (
	"slices"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

type thinkingChoice struct {
	model domain.ModelRef
	level domain.ThinkingLevel
}

func (g *Game) chatThinking(a modelAddress, model domain.ModelRef) domain.ThinkingLevel {
	choice, ok := g.planning.thinking[a]
	if ok && choice.model == model {
		return choice.level
	}
	if a.project == "" {
		s := g.planning.current
		if s != nil && s.ID == a.session && len(s.Turns) > 0 {
			t := s.Turns[len(s.Turns)-1]
			if t.Model == model {
				return t.Thinking
			}
		}
	} else {
		w := &g.projects.workspace
		if w.id == a.project && w.thread == a.session {
			for _, c := range slices.Backward(w.choices) {
				if c.State == "user" {
					if c.TurnModel == model {
						return c.Thinking
					}
					break
				}
			}
		}
	}
	return ""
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
	selected := g.chatThinking(a, model)
	if len(levels) == 0 && selected == "" {
		return
	}
	dest := func(op, kind, target, name string) hud.Destination {
		return hud.Destination{Address: hud.ActionAddress{Operation: op, Kind: kind, Owner: a.session, Target: target}, Name: name, Path: "Chat / Thinking / " + name}
	}
	var choices []hud.Destination
	for _, level := range append([]domain.ThinkingLevel{""}, levels...) {
		d := dest("select", "chat-thinking", string(model.Name)+"/"+string(level), level.Label())
		choices = append(choices, d)
		g.planning.resultActions = append(g.planning.resultActions, catalogAction{d, func() {
			if g.planning.thinking == nil {
				g.planning.thinking = map[modelAddress]thinkingChoice{}
			}
			g.planning.thinking[a] = thinkingChoice{model: model, level: level}
			g.layoutDirty = true
		}})
	}
	open := func() {
		g.actions.contextBounds = g.planning.meter.bounds
		g.actionNotice("Thinking · "+model.Name+"\nCurrent setting: "+selected.Label(), choices)
	}
	g.projectButton(row, "Thinking", open)
	g.planning.resultActions = append(g.planning.resultActions, catalogAction{dest("open", "thinking-picker", a.session, "Thinking"), open})
}
