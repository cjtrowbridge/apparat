// Claims inference steps and commits their correlated results to the owner transcript.
// Dispatch happens after durable publication and outside all runtime or workspace locks.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/logging"
)

var chatRouteID = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,96}$`)

const maxChatSteps = 16

// DriveChat returns on asynchronous acceptance, completion, or a provider error.
// Existing outstanding jobs are never dispatched a second time.
func (n *Runtime) DriveChat(ctx context.Context, a domain.ChatAddress, route string, provider domain.ChatProvider) (domain.ChatSession, error) {
	if provider == nil || !chatRouteID.MatchString(route) {
		return domain.ChatSession{}, errors.New("a provider and stable route identifier are required")
	}
	for {
		var request domain.ChatRequest
		s, err := n.withChat(ctx, a.Project, a.Session, nil, func(s *domain.ChatSession) (bool, error) {
			if len(s.Turns) == 0 || s.Turns[len(s.Turns)-1].ID != a.Turn {
				return false, errors.New("select the current session turn")
			}
			if s.Pending() == "" {
				return false, nil
			}
			t := &s.Turns[len(s.Turns)-1]
			retry := false
			reviewFor := ""
			var call, phase string
			if len(t.Steps) > 0 {
				last := t.Steps[len(t.Steps)-1]
				if last.Wait != nil {
					if !last.Wait.Open && !last.Wait.Observe && last.Wait.TimeoutSeconds == 0 && last.Output != nil {
						// Upgrade an unanswered request saved before approval and execution had separate clocks.
						if restoreCommandTimeout(last.Wait, last.Output.Calls) {
							return true, nil
						}
					}
					if last.Wait.Observe && !time.Now().Before(last.Wait.Deadline) {
						return s.FinishTerminalWait(last.Job, "Wait expired. Check the terminal for the process state.", true), nil
					}
					return false, nil
				}
				if last.Route != route {
					return false, errors.New("turn is bound to another route")
				}
				if last.Output == nil {
					return false, nil
				}
				if last.Output.Finish == "tool_calls" && len(last.Results) > 0 && last.Review == nil {
					if time.Now().UnixMilli() < last.RetryAfter {
						return false, nil
					}
					call, phase = nextFork(last)
					if call != "" {
						reviewFor = last.Job
					}
				}
				retry = route == "cluster" && last.Output.Finish == "indeterminate"
				if retry && time.Now().UnixMilli() < last.RetryAfter {
					return false, nil
				}
			}
			if !retry && reviewFor == "" && len(t.Steps) >= maxChatSteps {
				t.Stopped = "Tool step budget exhausted"
				return true, nil
			}
			job, err := domain.NewID(time.Now(), nil)
			if err != nil {
				return false, err
			}
			var retries int
			if retry {
				last := t.Steps[len(t.Steps)-1]
				raw, e := n.database.FrozenChatPacket(ctx, last.Job)
				if e != nil {
					return false, e
				}
				if projectgit.Digest(string(raw)) != last.Digest || json.Unmarshal(raw, &request) != nil || request.ChatAddress != a || request.Job != last.Job || request.Route != route {
					return false, errors.New("invalid saved chat packet")
				}
				request.Job = job
				retries = last.Retries + 1
			} else if reviewFor != "" {
				request = forkPacket(a, route, job, *s, t.Steps[len(t.Steps)-1], call, phase)
			} else {
				request, err = n.chatPacket(ctx, a, route, job, *s, false)
			}
			if err != nil {
				return false, err
			}
			data, err := json.Marshal(request)
			if err != nil {
				return false, err
			}
			if route == "cluster" {
				err = n.database.FreezeChatPacket(ctx, job, data)
				if err != nil {
					return false, err
				}
			}
			step := domain.ChatStep{ForkCall: call, ForkStage: phase, ReviewFor: reviewFor, Primed: true, Job: job, Route: route, Digest: projectgit.Digest(string(data)), Retries: retries}
			if retry {
				step.LastInterruption = t.Steps[len(t.Steps)-1].Output.Interruption
				t.Steps[len(t.Steps)-1] = step
			} else {
				t.Steps = append(t.Steps, step)
			}
			return true, nil
		})
		if err != nil || request.Job == "" {
			return s, err
		}
		output, err := provider.Dispatch(ctx, request)
		if err != nil && (request.ForkStage != "" || len(request.ResponseSchema) > 0) && ctx.Err() == nil {
			var interruption domain.ModelInterruption
			errors.As(err, &interruption)
			output = &domain.ChatOutput{Finish: "error", Interruption: interruption}
			err = nil
		}
		if err != nil || output == nil {
			return s, err
		}
		s, err = n.DeliverChatOutput(ctx, a, request.Job, *output)
		if err != nil || s.Pending() == "" {
			return s, err
		}
	}
}

// DeliverChatOutput is the entry point for delayed worker callbacks and reconciliation.
func (n *Runtime) DeliverChatOutput(ctx context.Context, a domain.ChatAddress, job string, out domain.ChatOutput) (domain.ChatSession, error) {
	if len(out.Calls) == 0 {
		out.Calls = nil
	}
	var event logging.Event
	session, err := n.withChat(ctx, a.Project, a.Session, nil, func(s *domain.ChatSession) (bool, error) {
		for i := range s.Turns {
			t := &s.Turns[i]
			if t.ID != a.Turn {
				continue
			}
			for j := range t.Steps {
				step := &t.Steps[j]
				for _, result := range step.Results {
					if result.Fork == nil {
						continue
					}
					for _, attempt := range result.Fork.Attempts {
						if attempt.Job != job {
							continue
						}
						if attempt.OutputDigest != domain.InferenceDigest(out) {
							return false, errors.New("conflicting child receipt")
						}
						return false, nil
					}
				}
				if step.Review != nil && step.Review.Job == job {
					if step.Review.Digest != domain.InferenceDigest(out) {
						return false, errors.New("conflicting takeaway result")
					}
					return false, nil
				}
				if step.Job != job {
					continue
				}
				// A worker may have durably finished with EOS alone. Keep its raw queue
				// receipt and classify it consistently for first or duplicate delivery.
				if step.Route == "cluster" && step.ReviewFor == "" && out.Finish == "stop" && len(out.Calls) == 0 && strings.TrimSpace(out.Text) == "" {
					out.Finish = "indeterminate"
					out.Interruption = domain.ModelEmptyReply
				}
				if step.Output != nil {
					if !sameChatOutput(*step.Output, out) {
						return false, errors.New("conflicting inference result")
					}
					return false, nil
				}
				if s.Pending() != a.Turn || j != len(t.Steps)-1 {
					return false, errors.New("inference result is stale")
				}
				if step.ReviewFor != "" {
					if j == 0 || t.Steps[j-1].Job != step.ReviewFor {
						return false, errors.New("takeaway job has no matching tool step")
					}
					if step.ForkCall != "" {
						event = applyFork(&t.Steps[j-1], *step, out)
					} else {
						applyTakeaways(&t.Steps[j-1], job, out)
					}
					t.Steps = slices.Delete(t.Steps, j, j+1)
					return true, nil
				}
				if !utf8.ValidString(out.Text) || strings.ContainsRune(out.Text, 0) {
					return false, errors.New("invalid assistant text")
				}
				for _, c := range out.Calls {
					if c.Takeaway != "" {
						return false, errors.New("a tool request cannot supply its own takeaway")
					}
				}
				switch out.Finish {
				case "stop":
					if len(out.Calls) > 0 || strings.TrimSpace(out.Text) == "" {
						return false, errors.New("invalid final assistant message")
					}
					t.Reply = out.Text
				case "tool_calls":
					wait := terminalWait(job, out.Calls, time.Now())
					if wait != nil && step.Route == "cluster" {
						wait.Controller, wait.Terminal = s.Bindings.Sender, s.Bindings.Terminal
						if s.Scope == domain.GlobalChat {
							wait.Controller = s.TerminalHost
						}
						step.Wait = wait
						step.Output = &out
						return true, nil
					}
					results, err := n.chatToolBatch(ctx, a.Project, s, out.Calls)
					if err != nil {
						return false, err
					}
					step.Results = results
				case "indeterminate":
					if step.Route == "cluster" {
						step.RetryAfter = time.Now().Add(time.Second * (2 << min(7, max(0, step.Retries)))).UnixMilli()
					} else {
						t.Stopped = domain.InterruptedChatStop
					}
				case "length", "error", "cancelled":
					t.Stopped = "Provider finished: " + out.Finish
				default:
					return false, errors.New("unsupported provider finish reason")
				}
				step.Output = &out
				return true, nil
			}
		}
		return false, errors.New("unknown inference job")
	})
	if err == nil && event.Event != "" {
		_ = n.logger.Write(event)
	}
	return session, err
}

// StopChatTurn fences late replies. Provider-side cancellation is adapter-specific.
func (n *Runtime) StopChatTurn(ctx context.Context, a domain.ChatAddress) (domain.ChatSession, error) {
	return n.withChat(ctx, a.Project, a.Session, nil, func(s *domain.ChatSession) (bool, error) {
		for i := range s.Turns {
			t := &s.Turns[i]
			if t.ID == a.Turn && t.Stopped == "Cancelled by user" {
				return false, nil
			}
		}
		if s.Pending() != a.Turn || a.Turn == "" {
			return false, errors.New("select a pending turn")
		}
		s.Turns[len(s.Turns)-1].Stopped = "Cancelled by user"
		return true, nil
	})
}

// OutstandingChatRequest reconstructs the exact claimed packet for a queue adapter
// reconciling by job ID. This read does not authorize a fresh provider attempt.
func (n *Runtime) OutstandingChatRequest(ctx context.Context, a domain.ChatAddress) (domain.ChatRequest, error) {
	s, err := n.Chat(ctx, a.Project, a.Session)
	if err != nil {
		return domain.ChatRequest{}, err
	}
	if a.Turn == "" || s.Pending() != a.Turn {
		return domain.ChatRequest{}, errors.New("select a pending turn")
	}
	t := s.Turns[len(s.Turns)-1]
	if len(t.Steps) == 0 || t.Steps[len(t.Steps)-1].Output != nil {
		return domain.ChatRequest{}, errors.New("turn has no outstanding provider job")
	}
	step := t.Steps[len(t.Steps)-1]
	var request domain.ChatRequest
	if step.ReviewFor != "" && len(t.Steps) >= 2 {
		if step.ForkCall != "" {
			request = forkPacket(a, step.Route, step.Job, s, t.Steps[len(t.Steps)-2], step.ForkCall, step.ForkStage)
		} else {
			request = takeawayPacket(a, step.Route, step.Job, s, t.Steps[len(t.Steps)-2])
		}
	} else {
		request, err = n.chatPacket(ctx, a, step.Route, step.Job, s, !step.Primed)
	}
	if err != nil {
		return domain.ChatRequest{}, err
	}
	data, err := json.Marshal(request)
	if err != nil {
		return domain.ChatRequest{}, err
	}
	if projectgit.Digest(string(data)) != step.Digest {
		return domain.ChatRequest{}, errors.New("request changed since dispatch; reconcile using original job ID")
	}
	return request, nil
}
