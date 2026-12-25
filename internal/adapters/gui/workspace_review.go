//go:build gui

// Keep review navigation separate from the button that confirms the operation.
// Deferred input from a previous page or the original button must be inert.
package gui

import (
	"encoding/hex"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
)

type workspaceControl struct {
	action, label, review string
}

func (w *workspacePanel) reviewControls() []workspaceControl {
	switch w.mode {
	case "file-options":
		return []workspaceControl{
			{"delete", "Delete " + w.path, "Review file deletion"},
			{"discard", "Discard draft", "Review draft removal"},
		}
	case "conflict":
		return []workspaceControl{{"resolve", "Resolve using saved file", "Review conflict resolution"}}
	case "branch":
		return []workspaceControl{{"switch", "Switch branch", "Review branch switch"}}
	}
	return nil
}

// Checkout paths and branch names cannot include NUL. Never put document
// text, a commit message or a terminal buffer in a navigation target.
func (w *workspacePanel) reviewKey(action string) string {
	branch := ""
	if w.mode == "branch" {
		branch = w.argument
	}
	return strings.Join([]string{action, w.id, w.mode, w.path, w.base, branch}, "\x00")
}

func (g *Game) workspaceReviewButtons(c *widget.Container) {
	for _, control := range g.projects.workspace.reviewControls() {
		g.workspaceActionButton(c, control)
	}
}

func (g *Game) workspaceActionButton(c *widget.Container, control workspaceControl) {
	w := &g.projects.workspace
	project, mode := w.id, w.mode
	key := w.reviewKey(control.action)
	reviewed := control.review != "" && w.confirmation == key
	label := control.label
	if reviewed {
		label = "Confirm " + label
	}
	button := g.projectButton(c, label, func() {
		if !g.currentWorkspacePage(project, mode) || w.reviewKey(control.action) != key || reviewed != (w.confirmation == key) {
			return
		}
		if control.review != "" && !reviewed {
			w.confirmation = key
			g.layoutDirty = true
			return
		}
		w.confirmation = ""
		g.workspaceRequest(control.action)
	})
	button.GetWidget().CustomData = label
}

func (g *Game) workspaceReviewActions(add registerAction) {
	w := &g.projects.workspace
	project, mode := w.id, w.mode
	if !g.currentWorkspacePage(project, mode) {
		return
	}
	for _, row := range w.gitRows() {
		if row.id != "" {
			add("workspace-"+mode, project, row.id, row.label, "Projects / Changes / "+mode+" / "+row.label, func() {
				g.openGitRow(row)
			})
		}
	}
	controls := w.reviewControls()
	name := w.path
	if mode == "branch" {
		name = w.argument
	}
	if mode == "file" && w.editing {
		controls = []workspaceControl{{"cancel-edit", "Cancel", "Review edit cancellation"}}
	}
	for _, control := range controls {
		key := w.reviewKey(control.action)
		path := "Projects / " + name + " / " + control.review
		add("workspace-review", project, key, control.review, path, func() {
			if !g.currentWorkspacePage(project, mode) || w.reviewKey(control.action) != key {
				return
			}
			if g.layoutDirty {
				g.rebuildUI(g.shell.Snapshot())
			}
			targets := g.bodyTargets()
			for i, target := range targets {
				label := focusLabel(target.w)
				if label == control.label || label == "Confirm "+control.label || control.action == "cancel-edit" && label == "Discard changes?" {
					g.focusBody(targets, i)
					return
				}
			}
		})
	}
}

// Reports can include a notice instead of rows. Never use display text as
// a revision expression, or a short commit prefix as a lookup key.
type gitRow struct {
	project, mode, id, label string
}

func (w *workspacePanel) gitRows() []gitRow {
	if w.mode != "history" && w.mode != "branches" || strings.HasPrefix(w.id, "worker-") {
		return nil
	}
	var rows []gitRow
	prefixes := map[string]int{}
	for line := range strings.SplitSeq(strings.Trim(w.report, "\n"), "\n") {
		if line == "" {
			continue
		}
		row := gitRow{project: w.id, mode: w.mode, label: line}
		if w.mode == "branches" {
			if !strings.ContainsAny(line, " \t\r") {
				row.id = line
			}
		} else {
			id, title, found := strings.Cut(line, " ")
			if found && len(id) == 40 {
				_, err := hex.DecodeString(id)
				if err == nil {
					row.id = id
					row.label = title
					prefixes[id[:8]]++
				}
			}
		}
		rows = append(rows, row)
	}
	if w.mode == "history" {
		for i, row := range rows {
			if row.id == "" {
				continue
			}
			short := row.id[:8]
			if prefixes[short] > 1 {
				short = row.id
			}
			rows[i].label += " · " + short
		}
	}
	return rows
}

func (g *Game) openGitRow(row gitRow) {
	w := &g.projects.workspace
	if row.id == "" || !g.currentWorkspacePage(row.project, row.mode) || !slices.Contains(w.gitRows(), row) {
		return
	}
	if row.mode == "branches" {
		g.workspaceGo("branch", "")
		w.argument = row.id
		return
	}
	g.workspaceGo("commit-detail", "")
	w.argument = row.id
	g.workspaceRequest("commit-detail")
}
