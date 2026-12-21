// Verify durable lease fences against a controlled owner clock.
// The queue also contains ordinary text to exercise legacy task isolation.
package persistence

import (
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
