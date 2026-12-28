// Verify message delivery, duplicate receipts and local planning recovery.
// Only disposable SQLite databases and synthetic requests are used.
package persistence

import (
	"context"
	"strings"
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

func TestPlanningHome(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, t.TempDir()+"/reader.db")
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
	check := func(user, session, want string) {
		t.Helper()
		got, e := db.PlanningHome(ctx, user, session)
		if e != nil || got != want {
			t.Fatal("incorrect session home", got, e)
		}
	}
	check("reader", "chat", "")
	a := domain.GlobalArtifact{User: "reader", Version: 1}
	a.Session.ID = "chat"
	err = db.PutGlobalArtifact(ctx, a, false)
	if err != nil {
		t.Fatal(err)
	}
	check("reader", "chat", "")
	a.Version++
	a.Session.Home = "writer"
	err = db.PutGlobalArtifact(ctx, a, false)
	if err != nil {
		t.Fatal(err)
	}
	check("reader", "chat", "writer")
	check("reader", "other", "")
	check("other", "chat", "")
	_, err = db.SessionHome(ctx, "reader", "chat", "pinned")
	if err != nil {
		t.Fatal(err)
	}
	check("reader", "chat", "pinned")
	_, err = db.sql.ExecContext(ctx, "UPDATE global_chats SET pending=1, body='broken'")
	if err != nil {
		t.Fatal(err)
	}
	check("reader", "chat", "pinned")
	_, err = db.sql.ExecContext(ctx, "DELETE FROM session_homes")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.PlanningHome(ctx, "reader", "chat")
	if err == nil {
		t.Fatal("corrupt transcript allowed roster fallback")
	}
}

func BenchmarkPlanningHome(b *testing.B) {
	ctx := b.Context()
	db, err := Open(ctx, b.TempDir()+"/reader.db")
	if err != nil {
		b.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	err = db.Migrate(ctx)
	if err != nil {
		b.Fatal(err)
	}
	a := domain.GlobalArtifact{User: "reader", Version: 1}
	a.Session.ID, a.Session.Home = "chat", "writer"
	for range 64 {
		a.Session.Turns = append(a.Session.Turns, domain.ChatTurn{Reply: strings.Repeat("x", 16384)})
	}
	err = db.PutGlobalArtifact(ctx, a, false)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("transcript", func(b *testing.B) {
		for b.Loop() {
			got, e := db.GlobalArtifact(ctx, a.User, a.Session.ID)
			if e != nil || got.Session.Home != a.Session.Home {
				b.Fatal("transcript lookup failed", e)
			}
		}
	})
	b.Run("home", func(b *testing.B) {
		for b.Loop() {
			got, e := db.PlanningHome(ctx, a.User, a.Session.ID)
			if e != nil || got != a.Session.Home {
				b.Fatal("writer lookup failed", e)
			}
		}
	})
}

func TestPlanningOutboxStablePost(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, t.TempDir()+"/outbox.db")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(err)
	defer func() {
		check(db.Close())
	}()
	check(db.Migrate(ctx))
	q := domain.GlobalRequest{Session: "session", Turn: "turn", Input: "original", Knowledge: &domain.ChatKnowledge{Nodes: []string{"original"}}}
	check(db.SavePlanning(ctx, "reader", "global-post", q))
	rows, err := db.PlanningEntries(ctx, "reader")
	check(err)
	if len(rows) != 1 {
		t.Fatal("expected one pending item")
	}
	seq := rows[0].Seq
	check(db.MarkPlanningReceived(ctx, "reader", seq))
	done := make(chan error, 8)
	for i := range cap(done) {
		retry := q
		retry.Knowledge = &domain.ChatKnowledge{Nodes: []string{strings.Repeat("renamed", i+1)}}
		go func() {
			done <- db.SavePlanning(ctx, "reader", "global-post", retry)
		}()
	}
	for range cap(done) {
		check(<-done)
	}
	for _, field := range []string{"input", "terminal", "model"} {
		conflict := q
		switch field {
		case "input":
			conflict.Input = "new"
		case "terminal":
			conflict.Bindings.Terminal = "other"
		case "model":
			conflict.Model.Name = "other"
		}
		if db.SavePlanning(ctx, "reader", "global-post", conflict) == nil {
			t.Fatal("accepted conflict", field)
		}
	}
	check(db.SavePlanning(ctx, "second", "global-post", q))
	rows, err = db.PlanningEntries(ctx, "second")
	check(err)
	if len(rows) != 1 || rows[0].Received {
		t.Fatal("mixed up two identities")
	}
	rows, err = db.PlanningEntries(ctx, "reader")
	check(err)
	if len(rows) != 1 || rows[0].Seq != seq || !rows[0].Received || rows[0].Request.Knowledge.Nodes[0] != "original" {
		t.Fatal("retry replaced the snapshot or receipt")
	}
}
