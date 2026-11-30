// Verifies signed directory upgrades across a GUI capability change.
// A cached view can have the current revision and still require refreshed fields.
package httpapi

import (
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"slices"
	"testing"
)

func checkPoolDirectoryUpgrade(t *testing.T, worker *identity.Session, other *WorkerClient, replicaDB *persistence.DB, cached persistence.SignedReplica, cursor persistence.SyncCursor) {
	t.Helper()
	ctx := t.Context()
	for i := range cached.View.Devices {
		cached.View.Devices[i].PoolControls = false
	}
	rawView, err := json.Marshal(cached.View)
	if err != nil {
		t.Fatal(err)
	}
	cached.Signature, err = worker.Sign(rawView)
	if err != nil {
		t.Fatal(err)
	}
	err = replicaDB.ApplyReplica(ctx, other.Worker, other.Access, cursor, persistence.SyncPage{Snapshot: &cached})
	if err != nil {
		t.Fatal(err)
	}
	_, err = other.Sync(ctx, replicaDB)
	if err != nil {
		t.Fatal(err)
	}
	cached, cursor, err = replicaDB.LocalReplica(ctx, other.Worker, other.Access)
	if err != nil || !slices.ContainsFunc(cached.View.Devices, func(d domain.PoolDevice) bool {
		return d.Worker && d.PoolControls
	}) {
		t.Fatal("same-revision cached pool controls were not repaired", err)
	}
}
