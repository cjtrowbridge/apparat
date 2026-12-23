// Follows model invalidations on currently accessible workers and repairs dropped watches.
// Reconnect always begins with a fresh REST read and rechecks the user's current membership.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"sync"
	"time"
)

func (n *Runtime) watchModelWorkers(ctx context.Context) {
	// Inventory and progress change frequently. Only changes to the
	// authenticated destination or its path should replace a live watch.
	type endpoint struct {
		user, cluster, pin, host, address, alternate string
		preferAlternate                              bool
	}
	active := map[endpoint]context.CancelFunc{}
	var group sync.WaitGroup
	defer group.Wait()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		rows, _ := n.KnownWorkers(ctx)
		wanted := map[endpoint]domain.ClusterDevice{}
		user := n.Personal.Fingerprint()
		for _, row := range rows {
			key := endpoint{user, row.Cluster, row.Fingerprint, row.Host, row.Address, row.Alternate, row.Path == "alternate"}
			wanted[key] = row
		}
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
			group.Go(func() {
				for watch.Err() == nil {
					c, e := n.openSavedWorker(watch, row)
					if e == nil {
						_ = c.WatchInference(watch, func() {
							reads := n.beginWorkerReads()
							v, err := c.Inference(watch, domain.InferenceCommand{Operation: "status"})
							if err == nil && c.Access.User == n.Personal.Fingerprint() {
								reads.observeWorkerStatus(watch, c.Access.User, row.Fingerprint, v)
								n.mu.Lock()
								if n.serviceManager != nil {
									n.serviceManager.notify()
								}
								n.mu.Unlock()
							}
						})
					}
					select {
					case <-watch.Done():
						return
					case <-time.After(10 * time.Second):
					}
				}
			})
			group.Add(1)
			go func(w domain.ClusterDevice) {
				defer group.Done()
				for watch.Err() == nil {
					c, err := n.openSavedWorker(watch, w)
					if err == nil && c.Access.Admission == "approved" {
						_ = c.WatchModels(watch, func() {
							_, _ = n.syncGlobalModel(watch, c)
							n.mu.Lock()
							if n.serviceManager != nil {
								n.serviceManager.notify()
							}
							n.mu.Unlock()
						})
					}
					select {
					case <-watch.Done():
						return
					case <-time.After(10 * time.Second):
					}
				}
			}(row)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
