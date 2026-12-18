// Requires a surviving worker to authorize retirement of an exact saved identity.
// The signed participation record is replicated even when the target has vanished.
package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func (n *Runtime) retirementPage(ctx context.Context, route domain.ClusterRoute) (domain.ClusterPage, error) {
	var page domain.ClusterPage
	rows, err := n.WorkerDirectory(ctx)
	if err != nil {
		return page, err
	}
	for _, w := range rows {
		if w.Fingerprint != route.Worker || w.Cluster != route.Target || !w.Admin || w.Fingerprint == identity.Fingerprint(n.Keys.Public()) {
			continue
		}
		page.Title = "Remove " + w.DisplayName() + " from cluster?"
		pools := strings.Join(w.PoolNames, ", ")
		if pools == "" {
			pools = "all assignments on this worker"
		}
		page.Detail = fmt.Sprintf("Worker %s\nPools affected — %s\nThis permanently blocks the worker and removes it from routing and voting. Work owned by it may remain pending. To use this node again you will need to set it up from scratch with a new identity. Completed tasks, usage history and files are preserved. Other workers synchronize on reconnect.", w.Fingerprint, pools)
		edit := identity.PolicyEdit{Kind: "device_participation", Cluster: w.Cluster, Target: w.Fingerprint, ID: commandID(), Base: 1, Value: "retired"}
		page.Options = []domain.ClusterOption{{Label: "Confirm removal", Run: func(ctx context.Context, _ string) error {
			return n.retireWorker(ctx, w, edit)
		}}}
		return page, nil
	}
	return page, errors.New("worker unavailable or administrator access changed")
}

func (n *Runtime) retireWorker(ctx context.Context, target domain.ClusterDevice, edit identity.PolicyEdit) error {
	rows, err := n.WorkerDirectory(ctx)
	if err != nil {
		return err
	}
	valid := false
	for _, w := range rows {
		if w.Cluster == target.Cluster && w.Fingerprint == target.Fingerprint && w.Admin && w.PolicyRevision == target.PolicyRevision && w.DisplayName() == target.DisplayName() {
			valid = true
		}
	}
	if !valid {
		return errors.New("worker or authority changed, reopen the device before removal")
	}
	proposal, err := n.Personal.Propose(n.Keys, edit)
	if err != nil {
		return err
	}
	for _, peer := range rows {
		if peer.Cluster != target.Cluster || peer.Fingerprint == target.Fingerprint || peer.Paused || !peer.Admin {
			continue
		}
		client, err := n.openSavedWorker(ctx, peer)
		if err != nil && domain.ContactInterrupted(err) {
			continue
		}
		if err != nil {
			return err
		}
		accepted, err := client.Participation(ctx, &proposal)
		if err != nil {
			return err
		}
		for _, p := range accepted {
			if p.Edit != edit {
				continue
			}
			err = n.database.SaveParticipation(ctx, p, false)
			if err != nil {
				return err
			}
			n.workspaceConnection.mu.Lock()
			clear(n.workspaceConnection.entries)
			n.workspaceConnection.mu.Unlock()
			n.RequestSync()
			n.notifyInventory()
			return nil
		}
		return errors.New("removal superseded, refresh the worker directory")
	}
	return errors.New("a surviving administrator-accessible worker is required to authorize removal")
}

// Render management choices from the local directory so an absent worker can be retired.
func (n *Runtime) workerSettings(ctx context.Context, r domain.ClusterRoute) (domain.ClusterPage, error) {
	rows, err := n.WorkerDirectory(ctx)
	if err != nil {
		return domain.ClusterPage{}, err
	}
	for _, w := range rows {
		if w.Fingerprint != r.Worker || !w.Admin {
			continue
		}
		page := domain.ClusterPage{Title: "Worker settings", Detail: w.DisplayName() + "\n" + w.Fingerprint}
		link := func(label, name string) {
			page.Options = append(page.Options, domain.ClusterOption{Label: label, Route: domain.ClusterRoute{Worker: w.Fingerprint, Page: name, Target: w.Cluster}})
		}
		if !w.Paused {
			link("Registration and updates", "machine")
			link("Select network interfaces for Apparat to use", "network-interfaces")
			link("Alternate endpoint", "worker-endpoint")
		}
		link("Remove from cluster", "remove-worker")
		return page, nil
	}
	return domain.ClusterPage{}, errors.New("worker settings require current administrator access")
}
