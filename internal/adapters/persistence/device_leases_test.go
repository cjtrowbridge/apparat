// Verify durable lease fences against a controlled owner clock.
// The queue also contains ordinary text to exercise legacy task isolation.
package persistence

import (
	"database/sql"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestDeviceJobFencing(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	path := t.TempDir() + "/owner.db"
	open := func() *DB {
		d, err := Open(ctx, path)
		check(err)
		check(d.Migrate(ctx))
		return d
	}
	key := identity.NewSession(t.TempDir())
	check(key.Install(nil, "", "plain", "", "", true))
	ownerKey := identity.NewSession(t.TempDir())
	check(ownerKey.Install(nil, "", "plain", "", "", true))
	owner, worker := identity.Fingerprint(ownerKey.Public()), identity.Fingerprint(key.Public())
	db := open()
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := db.sql.ExecContext(ctx, q, args...)
		check(err)
	}
	exec("INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c',?,'u','d')", owner)
	exec(`INSERT INTO cluster_users VALUES('c','u',X'00','approved',1);
 INSERT INTO cluster_devices_authorized(cluster,user_id,device_id,public_binding) VALUES('c','u','d',X'00'),('c','u','d2',X'00');
 INSERT INTO cluster_pools VALUES('c','p');`)
	exec("INSERT INTO pool_services VALUES('c','p',?,'hash-text'),('c','p',?,?)", owner, worker, DirectHash)
	a := Access{Cluster: "c", User: "u", Device: "d"}
	now := time.Now()
	id := func() string {
		v, err := domain.NewID(now, nil)
		check(err)
		return v
	}
	j := DeviceJob{1, id(), "c", owner, "p", worker, DirectHash, "example"}
	check(db.SubmitHash(ctx, a, "p", "legacy", "plain text"))
	check(db.SubmitDeviceJob(ctx, a, j))
	other := a
	other.Device = "d2"
	_, err := db.DeviceJobStatus(ctx, other, owner, j.ID, true)
	if err == nil {
		t.Fatal("wrong device cancelled job")
	}
	poll := id()
	l, err := db.ClaimDeviceJob(ctx, owner, worker, "p", poll, now)
	check(err)
	r, err := l.Execute(key)
	check(err)
	check(db.Close())
	db = open()
	defer func() {
		check(db.Close())
	}()
	replay, err := db.ClaimDeviceJob(ctx, owner, worker, "p", poll, now)
	check(err)
	if replay != l {
		t.Fatal("restart lost lease")
	}
	now = now.Add(time.Minute)
	update := func() error {
		return db.UpdateDeviceLease(ctx, owner, worker, "p", l.Lease, l.Fence, 0, &r, now)
	}
	if update() == nil {
		t.Fatal("expired result accepted")
	}
	fresh, err := db.ClaimDeviceJob(ctx, owner, worker, "p", id(), now)
	check(err)
	if fresh.Fence != 2 || update() == nil || db.UpdateDeviceLease(ctx, owner, worker, "p", l.Lease, l.Fence, fresh.Until, nil, now) == nil {
		t.Fatal("old lease survived reassignment")
	}
	l = fresh
	r, err = l.Execute(key)
	check(err)
	_, err = db.DeviceJobStatus(ctx, a, owner, j.ID, true)
	check(err)
	if update() == nil {
		t.Fatal("cancelled job accepted completion")
	}
	j.ID = id()
	check(db.SubmitDeviceJob(ctx, a, j))
	l, err = db.ClaimDeviceJob(ctx, owner, worker, "p", id(), now)
	check(err)
	r, err = l.Execute(key)
	check(err)
	exec("UPDATE cluster_users SET admin=0")
	if update() == nil {
		t.Fatal("lost requester permission ignored")
	}
	exec("UPDATE cluster_users SET admin=1")
	check(update())
	check(update())
	exec("UPDATE pool_task_artifacts SET receipt=X'00'")
	_, err = db.DeviceJobStatus(ctx, a, owner, j.ID, false)
	if err == nil {
		t.Fatal("corrupt receipt accepted")
	}
}

