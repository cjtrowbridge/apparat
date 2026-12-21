//go:build gui

// Builds the selector and pins repository entry actions above its viewport.
// Uses HUD sections and EbitenUI layout widgets.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const selectorListInset = 8

func projectEntryAction(kind hud.ContentKind) bool {
	return kind == newRepoForm
}

// Scroll the final row clear of the floating microphone without changing
// the viewport, chat anchoring or the height of fixed action toolbars.
func listBottomInset(clearPTT bool, standard int) int {
	if clearPTT {
		return 2*pttRadius + pttMargin + bodyGap
	}
	return standard
}

func (game *Game) selectorRows() *widget.Container {
	return game.selectorRowsWithInset(8)
}

func (game *Game) selectorRowsWithInset(bottom int) *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(4),
			widget.RowLayoutOpts.Padding(&widget.Insets{Left: selectorListInset, Right: selectorListInset, Top: 8, Bottom: bottom}),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(max(0, game.masterListWidth()-scrollbarGutter), 0),
		),
	)
}

func (game *Game) buildMasterList(tabData hud.Tab, layoutData interface{}) widget.PreferredSizeLocateableWidget {
	clearPTT := game.collapsed() && (tabData.ID() == hud.TabProjects || tabData.ID() == hud.TabCluster)
	listContainer := game.selectorRowsWithInset(listBottomInset(clearPTT, 8))
	if tabData.ID() == hud.TabProjects && game.projects.store != nil {
		game.projectButton(listContainer, "Refresh", game.refreshProjects)
	} else if tabData.ID() == hud.TabCluster {
		game.deviceAlerts(listContainer)
		game.projectButton(listContainer, "Refresh", game.refreshCluster)
	}
	var actions *widget.Container
	for index, section := range tabData.Sections {
		if section.IsSelectorHeading() {
			listContainer.AddChild(game.selectorHeading(section))
			if tabData.ID() == hud.TabProjects && game.projects.store != nil {
				message, busy := game.projectCatalogStatus()
				game.readStatus(listContainer, message, busy, game.masterPanePreferredWidth()-scrollbarGutter-32)
			}
			continue
		}
		sectionIndex := index
		btn, subtitle := game.sectionButton(tabData, section, sectionIndex)
		if tabData.ID() != hud.TabCluster && game.selectedSectionIndex(tabData) == index {
			btn.SetState(widget.WidgetChecked)
		}
		hasIcon := tabData.ID() == hud.TabProjects && (section.HasConfiguredActions || section.ContentKind == hud.ContentPipeline)
		if section.ActionID == "add-new-device" || tabData.ID() == hud.TabProjects && projectEntryAction(section.ContentKind) {
			if actions == nil && section.ActionID != "add-new-device" {
				actions = game.selectorRows()
			}
			row := leadingIconRow(btn, "2795")
			if section.ActionID == "add-new-device" {
				listContainer.AddChild(row)
			} else {
				actions.AddChild(row)
			}
			continue
		}
		if subtitle != nil || hasIcon || section.SelectorIcon != "" || section.CenterIcon != "" || section.CapabilityIcon != "" {
			row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
				widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
			btn.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
			row.AddChild(btn)
			if section.CenterIcon != "" {
				label := wrapSelectorLabel(section.Title, *game.theme.ButtonTheme.TextFace, game.masterPanePreferredWidth()-scrollbarGutter-2*selectorListInset-52)
				width, _ := text.Measure(label, *game.theme.ButtonTheme.TextFace, 0)
				row.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(emojiIcon(section.CenterIcon)), widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionCenter, VerticalPosition: widget.AnchorLayoutPositionCenter, Padding: &widget.Insets{Right: int(width) + 8}}))))
			}
			if section.CurrentDevice {
				row.AddChild(leadingIcon("1f3af"))
			}
			if subtitle != nil {
				row.AddChild(subtitle)
			}
			if section.CapabilityIcon != "" {
				row.AddChild(trailingSelectorIcon(section.CapabilityIcon, 12))
			}
			if hasIcon || section.SelectorIcon != "" {
				icon := section.SelectorIcon
				if icon == "" {
					icon = "1f9e0"
				}
				right := 12
				if section.CapabilityIcon != "" {
					right += tabIconSize + 4
				}
				row.AddChild(trailingSelectorIcon(icon, right))
			}
			listContainer.AddChild(row)
		} else {
			listContainer.AddChild(btn)
		}
	}
	scroll := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(listContainer),
		widget.ScrollContainerOpts.Image(createScrollContainerImage()),
		widget.ScrollContainerOpts.StretchContentWidth(),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(layoutData)),
	)
	game.masterScroll.restore(string(tabData.ID()), scroll, game)
	game.registerVerticalScroll(scroll)
	if actions == nil {
		return boundPreferredWidth(scroll, game.masterPanePreferredWidth)
	}
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(layoutData)))
	scroll.GetWidget().LayoutData = widget.GridLayoutData{}
	box.AddChild(actions, scroll)
	return boundPreferredWidth(box, game.masterPanePreferredWidth)
}

