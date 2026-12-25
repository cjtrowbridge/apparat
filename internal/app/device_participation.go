// Replicates independently signed administrator choices over pinned worker connections.
// Directory entries and keys stay available while routine contact is suspended.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"slices"
)

// Caller holds the runtime lock through the local commit.
func (n workerReads) controlCurrent(user, device, worker string) bool {
	return n.database != nil && user != "" && user == n.PlanningUser() && device == n.ChatTerminalDevice() &&
		n.Keys.State() == "unlocked" && n.canObserve(user+"/"+worker)
}

func (n *Runtime) participationPage(ctx context.Context, r domain.ClusterRoute) (domain.ClusterPage, error) {
	reads := n.beginWorkerReads()
	user, device := n.PlanningUser(), n.ChatTerminalDevice()
	rows, err := n.WorkerDirectory(ctx)
	if err != nil {
		return domain.ClusterPage{}, err
	}
	for _, w := range rows {
		if w.Fingerprint != r.Worker || !w.Admin {
			continue
		}
		page := domain.ClusterPage{Title: w.DisplayName(), Detail: "Pause suspends cluster participation and keeps this device enrolled."}
		desired, label := "paused", "Pause device"
		if w.Paused {
			desired, label = "joining", "Resume device"
			if w.Joining {
				desired, label = "paused", "Cancel resume"
			}
		}
		if r.Target != "" && r.Target != desired {
			return page, nil
		}
		n.mu.Lock()
		if !reads.controlCurrent(user, device, w.Fingerprint) {
			n.mu.Unlock()
			return page, domain.ErrWorkerReviewChanged
		}
		changes, err := n.database.DeviceParticipation(ctx, w.Cluster)
		n.mu.Unlock()
		if err != nil {
			return page, err
		}
		var prior identity.PolicyEdit
		for _, change := range changes {
			if change.Edit.Target == w.Fingerprint {
				prior = change.Edit
			}
		}
		if w.Joining != (prior.Value == "joining") || w.Paused != (prior.Value == "paused" || prior.Value == "joining") {
			return page, domain.ErrWorkerReviewChanged
		}
		page.Options = []domain.ClusterOption{{Label: label, Run: func(ctx context.Context, _ string) error {
			edit := identity.PolicyEdit{Kind: "device_participation", Cluster: w.Cluster, Target: w.Fingerprint, ID: commandID(), Base: prior.Base + 1, Value: desired}
			if desired == "joining" {
				roster := membershipFor(w.Cluster, domain.ActiveWorkers(rows))
				raw, e := json.Marshal(roster.Peers)
				if e != nil {
					return e
				}
				edit.Service = string(raw)
			}
			p, err := n.Personal.Propose(n.Keys, edit)
			if err != nil {
				return err
			}
			n.mu.Lock()
			if !reads.controlCurrent(user, device, w.Fingerprint) || identity.Fingerprint(p.Device.Binding.User) != user || identity.Fingerprint(p.Device.Binding.Device) != device {
				n.mu.Unlock()
				return domain.ErrWorkerReviewChanged
			}
			err = n.database.SaveParticipationChoice(ctx, p, prior)
			n.mu.Unlock()
			if err != nil {
				return err
			}
			n.RequestSync()
			n.notifyInventory()
			return err
		}}}
		return page, nil
	}
	return domain.ClusterPage{}, errors.New("device administrator access required")
}