func TestDeviceJobContention(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := Open(ctx, t.TempDir()+"/contention.db")
	check(err)
	defer func() {
		check(db.Close())
	}()
	check(db.Migrate(ctx))
	keys := identity.NewSession(t.TempDir())
	check(keys.Install(nil, "", "plain", "", "", true))
	worker := identity.Fingerprint(keys.Public())
	owner := identity.ClaimDigest("owner")
	exec := func(q string, args ...any) {
		t.Helper()
		_, err := db.sql.ExecContext(ctx, q, args...)
		check(err)
	}
	exec("INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c',?,'u','d')", owner)
	exec(`INSERT INTO cluster_users VALUES('c','u',X'00','approved',1),('c','v',X'00','approved',0);
 INSERT INTO cluster_devices_authorized(cluster,user_id,device_id,public_binding) VALUES('c','u','d',X'00'),('c','v','phone',X'00');
 INSERT INTO cluster_pools VALUES('c','p');
 INSERT INTO pool_grants VALUES('c','p','v','hash-text');`)
	exec("INSERT INTO pool_services VALUES('c','p',?,'hash-text'),('c','p',?,?)", owner, worker, DirectHash)
	a := Access{Cluster: "c", User: "u", Device: "d"}
	b := Access{Cluster: "c", User: "v", Device: "phone"}
	now := time.Now()
	next := func() string {
		id, e := domain.NewID(now, nil)
		check(e)
		return id
	}
	j := DeviceJob{1, next(), "c", owner, "p", worker, DirectHash, "fixture"}
	if db.SubmitDeviceJob(ctx, b, j) == nil {
		t.Fatal("ordinary hash permission enabled delegation")
	}
	exec("INSERT INTO pool_grants VALUES('c','p','v',?)", DirectHash)
	submits := make(chan error, 12)
	for range cap(submits) {
		go func() {
			submits <- db.SubmitDeviceJob(ctx, b, j)
		}()
	}
	for range cap(submits) {
		check(<-submits)
	}
	_, err = db.DeviceJobStatus(ctx, a, owner, j.ID, false)
	if err == nil {
		t.Fatal("administrator retrieved another user's job")
	}
	events, err := db.QueueAfter(ctx, a, "p", 0)
	check(err)
	if len(events) != 0 {
		t.Fatal("reader saw another user's events")
	}
	type reply struct {
		l   DeviceLease
		err error
	}
	polls := make(chan reply, 12)
	for range cap(polls) {
		poll := next()
		go func() {
			l, e := db.ClaimDeviceJob(ctx, owner, worker, "p", poll, now)
			polls <- reply{l, e}
		}()
	}
	var winner DeviceLease
	for range cap(polls) {
		r := <-polls
		if errors.Is(r.err, sql.ErrNoRows) {
			continue
		}
		check(r.err)
		if winner.Lease != "" {
			t.Fatal("multiple leases won")
		}
		winner = r.l
	}
	result, err := winner.Execute(keys)
	check(err)
	complete := func() error {
		return db.UpdateDeviceLease(ctx, owner, worker, "p", winner.Lease, winner.Fence, 0, &result, now)
	}
	exec("INSERT INTO revoked_devices VALUES('c','phone')")
	if complete() == nil {
		t.Fatal("revoked requester retained authority")
	}
	exec("DELETE FROM revoked_devices WHERE device='phone'")
	cancelled := make(chan error, 1)
	go func() {
		_, e := db.DeviceJobStatus(ctx, b, owner, j.ID, true)
		cancelled <- e
	}()
	done := complete()
	stopped := <-cancelled
	if (done == nil) == (stopped == nil) {
		t.Fatal("expected exactly one terminal mutation")
	}
	status, err := db.DeviceJobStatus(ctx, b, owner, j.ID, false)
	check(err)
	events, err = db.QueueAfter(ctx, b, "p", 0)
	check(err)
	if len(events) != 3 || events[2].State != status.State || status.Fence != 1 || (done == nil) != (status.State == "succeeded") {
		t.Fatal("duplicate or inconsistent owner transitions")
	}
}

