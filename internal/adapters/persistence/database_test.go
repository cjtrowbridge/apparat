// Verifies opens and initializes SQLite storage.
// Uses package-local contracts and Go standard-library types.
package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestOpenMigrateDiagnostics(t *testing.T) {
	db, err := Open(context.Background(), t.TempDir()+"/apparat.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	migration := Migration{Version: 1, Name: "devices", SQL: `CREATE TABLE devices(id TEXT PRIMARY KEY);`}
	{
		err := db.ApplyMigrations(context.Background(), []Migration{migration})
		if err != nil {
			t.Fatal(err)
		}
	}
	diag, err := db.Diagnostics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !diag.ForeignKeys || diag.MigrationCount != 1 {
		t.Fatalf("diag = %+v", diag)
	}
}

func TestMigrationChecksumMismatch(t *testing.T) {
	db, err := Open(context.Background(), t.TempDir()+"/apparat.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	{
		err := db.ApplyMigrations(context.Background(), []Migration{{Version: 1, Name: "one", SQL: `CREATE TABLE one(id TEXT);`}})
		if err != nil {
			t.Fatal(err)
		}
	}
	err = db.ApplyMigrations(context.Background(), []Migration{{Version: 1, Name: "one", SQL: `CREATE TABLE two(id TEXT);`}})
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum error, got %v", err)
	}
}

func TestModelScopeAndSessionIsolation(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, t.TempDir()+"/model.db")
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
	a := domain.ModelRef{Provider: "ollama", Name: "a", Digest: "a"}
	b := domain.ModelRef{Provider: "ollama", Name: "b", Digest: "b"}
	first, err := db.BindChatModel(ctx, "", "project-a", "old", a)
	if err != nil || first.Session != a || first.Default.Model.Valid() {
		t.Fatal(first, err)
	}
	id, err := domain.NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	edit := domain.ModelEdit{Project: "project-a", Session: "current", Default: true, Operation: id, Model: b}
	saved, err := db.SaveChatModel(ctx, "", edit)
	if err != nil || saved.Default.Model != b || saved.Session != b {
		t.Fatal(saved, err)
	}
	retry, err := db.SaveChatModel(ctx, "", edit)
	if err != nil || retry != saved {
		t.Fatal("lost acknowledgement", retry, err)
	}
	limit := 32768
	contextID, err := domain.NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	contextEdit := domain.ModelEdit{Project: "project-a", Session: "old", Default: true, ContextSize: &limit, Operation: contextID, Expected: saved.Default}
	updated, err := db.SaveChatModel(ctx, "", contextEdit)
	if err != nil || updated.Session != a || updated.Default.Model != b || updated.Default.ContextSize != limit {
		t.Fatal(updated, err)
	}
	for _, tc := range []struct {
		scope, project, session string
		want                    domain.ModelRef
	}{{"", "project-a", "new", b}, {"", "project-a", "old", a}, {"", "project-b", "new", a}, {"cluster", "", "new", a}} {
		got, err := db.BindChatModel(ctx, tc.scope, tc.project, tc.session, a)
		if err != nil || got.Session != tc.want || (got.Default.ContextSize == limit) != (tc.project == "project-a") {
			t.Fatal(tc, got, err)
		}
	}
	edit.Operation, err = domain.NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.SaveChatModel(ctx, "", edit)
	if !errors.Is(err, domain.ErrModelConflict) {
		t.Fatal("stale default overwrite", err)
	}
}

