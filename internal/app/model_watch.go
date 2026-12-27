// Follows model invalidations on currently accessible workers and repairs dropped watches.
// Reconnect always begins with a fresh REST read and rechecks the user's current membership.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"sync"
	"time"
)

func (n *Runtime) watchModelWorkers(ctx context.Context) {
	// Inventory and progress change frequently. Only changes to the
	// reader, admission or path should replace a live watch.
	type endpoint struct {
		user, cluster, pin, host, address, alternate string
		preferAlternate                              bool
		admission                                    uint64
	}
	active := map[endpoint]context.CancelFunc{}
	var group sync.WaitGroup
	defer group.Wait()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		user := n.Personal.Fingerprint()
		rows, _ := n.KnownWorkers(ctx)
		wanted := map[endpoint]domain.ClusterDevice{}
		n.mu.Lock()
		for _, row := range rows {
			access := n.workerAccess[user+"/"+row.Fingerprint]
			if row.AccessDenied || access.denied {
				continue
			}
			key := endpoint{user, row.Cluster, row.Fingerprint, row.Host, row.Address, row.Alternate, row.Path == "alternate", access.changed}
			wanted[key] = row
		}
		n.mu.Unlock()
		for key, cancel := range active {
			_, ok := wanted[key]
			if !ok {
				cancel()
				delete(active, key)
			}
		}
		for key, row := range wanted {
			if active[key] != nil {
				continue
			}
			watch, cancel := context.WithCancel(ctx)
			active[key] = cancel
			for _, inference := range []bool{true, false} {
				group.Go(func() {
					for watch.Err() == nil {
						n.watchWorker(watch, row, key.user, inference)
						select {
						case <-watch.Done():
							return
						case <-time.After(10 * time.Second):
						}
					}
				})
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Keep denial and status replies tied to the reader that opened the
// subscription. A stale session cannot withdraw a newer admission.
func (n *Runtime) watchWorker(ctx context.Context, w domain.ClusterDevice, user string, inference bool) {
	reads := n.beginWorkerReads()
	if user == "" || user != n.Personal.Fingerprint() {
		return
	}
	a := persistence.Access{Cluster: w.Cluster, User: user, Device: identity.Fingerprint(n.Keys.Public())}
	c, err := n.openSavedWorker(ctx, w)
	if user != n.Personal.Fingerprint() {
		return
	}
	if err == nil && c.Access.Admission != "approved" {
		err = httpapi.ErrDenied
	}
	if err != nil {
		_ = reads.syncFailure(ctx, w.Fingerprint, a, err)
		return
	}
	if !inference {
		_ = c.WatchModels(ctx, func() {
			remote, readErr := c.ModelCommand(ctx, httpapi.ModelCommand{Action: "read"})
			if readErr != nil {
				_ = reads.syncFailure(ctx, w.Fingerprint, a, readErr)
				return
			}
			// A merge can reject the original administrator's proof
			// without withdrawing this reader's membership.
			_, _ = n.reconcileGlobalModel(ctx, c, remote)
			n.notifyInventory()
		})
		return
	}
	_ = c.WatchInference(ctx, func() {
		v, statusErr := c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
		if statusErr != nil {
			_ = reads.syncFailure(ctx, w.Fingerprint, a, statusErr)
			return
		}
		if c.Access.User == n.Personal.Fingerprint() {
			reads.observeWorkerStatus(ctx, user, w.Fingerprint, v)
			n.notifyInventory()
		}
	})
}
