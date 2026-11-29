// Exercises owner-side validation, the deadline and single-delivery tool continuation.
// Tests use an inert command string and never open a terminal or network connection.
package app

import (
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestTerminalWaitContract(t *testing.T) {
	call := domain.ToolCall{ID: "request", Name: "terminal_command", Arguments: `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"1800"}`}
	now := time.Now().Add(-48 * time.Hour)
	makeWait := func() *domain.ChatTerminalWait {
		return terminalWait("job", []domain.ToolCall{call}, now)
	}
	wait := makeWait()
	if wait == nil || !wait.Deadline.IsZero() || wait.TimeoutSeconds != 1800 {
		t.Fatal(wait)
	}
	s := domain.ChatSession{Turns: []domain.ChatTurn{{ID: "turn", Steps: []domain.ChatStep{{Job: "job", Wait: wait}}}}}
	if s.FinishTerminalWait("different", "wrong", false) || !s.FinishTerminalWait("job", "done", false) || s.FinishTerminalWait("job", "again", false) {
		t.Fatal("callback fencing failed")
	}
	for _, args := range []string{`{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd"}`, `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"0"}`, `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"1801"}`, `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","command":"id","timeout_seconds":"30"}`} {
		call.Arguments = args
		if makeWait() != nil {
			t.Fatal(args)
		}
	}
	wait = terminalWait("job", []domain.ToolCall{{ID: "screen", Name: "terminal_screen", Arguments: `{"explanation":"Check the current state to answer the user."}`}}, now)
	s.Turns[0].Steps[0].Wait = wait
	if !s.FinishTerminalWait("job", "late success", false) || !s.Turns[0].Steps[0].Results[0].IsError {
		t.Fatal("late success escaped deadline")
	}
	call = domain.ToolCall{ID: "open", Name: "terminal_open", Arguments: `{"explanation":"Check the current state to answer the user."}`}
	wait = makeWait()
	if wait == nil || !wait.Open || !wait.Deadline.IsZero() {
		t.Fatal("terminal_open missing approval wait", wait)
	}
	s.Turns[0].Steps[0].Wait = wait
	if !s.FinishTerminalWait("job", "opened", false) || s.Turns[0].Steps[0].Results[0].Name != call.Name {
		t.Fatal("recovery result lost tool identity")
	}
	call.Arguments = `{"host":"other"}`
	if makeWait() != nil {
		t.Fatal("terminal_open accepted a host override")
	}

}
