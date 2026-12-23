// Compare signed reader snapshots over two independent mesh connections.
// Only the owner edits policy and compacts its task history.
package app

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func checkDivergentQueues(t *testing.T, consoles []*Runtime, target inferenceFixture, pool string, role func(string), change func(identity.PolicyEdit), refresh func(*Runtime, bool)) {
	t.Helper()
	ctx := t.Context()
	pin := target.peer.ID
	reader := target.c.Access
	access := func(n *Runtime) persistence.Access {
		a := reader
		a.Device = identity.Fingerprint(n.Keys.Public())
		return a
	}
	read := func(n *Runtime, count int) map[string]persistence.QueueChange {
		t.Helper()
		rows, err := n.database.LocalPoolTasks(ctx, pin, access(n), pool)
		mustInference(t, err)
		if len(rows) != count {
			t.Fatalf("expected %d visible tasks, got %d", count, len(rows))
		}
		out := map[string]persistence.QueueChange{}
		for _, row := range rows {
			out[row.ID] = row
		}
		return out
	}
	role("admin")
	for _, n := range consoles {
		refresh(n, true)
		read(n, 64)
	}
	online, offline := consoles[0], consoles[1]
	snapshot, old, err := offline.database.LocalReplica(ctx, pin, access(offline))
	mustInference(t, err)
	before := read(offline, 64)
	for i := range 64 {
		mustInference(t, target.p.db.CancelTask(ctx, reader, pool, fmt.Sprint(i)))
	}
	change(identity.PolicyEdit{Kind: "pool_history", Pool: pool, Target: pin, Value: "1"})
	refresh(online, true)
	expected := read(online, 64)
	for id, row := range expected {
		if before[id].State != "queued" || row.State != "cancelled" || row.Revision <= before[id].Revision {
			t.Fatal("compaction lost the latest task state")
		}
	}
	if !maps.Equal(read(offline, 64), before) {
		t.Fatal("disconnected cache changed without reconciliation")
	}
	role("approved")
	for _, n := range consoles {
		refresh(n, false)
		read(n, 0)
		_, e := target.p.db.QueueAfter(ctx, access(n), pool, old.Queues[pool])
		if e == nil {
			t.Fatal("withdrawn cursor still readable")
		}
	}
	role("blocked")
	workers, err := offline.WorkerDirectory(ctx)
	mustInference(t, err)
	_, err = offline.syncOne(ctx, offline.database, workers[0], reader.User)
	if !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("blocked replica unexpectedly synchronized")
	}
	replay := func() {
		t.Helper()
		e := offline.database.ApplyReplica(ctx, pin, access(offline), old, persistence.SyncPage{Snapshot: &snapshot})
		if e == nil {
			t.Fatal("stale administrator snapshot accepted")
		}
	}
	replay()
	read(offline, 0)
	role("admin")
	for _, n := range consoles {
		refresh(n, true)
		if !maps.Equal(read(n, 64), expected) {
			t.Fatal("reader missed final tasks after reauthorization")
		}
	}
	replay()
	role("approved")
	for _, n := range consoles {
		refresh(n, false)
		read(n, 0)
	}
}

// Restore only a database in a new private directory. No cloned runtime
// starts or signs requests. The existing test client rechecks the owner.
func checkStaleReaderBackup(t *testing.T, source *persistence.DB, client *httpapi.WorkerClient, pool string, demote func()) {
	t.Helper()
	ctx := t.Context()
	file := filepath.Join(t.TempDir(), "admin.db")
	mustInference(t, source.Backup(ctx, file))
	worker, actor := client.Worker, client.Access
	before, cursor, err := source.LocalReplica(ctx, worker, actor)
	mustInference(t, err)
	if !before.View.Admin || cursor.Queues[pool] != 64 {
		t.Fatal("missing administrator and first task page")
	}
	demote()
	dest := filepath.Join(t.TempDir(), "offline.db")
	mustInference(t, persistence.RestoreBackup(ctx, file, dest))
	db, err := persistence.Open(ctx, dest)
	mustInference(t, err)
	defer func() {
		mustInference(t, db.Close())
	}()
	mustInference(t, db.Migrate(ctx))
	head, err := db.ReplicaPolicyCursor(ctx, worker, actor)
	mustInference(t, err)
	previous, err := source.ReplicaPolicyCursor(ctx, worker, actor)
	mustInference(t, err)
	restored, stored, err := db.LocalReplica(ctx, worker, actor)
	mustInference(t, err)
	rows, err := db.LocalPoolTasks(ctx, worker, actor, pool)
	mustInference(t, err)
	if !restored.View.Admin || stored.Revision != cursor.Revision || stored.Queues[pool] != 64 || len(rows) != 64 {
		t.Fatal("backup did not contain the stale administrator and queue")
	}
	if head != previous || head.Revision == 0 {
		t.Fatal("missing restored policy head", head.Revision)
	}
	// The old credential can request a downgrade but cannot continue as admin.
	_, err = client.Sync(ctx, db)
	if err == nil {
		t.Fatal("restored administrator session remained current")
	}
	after, current, err := db.LocalReplica(ctx, worker, actor)
	mustInference(t, err)
	if after.View.Admin || after.View.Governance != nil || current.Revision <= cursor.Revision {
		t.Fatal("restored administrator permissions survived reconciliation")
	}
	mustInference(t, db.Close())
	reopened, err := persistence.Open(ctx, dest)
	mustInference(t, err)
	db = reopened
	persisted, latest, err := db.LocalReplica(ctx, worker, actor)
	mustInference(t, err)
	if persisted.View.Admin || persisted.View.Governance != nil || latest.Revision != current.Revision {
		t.Fatal("restored replica lost its downgrade across restart")
	}
	remaining, err := db.LocalPoolTasks(ctx, worker, actor, pool)
	mustInference(t, err)
	head, err = db.ReplicaPolicyCursor(ctx, worker, actor)
	mustInference(t, err)
	if head.Revision != 0 || len(remaining) != 0 {
		t.Fatal("withdrawn queue or policy still present")
	}
	err = db.ApplyReplica(ctx, worker, actor, cursor, persistence.SyncPage{Snapshot: &before})
	if err == nil {
		t.Fatal("restored administrator snapshot replayed after downgrade")
	}
	mustInference(t, db.Integrity(ctx))
}

