//go:build gui

// Edits the shared chat reasoning default and exposes the same choices to navigation.
// Standalone installations keep a local preference; cluster members read the replicated policy.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

var systemLevels = []domain.ThinkingLevel{"false", `"low"`, domain.MediumThinking, `"high"`}

func (g *Game) defaultThinking() domain.ThinkingLevel {
	level := g.prefs.Thinking
	if !level.SystemChoice() {
		level = domain.MediumThinking
	}
	var revision uint64
	for _, w := range g.serviceProjection.Devices {
		if w.ThinkingRevision > revision && w.SystemThinking.SystemChoice() {
			level = w.SystemThinking
			revision = w.ThinkingRevision
		}
	}
	return level
}
func (g *Game) openThinkingSettings() {
	g.prefs.thinkingPicker = true
	g.prefs.titlePicker = false
	g.prefs.pane = nil
	g.layoutDirty = true
}
func (g *Game) closeThinkingSettings() {
	g.prefs.thinkingPicker = false
	g.prefs.reveal = "thinking-default"
	g.layoutDirty = true
}
func (g *Game) chooseSystemThinking(level domain.ThinkingLevel) {
	p := g.prefs.Preferences
	p.Thinking = level
	store, ok := g.runtimeInfo.Queries.(interface {
		SaveSystemThinking(context.Context, domain.ThinkingLevel) error
	})
	if g.prefs.pending != nil {
		return
	}
	if ok {
		result := make(chan error, 1)
		g.prefs.next = p
		g.prefs.pending = result
		go func() {
			result <- store.SaveSystemThinking(context.Background(), level)
		}()
	} else {
		g.savePreferences(p)
	}
	g.closeThinkingSettings()
}
func (g *Game) thinkingSettingsPage() *widget.Container {
	c := planningColumn()
	c.AddChild(g.planningIcon("1f519", "Back to Settings", g.closeThinkingSettings), widget.NewText(widget.TextOpts.Text("Default thinking level", g.pageTitleFace, g.theme.LabelTheme.Color.Idle)), g.detailText("Applies to chats using the system default. Models with an on/off switch use On for any positive level."))
	for _, level := range systemLevels {
		label := level.Label()
		if level == g.defaultThinking() {
			label += " ✓"
		}
		g.projectButton(c, label, func() {
			g.chooseSystemThinking(level)
		})
	}
	return c
}
func (g *Game) thinkingSettingsActions(add registerAction, index int) {
	owner := string(hud.TabSettings)
	add("screen", owner, "thinking-default", "Choose thinking level", "Settings / Default thinking level / Choose level", func() {
		g.selectTab(index, nil)
		g.openThinkingSettings()
	})
	if g.prefs.thinkingPicker {
		for _, level := range systemLevels {
			add("thinking-default", owner, string(level), level.Label(), "Settings / Default thinking level / "+level.Label(), func() {
				g.chooseSystemThinking(level)
			})
		}
	}
}
