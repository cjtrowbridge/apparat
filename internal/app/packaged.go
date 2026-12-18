// Own one in-process node for the lifetime of a mobile application process.
// Activities can reattach to it but cannot change its installation or start
// a parallel owner. An unsuccessful initialization leaves the owner retryable.
package app

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	"github.com/cjtrowbridge/apparat/internal/config"
)

type PackagedOwner struct {
	mu     sync.Mutex
	node   *Runtime
	cancel context.CancelFunc
}

func (owner *PackagedOwner) Attach(cfg config.Config, prepare func(*Runtime)) (*Runtime, error) {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	if cfg.Mode != config.ModeGUI || !filepath.IsAbs(cfg.RootDir) || filepath.Clean(cfg.RootDir) != cfg.RootDir || cfg.DesktopService || cfg.Backup != "" || cfg.Restore != "" || cfg.Doctor || cfg.Inspect {
		return nil, errors.New("invalid packaged node configuration")
	}
	if owner.node != nil {
		if owner.node.config.RootDir != cfg.RootDir || !owner.node.Health().Ready {
			return nil, errors.New("packaged owner unavailable for this installation")
		}
		return owner.node, nil
	}
	node, err := NewRuntimeWithConfig(cfg)
	if err != nil {
		return nil, err
	}
	if prepare != nil {
		prepare(node)
	}
	ctx, cancel := context.WithCancel(context.Background())
	err = node.Initialize(ctx)
	if err != nil {
		cancel()
		_ = node.Close()
		return nil, err
	}
	owner.node = node
	owner.cancel = cancel
	return node, nil
}

// Shutdown belongs to the application process, never an Activity pause.
func (owner *PackagedOwner) Shutdown() error {
	owner.mu.Lock()
	defer owner.mu.Unlock()
	if owner.node == nil {
		return nil
	}
	owner.cancel()
	err := owner.node.Close()
	owner.node = nil
	owner.cancel = nil
	return err
}
