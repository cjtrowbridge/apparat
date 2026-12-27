// Separates the once-only worker claim from replication to disconnected peers.
// A returning replica can receive the original packet and the already completed attempt.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"slices"
	"sync"
	"time"
)

// The job owner is fixed in the packet digest. Network observations never elect an owner.
func claimVoters(roster domain.InferenceRoster, owner, executor string) domain.InferenceRoster {
	required := domain.InferenceRoster{Cluster: roster.Cluster}
	found := false
	for _, peer := range roster.Peers {
		if peer.ID == owner {
			found = true
		}
		if peer.ID == executor || peer.ID == owner {
			required.Peers = append(required.Peers, peer)
		}
	}
	if found {
		return required
	}
	// Client-owned jobs and an explicitly withdrawn owner retain their agreed voting roster.
	return roster
}

func (p *inferencePool) rebuildClaimTable(ctx context.Context, r domain.InferenceRoster) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rebuildLocked(ctx, r)
}
func (p *inferencePool) rebuildLocked(ctx context.Context, r domain.InferenceRoster) error {
	table, err := domain.NewClaimTable(r.Revision(), r.IDs())
	if err != nil {
		return err
	}
	table.Recovered()
	recheck := map[string]bool{}
	owners := map[string]bool{}
	err = p.db.InferenceRecords(ctx, func(row domain.InferenceRecord) error {

		e := table.Admit(row.Job.Packet.Job, domain.InferenceDigest(row.Job))
		if e != nil {
			return e
		}
		if row.Job.Owner == p.self && (p.table == nil || p.recoveredOwners[row.Job.Packet.Job]) &&
			(row.State == "queued" || row.State == "owned") {
			owners[row.Job.Packet.Job] = true
		}
		if row.State == "queued" {
			if !table.Member(row.Job.Owner) {
				recheck[row.Job.Packet.Job] = true
			}
		} else {
			c := row.Claim
			if row.State == "finished" {
				c.Revision = r.Revision()
			}
			table.Transition(c.Executor, "confirm", c)
			table.Transition(c.Executor, "own", c)
			if row.State == "finished" {
				table.Transition(c.Executor, "finish", c)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	p.recheckJobs = recheck
	p.recoveredOwners = owners
	p.waitingVotes.Clear()
	p.roster = r
	p.table = table
	p.signal()
	return nil
}

// A restored owner can predate its own delivery. Peers can veto a
// replay, but cannot authorize a start or supply a replacement output.
func (p *inferencePool) checkOwnerHistory(ctx context.Context, c domain.InferenceClaim) bool {
	p.mu.RLock()
	check := p.recoveredOwners[c.Job]
	roster := p.roster
	p.mu.RUnlock()
	if !check {
		return true
	}
	others := roster
	others.Peers = slices.DeleteFunc(slices.Clone(roster.Peers), func(peer domain.InferencePeer) bool {
		return peer.ID == p.self
	})
	probe := c
	probe.Executor = p.self
	probe.Revision = roster.Revision()
	replies := p.fanout(ctx, others, domain.InferenceCommand{Operation: "inspect", Claim: probe})
	if len(replies) != len(others.Peers) {
		return false
	}
	// A remote executor with a completed receipt retries delivery using
	// confirm, own and finish. Only that exact attempt can proceed.
	executor := replies[c.Executor].Answer
	for _, v := range replies {
		switch v.Answer.State {
		case "", "missing":
		case "finished":
			if executor.State != "finished" || executor.Holder != c || v.Answer.Holder != c {
				return false
			}
		case "reserved", "owned":
			if c.Executor == p.self || v.Answer.Holder != c {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// Only jobs already queued when the table was rebuilt can have lost this
// executor's volatile proposal. Inspect before a fresh vote can displace it.
// Inspection never substitutes for the subsequent confirm and own rounds.
func (p *inferencePool) recoverProposal(ctx context.Context, voters domain.InferenceRoster, candidate domain.InferenceClaim) (domain.InferenceClaim, bool) {
	replies := p.fanout(ctx, voters, domain.InferenceCommand{Operation: "inspect", Claim: candidate})
	if !p.votesReceived(candidate.Job, voters, replies) {
		return candidate, false
	}
	var prior domain.InferenceClaim
	for _, reply := range replies {
		answer := reply.Answer
		h := answer.Holder
		if h.Executor != p.self {
			continue
		}
		if answer.State != "reserved" && answer.State != "owned" {
			return candidate, false
		}
		expected := candidate
		expected.Attempt = h.Attempt
		if h != expected || !domain.ValidID(h.Attempt) || prior.Executor != "" && prior != h {
			return candidate, false
		}
		prior = h
	}
	if prior.Executor != "" {
		return prior, true
	}
	return candidate, true
}

func (p *inferencePool) votesReceived(job string, voters domain.InferenceRoster, replies map[string]domain.InferenceReply) bool {
	var missing []string
	for _, peer := range voters.Peers {
		// A reachable peer without the job has replied but cannot vote yet.
		// Keep transport completeness separate from the user's wait list.
		reply, ok := replies[peer.ID]
		if peer.ID != p.self && (!ok || reply.Answer.State == "missing") {
			missing = append(missing, peer.ID)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		p.waitingVotes.Store(job, missing)
	} else {
		p.waitingVotes.Delete(job)
	}
	return len(replies) == len(voters.Peers)
}

func (p *inferencePool) startWorkers(ctx context.Context, workers *sync.WaitGroup) {
	workers.Go(func() {
		p.watchDirectJobs(ctx)
	})
	workers.Go(func() {
		p.watchParticipation(ctx)
	})
	workers.Go(func() {
		p.scanModels(ctx)
	})
	workers.Go(func() {
		p.followTransfers(ctx)
	})
	workers.Go(func() {
		p.run(ctx)
	})
	workers.Go(func() {
		p.deliverResults(ctx)
	})
}

func (p *inferencePool) deliverResults(ctx context.Context) {
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for ctx.Err() == nil {
		p.deliverPendingResults(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (p *inferencePool) deliverPendingResults(ctx context.Context) bool {
	roster := p.votingRoster()
	if len(roster.Peers) == 0 {
		return false
	}
	after := ""
	delivered := false
	for ctx.Err() == nil {
		rows, err := p.db.PendingInferenceResults(ctx, p.self, after)
		if err != nil || len(rows) == 0 {
			break
		}
		for _, r := range rows {
			after = r.Job.Packet.Job
			if p.deliverReceipt(ctx, roster, r) {
				delivered = true
			}
		}
	}
	return delivered
}

func (p *inferencePool) deliverReceipt(ctx context.Context, roster domain.InferenceRoster, r domain.InferenceRecord) bool {
	if roster.Generation != "" && r.Claim.Revision != roster.Revision() {
		cmd := domain.InferenceCommand{Operation: "restore-result", Job: r.Job, Claim: r.Claim, Output: r.Output}
		targets := roster
		targets.Peers = nil
		for _, peer := range roster.Peers {
			if peer.ID != p.self {
				targets.Peers = append(targets.Peers, peer)
			}
		}
		replies := p.fanout(ctx, targets, cmd)
		if len(replies) != len(targets.Peers) {
			return false
		}
		for _, reply := range replies {
			if reply.State != "finished" {
				return false
			}
		}
		return p.db.InferenceDelivered(ctx, r.Claim, roster) == nil
	}
	q := domain.InferenceCommand{Operation: "finish", Claim: r.Claim, Output: r.Output}
	replies := p.fanout(ctx, roster, q)
	for _, peer := range roster.Peers {
		reply, ok := replies[peer.ID]
		if !ok || peer.ID == p.self || reply.Answer.State == "finished" {
			continue
		}
		client, err := p.peerClient(peer)
		if err != nil {
			continue
		}
		// A peer may have expanded its roster before receiving this terminal result.
		// Replay only the sealed output when the peer confirms a different revision.
		if reply.Answer.State == "invalid" {
			state, e := client.Call(ctx, domain.InferenceCommand{Operation: "participation-state"})
			if e != nil || state.State == "" || state.State == r.Claim.Revision {
				continue
			}
			ack, e := client.Call(ctx, domain.InferenceCommand{Operation: "restore-result", Job: r.Job, Claim: r.Claim, Output: r.Output})
			if e == nil && ack.State == "finished" {
				reply.Answer.State = "finished"
				reply.Answer.Holder = r.Claim
				replies[peer.ID] = reply
			}
			continue
		}
		if reply.Answer.State == "missing" {
			_, err = client.Call(ctx, domain.InferenceCommand{Operation: "replicate-queued", Job: r.Job})
			if err != nil {
				continue
			}
		}
		for _, op := range []string{"confirm", "own", "finish"} {
			cmd := domain.InferenceCommand{Operation: op, Claim: r.Claim}
			if op == "finish" {
				cmd.Output = r.Output
			}
			ack, e := client.Call(ctx, cmd)
			if e != nil || ack.Answer.Holder != r.Claim {
				break
			}
			replies[peer.ID] = ack
		}
	}
	if !allReplies(roster, replies, r.Claim, "finished") {
		return false
	}
	return p.db.InferenceDelivered(ctx, r.Claim, roster) == nil
}

// Each request is authenticated independently. A missing peer leaves the job pending.
func (p *inferencePool) fanout(ctx context.Context, r domain.InferenceRoster, q domain.InferenceCommand) map[string]domain.InferenceReply {
	start := time.Now()
	var mu sync.Mutex
	var group sync.WaitGroup
	replies := map[string]domain.InferenceReply{}
	if q.Operation == "confirm" {
		p.observer.beginConfirmation(r.Peers)
	}
	for _, peer := range r.Peers {
		group.Go(func() {
			sent := time.Now()
			if q.Operation == "confirm" {
				defer p.observer.endConfirmation(peer.ID)
			}
			var v domain.InferenceReply
			var e error
			if peer.ID == p.self {
				v, e = p.InferencePeer(ctx, p.self, q)
			} else {
				var client *httpapi.InferenceClient
				client, e = p.peerClient(peer)
				if e == nil {
					v, e = client.Call(ctx, q)
				}
			}
			if q.Operation == "confirm" || q.Operation == "own" || q.Operation == "finish" {
				p.observer.round(peer.ID, e == nil, time.Since(sent))
			}
			if e == nil {
				mu.Lock()
				replies[peer.ID] = v
				mu.Unlock()
			}
		})
	}
	group.Wait()
	if q.Operation == "replicate" {
		complete := len(replies) == len(r.Peers)
		p.timing.Observe(true, complete, p.observer.propagationTime("admit/"+q.Job.Packet.Job, start, complete))
	}
	if q.Operation == "confirm" || q.Operation == "own" || q.Operation == "finish" {
		expected := map[string]string{"confirm": "reserved", "own": "owned", "finish": "finished"}[q.Operation]
		complete := len(replies) == len(r.Peers)
		for _, v := range replies {
			agreed := v.Answer.State == expected || q.Operation == "confirm" && v.Answer.State == "owned"
			complete = complete && v.Answer.Holder == q.Claim && agreed
		}
		elapsed := time.Since(start)
		if q.Operation != "confirm" {
			elapsed = p.observer.propagationTime(q.Operation+"/"+q.Claim.Job, start, complete)
		}
		p.timing.Observe(q.Operation != "confirm", complete, elapsed)
		p.observer.pulse()
	}
	return replies
}

func (p *inferencePool) signal() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}
