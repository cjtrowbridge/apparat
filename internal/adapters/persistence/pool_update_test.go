// Share a four-pool queue between priority and update admission checks.
// Keep update flags local to a disposable worker with two eligible executors.
package persistence

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func starterQueue(t *testing.T) (*DB, Access) {
	t.Helper()
	ctx := context.Background()
	db := serviceDB(t)
	a := Access{Cluster: "c", User: "u", Device: "d"}
	_, err := db.sql.ExecContext(ctx, `INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c','w','u','d');
	INSERT INTO cluster_users VALUES('c','u',X'00','approved',1);
	INSERT INTO cluster_devices_authorized(cluster,user_id,device_id,public_binding) VALUES('c','u','d',X'00')`)
	if err != nil {
		t.Fatal(err)
	}
	pools := domain.DefaultPools()
	for i := len(pools) - 1; i >= 0; i-- {
		name := pools[i].Name
		_, err = db.sql.ExecContext(ctx, "INSERT INTO cluster_pools VALUES('c',?)", name)
		if err != nil {
			t.Fatal(err)
		}
		for _, worker := range []string{"w", "other"} {
			_, err = db.sql.ExecContext(ctx, "INSERT INTO pool_services VALUES('c',?,?,?)", name, worker, HashService)
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, id := range []string{"a", "b"} {
			err = db.SubmitHash(ctx, a, name, id, id)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	_, err = db.sql.ExecContext(ctx, "INSERT INTO cluster_pools VALUES('c','Personal'); INSERT INTO pool_services VALUES('c','Personal','w','hash-text')")
	if err != nil {
		t.Fatal(err)
	}
	if db.SubmitHash(ctx, a, "Personal", "retired", "old") == nil {
		t.Fatal("retired pool admitted work")
	}
	return db, a
}

func TestPriorityClaimsAcrossPools(t *testing.T) {
	ctx := t.Context()
	db, _ := starterQueue(t)
	pools := domain.DefaultPools()
	now := time.Now()
	h, err := db.QueueHealth(ctx, now)
	if err != nil || h.Eligible != 8 || h.Running != 0 || h.OldestEligibleMS == 0 {
		t.Fatal(h, err)
	}
	type claim struct {
		task Task
		err  error
	}
	for _, pool := range pools {
		results := make(chan claim, 2)
		for _, worker := range []string{"w", "other"} {
			go func() {
				task, err := db.LeaseHash(ctx, "c", worker, now)
				results <- claim{task, err}
			}()
		}
		first, second := <-results, <-results
		if first.err != nil || second.err != nil || first.task.Pool != pool.Name || second.task.Pool != pool.Name || first.task.ID == second.task.ID {
			t.Fatal(first, second)
		}
	}
	h, err = db.QueueHealth(ctx, now.Add(2*time.Minute))
	if err != nil || h.Expired != 8 || h.Eligible != 0 {
		t.Fatal(h, err)
	}
}

func TestUpdateAcrossPools(t *testing.T) {
	ctx := t.Context()
	db, owner := starterQueue(t)
	now := time.Now()
	pools := domain.DefaultPools()
	for index, pool := range pools {
		err := db.FenceManagedUpdate(ctx)
		if err != nil {
			t.Fatal(pool.Name, err)
		}
		remaining := 2 * (len(pools) - index)
		health, err := db.QueueHealth(ctx, now)
		if err != nil || !health.Draining || health.Queued != remaining || health.Running != 0 {
			t.Fatal(pool.Name, health, err)
		}
		for _, p := range pools {
			err = db.SubmitHash(ctx, owner, p.Name, "a", "a")
			if err != nil || db.SubmitHash(ctx, owner, p.Name, "new", "new") == nil {
				t.Fatal("retry or admission during update", p.Name, err)
			}
		}
		for _, worker := range []string{"w", "other"} {
			_, err = db.LeaseHash(ctx, "c", worker, now)
			if !errors.Is(err, sql.ErrNoRows) {
				t.Fatal("lease during update", worker, err)
			}
		}
		err = db.ResumeManagedUpdate(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			task, err := db.LeaseHash(ctx, "c", "w", now)
			if err != nil || task.Pool != pool.Name || task.Fence != 1 {
				t.Fatal("resume", pool.Name, err)
			}
			if db.FenceManagedUpdate(ctx) == nil {
				t.Fatal("update crossed active pool", pool.Name)
			}
			artifact := fmt.Sprintf("%x\n", sha256.Sum256([]byte(task.Prompt)))
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(artifact)))
			err = db.CompleteHash(ctx, task, "w", digest, now)
			if err != nil {
				t.Fatal(pool.Name, err)
			}
		}
	}
	health, err := db.QueueHealth(ctx, now)
	if err != nil || health.Draining || health.Queued != 0 || health.Running != 0 || health.Expired != 0 {
		t.Fatal(health, err)
	}
	for _, pool := range pools {
		err = db.SubmitHash(ctx, owner, pool.Name, "new", "new")
		if err != nil {
			t.Fatal("admission after resume", pool.Name, err)
		}
	}
}

func TestHashRecoveryEligibility(t *testing.T) {
	ctx := t.Context()
	db, _ := starterQueue(t)
	now := time.Now()
	check := func(worker, want string) {
		t.Helper()
		cluster, err := db.PendingHashCluster(ctx, worker, now)
		if err != nil || cluster != want {
			t.Fatal(worker, cluster, err)
		}
	}
	check("other", "")
	check("w", "c")
	for _, change := range []string{
		"UPDATE cluster_users SET admin=0",
		"DELETE FROM pool_services WHERE worker='w'",
	} {
		_, err := db.sql.ExecContext(ctx, change)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.LeaseHash(ctx, "c", "w", now)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("stale recovery hint bypassed withdrawal", err)
		}
		_, err = db.sql.ExecContext(ctx, "UPDATE cluster_users SET admin=1")
		if err != nil {
			t.Fatal(err)
		}
	}
	check("w", "")
}

