// Exercise mobile application ownership using ordinary disposable node roots.
// Test duplicate Activity attachment, a failed launch and a clean process exit.
package app

import (
	"context"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/platform"
)

func TestPackagedOwner(t *testing.T) {
	var owner PackagedOwner
	defer func() {
		_ = owner.Shutdown()
	}()
	root := t.TempDir()
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeGUI, Args: []string{"--runtime-dir", root, "--smoke-test"}})
	mustInference(t, err)
	lock, err := platform.Acquire(root, "prior", "fixture")
	mustInference(t, err)
	first, err := owner.Attach(cfg, nil)
	if err == nil || first != nil {
		t.Fatal("created owner during contention")
	}
	mustInference(t, lock.Close())
	var group sync.WaitGroup
	var nodes [8]*Runtime
	var failures [8]error
	starts := 0
	for i := range nodes {
		group.Go(func() {
			nodes[i], failures[i] = owner.Attach(cfg, func(*Runtime) {
				starts++
			})
		})
	}
	group.Wait()
	for i, node := range nodes {
		mustInference(t, failures[i])
		if node == nil || node != nodes[0] || starts != 1 || !node.Health().Ready {
			t.Fatal("activity recreation replaced the node")
		}
	}
	other := cfg
	other.RootDir = t.TempDir()
	_, err = owner.Attach(other, nil)
	if err == nil {
		t.Fatal("cross-profile attachment allowed")
	}
	mustInference(t, owner.Shutdown())
	mustInference(t, owner.Shutdown())
	second, err := owner.Attach(cfg, nil)
	mustInference(t, err)
	if !second.Health().Ready || second == nodes[0] {
		t.Fatal("process did not recover")
	}
}

func TestPackagedForeground(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	local := workerFixture(t, actor.person, actor.device, provider.port)
	remote := workerFixture(t, actor.person, actor.device, provider.port)
	n := Runtime{database: local.p.db, Personal: actor.person, Keys: actor.device}
	mustInference(t, n.database.SaveWorkerAccess(ctx, "fixture", remote.peer.Address, remote.peer.ID, remote.c.Access))
	n.SetDisplayActive(false)
	var running atomic.Int32
	events := make(chan bool, 16)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		n.display.observe(ctx, func(active context.Context) {
			if running.Add(1) != 1 {
				t.Error("overlapping foreground cycles")
			}
			events <- true
			n.observePeers(active)
			running.Add(-1)
			events <- false
		})
	}()
	defer func() {
		cancel()
		select {
		case <-stopped:
		case <-time.After(5 * time.Second):
			t.Error("foreground loop survived shutdown")
		}
	}()
	next := func(active bool) {
		t.Helper()
		select {
		case value := <-events:
			if value != active {
				t.Fatal("unexpected visibility transition")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("observers did not follow Activity")
		}
	}
	key := actor.person.Fingerprint() + "/" + remote.peer.ID
	wait := func(busy bool) {
		t.Helper()
		until := time.Now().Add(5 * time.Second)
		for time.Now().Before(until) {
			value, ok := n.peerInference.Load(key)
			if ok && value.(domain.InferenceStatus).Busy == busy {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("missing current peer status")
	}
	n.SetDisplayActive(true)
	next(true)
	wait(false)
	n.SetDisplayActive(true)
	n.SetDisplayActive(false)
	next(false)
	remote.p.observer.slot(true)
	wait(false)
	n.SetDisplayActive(true)
	next(true)
	wait(true)
	remote.p.observer.slot(false)
	wait(false)
	n.SetDisplayActive(false)
	n.SetDisplayActive(true)
	next(false)
	next(true)
	n.SetDisplayActive(false)
	next(false)
	if len(n.Keys.Public()) == 0 || n.Personal.Fingerprint() == "" {
		t.Fatal("pause locked installation or user")
	}
}

// Stall the first TLS handshake so the pause interrupts an actual dial.
// Losing foreground is neither worker denial nor evidence of a failed route.
func TestPackagedPausedInventory(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	local := workerFixture(t, actor.person, actor.device, provider.port)
	n := Runtime{database: local.p.db, Personal: actor.person, Keys: actor.device}
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	mustInference(t, err)
	defer func() {
		_ = listener.Close()
	}()
	mustInference(t, listener.SetDeadline(time.Now().Add(5*time.Second)))
	pin := local.peer.ID
	mustInference(t, n.database.SaveWorkerAccess(ctx, "fixture", listener.Addr().String(), pin, local.c.Access))
	key := actor.person.Fingerprint() + "/" + pin
	n.peerInventory.Store(key, domain.WorkerInventory{Observed: 17})
	n.peerInference.Store(key, domain.InferenceStatus{Busy: true})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		n.refreshInventoryCycle(ctx)
	}()
	conn, err := listener.Accept()
	mustInference(t, err)
	defer func() {
		_ = conn.Close()
	}()
	mustInference(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
	var b [1]byte
	_, err = conn.Read(b[:])
	mustInference(t, err)
	cancel()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("paused inventory kept waiting on network")
	}
	inv, ok := n.peerInventory.Load(key)
	if !ok || inv.(domain.WorkerInventory).Observed != 17 || inv.(domain.WorkerInventory).Retrying {
		t.Fatal("pause changed inventory")
	}
	status, ok := n.peerInference.Load(key)
	if !ok || !status.(domain.InferenceStatus).Busy {
		t.Fatal("pause changed inference status")
	}
}
