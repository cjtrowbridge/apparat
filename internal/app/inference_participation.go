// Projects signed participation changes onto the authenticated worker directory.
// Historical job owners remain fixed when the active voting set changes.
package app

import (
	"context"
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"golang.org/x/sync/errgroup"
	"slices"
	"time"
)

func (p *inferencePool) filterMembership(ctx context.Context, r domain.InferenceRoster) (domain.InferenceRoster, error) {
	entries, err := p.db.DeviceParticipation(ctx, r.Cluster)
	if err != nil {
		return r, err
	}
	paused := map[string]bool{}
	retired := map[string]bool{}
	var generations []string
	for _, entry := range entries {
		retired[entry.Edit.Target] = entry.Edit.Value == "retired"
		paused[entry.Edit.Target] = entry.Edit.Value != "active"
		if entry.Edit.Value == "retired" {
			generations = append(generations, "retired-"+entry.Edit.Target)
		} else {
			generations = append(generations, entry.Edit.ID)
		}
	}
	r.Generation = ""
	if len(generations) > 0 {
		r.Generation = domain.InferenceDigest(generations)
	}
	all := append(slices.Clone(r.Peers), r.Inactive...)
	r.Peers = nil
	r.Inactive = nil
	seen := map[string]bool{}
	for _, peer := range all {
		if seen[peer.ID] || retired[peer.ID] {
			continue
		}
		seen[peer.ID] = true
		if paused[peer.ID] && peer.ID != p.self {
			r.Inactive = append(r.Inactive, peer)
		} else {
			r.Peers = append(r.Peers, peer)
		}
	}
	return r, nil
}

func (p *inferencePool) RefreshParticipation(ctx context.Context) error {
	p.mu.RLock()
	r := p.roster
	p.mu.RUnlock()
	if len(r.Peers) == 0 {
		return nil
	}
	return p.install(ctx, r)
}

