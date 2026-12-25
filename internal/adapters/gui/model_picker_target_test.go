//go:build gui

// Hold rendered controls and directory callbacks across changing owner reports.
// The fake store captures writes without contacting any model or project.
package gui

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

type pickerWrites struct {
	ServiceQueries
	modelStore
	edits chan domain.ModelEdit
}

func (r *pickerWrites) SaveChatModel(_ context.Context, e domain.ModelEdit) (domain.ModelSettings, error) {
	r.edits <- e
	return domain.ModelSettings{Session: e.Model}, nil
}

func TestModelPickerTarget(t *testing.T) {
	for _, project := range []string{"", "p"} {
		for _, width := range []int{390, 1280} {
			g := renderedChatFixture(t, width, project)
			r := &pickerWrites{ServiceQueries: g.runtimeInfo.Queries, edits: make(chan domain.ModelEdit, 5)}
			g.runtimeInfo.Queries = r
			a := domain.ModelRef{Provider: "ollama", Name: "alpha", Digest: "one"}
			b := domain.ModelRef{Provider: "ollama", Name: "beta", Digest: "two"}
			addr, ok := g.modelAddress()
			if !ok {
				t.Fatal("chat not active")
			}
			p := &g.planning.picker
			*p = modelPicker{address: addr, loaded: true, settings: domain.ModelSettings{Session: a, CanDefault: true}, options: []domain.ModelOption{{Model: a}, {Model: b}}, next: time.Now().Add(time.Hour)}
			g.openModels()
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			var button *widget.Button
			for _, target := range g.bodyTargets() {
				if strings.Join(strings.Fields(focusLabel(target.w)), " ") == "Save for this chat" {
					button = target.w.(*widget.Button)
				}
			}
			if button == nil {
				t.Fatal("missing save", project, width)
			}
			type item struct {
				id  string
				run func()
			}
			actions := func() map[string]item {
				out := map[string]item{}
				g.modelActions(func(kind, owner, id, name, path string, run func()) {
					out[name] = item{id, run}
				})
				return out
			}
			initial := actions()
			save := initial["Save for this chat"]
			def := initial["Set as default"]
			if save.run == nil || def.run == nil {
				t.Fatal("missing directory controls")
			}
			p.selected = b
			button.Click()
			event.ExecuteDeferred()
			if p.saving {
				t.Fatal("old Save button wrote the replacement selection")
			}
			save.run()
			if p.saving || save.id == actions()["Save for this chat"].id {
				t.Fatal("save action followed replacement model")
			}
			p.selected = a
			p.settings.Default.Revision++
			def.run()
			if p.saving || def.id == actions()["Set as default"].id {
				t.Fatal("default followed new revision")
			}
			current := actions()["Set as default"]
			p.settings.CanDefault = false
			current.run()
			if p.saving || actions()["Set as default"].run != nil {
				t.Fatal("withdrawal ignored")
			}
			p.settings.CanDefault = true
			p.address.session = "different"
			current.run()
			if p.saving {
				t.Fatal("changed session accepted")
			}
			p.address = addr
			g.closeModels()
			current.run()
			if p.saving {
				t.Fatal("closed picker accepted a write")
			}
			g.openModels()
			actions()["Set as default"].run()
			select {
			case edit := <-r.edits:
				if edit.Project != project || edit.Session != addr.session || edit.Model != a || !edit.Default || edit.Expected != p.settings.Default {
					t.Fatal("wrong write target")
				}
			case <-time.After(2 * time.Second):
				t.Fatal("missing current save")
			}
		}
	}
}

func TestContextTarget(t *testing.T) {
	for _, project := range []string{"", "p"} {
		for _, width := range []int{390, 1280} {
			g := renderedChatFixture(t, width, project)
			a, ok := g.modelAddress()
			if !ok {
				t.Fatal("no active chat")
			}
			r := &pickerWrites{ServiceQueries: g.runtimeInfo.Queries, edits: make(chan domain.ModelEdit, 5)}
			g.runtimeInfo.Queries = r
			m := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "one"}
			p := &g.planning.picker
			*p = modelPicker{address: a, loaded: true, settings: domain.ModelSettings{Session: m, CanDefault: true}, options: []domain.ModelOption{{Model: m, ContextTokens: 65536}}}
			get := func(kind string) catalogAction {
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				for _, c := range g.actionCatalog() {
					if c.Address.Kind == kind && strings.Contains(c.Name, "32K") {
						return c
					}
				}
				t.Fatal("context action missing", kind, project, width)
				return catalogAction{}
			}
			save := get("chat-context-save")
			def := get("chat-context-default")
			p.options[0].ContextTokens = 8192
			save.open()
			if g.contextOverride(a) != 0 || g.projects.pending != nil {
				t.Fatal("old context exceeded updated capacity")
			}
			p.options[0].ContextTokens = 65536
			p.settings.Default.Revision++
			def.open()
			if p.saving || def.Address == get("chat-context-default").Address {
				t.Fatal("default revision changed underneath chooser")
			}
			p.settings.Session.Digest = "two"
			save.open()
			if g.contextOverride(a) != 0 || g.projects.pending != nil {
				t.Fatal("old context applied to another model")
			}
		}
	}
}

func TestThinkingTarget(t *testing.T) {
	for _, project := range []string{"", "p"} {
		for _, width := range []int{390, 1280} {
			g := renderedChatFixture(t, width, project)
			a, ok := g.modelAddress()
			if !ok {
				t.Fatal("inactive chat")
			}
			g.projects.workspace.chatDraft = true
			m := domain.ModelRef{Provider: "ollama", Name: "example", Digest: "one"}
			levels := &domain.ThinkingOptions{Values: []json.RawMessage{json.RawMessage("true"), json.RawMessage("false")}}
			p := &g.planning.picker
			*p = modelPicker{address: a, loaded: true, settings: domain.ModelSettings{Session: m}, options: []domain.ModelOption{{Model: m, Offerings: []domain.ModelOffering{{Fresh: true, Thinking: levels}}}}}
			get := func() catalogAction {
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				for _, c := range g.actionCatalog() {
					if c.Address.Kind == "chat-thinking" && c.Name == "Off" {
						return c
					}
				}
				t.Fatal("no thinking choice", project, width)
				return catalogAction{}
			}
			action := get()
			p.options[0].Offerings[0].Fresh = false
			action.open()
			if g.thinkingOverride(a) != "" {
				t.Fatal("accepted expired capability")
			}
			p.options[0].Offerings[0].Fresh = true
			p.settings.Session.Digest = "two"
			p.options[0].Model = p.settings.Session
			action.open()
			if g.thinkingOverride(a) != "" || get().Address == action.Address {
				t.Fatal("same name redirected choice")
			}
			get().open()
			if g.thinkingOverride(a) != "false" {
				t.Fatal("fresh choice rejected")
			}
		}
	}
}
