// Reads the signed-in user's local planning replica and overlays durable unsent changes.
// Foreground navigation can display this snapshot while workers check for newer revisions.
package app

import (
	"context"
	"database/sql"
	"errors"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (n *Runtime) SavedPlanningView(ctx context.Context, user, id string, history bool) (domain.PlanningView, error) {
	var v domain.PlanningView
	if user == "" || user != n.PlanningUser() {
		return v, errors.New("unlock your personal identity")
	}
	headers := map[string]domain.ChatHeader{}
	err := n.savedPlanning(ctx, user, id, history, "", headers, &v)
	if err == nil && v.Session != nil {
		v.Checks, err = n.database.PlanningChecks(ctx, user, id)
	}
	for _, h := range headers {
		v.Headers = append(v.Headers, h)
	}
	return v, err
}

func (n *Runtime) savedPlanning(ctx context.Context, user, id string, history bool, reason string, headers map[string]domain.ChatHeader, v *domain.PlanningView) error {
	a, e := n.database.GlobalArtifact(ctx, user, id)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return e
	}
	if e == nil {
		v.Session = &a.Session
		v.Acknowledged = true
		h := a.Session.ChatHeader
		h.Updated = a.Session.LastUpdate()
		headers[id] = h
	}
	cursor := ""
	for history {
		page, e := n.database.GlobalHeaders(ctx, user, cursor)
		if e != nil {
			return e
		}
		for _, h := range page {
			_, ok := headers[h.ID]
			if !ok {
				headers[h.ID] = h
			}
		}
		if len(page) < 32 {
			break
		}
		cursor = page[len(page)-1].ID
	}
	entries, err := n.database.PlanningEntries(ctx, user)
	for _, entry := range entries {
		if entry.Operation == "global-terminal-result" || entry.Operation == "global-terminal-started" {
			q := entry.Request
			if q.Decision != nil && q.Session == id && v.Session != nil {
				w := v.Session.TerminalWait()
				if w != nil && w.Job == q.Turn {
					v.Session.RecordTerminalDecision(w.Job, q.Decision)
					v.QueuedDecision = w.Job
				}
			}
			continue
		}
		g := entry.Request
		at, _ := domain.ChatTime(g.Session)
		h, exists := headers[g.Session]
		if !exists {
			h = domain.ChatHeader{Version: 1, ID: g.Session, TerminalHost: g.TerminalHost, Scope: domain.GlobalChat, Started: at, Model: g.Model, Description: g.Title, ContextOverride: g.ContextOverride, ThinkingOverride: g.ThinkingOverride}
		}
		if entry.Operation == "global-post" && (!exists || !entry.Received) {
			h.Status = "working"
			updated, _ := domain.ChatTime(g.Turn)
			if updated.After(h.Updated) {
				h.Updated = updated
			}
		}
		if entry.Operation == "global-context" {
			h.ContextOverride = g.ContextOverride
			if g.Session == id && v.Session != nil {
				v.Session.ContextOverride = g.ContextOverride
			}
		}
		if entry.Operation == "global-thinking" {
			h.ThinkingOverride = g.ThinkingOverride
			if g.Session == id && v.Session != nil {
				v.Session.ThinkingOverride = g.ThinkingOverride
			}
		}
		if entry.Operation == "global-rename" {
			h.Description = g.Title
		}
		headers[g.Session] = h
		if g.Session == id {
			if v.Session == nil {
				v.Session = &domain.ChatSession{ChatHeader: h}
			}
			if entry.Operation == "global-post" {
				changed, applyErr := v.Session.Apply(g.Turn, g.Input, false)
				if applyErr != nil {
					continue
				}
				if changed {
					v.Session.Turns[len(v.Session.Turns)-1].Model = g.Model
					v.Session.Turns[len(v.Session.Turns)-1].ContextSize = g.ContextSize
					v.Session.Turns[len(v.Session.Turns)-1].Thinking = g.Thinking
				}
				if v.Session.Pending() == g.Turn {
					// An earlier local copy can also have supplied the pending
					// turn. Preserve only an actual replica or receipt.
					v.Acknowledged = entry.Received || (!changed && v.Acknowledged)
					v.SyncReason = reason
				}
			}
			v.Session.Description = h.Description
		}
	}
	if v.Session != nil && v.Session.Home != "" {
		paused, readErr := n.database.PausedRegistration(ctx, user, v.Session.Home)
		if readErr != nil {
			return readErr
		}
		if paused {
			v.SyncReason = "This session’s home device is paused. Saved messages are available. Resume the device to continue."
		}
	}
	return err
}
