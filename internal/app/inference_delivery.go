// Separates the once-only worker claim from replication to disconnected peers.
// A returning replica can receive the original packet and the already completed attempt.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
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
