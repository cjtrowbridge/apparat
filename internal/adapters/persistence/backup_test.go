// Protect prior SQLite transaction files when a backup or restore target
// has lost its main database. All snapshots and logs here are disposable.
package persistence

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBackupDestinationRecoveryFiles(t *testing.T) {
	ctx := t.Context()
	db := serviceDB(t)
	source := filepath.Join(t.TempDir(), "snapshot.db")
	err := db.Backup(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"backup", "restore"} {
		for _, suffix := range []string{"-wal", "-shm", "-journal"} {
			t.Run(action+suffix, func(t *testing.T) {
				dst := filepath.Join(t.TempDir(), "new.db")
				existing := dst + suffix
				data := []byte("unrecovered transaction")
				err := os.WriteFile(existing, data, 0600)
				if err != nil {
					t.Fatal(err)
				}
				if action == "backup" {
					err = db.Backup(ctx, dst)
				} else {
					err = RestoreBackup(ctx, source, dst)
				}
				if !errors.Is(err, os.ErrExist) {
					t.Errorf("expected occupied destination, got %v", err)
				}
				for _, path := range []string{dst, dst + ".json"} {
					_, err := os.Lstat(path)
					if !os.IsNotExist(err) {
						t.Error("left a partial destination")
					}
				}
				got, err := os.ReadFile(existing)
				if err != nil || !bytes.Equal(got, data) {
					t.Error("changed a recovery file")
				}
			})
		}
	}
}

// A WAL can contain valid pages for the same schema with different authority.
// Model an interrupted previous destination without changing the source.
func TestRestoreWithCommittedWAL(t *testing.T) {
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	db := serviceDB(t)
	dir := t.TempDir()
	snapshot := filepath.Join(dir, "snapshot.db")
	_, err := db.sql.ExecContext(ctx, "INSERT INTO local_runtime VALUES('test_marker','verified',0)")
	check(err)
	check(db.Backup(ctx, snapshot))
	old := filepath.Join(dir, "old.db")
	check(RestoreBackup(ctx, snapshot, old))
	prior, err := Open(ctx, old)
	check(err)
	t.Cleanup(func() {
		_ = prior.Close()
	})
	_, err = prior.sql.ExecContext(ctx, "PRAGMA journal_mode=WAL")
	check(err)
	_, err = prior.sql.ExecContext(ctx, "UPDATE local_runtime SET value='prior' WHERE key='test_marker'")
	check(err)
	log, err := os.ReadFile(old + "-wal")
	if err != nil || len(log) <= 32 {
		t.Fatal("expected a committed WAL", err)
	}
	dst := filepath.Join(dir, "restore.db")
	check(os.WriteFile(dst+"-wal", log, 0600))
	err = RestoreBackup(ctx, snapshot, dst)
	if !errors.Is(err, os.ErrExist) {
		t.Fatal("accepted a destination with committed pages", err)
	}
	got, err := os.ReadFile(dst + "-wal")
	if err != nil || !bytes.Equal(got, log) {
		t.Fatal("changed committed pages")
	}
	clean := filepath.Join(dir, "clean.db")
	check(RestoreBackup(ctx, snapshot, clean))
	restored, err := Open(ctx, clean)
	check(err)
	defer func() {
		_ = restored.Close()
	}()
	var value string
	err = restored.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='test_marker'").Scan(&value)
	if err != nil || value != "verified" {
		t.Fatal("clean recovery did not preserve the verified snapshot", err)
	}
}

func TestRestoreMigrationHistory(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct{ label, sql string }{
		{"gap", "DELETE FROM schema_migrations WHERE version=19"},
		{"future", "INSERT INTO schema_migrations SELECT max(version)+1,'future','unknown',1 FROM schema_migrations"},
		{"unexpected", "INSERT INTO schema_migrations VALUES(0,'unknown','unknown',1)"},
		{"renamed", "UPDATE schema_migrations SET name='changed' WHERE version=19"},
		{"checksum", "UPDATE schema_migrations SET checksum='unknown' WHERE version=19"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			db := serviceDB(t)
			db.sql.SetMaxOpenConns(1)
			_, err := db.sql.ExecContext(ctx, tc.sql)
			if err != nil {
				t.Fatal(err)
			}
			var before, after int
			readChanges := func(n *int) {
				t.Helper()
				err := db.sql.QueryRowContext(ctx, "SELECT total_changes()").Scan(n)
				if err != nil {
					t.Fatal(err)
				}
			}
			readChanges(&before)
			err = db.Migrate(ctx)
			if err == nil {
				t.Fatal("started on incompatible migration history")
			}
			readChanges(&after)
			if before != after {
				t.Fatal("applied changes before rejecting migration history")
			}
			src := filepath.Join(t.TempDir(), "backup.db")
			err = db.Backup(ctx, src)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			err = RestoreBackup(ctx, src, filepath.Join(dir, "restore.db"))
			if err == nil {
				t.Fatal("restored an incompatible migration history")
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 0 {
				t.Fatal("failed restore left files", err)
			}
		})
	}
}

func TestSupportedSnapshotVersions(t *testing.T) {
	ctx := t.Context()
	for i, migration := range migrations {
		if migration.Version < 3 {
			continue
		}
		t.Run(fmt.Sprint(migration.Version), func(t *testing.T) {
			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			dir := t.TempDir()
			db, err := Open(ctx, filepath.Join(dir, "old.db"))
			check(err)
			t.Cleanup(func() {
				_ = db.Close()
			})
			check(db.ApplyMigrations(ctx, migrations[:i+1]))
			_, err = db.sql.ExecContext(ctx, "INSERT INTO local_runtime VALUES('fixture','preserved',1)")
			check(err)
			src, dst := filepath.Join(dir, "backup.db"), filepath.Join(dir, "new.db")
			check(db.Backup(ctx, src))
			check(db.Close())
			check(RestoreBackup(ctx, src, dst))
			next, err := Open(ctx, dst)
			check(err)
			defer func() {
				check(next.Close())
			}()
			applied, err := next.migrationPrefix(ctx, migrations)
			check(err)
			if applied != i+1 {
				t.Fatal("restore changed the migration history")
			}
			check(next.Migrate(ctx))
			check(next.Migrate(ctx))
			check(next.Integrity(ctx))
			var value string
			check(next.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='fixture'").Scan(&value))
			if value != "preserved" {
				t.Fatal("lost local runtime marker")
			}
		})
	}
}
