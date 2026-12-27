// Check both sides of a lost save reply using separate durable stores.
// Neither a stale acknowledgement nor another user may replace a newer draft.
package persistence

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestPendingSaveAfterRestart(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	open := func(name string) *DB {
		t.Helper()
		db, err := Open(ctx, filepath.Join(dir, name))
		check(err)
		t.Cleanup(func() {
			check(db.Close())
		})
		check(db.Migrate(ctx))
		return db
	}
	client, owner := open("client.db"), open("owner.db")
	check(owner.RegisterProject(ctx, domain.Project{ID: "project", Name: "Fixture", Location: dir}))
	save := func(body, op string) {
		t.Helper()
		check(client.PutRemoteDraft(ctx, "author", "project", "file", "base", body, op))
	}
	draft := func(user, want, pending string) {
		t.Helper()
		base, body, op, found, err := client.RemoteDraft(ctx, user, "project", "file")
		check(err)
		if found != (want != "") || found && base != "base" || body != want || op != pending {
			t.Fatal("unexpected draft or pending operation")
		}
	}
	prepare := func(existing, done bool) {
		t.Helper()
		seen, complete, err := owner.PrepareRemoteSave(ctx, "project", "author", "op", "file", "base", "result")
		check(err)
		if seen != existing || complete != done {
			t.Fatal("incorrect save receipt state")
		}
	}

	save("edit", "op")
	save("edit", "")
	draft("reader", "", "")
	check(client.PutRemoteDraft(ctx, "reader", "project", "file", "base", "private", ""))
	prepare(false, false)
	check(owner.Close())
	owner = open("owner.db")
	prepare(true, false)
	check(owner.FinishRemoteSave(ctx, "project", "author", "op"))
	check(owner.Close())
	check(client.Close())

	client, owner = open("client.db"), open("owner.db")
	draft("author", "edit", "op")
	prepare(true, true)
	_, _, err := owner.PrepareRemoteSave(ctx, "project", "author", "op", "file", "base", "different")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("reused operation accepted a changed result")
	}
	save("later edit", "")
	check(client.ClearRemoteDraft(ctx, "author", "project", "file", "base", "edit", "op"))
	draft("author", "later edit", "")
	save("edit", "second")
	check(client.ClearRemoteDraft(ctx, "author", "project", "file", "base", "edit", "op"))
	draft("author", "edit", "second")
	save("later edit", "")
	check(client.ClearRemoteDraft(ctx, "author", "project", "file", "base", "later edit", ""))
	draft("author", "", "")
	draft("reader", "private", "")
	prepare(true, true)
}

// Restore independent copies from opposite sides of a lost acknowledgement.
// Owner registration removal cannot delete a draft on the editing device.
func TestSaveReceiptRestore(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	restore := func(db *DB) *DB {
		t.Helper()
		dir := t.TempDir()
		snapshot := filepath.Join(dir, "snapshot.db")
		dst := filepath.Join(dir, "restored.db")
		check(db.Backup(ctx, snapshot))
		check(db.Close())
		check(RestoreBackup(ctx, snapshot, dst))
		reopened, err := Open(ctx, dst)
		check(err)
		t.Cleanup(func() {
			check(reopened.Close())
		})
		check(reopened.Migrate(ctx))
		check(reopened.Integrity(ctx))
		return reopened
	}
	client, owner := serviceDB(t), serviceDB(t)
	project := domain.Project{ID: "fixture", Name: "Work", Location: t.TempDir()}
	check(owner.RegisterProject(ctx, project))
	const full = "worker-owner/fixture"
	check(client.PutRemoteDraft(ctx, "author", full, "file", "base", "body", "unconfirmed"))
	client = restore(client)
	prepare := func(op string, existing, done bool) {
		t.Helper()
		seen, completed, err := owner.PrepareRemoteSave(ctx, project.ID, "author", op, "file", "base", "digest")
		check(err)
		if seen != existing || completed != done {
			t.Fatal("unexpected receipt across restore or registration removal")
		}
	}
	prepare("unconfirmed", false, false)
	check(owner.FinishRemoteSave(ctx, project.ID, "author", "unconfirmed"))
	prepare("interrupted", false, false)
	owner = restore(owner)
	prepare("unconfirmed", true, true)
	prepare("interrupted", true, false)
	check(owner.RemoveProject(ctx, project.ID))
	check(owner.Integrity(ctx))
	check(owner.RegisterProject(ctx, project))
	prepare("unconfirmed", false, false)
	prepare("interrupted", false, false)
	base, body, op, found, err := client.RemoteDraft(ctx, "author", full, "file")
	check(err)
	if !found || base != "base" || body != "body" || op != "unconfirmed" {
		t.Fatal("lost pending client draft")
	}
}
