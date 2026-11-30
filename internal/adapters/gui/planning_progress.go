//go:build gui

// Describes confirmed global send milestones and the next action for one turn.
// Transient waits retain one active row. A stopped turn ends at its failure.
package gui

import (
	"fmt"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type sendRow struct{ mark, text string }

func stoppedReason(t domain.ChatTurn) string {
	switch t.Stopped {
	case "Provider finished: error":
		return "The model service reported an error. Review the message before sending again."
	case "Provider finished: length":
		return "The model reached its output limit. Try a shorter request."
	case "Provider finished: cancelled":
		return "The model service cancelled the request. Send a new message to continue."
	case "Cancelled by user":
		return "You cancelled the request. Send a new message to continue."
	case domain.InterruptedChatStop:
		return "The model connection was interrupted before a reply was saved. Updating the session owner can resume its latest interrupted turn."
	case "Tool step budget exhausted":
		return "The assistant reached its tool-call limit. Send a follow-up to continue."
	}
	return t.Stopped
}

func sendProgress(t domain.ChatTurn, received bool, reason string, progress domain.PlanningProgress, live string) []sendRow {
	return sendMilestones(t, received, reason, progress, live)
}

func sendMilestones(t domain.ChatTurn, received bool, reason string, progress domain.PlanningProgress, live string) []sendRow {
	rows := []sendRow{{"done", "The sending device saved your message."}}
	if t.Stopped != "" || t.Reply != "" || len(t.Steps) > 0 {
		received = true
	}
	if received {
		rows = append(rows, sendRow{"done", "The cluster received your message."})
	} else {
		label := "This device is waiting for the cluster to confirm receipt."

		rows = append(rows, sendRow{"active", label})
	}
	if t.Reply != "" && len(t.Steps) == 0 {
		return append(rows, sendRow{"done", "Apparat answered your message."})
	}
	if t.Stopped != "" && len(t.Steps) == 0 {
		return append(rows, sendRow{"failed", stoppedReason(t)})
	}
	model := t.Model.Name
	if model == "" {
		model = "the selected model"
	}
	worker := "A worker"
	if progress.Worker != "" {
		worker = progress.Worker
	}
	phase := progress.Phase
	if live != "" {
		phase = max(phase, domain.PlanningDispatching)
	}
	var last domain.ChatStep
	if len(t.Steps) > 0 {
		last = t.Steps[len(t.Steps)-1]
	}
	for _, step := range t.Steps {
		note := step.RecoveryNote()
		if note != "" {
			rows = append(rows, sendRow{"done", note})
		}
	}
	if t.Stopped == "" && last.ReviewFor != "" {
		return append(rows, sendRow{"active", last.ForkProgress()})
	}
	if t.Stopped == "" && last.Output != nil && last.Output.Finish == "indeterminate" {
		return append(rows, sendRow{"active", last.Output.Interruption.Error() + " Apparat will retry this step automatically."})
	}
	if last.Retries > 0 && progress.Job != last.Job && live == "" {
		phase = 0
	}
	if last.Output != nil || t.Reply != "" {
		phase = domain.PlanningFinished
	}
	if len(t.Steps) > 1 {
		rows = append(rows, sendRow{"done", fmt.Sprintf("The assistant finished the previous model call. This is call %d.", len(t.Steps))})
	}
	mark := "future"
	if received {
		mark = "active"
	}
	queue := sendRow{mark, "Chat Pool will queue the request for " + model + "."}
	if received {
		queue.text = "Apparat is waiting for Chat Pool to confirm the request for " + model + "."
	}
	if phase >= domain.PlanningQueued {
		queue = sendRow{"done", "Chat Pool queued the request for " + model + "."}
	}
	claim := sendRow{"future", "A worker with " + model + " will claim the request."}
	if phase == domain.PlanningQueued {
		claim = sendRow{"active", "Chat Pool is waiting for a worker with " + model + " to claim the request."}
		if progress.NoEnabledWorker {
			claim.text = "Waiting for an enabled Chat Pool worker."
		} else if progress.MissingModel {
			claim.text = "Chat Pool is waiting for " + model + ". No worker currently reports a matching tag or digest."
			if t.Thinking != "" {
				claim.text = "Waiting for a worker offering " + model + " with thinking set to " + t.Thinking.Label() + "."
			}
		}
	}
	if phase >= domain.PlanningClaimed {
		claim = sendRow{"done", worker + " claimed the request."}
	}
	rows = append(rows, queue, claim)
	if t.Stopped != "" {
		for i, row := range rows {
			if row.mark == "future" || row.mark == "active" {
				rows = rows[:i]
				break
			}
		}
		return append(rows, sendRow{"failed", stoppedReason(t)})
	}
	work := sendRow{"future", "A worker will process your prompt."}
	if phase >= domain.PlanningClaimed {
		work = sendRow{"active", worker + " is working on your prompt."}
	}
	switch live {
	case "Thinking":
		work.text = worker + " is reasoning about your prompt."
	case "Preparing tool call":
		work.text = worker + " is preparing a tool call."
	case "Generating reply":
		work.text = worker + " is writing the reply."
	}
	if phase == domain.PlanningFinished && t.Reply == "" && last.Output == nil {
		work = sendRow{"active", "Apparat is collecting the model’s result."}
	} else if phase == domain.PlanningFinished {
		work = sendRow{"done", worker + " finished working on your prompt."}
	}
	rows = append(rows, work)
	if last.Output != nil && last.Output.Finish == "tool_calls" {
		rows = append(rows, sendRow{"done", "The model requested a tool."})
		reply := sendRow{"active", "Apparat is handling the tool result before the next model call."}
		if last.Wait != nil {
			reply.text = "Apparat is waiting for the terminal command."
		}
		if t.Reply == "" {
			return append(rows, reply, sendRow{"future", "Apparat will send the tool result with the next model request."})
		}
	}
	return rows
}

func hostChecklistRows(rows []sendRow, t domain.ChatTurn, checks []domain.PlanningCheck) []sendRow {
	var result []sendRow
	for i, row := range rows {
		result = append(result, row)
		for _, c := range checks {
			if c.Turn != t.ID {
				continue
			}
			parent := 1
			if c.Task != "connect" {
				parent = 3
				if len(t.Steps) > 1 {
					parent++
				}
				for _, step := range t.Steps {
					if step.Retries > 0 {
						parent++
					}
				}
				if c.Task == "report" {
					parent++
				}
			}
			// Short or interrupted checklists still retain their observations before the outcome.
			limit := len(rows) - 1
			if t.Stopped != "" {
				limit--
			}
			parent = min(parent, max(0, limit))
			if i == parent {
				result = append(result, sendRow{"sub-" + c.State, c.Label})
			}
		}
	}
	return result
}
