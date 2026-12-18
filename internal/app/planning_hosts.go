// Finds authenticated planning replicas and describes incomplete coverage for foreground reads.
// Background synchronization reuses peer discovery without collecting display messages.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (n *Runtime) planningClients(ctx context.Context, user string) (domain.InferenceRoster, map[string]*httpapi.WorkerClient, string) {
	return n.planningReadClients(ctx, user, nil, nil)
}
func (n *Runtime) planningReadClients(ctx context.Context, user string, names, issues map[string]string) (domain.InferenceRoster, map[string]*httpapi.WorkerClient, string) {
	_, workers, lookup := n.modelCluster(ctx)
	clients := map[string]*httpapi.WorkerClient{}
	var roster domain.InferenceRoster
	reason := "No saved worker is available. Connect a cluster worker to sync this conversation."
	if lookup != nil {
		reason = "Could not read the cluster worker directory: " + lookup.Error()
	} else if len(workers) > 0 {
		reason = "No worker returned inference status for this identity. Check the worker connection in Cluster Status."
	}
	for _, w := range workers {
		if names != nil {
			names[w.Fingerprint] = w.DisplayName()
			issues[w.Fingerprint] = w.DisplayName() + ": worker status unavailable."
		}
		c, e := n.workspaceClient(ctx, "worker-"+w.Fingerprint)
		if e != nil && issues != nil {
			issues[w.Fingerprint] = hostReadProblem(w.DisplayName(), e)
		}
		if e != nil || c.Access.User != user {
			continue
		}
		v, e := c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: membershipFor(w.Cluster, workers)})
		if e != nil {
			if issues != nil {
				issues[w.Fingerprint] = hostReadProblem(w.DisplayName(), e)
			}
			continue
		}
		if v.Protocol != 2 {
			if issues != nil {
				issues[w.Fingerprint] = w.DisplayName() + ": worker update required."
			}
			reason = "Worker update pending. Apparat will retry automatically."
			continue
		}
		delete(issues, w.Fingerprint)
		clients[w.Fingerprint] = c
		if len(v.Roster.Peers) == 0 {
			reason = "Waiting for authenticated worker membership to synchronize."
			continue
		}
		if len(roster.Peers) > 0 && v.Roster.Revision() != roster.Revision() {
			continue
		}
		roster = v.Roster
		clients[w.Fingerprint] = c
	}
	for _, peer := range roster.Peers {
		if clients[peer.ID] != nil || n.pausedPeer(ctx, roster.Cluster, peer.ID) {
			continue
		}
		if names != nil && names[peer.ID] == "" {
			names[peer.ID] = peer.Address
		}
		c, e := n.cachedWorker(ctx, peer.ID+"/"+peer.Address, func() (*httpapi.WorkerClient, error) {
			return n.openWorkerPaths(ctx, domain.ClusterDevice{Fingerprint: peer.ID, Address: peer.Address, Cluster: roster.Cluster})
		})
		if e == nil && c.Access.User == user && c.Access.Cluster == roster.Cluster && c.Access.Admission == "approved" {
			clients[peer.ID] = c
			delete(issues, peer.ID)
		} else if issues != nil {
			issues[peer.ID] = names[peer.ID] + ": no authorized connection."
			if e != nil {
				issues[peer.ID] = hostReadProblem(names[peer.ID], e)
			}
		}
	}
	if len(roster.Peers) > 0 {
		reason = ""
	}
	return roster, clients, reason
}
