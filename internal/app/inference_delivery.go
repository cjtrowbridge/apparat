// Separates the once-only worker claim from replication to disconnected peers.
// A returning replica can receive the original packet and the already completed attempt.
package app

import (
	"context"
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
	return p.db.InferenceDelivered(ctx, r.Claim) == nil
}
