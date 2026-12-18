// Publish committed placement changes to all attached clients.
// Register before reading so a commit cannot fall between snapshot and wait.
package app

import (
	"context"
	"sync"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type windowEvents struct {
	mu      sync.Mutex
	changed chan struct{}
}

func (e *windowEvents) subscribe() <-chan struct{} {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.changed == nil {
		e.changed = make(chan struct{})
	}
	return e.changed
}

func (e *windowEvents) notify() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.changed != nil {
		close(e.changed)
		e.changed = nil
	}
}

func (n *Runtime) ReadWindow(ctx context.Context) (domain.WindowSnapshot, error) {
	return n.database.ReadWindow(ctx)
}

func (n *Runtime) ChangeWindow(ctx context.Context, edit domain.WindowEdit) (domain.WindowSnapshot, error) {
	value, err := n.database.ChangeWindow(ctx, edit)
	if err == nil {
		n.windowEvents.notify()
	}
	return value, err
}

func (n *Runtime) WatchWindow(ctx context.Context, after uint64) (domain.WindowSnapshot, error) {
	for {
		signal := n.windowEvents.subscribe()
		snapshot, err := n.ReadWindow(ctx)
		if err != nil || snapshot.Revision != after {
			return snapshot, err
		}
		select {
		case <-ctx.Done():
			return domain.WindowSnapshot{}, ctx.Err()
		case <-signal:
		}
	}
}
