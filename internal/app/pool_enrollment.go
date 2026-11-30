// Changes execution eligibility against the signed policy revision shown in the UI.
// Only the enrolled executor can acknowledge the new policy revision.
package app

import (
	"context"
	"slices"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func (n *Runtime) configurePoolRow(row *domain.PoolDeviceRow, w domain.ClusterDevice, d domain.PoolDevice, pool string, admin bool, v *persistence.GovernanceView) {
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
		c, err := n.openSavedWorker(ctx, w)
		if err != nil {
			return err
		}
		err = c.SetInferencePool(ctx, n.Personal, n.Keys, edit, v.Authority, v.Head.Hash)
		if err != nil {
			return err
		}
		_, err = c.Sync(ctx, n.database)
		n.RequestSync()
		return err
	}}
}
