//go:build gui

// Projects the existing HUD action directory at send time, without invoking any action.
// Shared project turns carry action kinds only, never private names from other screens.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/domain"
	"slices"
)

func (g *Game) chatKnowledge(private bool) *domain.ChatKnowledge {
	k := &domain.ChatKnowledge{}
	var rows []string
	for _, item := range g.actionCatalog() {
		row := item.Address.Kind
		if private {
			row = item.Path
		}
		rows = append(rows, row)
	}
	slices.Sort(rows)
	total := 0
	for _, row := range slices.Compact(rows) {
		if !domain.AddKnowledgeRow(&k.Actions, &total, row) {
			k.ActionsPartial = true
		}
	}
	return k
}