func TestLegacyUpdateRecovery(t *testing.T) {
	ctx := t.Context()
	db := serviceDB(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	flags := func(install, drain, manual string) {
		t.Helper()
		for key, want := range map[string]string{"installing": install, "drain_requested": drain, "manual": manual} {
			var got string
			check(db.sql.QueryRowContext(ctx, "SELECT coalesce((SELECT value FROM local_runtime WHERE key=?),'missing')", "worker_update_"+key).Scan(&got))
			if got != want {
				t.Fatalf("%s = %s, expected %s", key, got, want)
			}
		}
	}
	check(db.ResumeLegacyUpdate(ctx))
	flags("0", "missing", "missing")
	_, err := db.sql.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES('worker_update_installing','1',0),('worker_update_drain_requested','1',0)")
	check(err)
	check(db.ResumeLegacyUpdate(ctx))
	check(db.ResumeLegacyUpdate(ctx))
	flags("0", "1", "1")
	_, err = db.sql.ExecContext(ctx, "UPDATE local_runtime SET value='1' WHERE key='worker_update_installing'")
	check(err)
	db.SelectManagedUpdates()
	if db.ResumeLegacyUpdate(ctx) == nil {
		t.Fatal("managed worker ran legacy recovery")
	}
	check(db.ResumeManagedUpdate(ctx))
	flags("1", "1", "1")
}

// One signed selection drops two pools at once. A failed expiry must leave
// both assignments, every reader head and the signed command retryable.
func TestOwnerPoolWithdrawal(t *testing.T) {
	ctx := t.Context()
	db := serviceDB(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	device := identity.NewSession(t.TempDir())
	check(device.Install(nil, "", "plain", "", "", true))
	check(device.SetHostname("pool-editor"))
	person := identity.NewPersonal(t.TempDir())
	check(person.Create("Owner", []byte("fixture password")))
	key, err := identity.Generate()
	check(err)
	worker := identity.Fingerprint(key.Public)
	check(db.ConfirmOwner(ctx, worker, person.Fingerprint()))
	login, err := person.SignLogin(device, worker, identity.ClaimDigest("challenge"))
	check(err)
	a, err := db.Login(ctx, login)
	check(err)
	pools := []string{"Chat Pool", "Project Pool", "Research Pool"}
	for _, pool := range pools {
		_, err = db.sql.ExecContext(ctx, "INSERT INTO pool_services VALUES(?,?,?,?)", a.Cluster, pool, worker, HashService)
		check(err)
		for _, user := range []string{"one", "two"} {
			_, err = db.sql.ExecContext(ctx, `INSERT INTO pool_tasks VALUES(?,?,?,?,?,'',0,0,'running',1,?,100)`, a.Cluster, pool, user, user, DirectHash, user)
			check(err)
		}
	}
	check(db.loadQueueHeads(ctx))
	edit := identity.PolicyEdit{ID: "drop-two", Cluster: a.Cluster, Kind: "device_pools", Target: worker, Value: `["Research Pool"]`}
	proposal, err := person.Propose(device, edit)
	check(err)
	inspect := func(removed bool) {
		t.Helper()
		for _, pool := range pools {
			var assigned, active int
			check(db.sql.QueryRowContext(ctx, "SELECT count(*) FROM pool_services WHERE pool=?", pool).Scan(&assigned))
			check(db.sql.QueryRowContext(ctx, "SELECT count(*) FROM pool_tasks WHERE pool=? AND lease_until>0", pool).Scan(&active))
			want := 1
			if removed && pool != "Research Pool" {
				want = 0
			}
			if assigned != want || active != 2*want {
				t.Fatalf("assignment=%d active=%d in %s", assigned, active, pool)
			}
			for _, user := range []string{"one", "two"} {
				var head int64
				check(db.sql.QueryRowContext(ctx, "SELECT max(revision) FROM pool_queue_events WHERE pool=? AND creator=?", pool, user).Scan(&head))
				if db.queueHeads[queueView{a.Cluster, pool, user}] != head || (head > 2) != (want == 0) {
					t.Fatal("unexpected reader progress", pool, user, head)
				}
			}
		}
	}
	_, err = db.sql.ExecContext(ctx, `CREATE TRIGGER fail_expiry BEFORE UPDATE OF lease_until ON pool_tasks
 WHEN NEW.pool='Project Pool' BEGIN SELECT RAISE(ABORT,'expiry failed'); END`)
	check(err)
	_, err = db.CommitPolicy(ctx, proposal, device)
	if err == nil {
		t.Fatal("committed a partial withdrawal")
	}
	inspect(false)
	_, err = db.sql.ExecContext(ctx, "DROP TRIGGER fail_expiry")
	check(err)
	event, err := db.CommitPolicy(ctx, proposal, device)
	check(err)
	inspect(true)
	again, err := db.CommitPolicy(ctx, proposal, device)
	check(err)
	if event.Hash() != again.Hash() {
		t.Fatal("retry changed the policy receipt")
	}
	inspect(true)
}
