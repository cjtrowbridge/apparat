// Preserve transfer attempts across restart and publish only monotonic snapshots.
// Worker replicas are informational. Only a destination can mutate its own job.
package app

import (
	"context"
	"maps"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/modelstore"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (p *inferencePool) restoreSetups(ctx context.Context, results map[string]domain.ModelSetup) error {
	p.setup.results = results
	changed := false
	for tag, v := range results {
		if v.Active() {
			v.Phase = "Interrupted"
			v.Revision = max(v.Revision+1, time.Now().UnixMilli())
			results[tag] = v
			changed = true
		}
	}
	if changed {
		return p.db.SaveModelSetups(ctx, results)
	}
	return nil
}

// Caller holds the setup lock. Progress is coalesced before persistence.
func (p *inferencePool) saveProgress(ctx context.Context, name string, v *domain.ModelSetup) error {
	s := &p.setup
	v.Revision = max(s.results[name].Revision+1, time.Now().UnixMilli())
	prev := s.results[name]
	s.results[name] = *v
	err := p.db.SaveModelSetups(ctx, s.results)
	if err != nil {
		s.results[name] = prev
		return err
	}
	p.observer.pulse()
	return nil
}

func initialSetup(q domain.InferenceCommand) domain.ModelSetup {
	setup := domain.ModelSetup{ID: q.ID, Phase: "Queued", Source: q.Source}
	if q.Source != "" {
		pack := modelstore.Lookup(modelstore.Key(q.Model.Name, q.Variant))
		setup.Manifest = pack.Digest
		setup.Total = pack.Size()
	}
	return setup
}

func (n workerReads) observeWorkerStatus(ctx context.Context, user, worker string, reply domain.InferenceReply) {
	if reply.Protocol != 2 {
		n.rememberStatus(ctx, user, worker, domain.InferenceStatus{Incompatible: true})
		return
	}
	n.rememberStatus(ctx, user, worker, reply.Status)
}

func (n workerReads) rememberStatus(ctx context.Context, user, worker string, status domain.InferenceStatus) {
	if ctx.Err() != nil || user == "" || n.Personal == nil || n.Personal.Fingerprint() != user {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.database == nil || !n.canObserve(user+"/"+worker) {
		return
	}
	key := user + "/" + worker
	prior, _ := n.peerInference.Load(key)
	old, _ := prior.(domain.InferenceStatus)
	status.Setups = maps.Clone(status.Setups)
	refresh := false
	for tag, v := range status.Setups {
		last := old.Setups[tag]
		if last.Revision == 0 {
			// A cold console may receive an older watch response before
			// the first current inventory read. SQLite holds the last
			// authenticated revision for this user, destination and tag.
			last = n.database.TransferReplica(ctx, user, worker, tag)
		}
		if last.Revision > 0 && last.Revision >= v.Revision {
			status.Setups[tag] = last
			continue
		}
		if v.Revision > last.Revision {
			_ = n.database.SaveTransferReplica(ctx, user, worker, tag, v)
			refresh = refresh || !v.Active()
		}
	}
	n.peerInference.Store(key, status)
	if refresh {
		select {
		case n.inventoryHint <- struct{}{}:
		default:
		}
	}
}

// Replay last-known transfer progress and interruptions only for a still-authorized directory row.
// Never infer presence, permission or a successful installation from this cache.
func (n *Runtime) restoreTransferDisplay(ctx context.Context, user string, row *domain.ClusterDevice) {
	for _, entry := range domain.ModelCatalog() {
		state := n.database.TransferReplica(ctx, user, row.Fingerprint, entry.Tag)
		if !state.LastSeenTransfer() {
			continue
		}
		if row.Inference != nil && row.Inference.Setups[entry.Tag].Revision >= state.Revision {
			continue
		}
		if row.Inference == nil {
			row.Inference = &domain.InferenceStatus{OfflineSince: time.Now().UnixMilli()}
		}
		row.Inference.Setups = maps.Clone(row.Inference.Setups)
		if row.Inference.Setups == nil {
			row.Inference.Setups = map[string]domain.ModelSetup{}
		}
		row.Inference.Setups[entry.Tag] = state
	}
}
