//go:build gui

// Labels global model versions consistently across chat and voice discovery.
// Project model choices retain their provider and worker details.
package gui

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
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

// A deferred click and a directory lookup must refer to the same visible choice.
type pickerTarget struct {
	Address           modelAddress
	Selected, Session domain.ModelRef
	Default           domain.ModelDefault
}

func (p *modelPicker) target() pickerTarget {
	return pickerTarget{p.address, p.selected, p.settings.Session, p.settings.Default}
}

func (t pickerTarget) key(op string) string {
	if op != "default" {
		t.Default = domain.ModelDefault{}
	}
	raw, _ := json.Marshal([]any{t.Address.project, t.Address.session, t.Selected, t.Session, t.Default})
	return fmt.Sprintf("%s/%x", op, sha256.Sum256(raw))
}

func (g *Game) pickerCurrent(t pickerTarget) bool {
	addr, active := g.modelAddress()
	p := &g.planning.picker
	return active && g.modelPageOpen() && !p.saving && addr == t.Address && p.address == addr
}

func (g *Game) pickModel(t pickerTarget, m domain.ModelRef) {
	p := &g.planning.picker
	if !g.pickerCurrent(t) || !p.loaded || !p.available(m) {
		return
	}
	p.selected = m
	p.changed = true
	p.op = ""
	p.notice = ""
	g.layoutDirty = true
}

func (g *Game) cancelPicker(t pickerTarget) {
	if g.pickerCurrent(t) {
		g.closeModels()
	}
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
	t := p.target()
	if !g.pickerCurrent(t) {
		return
	}
	add("chat-model", owner, "cancel", "Cancel model selection", "Chat / Model / Cancel", func() {
		g.cancelPicker(t)
	})
	if !p.loaded {
		return
	}
	if p.available(p.selected) {
		add("chat-model", owner, t.key("save"), "Save for this chat", "Chat / Model / Save", func() {
			g.saveModel(t, false)
		})
		if p.settings.CanDefault {
			add("chat-model", owner, t.key("default"), "Set as default", "Chat / Model / Set default", func() {
				g.saveModel(t, true)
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
			g.pickModel(t, o.Model)
		})
	}
}

// Show the observed attempt independently of the next eligible Copy source.
func (g *Game) attemptDetails(d domain.ClusterDevice, state domain.ModelSetup, names map[string]string) string {
	valid := state.Total > 0 && state.Completed >= 0 && state.Completed <= state.Total
	var parts []string
	if state.Source != "" {
		source := "LAN peer"
		for _, peer := range g.serviceProjection.Devices {
			if peer.Cluster == d.Cluster && peer.Fingerprint == state.Source && providerVisible(peer) && !peer.Joining && !peer.ParticipationPending && names[state.Source] != "" {
				source = names[state.Source]
				break
			}
		}
		parts = append(parts, "From "+source)
	} else if state.Phase == "Downloading" || state.Phase == "Download failed" || valid && (state.Phase == "Interrupted" || state.Phase == "Cancelled") {
		parts = append(parts, "From registry")
	}
	if valid {
		parts = append(parts, fmt.Sprintf("%d of %d bytes", state.Completed, state.Total))
	}
	return strings.Join(parts, " ")
}
