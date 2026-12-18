// Freeze terminal admission only when no live shell would be interrupted.
// A cancelled update reopens admission without changing session history.
package terminal

func (h *Host) PauseForUpdate() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closing {
		return false
	}
	for _, s := range h.sessions {
		s.mu.Lock()
		live := !s.ended
		s.mu.Unlock()
		if live {
			return false
		}
	}
	h.closing = true
	return true
}

func (h *Host) CancelUpdate() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closing = false
}
