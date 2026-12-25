// Changes execution eligibility against the signed policy revision shown in the UI.
// Only the enrolled executor can acknowledge the new policy revision.
package app

import (
	"context"
	"errors"
	"slices"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func (n workerReads) configurePoolRow(row *domain.PoolDeviceRow, w domain.ClusterDevice, d domain.PoolDevice, pool string, reader persistence.Access, admin bool, v *persistence.GovernanceView) {
	if !d.PoolControls {
		row.Label += " · Update worker"
		return
	}
	enabled := !slices.Contains(d.DisabledPools, pool)
	row.PoolStatus = "disabled"
	desired, verb := "enabled", "Enable"
	if enabled {
		row.PoolStatus = "enabled"
		desired, verb = "disabled", "Disable"
	}
	if !admin || v == nil || v.Authority != w.Fingerprint && v.Authority != identity.Fingerprint(n.Keys.Public()) {
		return
	}
	edit := identity.PolicyEdit{Kind: "inference_pool", Target: d.ID, Pool: pool, Value: desired, ID: commandID(), Cluster: v.Cluster, Base: v.Head.Revision, Epoch: &v.Epoch}
	row.PoolToggle = domain.ClusterOption{Label: verb + " " + w.DisplayName() + " in " + pool, Run: func(ctx context.Context, _ string) error {
		current := func() bool {
			n.mu.Lock()
			defer n.mu.Unlock()
			return n.controlCurrent(reader.User, reader.Device, w.Fingerprint) &&
				n.database.WorkerReviewCurrent(ctx, w, reader.User, reader.Device, w.Fingerprint, w.Address)
		}
		if !current() {
			return domain.ErrWorkerReviewChanged
		}
		c, err := n.openSavedWorker(ctx, w)
		if err != nil {
			return n.syncFailure(ctx, w.Fingerprint, reader, err)
		}
		if c.Access.User != reader.User || c.Access.Device != reader.Device || !current() {
			return domain.ErrWorkerReviewChanged
		}
		if !c.Access.Admin || c.Access.Admission != "approved" {
			return n.syncFailure(ctx, w.Fingerprint, reader, httpapi.ErrDenied)
		}
		err = c.SetInferencePool(ctx, n.Personal, n.Keys, edit, v.Authority, v.Head.Hash)
		if err != nil {
			return n.syncFailure(ctx, w.Fingerprint, reader, err)
		}
		defer n.RequestSync()
		if !current() {
			return errors.New("worker accepted the pool change, reopen the pool to check the current policy")
		}
		_, err = c.Sync(ctx, n.database)
		return n.syncFailure(ctx, w.Fingerprint, reader, err)
	}}
}
