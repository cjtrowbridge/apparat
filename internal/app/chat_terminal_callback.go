// Delivers bounded command exit receipts even after the user leaves the chat.
// Recovery queries the original execution host and never submits another command.
package app

import (
	"context"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"golang.org/x/sync/errgroup"
)

func (n *Runtime) runTerminalCallbacks(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for ctx.Err() == nil {
		n.reconcileTerminalCallbacks(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (n *Runtime) reconcileTerminalCallbacks(ctx context.Context) {
	user := n.PlanningUser()
	if user == "" {
		return
	}
	items, err := n.database.TerminalCallbacks(ctx, user)
	if err != nil {
		return
	}
	var group errgroup.Group
	group.SetLimit(4)
	for _, q := range items {
		if ctx.Err() != nil || n.PlanningUser() != user {
			break
		}
		group.Go(func() error {
			if n.PlanningUser() == user && ctx.Err() == nil {
				n.finishTerminalCallback(ctx, user, q)
			}
			return nil
		})
	}
	_ = group.Wait()
}
func (n *Runtime) finishTerminalCallback(parent context.Context, user string, item persistence.TerminalCallback) {
	q := item.WorkspaceRequest
	if item.Completion == nil {
		result := n.observeTerminal(parent, q)
		if result == nil || n.PlanningUser() != user || n.database.RecordTerminalCompletion(parent, user, q, *result) != nil {
			return
		}
		item.Completion = result
	}
	if n.PlanningUser() != user {
		return
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	message, mode, failed := item.Completion.Message, item.Completion.Mode, item.Completion.Failed

	var err error
	if q.ProjectID == "" {
		base := "ok"
		if failed {
			base = "failed"
		}
		err = n.SavePlanning(ctx, user, "global-terminal-result", domain.GlobalRequest{Session: q.Thread, Bindings: domain.ChatBindings{Mode: mode}, Decision: q.Decision, Turn: q.ID, Input: message, Base: base})
	} else {
		_, err = n.Workspace(ctx, domain.WorkspaceRequest{Bindings: domain.ChatBindings{Mode: mode}, Decision: q.Decision, Action: "agent-terminal-result", ProjectID: q.ProjectID, Thread: q.Thread, ID: q.ID, Path: ".", Approved: !failed, Argument: message})
	}
	if err == nil {
		_ = n.database.ForgetTerminalCallback(ctx, user, item)
	}
}

func (n *Runtime) observeTerminal(parent context.Context, q domain.WorkspaceRequest) *persistence.TerminalCompletion {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	q.Action = "chat-terminal-result"
	q.Approved = false
	message := "Wait expired. Inspect the terminal for its current process state."
	mode := ""
	failed := true
	if time.Now().Before(q.Deadline) {
		v, err := n.ChatTerminal(ctx, q)
		if err != nil || v.Detail == "Running" {
			return nil
		}
		mode = domain.ChatShellMode(v.ComparedBase)
		message = v.Detail + "\n" + v.Report
		if len(message) > 4096 {
			message = strings.ToValidUTF8(message[:4088], "") + "…"
		}
		failed = v.Detail != "Exited 0"
	}
	return &persistence.TerminalCompletion{Message: message, Mode: mode, Failed: failed}
}