func syncParticipation(ctx context.Context, db *persistence.DB, c *httpapi.WorkerClient) error {
	changes, err := c.Participation(ctx, nil)
	if err != nil {
		return err
	}
	remote := map[string]string{}
	for _, p := range changes {
		if p.Edit.Cluster != c.Access.Cluster {
			return errors.New("unexpected participation cluster")
		}
		err = db.SaveParticipation(ctx, p, false)
		if err != nil {
			return err
		}
		err = db.AcknowledgeParticipation(ctx, c.Worker, p)
		if err != nil {
			return err
		}
		remote[p.Edit.Target] = p.Edit.ID
	}
	if !c.Access.Admin {
		return nil
	}
	local, err := db.DeviceParticipation(ctx, c.Access.Cluster)
	if err != nil {
		return err
	}
	for _, p := range local {
		if remote[p.Edit.Target] != p.Edit.ID {
			confirmed, sendErr := c.Participation(ctx, &p)
			if sendErr != nil {
				return sendErr
			}
			for _, result := range confirmed {
				if result.Edit.Target == p.Edit.Target && result.Edit.ID == p.Edit.ID {
					err = db.AcknowledgeParticipation(ctx, c.Worker, p)
					if err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func (n *Runtime) pausedPeer(ctx context.Context, cluster, id string) bool {
	n.mu.Lock()
	db := n.database
	n.mu.Unlock()
	if db == nil {
		return true
	}
	paused, err := db.IsPaused(ctx, cluster, id)
	return err != nil || paused
}

func (n *Runtime) finishRejoin(ctx context.Context, w domain.ClusterDevice, reader persistence.Access) error {
	if !w.Admin {
		return errors.New("resume requires an administrator")
	}
	entries, err := n.database.DeviceParticipation(ctx, w.Cluster)
	if err != nil {
		return err
	}
	for _, join := range entries {
		e := join.Edit
		if e.Target != w.Fingerprint || e.Value != "joining" {
			continue
		}
		directory, err := n.WorkerDirectory(ctx)
		if err != nil {
			return err
		}
		service, changed, err := refreshJoinRoutes(e.Service, directory, e.Cluster)
		if err != nil {
			return err
		}
		if changed {
			e.Service = service
			e.Base++
			e.ID = commandID()
			updated, signErr := n.Personal.Propose(n.Keys, e)
			if signErr != nil {
				return signErr
			}
			err = n.database.SaveParticipation(ctx, updated, false)
			n.RequestSync()
			return err
		}
		c, err := n.openSavedWorker(ctx, w)
		if err != nil {
			return err
		}
		if c.Access.User != reader.User || c.Access.Device != reader.Device {
			return domain.ErrWorkerReviewChanged
		}
		if !c.Access.Admin || c.Access.Admission != "approved" {
			return httpapi.ErrDenied
		}
		// Explicitly requested control traffic is the only route to this pin during rejoin.
		err = syncParticipation(ctx, n.database, c)
		if err != nil {
			return err
		}
		e.Base++
		e.ID = "play-" + join.Edit.ID
		e.Value = "active"
		e.Service = join.Edit.ID
		play, err := n.Personal.Propose(n.Keys, e)
		if err != nil {
			return err
		}
		confirmed, err := c.Participation(ctx, &play)
		if err != nil {
			return err
		}
		for _, p := range confirmed {
			if p.Edit.Target == w.Fingerprint && p.Edit.ID == e.ID {
				err = n.database.SaveParticipation(ctx, p, false)
				n.RequestSync()
				return err
			}
		}
		return errors.New("resume superseded by another participation change")
	}
	return nil
}

// An interrupted join keeps all required pins, even when a peer is absent from this
// console. A signed pause may exempt a source; verified directory changes update routes.
func refreshJoinRoutes(service string, directory []domain.ClusterDevice, cluster string) (string, bool, error) {
	var peers []domain.InferencePeer
	err := json.Unmarshal([]byte(service), &peers)
	if err != nil {
		return service, false, err
	}
	updated := slices.Clone(peers)
	for _, w := range directory {
		if w.Cluster != cluster {
			continue
		}
		for i, peer := range updated {
			if peer.ID != w.Fingerprint {
				continue
			}
			if w.Paused {
				updated = slices.Delete(updated, i, i+1)
			} else if w.Address != "" {
				updated[i].Address = w.Address
			}
			break
		}
	}
	if slices.Equal(updated, peers) {
		return service, false, nil
	}
	raw, err := json.Marshal(updated)
	return string(raw), true, err
}

// Only the pending control may reach the paused worker. Ordinary synchronization
// stops until the administrator explicitly starts a rejoin.
func (n *Runtime) confirmPause(ctx context.Context, db *persistence.DB, w domain.ClusterDevice, user string) error {
	if !w.Admin || !w.ParticipationPending || w.AccessDenied || user != n.PlanningUser() {
		return nil
	}
	reads := n.beginWorkerReads()
	device := n.ChatTerminalDevice()
	p, err := db.PendingPause(ctx, w.Cluster, w.Fingerprint)
	if err != nil || p.Edit.ID == "" {
		return err
	}
	c, err := n.openWorkerPaths(ctx, w)
	if err != nil {
		return err
	}
	if c.Access.Cluster != w.Cluster || c.Access.Device != device || c.Access.User != user {
		return domain.ErrWorkerReviewChanged
	}
	if !c.Access.Admin || c.Access.Admission != "approved" {
		return httpapi.ErrDenied
	}
	n.mu.Lock()
	current := n.database == db && reads.controlCurrent(user, device, w.Fingerprint)
	n.mu.Unlock()
	if !current {
		return domain.ErrWorkerReviewChanged
	}
	latest, err := db.PendingPause(ctx, w.Cluster, w.Fingerprint)
	if err != nil || latest.Edit.ID != p.Edit.ID {
		return err
	}
	confirmed, err := c.Participation(ctx, &p)
	if err != nil {
		return err
	}
	for _, result := range confirmed {
		if result.Edit.Target != w.Fingerprint || result.Edit.Cluster != w.Cluster {
			continue
		}
		if !result.Valid() {
			return errors.New("invalid participation receipt")
		}
		if result.Edit.ID != p.Edit.ID {
			err = db.SaveParticipation(ctx, result, false)
			if err != nil {
				return err
			}
		}
		err = db.AcknowledgeParticipation(ctx, w.Fingerprint, result)
		n.notifyInventory()
		return err
	}
	return errors.New("worker pause acknowledgement missing")
}
