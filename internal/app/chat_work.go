// Reconciles durable owner turns with the authenticated inference replicas.
// The owner releases the project lock before contacting workers or waiting for a reply.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"golang.org/x/sync/errgroup"
	"strings"
	"time"
)

type queuedProvider struct{}

func (queuedProvider) Dispatch(context.Context, domain.ChatRequest) (*domain.ChatOutput, error) {
	return nil, nil
}

func (n *Runtime) queueChatTurn(ctx context.Context, project, user string, s *domain.ChatSession, id, input string, titleModel domain.ModelRef, bindings domain.ChatBindings, knowledge *domain.ChatKnowledge, thinking domain.ThinkingLevel, size int) (bool, error) {
	if !domain.ValidContextSize(size) {
		return false, errors.New("invalid context size")
	}
	if !thinking.Valid() {
		return false, errors.New("invalid thinking level")
	}
	if !knowledge.Valid() {
		return false, errors.New("invalid knowledge snapshot")
	}
	changed, err := n.applyChatInput(ctx, project, s, id, input)
	if err == nil && changed {
		s.Turns[len(s.Turns)-1].ContextSize = size
		s.Bindings = bindings
		s.Turns[len(s.Turns)-1].Thinking = thinking
		s.Turns[len(s.Turns)-1].Knowledge = knowledge
	}
	if err == nil && changed && len(s.Turns) == 1 && titleModel.Valid() && (s.Description == domain.PromptTitle(input, 512) || strings.HasPrefix(input, s.Description+"\nAttached run: ")) {
		n.queueSessionTitle(ctx, project, user, *s, titleModel)
	}
	if err != nil || s.Pending() != id || user == "" {
		return changed, err
	}
	pool := "Project Pool"
	if s.Scope == domain.GlobalChat {
		// The transcript transaction records global work atomically.
		return changed, nil
	}
	w := persistence.ChatWork{ChatAddress: domain.ChatAddress{Project: project, Session: s.ID, Turn: id}, User: user, Pool: pool}
	return changed, n.database.AddChatWork(ctx, w)
}

