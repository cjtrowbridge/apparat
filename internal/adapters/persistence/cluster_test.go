// Verifies persists cluster device profiles, change records and cursors in SQLite.
// Dependencies: github.com/cjtrowbridge/apparat/internal/database.
package persistence

import (
	"context"
	"database/sql"
	"testing"
)

func TestDirectoryPersistsProfilesAndChanges(t *testing.T) {
	db, err := Open(context.Background(), t.TempDir()+"/apparat.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	dir := NewDirectory(db.sql)
	{
		err := dir.Init(context.Background())
		if err != nil {
			t.Fatal(err)
		}
	}
	profile := DeviceProfile{ID: "device-1", Signature: "sig", Roles: []string{"service-host"}, Capabilities: []Capability{{WorkloadClass: "text_generation", Runtime: "mock", Healthy: true}}, Reachable: true}
	{
		err := dir.PutDevice(context.Background(), profile)
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := dir.GetDevice(context.Background(), "device-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Capabilities[0].WorkloadClass != "text_generation" {
		t.Fatalf("profile = %+v", got)
	}
	changes, err := dir.ChangesAfter(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].DeviceID != "device-1" {
		t.Fatalf("changes = %+v", changes)
	}
}

func TestProfileAndChangeRollbackTogether(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, t.TempDir()+"/node.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	directory := NewDirectory(db.sql)
	err = directory.Init(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, "CREATE TRIGGER reject_change BEFORE INSERT ON cluster_changes BEGIN SELECT RAISE(ABORT,'full'); END")
	if err != nil {
		t.Fatal(err)
	}
	err = directory.PutDevice(ctx, DeviceProfile{ID: "one"})
	if err == nil {
		t.Fatal("expected failure recording change")
	}
	_, err = directory.GetDevice(ctx, "one")
	if err != sql.ErrNoRows {
		t.Fatalf("unexpected device after rollback: %v", err)
	}
}

func TestRouteWorkers(t *testing.T) {
	db := serviceDB(t)
	ctx := t.Context()
	exec := func(stmt string) {
		_, err := db.sql.ExecContext(ctx, stmt)
		if err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO claimed_workers(worker,cluster,owner,host,address) VALUES
 ('target','c','owner','one','endpoint'),('paused','c','owner','two','unused'),
 ('gone','c','owner','three','unused'),('elsewhere','other','owner','four','unused'),
 ('foreign','c','other','five','unused')`)
	exec(`INSERT INTO device_participation VALUES('c','paused',1,'p',1,'{}'),
 ('c','gone',1,'g',1,'{"Edit":{"Value":"retired"}}'),
 ('c','old',1,'o',1,'{"Edit":{"Value":"retired"}}'),
 ('other','peer',1,'r',1,'{"Edit":{"Value":"retired"}}')`)
	exec(`INSERT INTO worker_replicas VALUES
 ('target','owner','local',1,'{"View":{"Devices":[{"ID":"old"},{"ID":"peer","Host":"bridge"}]}}'),
 ('target','owner','remote',1,'{"View":{"Devices":[{"ID":"remote"}]}}')`)
	check := func() {
		t.Helper()
		rows, err := db.RouteWorkers(ctx, "owner", "local", "c")
		if err != nil || len(rows) != 1 || rows[0].Fingerprint != "target" || rows[0].Address != "endpoint" || len(rows[0].Roster) != 1 || rows[0].Roster[0].ID != "peer" || rows[0].Roster[0].Host != "bridge" {
			t.Fatal("unexpected route directory", err)
		}
	}
	check()
	exec(`UPDATE claimed_workers SET inventory='invalid' WHERE worker='target'`)
	check()
	rows, err := db.RouteWorkers(ctx, "owner", "unknown", "c")
	if err != nil || len(rows) != 1 || len(rows[0].Roster) != 0 {
		t.Fatal("unpaired device inherited a roster", err)
	}
	exec(`UPDATE worker_replicas SET body='invalid' WHERE device='local'`)
	rows, err = db.RouteWorkers(ctx, "owner", "local", "c")
	if err == nil || len(rows) != 0 {
		t.Fatal("corrupt route data accepted")
	}
}