func (p *inferencePool) restoreResult(ctx context.Context, caller string, q domain.InferenceCommand) (domain.InferenceReply, error) {
	var v domain.InferenceReply
	if q.Claim.Executor != caller || q.Claim.Job != q.Job.Packet.Job || q.Output == nil {
		return v, httpapi.ErrDenied
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.table == nil || !p.table.Member(caller) {
		return v, httpapi.ErrDenied
	}
	current := q.Claim
	current.Revision = p.roster.Revision()
	existing := p.table.Transition(caller, "inspect", current)
	if existing.Holder.Job != "" && existing.Holder != current && existing.Holder != q.Claim {
		return v, httpapi.ErrDenied
	}
	record := domain.InferenceRecord{Job: q.Job, Claim: q.Claim, State: "finished", Output: q.Output}
	err := p.db.RestoreInferenceRecord(ctx, record)
	if err != nil {
		return v, err
	}
	err = p.table.Admit(q.Claim.Job, q.Claim.Digest)
	if err != nil {
		return v, err
	}
	c := q.Claim
	c.Revision = p.roster.Revision()
	for _, op := range []string{"confirm", "own", "finish"} {
		p.table.Transition(caller, op, c)
	}
	v.State = "finished"
	return v, nil
}

// Paused pins may read membership for rejoining. They cannot vote or read job data.
func (p *inferencePool) peerParticipation(ctx context.Context, caller string) (domain.InferenceReply, error) {
	p.mu.RLock()
	r := p.roster
	p.mu.RUnlock()
	if !slices.Contains(r.IDs(), caller) && !slices.ContainsFunc(r.Inactive, func(peer domain.InferencePeer) bool {
		return peer.ID == caller
	}) {
		return domain.InferenceReply{}, httpapi.ErrDenied
	}
	changes, err := p.db.DeviceParticipation(ctx, r.Cluster)
	if err != nil {
		return domain.InferenceReply{}, err
	}
	raw, err := json.Marshal(changes)
	return domain.InferenceReply{Participation: raw, State: r.Revision()}, err
}

// A disconnected executor cannot start independent work using a stale multi-worker roster.
func (p *inferencePool) confirmParticipation(ctx context.Context, r domain.InferenceRoster) bool {
	if len(r.Peers) <= 1 {
		return len(r.Peers) == 1 && r.Peers[0].ID == p.self
	}
	others := r
	others.Peers = slices.DeleteFunc(slices.Clone(r.Peers), func(peer domain.InferencePeer) bool {
		return peer.ID == p.self
	})
	replies := p.fanout(ctx, others, domain.InferenceCommand{Operation: "participation-state"})
	matches := 1
	for _, reply := range replies {
		if reply.State == r.Revision() {
			matches++
			continue
		}
		var changes []identity.Proposal
		err := json.Unmarshal(reply.Participation, &changes)
		if err != nil {
			return false
		}
		for _, entry := range changes {
			if entry.Edit.Cluster != r.Cluster {
				return false
			}
			err = p.db.SaveParticipation(ctx, entry, true)
			if err != nil {
				return false
			}
		}
		_ = p.RefreshParticipation(ctx)
		return false
	}
	return matches > len(r.Peers)/2
}

// Only the fingerprint named by the administrator's current rejoin may read the ledger.
func (p *inferencePool) rejoinLedger(ctx context.Context, caller string, q domain.InferenceCommand) (domain.InferenceReply, error) {
	p.mu.RLock()
	cluster := p.roster.Cluster
	p.mu.RUnlock()
	entries, err := p.db.DeviceParticipation(ctx, cluster)
	if err != nil {
		return domain.InferenceReply{}, err
	}
	for _, entry := range entries {
		if entry.Edit.Target == caller && entry.Edit.ID == q.ID && entry.Edit.Value == "joining" {
			return p.ledgerPage(ctx, q)
		}
	}
	return domain.InferenceReply{}, httpapi.ErrDenied
}

func (p *inferencePool) PrepareRejoin(ctx context.Context, play identity.Proposal) error {
	if play.Edit.Target != p.self {
		return nil
	}
	if !play.Valid() {
		return httpapi.ErrDenied
	}
	entries, err := p.db.DeviceParticipation(ctx, play.Edit.Cluster)
	if err != nil {
		return err
	}
	for _, join := range entries {
		if join.Edit.Target != p.self {
			continue
		}
		if join.Edit.ID == play.Edit.ID && join.Edit.Value == "active" {
			return nil
		}
		if join.Edit.Value != "joining" || join.Edit.ID != play.Edit.Service || join.Edit.Base+1 != play.Edit.Base {
			return httpapi.ErrDenied
		}
		var peers []domain.InferencePeer
		err = json.Unmarshal([]byte(join.Edit.Service), &peers)
		if err != nil {
			return err
		}
		peers, err = p.resumeSources(ctx, play.Edit.Cluster, peers, entries)
		if err != nil {
			return err
		}
		for _, peer := range peers {
			if peer.ID == p.self {
				continue
			}
			client, e := p.pinnedClient(peer)
			if e != nil {
				return e
			}
			q := domain.InferenceCommand{Operation: "rejoin-ledger", ID: join.Edit.ID}
			for {
				record, e := maintenanceRecord(ctx, client, q)
				if e != nil {
					return e
				}
				if record == nil {
					break
				}
				if record.Job.Packet.Job <= q.Global.Cursor {
					return httpapi.ErrDenied
				}
				err = p.db.RestoreInferenceRecord(ctx, *record)
				if err != nil {
					return err
				}
				q.Global.Cursor = record.Job.Packet.Job
			}
		}
		p.mu.RLock()
		roster := p.roster
		p.mu.RUnlock()
		for _, peer := range peers {
			roster.Peers = slices.DeleteFunc(slices.Clone(roster.Peers), func(old domain.InferencePeer) bool {
				return old.ID == peer.ID
			})
			roster.Peers = append(roster.Peers, peer)
		}
		if len(roster.Peers) > 0 {
			err = p.install(ctx, roster)
			if err != nil {
				return err
			}
		}
		return p.db.RejoinReady(ctx, p.self, join.Edit.ID)
	}
	return httpapi.ErrDenied
}

// A returning worker learns its signed fence through the existing pinned connections.
// Once fenced it waits for explicit administrative control traffic.
func (p *inferencePool) watchParticipation(ctx context.Context) {
	timer := time.NewTicker(20 * time.Second)
	defer timer.Stop()
	for ctx.Err() == nil {
		p.mu.RLock()
		r := p.roster
		p.mu.RUnlock()
		paused, err := p.db.IsPaused(ctx, r.Cluster, p.self)
		if err == nil && !paused && len(r.Peers) > 1 {
			_ = p.confirmParticipation(ctx, r)
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}

// A carried-over sealed attempt can start only with the original voters' durable receipts.
func (p *inferencePool) resumeOwned(ctx context.Context, active domain.InferenceRoster, row domain.InferenceRecord, model domain.ModelRef, provider domain.ChatProvider) bool {
	if !p.checkOwnerHistory(ctx, row.Claim) {
		return false
	}
	old, err := p.db.RosterAt(ctx, row.Claim.Revision)
	if err != nil {
		return false
	}
	voters := claimVoters(old, row.Job.Owner, p.self)
	// The claim fixes voter identities. Roster history keeps the first
	// address seen in a revision, which can predate a listener restart.
	current := make(map[string]domain.InferencePeer, len(active.Peers))
	for _, peer := range active.Peers {
		current[peer.ID] = peer
	}
	for i, voter := range voters.Peers {
		peer, ok := current[voter.ID]
		if !ok {
			return false
		}
		voters.Peers[i] = peer
	}
	replies := p.fanout(ctx, voters, domain.InferenceCommand{Operation: "sealed-receipt", Claim: row.Claim})
	if len(replies) != len(voters.Peers) {
		return false
	}
	for _, reply := range replies {
		if reply.State != "owned" {
			return false
		}
	}
	return p.runOwned(ctx, active, row, row.Claim, model, provider)
}

// A mandatory voter whose durable row is queued fences every claim in the old client roster.
// A removed worker owner may have dispatched independently and must retain its job.
func (p *inferencePool) canRepropose(ctx context.Context, active domain.InferenceRoster, j domain.InferenceJob) bool {
	if active.Generation == "" || active.Revision() == j.Revision || slices.Contains(active.IDs(), j.Owner) {
		return true
	}
	old, err := p.db.RosterAt(ctx, j.Revision)
	return err == nil && !slices.Contains(old.IDs(), j.Owner) && slices.Contains(old.IDs(), p.self)
}

// A resume may predate a signed pause. Only a verified administrative decision
// removes a required source, including when the returning GUI has an older directory.
func (p *inferencePool) resumeSources(ctx context.Context, cluster string, peers []domain.InferencePeer, changes []identity.Proposal) ([]domain.InferencePeer, error) {
	filter := func(entries []identity.Proposal) {
		for _, entry := range entries {
			if entry.Edit.Value != "active" {
				peers = slices.DeleteFunc(peers, func(peer domain.InferencePeer) bool {
					return peer.ID == entry.Edit.Target
				})
			}
		}
	}
	filter(changes)
	probe, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var group errgroup.Group
	for _, peer := range peers {
		if peer.ID == p.self {
			continue
		}
		group.Go(func() error {
			client, err := p.pinnedClient(peer)
			if err != nil {
				return nil
			}
			reply, err := client.Call(probe, domain.InferenceCommand{Operation: "participation-state"})
			if err != nil {
				return nil
			}
			var entries []identity.Proposal
			err = json.Unmarshal(reply.Participation, &entries)
			if err != nil {
				return err
			}
			for _, e := range entries {
				if e.Edit.Cluster == cluster && e.Edit.Value == "paused" {
					err = p.db.SaveParticipation(ctx, e, true)
					if err != nil {
						return err
					}
				}
			}
			return nil
		})
	}
	err := group.Wait()
	if err != nil {
		return nil, err
	}
	latest, err := p.db.DeviceParticipation(ctx, cluster)
	if err != nil {
		return nil, err
	}
	filter(latest)
	return peers, nil
}
