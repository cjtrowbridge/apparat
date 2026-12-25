// Compare signed reader snapshots over two independent mesh connections.
// Only the owner edits policy and compacts its task history.
package app

import (
	"errors"
	"fmt"
	"maps"
	"os"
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
		replacement, _, err := older.renewInventory(ctx, client)
		if replacement != nil || !errors.Is(err, domain.ErrWorkerSessionExpired) {
			t.Fatal("superseded inventory read renewed after withdrawal")
		}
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

// Recover policy ordering over a relay without using the lost device to sign.
// Only the fixture owner has a second installation. No live policy is changed.
func TestMeshOrderingRecovery(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	password := []byte("synthetic recovery fixture")
	owner := workspaceActor{person: identity.NewPersonal(root), device: fixtureDevice(t)}
	mustInference(t, owner.person.Create("Owner", password))
	bundle, err := os.ReadFile(filepath.Join(root, "user.json"))
	mustInference(t, err)
	recovered := identity.NewPersonal(t.TempDir())
	mustInference(t, recovered.Import(bundle, password))
	if recovered.Fingerprint() != owner.person.Fingerprint() {
		t.Fatal("restored a different policy owner")
	}
	second := fixtureDevice(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := workerFixture(t, owner.person, owner.device, provider.port)
	pin := target.peer.ID
	original := target.c
	paired, err := httpapi.OpenWorker(ctx, target.peer.Address, pin, recovered, second)
	mustInference(t, err)
	target.c = paired
	origin, relay := routeFixtureClients(t, recovered, second, provider.port, &target)
	option := func(n *Runtime, c *httpapi.WorkerClient, label string) domain.ClusterOption {
		t.Helper()
		v, e := c.Governance(ctx)
		mustInference(t, e)
		b := clusterPageBuilder{runtime: n, client: c, view: v, worker: domain.ClusterDevice{Fingerprint: pin, Host: "fixture"}, route: domain.ClusterRoute{Page: "sync", Worker: pin}}
		mustInference(t, b.settingsPage())
		if len(b.Options) != 1 || b.Options[0].Label != label || b.Options[0].Run == nil {
			t.Fatalf("wrong Synchronization choice, expected %s", label)
		}
		return b.Options[0]
	}
	lost := option(&Runtime{Personal: owner.person, Keys: owner.device}, original, "Enable worker ordering")
	recoverAction := option(origin, target.c, "Recover lost authority")
	competing := option(origin, target.c, "Recover lost authority")
	if recoverAction.Confirm == "" || lost.Confirm == "" {
		t.Fatal("unconfirmed authority change")
	}
	owner.device.Lock()
	owner.person.Lock()
	mustInference(t, recoverAction.Run(ctx, ""))
	relay.Keys.Lock()
	_, err = target.c.Governance(ctx)
	if err == nil {
		t.Fatal("reader still reached owner after losing relay")
	}
	mustInference(t, relay.Keys.Unlock(""))
	mustInference(t, recoverAction.Run(ctx, ""))
	err = competing.Run(ctx, "")
	if err == nil {
		t.Fatal("second recovery committed")
	}
	mustInference(t, owner.device.Unlock(""))
	mustInference(t, owner.person.Unlock(password))
	err = lost.Run(ctx, "")
	if err == nil {
		t.Fatal("superseded authority still ordered policy")
	}
	v, err := target.c.Governance(ctx)
	mustInference(t, err)
	if v.Authority != pin || v.Epoch != 1 || v.Head.Revision != 1 {
		t.Fatal("recovery did not commit exactly once")
	}
	option(origin, target.c, "Change interval")
	path := filepath.Join(t.TempDir(), "paired.db")
	syncReader := func() {
		t.Helper()
		db, e := persistence.Open(ctx, path)
		mustInference(t, e)
		defer func() {
			_ = db.Close()
		}()
		mustInference(t, db.Migrate(ctx))
		for range 2 {
			_, e = target.c.Sync(ctx, db)
			mustInference(t, e)
		}
		if v.Head.Revision == 1 {
			mustInference(t, db.SaveWorkerAccess(ctx, "target", target.peer.Address, pin, target.c.Access))
			local := &Runtime{Keys: second, Personal: recovered, database: db}
			d := local.meshDirectory(ctx, v.Cluster)
			if len(d.gui) == 0 || d.workers[pin] != target.peer.Address {
				t.Fatal("missing signed roster or target")
			}
			local.workerAccess = map[string]workerAccessState{recovered.Fingerprint() + "/" + pin: {denied: true}}
			d = local.meshDirectory(ctx, v.Cluster)
			if len(d.gui) != 0 || d.workers[pin] != target.peer.Address {
				t.Fatal("denied reader retained peers or lost the login pin")
			}
		}
		cursor, e := db.ReplicaPolicyCursor(ctx, pin, target.c.Access)
		mustInference(t, e)
		if cursor != v.Head {
			t.Fatal("paired device did not verify recovery chain", cursor.Revision, v.Head.Revision)
		}
	}
	syncReader()
	revoke := identity.PolicyEdit{ID: commandID(), Kind: "revoke_device", Target: original.Access.Device, Epoch: &v.Epoch, Base: v.Head.Revision, Cluster: v.Cluster}
	_, err = target.c.ChangePolicy(ctx, recovered, second, revoke, v.Head.Hash)
	mustInference(t, err)
	_, err = original.Governance(ctx)
	if err == nil {
		t.Fatal("lost device retained administrator access")
	}
	_, err = httpapi.OpenWorker(ctx, target.peer.Address, pin, owner.person, owner.device)
	if err == nil {
		t.Fatal("fresh login restored a revoked device")
	}
	v, err = target.c.Governance(ctx)
	mustInference(t, err)
	if v.Head.Revision != 2 || v.Epoch != 1 {
		t.Fatal("revocation lost recovery continuity")
	}
	syncReader()
	checkOwnerKeyBoundary(t, target, recovered, second, v)
}