func TestCPUBaselineSurvivesConcurrentStartupAndRestart(t *testing.T) {
	ctx := t.Context()
	path := t.TempDir() + "/node.db"
	open := func() *DB {
		db, err := Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	a, b := open(), open()
	err := a.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	const want = 12345678.987654321
	measure := func() float64 {
		calls.Add(1)
		return want
	}
	read := func(db *DB) {
		rate, err := db.CPUBaseline(ctx, measure)
		if err != nil || rate != want {
			t.Errorf("baseline %g: %v", rate, err)
		}
	}
	var wg sync.WaitGroup
	for _, db := range []*DB{a, b} {
		wg.Go(func() {
			read(db)
		})
	}
	wg.Wait()
	_ = a.Close()
	_ = b.Close()
	c := open()
	defer func() {
		_ = c.Close()
	}()
	read(c)
	if calls.Load() != 1 {
		t.Fatal("benchmark runs", calls.Load())
	}
}

func TestGlobalLegacyModelBinding(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, t.TempDir()+"/legacy.db")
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
	legacy := domain.ModelRef{Provider: "ollama", Name: "fixture", Worker: "old-worker"}
	id, err := domain.NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	original, err := db.SaveChatModel(ctx, "cluster", domain.ModelEdit{Model: legacy, Default: true, Session: "old", Operation: id})
	if err != nil {
		t.Fatal(err)
	}
	one := domain.ModelOption{Model: domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "a"}, Fresh: true}
	two := one
	two.Model.Digest = "b"
	stale := one
	stale.Fresh = false
	for _, tc := range []struct {
		options []domain.ModelOption
		want    domain.ModelRef
	}{
		{[]domain.ModelOption{stale}, legacy},
		{[]domain.ModelOption{one, two}, legacy},
		{[]domain.ModelOption{one}, one.Model},
		{[]domain.ModelOption{two}, one.Model},
	} {
		got, err := db.BindChatModel(ctx, "cluster", "", "old", domain.ModelRef{}, tc.options...)
		if err != nil || got.Session != tc.want || got.Default != original.Default {
			t.Fatal(got, err)
		}
	}
}

func TestInterruptedWorkUpgrade(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, t.TempDir()+"/chat.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	err = db.ApplyMigrations(ctx, migrations[:36])
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, `
		INSERT INTO chat_packets(job,body) VALUES('lost','{"Project":"global/u","Session":"s","Turn":"t"}'),('done','{"Project":"p","Session":"other","Turn":"other"}');
		INSERT INTO inference_jobs(id,digest,body,state,output) VALUES
		('lost','d','{"User":"u","Pool":"Chat Pool"}','finished','{"finish":"indeterminate"}'),
		('replica','d','{"User":"u","Pool":"Chat Pool"}','finished','{"finish":"indeterminate"}'),
		('done','d','{"User":"u","Pool":"Project Pool"}','finished','{"finish":"stop"}');`)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		err = db.Migrate(ctx)
		if err != nil {
			t.Fatal(err)
		}
		work, err := db.ChatWork(ctx)
		if err != nil || len(work) != 1 || work[0].User != "u" || work[0].Project != "global/u" || work[0].Session != "s" || work[0].Turn != "t" || work[0].Pool != "Chat Pool" {
			t.Fatal("upgrade restored incorrect work", work, err)
		}
	}
}

