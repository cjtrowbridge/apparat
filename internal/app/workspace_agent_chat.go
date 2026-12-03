// Projects the owner repository transcript into the authenticated workspace view.
// The workspace caller owns the write lock and has already checked the project's grants.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (n *Runtime) workspaceAgentChat(ctx context.Context, location, user string, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	var v domain.WorkspaceView
	if q.Action == "agent-fork" {
		return projectFork(location, q)
	}
	id := q.Thread
	var initial *domain.ChatHeader
	if q.Action == "agent-create" {
		id = q.ID
		at, err := domain.ChatTime(id)
		if err != nil {
			return v, err
		}
		initial = &domain.ChatHeader{Version: 1, Scope: domain.ProjectChat, ID: id, Started: at, Description: strings.TrimSpace(q.Argument), Model: n.initialChatModel(ctx, q.ProjectID, domain.ProjectChat)}
	}
	apply := func(s *domain.ChatSession) (bool, error) {
		if s.Scope != domain.ProjectChat {
			return false, errors.New("expected a project session")
		}
		if q.Action == "agent-terminal-decide" || q.Action == "agent-terminal-result" || q.Action == "agent-terminal-started" {
			if len(q.Argument) > 4096 || !domain.ValidID(q.ID) {
				return false, errors.New("invalid terminal callback")
			}
			if s.TerminalWait() == nil {
				if q.Action == "agent-terminal-decide" {
					return false, errors.New("terminal request has changed")
				}
				return false, nil
			}
			allowed, e := n.database.OwnsChatWork(ctx, user, domain.ChatAddress{Project: q.ProjectID, Session: id, Turn: s.Pending()})
			if e != nil || !allowed {
				return false, errors.New("terminal callback belongs to another user")
			}
			if q.Action == "agent-terminal-decide" {
				return s.DecideTerminal(q.ID, q.Argument, q.Bindings.Sender, q.Decision)
			}
			wait := s.TerminalWait()
			if wait.Approver != "" {
				return false, nil
			}
			s.RecordTerminalDecision(q.ID, q.Decision)
			if q.Action == "agent-terminal-started" {
				wait := s.TerminalWait()
				if wait == nil || wait.Job != q.ID || wait.Dispatched {
					return false, nil
				}
				wait.Dispatched = true
				return true, nil
			}
			finished := s.FinishTerminalWait(q.ID, q.Argument, !q.Approved)
			if finished {
				s.Bindings.Mode = domain.ChatShellMode(q.Bindings.Mode)
			}
			return finished, nil
		}
		if q.Action == "agent-control" {
			if s.Pending() == q.Base {
				owns, err := n.database.OwnsChatWork(ctx, user, domain.ChatAddress{Project: q.ProjectID, Session: id, Turn: q.Base})
				if err != nil || !owns {
					return false, errors.New("turn belongs to another user")
				}
			}
			changed, err := s.ControlTurn(q.Base, q.ID, q.Argument, q.Thinking, q.ContextSize)
			if err == nil && q.ID != "" && s.Pending() == q.ID {
				err = n.database.AddChatWork(ctx, persistence.ChatWork{ChatAddress: domain.ChatAddress{Project: q.ProjectID, Session: id, Turn: q.ID}, User: user, Pool: "Project Pool"})
			}
			return changed, err
		}
		if q.Action == "agent-context" {
			changed := s.ContextOverride != q.ContextOverride
			s.ContextOverride = q.ContextOverride
			return changed, s.Validate()
		}
		if q.Action == "agent-thinking" {
			changed := s.ThinkingOverride != q.ThinkingOverride
			s.ThinkingOverride = q.ThinkingOverride
			return changed, s.Validate()
		}
		if q.Action == "agent-rename" {
			title := strings.TrimSpace(q.Argument)
			if s.Description == title {
				return false, nil
			}
			if q.Base != s.Description {
				return false, errors.New("session title changed; refresh before renaming")
			}
			s.Description = title
			return true, s.Validate()
		}
		if q.Action != "agent-post" {
			return false, nil
		}
		if !q.Model.Valid() {
			return false, errors.New("select an available model")
		}
		text := q.Argument
		if q.RelatedRun != "" {
			kind, _, err := n.database.ProjectEntry(ctx, q.ProjectID, q.RelatedRun)
			if err != nil || kind != "run" {
				return false, errors.New("run unavailable in this project")
			}
			text += "\nAttached run: " + q.RelatedRun
		}
		s.Model = q.Model
		host := n.ChatTerminalDevice()
		bindings := domain.ChatBindings{Terminal: q.Bindings.Terminal, Permission: q.Bindings.Permission, Sender: q.Bindings.Sender, Host: host, Checkout: q.ProjectID, Mode: domain.ChatShellMode(q.Bindings.Mode)}
		return n.queueChatTurn(ctx, q.ProjectID, user, s, q.ID, text, q.TitleModel, bindings, q.Knowledge, q.Thinking, q.ContextSize)
	}
	s, err := projectgit.WithChat(location, id, initial, apply)
	if q.Action == "agent-post" && q.ID == id && errors.Is(err, os.ErrNotExist) {
		at, timeErr := domain.ChatTime(id)
		if timeErr != nil {
			return v, timeErr
		}
		header := domain.ChatHeader{Version: 1, Scope: domain.ProjectChat, ID: id, Started: at, Description: domain.PromptTitle(q.Argument, 512), Model: q.Model, ContextOverride: q.ContextOverride, ThinkingOverride: q.ThinkingOverride}
		s, err = projectgit.WithChat(location, id, &header, apply)
	}
	if err != nil {
		return v, err
	}
	if s.TerminalWait() != nil {
		owns, e := n.database.OwnsChatWork(ctx, user, domain.ChatAddress{Project: q.ProjectID, Session: id, Turn: s.Pending()})
		if e != nil {
			return v, e
		}
		if owns {
			v.TerminalWait = s.TerminalWait()
		}
	}
	v.ContextOverride = s.ContextOverride
	v.ThinkingOverride = s.ThinkingOverride
	v.ContextUsage = s.LastContextUsage()
	v.Detail = s.Description
	v.Base = s.ID
	// Keep the rendered page bounded independently of the full repository transcript.
	start := max(0, len(s.Turns)-30)
	for _, t := range s.Turns[start:] {
		metrics, _ := json.Marshal(t.Measurements())
		v.Choices = append(v.Choices, domain.WorkspaceChoice{ID: t.ID, Detail: string(metrics), Label: t.Input, State: "user", TurnModel: t.Model, Thinking: t.Thinking})
		for _, step := range t.Steps {
			note := step.RecoveryNote()
			if note != "" {
				v.Choices = append(v.Choices, domain.WorkspaceChoice{ID: t.ID, Label: note, State: "recovery"})
			}
			if step.Output != nil {
				for _, call := range step.Output.Calls {
					v.Choices = append(v.Choices, domain.WorkspaceChoice{ID: t.ID, Job: step.Job, ToolResult: step.ResultFor(call.ID), Decision: step.Decision, Label: call.Name, Detail: call.Arguments, State: "tool", Takeaway: call.DisplayTakeaway(step.Review != nil)})
				}
			}
		}
		switch {
		case t.Reply != "":
			v.Choices = append(v.Choices, domain.WorkspaceChoice{ID: t.ID, Detail: string(metrics), Label: t.Reply, State: "assistant"})
		case t.Stopped != "":
			v.Choices = append(v.Choices, domain.WorkspaceChoice{ID: t.ID, Detail: string(metrics), Label: t.Stopped, State: "stopped"})
		default:
			job := t.PendingJob()
			label := "Saved to project · awaiting dispatch"
			if len(t.Steps) > 0 {

				label = "Waiting for a worker · Project Pool"
				if t.Thinking != "" {
					label += " · Thinking: " + t.Thinking.Label()
				}
				step := t.Steps[len(t.Steps)-1]
				if step.ReviewFor != "" {
					label = step.ForkProgress()
				} else if step.Output != nil && step.Output.Finish == "indeterminate" {
					label = step.Output.Interruption.Error() + " Apparat will retry this step automatically."
				} else if step.Retries > 0 {
					label = "Resuming the saved model request · Project Pool"
				}
			}
			v.Choices = append(v.Choices, domain.WorkspaceChoice{ID: t.ID, Detail: string(metrics), Job: job, Label: label, State: "pending"})
		}
	}
	return v, nil
}
