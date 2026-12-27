// Verifies transactional services, stale-probe fencing and backup recovery.
// All SQLite integration state is confined to disposable test roots.
package persistence

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"os"
	"path/filepath"
	"testing"
)

func serviceDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	{
		err = db.Migrate(context.Background())
		if err != nil {
			t.Fatal(err)
		}
	}
	return db
}
func TestServiceTransactionsFenceStaleResults(t *testing.T) {
	db := serviceDB(t)
	ctx := context.Background()
	id := "00000000010000000000000000"
	service := domain.Service{ID: id, Name: "first", Driver: "mock-text", Enabled: true, Revision: 1}
	{
		err := db.SaveService(ctx, service, 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	observation := domain.Observation{ServiceID: id, Revision: 1, At: 2, Healthy: true, Capabilities: []domain.Capability{{ID: id, ServiceID: id, Workload: "text_generation"}}}
	{
		err := db.Observe(ctx, observation)
		if err != nil {
			t.Fatal(err)
		}
	}
	service.Enabled = false
	service.Revision = 2
	{
		err := db.SaveService(ctx, service, 1)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		err := db.Observe(ctx, observation)
		if !errors.Is(err, domain.ErrConflict) {
			t.Fatal("stale accepted", err)
		}
	}
	list, err := db.Services(ctx)
	if err != nil || len(list) != 1 || list[0].Health != "disabled" || len(list[0].Capabilities) != 0 {
		t.Fatal(list, err)
	}
	{
		err = db.RemoveService(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		err = db.Observe(ctx, observation)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
	}
}
func TestBackupRestoreAndCorruption(t *testing.T) {
	db := serviceDB(t)
	ctx := context.Background()
	source := filepath.Join(t.TempDir(), "backup.db")
	{
		err := db.Backup(ctx, source)
		if err != nil {
			t.Fatal(err)
		}
	}
	restored := filepath.Join(t.TempDir(), "restore.db")
	{
		err := RestoreBackup(ctx, source, restored)
		if err != nil {
			t.Fatal(err)
		}
	}
	if RestoreBackup(ctx, source, restored) == nil {
		t.Fatal("overwrote existing destination")
	}
	{
		err := os.WriteFile(source, []byte("corrupt"), 0600)
		if err != nil {
			t.Fatal(err)
		}
	}
	if RestoreBackup(ctx, source, filepath.Join(t.TempDir(), "restore.db")) == nil {
		t.Fatal("corruption accepted")
	}
}
func TestSpokenChoicesUpgrade(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "prefs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	err = db.ApplyMigrations(ctx, migrations[:7])
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.sql.ExecContext(ctx, "INSERT INTO preferences VALUES(1,'Dark',18,125,'settings',1,'bottom')")
	if err != nil {
		t.Fatal(err)
	}
	err = db.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p, err := db.Preferences(ctx)
	if err != nil || p.SpokenChoices || p.Font != 18 || p.Placement != "bottom" {
		t.Fatal(p, err)
	}
	p.SpokenChoices = true
	err = db.SavePreferences(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := db.Preferences(ctx)
	if err != nil || saved != p {
		t.Fatal(saved, err)
	}
}

func TestMigrationRollbackAndReplayErrors(t *testing.T) {
	db := serviceDB(t)
	ctx := context.Background()
	broken := Migration{Version: migrations[len(migrations)-1].Version + 1, Name: "broken", SQL: "CREATE TABLE rollback_probe(id TEXT); INVALID SQL;"}
	catalog := append(migrations[:len(migrations):len(migrations)], broken)
	err := db.ApplyMigrations(ctx, catalog)
	if err == nil {
		t.Fatal("invalid migration accepted")
	}
	var count int
	err = db.sql.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name='rollback_probe'").Scan(&count)
	if err != nil || count != 0 {
		t.Fatal("migration not rolled back", count, err)
	}
	store := NewMessages(db.sql, 5)
	seen, err := store.Seen(ctx, "message")
	if seen || err != nil {
		t.Fatal(seen, err)
	}
	seen, err = store.Seen(ctx, "message")
	if !seen || err != nil {
		t.Fatal(seen, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	seen, err = store.Seen(cancelled, "another")
	if seen || !errors.Is(err, context.Canceled) {
		t.Fatal("storage error mistaken for replay", seen, err)
	}
}

func TestBackupPreservesExistingMetadata(t *testing.T) {
	db := serviceDB(t)
	path := filepath.Join(t.TempDir(), "backup.db")
	{
		err := os.WriteFile(path+".json", []byte("existing"), 0600)
		if err != nil {
			t.Fatal(err)
		}
	}
	if db.Backup(context.Background(), path) == nil {
		t.Fatal("overwrote metadata")
	}
	data, err := os.ReadFile(path + ".json")
	if err != nil || string(data) != "existing" {
		t.Fatal(string(data), err)
	}
	{
		_, err = os.Stat(path)
		if !os.IsNotExist(err) {
			t.Fatal("partial snapshot remains", err)
		}
	}
}

func TestForeignKeysAndBusyClassification(t *testing.T) {
	db := serviceDB(t)
	ctx := context.Background()
	_, err := db.sql.ExecContext(ctx, `INSERT INTO service_capabilities VALUES('missing','id','text_generation')`)
	if err == nil || Retryable(err) {
		t.Fatal("foreign key failure misclassified", err)
	}
	if Retryable(context.Canceled) {
		t.Fatal("cancellation retryable")
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = db.sql.ExecContext(cancelled, "SELECT 1")
	_ = tx.Rollback()
	if !errors.Is(err, context.Canceled) {
		t.Fatal("connection wait not cancellable", err)
	}
}

func TestDemoSeedIsAtomic(t *testing.T) {
	db := serviceDB(t)
	ctx := context.Background()
	service := domain.Service{ID: "00000000000000000000000000", Name: "one", Driver: "mock-text", Enabled: true, Revision: 1}
	if db.SeedServices(ctx, []domain.Service{service, service}) == nil {
		t.Fatal("duplicate seed accepted")
	}
	list, err := db.Services(ctx)
	if err != nil || len(list) != 0 {
		t.Fatal("partial seed survived", list, err)
	}
}

func BenchmarkThreeServiceQuery(b *testing.B) {
	db, err := Open(context.Background(), filepath.Join(b.TempDir(), "bench.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	{
		err = db.Migrate(context.Background())
		if err != nil {
			b.Fatal(err)
		}
	}
	for index := 0; index < 3; index++ {
		id, _ := NewID()
		service := domain.Service{ID: id, Name: "benchmark", Driver: "mock-text", Enabled: true, Revision: 1}
		{
			err = db.SaveService(context.Background(), service, 0)
			if err != nil {
				b.Fatal(err)
			}
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		{
			_, err = db.Services(context.Background())
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}

func TestDesktopPlacement(t *testing.T) {
	db := serviceDB(t)
	want := domain.WindowState{Width: 880, Height: 760, X: -1200, Y: 28, Monitor: "test"}
	err := db.SaveWindowState(t.Context(), want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := db.WindowState(t.Context())
	if err != nil || got != want {
		t.Fatal(got, err)
	}
}

func TestCancelledUnservedRequest(t *testing.T) {
	ctx := t.Context()
	db := serviceDB(t)
	j := domain.InferenceJob{Owner: "owner", User: "user", Pool: "Chat Pool", Packet: domain.ChatRequest{Job: "test"}}
	err := db.AdmitInference(ctx, j)
	if err != nil {
		t.Fatal(err)
	}
	err = db.CancelGeneration(ctx, j.Owner, j.User, j.Packet.Job)
	if err != nil {
		t.Fatal(err)
	}
	var s domain.InferenceStatus
	err = db.InferenceCounts(ctx, j.User, &s)
	if err != nil || s.Queued != 0 || len(s.Recent) != 1 || s.Recent[0].State != "cancelled" {
		t.Fatal(s, err)
	}
	rows, err := db.RunnableInference(ctx, "self", true, nil, 10)
	if err != nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	tasks, err := db.InferenceTasks(ctx, j.User, j.Pool, "")
	if err != nil || len(tasks) != 1 || tasks[0].State != "cancelled" {
		t.Fatal(tasks, err)
	}
}

func TestTransitGrantIntersection(t *testing.T) {
	db := serviceDB(t)
	ctx := t.Context()
	put := func(k, v string) {
		_, err := db.sql.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES(?,?,0)", k, v)
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(expected int) {
		got, err := db.TransitGrants(ctx)
		if err != nil || len(got) != expected || expected == 1 && !got["a"] {
			t.Fatal(got, err)
		}
	}
	check(0)
	put("bootstrap_grants_v1", `["a","b"]`)
	check(0)
	put("mesh_transit", `["a","c"]`)
	check(1)
	put("bootstrap_enabled", "0")
	check(0)
	put("bootstrap_enabled", "1")
	check(1)
	put("mesh_transit", "invalid")
	granted, err := db.TransitGrants(ctx)
	if err == nil || len(granted) > 0 {
		t.Fatal("accepted damaged transit metadata")
	}
}

func TestRunnableQueueChanges(t *testing.T) {
	ctx := t.Context()
	db := serviceDB(t)
	admit := func(id, pool string) {
		t.Helper()
		job := domain.InferenceJob{Owner: "owner", User: "user", Pool: pool, Packet: domain.ChatRequest{Job: id}}
		err := db.AdmitInference(ctx, job)
		if err != nil {
			t.Fatal(err)
		}
	}
	admit("a", "Chat Pool")
	admit("b", "Chat Pool")
	admit("c", "Chat Pool")
	admit("d", "Project Pool")
	first, err := db.RunnableInference(ctx, "self", true, nil, 2)
	if err != nil || len(first) != 2 || first[1].Job.Packet.Job != "b" {
		t.Fatal("first page", err)
	}
	err = db.CancelGeneration(ctx, "owner", "user", "a")
	if err != nil {
		t.Fatal(err)
	}
	second, err := db.RunnableInference(ctx, "self", true, &first[1], 2)
	if err != nil || len(second) != 2 || second[0].Job.Packet.Job != "c" || second[1].Job.Packet.Job != "d" {
		t.Error("cancellation skipped the next eligible job", err)
	}
	admit("0", "Chat Pool")
	admit("1", "Chat Pool")
	second, err = db.RunnableInference(ctx, "self", true, &first[1], 2)
	if err != nil || len(second) != 2 || second[0].Job.Packet.Job != "c" || second[1].Job.Packet.Job != "d" {
		t.Error("arrival repeated an earlier job", err)
	}

	// A locally owned job comes before even the highest-priority queued row.
	job, err := db.InferenceRecord(ctx, "d")
	if err != nil {
		t.Fatal(err)
	}
	err = db.SealInference(ctx, domain.InferenceClaim{Executor: "self", Job: "d", Digest: domain.InferenceDigest(job.Job)})
	if err != nil {
		t.Fatal(err)
	}
	owned, err := db.RunnableInference(ctx, "self", true, nil, 1)
	if err != nil || len(owned) != 1 || owned[0].State != "owned" || owned[0].Job.Packet.Job != "d" {
		t.Fatal("owned job lost priority", err)
	}
	next, err := db.RunnableInference(ctx, "self", true, &owned[0], 1)
	if err != nil || len(next) != 1 || next[0].Job.Packet.Job != "0" {
		t.Fatal("ownership boundary skipped first queued job", err)
	}
}