func pendingWorkerReads(consoles []*Runtime) map[*Runtime]workerReads {
	delayed := make(map[*Runtime]workerReads)
	for _, n := range consoles {
		delayed[n] = n.beginWorkerReads()
	}
	return delayed
}

func checkReadmission(t *testing.T, delayed workerReads, user, pin, tag string, row func(*Runtime) domain.ClusterDevice) {
	t.Helper()
	ctx := t.Context()
	n := delayed.Runtime
	key := user + "/" + pin
	old := domain.ModelSetup{ID: commandID(), Phase: "Downloading", Revision: 99}
	delayed.rememberStatus(ctx, user, pin, domain.InferenceStatus{Setups: map[string]domain.ModelSetup{tag: old}})
	delayed.rememberInventory(ctx, user, pin, domain.WorkerInventory{Observed: 90})
	delayed.inferenceOffline(key)
	got := row(n)
	if got.Inventory == nil || got.Inventory.Observed != 1 || got.Inference == nil || got.Inference.OfflineSince != 0 || got.Inference.Setups[tag].Revision != 7 {
		t.Error("pre-withdrawal reply changed the readmitted console")
	}
	if n.database.TransferReplica(ctx, user, pin, tag).Revision != 7 {
		t.Error("pre-withdrawal reply replaced durable progress")
	}
	n.peerInventory.Delete(key)
	got = row(n)
	if got.Inventory == nil || got.Inventory.Observed != 1 {
		t.Error("pre-withdrawal reply replaced durable inventory")
	}
}

func TestWorkerReadIsolation(t *testing.T) {
	n := &Runtime{}
	ctx := t.Context()
	a := persistence.Access{User: "reader", Device: "device", Cluster: "cluster", Admission: "approved"}
	const key = "reader/worker"
	before := n.beginWorkerReads()
	client := &httpapi.WorkerClient{Access: a, Worker: "worker"}
	before.recordPath(client, "Apparat mesh", time.Millisecond, 1)
	_ = before.syncFailure(ctx, "worker", a, httpapi.ErrDenied)
	if before.admitWorker(key) || before.refreshWorkerRole("worker", a) {
		t.Fatal("late login cleared a newer denial")
	}
	during := n.beginWorkerReads()
	recovery := n.beginWorkerReads()
	for page := range 2 {
		if !recovery.admitWorker(key) {
			t.Fatal("fresh sync lost access on page", page)
		}
	}
	for _, older := range []workerReads{before, during} {
		older.recordPath(client, "Apparat mesh", time.Millisecond, 2)
		older.inferenceOffline(key)
		_ = older.syncFailure(ctx, "worker", a, httpapi.ErrDenied)
		if older.admitWorker(key) {
			t.Fatal("outdated sync still current")
		}
	}
	client.Access.Admission = "pending"
	recovery.recordPath(client, "LAN", time.Millisecond, 0)
	_, leaked := n.workerPaths.Load(key)
	if leaked {
		t.Fatal("old or unapproved path visible after readmission")
	}
	_, stale := n.peerInference.Load(key)
	if stale || n.workerAccess[key].denied {
		t.Fatal("late failure replaced fresh state")
	}
	for _, other := range []string{"reader/other", "other/worker"} {
		before.inferenceOffline(other)
		_, ok := n.peerInference.Load(other)
		if !ok {
			t.Fatal("a different scope lost its in-flight observation")
		}
	}
	recovery.inferenceOffline(key)
	_, ok := n.peerInference.Load(key)
	if !ok {
		t.Fatal("fresh observations refused")
	}
}

func checkStaleRoster(t *testing.T, n *Runtime, owner inferenceFixture, views map[string]domain.InferenceRoster) {
	t.Helper()
	ctx := t.Context()
	rows, err := n.WorkerDirectory(ctx)
	mustInference(t, err)
	delayed := n.beginWorkerReads()
	_ = delayed.syncFailure(ctx, owner.peer.ID, owner.c.Access, httpapi.ErrDenied)
	_, err = n.syncOne(ctx, n.database, rows[0], owner.c.Access.User)
	mustInference(t, err)
	clients := map[string]*httpapi.WorkerClient{owner.peer.ID: owner.c}
	delayed.convergeMemberships(ctx, views, clients, rows)
	rows, err = n.WorkerDirectory(ctx)
	mustInference(t, err)
	if len(clients) != 1 || len(rows) != 1 || rows[0].AccessDenied {
		t.Fatal("delayed roster promoted a candidate across readmission")
	}
}
