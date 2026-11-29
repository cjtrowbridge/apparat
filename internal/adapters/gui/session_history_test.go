//go:build gui

// Checks the recovery facts shown for a request and the history row's time format.
// Fixtures use a fixed clock and synthetic model receipts.
package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestSessionUpdateLabel(t *testing.T) {
	stamp := time.Date(2026, 11, 29, 9, 30, 45, 0, time.Local)
	if sessionUpdateLabel(stamp, stamp.Add(time.Hour)) != "Last Update: (1 hour ago) 2026-11-29-09-30-45" {
		t.Fatal("unexpected session update format")
	}
}

func TestRecoveredRequestStatus(t *testing.T) {
	var turn domain.ChatTurn
	turn.Steps = []domain.ChatStep{{Job: "old", Output: &domain.ChatOutput{Finish: "indeterminate"}}}
	interrupted := sendProgress(turn, true, "", domain.PlanningProgress{Job: "old", Phase: domain.PlanningFinished}, "")
	wait := interrupted[len(interrupted)-1]
	if wait.mark != "active" || !strings.Contains(wait.text, "automatically") {
		t.Fatal("expected a visible automatic retry", interrupted)
	}
	turn.Steps = []domain.ChatStep{{Job: "next", Retries: 1, LastInterruption: domain.ModelRestart}}
	resuming := sendProgress(turn, true, "", domain.PlanningProgress{Job: "old", Phase: domain.PlanningFinished}, "")
	if !strings.Contains(resuming[2].text, "restarted") || !strings.Contains(resuming[2].text, "retry 1") || resuming[3].mark != "active" {
		t.Fatal("stale worker progress hid recovery", resuming)
	}
	turn.Steps = append(turn.Steps, domain.ChatStep{Job: "later"})
	later := sendProgress(turn, true, "", domain.PlanningProgress{}, "")
	if !strings.Contains(later[2].text, "restarted") {
		t.Fatal("lost recovery explanation on a subsequent tool step")
	}
}
