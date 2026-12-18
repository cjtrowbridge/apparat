// Withdraw only idle nodes with peer acknowledgements before a managed switch.
// Keep the work fence on success until the next exclusive owner starts.
package app

import (
	"context"
	"time"
)

func (n *Runtime) PrepareManagedUpdate(ctx context.Context) bool {
	if !n.config.ManagedWorker && !n.config.DesktopService || !n.terminals.PauseForUpdate() {
		return false
	}
	accepted := false
	defer func() {
		if !accepted {
			n.terminals.CancelUpdate()
		}
	}()
	if n.inference != nil {
		s := &n.inference.setup
		s.mu.Lock()
		if s.pending != nil || s.paused {
			s.mu.Unlock()
			return false
		}
		s.paused = true
		s.mu.Unlock()
		defer func() {
			if !accepted {
				s.mu.Lock()
				s.paused = false
				s.mu.Unlock()
			}
		}()
	}
	err := n.database.FenceManagedUpdate(ctx)
	if err != nil {
		return false
	}
	if !n.PrepareInferenceUpdate(ctx) || ctx.Err() != nil {
		recoverCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = n.database.ResumeManagedUpdate(recoverCtx)
		n.CancelInferenceUpdate(recoverCtx)
		return false
	}
	accepted = true
	return true
}
