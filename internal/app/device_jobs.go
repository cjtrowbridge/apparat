// Pull one bounded hash at a time from enrolled owners on the active roster.
// Lost replies reuse the poll or signed result. Abandoned leases expire at the owner.
package app

import (
	"context"
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (p *inferencePool) watchDirectJobs(ctx context.Context) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			p.pollDirectJobs(ctx)
		}
	}
}

func (p *inferencePool) pollDirectJobs(ctx context.Context) {
	r := p.votingRoster()
	if !slices.Contains(r.IDs(), p.self) {
		return
	}
	for _, owner := range r.Peers {
		if owner.ID == p.self {
			continue
		}
		pools, err := p.db.DirectPools(ctx, r.Cluster, p.self, owner.ID)
		if err != nil {
			return
		}
		for _, pool := range pools {
			if ctx.Err() != nil {
				return
			}
			p.pullDirectJob(ctx, r.Cluster, owner, pool)
		}
	}
}

func (p *inferencePool) pullDirectJob(parent context.Context, cluster string, owner domain.InferencePeer, pool string) {
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	c, err := httpapi.NewDeviceExecutor(owner, p.keys, p.peerRoute(owner))
	if err != nil {
		return
	}
	defer c.Close()
	id, err := domain.NewID(time.Now(), nil)
	if err != nil {
		return
	}
	l, err := c.Claim(ctx, pool, id)
	if err != nil && ctx.Err() == nil {
		l, err = c.Claim(ctx, pool, id)
	}
	if err != nil || l.Lease == "" || l.Job.Cluster != cluster {
		return
	}
	pools, err := p.db.DirectPools(ctx, cluster, p.self, owner.ID)
	if err != nil || !slices.Contains(pools, pool) || !slices.Contains(p.votingRoster().IDs(), owner.ID) {
		return
	}
	result, err := l.Execute(p.keys)
	if err != nil {
		return
	}
	err = c.Update(ctx, l, 0, &result)
	if err != nil && ctx.Err() == nil {
		_ = c.Update(ctx, l, 0, &result)
	}
}
