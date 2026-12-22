// User sessions require interactive consent from the local desktop owner.
// The last client releases personal authority without locking the relay key.
package app

import (
	"context"
	"fmt"
	"sync"

	"github.com/cjtrowbridge/apparat/internal/adapters/keydialog"
	"github.com/cjtrowbridge/apparat/internal/adapters/selfupdate"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type desktopClients struct {
	sync.Mutex
	count     int
	enrolling bool
}

func (node *Runtime) BeginDesktopSession(ctx context.Context, pid int) (string, func(), error) {
	return node.beginDesktopSession(ctx, pid, func(packet string) string {
		return keydialog.Run(ctx, packet)
	})
}

func (node *Runtime) beginDesktopSession(ctx context.Context, pid int, dialog identity.Dialog) (string, func(), error) {
	sessions := &node.desktopClients
	if (!node.config.DesktopService && !node.config.ManagedWorker) || node.Personal == nil || pid <= 0 || !sessions.TryLock() {
		return "", nil, fmt.Errorf("personal service unavailable")
	}
	defer sessions.Unlock()
	if !selfupdate.VerifiedDisplay(pid) {
		const approve = "Allow this client"
		answer, ok := nativeQuestion(dialog, "choose", "Connect Apparat display", fmt.Sprintf("Allow local Apparat process %d to access personal projects, cluster controls and conversations for this session? Approve only a client you just launched.", pid), approve)
		if !ok || answer != approve || ctx.Err() != nil {
			return "", nil, fmt.Errorf("client approval required")
		}
	}
	if sessions.count > 0 && sessions.enrolling {
		return "", nil, fmt.Errorf("finish the pending identity transfer first")
	}
	if sessions.count == 0 {
		node.openDiscovery.Store(false)
		node.SetupIdentities(dialog)
		pending, readErr := node.database.NeedsNetworkSelection(ctx)
		if readErr == nil && pending {
			node.openNetworks.Store(true)
		}
		node.trustMu.Lock()
		node.trustDialog = nil
		node.trustMu.Unlock()
	}
	user := node.DirectoryOwner()
	if (user == "" && !node.openDiscovery.Load()) || node.Keys.State() != "unlocked" || ctx.Err() != nil {
		if sessions.count == 0 {
			node.Personal.Lock()
			node.clearDeviceRequests()
		}
		return "", nil, fmt.Errorf("personal unlock required")
	}
	sessions.enrolling = user == ""
	sessions.count++
	if sessions.count == 1 && user != "" {
		node.notifyDesktopReady()
	}
	node.RequestSync()
	return user, sync.OnceFunc(func() {
		sessions.Lock()
		defer sessions.Unlock()
		sessions.count--
		sessions.enrolling = false
		if sessions.count == 0 {
			node.Personal.Lock()
			node.clearDeviceRequests()
			node.trustMu.Lock()
			node.trustDialog = nil
			node.reviewedPins = nil
			node.trustMu.Unlock()
			node.RequestSync()
		}
	}), nil
}

// Coalesce completed unlocks while the relay is waiting for credentials.
// Only the supervisor can declare a listener available.
func (n *Runtime) notifyDesktopReady() {
	select {
	case n.desktopReady <- struct{}{}:
	default:
	}
}

func (n *Runtime) ReceiveDesktopIdentity(ctx context.Context, network, host string) error {
	if network == "" || host == "" || n.DirectoryOwner() != "" || n.Keys.State() != "unlocked" || !n.claimMu.TryLock() {
		return fmt.Errorf("identity transfer unavailable")
	}
	defer n.claimMu.Unlock()
	dialog := func(packet string) string {
		return keydialog.Run(ctx, packet)
	}
	err := n.personalPair(ctx, network, host, dialog)
	if err != nil {
		n.Personal.Lock()
		nativeQuestion(dialog, "notice", "Pair personal devices", "The transfer could not finish. Check the other device and retry.")
	} else {
		n.notifyDesktopReady()
	}
	return err
}
