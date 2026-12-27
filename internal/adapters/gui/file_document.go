//go:build gui

// Keeps viewing, editing and draft recovery in one Projects detail pane.
// Every write uses the owner and base revision captured with the document.
package gui

import (
	"crypto/sha256"
	"errors"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
)

// Retain only the identity of an uncertain save for the current edit.
type documentSave struct {
	id, project, path, base string
	digest                  [32]byte
}

func (d documentSave) matches(q domain.WorkspaceRequest) bool {
	return d.id != "" && d.project == q.ProjectID && d.path == q.Path && d.base == q.Base && d.digest == sha256.Sum256([]byte(q.Text))
}

func (w *workspacePanel) rememberSave(q domain.WorkspaceRequest) {
	w.unconfirmed = documentSave{q.ID, q.ProjectID, q.Path, q.Base, sha256.Sum256([]byte(q.Text))}
}

func documentSaveFailure(project string, err error) string {
	switch {
	case errors.Is(err, domain.ErrSaveUnconfirmed):
		return "Save unconfirmed. Compare with the saved file or retry the same edit."
	case !strings.HasPrefix(project, "worker-"), errors.Is(err, httpapi.ErrDenied):
		return err.Error()
	case errors.Is(err, httpapi.ErrWorkspaceConflict):
		return "The saved file changed. Compare it with your draft before saving."
	default:
		return "Could not confirm the remote save. Compare with the saved file before retrying."
	}
}

func (w *workspacePanel) inlineDocumentError() bool {
	return w.mode == "file" && w.editing && w.chatError && w.report != ""
}

func (g *Game) fileDocument(c *widget.Container, w *workspacePanel) {
	c.AddChild(g.detailText(w.path))
	if w.surface == nil {
		w.surface = g.newDocumentSurface(w)
	} else {
		reattachEditor(w.surface.TextInput)
	}
	project, path, base, surface := w.id, w.path, w.base, w.surface
	current := func() bool {
		return g.currentWorkspacePage(project, "file") && w.path == path && w.base == base && w.surface == surface
	}
	if !w.editing {
		if w.readOnly {
			c.AddChild(g.detailText("Read-only · Cluster administrators can edit this file."))
		} else {
			g.projectButton(c, "Edit", func() {
				if current() {
					g.beginDocumentEdit(w)
				}
			})
			g.externalDocumentControls(c, w)
		}
	} else {
		if w.inlineDocumentError() {
			c.AddChild(g.detailText(w.report))
		}
		label := "Save"
		for _, p := range g.projects.rows {
			if p.ID == w.id && p.RemoteHost != "" {
				label = "Save to " + p.RemoteHost
				break
			}
		}
		g.projectButton(c, label, func() {
			if current() && w.editing && !w.readOnly && g.projects.pending == nil {
				g.workspaceRequest("save")
			}
		})
		cancel := "Cancel"
		reviewed := w.confirmation == "cancel-edit"
		if reviewed {
			cancel = "Discard changes?"
		}
		button := g.projectButton(c, cancel, func() {
			if current() && w.editing && reviewed == (w.confirmation == "cancel-edit") {
				g.cancelDocumentEdit(w)
			}
		})
		button.GetWidget().CustomData = cancel
		if w.report != "" && w.compared == "" {
			g.projectButton(c, "Compare with saved file", func() {
				if current() && w.editing && !w.readOnly {
					g.workspaceRequest("compare")
				}
			})
		}
		compared := w.compared
		if compared != "" {
			g.projectButton(c, "Keep draft against reviewed revision", func() {
				if current() && w.editing && !w.readOnly && w.compared == compared {
					g.workspaceRequest("rebase")
				}
			})
		}
	}
	if w.editing {
		g.multilineRow(c, "Document").AddChild(w.surface)
	} else {
		c.AddChild(w.surface)
	}
	tools := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2))))
	c.AddChild(tools)
	g.projectButton(tools, "Select all", func() {
		if current() {
			surface.anchor = 0
			surface.caret = len(surface.body)
			surface.syncIME()
		}
	})
	g.projectButton(tools, "Copy selection", func() {
		if current() {
			a, b := surface.anchor, surface.caret
			g.copyDocument(surface.body[min(a, b):max(a, b)])
		}
	})
	if w.editing {
		g.projectButton(tools, "Undo", func() {
			if current() {
				surface.history(&surface.undo, &surface.redo)
			}
		})
		g.projectButton(tools, "Redo", func() {
			if current() {
				surface.history(&surface.redo, &surface.undo)
			}
		})
		g.projectButton(tools, "Paste", func() {
			if current() && surface.editable() {
				g.pasteInto(surface.insert)
			}
		})
	}
}

func (w *workspacePanel) freezeDocument() {
	w.unconfirmed = documentSave{}
	w.readOnly = true
	w.editing = false
	w.compared = ""
	w.confirmation = ""
	if w.surface != nil {
		w.surface.ime.Cancel()
	}
	w.report = "Write access changed. This is your private draft. Reopen the file to check access and see the saved version."
}

func (g *Game) beginDocumentEdit(w *workspacePanel) {
	if w.readOnly || w.editing || g.projects.pending != nil {
		return
	}
	w.originalBase = w.base
	w.unconfirmed = documentSave{}
	w.original = strings.Join(w.lines, "\n")
	w.editing = true
	w.confirmation = ""
	w.report = ""
	if w.surface != nil {
		w.surface.undo = nil
		w.surface.redo = nil
	}
	g.layoutDirty = true
}
func (g *Game) cancelDocumentEdit(w *workspacePanel) {
	if g.projects.pending != nil {
		return
	}
	if strings.Join(w.lines, "\n") != w.original {
		if w.confirmation != "cancel-edit" {
			w.confirmation = "cancel-edit"
			g.layoutDirty = true
			return
		}
		oldBase, oldLines := w.base, w.lines
		w.base = w.originalBase
		w.lines = strings.Split(w.original, "\n")
		if !g.keepEditingDraft(w) {
			w.base, w.lines = oldBase, oldLines
			return
		}
	}
	w.editing = false
	w.unconfirmed = documentSave{}
	if w.surface != nil {
		w.surface.ime.Cancel()
	}
	w.surface = nil
	w.confirmation = ""
	w.report = ""
	w.compared = ""
	g.layoutDirty = true
}
