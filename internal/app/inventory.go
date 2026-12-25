// Refreshes authenticated per-user inventory independently of policy replication cadence.
// Manual configuration is applied on the selected owner and publishes its new observation.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/telemetry"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"golang.org/x/sync/errgroup"
	"strconv"
	"strings"
	"sync"
	"time"
)

func (n *Runtime) LocalInventory() domain.WorkerInventory {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.inventory == nil {
		return domain.WorkerInventory{}
	}
	return n.inventory.Snapshot()
}
func (n *Runtime) refreshInventoryPeers(ctx context.Context) {
	tick := time.NewTicker(40 * time.Second)
	defer tick.Stop()
	for {
		n.refreshInventoryCycle(ctx)
		select {
		case <-ctx.Done():
			return
		case <-n.inventoryHint:
		case <-tick.C:
		}
	}
}

func (n *Runtime) refreshInventoryCycle(ctx context.Context) {
	n.beginWorkerReads().readInventoryPeers(ctx)
}

func (n workerReads) readInventoryPeers(ctx context.Context) {
	workers, err := n.KnownWorkers(ctx)
	if err == nil {
		var group errgroup.Group
		var mu sync.Mutex
		views := map[string]domain.InferenceRoster{}
		clients := map[string]*httpapi.WorkerClient{}
		group.SetLimit(4)
		for _, w := range workers {
			group.Go(func() error {
				user := n.Personal.Fingerprint()
				key := user + "/" + w.Fingerprint
				device := identity.Fingerprint(n.Keys.Public())
				started := time.Now()
				call, cancel := context.WithTimeout(ctx, 25*time.Second)
				defer cancel()
				client, err := n.workspaceClient(call, "worker-"+w.Fingerprint)
				if err == nil {
					v, readErr := client.Inventory(call)
					if errors.Is(readErr, domain.ErrWorkerSessionExpired) && call.Err() == nil {
						client, v, readErr = n.renewInventory(call, client)
					}
					if ctx.Err() != nil && !errors.Is(readErr, httpapi.ErrDenied) {
						return nil
					}
					err = readErr

					if readErr == nil {
						if v.Observed == 0 && w.Inventory != nil {
							v = *w.Inventory
							v.Retrying = false
						}
						if client.Access.User != user || !n.rememberInventory(call, user, w.Fingerprint, v) {
							return nil
						}
						n.notifyInventory()
						n.requestTitleModel(call, client, v)
						n.refreshCapacity(call, client, w, v)
						reply, statusErr := client.Inference(call, domain.InferenceCommand{Operation: "status", Roster: membershipFor(w.Cluster, workers)})
						if statusErr == nil {
							n.observeWorkerStatus(call, user, w.Fingerprint, reply)
							if reply.Protocol == 2 {
								mu.Lock()
								views[w.Fingerprint] = reply.Roster
								clients[w.Fingerprint] = client
								mu.Unlock()
							}
						} else {
							if ctx.Err() != nil && !errors.Is(statusErr, httpapi.ErrDenied) {
								return nil
							}
							if errors.Is(statusErr, httpapi.ErrDenied) {
								err = statusErr
							}
							n.inferenceOffline(key)
						}
					} else {
						n.inferenceOffline(key)
					}
				} else {
					if ctx.Err() != nil && !errors.Is(err, httpapi.ErrDenied) {
						return nil
					}
					n.inferenceOffline(key)
				}
				if err != nil {
					n.invalidateWorkerClient(client)
					var changed *httpapi.ChangedWorker
					if domain.ContactInterrupted(err) {
						prior := domain.WorkerInventory{}
						if w.Inventory != nil {
							prior = *w.Inventory
						}
						prior.Retrying = true
						n.mu.Lock()
						if n.canObserve(key) {
							n.peerInventory.Store(key, prior)
						}
						n.mu.Unlock()
					} else {
						n.mu.Lock()
						if n.canObserve(key) {
							n.peerInventory.Delete(key)
							if errors.As(err, &changed) && n.database != nil {
								_ = n.database.RememberInventory(ctx, user, w.Fingerprint, nil)
							}
						}
						n.mu.Unlock()
					}
					if errors.Is(err, httpapi.ErrDenied) && !errors.Is(err, domain.ErrWorkerSessionExpired) {
						_ = n.syncFailure(ctx, w.Fingerprint, persistence.Access{User: user, Cluster: w.Cluster, Device: device}, err)
					} else {
						n.notifyInventory()
					}
				}
				n.observations.Observe(telemetry.Event{Operation: "worker-inventory", Peer: w.Fingerprint, Failed: err != nil, Elapsed: time.Since(started).Microseconds()})
				return nil
			})
		}
		_ = group.Wait()
		n.convergeMemberships(ctx, views, clients, workers)
		n.mu.Lock()
		if n.serviceManager != nil && len(workers) > 0 {
			n.serviceManager.notify()
		}
		n.mu.Unlock()
	}
}
func (n *Runtime) inventoryPage(ctx context.Context, r domain.ClusterRoute) (domain.ClusterPage, error) {
	var v domain.WorkerInventory
	var client *httpapi.WorkerClient
	reads := n.beginWorkerReads()
	if r.Worker == "local" {
		v = n.LocalInventory()
	} else {
		var err error
		client, err = n.workspaceClient(ctx, "worker-"+r.Worker)
		if err != nil {
			return domain.ClusterPage{}, err
		}
		if !client.Access.Admin {
			return domain.ClusterPage{}, errors.New("worker administrator access required")
		}
		v, err = client.Inventory(ctx)
		if err != nil {
			n.invalidateWorkerClient(client)
			return domain.ClusterPage{}, err
		}
		if !reads.rememberInventory(ctx, client.Access.User, r.Worker, v) {
			return domain.ClusterPage{}, domain.ErrWorkerSessionExpired
		}
	}
	port := v.Port
	if port == 0 {
		port = inventory.DefaultPort
	}
	p := domain.ClusterPage{Title: "Configure Ollama", Detail: "Try the Ollama port on this device. A successful metadata check publishes its model inventory."}
	p.Options = []domain.ClusterOption{{Label: "Test and save port", Input: "Loopback port", Run: func(ctx context.Context, input string) error {
		value, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || value < 1 || value > 65535 {
			return errors.New("enter a TCP port from 1 through 65535")
		}
		if client == nil {
			_, err = n.inventory.Refresh(ctx, value)
		} else {
			var result domain.WorkerInventory
			active, openErr := n.workspaceClient(ctx, "worker-"+r.Worker)
			if openErr != nil {
				return openErr
			}
			if active.Access.User != client.Access.User || !active.Access.Admin || !reads.currentWorkerClient(active) {
				return errors.New("worker administrator access required")
			}
			result, err = active.TryOllama(ctx, value)
			if result.Observed > 0 {
				reads.rememberInventory(ctx, client.Access.User, r.Worker, result)
			}
		}
		n.mu.Lock()
		if n.serviceManager != nil {
			n.serviceManager.notify()
		}
		n.mu.Unlock()
		return err
	}}}
	p.InitialValue = strconv.Itoa(port)
	return p, nil
}

