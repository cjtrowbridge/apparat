// Verify the attached Linux display discards partial replies from older services.
// Only an explicit interruption may enable recovery after a failure.
package localclient

import (
	"errors"
	"reflect"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestTerminalResponseCompatibility(t *testing.T) {
	r := personalResult{Workspace: domain.WorkspaceView{Base: "fixture", Report: "screen"}}
	for _, notice := range []string{"", "unknown", "workspace_denied", "terminal_unavailable"} {
		r.Notice = notice
		view, err := terminalReply(r, nil)
		if err != nil || !reflect.DeepEqual(view, r.Workspace) {
			t.Fatal("notice changed a successful read")
		}
		view, err = terminalReply(r, ErrUnavailable)
		want := ErrUnavailable
		if notice == "terminal_unavailable" {
			want = domain.ErrUnavailable
		}
		if !errors.Is(err, want) || !reflect.DeepEqual(view, domain.WorkspaceView{}) {
			t.Fatal("unexpected failure result", notice)
		}
	}
}

func TestMissingSaveResponse(t *testing.T) {
	p := Personal{session: t.Context()}
	q := domain.WorkspaceRequest{Action: "save"}
	_, err := p.Workspace(t.Context(), q)
	if err != domain.ErrSaveUnconfirmed {
		t.Fatal("save with a missing reply reported a definitive outcome", err)
	}
	q.Action = "read"
	_, err = p.Workspace(t.Context(), q)
	if err != ErrUnavailable {
		t.Fatal("ordinary read failed with a mutation error")
	}
}

func TestWorkspaceConflictCompatibility(t *testing.T) {
	for _, action := range []string{"save", "rebase", "read", "run"} {
		r := workspaceFailure(action, domain.ErrWorkspaceConflict)
		revision := action == "save" || action == "rebase"
		if (r.Notice == "base_changed") != revision {
			t.Fatal("wrong conflict scope", action)
		}
		r.Workspace = domain.WorkspaceView{Text: "partial", Report: "private"}
		for _, notice := range []string{"", "unknown", "base_changed", "workspace_denied", "task_changed"} {
			r.Notice = notice
			want := ErrUnavailable
			switch {
			case notice == "workspace_denied":
				want = domain.ErrWorkerDenied
			case notice == "base_changed" && revision:
				want = domain.ErrWorkspaceConflict
			case notice == "task_changed" && action == "run":
				want = domain.ErrTaskChanged
			}
			v, err := workspaceReply(action, r, ErrUnavailable)
			if !errors.Is(err, want) || !reflect.DeepEqual(v, domain.WorkspaceView{}) {
				t.Fatal("wrong failure or leaked partial view", action, notice)
			}
			v, err = workspaceReply(action, r, nil)
			if err != nil || !reflect.DeepEqual(v, r.Workspace) {
				t.Fatal("success changed by a notice", action, notice)
			}
		}
	}
}
