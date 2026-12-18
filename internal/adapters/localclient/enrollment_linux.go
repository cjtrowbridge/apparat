// Present only the discovery receiver while the operator has no personal key.
// Successful pairing requires fresh consent before granting personal access.
package localclient

import (
	"context"
	"sync/atomic"
)

type Enrollment struct {
	*Display
	client *Personal
	paired atomic.Bool
	stop   context.CancelFunc
}

func (p *Personal) Enrollment(stop context.CancelFunc) *Enrollment {
	if p.grant.User != "" || !p.grant.Discovery {
		return nil
	}
	return &Enrollment{Display: p.Display, client: p, stop: stop}
}

func (e *Enrollment) TakePairingDiscoveryRequest() bool {
	return e.client.TakePairingDiscoveryRequest()
}

func (e *Enrollment) PairPersonal(network, host string) {
	if network == "" || host == "" {
		return
	}
	result, err := e.client.call(e.client.session, personalRequest{Action: "receive-identity", Name: network, Host: host})
	if err == nil && result.ID == "paired" {
		e.paired.Store(true)
		e.stop()
	}
}

func (e *Enrollment) Paired() bool {
	return e.paired.Load()
}

type receiver interface {
	ReceiveDesktopIdentity(context.Context, string, string) error
}

func (s *Server) receiveIdentity(ctx context.Context, provider consent, body personalRequest) personalResult {
	n, ok := s.service.(receiver)
	if !ok || body.Action != "receive-identity" || body.Name == "" || body.Host == "" || provider.DirectoryOwner() != "" {
		return personalResult{Failed: true}
	}
	err := n.ReceiveDesktopIdentity(ctx, body.Name, body.Host)
	if err != nil || provider.DirectoryOwner() == "" {
		return personalResult{Failed: true}
	}
	return personalResult{ID: "paired"}
}