func (n *Runtime) notifyInventory() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.serviceManager != nil {
		n.serviceManager.notify()
	}
}

func (n workerReads) refreshCapacity(ctx context.Context, c *httpapi.WorkerClient, w domain.ClusterDevice, v domain.WorkerInventory) {
	reports, err := c.MemberHardware(ctx, n.LocalInventory().Capacity())
	if err != nil && !errors.Is(err, httpapi.ErrDenied) {
		reports = w.Hardware
	}
	if reports == nil {
		reports = map[string]domain.HardwareCapacity{}
	}
	capacity := v.Capacity()
	if capacity.Threads == 0 {
		capacity = w.Hardware[w.Fingerprint]
	}
	reports[w.Fingerprint] = capacity
	n.mu.Lock()
	if n.database != nil && n.canObserve(c.Access.User+"/"+w.Fingerprint) {
		err = n.database.SaveHardware(ctx, w.Fingerprint, c.Access, reports)
	}
	n.mu.Unlock()
	if err == nil {
		n.notifyInventory()
	}
}

func (n workerReads) rememberInventory(ctx context.Context, user, worker string, v domain.WorkerInventory) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	key := user + "/" + worker
	if ctx.Err() != nil || !n.canObserve(key) {
		return false
	}
	v.LastContact = time.Now().Unix()
	n.peerInventory.Store(key, v)
	if n.database != nil {
		_ = n.database.RememberInventory(ctx, user, worker, &v)
	}
	return true
}

// Only repeat the read that received a session-expired response. A worker
// restart discards bearer credentials before the cached client expires.
func (n workerReads) renewInventory(ctx context.Context, old *httpapi.WorkerClient) (*httpapi.WorkerClient, domain.WorkerInventory, error) {
	n.invalidateWorkerClient(old)
	var empty domain.WorkerInventory
	if !n.currentWorkerClient(old) || n.Personal.Fingerprint() != old.Access.User {
		return nil, empty, domain.ErrWorkerSessionExpired
	}
	c, err := n.workspaceClient(ctx, "worker-"+old.Worker)
	if err != nil {
		return nil, empty, err
	}
	if c.Worker != old.Worker || c.Access.User != old.Access.User || c.Access.Device != old.Access.Device || c.Access.Cluster != old.Access.Cluster || !n.currentWorkerClient(c) {
		return nil, empty, domain.ErrWorkerSessionExpired
	}
	v, err := c.Inventory(ctx)
	return c, v, err
}
