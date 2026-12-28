//go:build gui

// A lost private reply must not turn an explicit retry into a new file write.
// Record requests from a disposable editor without accessing a checkout.
package gui

import (
	"context"
	"errors"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
)

type saveProbe struct {
	ServiceQueries
	failure error
}

func (p *saveProbe) Workspace(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	return domain.WorkspaceView{}, p.failure
}

func TestDocumentSaveRetry(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		p := &saveProbe{g.runtimeInfo.Queries, domain.ErrSaveUnconfirmed}
		g.runtimeInfo.Queries = p
		w := &g.projects.workspace
		*w = workspacePanel{id: "worker-fixture/project", mode: "file", path: "doc", base: "revision", editing: true, lines: []string{"first"}}
		save := func() string {
			t.Helper()
			g.workspaceRequest("save")
			result := <-g.projects.pending
			g.projects.pending = nil
			g.applyWorkspace(result.workspace)
			q := result.workspace.request
			if !domain.ValidID(q.ID) || q.Text != w.lines[0] || !w.editing || g.projects.pending != nil {
				t.Fatal("lost input or dispatched an automatic write")
			}
			return q.ID
		}
		first := save()
		pane := widget.NewContainer()
		g.fileDocument(pane, w)
		pane.Validate()
		if w.report != "Save unconfirmed. Compare with the saved file or retry the same edit." || findButtonByLabel(pane, "Compare with saved file") == nil || findButtonByLabel(pane, "Save") == nil {
			t.Fatal("missing review or retry after an unconfirmed save", width)
		}
		if save() != first {
			t.Fatal("explicit retry abandoned the original operation")
		}
		for _, change := range []func(){
			func() {
				w.lines[0] = "changed"
			},
			func() {
				w.base = "next"
			},
			func() {
				w.path = "second"
			},
			func() {
				w.id = "worker-other/project"
			},
			func() {
				q := domain.WorkspaceRequest{Action: "rebase", ProjectID: w.id, Base: w.base, Path: w.path}
				g.applyWorkspace(&workspaceReply{request: q, view: domain.WorkspaceView{Base: w.base}})
			},
			func() {
				w.original = w.lines[0]
				g.cancelDocumentEdit(w)
				g.beginDocumentEdit(w)
			},
		} {
			change()
			next := save()
			if next == first || save() != next {
				t.Fatal("save identity crossed edits or changed on retry")
			}
			first = next
		}
		p.failure = domain.ErrWorkerDenied
		if save() != first || save() == first {
			t.Fatal("explicit denial retained an unconfirmed save")
		}
	}
}

func TestDocumentSaveFailurePlacement(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		unavailable := errors.New("local operation unavailable")
		for _, tc := range []struct {
			project string
			err     error
			want    string
		}{
			{"worker-test/project", unavailable, "Could not confirm the remote save. Compare with the saved file before retrying."},
			{"worker-test/project", httpapi.ErrWorkspaceConflict, "The saved file changed. Compare it with your draft before saving."},
			{"worker-test/project", httpapi.ErrWorkspaceLocked, httpapi.ErrWorkspaceLocked.Error()},
			{"worker-test/project", domain.ErrWorkerDenied, domain.ErrWorkerDenied.Error()},
			{"local", domain.ErrWorkspaceConflict, "The saved file changed. Compare it with your draft before saving."},
			{"local", unavailable, unavailable.Error()},
		} {
			w := &g.projects.workspace
			*w = workspacePanel{id: tc.project, mode: "file", path: "doc", base: "base", editing: true, lines: []string{"draft"}}
			q := domain.WorkspaceRequest{ProjectID: w.id, Action: "save", Path: w.path, Base: w.base}
			g.applyWorkspace(&workspaceReply{request: q, err: tc.err})
			pane := widget.NewContainer()
			g.workspaceScreen(pane, w)
			pane.Validate()
			save := findButtonByLabel(pane, "Save")
			count := 0
			children := pane.Children()
			for i, child := range children {
				msg, ok := child.(*widget.Text)
				if ok && msg.Label == tc.want {
					count++
					if i+1 >= len(children) || children[i+1] != save {
						t.Fatal("save failure separated from Save", width)
					}
				}
			}
			if count != 1 || !w.editing || w.surface.body != "draft" || w.unconfirmed.id != "" || findButtonByLabel(pane, "Compare with saved file") == nil {
				t.Fatal("lost save recovery", width, tc.err, count)
			}
		}
	}
}
