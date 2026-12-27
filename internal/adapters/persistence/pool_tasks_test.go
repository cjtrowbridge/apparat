// Validates per-user queue views, re-leasing, active fencing and artifact references.
// Exercises the same production schema and transition methods used by a worker.
package persistence

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"testing"
	"time"
)

func TestHashTaskFencing(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, t.TempDir()+"/queue.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	err = db.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, `
	INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c','w','u','d');
	INSERT INTO cluster_users VALUES('c','u',X'00','approved',1),('c','friend',X'00','approved',0);
	INSERT INTO cluster_devices_authorized(cluster,user_id,device_id,public_binding) VALUES('c','u','d',X'00'),('c','friend','fd',X'00');
	INSERT INTO cluster_pools VALUES('c','p');
	INSERT INTO pool_services VALUES('c','p','w','hash-text');`)
	if err != nil {
		t.Fatal(err)
	}
	owner := Access{Cluster: "c", User: "u", Device: "d"}
	friend := Access{Cluster: "c", User: "friend", Device: "fd"}
	if db.SubmitHash(ctx, friend, "p", "unexpected", "") == nil {
		t.Fatal("friend submitted without grant")
	}
	err = db.SubmitHash(ctx, owner, "p", "id", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if db.SubmitHash(ctx, owner, "p", "id", "different") == nil {
		t.Fatal("duplicate submission changed prompt")
	}
	now := time.Now()
	first, err := db.LeaseHash(ctx, "c", "w", now)
	if err != nil {
		t.Fatal(err)
	}
	if db.FenceManagedUpdate(ctx) == nil {
		t.Fatal("active lease did not block update")
	}
	next := now.Add(2 * time.Minute)
	second, err := db.LeaseHash(ctx, "c", "w", next)
	if err != nil || second.Fence <= first.Fence {
		t.Fatal("expired job was not re-leased", err)
	}
	artifact := fmt.Sprintf("%x\n", sha256.Sum256([]byte("hello")))
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(artifact)))
	if db.CompleteHash(ctx, first, "w", hash, next) == nil || db.CompleteHash(ctx, second, "w", "invalid", next) == nil {
		t.Fatal("accepted stale or invalid result")
	}
	err = db.CompleteHash(ctx, second, "w", hash, next)
	if err != nil {
		t.Fatal(err)
	}
	got, err := db.ResultReference(ctx, owner, "p", "id")
	if err != nil || got != hash {
		t.Fatal("missing result", err)
	}
	_, err = db.ResultReference(ctx, friend, "p", "id")
	if err == nil {
		t.Fatal("result leaked to second user")
	}
	changes, err := db.QueueAfter(ctx, owner, "p", 0)
	if err != nil || len(changes) != 4 || changes[3].State != "succeeded" {
		t.Fatal("missing task history", err)
	}
	changes, err = db.QueueAfter(ctx, friend, "p", 0)
	if err == nil || len(changes) != 0 {
		t.Fatal("task history leaked", err)
	}

	err = db.CompleteHash(ctx, second, "w", hash, next)
	if err != nil {
		t.Fatal("exact result retry failed", err)
	}
	_, err = db.sql.ExecContext(ctx, "INSERT INTO pool_limits VALUES('c','p',1)")
	if err != nil {
		t.Fatal(err)
	}
	err = db.SubmitHash(ctx, owner, "p", "quota-test", "first")
	if err != nil {
		t.Fatal(err)
	}
	if db.SubmitHash(ctx, owner, "p", "too-many", "second") == nil {
		t.Fatal("pool quota exceeded")
	}
	err = db.FenceManagedUpdate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.LeaseHash(ctx, "c", "w", next)
	if err == nil {
		t.Fatal("managed update admitted a lease")
	}
	err = db.ResumeManagedUpdate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, "INSERT INTO local_runtime VALUES('worker_update_installing','1',0)")
	if err == nil {
		err = db.ResumeManagedUpdate(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
	err = db.SubmitHash(ctx, owner, "p", "quota-test", "first")
	if err != nil {
		t.Fatal("draining broke exact retry", err)
	}
	_, err = db.LeaseHash(ctx, "c", "w", next)
	if err == nil {
		t.Fatal("new lease during worker update")
	}
	err = db.loadQueueHeads(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, "ALTER TABLE pool_queue_events RENAME TO hidden_events")
	if err != nil {
		t.Fatal(err)
	}
	changes, err = db.QueueAfter(ctx, owner, "p", 5)
	if err != nil || len(changes) != 0 {
		t.Fatal("unchanged cursor read the event table", err)
	}

}

func TestLocalPoolTaskLatestVisibleState(t *testing.T) {
	db := serviceDB(t)
	ctx := context.Background()
	for _, row := range []struct{ worker, user, device, pool, body string }{
		{"w", "u", "d", "p", `{"ID":"one","State":"queued"}`},
		{"w", "u", "d", "p", `{"ID":"one","State":"succeeded"}`},
		{"w", "u", "d", "p", `{"ID":"two","State":"running"}`},
		{"w", "other", "d", "p", `{"ID":"hidden"}`},
		{"w", "u", "other", "p", `{"ID":"hidden"}`},
		{"other", "u", "d", "p", `{"ID":"hidden"}`},
		{"w", "u", "d", "other", `{"ID":"hidden"}`},
	} {
		_, err := db.sql.ExecContext(ctx, "INSERT INTO replica_queue SELECT ?,?,?,?,COUNT(*)+1,? FROM replica_queue", row.worker, row.user, row.device, row.pool, []byte(row.body))
		if err != nil {
			t.Fatal(err)
		}
	}
	rows, err := db.LocalPoolTasks(ctx, "w", Access{User: "u", Device: "d"}, "p")
	if err != nil || len(rows) != 2 {
		t.Fatalf("expected two visible tasks, got %v, %v", rows, err)
	}
	got := map[string]string{}
	for _, r := range rows {
		got[r.ID] = r.State
	}
	if got["one"] != "succeeded" || got["two"] != "running" {
		t.Fatal(got)
	}
}

func TestSignedCompletionAfterRestart(t *testing.T) {
	ctx := t.Context()
	path := t.TempDir() + "/queue.db"
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	open := func() *DB {
		t.Helper()
		db, err := Open(ctx, path)
		check(err)
		t.Cleanup(func() {
			check(db.Close())
		})
		check(db.Migrate(ctx))
		return db
	}
	keys := identity.NewSession(t.TempDir())
	check(keys.Install(nil, "", "plain", "", "", true))
	worker := identity.Fingerprint(keys.Public())
	db := open()
	_, err := db.sql.ExecContext(ctx, "INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c',?,'u','d')", worker)
	check(err)
	_, err = db.sql.ExecContext(ctx, `
	INSERT INTO cluster_users VALUES('c','u',X'00','approved',1);
	INSERT INTO cluster_devices_authorized(cluster,user_id,device_id,public_binding) VALUES('c','u','d',X'00');
	INSERT INTO cluster_pools VALUES('c','p');`)
	check(err)
	_, err = db.sql.ExecContext(ctx, "INSERT INTO pool_services VALUES('c','p',?,'hash-text')", worker)
	check(err)
	owner := Access{Cluster: "c", User: "u", Device: "d"}
	check(db.SubmitHash(ctx, owner, "p", "task", "fixture"))
	now := time.Now()
	task, err := db.LeaseHash(ctx, "c", worker, now)
	check(err)
	body := fmt.Sprintf("%x\n", sha256.Sum256([]byte("fixture")))
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	check(db.CommitResult(ctx, task, keys, digest, now))
	before, err := db.ResultReceipt(ctx, owner, "p", task.ID, digest)
	check(err)
	check(db.Close())

	db = open()
	later := now.Add(time.Hour)
	check(db.CommitResult(ctx, task, keys, digest, later))
	if db.CommitResult(ctx, task, keys, "other", later) == nil {
		t.Fatal("conflicting completion replaced the committed digest")
	}
	after, err := db.ResultReceipt(ctx, owner, "p", task.ID, digest)
	check(err)
	if !after.Valid(worker) || after.Fence != task.Fence || string(before.Signature) != string(after.Signature) {
		t.Fatal("recovered receipt changed")
	}
	history, err := db.QueueAfter(ctx, owner, "p", 0)
	check(err)
	if len(history) != 3 || history[2].State != "succeeded" {
		t.Fatal("replayed completion altered queue history")
	}
	cursor := history[2].Revision
	page, err := db.QueueAfter(ctx, owner, "p", cursor)
	check(err)
	if len(page) != 0 {
		t.Fatal("unchanged cursor replayed events")
	}
	db = verifyCompactedLease(t, db, open, &path, owner, keys, before, later)
	_, err = db.sql.ExecContext(ctx, "INSERT INTO revoked_devices VALUES('c','d')")
	check(err)
	db = restoreQueueOwner(t, db, &path, open)
	for _, after := range []int64{0, cursor} {
		page, err = db.QueueAfter(ctx, owner, "p", after)
		if err == nil || len(page) != 0 {
			t.Fatal("revoked reader retained access to queue")
		}
	}
	_, err = db.ResultReference(ctx, owner, "p", task.ID)
	if err == nil {
		t.Fatal("revoked reader retained result access")
	}
}

func TestQueueSnapshotWithdrawalDuringCatchup(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(ctx, t.TempDir()+"/replica.db")
	check(err)
	t.Cleanup(func() {
		check(db.Close())
	})
	check(db.Migrate(ctx))
	keys := identity.NewSession(t.TempDir())
	check(keys.Install(nil, "", "plain", "", "", true))
	worker := identity.Fingerprint(keys.Public())
	reader := Access{Cluster: "cluster", User: "user", Device: "phone"}
	snapshot := func(cursor SyncCursor, revision uint64, pools ...string) {
		t.Helper()
		v := Replica{Domain: "apparat/worker-replica/v1", Worker: worker, Cluster: reader.Cluster,
			User: reader.User, Device: reader.Device, Revision: revision, Pools: pools}
		raw, err := json.Marshal(v)
		check(err)
		sig, err := keys.Sign(raw)
		check(err)
		check(db.ApplyReplica(ctx, worker, reader, cursor, SyncPage{Snapshot: &SignedReplica{View: v, Key: keys.Public(), Signature: sig}}))
	}
	check(db.SaveWorkerAccess(ctx, "main", "127.0.0.1:1", worker, reader))
	check(db.SaveWorkerAccess(ctx, "other", "127.0.0.1:2", "other", reader))
	assertReader := func(device string, denied bool) {
		t.Helper()
		rows, e := db.WorkerSummaries(ctx, reader.User, device)
		check(e)
		if len(rows) != 2 || rows[0].Fingerprint != worker || rows[0].AccessDenied != denied || rows[1].AccessDenied {
			t.Fatal("denial must match only the withdrawn reader and worker", device, denied)
		}
	}
	assertReader(reader.Device, false)
	snapshot(SyncCursor{}, 1, "shared", "kept")
	_, before, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	// Both requests saw the same policy before either queue had a local cursor.
	first := SyncPage{Queues: map[string][]QueueChange{
		"shared": {{ID: "one", Revision: 5, State: "queued"}},
		"kept":   {{ID: "two", Revision: 6, State: "queued"}, {ID: "two", Revision: 9, State: "running"}},
	}}
	check(db.ApplyReplica(ctx, worker, reader, before, first))
	var retained int
	check(db.sql.QueryRowContext(ctx, "SELECT COUNT(*) FROM replica_queue WHERE pool='kept'").Scan(&retained))
	if retained != 1 {
		t.Fatal("superseded observation still present")
	}
	_, current, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	broken := SyncPage{Queues: map[string][]QueueChange{"kept": {{ID: "two", Revision: 10, State: "cancelled"}, {ID: "two", Revision: 8}}}}
	if db.ApplyReplica(ctx, worker, reader, current, broken) == nil {
		t.Fatal("committed partial page")
	}
	snapshot(before, 2, "kept")
	_, hidden, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	if len(hidden.Queues) != 1 || hidden.Queues["kept"] != 9 {
		t.Fatal("withdrawal did not prune the concurrently populated queue")
	}
	if db.ApplyReplica(ctx, worker, reader, before, first) == nil {
		t.Fatal("delayed queue page restored withdrawn data")
	}
	snapshot(hidden, 3, "shared", "kept")
	rows, err := db.LocalPoolTasks(ctx, worker, reader, "shared")
	check(err)
	if len(rows) != 0 {
		t.Fatal("re-grant revived cached tasks without fresh sync")
	}
	_, restored, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	check(db.ApplyReplica(ctx, worker, reader, restored, SyncPage{Queues: map[string][]QueueChange{
		"shared": {{ID: "one", Revision: 8, State: "succeeded"}},
	}}))
	rows, err = db.LocalPoolTasks(ctx, worker, reader, "shared")
	check(err)
	if len(rows) != 1 || rows[0].State != "succeeded" {
		t.Fatal("fresh task view missing after re-grant")
	}
	checkDelayedInitialView(t, db, worker, reader)
	assertReader(reader.Device, false)
	signed, _, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	check(db.ForgetReplica(ctx, worker, reader))
	assertReader(reader.Device, true)
	assertReader("other-device", false)
	assertReader("", false)
	_, empty, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	check(db.ApplyReplica(ctx, worker, reader, empty, SyncPage{Snapshot: &signed}))
	assertReader(reader.Device, false)
}

// A restored pool may contain multiple outstanding rows for one executor.
// Start at revision 63 and expire two leases in a single policy transaction.
func TestWithdrawalAcrossWindow(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(ctx, t.TempDir()+"/history.db")
	check(err)
	defer func() {
		check(db.Close())
	}()
	check(db.Migrate(ctx))
	tx, err := db.sql.BeginTx(ctx, nil)
	check(err)
	defer func() {
		_ = tx.Rollback()
	}()
	_, err = tx.ExecContext(ctx, `INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c','w','u','d');
 INSERT INTO cluster_pools VALUES('c','p');
 INSERT INTO pool_tasks VALUES('c','p','one','u',?1,'',0,0,'running',1,'executor',1),
 ('c','p','two','v',?1,'',0,0,'running',1,'executor',2)`, DirectHash)
	check(err)
	check(setQueueHistory(ctx, tx, identity.PolicyEdit{Cluster: "c", Target: "w", Pool: "p", Value: "1"}))
	for range 61 {
		_, err = tx.ExecContext(ctx, "UPDATE pool_tasks SET lease_until=lease_until+1 WHERE id='one'")
		check(err)
	}
	changed, err := expireDirectLeases(ctx, tx, identity.PolicyEdit{Cluster: "c", Pool: "p", Target: "executor", Service: DirectHash})
	check(err)
	if !changed {
		t.Fatal("neither lease expired")
	}
	var count, first, last int
	check(tx.QueryRowContext(ctx, "SELECT count(*),min(revision),max(revision) FROM pool_queue_events").Scan(&count, &first, &last))
	if count != 2 || first != 64 || last != 65 {
		t.Fatal("expected both latest revisions", count, first, last)
	}
}
