//go:build gui

// Labels global model versions consistently across chat and voice discovery.
// Project model choices retain their provider and worker details.
package gui

import (
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
)

func (p *modelPicker) displayDefault() domain.ModelRef {
	m := p.settings.Default.Model
	if p.address.project == "" {
		return domain.ResolveGlobalModel(m, p.options)
	}
	return m
}

func (p *modelPicker) optionLabel(m domain.ModelRef, options []domain.ModelOption, details bool) string {
	if p.address.project != "" {
		if details {
			for _, o := range options {
				if o.Model == m && len(o.Nodes) > 0 {
					return m.Name + " · " + m.Provider + " · " + strings.Join(o.Nodes, ", ")
				}
			}
		}
		return m.Name
	}
	suffix := ""
	for _, o := range options {
		if o.Model != m || len(o.Offerings) == 0 {
			continue
		}
		suffix = " · No enabled Chat Pool worker"
		for _, offer := range o.Offerings {
			if !offer.ChatDisabled {
				suffix = ""
				break
			}
		}
	}
	digest := strings.TrimPrefix(m.Digest, "sha256:")
	size := min(8, len(digest))
	duplicate := false
	for _, o := range options {
		other := o.Model
		if other.Name != m.Name || other == m {
			continue
		}
		duplicate = true
		peer := strings.TrimPrefix(other.Digest, "sha256:")
		for size < len(digest) && strings.HasPrefix(peer, digest[:size]) {
			size++
		}
	}
	if duplicate && size > 0 {
		return m.Name + " · " + digest[:size] + suffix
	}
	return m.Name + suffix
}
func (g *Game) modelActions(add registerAction) {
	addr, active := g.modelAddress()
	if !active {
		return
	}
	owner := addr.project + "/" + addr.session
	if !g.modelPageOpen() {
		if addr.project != "" {
			add("chat-model", owner, "choose", "Choose chat model", "Project chat / Choose model", g.openModels)
		}
		return
	}
	p := &g.planning.picker
	if p.saving {
		return
	}
	add("chat-model", owner, "cancel", "Cancel model selection", "Chat / Model / Cancel", g.closeModels)
	if p.available(p.selected) {
		add("chat-model", owner, "save", "Save for this chat", "Chat / Model / Save", func() {
			g.saveModel(false)
		})
		if p.settings.CanDefault {
			add("chat-model", owner, "default", "Set as default", "Chat / Model / Set default", func() {
				g.saveModel(true)
			})
		}
	}
	list := p.choices()
	for _, o := range list {
		if !p.available(o.Model) {
			continue
		}
		key, _ := json.Marshal(o.Model)
		label := p.optionLabel(o.Model, list, false)
		path := "Chat / Model / " + label
		if addr.project != "" {
			path += " / " + strings.Join(o.Nodes, ", ")
		}
		add("choose-model", owner, string(key), label, path, func() {
			p.selected = o.Model
			p.changed = true
			p.op = ""
			g.layoutDirty = true
		})
	}
}
