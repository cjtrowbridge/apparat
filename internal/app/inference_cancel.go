// Fences a stopped turn at its owner and interrupts that turn's exact provider request.
// The saved work row retries cancellation delivery to disconnected roster members.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (p *inferencePool) cancelGeneration(ctx context.Context, owner, user, job string) (domain.InferenceReply, error) {
	if owner == "" || user == "" || !domain.ValidID(job) {
		return domain.InferenceReply{}, httpapi.ErrDenied
	}
	err := p.db.CancelGeneration(ctx, owner, user, job)
	if err != nil {
		return domain.InferenceReply{}, err
	}
	key := [3]string{owner, user, job}
	value, ok := p.generationCancels.Load(key)
	if ok {
		value.(context.CancelFunc)()
	}
	return domain.InferenceReply{State: "cancelled"}, nil
}

func (p *inferencePool) dispatchCancellable(ctx context.Context, r domain.InferenceRecord, provider domain.ChatProvider) (*domain.ChatOutput, error) {
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	key := [3]string{r.Job.Owner, r.Job.User, r.Job.Packet.Job}
	p.generationCancels.Store(key, cancel)
	defer p.generationCancels.Delete(key)
	stopped, err := p.db.GenerationCancelled(ctx, r.Job)
	if err != nil {
		return nil, err
	}
	if stopped {
		return &domain.ChatOutput{Finish: "cancelled"}, nil
	}
	out, err := p.dispatchPreview(child, r, provider)
	if child.Err() != nil && ctx.Err() == nil {
		return &domain.ChatOutput{Finish: "cancelled"}, nil
	}
	return out, err
}

func (n *Runtime) cancelStoppedGeneration(ctx context.Context, w persistence.ChatWork, t domain.ChatTurn) bool {
	if (t.Stopped != domain.UserStopped && t.Stopped != domain.UserSteered) || len(t.Steps) == 0 {
		return true
	}
	step := t.Steps[len(t.Steps)-1]
	if step.Output != nil || step.Route != "cluster" {
		return true
	}
	complete := n.cancelChatJob(ctx, w, step.Job)
	child := decisionChildID(step.Job)
	_, err := n.database.FrozenChatPacket(ctx, child)
	if err == nil {
		return n.cancelChatJob(ctx, w, child) && complete
	}
	return complete
}

func (n *Runtime) cancelChatJob(ctx context.Context, w persistence.ChatWork, job string) bool {
	q := domain.InferenceCommand{Operation: "cancel-generation", ID: job, Job: domain.InferenceJob{User: w.User}}
	p := n.inference
	if p != nil {
		roster := p.votingRoster()
		return len(roster.Peers) > 0 && len(p.fanout(ctx, roster, q)) == len(roster.Peers)
	}
	roster, clients, _ := n.planningClients(ctx, w.User)
	complete := len(roster.Peers) > 0
	for _, peer := range roster.Peers {
		c := clients[peer.ID]
		if c == nil {
			complete = false
			continue
		}
		_, err := c.Inference(ctx, q)
		if err != nil {
			complete = false
		}
	}
	return complete
}
