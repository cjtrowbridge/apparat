// Open diagnostics only on local owner request under an explicit loopback grant.
// Recheck policy per request and stop accepted connections when permission ends.
package app

import (
	"context"
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

const diagnosticProfile = "lo/loopback/local/127.0.0.1"

func diagnosticGrant(ctx context.Context, db *persistence.DB) bool {
	state, err := db.InterfaceSelection(ctx, nil, nil)
	return err == nil && slices.Contains(state.Selected, diagnosticProfile)
}

// LocalDiagnostics is called by the account-checked Unix service. The address
// remains useful while locked. Issuance requires an unlocked signing session.
func (n *Runtime) LocalDiagnostics(ctx context.Context, issue bool) (string, string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	db := n.database
	if n.state != "ready" || db == nil || n.config.OutboundOnly || (!n.config.DesktopService && !n.config.ManagedWorker) || !diagnosticGrant(ctx, db) {
		return "", "", domain.ErrUnavailable
	}
	if n.server == nil {
		l, err := discovery.ListenProfile(ctx, diagnosticProfile, "0")
		if err != nil {
			return "", "", domain.ErrUnavailable
		}
		access := httpapi.NewLocalAccess(n.Keys, n.Personal, func(ctx context.Context) bool {
			return diagnosticGrant(ctx, db)
		})
		srv, err := httpapi.ServeLocal(l, n, access)
		if err != nil {
			_ = l.Close()
			return "", "", err
		}
		n.server = srv
		n.localAccess = access
	}
	if !issue {
		return n.server.Address(), "", nil
	}
	token, err := n.localAccess.Issue(ctx)
	if err != nil {
		return "", "", err
	}
	return n.server.Address(), token, nil
}

func (n *Runtime) checkDiagnostics(ctx context.Context) {
	n.mu.Lock()
	if n.server == nil || n.state != "ready" || diagnosticGrant(ctx, n.database) {
		n.mu.Unlock()
		return
	}
	srv := n.server
	n.server = nil
	n.localAccess = nil
	n.mu.Unlock()
	_ = srv.AbortLocal()
}

func (n *Runtime) monitorDiagnostics(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n.checkDiagnostics(ctx)
		}
	}
}
