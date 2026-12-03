// Binds an operator's decision to one pending tool call under the transcript writer's lock.
// A second device observing an older revision cannot reverse or repeat the decision.
package domain

import (
	"errors"
	"strings"
)

func (s *ChatSession) DecideTerminal(job, call, device string, d *TerminalDecision) (bool, error) {
	w := s.TerminalWait()
	if w == nil || w.Job != job || w.CallID != call || w.Observe || w.Dispatched || d == nil || device == "" {
		return false, errors.New("terminal request has changed")
	}
	if w.Approver != "" {
		t := s.Turns[len(s.Turns)-1]
		saved := t.Steps[len(t.Steps)-1].Decision
		if saved != nil && *saved == *d {
			return false, nil
		}
		return false, errors.New("another device already answered this request")
	}
	if d.Kind == "automatic" && w.Controller != "" && device != w.Controller || d.Kind == "reply" && (strings.TrimSpace(d.Reply) == "" || len(d.Reply) > 4096-len("Denied by user. Message: ")) {
		return false, errors.New("invalid terminal decision")
	}
	s.RecordTerminalDecision(job, d)
	t := &s.Turns[len(s.Turns)-1]
	saved := t.Steps[len(t.Steps)-1].Decision
	if saved == nil || *saved != *d {
		return false, errors.New("invalid terminal decision")
	}
	if d.Kind == "deny" || d.Kind == "reply" {
		body := "Denied by user."
		if d.Kind == "reply" {
			body += " Message: " + d.Reply
		}
		return s.FinishTerminalWait(job, body, true), nil
	}
	w.Approver = device
	return true, nil
}
