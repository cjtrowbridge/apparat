//go:build linux && !android

// Exercise screen loss and authorization withdrawal on the real private
// client transport. All terminals use synthetic identities and checkouts.
package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestAttachedTerminalScreenRecovery(t *testing.T) {
	for _, scope := range []string{"project", "global"} {
		t.Run(scope, func(t *testing.T) {
			ctx := t.Context()
			n, primary, owner, id, _, dir := meshWorkspace(t)
			display, _ := attachFixture(t, n, displayRoot(t))
			_, project, _ := strings.Cut(id, "/")
			session, err := domain.NewID(time.Now(), nil)
			mustInference(t, err)
			prepareApprovalShell(t, owner, project, session, scope == "global")
			q := domain.WorkspaceRequest{Action: "chat-terminal-screen", Thread: session, ID: session, ProjectID: id}
			if scope == "global" {
				_, err = n.database.TerminalProject(ctx, n.PlanningUser(), session, id)
				mustInference(t, err)
				q.ProjectID = ""
			}
			screen := func() {
				t.Helper()
				v, e := display.ChatTerminal(ctx, q)
				mustInference(t, e)
				if v.Detail != "Running" || scope == "global" && v.Base != id {
					t.Fatal("wrong shell after display refresh")
				}
			}
			screen()
			primary.Keys.Lock()
			lost, e := display.ChatTerminal(ctx, q)
			if !errors.Is(e, domain.ErrUnavailable) || lost.Report != "" || lost.Base != "" {
				t.Fatalf("route outage returned %v, nonempty host %v", e, lost.Base != "")
			}
			backup := addBackupRelay(t, n, owner, n.Personal, dir)
			defer backup.Keys.Lock()
			screen()
			if scope == "global" {
				mustInference(t, owner.p.db.WorkspaceGrant(ctx, project, owner.c.Access.User, "host-account", false))
			} else {
				// The fixture admin retains terminal-view until the checkout is removed.
				mustInference(t, owner.p.db.RemoveProject(ctx, project))
			}
			denied, e := display.ChatTerminal(ctx, q)
			if e == nil || errors.Is(e, domain.ErrUnavailable) || denied.Report != "" || denied.Base != "" {
				t.Fatal("denial exposed a target or became a retryable failure")
			}
		})
	}
}
