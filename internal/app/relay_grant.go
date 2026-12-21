// Keep a device-only relay out of the personal and compute directories.
// The administrator signs a fixed set of final hops for existing caller devices.
package app

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/netip"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

const relayDomain = "apparat/relay-grant/v1"

type relayScope struct {
	Domain, Receiver, Owner string
	Issuer                  identity.SignedBinding
	Targets                 []relayTarget
}

type relayTarget struct {
	Cluster, Worker, Address string
	Callers                  []string
}

type relayGrant struct {
	Scope     relayScope
	Signature []byte
}

func (g relayGrant) valid(receiver, issuer string) bool {
	s := g.Scope
	if s.Domain != relayDomain || s.Receiver != receiver || !s.Issuer.Valid() || len(s.Targets) == 0 || len(s.Targets) > 64 {
		return false
	}
	b := s.Issuer.Binding
	if identity.Fingerprint(b.Device) != issuer || identity.Fingerprint(b.User) != s.Owner {
		return false
	}
	data, err := json.Marshal(s)
	return err == nil && ed25519.Verify(b.Device, data, g.Signature)
}

func (n *Runtime) approvedTargets(ctx context.Context, owner string, workers []domain.ClusterDevice) []relayTarget {
	var targets []relayTarget
	self := identity.Fingerprint(n.Keys.Public())
	for _, w := range workers {
		if w.Joining || w.Paused || w.ParticipationPending || !w.Admin || ctx.Err() != nil {
			continue
		}
		addr, err := netip.ParseAddrPort(w.Address)
		if err != nil || (!addr.Addr().IsGlobalUnicast() && n.mesh.fixture[w.Fingerprint] != w.Address) {
			continue
		}
		call, cancel := context.WithTimeout(ctx, 3*time.Second)
		client, err := httpapi.OpenWorker(call, w.Address, w.Fingerprint, n.Personal, n.Keys)
		if err != nil {
			cancel()
			continue
		}
		access, err := client.WhoAmI(call)
		cancel()
		if err != nil || access.User != owner || access.Device != self || access.Cluster != w.Cluster || !access.Admin || access.Admission != "approved" {
			continue
		}
		t := relayTarget{Cluster: w.Cluster, Worker: w.Fingerprint, Address: w.Address, Callers: []string{self}}
		for _, peer := range w.Roster {
			if !peer.Worker && peer.ID != self && n.database.TransitCaller(ctx, w.Fingerprint, peer.ID, access) {
				t.Callers = append(t.Callers, peer.ID)
			}
		}
		targets = append(targets, t)
	}
	return targets
}

func (n *Runtime) signRelay(owner, receiver string, targets []relayTarget) (relayGrant, error) {
	_, binding, err := n.Personal.Credentials(n.Keys.Public())
	if err != nil || n.DirectoryOwner() != owner || len(targets) == 0 {
		return relayGrant{}, errRequest
	}
	g := relayGrant{Scope: relayScope{relayDomain, receiver, owner, binding, targets}}
	data, err := json.Marshal(g.Scope)
	if err != nil {
		return relayGrant{}, err
	}
	g.Signature, err = n.Keys.Sign(data)
	return g, err
}

func (n *Runtime) relayDirectory(ctx context.Context, cluster string) meshDirectory {
	var g relayGrant
	raw, err := n.database.RelayGrant(ctx)
	if err != nil || json.Unmarshal([]byte(raw), &g) != nil || !g.valid(identity.Fingerprint(n.Keys.Public()), identity.Fingerprint(g.Scope.Issuer.Binding.Device)) {
		return meshDirectory{}
	}
	d := meshDirectory{user: g.Scope.Owner, workers: map[string]string{}, allowed: map[string][]string{}}
	for _, t := range g.Scope.Targets {
		if cluster == "" || t.Cluster == cluster {
			d.workers[t.Worker] = t.Address
			d.allowed[t.Worker] = t.Callers
		}
	}
	return d
}
