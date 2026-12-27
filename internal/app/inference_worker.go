// Pulls compatible jobs in pool order whenever this worker's model slot is free.
// The immutable worker owner and executor seal ownership before a provider starts.
package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (p *inferencePool) run(ctx context.Context) {
	for ctx.Err() == nil {
		if p.nextSetup(ctx) {
			continue
		}
		progress := p.dispatchNext(ctx)
		if progress {
			continue
		}
		timer := time.NewTimer(p.timing.Snapshot().Recheck)
		select {
		case <-ctx.Done():
		case <-p.wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}
func (p *inferencePool) dispatchNext(ctx context.Context) bool {
	p.mu.RLock()
	table := p.table
	p.mu.RUnlock()
	roster := p.votingRoster()
	if table == nil || len(roster.Peers) == 0 {
		return false
	}
	inventory := p.inventory.Snapshot()
	blocked := map[string]bool{}
	const batch = 16
	var after *domain.InferenceRecord
	for ctx.Err() == nil {
		rows, err := p.db.RunnableInference(ctx, p.self, inventory.HasText(time.Now()) || inventory.HasDecision(time.Now()), after, batch)
		if err != nil {
			return false
		}
		for _, r := range rows {
			if ctx.Err() != nil {
				return false
			}
			if p.tryInference(ctx, roster, inventory, r, blocked) {
				return true
			}
		}
		if len(rows) < batch {
			p.observer.prune(blocked)
			break
		}
		after = &rows[len(rows)-1]
	}
	return false
}
func (p *inferencePool) tryInference(ctx context.Context, roster domain.InferenceRoster, inventory domain.WorkerInventory, r domain.InferenceRecord, blocked map[string]bool) bool {
	j := r.Job
	if r.State == "queued" && !p.canRepropose(ctx, roster, j) {
		return false
	}
	local := inventory.ServeModel(j.Packet, time.Now())
	if !local.Valid() || p.setup.blocked(local.Name, local.Digest) {
		return false
	}
	allowed, e := p.db.InferenceAccess(ctx, roster.Cluster, j.User, j.Pool, p.self, r.State == "owned", j.Packet.Decision != nil)
	if e != nil || !allowed {
		return false
	}
	// A local ownership grant can survive a restart before provider start.
	// Its only voter is this worker, so check membership on resume too.
	if j.Owner == p.self && !p.confirmParticipation(ctx, roster) {
		return false
	}
	provider, e := chatprovider.NewCompletions(fmt.Sprintf("http://127.0.0.1:%d/api/chat", inventory.Port), local.Name, "")
	if e != nil {
		return false
	}
	for _, model := range inventory.Models {
		if model.Name == local.Name && model.Digest == local.Digest {
			provider.ModelContextTokens = model.MaxContextTokens
			break
		}
	}
	if p.execute(ctx, roster, r, local, provider) {
		p.observer.stalled(j.User, false)
		return true
	}
	blocked[j.User] = true
	p.observer.stalled(j.User, true)
	return false
}
func allReplies(roster domain.InferenceRoster, replies map[string]domain.InferenceReply, c domain.InferenceClaim, states ...string) bool {
	if len(replies) != len(roster.Peers) {
		return false
	}
	for _, peer := range roster.Peers {
		a := replies[peer.ID].Answer
		ok := false
		for _, state := range states {
			ok = ok || a.State == state
		}
		if a.Holder != c || !ok {
			return false
		}
	}
	return true
}
func (p *inferencePool) execute(ctx context.Context, roster domain.InferenceRoster, r domain.InferenceRecord, served domain.ModelRef, provider domain.ChatProvider) bool {
	if r.State == "owned" && r.Claim.Revision != roster.Revision() {
		return p.resumeOwned(ctx, roster, r, served, provider)
	}
	voters := claimVoters(roster, r.Job.Owner, p.self)
	c := r.Claim
	recovered := false
	if r.State == "queued" {
		p.mu.Lock()
		now := time.Now().Truncate(time.Millisecond)
		if !now.After(p.lastAttempt) {
			now = p.lastAttempt.Add(time.Millisecond)
		}
		p.lastAttempt = now
		p.mu.Unlock()
		attempt, err := domain.NewID(now, nil)
		if err != nil {
			return false
		}
		p.mu.RLock()
		revision := p.roster.Revision()
		recheck := p.recheckJobs[r.Job.Packet.Job]
		p.mu.RUnlock()
		c = domain.InferenceClaim{Job: r.Job.Packet.Job, Revision: revision, Digest: domain.InferenceDigest(r.Job), Executor: p.self, Attempt: attempt}
		if recheck {
			fresh := c
			var ready bool
			c, ready = p.recoverProposal(ctx, voters, c)
			recovered = c != fresh
			if !ready {
				return false
			}
		}
	}
	p.mu.Lock()
	if c.Revision != p.roster.Revision() || roster.Generation != p.roster.Generation {
		p.mu.Unlock()
		return false
	}
	p.executing++
	previous, retained := p.active[c.Job]
	if retained {
		c = previous
	}
	p.active[c.Job] = c
	p.mu.Unlock()
	keep := false
	defer func() {
		p.mu.Lock()
		p.executing--
		if !keep {
			delete(p.active, c.Job)
		}
		p.mu.Unlock()
	}()
	q := domain.InferenceCommand{Operation: "confirm", Claim: c}
	if r.Job.Owner != p.self {
		for _, peer := range voters.Peers {
			if peer.ID != r.Job.Owner {
				continue
			}
			owner := domain.InferenceRoster{Cluster: voters.Cluster, Peers: []domain.InferencePeer{peer}}
			replies := p.fanout(ctx, owner, q)
			p.votesReceived(c.Job, owner, replies)
			reply, answered := replies[peer.ID]
			if !answered {
				return false
			}
			answer := reply.Answer
			if answer.State == "owned" && answer.Holder.Executor == p.self && answer.Holder.Digest == c.Digest && answer.Holder.Job == c.Job && answer.Holder.Revision == c.Revision {
				c = answer.Holder
				q.Claim = c
			}
			if answer.Holder != c || answer.State != "reserved" && answer.State != "owned" {
				if answer.State == "missing" {
					client, e := p.peerClient(peer)
					if e == nil {
						_, _ = client.Call(ctx, domain.InferenceCommand{Operation: "replicate-queued", Job: r.Job})
					}
				}
				return false
			}
			seal := domain.InferenceCommand{Operation: "own", Claim: c}
			replies = p.fanout(ctx, owner, seal)
			p.votesReceived(c.Job, owner, replies)
			if !allReplies(owner, replies, c, "owned") {
				keep = true
				return false
			}
			voters = domain.InferenceRoster{Cluster: voters.Cluster, Peers: []domain.InferencePeer{{ID: p.self}}}
			break
		}
	}
	local, err := p.InferencePeer(ctx, p.self, q)
	if err != nil {
		return false
	}
	if local.Answer.Holder != c {
		p.recheckReservation(ctx, roster, local.Answer, r.Job.Owner == p.self)
		return false
	}
	replies := p.fanout(ctx, voters, q)
	p.votesReceived(c.Job, voters, replies)
	if !allReplies(voters, replies, c, "reserved", "owned") {
		for _, peer := range voters.Peers {
			reply, answered := replies[peer.ID]
			if !answered || reply.Answer.State != "missing" || peer.ID == p.self {
				continue
			}
			client, e := p.peerClient(peer)
			if e == nil {
				_, _ = client.Call(ctx, domain.InferenceCommand{Operation: "replicate-queued", Job: r.Job})
			}
		}
		// A remote grant can already be sealed. Keep its matching proposal
		// across an interrupted round or a replica that needs the packet.
		if recovered {
			for _, reply := range replies {
				if reply.Answer.State == "owned" || reply.Answer.State == "missing" {
					return false
				}
			}
			if len(replies) != len(voters.Peers) {
				return false
			}
		}
		var winner domain.InferenceClaim
		if r.State == "queued" && len(replies) == len(voters.Peers) {
			best := c
			contended := false
			for _, v := range replies {
				h := v.Answer
				if h.Holder == c {
					continue
				}
				if h.State != "reserved" {
					contended = false
					break
				}
				contended = true
				if domain.CompareClaim(h.Holder, best) < 0 {
					best = h.Holder
				}
			}
			if contended {
				keep = best == c
				winner = best
			}
		}
		if keep {
			return false
		}
		if r.State == "queued" {
			if winner.Executor != "" {
				// Yield our local vote to the observed contender before another local scan.
				p.table.Transition(p.self, "withdraw", c)
				p.table.Transition(winner.Executor, "confirm", winner)
			}
			q.Operation = "withdraw"
			p.fanout(ctx, voters, q)
		}
		return false
	}
	q.Operation = "own"
	replies = p.fanout(ctx, voters, q)
	p.votesReceived(c.Job, voters, replies)
	if !allReplies(voters, replies, c, "owned") {
		// A lost local write may leave only remote ownership receipts.
		// Retry the same attempt until the local ledger settles it.
		keep = true
		return false
	}
	return p.runOwned(ctx, roster, r, c, served, provider)
}

func (p *inferencePool) runOwned(ctx context.Context, roster domain.InferenceRoster, r domain.InferenceRecord, c domain.InferenceClaim, served domain.ModelRef, provider domain.ChatProvider) bool {
	err := p.db.StartInference(ctx, c, served)
	if err != nil {
		return false
	}
	p.observer.slot(true)
	defer p.observer.slot(false)
	// Translate only the transport copy, after confirming the immutable job.
	r.Job.Packet.Model = served
	dispatchCtx := p.providerTrace(ctx, c, provider)
	output, err := p.dispatchCancellable(dispatchCtx, r, provider)
	if err != nil || output == nil {
		var cause domain.ModelInterruption
		errors.As(err, &cause)
		output = &domain.ChatOutput{Finish: "indeterminate", Interruption: cause}
	}
	err = p.db.FinishInference(ctx, c, *output)
	if err != nil {
		return false
	}
	if output.Decision != nil && output.Finish == "decision" && r.Job.Packet.Decision != nil && r.Job.Packet.Decision.Accepts(*output.Decision) {
		p.recordDecisionReady(ctx, served)
	}
	voters := claimVoters(roster, r.Job.Owner, p.self)
	if len(voters.Peers) == len(roster.Peers) {
		return p.publishResult(ctx, roster, c, *output)
	}
	// Hand the result to the owner immediately. Other replicas catch up independently.
	p.fanout(ctx, voters, domain.InferenceCommand{Operation: "finish", Claim: c, Output: output})
	return true
}
func (p *inferencePool) publishResult(ctx context.Context, roster domain.InferenceRoster, c domain.InferenceClaim, out domain.ChatOutput) bool {
	q := domain.InferenceCommand{Operation: "finish", Claim: c, Output: &out}
	replies := p.fanout(ctx, roster, q)
	if !allReplies(roster, replies, c, "finished") {
		return false
	}
	return p.db.InferenceDelivered(ctx, c, roster) == nil
}

// A contender can disappear between reserving and sealing. Only the job owner can
// release that tentative reservation on loss of contact, before granting ownership.
func (p *inferencePool) inspectClaim(ctx context.Context, table *domain.ClaimTable, caller string, q domain.InferenceCommand) (v domain.InferenceReply, err error) {
	p.mu.RLock()
	if table != p.table || !p.mayVote(caller) {
		p.mu.RUnlock()
		return v, httpapi.ErrDenied
	}
	if q.Operation == "confirm" && p.recoveredOwners[q.Claim.Job] {
		v.Answer = table.Transition(caller, "inspect", q.Claim)
		p.mu.RUnlock()
		if v.Answer.State == "invalid" || v.Answer.State == "withdrawn" {
			return v, nil
		}
		if !p.checkOwnerHistory(ctx, q.Claim) {
			return domain.InferenceReply{}, domain.ErrUnavailable
		}
		p.mu.RLock()
		if table != p.table || !p.mayVote(caller) {
			p.mu.RUnlock()
			return v, httpapi.ErrDenied
		}
	}
	v.Answer = table.Transition(caller, q.Operation, q.Claim)
	roster := p.roster
	p.mu.RUnlock()
	if caller != p.self && q.Operation == "confirm" && v.Answer.State == "reserved" && v.Answer.Holder != q.Claim {
		row, e := p.db.InferenceRecord(ctx, q.Claim.Job)
		if e == nil && row.Job.Owner == p.self {
			p.recheckReservation(ctx, roster, v.Answer, true)
		}
	}
	return v, nil
}
func (p *inferencePool) recheckReservation(ctx context.Context, r domain.InferenceRoster, a domain.ClaimAnswer, authoritative bool) {
	if a.State != "reserved" {
		return
	}
	for _, peer := range r.Peers {
		if peer.ID != a.Holder.Executor {
			continue
		}
		c, err := p.peerClient(peer)
		if err != nil {
			return
		}
		v, err := c.Call(ctx, domain.InferenceCommand{Operation: "recheck", Claim: a.Holder})
		if err == nil && v.State == "withdrawn" || authoritative && ctx.Err() == nil && domain.ContactInterrupted(err) {
			p.mu.Lock()
			defer p.mu.Unlock()
			p.table.Transition(a.Holder.Executor, "withdraw", a.Holder)
		}
	}
}
