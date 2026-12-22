// Projects authenticated host reads and queue observations into durable checklist children.
// A successful read or a matching model-job transition resolves only the corresponding action.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
)

func (n *Runtime) planningChecks(ctx context.Context, user string, v *domain.PlanningView, names, issues map[string]string, waitingFor map[string]bool, executor string) error {
	s := v.Session
	if s == nil {
		return nil
	}
	saved, err := n.database.PlanningChecks(ctx, user, s.ID)
	if err != nil {
		return err
	}
	pending := s.Pending()
	latest := ""
	if len(s.Turns) > 0 {
		latest = s.Turns[len(s.Turns)-1].ID
	}
	changes := map[domain.PlanningCheck]bool{}
	for _, c := range saved {
		old := c
		switch c.Task {
		case "connect":
			_, observed := names[c.Host]
			if observed && issues[c.Host] == "" && c.Turn == latest {
				c.State = "done"
				c.Label = "Read session updates from " + names[c.Host]
			}
		case "claim", "report":
			for _, t := range s.Turns {
				if t.ID != c.Turn {
					continue
				}
				matched := false
				replaced := false
				for _, step := range t.Steps {
					if step.Retries > 0 && step.Job > c.Job {
						replaced = true
					}
					if step.Job != c.Job {
						continue
					}
					matched = true
					if step.Output != nil && step.Output.Finish == "indeterminate" && c.Task == "report" {
						c.State = "failed"
					} else if step.Output != nil || c.Task == "claim" && step.Job == v.Progress.Job && v.Progress.Phase >= domain.PlanningClaimed {
						c.State = "done"
					}
				}
				// The owner replaces only a sealed, interrupted job within a step.
				if replaced && !matched && c.State == "active" && c.Job != "" {
					c.State = "failed"
				}
				if t.Stopped != "" && c.State == "active" {
					c.State = "failed"
				}
			}
		}
		if old != c {
			changes[c] = true
		}
	}
	if pending != "" {
		for id, name := range names {
			state := "done"
			if issues[id] != "" {
				state = "failed"
			}
			if name == "" {
				name = id
			}
			label := "Read session updates from " + name
			if state == "failed" {
				label += " — " + strings.TrimPrefix(issues[id], name+": ")
			}
			changes[domain.PlanningCheck{Turn: pending, Host: id, Task: "connect", Label: label, State: state}] = true
		}
		if v.Progress.Phase == domain.PlanningQueued {
			for host := range waitingFor {
				changes[domain.PlanningCheck{Turn: pending, Job: v.Progress.Job, Host: host, Task: "claim", Label: "Confirm the worker claim with " + names[host], State: "active"}] = true
			}
		}
		if executor != "" && issues[executor] != "" && v.Progress.Phase < domain.PlanningFinished {
			changes[domain.PlanningCheck{Turn: pending, Job: v.Progress.Job, Host: executor, Task: "report", Label: "Receive model progress from " + names[executor], State: "active"}] = true
		}
	}
	for _, c := range saved {
		delete(changes, c)
	}
	for c := range changes {
		err = n.database.SavePlanningCheck(ctx, user, s.ID, c)
		if err != nil {
			return err
		}
	}
	v.Checks = saved
	if len(changes) > 0 {
		v.Checks, err = n.database.PlanningChecks(ctx, user, s.ID)
	}
	return err
}
