// Start runtime work only for the selected service profile.
// Managed workers use the daemon transit supervisor and package coordinator.
package app

import (
	"context"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
)

func (node *Runtime) startBackground(ctx context.Context) context.Context {
	workCtx, cancel := context.WithCancel(ctx)
	node.cancel = cancel
	if !node.config.Maintenance() {
		node.startChatWork(workCtx)
	}
	if node.inference != nil {
		node.discoveryWorkers.Go(func() {
			node.inference.runTitleDownloads(workCtx)
		})
		node.inference.startWorkers(workCtx, &node.discoveryWorkers)
	}
	if node.config.DesktopService || node.config.ManagedWorker {
		node.discoveryWorkers.Go(func() {
			node.monitorDiagnostics(workCtx)
		})
	}
	if node.config.ManagedWorker {
		node.discoveryWorkers.Go(func() {
			node.superviseTransit(workCtx, func(state string) {
				node.desktopState.Store(state)
			})
		})
	}
	if node.config.DesktopService {
		node.discoveryWorkers.Go(func() {
			node.runDesktopRelay(workCtx)
		})
	} else if !node.config.Maintenance() {
		node.discoveryWorkers.Go(func() {
			node.inventory.Run(workCtx)
		})
	}
	if runtime.GOOS == "linux" && !node.config.DesktopService && !node.config.OutboundOnly && !node.config.Maintenance() {
		if !node.config.ManagedWorker {
			node.discoveryWorkers.Go(func() {
				node.serveMesh(workCtx)
			})
		}
		args := []string{"supervise", node.config.DatabasePath}
		if node.config.ManagedWorker {
			args = append(args, "managed")
		} else if node.config.WorkerService {
			args = append(args, "headless")
		}
		cmd := discovery.Command(workCtx, args...)
		host, _ := node.Keys.Hostname()
		cmd.Env = append(cmd.Environ(), "APPARAT_DISCOVERY_NAME="+host, "APPARAT_NAME_FILE="+filepath.Join(node.config.IdentityDir, "hostname"))
		cmd.Stdout = node.WorkerEvents
		cmd.WaitDelay = 3 * time.Second
		node.discoveryWorkers.Add(1)
		go func() {
			defer node.discoveryWorkers.Done()
			_ = cmd.Run()
		}()
	}
	if node.Personal != nil && !node.config.Maintenance() {
		node.discoveryWorkers.Go(func() {
			node.display.observe(workCtx, node.observePeers)
		})
	}
	return workCtx
}

func (node *Runtime) observePeers(ctx context.Context) {
	var observers sync.WaitGroup
	observers.Go(func() {
		node.reconcile(ctx, node.database)
	})
	observers.Go(func() {
		node.refreshInventoryPeers(ctx)
	})
	observers.Go(func() {
		node.watchModelWorkers(ctx)
	})
	observers.Wait()
}
