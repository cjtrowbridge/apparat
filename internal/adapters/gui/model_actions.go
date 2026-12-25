//go:build gui

// Keep model requests in the selected cell until a worker snapshot takes over.
// Only an explicitly selected registry download opens a cost confirmation.
package gui

import (
	"context"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type modelActionKey struct {
	cluster, worker, tag string
}

type modelAction struct {
	previous domain.ModelSetup
	done     chan error
	until    time.Time
	notice   string
}

func (g *Game) activateModel(d domain.ClusterDevice, tag, kind string, opt domain.ClusterOption) {
	key := modelActionKey{d.Cluster, d.Fingerprint, tag}
	if g.cluster.orders == nil {
		g.cluster.orders = map[modelActionKey]*modelAction{}
	}
	old := g.cluster.orders[key]
	if old != nil && old.notice == "" {
		return
	}
	for _, current := range g.serviceProjection.Devices {
		if current.Fingerprint != d.Fingerprint || current.Cluster != d.Cluster {
			continue
		}
		_, fresh := g.matrixChoice(current, tag, kind)
		if fresh.Run == nil || fresh.Label != opt.Label || fresh.Confirm != opt.Confirm || fresh.ModelRevision != opt.ModelRevision {
			g.layoutDirty = true
			return
		}
		if fresh.Label == "Download" {
			g.clusterSelect(fresh)
			return
		}
		op := &modelAction{previous: current.Inference.Setups[tag], done: make(chan error, 1)}
		g.cluster.orders[key] = op
		g.layoutDirty = true
		parent := g.runContext
		if parent == nil {
			parent = context.Background()
		}
		go func() {
			ctx, cancel := context.WithTimeout(parent, 30*time.Second)
			defer cancel()
			op.done <- fresh.Run(ctx, "")
		}()
		return
	}
}

func (g *Game) pollModelActions() {
	for key, op := range g.cluster.orders {
		select {
		case err := <-op.done:
			op.done = nil
			op.until = time.Now().Add(15 * time.Second)
			if err != nil {
				op.notice = domain.ModelErrorLabel(err)
			}
			g.layoutDirty = true
		default:
		}
		if op.done == nil && op.notice == "" && time.Now().After(op.until) {
			op.notice = "No update · refresh before retry"
			g.layoutDirty = true
		}
		if !g.modelActionCurrent(key, op.previous) {
			delete(g.cluster.orders, key)
			g.layoutDirty = true
		}
	}
}

// Keep the local request through a temporary outage, but drop it when
// its owner disappears, authority changes or a new attempt takes over.
func (g *Game) modelActionCurrent(key modelActionKey, previous domain.ModelSetup) bool {
	for _, d := range g.serviceProjection.Devices {
		if d.Fingerprint != key.worker || d.Cluster != key.cluster || !d.Admin || !providerVisible(d) {
			continue
		}
		if d.Inference == nil {
			return true
		}
		now := d.Inference.Setups[key.tag]
		return now.ID == previous.ID && now.Phase == previous.Phase
	}
	return false
}

func (g *Game) modelActionState(d domain.ClusterDevice, tag, action string) (string, bool) {
	op := g.cluster.orders[modelActionKey{d.Cluster, d.Fingerprint, tag}]
	if op == nil {
		return "", false
	}
	if op.notice != "" {
		return op.notice, false
	}
	if action == "Cancel setup" {
		return "Cancelling…", true
	}
	return "Starting copy…", true
}

// Recheck a registry confirmation on the UI thread before starting the request.
func (g *Game) currentDownload(opt domain.ClusterOption) bool {
	for _, current := range g.serviceProjection.Devices {
		if current.Fingerprint == opt.Route.Worker {
			_, fresh := g.matrixChoice(current, opt.Route.Target, opt.Route.Pool)
			return fresh.Run != nil && fresh.Label == "Download" && fresh.ModelRevision == opt.ModelRevision && fresh.Confirm == opt.Confirm
		}
	}
	return false
}
