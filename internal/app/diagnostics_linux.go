// Open diagnostics only on local owner request under an explicit loopback grant.
// Recheck policy per request and stop accepted connections when permission ends.
package app

import (
	"context"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

const diagnosticProfile = "lo/loopback/local/127.0.0.1"

func diagnosticGrant(ctx context.Context, db *persistence.DB) string {
	if db == nil {
		return ""
	}
	grants, err := db.ListenerGrants(ctx, false)
	if err != nil {
		return ""
	}
	return grants[diagnosticProfile]
}

// LocalDiagnostics is called by the account-checked Unix service. The address
// remains useful while locked. Issuance requires an unlocked signing session.
func (n *Runtime) LocalDiagnostics(ctx context.Context, issue bool) (string, string, error) {
	return n.localDiagnostics(ctx, issue, 0, 0, "")
}

func (n *Runtime) localDiagnostics(ctx context.Context, issue bool, device, owner uint64, reviewed string) (string, string, error) {
	n.checkDiagnostics(ctx)
	n.mu.Lock()
	defer n.mu.Unlock()
	db := n.database
	if n.state != "ready" || db == nil || n.config.OutboundOnly || (!n.config.DesktopService && !n.config.ManagedWorker) {
		return "", "", domain.ErrUnavailable
	}
	grant := diagnosticGrant(ctx, db)
	if grant == "" || reviewed != "" && grant != reviewed || n.server != nil && n.diagnosticID != grant {
		return "", "", domain.ErrUnavailable
	}
	if n.server == nil {
		l, err := discovery.ListenProfile(ctx, diagnosticProfile, "0")
		if err != nil {
			return "", "", domain.ErrUnavailable
		}
		access := httpapi.NewLocalAccess(n.Keys, n.Personal, func(ctx context.Context) bool {
			return diagnosticGrant(ctx, db) == grant
		})
		srv, err := httpapi.ServeLocal(l, n, access)
		if err != nil {
			_ = l.Close()
			return "", "", err
		}
		n.server = srv
		n.diagnosticID = grant
		n.localAccess = access
	}
	if !issue {
		return n.server.Address(), "", nil
	}
	token, err := n.localAccess.IssueForSession(ctx, device, owner)
	if err != nil {
		return "", "", err
	}
	return n.server.Address(), token, nil
}

func (n *Runtime) checkDiagnostics(ctx context.Context) {
	n.mu.Lock()
	if n.server == nil || n.state != "ready" || diagnosticGrant(ctx, n.database) == n.diagnosticID {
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

// ReviewDiagnosticToken keeps both the approval and the secret in native
// prompts. The display receives only the result of its request for review.
func (n *Runtime) ReviewDiagnosticToken(ctx context.Context, dialog identity.Dialog) error {
	if dialog == nil || ctx.Err() != nil || !n.claimMu.TryLock() {
		return domain.ErrUnavailable
	}
	defer n.claimMu.Unlock()
	const title = "Local API access"
	const approve = "Issue read token"
	owner := n.Personal.UnlockEpoch()
	_, device, _, valid := n.Keys.DiagnosticIdentity()
	if !valid || device == 0 || owner == 0 {
		return domain.ErrUnavailable
	}
	n.mu.Lock()
	grant := diagnosticGrant(ctx, n.database)
	allowed := n.state == "ready" && n.database != nil && !n.config.OutboundOnly && (n.config.DesktopService || n.config.ManagedWorker) && grant != ""
	n.mu.Unlock()
	if !allowed {
		nativeQuestion(dialog, "notice", title, "Select and save IPv4 loopback in Network interfaces before requesting local access.")
		return domain.ErrUnavailable
	}
	answer, ok := nativeQuestion(dialog, "choose", title, "Start local diagnostics and replace any earlier token? Anyone with the token on this computer can read diagnostic data for up to five minutes. Continue only on a private screen.", approve)
	if !ok || answer != approve {
		return nil
	}
	if ctx.Err() != nil || owner != n.Personal.UnlockEpoch() {
		return domain.ErrUnavailable
	}
	address, token, err := n.localDiagnostics(ctx, true, device, owner, grant)
	if err != nil || ctx.Err() != nil {
		return domain.ErrUnavailable
	}
	nativeQuestion(dialog, "diagnostic-token", "Local diagnostic token", "Read access for up to five minutes. Keep this token private.\n\nhttp://"+address+"\n\n"+token)
	return nil
}