// Reopen after more than one page of transitions. Retention must preserve
// the latest state and each reader's own high water mark independently.
func TestQueueHistoryWindow(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	path := t.TempDir() + "/history.db"
	open := func() *DB {
		db, err := Open(ctx, path)
		check(err)
		check(db.Migrate(ctx))
		return db
	}
	db := open()
	_, err := db.sql.ExecContext(ctx, `INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c','owner','u','d');
 INSERT INTO cluster_users VALUES('c','u',X'00','approved',1),('c','v',X'00','approved',1);
 INSERT INTO cluster_devices_authorized(cluster,user_id,device_id,public_binding) VALUES('c','u','d',X'00'),('c','v','phone',X'00');
 INSERT INTO cluster_pools VALUES('c','p');
 INSERT INTO pool_services VALUES('c','p','owner','hash-text');`)
	check(err)
	a := Access{Cluster: "c", User: "u", Device: "d"}
	b := Access{Cluster: "c", User: "v", Device: "phone"}
	set := func(value string) error {
		tx, e := db.sql.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		defer func() {
			_ = tx.Rollback()
		}()
		e = setQueueHistory(ctx, tx, identity.PolicyEdit{Cluster: "c", Target: "owner", Pool: "p", Value: value})
		if e != nil {
			return e
		}
		return tx.Commit()
	}
	for _, bad := range []string{"-1", "65537", "", "7.5"} {
		if set(bad) == nil {
			t.Fatal("invalid retention policy accepted")
		}
	}
	check(db.SubmitHash(ctx, b, "p", "first", "fixture"))
	check(db.CancelTask(ctx, b, "p", "first"))
	check(set("4"))
	for i := range 31 {
		id := strconv.Itoa(i)
		check(db.SubmitHash(ctx, a, "p", id, "fixture"))
		check(db.CancelTask(ctx, a, "p", id))
	}
	check(db.Close())
	db = open()
	defer func() {
		check(db.Close())
	}()
	changes, err := db.QueueAfter(ctx, b, "p", 1)
	check(err)
	if len(changes) != 1 || changes[0].Revision != 2 || changes[0].State != "cancelled" {
		t.Fatal("quiet reader lost final observation")
	}
	changes, err = db.QueueAfter(ctx, a, "p", 0)
	check(err)
	if len(changes) != 33 || changes[0].Revision != 4 || changes[29].Revision != 61 || changes[32].Revision != 64 {
		t.Fatal("wrong retention window")
	}
	check(set("0"))
	check(db.SubmitHash(ctx, b, "p", "second", "fixture"))
	check(db.CancelTask(ctx, b, "p", "second"))
	changes, err = db.QueueAfter(ctx, b, "p", 2)
	check(err)
	if len(changes) != 2 || changes[0].Revision != 65 || changes[1].Revision != 66 {
		t.Fatal("revision sequence changed")
	}
}

func verifyCompactedLease(t *testing.T, db *DB, open func() *DB, path *string, owner Access, keys *identity.Session, before ResultReceipt, now time.Time) *DB {
	t.Helper()
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	worker := identity.Fingerprint(keys.Public())
	check(db.SubmitHash(ctx, owner, "p", "live", "fixture"))
	active, err := db.LeaseHash(ctx, "c", worker, now)
	check(err)
	tx, err := db.sql.BeginTx(ctx, nil)
	check(err)
	defer func() {
		_ = tx.Rollback()
	}()
	check(setQueueHistory(ctx, tx, identity.PolicyEdit{Cluster: "c", Target: worker, Pool: "p", Value: "1"}))
	check(tx.Commit())
	check(db.Close())
	db = open()
	db = restoreQueueOwner(t, db, path, open)
	var rows int
	check(db.sql.QueryRowContext(ctx, "SELECT count(*) FROM pool_queue_events").Scan(&rows))
	if rows != 2 {
		t.Fatal("compaction must keep one current row per task", rows)
	}
	reference, err := db.ResultReference(ctx, owner, "p", before.Task)
	check(err)
	recovered, err := db.ResultReceipt(ctx, owner, "p", before.Task, reference)
	check(err)
	if reference != before.Digest || !recovered.Valid(worker) || string(recovered.Signature) != string(before.Signature) {
		t.Fatal("compaction changed a completed result")
	}
	_, err = db.LeaseHash(ctx, "c", worker, now.Add(59*time.Second))
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("compaction released an active lease", err)
	}
	later := now.Add(time.Minute)
	next, err := db.LeaseHash(ctx, "c", worker, later)
	check(err)
	if next.ID != active.ID || next.Fence != active.Fence+1 || db.CommitResult(ctx, active, keys, reference, later) == nil {
		t.Fatal("compaction lost the lease fence")
	}
	check(db.CancelTask(ctx, owner, "p", next.ID))
	for _, a := range []struct {
		task    Task
		outcome string
	}{{active, "expired"}, {next, "cancelled"}} {
		var outcome string
		check(db.sql.QueryRowContext(ctx, "SELECT outcome FROM pool_task_attempts WHERE task=? AND fence=?", a.task.ID, a.task.Fence).Scan(&outcome))
		if outcome != a.outcome {
			t.Fatal("wrong retained attempt", outcome)
		}
	}
	check(db.sql.QueryRowContext(ctx, "SELECT count(*) FROM pool_task_attempts WHERE outcome='succeeded'").Scan(&rows))
	if rows != 1 {
		t.Fatal("original successful attempt missing or duplicated")
	}
	return db
}

// Switch the disposable owner only after the last committed state was
// snapshotted and the original writer stopped. No external service runs.
func restoreQueueOwner(t *testing.T, db *DB, path *string, open func() *DB) *DB {
	t.Helper()
	ctx := t.Context()
	snapshot := t.TempDir() + "/queue-backup.db"
	err := db.Backup(ctx, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	*path = t.TempDir() + "/restored.db"
	err = RestoreBackup(ctx, snapshot, *path)
	if err != nil {
		t.Fatal(err)
	}
	return open()
}
