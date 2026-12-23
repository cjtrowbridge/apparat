// Verify message delivery, duplicate receipts and local planning recovery.
// Only disposable SQLite databases and synthetic requests are used.
package persistence

import (
	"context"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestMessagingPersistenceReplayAndRetry(t *testing.T) {
	db, err := Open(context.Background(), t.TempDir()+"/apparat.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	store := NewMessages(db.sql, 2)
	{
		err := store.Init(context.Background())
		if err != nil {
			t.Fatal(err)
		}
	}
	{
		err := store.EnqueueOutbox(context.Background(), "m1", "payload")
		if err != nil {
			t.Fatal(err)
		}
	}
	msg, err := store.Get(context.Background(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	if msg.Direction != "outbox" {
		t.Fatalf("message = %+v", msg)
	}
	seen, err := store.Seen(context.Background(), "m1")
	if err != nil || seen {
		t.Fatalf("first seen = %v %v", seen, err)
	}
	seen, err = store.Seen(context.Background(), "m1")
	if err != nil || !seen {
		t.Fatalf("second seen = %v %v", seen, err)
	}
	msg, err = store.ScheduleRetry(context.Background(), "m1", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if msg.Attempts != 1 || msg.NextAttemptMs <= 1000 {
		t.Fatalf("retry = %+v", msg)
	}
	{
		err := store.SetCursor(context.Background(), "events", "42")
		if err != nil {
			t.Fatal(err)
		}
	}
	cursor, err := store.Cursor(context.Background(), "events")
	if err != nil || cursor != "42" {
		t.Fatalf("cursor = %q %v", cursor, err)
	}
}

func TestPlanningOutboxDelayedReceipt(t *testing.T) {
	ctx := t.Context()
	path := t.TempDir() + "/outbox.db"
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	open := func() *DB {
		db, err := Open(ctx, path)
		check(err)
		check(db.Migrate(ctx))
		return db
	}
	db := open()
	defer func() {
		check(db.Close())
	}()
	read := func() PlanningEntry {
		t.Helper()
		entries, err := db.PlanningEntries(ctx, "reader")
		check(err)
		if len(entries) != 1 {
			t.Fatal("unexpected pending count", len(entries))
		}
		return entries[0]
	}
	_, err := db.sql.ExecContext(ctx, "INSERT INTO planning_outbox(seq,user,body) VALUES(1,'reader',?)", []byte(`{"Operation":"global-post"}`))
	check(err)
	check(db.AcknowledgePlanning(ctx, 1, "reader"))
	q := domain.GlobalRequest{Session: "fixture", Turn: "next"}
	check(db.SavePlanning(ctx, "reader", "global-post", q))
	check(db.AcknowledgePlanning(ctx, 1, "reader"))
	check(db.AcknowledgePlanning(ctx, read().Seq, "reader"))
	_, err = db.sql.ExecContext(ctx, "INSERT INTO planning_outbox(seq,user,body) VALUES(41,'reader',?)", []byte(`{"Operation":"global-post"}`))
	check(err)
	check(db.SavePlanning(ctx, "reader", "global-post", q))
	check(db.AcknowledgePlanning(ctx, 41, "reader"))
	first := read()
	if first.Seq <= 41 {
		t.Fatal("new request sorted ahead of existing work")
	}
	_, err = db.sql.ExecContext(ctx, "CREATE TRIGGER interrupt_ack BEFORE DELETE ON planning_outbox BEGIN SELECT RAISE(ABORT,'fixture'); END")
	check(err)
	if db.AcknowledgePlanning(ctx, first.Seq, "reader") == nil || read().Seq != first.Seq {
		t.Fatal("interrupted acknowledgment lost pending work")
	}
	var removed int64
	check(db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key='planning_outbox_seq'").Scan(&removed))
	if removed >= first.Seq {
		t.Fatal("rolled back acknowledgment advanced the counter")
	}
	_, err = db.sql.ExecContext(ctx, "DROP TRIGGER interrupt_ack")
	check(err)
	for _, turn := range []string{"later", "another", "another"} {
		check(db.AcknowledgePlanning(ctx, first.Seq, "reader"))
		check(db.Close())
		db = open()
		q.Turn = turn
		check(db.SavePlanning(ctx, "reader", "global-post", q))
		check(db.SavePlanning(ctx, "reader", "global-post", q))
		check(db.MarkPlanningReceived(ctx, "reader", first.Seq))
		check(db.AcknowledgePlanning(ctx, first.Seq, "reader"))
		next := read()
		if next.Received || next.Request.Turn != turn {
			t.Fatal("delayed receipt changed the replacement")
		}
		check(db.AcknowledgePlanning(ctx, next.Seq, "another"))
		check(db.MarkPlanningReceived(ctx, "reader", next.Seq))
		if !read().Received {
			t.Fatal("current receipt lost")
		}
		first = next
	}
	check(db.AcknowledgePlanning(ctx, first.Seq, "reader"))
	backup := t.TempDir() + "/backup.db"
	check(db.Backup(ctx, backup))
	check(db.Close())
	path = t.TempDir() + "/restored.db"
	check(RestoreBackup(ctx, backup, path))
	db = open()
	check(db.SavePlanning(ctx, "reader", "global-post", q))
	if read().Seq <= first.Seq {
		t.Fatal("restore reused an acknowledged sequence")
	}
}
