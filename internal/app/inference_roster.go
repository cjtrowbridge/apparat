// Derives inference membership from existing authenticated cluster registrations.
// Missing endpoints do not remove a previously authenticated worker from claim rounds.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"slices"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func membershipFor(cluster string, workers []domain.ClusterDevice) domain.InferenceRoster {
	r := domain.InferenceRoster{Cluster: cluster}
	for _, w := range workers {
		if w.Cluster == cluster {
			r.Peers = append(r.Peers, domain.InferencePeer{ID: w.Fingerprint, Address: w.Address})
		}
	}
	return r
}

// Called under the inference lock. Never rewrite the participants of an owned attempt.
func (p *inferencePool) mergeMembership(ctx context.Context, r domain.InferenceRoster) (domain.InferenceRoster, error) {
	if p.table == nil {
		return p.filterMembership(ctx, r)
	}
	if r.Cluster != p.roster.Cluster {
		return r, errors.New("cluster identity mismatch")
	}
	seen := map[string]int{}
	peers := slices.Clone(r.Peers)
	for i, peer := range peers {
		seen[peer.ID] = i
	}
	for _, peer := range append(slices.Clone(p.roster.Peers), p.roster.Inactive...) {
		i, known := seen[peer.ID]
		if !known {
			peers = append(peers, peer)
		} else if stableAddress(peers[i].Address, "44571") == peer.Address && peer.Address != "" {
			// A routed console can retain an obsolete dynamic port for the same LAN host.
			peers[i].Address = peer.Address
		}
	}
	slices.SortFunc(peers, func(a, b domain.InferencePeer) int {
		return strings.Compare(a.ID, b.ID)
	})
	r.Peers = peers
	var err error
	r, err = p.filterMembership(ctx, r)
	if err != nil {
		return r, err
	}
	if r.Revision() != p.roster.Revision() {
		if p.withdrawal.Phase != "" || p.executing != 0 || (r.Generation == p.roster.Generation && (len(p.active) != 0 || p.table.Reserved())) {
			return r, errors.New("retry membership after active claim")
		}
		if r.Generation != p.roster.Generation {
			clear(p.active)
		}
		err := p.db.PrepareMembershipChange(ctx, p.roster, r.Generation != p.roster.Generation)
		if err != nil {
			return r, err
		}
	}
	return r, nil
}

// Relay independently verified peers across overlapping GUI directories. An offline peer
// remains in each worker's durable membership until an authenticated lifecycle transition.
func (n workerReads) convergeMemberships(ctx context.Context, views map[string]domain.InferenceRoster, clients map[string]*httpapi.WorkerClient, workers []domain.ClusterDevice) {
	known := map[string]domain.InferencePeer{}
	local := map[string]domain.ClusterDevice{}
	for _, w := range workers {
		local[w.Fingerprint] = w
	}
	candidates := map[string]*httpapi.WorkerClient{}
	for id, r := range views {
		if !n.currentWorkerClient(clients[id]) {
			continue
		}
		for _, p := range r.Peers {
			if clients[p.ID] != nil && clients[p.ID].Access.Cluster == r.Cluster {
				known[p.ID] = p
				continue
			}
			if local[p.ID].Fingerprint != "" || candidates[p.ID] != nil || n.pausedPeer(ctx, r.Cluster, p.ID) {
				continue
			}
			c, e := n.cachedWorker(ctx, p.ID+"/"+p.Address, func() (*httpapi.WorkerClient, error) {
				return n.openWorkerPaths(ctx, domain.ClusterDevice{Fingerprint: p.ID, Address: p.Address, Cluster: r.Cluster})
			})
			if e == nil && c.Access.Cluster == r.Cluster && c.Access.Admission == "approved" {
				candidates[p.ID] = c
				known[p.ID] = p
			}
		}
	}
	// Promote a roster hint only after independent device login and a matching worker status.
	samples := map[string]domain.WorkerInventory{}
	for id, c := range candidates {
		report, e := c.Inventory(ctx)
		if e == nil {
			peer := known[id]
			if peer.ID != id || c.Access.User != n.Personal.Fingerprint() || n.pausedPeer(ctx, c.Access.Cluster, id) {
				continue
			}
			reply, statusErr := c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
			if statusErr != nil || reply.Protocol != 2 || reply.Roster.Cluster != c.Access.Cluster || !slices.Contains(reply.Roster.IDs(), id) || !domain.ValidDeviceName(reply.Status.Host) {
				continue
			}
			n.mu.Lock()
			if n.database == nil || !n.canObserve(c.Access.User+"/"+id) {
				n.mu.Unlock()
				continue
			}
			err := n.database.SaveWorkerAccess(ctx, reply.Status.Host, peer.Address, id, c.Access)
			n.mu.Unlock()
			if err == nil {
				clients[id] = c
				samples[id] = report
				n.rememberInventory(ctx, c.Access.User, id, report)
				n.rememberStatus(ctx, c.Access.User, id, reply.Status)
				n.RequestSync()
			}
		}
	}
	for id, r := range views {
		c := clients[id]
		previous := local[id]
		members := domain.RosterInventory{Hardware: map[string]domain.HardwareCapacity{}, Usage: map[string]domain.DeviceUsage{}}
		for _, peer := range r.Peers {
			if local[peer.ID].Fingerprint != "" {
				continue
			}
			members.Hardware[peer.ID] = previous.RosterHardware[peer.ID]
			prior, ok := previous.RosterUsage[peer.ID]
			if ok {
				members.Usage[peer.ID] = prior
			}
			sample, ok := samples[peer.ID]
			if ok && clients[peer.ID].Access.Cluster == r.Cluster {
				if sample.Resources.CPUs > 0 {
					members.Hardware[peer.ID] = sample.Capacity()
				}
				if sample.Usage != nil {
					members.Usage[peer.ID] = *sample.Usage
				}
			}
		}
		n.mu.Lock()
		if n.database != nil && n.canObserve(c.Access.User+"/"+id) {
			_ = n.database.SaveRosterInventory(ctx, id, c.Access, members)
		}
		n.mu.Unlock()
	}
	for id, c := range clients {
		if !c.Access.Admin || !n.currentWorkerClient(c) {
			continue
		}
		combined := views[id]
		if combined.Cluster == "" {
			combined.Cluster = c.Access.Cluster
		}
		combined.Peers = slices.Clone(combined.Peers)
		for other, peer := range known {
			v := clients[other]
			if n.currentWorkerClient(v) && v.Access.Cluster == c.Access.Cluster && !slices.Contains(combined.IDs(), other) {
				combined.Peers = append(combined.Peers, peer)
			}
		}
		if len(combined.Peers) > len(views[id].Peers) {
			_, _ = c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: combined})
		}
	}
}

func (n workerReads) currentWorkerClient(c *httpapi.WorkerClient) bool {
	if c == nil {
		return false
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.canObserve(c.Access.User + "/" + c.Worker)
}
