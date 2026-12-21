// Verifies signed directory upgrades across a GUI capability change.
// A cached view can have the current revision and still require refreshed fields.
package httpapi

import (
	"encoding/json"
	"fmt"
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
	cached, _, err = replicaDB.LocalReplica(ctx, other.Worker, other.Access)
	if err != nil || !slices.ContainsFunc(cached.View.Devices, func(d domain.PoolDevice) bool {
		return d.Worker && d.PoolControls
	}) {
		t.Fatal("same-revision cached pool controls were not repaired", err)
	}
}

// Only the temporary TestPinnedWorkerClaim owner is compacted. Keep the
// highest revision of each task, including tasks whose first event was lost.
func checkQueueCatchup(t *testing.T, c *WorkerClient, owner *persistence.DB, cached persistence.SignedReplica, person *identity.Personal, phone *identity.Session, head *persistence.PolicyCursor) {
	t.Helper()
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const pool = "interactive"
	// An offline installation holds only the first event for the approved pool.
	replicaPath := t.TempDir() + "/offline.db"
	open := func() *persistence.DB {
		db, err := persistence.Open(ctx, replicaPath)
		check(err)
		check(db.Migrate(ctx))
		return db
	}
	replica := open()
	t.Cleanup(func() {
		check(replica.Close())
	})
	check(replica.ApplyReplica(ctx, c.Worker, c.Access, persistence.SyncCursor{}, persistence.SyncPage{Snapshot: &cached}))
	initial, err := owner.QueueAfter(ctx, c.Access, pool, 0)
	check(err)
	if len(initial) != 3 {
		t.Fatal("missing original task transitions")
	}
	check(replica.ApplyReplica(ctx, c.Worker, c.Access, persistence.SyncCursor{Revision: cached.View.Revision},
		persistence.SyncPage{Queues: map[string][]persistence.QueueChange{pool: initial[:1]}}))
	_, start, err := replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	if start.Queues[pool] != 1 {
		t.Fatal("wrong initial cursor")
	}
	for i := range 65 {
		id := fmt.Sprintf("past-%d", i)
		check(owner.SubmitHash(ctx, c.Access, pool, id, "fixture"))
		check(owner.CancelTask(ctx, c.Access, pool, id))
	}
	edit := identity.PolicyEdit{Kind: "pool_history", ID: "retain", Cluster: c.Access.Cluster, Pool: pool, Target: c.Worker, Value: "1", Base: head.Revision}
	event, err := c.ChangePolicy(ctx, person, phone, edit, head.Hash)
	check(err)
	*head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	// Refresh the signed policy first. The missing transition must not
	// invalidate the disconnected reader's previously confirmed cursor.
	_, err = c.Sync(ctx, replica)
	check(err)
	_, start, err = replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	if start.Queues[pool] != 1 || start.Revision <= cached.View.Revision || !c.queuePages {
		t.Fatal("history change lost the offline cursor")
	}
	var page persistence.SyncPage
	check(c.call(ctx, "POST", "/v1/sync", start, &page))
	check(verifyQueuePage(cached.Key, c.Access, start, page))
	if len(page.Queues[pool]) != 64 || page.Queues[pool][0].Revision != 3 {
		t.Fatal("unexpected first retained page")
	}
	wrong := c.Access
	wrong.Device = "different"
	if verifyQueuePage(cached.Key, wrong, start, page) == nil {
		t.Fatal("page accepted for another device")
	}
	replayed := start
	replayed.Queues = map[string]int64{pool: 0}
	if verifyQueuePage(cached.Key, c.Access, replayed, page) == nil {
		t.Fatal("wrong starting cursor accepted")
	}
	unsigned := page
	unsigned.QueueSignature = nil
	if verifyQueuePage(cached.Key, c.Access, start, unsigned) == nil {
		t.Fatal("missing signature accepted")
	}
	page.Queues[pool][0].State = "running"
	if verifyQueuePage(cached.Key, c.Access, start, page) == nil {
		t.Fatal("modified page accepted")
	}
	seconds, err := c.Sync(ctx, replica)
	check(err)
	if seconds != 0 {
		t.Fatal("full page did not request catch-up")
	}
	check(replica.Close())
	replica = open()
	_, partial, err := replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	if partial.Queues[pool] != 129 {
		t.Fatal("partial page cursor")
	}
	_, err = c.Sync(ctx, replica)
	check(err)
	_, final, err := replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	rows, err := replica.LocalPoolTasks(ctx, c.Worker, c.Access, pool)
	check(err)
	if final.Queues[pool] != 133 || len(rows) != 66 {
		t.Fatal("missing task after compaction", len(rows))
	}
	for _, row := range rows {
		if row.ID == "sync-test" && row.State != "succeeded" || row.ID != "sync-test" && row.State != "cancelled" {
			t.Fatal("incorrect restored state")
		}
	}
	legacy := *c
	legacy.queuePages = false
	var old persistence.SyncPage
	check(legacy.call(ctx, "POST", "/v1/sync", start, &old))
	if len(old.QueueSignature) != 0 || len(old.Queues[pool]) != 64 {
		t.Fatal("legacy response changed")
	}
}
