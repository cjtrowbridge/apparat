//go:build gui

// Review chat permission on one terminal, then switch before the click or
// before a pending read returns. No command or actual permission change runs.
package gui

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

func TestPermissionTarget(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			g := renderedChatFixture(t, width, project)
			g.runtimeInfo.Queries = &exactApprovalStore{attachPlanningTestStore(g)}
			a, p := g.currentChatTerminal()
			p.selected = a.session
			p.permission = "read-only"
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			show := func() *widget.Button {
				p.permissionPage = true
				box := planningColumn()
				g.chatPermissionPage(box, a, p)
				for _, f := range box.GetFocusers() {
					b, ok := f.(*widget.Button)
					if ok && focusLabel(b) == "Always Ask" {
						return b
					}
				}
				t.Fatal("permission choice missing", project, width)
				return nil
			}
			click := func(b *widget.Button) {
				b.Click()
				event.ExecuteDeferred()
			}
			p.pending = make(chan workspaceReply)
			old := show()
			p.host = "replacement"
			click(old)
			if p.deferred != nil {
				t.Fatal("old choice queued for another host")
			}
			old = show()
			g.closeChatPermissionPage()
			click(old)
			if p.deferred != nil {
				t.Fatal("closed choice queued")
			}
			fresh := show()
			click(old)
			if p.deferred != nil {
				t.Fatal("dismissed choice survived reopen")
			}
			click(fresh)
			if p.deferred == nil {
				t.Fatal("current choice lost")
			}
			p.pending = nil
			p.selected = "another"
			p.deferred()
			if p.pending != nil {
				t.Fatal("queued permission followed terminal handoff")
			}
		}
	}
}

type sandboxReportStore struct {
	*planningTestStore
	calls               []domain.WorkspaceRequest
	startErr, reportErr error
	report              string
}

func (s *sandboxReportStore) ChatTerminal(_ context.Context, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	s.calls = append(s.calls, q)
	if q.Action == "chat-terminal-list" {
		return domain.WorkspaceView{Report: s.report, Text: "unused"}, s.reportErr
	}
	return domain.WorkspaceView{Report: "partial"}, s.startErr
}

func TestChatSandboxReport(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "project")
		store := &sandboxReportStore{planningTestStore: attachPlanningTestStore(g), startErr: errors.New("local operation unavailable"), report: "Update Bubblewrap on the Linux Project host. Isolated terminals require --disable-userns."}
		g.runtimeInfo.Queries = store
		a, p := g.currentChatTerminal()
		p.selected, p.permission, p.view = a.session, "read-only", "terminal"
		g.requestChatTerminal(a, p, "start", a.session, "")
		deadline := time.Now().Add(2 * time.Second)
		for p.pending != nil && time.Now().Before(deadline) {
			g.pollChatTerminal()
			time.Sleep(time.Millisecond)
		}
		if p.pending != nil || p.notice != store.report || p.selected != a.session || p.screen != "" || p.permission != "read-only" {
			t.Fatal("missing sandbox report or changed terminal", width)
		}
		if len(store.calls) != 2 || store.calls[0].Action != "chat-terminal-start" || store.calls[1].Action != "chat-terminal-list" || store.calls[1].ProjectID != a.project || store.calls[1].Thread != a.session || store.calls[1].ID != "" || store.calls[1].Argument != "" {
			t.Fatal("expected one start and one scoped availability read")
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
	}
}

func TestChatSandboxReportScope(t *testing.T) {
	failure := errors.New("start failed")
	for _, tc := range []struct {
		project, action, arg string
		startErr, readErr    error
		calls                int
	}{
		{"p", "start", "", nil, nil, 1},
		{"", "start", "", failure, nil, 1},
		{"p", "start", "host-account", failure, nil, 1},
		{"p", "open", "", failure, nil, 1},
		{"p", "input", "text", failure, nil, 1},
		{"p", "start", "", domain.ErrWorkerDenied, nil, 1},
		{"p", "start", "", domain.ErrUnavailable, nil, 1},
		{"p", "start", "", context.Canceled, nil, 1},
		{"p", "start", "", failure, domain.ErrWorkerDenied, 2},
		{"p", "start", "", failure, nil, 2},
	} {
		store := &sandboxReportStore{startErr: tc.startErr, reportErr: tc.readErr}
		if tc.readErr != nil {
			store.report = "partial"
		}
		q := domain.WorkspaceRequest{ProjectID: tc.project, Thread: "chat", Action: "chat-terminal-" + tc.action, Argument: tc.arg}
		v, err := requestTerminalView(t.Context(), store, q)
		if err != tc.startErr || len(store.calls) != tc.calls || tc.calls == 2 && v.Report != "" {
			t.Fatal("unexpected diagnostic or suppressed error", tc.action, tc.project, tc.calls)
		}
	}
}
