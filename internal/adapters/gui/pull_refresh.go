//go:build gui

// Shares read-only refresh between touch, mouse and accessible controls.
// The release must still belong to the same list and route as the press.
package gui

import (
	"context"
	"fmt"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

type pullGesture struct {
	x, y, distance int
	scope          string
}

const pullThreshold = 76

func (p *pullGesture) move(x, y int, single bool) {
	if p.scope == "" {
		return
	}
	if !single || x-p.x > 42 || p.x-x > 42 || y < p.y || y-p.y+18 < p.distance {
		*p = pullGesture{}
		return
	}
	p.distance = y - p.y
}
func (g *Game) beginPull(x, y int) {
	g.pull = pullGesture{}
	if g.bodyScroll == nil || g.bodyScroll.ScrollTop > 0 {
		return
	}
	scope, _ := g.refreshTarget(g.bodyScroll)
	g.pull = pullGesture{x: x, y: y, scope: scope}
}
func (g *Game) releasePull() {
	p := g.pull
	g.pull = pullGesture{}
	if p.scope == "" || p.distance < pullThreshold || !ebiten.IsFocused() {
		return
	}
	key, run := g.refreshTarget(g.bodyScroll)
	if key == p.scope && run != nil {
		g.bodyScrollDragMoved = true
		run()
	}
}
func (g *Game) refreshTarget(pane *widget.ScrollContainer) (string, func()) {
	if pane == nil || g.actions.mode != "" {
		return "", nil
	}
	switch g.shell.Snapshot().ActiveTab().ID() {
	case hud.TabProjects:
		if pane == g.masterScroll.pane && g.projects.store != nil {
			return "projects", g.refreshProjects
		}
		if pane == g.detailScroll.pane && g.inWorkspace() {
			w := &g.projects.workspace
			if g.workspaceRefreshAction() != "" {
				return fmt.Sprint(w.id, "/", w.mode, "/", w.path), g.refreshWorkspace
			}
		}
	case hud.TabCluster:
		if pane == g.masterScroll.pane {
			return "cluster", g.refreshCluster
		}
		if pane == g.detailScroll.pane {
			if g.lan.selected != "" || g.lan.claim != nil {
				return "", nil
			}
			f := g.clusterTop()
			if f != nil && (f.form != nil || f.page.SavePools != nil || f.route.Page == "remove-worker") {
				return "", nil
			}
			return "detail/" + g.detailScroll.key, g.refreshCluster
		}
	case hud.TabGlobalSession:
		if pane == g.planning.historyPane {
			return "history", g.refreshHistory
		}
	}
	return "", nil
}
func workspaceRead(w *workspacePanel) string {
	if w.confirmation != "" {
		return ""
	}
	switch w.mode {
	case "files":
		return "list"
	case "chat", "threads":
		return "threads"
	case "terminal":
		return "terminal-list"
	case "tasks", "runs", "branches", "history", "changes":
		return w.mode
	}
	return ""
}
func (g *Game) workspaceRefreshAction() string {
	f := &g.projects
	if f.withdrawnProject != "" && f.workspace.id == f.withdrawnProject {
		return ""
	}
	return workspaceRead(&f.workspace)
}
func (g *Game) refreshWorkspace() {
	action := g.workspaceRefreshAction()
	if action != "" && g.projects.pending == nil {
		g.workspaceRequest(action)
	}
}
func (g *Game) refreshProjects() {
	g.changeProjects(func(context.Context) error {
		return nil
	})
}
func (g *Game) refreshHistory() {
	g.planning.sync.next = time.Time{}
}
func (g *Game) refreshCluster() {
	if g.lan.active && g.lan.selected == "" && g.lan.claim == nil {
		g.lan.next = time.Time{}
		if g.runtimeInfo.BrowseLAN == nil && g.lan.device != "" {
			g.startLAN(g.lan.device)
		}
	}
	source, ok := g.runtimeInfo.Queries.(interface{ RequestSync() })
	if ok {
		source.RequestSync()
	}
	f := g.clusterTop()
	if f != nil && f.form == nil && f.page.SavePools == nil && f.route.Page != "remove-worker" {
		g.clusterLoad()
	}
	g.clipboardNotice = clipboardNotice{"Refreshing cluster…", time.Now().Add(2 * time.Second)}
}
func (g *Game) replaceProjects(rows []domain.Project) {
	i := g.selectedSections[hud.TabProjects] - len(projectEntrySections)
	if i >= 0 && i < len(g.projects.rows) {
		id := g.projects.rows[i].ID
		delete(g.selectedSections, hud.TabProjects)
		for j, row := range rows {
			if row.ID == id {
				g.selectedSections[hud.TabProjects] = j + len(projectEntrySections)
				break
			}
		}
		// A catalog refresh can omit an offline owner or a removed checkout.
		// Never leave a narrow display in detail mode without a selected row.
		_, retained := g.selectedSections[hud.TabProjects]
		if !retained {
			g.detailOpen[hud.TabProjects] = false
		}
	}
	g.projects.removeID, g.projects.removeButton = "", nil
	g.projects.rows = rows
	f := &g.projects
	if f.withdrawnProject != "" {
		id := f.withdrawnProject
		f.withdrawnProject = ""
		for _, row := range rows {
			if row.ID == id {
				return
			}
		}
		if f.workspace.id == id && f.workspace.mode == "files" {
			f.workspace = workspacePanel{}
			g.detailOpen[hud.TabProjects] = false
		}
	}
}
func (g *Game) refreshActions(add registerAction) {
	switch g.shell.Snapshot().ActiveTab().ID() {
	case hud.TabProjects:
		if g.projects.store != nil {
			add("refresh", "projects", "catalog", "Refresh projects", "Projects / Refresh projects", g.refreshProjects)
		}
		if g.inWorkspace() && g.workspaceRefreshAction() != "" {
			add("refresh", g.projects.workspace.id, g.projects.workspace.mode, "Refresh list", "Projects / Refresh list", g.refreshWorkspace)
		}
	case hud.TabCluster:
		add("refresh", "cluster", "inventory", "Refresh cluster", "Cluster / Refresh cluster", g.refreshCluster)
	case hud.TabGlobalSession:
		add("refresh", "planning", "sessions", "Refresh session history", "Session history / Refresh", g.refreshHistory)
	}
}
