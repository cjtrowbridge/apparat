// Exercise mobile application ownership using ordinary disposable node roots.
// Test duplicate Activity attachment, a failed launch and a clean process exit.
package app

import (
	"sync"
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
