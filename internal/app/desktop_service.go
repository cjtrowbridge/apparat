// Supervise an explicit Linux non-worker service without unlocking a person.
// Retry OS key availability without creating credentials or opening dialogs.
package app

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/keydialog"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func deviceCredential(ctx context.Context, reference string) string {
	payload, _ := json.Marshal(map[string]string{"Op": "load-unlocked", "Value": reference})
	reply := keydialog.Run(ctx, string(payload))
	var secret string
	err := json.Unmarshal([]byte(reply), &secret)
	if err != nil {
		return ""
	}
	return secret
}

func unlockForTransit(ctx context.Context, keys *identity.Session, lookup func(context.Context, string) string) string {
	switch keys.State() {
	case "unlocked":
		return "device_ready"
	case "plain":
		err := keys.Unlock("")
		if err == nil {
			return "device_ready"
		}
	case "system":
		secret := lookup(ctx, keys.Reference())
		if secret == "" || ctx.Err() != nil {
			return "waiting_for_os_key"
		}
		err := keys.Unlock(secret)
		if err == nil {
			return "device_ready"
		}
	case "missing":
		return "setup_required"
	case "password":
		return "user_unlock_required"
	}
	return "identity_recovery"
}

func (node *Runtime) runDesktopRelay(ctx context.Context) {
	last := ""
	note := func(state string) {
		if last != state {
			node.desktopState.Store(state)
			_ = node.RecordLastRun("info", "desktop_service", state, "desktop service state", nil)
			last = state
		}
	}
	defer node.Keys.Lock()
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 4*time.Second)
		state := unlockForTransit(attempt, node.Keys, deviceCredential)
		cancel()
		if ctx.Err() != nil {
			return
		}
		note(state)
		if state == "device_ready" {
			node.serveDesktop(ctx, note)
		}
		select {
		case <-ctx.Done():
			return
		case <-node.desktopReady:
		case <-time.After(10 * time.Second):
		}
	}
}

func (node *Runtime) serveDesktop(ctx context.Context, note func(string)) {
	if node.Personal == nil {
		note("setup_required")
		return
	}
	user, err := node.Personal.StoredFingerprint()
	if (err != nil || user == "") && len(node.relayDirectory(ctx, "").workers) == 0 {
		note("setup_required")
		return
	}
	node.superviseTransit(ctx, note)
}

func (node *Runtime) DesktopStatus() domain.DesktopStatus {
	transit, _ := node.desktopState.Load().(string)
	if transit == "" {
		transit = "initializing"
	}
	role := "relay"
	if node.config.ManagedWorker {
		role = "worker"
	}
	return domain.DesktopStatus{PID: os.Getpid(), Role: role, Version: domain.ReleaseVersion(), DeviceKey: node.Keys.State(), Transit: transit, PersonalUnlocked: node.Personal != nil && node.Personal.Fingerprint() != ""}
}
