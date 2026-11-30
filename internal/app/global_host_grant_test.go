// Exercises host-account access against the authenticated worker API.
// The workspace role matrix supplies independent worker fixtures.
package app

import (
	"runtime"
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func checkGlobalHostGrant(t *testing.T, db *persistence.DB, admin *httpapi.WorkerClient, id string) {
	t.Helper()
	ctx := t.Context()
	hostShell := domain.WorkspaceRequest{ProjectID: id, Path: ".", Thread: "01ARZ3NDEKTSV4RRFFQ69G5FAV", Action: "global-chat-terminal-permissions"}
	_, err := admin.Workspace(ctx, hostShell)
	if err == nil || !strings.Contains(err.Error(), "host-account") {
		t.Fatal("administrator without explicit host grant", err)
	}
	requireWorkspaceOK(t, db.WorkspaceGrant(ctx, id, admin.Access.User, "host-account", true))
	permissions, err := admin.Workspace(ctx, hostShell)
	requireWorkspaceOK(t, err)
	if permissions.Detail != "read-only" {
		t.Fatal("unexpected initial host-account permissions", permissions.Detail)
	}
	if runtime.GOOS == "linux" {
		open := hostShell
		open.ID, open.Action = open.Thread, "global-chat-terminal-start"
		screen, openErr := admin.Workspace(ctx, open)
		requireWorkspaceOK(t, openErr)
		if screen.Detail != "Running" || domain.ChatShellMode(screen.ComparedBase) != "host-account" {
			t.Fatal("bound worker did not open a host shell", screen.Detail, screen.ComparedBase)
		}
	}
	requireWorkspaceOK(t, db.WorkspaceGrant(ctx, id, admin.Access.User, "host-account", false))
	_, err = admin.Workspace(ctx, hostShell)
	if err == nil {
		t.Fatal("revoked host grant still allowed access")
	}
}
