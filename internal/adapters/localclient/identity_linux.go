// Dispatch interactive identity operations only on an approved personal lease.
// The daemon owns native prompts and all private credentials.
package localclient

import (
	"context"
	"errors"

	"github.com/cjtrowbridge/apparat/internal/domain"

	"github.com/cjtrowbridge/apparat/internal/adapters/keydialog"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type identityService interface {
	EditScreenName(context.Context, identity.Dialog)
	CheckWorker(context.Context, string, identity.Dialog)
	PairDialog(context.Context, string, string, identity.Dialog)
	ClaimWorker(context.Context, string, string, identity.Dialog, identity.Dialog) (string, error)
	TakeNetworkSetupRequest() bool
	TakePairingDiscoveryRequest() bool
}

func interactive(ctx context.Context, n identityService, q personalRequest) personalResult {
	dialog := func(packet string) string {
		return keydialog.Run(ctx, packet)
	}
	switch q.Action {
	case "review-diagnostics":
		reviewer, ok := n.(interface {
			ReviewDiagnosticToken(context.Context, identity.Dialog) error
		})
		return personalResult{Failed: !ok || reviewer.ReviewDiagnosticToken(ctx, dialog) != nil}
	case "rename":
		n.EditScreenName(ctx, dialog)
	case "check-worker":
		n.CheckWorker(ctx, q.ID, dialog)
	case "pair":
		n.PairDialog(ctx, q.Name, q.Host, dialog)
	case "claim":
		message, err := n.ClaimWorker(ctx, q.Name, q.Host, dialog, dialog)
		switch {
		case err == nil:
			return personalResult{Notice: message}
		case errors.Is(err, domain.ErrWorkerDeclined):
			return personalResult{Failed: true, ID: "declined"}
		case errors.Is(err, domain.ErrWorkerReviewChanged):
			return personalResult{Failed: true, ID: "review-changed"}
		default:
			return personalResult{Failed: true}
		}
	default:
		return personalResult{Failed: true}
	}
	return personalResult{}
}

func (p *Personal) DeviceFingerprint() string {
	return p.grant.DeviceKey
}

func (p *Personal) ReviewLocalDiagnostics(ctx context.Context) error {
	_, err := p.call(ctx, personalRequest{Action: "review-diagnostics"})
	return err
}

func (p *Personal) EditName() {
	_, _ = p.call(p.session, personalRequest{Action: "rename"})
}

func (p *Personal) CheckWorker(id string) {
	_, _ = p.call(p.session, personalRequest{Action: "check-worker", ID: id})
}

func (p *Personal) PairPersonal(network, host string) {
	_, _ = p.call(p.session, personalRequest{Action: "pair", Name: network, Host: host})
}

func (p *Personal) ClaimHost(ctx context.Context, network, host string, _ identity.Dialog) (string, error) {
	r, err := p.call(ctx, personalRequest{Action: "claim", Name: network, Host: host})
	if err != nil {
		// A legacy daemon may include a success notice even on failure.
		switch r.ID {
		case "declined":
			return "", domain.ErrWorkerDeclined
		case "review-changed":
			return "", domain.ErrWorkerReviewChanged
		}
		return "", err
	}
	return r.Notice, nil
}

func (p *Personal) TakeNetworkSetupRequest() bool {
	return p.networkSetup.Swap(false)
}

func (p *Personal) TakePairingDiscoveryRequest() bool {
	return p.discovery.Swap(false)
}