func trailingSelectorIcon(icon string, right int) *widget.Graphic {
	return widget.NewGraphic(widget.GraphicOpts.Image(emojiIcon(icon)), widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd, VerticalPosition: widget.AnchorLayoutPositionCenter, Padding: &widget.Insets{Right: right},
	})))
}

func leadingIconRow(btn *widget.Button, icon string) *widget.Container {
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	btn.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	row.AddChild(btn, leadingIcon(icon))
	return row
}
func leadingIcon(icon string) *widget.Graphic {
	return widget.NewGraphic(widget.GraphicOpts.Image(emojiIcon(icon)),
		widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			VerticalPosition: widget.AnchorLayoutPositionCenter, Padding: &widget.Insets{Left: 12},
		})))
}

func (game *Game) selectSection(tabID hud.TabID, index int) {
	var pool string
	for _, tabData := range game.shell.Snapshot().Tabs {
		tabData = game.presentedTab(tabData)
		if tabData.ID() == tabID {
			if !tabData.IsSelectableSection(index) {
				return
			}
			if tabID == hud.TabCluster {
				pool = sectionPool(tabData.Sections[index])
			}
		}
	}
	if tabID == hud.TabProjects && !game.selectProjectEntry(index) {
		return
	}
	if tabID == hud.TabCluster {
		game.cluster.stack = nil
		game.cluster.pending = nil
		game.leavePeer()
	}
	game.selectedSections[tabID] = index
	if pool != "" {
		game.clusterOpen(domain.ClusterRoute{Page: "pool", Pool: pool})
		return
	}
	if game.collapsed() {
		game.detailOpen[tabID] = true
	}
	game.rebuildUI(game.shell.Snapshot())
}
func (game *Game) addHeading(shell *widget.Container, title string, id hud.TabID) {
	if id == hud.TabGlobalSession {
		title = "Global Planning Agent"
	}
	heading := widget.NewText(
		widget.TextOpts.Text(title, game.pageTitleFace, game.theme.ButtonTheme.TextColor.Idle),
		widget.TextOpts.MaxWidth(float64(game.hudPreferredWidth())),
	)
	if id == hud.TabCluster {
		shell.AddChild(game.clusterHeader(heading))
	} else {
		game.cluster.gear = nil
		if id == hud.TabGlobalSession {
			group := planningColumn()
			group.AddChild(heading, widget.NewText(widget.TextOpts.Text("Ask what’s happening across every project and node in your cluster.", game.theme.ButtonTheme.TextFace, game.theme.ButtonTheme.TextColor.Idle), widget.TextOpts.MaxWidth(float64(game.hudPreferredWidth()))))
			shell.AddChild(group)
			return
		}
		shell.AddChild(heading)
	}
}
