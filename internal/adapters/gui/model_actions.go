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
	worker, tag string
}

type modelAction struct {
	previous domain.ModelSetup
	done     chan error
	until    time.Time
	notice   string
}

func (g *Game) activateModel(d domain.ClusterDevice, tag, kind string, opt domain.ClusterOption) {
	if opt.Label == "Download" {
		g.clusterSelect(opt)
		return
	}
	key := modelActionKey{d.Fingerprint, tag}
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
		if fresh.Run == nil || fresh.Label != opt.Label || fresh.Confirm != opt.Confirm || current.Inference.Setups[tag].ID != d.Inference.Setups[tag].ID {
			g.layoutDirty = true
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
		for _, d := range g.serviceProjection.Devices {
			if d.Fingerprint != key.worker || d.Inference == nil {
				continue
			}
			now := d.Inference.Setups[key.tag]
			if now.ID != op.previous.ID || now.Phase != op.previous.Phase {
				delete(g.cluster.orders, key)
				g.layoutDirty = true
			}
		}
	}
}

func (g *Game) modelActionState(d domain.ClusterDevice, tag, action string) (string, bool) {
	op := g.cluster.orders[modelActionKey{d.Fingerprint, tag}]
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
