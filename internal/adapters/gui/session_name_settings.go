//go:build gui

// Offers the local naming preference and a selector populated from worker inventory.
// The default remains selectable before any node downloads it.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"slices"
)

func (g *Game) openTitleModels() {
	g.prefs.titlePicker = true
	g.prefs.thinkingPicker = false
	g.prefs.pane = nil
	g.prefs.reveal = ""
	g.prefs.revealWidget = nil
	choices := []string{domain.DefaultTitleModel}
	if g.prefs.TitleModel != "" && g.prefs.TitleModel != domain.DefaultTitleModel {
		choices = append(choices, g.prefs.TitleModel)
	}
	store, ok := g.runtimeInfo.Queries.(modelStore)
	if ok {
		options, err := store.AvailableChatModels(context.Background())
		if err != nil {
			g.prefs.message = "Could not read the model directory."
		}
		for _, o := range options {
			if domain.ValidTitleModel(o.Model.Name) && !slices.Contains(choices, o.Model.Name) {
				choices = append(choices, o.Model.Name)
			}
		}
	}
	g.prefs.titleChoices = choices
	g.layoutDirty = true
}
func (g *Game) chooseTitleModel(name string) {
	p := g.prefs.Preferences
	p.TitleModel = name
	g.savePreferences(p)
	g.closeTitleModels()
}
func (g *Game) closeTitleModels() {
	g.prefs.titlePicker = false
	g.prefs.reveal = "session-names"
	g.layoutDirty = true
}
func (g *Game) titleSettings(c *widget.Container) {
	g.projectButton(c, "Naming model · "+g.prefs.TitleModel, g.openTitleModels)
	c.AddChild(widget.NewCheckbox(widget.CheckboxOpts.Text("Automatically download on all inference nodes", g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color), widget.CheckboxOpts.Image(g.theme.CheckboxTheme.Image), widget.CheckboxOpts.InitialState(checkedState(g.prefs.DownloadTitleModel)), widget.CheckboxOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, 44)), widget.CheckboxOpts.StateChangedHandler(func(a *widget.CheckboxChangedEventArgs) {
		p := g.prefs.Preferences
		p.DownloadTitleModel = a.State == widget.WidgetChecked
		g.savePreferences(p)
	})))
	if g.prefs.message != "" {
		c.AddChild(g.detailText(g.prefs.message))
	}
}
func (g *Game) titleModelPage(c *widget.Container) {
	c.AddChild(g.planningIcon("1f519", "Back to Settings", g.closeTitleModels), g.hudText("Chat session naming model"))
	for _, name := range g.prefs.titleChoices {
		g.projectButton(c, name, func() {
			g.chooseTitleModel(name)
		})
	}
}

func (g *Game) settingsPage(tab hud.Tab) *widget.Container {
	if g.prefs.thinkingPicker {
		return g.thinkingSettingsPage()
	}
	if !g.prefs.titlePicker {
		return g.buildSettingsContent(tab)
	}
	page := planningColumn()
	g.titleModelPage(page)
	return page
}
