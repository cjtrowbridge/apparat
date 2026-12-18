//go:build android && gui

// Runs local identity setup through private Android dialogs away from the UI thread.
// The node runtime owns the unlocked session and clears it when the Activity finishes.
package apparatmobile

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"sync"
)

type KeyDialogs interface {
	Ask(request string) string
}

var identitySetup sync.Mutex
var currentDialogs KeyDialogs

func SetupKeys(dialogs KeyDialogs) {
	if !registered.Load() || dialogs == nil {
		return
	}
	identitySetup.Lock()
	defer identitySetup.Unlock()
	currentDialogs = dialogs
	node.SetupIdentities(dialogs.Ask)
}

func LockKeys() {
	identitySetup.Lock()
	defer identitySetup.Unlock()
	currentDialogs = nil
	if registered.Load() {
		node.LockIdentities()
	}
}

func claimHost(ctx context.Context, network, host string, review identity.Dialog) (string, error) {
	identitySetup.Lock()
	dialogs := currentDialogs
	identitySetup.Unlock()
	if dialogs == nil {
		return "", errors.New("Unlock your saved Apparat identity to connect.")
	}
	return node.ClaimWorker(ctx, network, host, dialogs.Ask, review)
}

func editScreenName() {
	identitySetup.Lock()
	dialogs := currentDialogs
	identitySetup.Unlock()
	if dialogs != nil {
		node.EditScreenName(context.Background(), dialogs.Ask)
	}
}

func pairPersonal(network, host string) {
	identitySetup.Lock()
	dialogs := currentDialogs
	identitySetup.Unlock()
	if dialogs != nil {
		node.PairDialog(context.Background(), network, host, dialogs.Ask)
	}
}

func checkWorker(id string) {
	identitySetup.Lock()
	dialogs := currentDialogs
	identitySetup.Unlock()
	if dialogs != nil {
		node.CheckWorker(context.Background(), id, dialogs.Ask)
	}
}
