//go:build gui

// Bind project record removal to the currently visible local registration.
// Command discovery can focus the control but cannot authorize removal.
package gui

import (
	"context"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func (g *Game) removalTarget() domain.Project {
	f := &g.projects
	i := g.selectedSections[hud.TabProjects] - len(projectEntrySections)
	if g.shell.Snapshot().ActiveTab().ID() != hud.TabProjects || g.collapsed() && !g.detailOpen[hud.TabProjects] {
		return domain.Project{}
	}
	if f.store == nil || f.pending != nil || i < 0 || i >= len(f.rows) {
		return domain.Project{}
	}
	p := f.rows[i]
	if p.RemoteHost != "" || strings.HasPrefix(p.ID, "worker-") || f.editID == p.ID || f.withdrawnProject == p.ID {
		return domain.Project{}
	}
	if f.workspace.id == p.ID && f.workspace.mode != "registration" {
		return domain.Project{}
	}
	return p
}

func (g *Game) resetRemovalControl() {
	f := &g.projects
	f.removeButton = nil
	if f.removeID != "" && (g.actions.mode != "" || g.removalTarget().ID != f.removeID) {
		f.removeID = ""
	}
}

func (g *Game) removalButton(c *widget.Container, p domain.Project) {
	if p.ID == "" || g.removalTarget().ID != p.ID {
		return
	}
	f := &g.projects
	confirm := f.removeID == p.ID
	label := "Remove from list"
	if confirm {
		label = "Confirm removal of project records"
	}
	var button *widget.Button
	button = g.projectButton(c, label, func() {
		if f.removeButton != button || g.removalTarget().ID != p.ID {
			return
		}
		f.removeButton = nil
		if !confirm {
			f.removeID = p.ID
			g.layoutDirty = true
			return
		}
		if f.removeID != p.ID {
			return
		}
		f.removeID = ""
		store := f.store
		g.changeProjects(func(ctx context.Context) error {
			return store.RemoveProject(ctx, p.ID)
		})
		delete(g.selectedSections, hud.TabProjects)
		g.detailOpen[hud.TabProjects] = false
	})
	f.removeButton = button
}

func (g *Game) registrationActions(add registerAction) {
	p := g.removalTarget()
	if p.ID == "" {
		return
	}
	path := "Projects / " + g.projectTitle(p) + " / Repository details / Review project removal"
	add("registration-review", p.ID, "remove", "Review project removal", path, func() {
		if g.removalTarget().ID != p.ID {
			return
		}
		if g.layoutDirty || g.projects.removeButton == nil {
			g.rebuildUI(g.shell.Snapshot())
		}
		targets := g.bodyTargets()
		for i, target := range targets {
			if target.w == g.projects.removeButton {
				g.focusBody(targets, i)
				return
			}
		}
	})
}