func (n *Runtime) startChatWork(ctx context.Context) {
	if n.Personal != nil {
		n.discoveryWorkers.Go(func() {
			n.runTerminalCallbacks(ctx)
		})
	}
	if n.inference != nil || n.Personal != nil {
		n.discoveryWorkers.Go(func() {
			n.runChatWork(ctx)
		})
	}
}
func (n *Runtime) runChatWork(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for ctx.Err() == nil {
		if n.config.DesktopService && n.DirectoryOwner() == "" {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				continue
			}
		}
		if n.Personal != nil && n.DirectoryOwner() != "" {
			n.syncPersonalPlanning(ctx)
		}
		if n.inference != nil {
			n.inference.recoverMaintenance(ctx)
			n.inference.applyReceipts(ctx)
			n.mirrorGlobalMarkdown(ctx)
			n.inference.publishGlobals(ctx)
		}
		work, err := n.database.ChatWork(ctx)
		if err == nil {
			var group errgroup.Group
			group.SetLimit(8)
			for _, w := range work {
				if ctx.Err() != nil {
					break
				}
				group.Go(func() error {
					n.reconcileChatWork(ctx, w)
					return nil
				})
			}
			_ = group.Wait()
		}
		n.reconcileSessionTitles(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (n *Runtime) reconcileChatWork(ctx context.Context, w persistence.ChatWork) {
	s, err := n.Chat(ctx, w.Project, w.Session)
	if err != nil || len(s.Turns) == 0 {
		return
	}
	tail := s.Turns[len(s.Turns)-1]
	if tail.ID == w.Turn && tail.Stopped == domain.InterruptedChatStop {
		s, err = n.withChat(ctx, w.Project, w.Session, nil, func(current *domain.ChatSession) (bool, error) {
			if len(current.Turns) == 0 {
				return false, nil
			}
			t := &current.Turns[len(current.Turns)-1]
			if t.ID != w.Turn || t.Stopped != domain.InterruptedChatStop || t.Reply != "" || len(t.Steps) == 0 {
				return false, nil
			}
			last := t.Steps[len(t.Steps)-1]
			if last.Route != "cluster" || last.Output == nil || last.Output.Finish != "indeterminate" || last.Wait != nil {
				return false, nil
			}
			t.Stopped = ""
			return true, nil
		})
		if err != nil {
			return
		}
	}
	if s.Pending() != w.Turn {
		for _, t := range s.Turns {
			if t.ID == w.Turn {
				if !n.cancelStoppedGeneration(ctx, w, t) {
					return
				}
				_ = n.database.CompleteChatWork(ctx, w)
				break
			}
		}
		return
	}
	s, err = n.DriveChat(ctx, w.ChatAddress, "cluster", queuedProvider{})
	if err != nil || s.Pending() != w.Turn {
		return
	}
	wait := s.TerminalWait()
	if wait != nil && wait.Approver != "" {
		n.driveApprovedTerminal(ctx, w, s)
		return
	}
	steps := s.Turns[len(s.Turns)-1].Steps
	if len(steps) == 0 || steps[len(steps)-1].Wait != nil || steps[len(steps)-1].Output != nil {
		return
	}
	job := steps[len(steps)-1].Job
	out := n.clusterChatOutput(ctx, w, job)
	if out != nil {
		if out.Finish == "tool_calls" && len(out.Calls) == 1 && out.Calls[0].Name == "decision" {
			receipt := n.decisionReceipt(ctx, w, job, out.Calls[0])
			if receipt == nil {
				return
			}
			ctx = context.WithValue(ctx, decisionReceiptKey{}, receipt)
		}
		_, _ = n.DeliverChatOutput(ctx, w.ChatAddress, job, *out)
	}
}

func (n *Runtime) clusterChatOutput(ctx context.Context, w persistence.ChatWork, job string) *domain.ChatOutput {
	self := identity.Fingerprint(n.Keys.Public())
	var roster domain.InferenceRoster
	var clients map[string]*httpapi.WorkerClient
	if n.inference != nil {
		n.inference.mu.RLock()
		roster = n.inference.roster
		n.inference.mu.RUnlock()
	} else {
		if n.Personal == nil || n.Personal.Fingerprint() != w.User {
			return nil
		}
		roster, clients, _ = n.planningClients(ctx, w.User)
	}
	if len(roster.Peers) == 0 {
		return nil
	}
	packet, revision, err := n.database.BoundPacket(ctx, job, roster.Revision())
	if err != nil {
		return nil
	}
	j := domain.InferenceJob{Revision: revision, Owner: self, User: w.User, Pool: w.Pool, Packet: packet}
	admitted, err := n.database.PacketAdmitted(ctx, job)
	if err != nil {
		return nil
	}
	var out *domain.ChatOutput
	if n.inference != nil {
		r, e := n.database.InferenceRecord(ctx, job)
		if e == nil {
			out = r.Output
		}
		if out == nil && !admitted {
			answers := n.inference.fanout(ctx, roster, domain.InferenceCommand{Operation: "replicate", Job: j})
			if len(answers) == len(roster.Peers) {
				_ = n.database.AcknowledgePacket(ctx, job)
			}
		}
	} else {
		accepted := 0
		for _, peer := range roster.Peers {
			c := clients[peer.ID]
			if c == nil {
				continue
			}
			v, e := c.Inference(ctx, domain.InferenceCommand{Operation: "result", ID: job})
			if e != nil && !admitted {
				_, e = c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: j})
			} else if v.Output != nil && v.State == "finished" {
				out = v.Output
				break
			}
			if e == nil {
				accepted++
			}
		}
		if !admitted && accepted == len(roster.Peers) {
			_ = n.database.AcknowledgePacket(ctx, job)
		}
	}
	return out
}