func TestTransferReplicaAndMaintenance(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, t.TempDir()+"/worker.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	err = db.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	owner := strings.Repeat("a", 43)
	for _, rev := range []int64{1, 4, 2} {
		err = db.SaveTransferReplica(ctx, "user", owner, "laya:latest", domain.ModelSetup{Revision: rev})
		if err != nil {
			t.Fatal(err)
		}
	}
	if db.TransferReplica(ctx, "user", owner, "laya:latest").Revision != 4 || db.TransferReplica(ctx, "other", owner, "laya:latest").Revision != 0 {
		t.Fatal("replica went backwards or crossed accounts")
	}
	// The underscore in a fingerprint is literal, even on a case-sensitive
	// collision with another worker. A cluster replica has a separate scope.
	other := "_" + owner[1:]
	for _, scope := range []string{"user", "cluster"} {
		err = db.SaveTransferReplica(ctx, scope, other, "laya:latest", domain.ModelSetup{Revision: 5})
		if err != nil {
			t.Fatal(err)
		}
	}
	err = db.ForgetReplica(ctx, other, Access{User: "user", Device: "device"})
	if err != nil {
		t.Fatal(err)
	}
	if db.TransferReplica(ctx, "user", other, "laya:latest").Revision != 0 || db.TransferReplica(ctx, "user", owner, "laya:latest").Revision != 4 || db.TransferReplica(ctx, "cluster", other, "laya:latest").Revision != 5 {
		t.Fatal("denial cleared the wrong progress replica")
	}
	exec := func(stmt string) {
		_, e := db.sql.ExecContext(ctx, stmt)
		if e != nil {
			t.Fatal(e)
		}
	}
	check := func(want bool) {
		busy, e := db.OpenOwnership(ctx)
		if e != nil || busy != want {
			t.Fatalf("busy %t expected %t error %v", busy, want, e)
		}
	}
	exec("INSERT INTO worker_cluster(singleton,cluster,worker,owner_user,authority_device) VALUES(1,'c','executor','u','a')")
	claim := domain.InferenceClaim{Job: "job", Executor: "executor"}
	raw, err := json.Marshal(claim)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, `INSERT INTO inference_jobs(id,digest,body,state,claim) VALUES('job','digest','{}','finished',?)`, raw)
	if err != nil {
		t.Fatal(err)
	}
	check(true)
	exec("INSERT INTO deferred_results VALUES('job','peer')")
	exec("INSERT INTO device_participation VALUES('c','peer',1,'a',1,'{}')")
	check(true)
	exec("UPDATE inference_jobs SET active_delivered=1")
	check(false)
	exec("UPDATE device_participation SET paused=0")
	check(true)
	exec("DELETE FROM device_participation")
	check(true)
	roster := domain.InferenceRoster{Peers: []domain.InferencePeer{{ID: "peer"}}}
	stale := domain.InferenceClaim{Job: "job", Executor: "other"}
	err = db.InferenceDelivered(ctx, stale, roster)
	var retained bool
	countErr := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM deferred_results WHERE job='job' AND worker='peer')").Scan(&retained)
	if countErr != nil || !retained {
		t.Fatal("stale receipt lost pending replica", countErr)
	}
	check(true)
	if err == nil {
		t.Fatal("mismatched claim acknowledged deferred result")
	}
	for range 2 {
		err = db.InferenceDelivered(ctx, claim, roster)
		if err != nil {
			t.Fatal(err)
		}
		check(false)
	}
}

func checkDelayedInitialView(t *testing.T, db *DB, worker string, reader Access) {
	t.Helper()
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	signed, full, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	page := SyncPage{Snapshot: &signed}
	check(db.ForgetReplica(ctx, worker, reader))
	if db.ApplyReplica(ctx, worker, reader, SyncCursor{}, page) == nil {
		t.Fatal("late initial snapshot restored a withdrawn reader")
	}
	_, empty, err := db.LocalReplica(ctx, worker, reader)
	check(err)
	if empty.Revision != 0 {
		t.Fatal("withdrawn replica was visible")
	}
	check(db.ApplyReplica(ctx, worker, reader, empty, page))
	if db.ApplyReplica(ctx, worker, reader, full, page) == nil {
		t.Fatal("old request survived withdrawal at the same policy revision")
	}
}

func TestLegacyDisplayReceipt(t *testing.T) {
	ctx := t.Context()
	db := serviceDB(t)
	base := domain.DefaultPreferences()
	first := domain.DisplayEdit{ID: strings.Repeat("a", 32), Base: base, State: base}
	first.State.Font = 18
	raw, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, "INSERT INTO local_runtime VALUES('display_receipt',?,0)", string(raw))
	if err != nil {
		t.Fatal(err)
	}
	err = db.CheckDisplayEdit(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	err = db.SavePreferences(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	err = db.CheckDisplayEdit(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	err = db.ChangeDisplay(ctx, first)
	if !errors.Is(err, domain.ErrWindowConflict) {
		t.Fatal("lost prior receipt on direct preference save", err)
	}
}
