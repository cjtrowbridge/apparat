// Describes a model-requested terminal operation awaiting the originating client.
// Each callback is fenced by a stable model job and linked to one tool call.
package domain

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"time"
)

// The terminal ID also separates isolated shells from local host-account shells.
func TerminalCommandKey(terminal, command string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(terminal+"\x00"+command)))
}

// TerminalDecision is transcript metadata, separate from model messages and execution results.
type TerminalDecision struct {
	Kind  string `json:"kind"`
	Reply string `json:"reply,omitempty"`
}

func (s *ChatSession) RecordTerminalDecision(job string, d *TerminalDecision) {
	w := s.TerminalWait()
	if w == nil || w.Observe || w.Job != job || d == nil {
		return
	}
	switch d.Kind {
	case "reply":
		if d.Reply == "" || len(d.Reply) > 4096 {
			return
		}
	case "always", "automatic":
		if w.Open || d.Reply != "" {
			return
		}
	case "approve", "deny":
		if d.Reply != "" {
			return
		}
	default:
		return
	}
	t := &s.Turns[len(s.Turns)-1]
	step := &t.Steps[len(t.Steps)-1]
	if step.Decision == nil {
		step.Decision = d
	}
}

type ChatTerminalWait struct {
	Controller, Terminal string `json:",omitempty"`
	Approver             string `json:",omitempty"`
	Explanation          string `json:",omitempty"`
	Job, CallID, Command string
	Deadline             time.Time // Observation deadline, or legacy command deadline.
	Dispatched           bool      `json:",omitempty"`
	TimeoutSeconds       int       `json:"timeoutSeconds,omitempty"`
	Open                 bool      `json:",omitempty"`
	Observe              bool
}

func (s ChatSession) TerminalWait() *ChatTerminalWait {
	if s.Pending() == "" {
		return nil
	}
	t := s.Turns[len(s.Turns)-1]
	if len(t.Steps) == 0 {
		return nil
	}
	return t.Steps[len(t.Steps)-1].Wait
}

func (s *ChatSession) FinishTerminalWait(job, content string, failed bool) bool {
	wait := s.TerminalWait()
	if wait == nil || wait.Job != job {
		return false
	}
	if wait.Observe && !time.Now().Before(wait.Deadline) {
		content = "Wait expired. Inspect the terminal for its current process state."
		failed = true
	}
	t := &s.Turns[len(s.Turns)-1]
	step := &t.Steps[len(t.Steps)-1]
	name := "terminal_command"
	if wait.Open {
		name = "terminal_open"
	} else if wait.Observe {
		name = "terminal_screen"
	}
	step.Results = []ToolResult{{CallID: wait.CallID, Name: name, Content: content, IsError: failed}}
	step.Wait = nil
	return true
}

// TerminalTransportInterrupted permits a fresh screen read, never a replay of input.
func TerminalTransportInterrupted(err error) bool {
	if errors.Is(err, ErrWorkerDenied) || errors.Is(err, context.Canceled) {
		return false
	}
	var timed interface{ Timeout() bool }
	return errors.Is(err, ErrUnavailable) || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &timed) && timed.Timeout()
}
