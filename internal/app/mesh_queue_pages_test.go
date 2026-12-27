// Exercise more than one reconciliation cycle on two synthetic consoles.
// Compare retained task states after access withdrawal and readmission.
package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func checkDivergentQueues(t *testing.T, consoles []*Runtime, target inferenceFixture, pool string, role func(string), change func(identity.PolicyEdit), refresh func(*Runtime, bool)) {
	t.Helper()
	ctx := t.Context()
	pin := target.peer.ID
	reader := target.c.Access
	access := func(n *Runtime) persistence.Access {
		a := reader
		a.Device = identity.Fingerprint(n.Keys.Public())
		return a
	}
	read := func(n *Runtime, count int) map[string]persistence.QueueChange {
		t.Helper()
		rows, err := n.database.LocalPoolTasks(ctx, pin, access(n), pool)
		mustInference(t, err)
		out := map[string]persistence.QueueChange{}
		for _, row := range rows {
			out[row.ID] = row
		}
		if len(rows) != count || len(out) != count {
			t.Fatalf("expected %d tasks, got %d rows and %d IDs", count, len(rows), len(out))
		}
		return out
	}
	role("admin")
	// Eight sync calls per cycle can each read at most 64 transitions.
	// Even a console with the original 64 tasks must need another cycle.
	const page = 64
	count := page + 1
	if os.Getenv("APPARAT_TEST_QUEUE_CYCLES") == "1" {
		count += 8 * page
	}
	change(identity.PolicyEdit{Kind: "pool_quota", Pool: pool, Value: fmt.Sprint(count)})
	for i := page; i < count; i++ {
		mustInference(t, target.p.db.SubmitHash(ctx, reader, pool, fmt.Sprint(i), "fixture"))
	}
	catchUp := func(n *Runtime, after int64) {
		t.Helper()
		refresh(n, true)
		_, partial, err := n.database.LocalReplica(ctx, pin, access(n))
		mustInference(t, err)
		checkpoint := partial.Queues[pool]
		if count == page+1 {
			if checkpoint != after+int64(count) {
				t.Fatal("queue did not consume the second page", checkpoint)
			}
			return
		}
		end := after + int64(count)
		if checkpoint <= after || checkpoint >= end || (checkpoint-after)%page != 0 {
			t.Fatal("first sync did not stop at a page boundary", after, checkpoint)
		}
		t.Log("queue cursor after bounded cycle", checkpoint, "target", end)
		refresh(n, true)
		_, complete, err := n.database.LocalReplica(ctx, pin, access(n))
		mustInference(t, err)
		if complete.Queues[pool] != end {
			t.Fatal("queue did not catch up", after, complete.Queues[pool])
		}
	}
	for _, n := range consoles {
		catchUp(n, 0)
		read(n, count)
	}
	online, offline := consoles[0], consoles[1]
	snapshot, old, err := offline.database.LocalReplica(ctx, pin, access(offline))
	mustInference(t, err)
	before := read(offline, count)
	for i := range count {
		mustInference(t, target.p.db.CancelTask(ctx, reader, pool, fmt.Sprint(i)))
	}
	change(identity.PolicyEdit{Kind: "pool_history", Pool: pool, Target: pin, Value: "1"})
	catchUp(online, int64(count))
	expected := read(online, count)
	for i := range count {
		id := fmt.Sprint(i)
		if before[id].State != "queued" || before[id].Revision != int64(i+1) ||
			expected[id].State != "cancelled" || expected[id].Revision != int64(count+i+1) {
			t.Fatal("compaction lost the latest task state", i)
		}
	}
	if !maps.Equal(read(offline, count), before) {
		t.Fatal("disconnected cache changed without reconciliation")
	}
	role("approved")
	for _, n := range consoles {
		refresh(n, false)
		read(n, 0)
		_, e := target.p.db.QueueAfter(ctx, access(n), pool, old.Queues[pool])
		if e == nil {
			t.Fatal("withdrawn cursor still readable")
		}
	}
	role("blocked")
	workers, err := offline.WorkerDirectory(ctx)
	mustInference(t, err)
	_, err = offline.syncOne(ctx, offline.database, workers[0], reader.User)
	if !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("blocked replica unexpectedly synchronized")
	}
	replay := func() {
		t.Helper()
		e := offline.database.ApplyReplica(ctx, pin, access(offline), old, persistence.SyncPage{Snapshot: &snapshot})
		if e == nil {
			t.Fatal("stale administrator snapshot accepted")
		}
	}
	replay()
	read(offline, 0)
	role("admin")
	for _, n := range consoles {
		catchUp(n, int64(count))
		if !maps.Equal(read(n, count), expected) {
			t.Fatal("reader missed final tasks after reauthorization")
		}
	}
	replay()
	role("approved")
	for _, n := range consoles {
		refresh(n, false)
		read(n, 0)
	}
}

// Only one disposable owner serves at a time. Restore the queue before
// cancellation while the reader still has the later signed transition.
func TestWorkerBehindReader(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := workerFixture(t, actor.person, actor.device, provider.port)
	a, pin := target.c.Access, target.peer.ID
	const pool = "fixture"
	var head persistence.PolicyCursor
	change := func(edit identity.PolicyEdit) {
		t.Helper()
		edit.Cluster, edit.Base, edit.ID = a.Cluster, head.Revision, fmt.Sprint("owner-", head.Revision)
		event, err := target.c.ChangePolicy(ctx, actor.person, actor.device, edit, head.Hash)
		mustInference(t, err)
		head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	}
	change(identity.PolicyEdit{Kind: "order_on_worker", Target: pin, Value: a.User, Service: a.Device})
	change(identity.PolicyEdit{Kind: "add_pool", Pool: pool})
	change(identity.PolicyEdit{Kind: "pool_service", Pool: pool, Target: pin, Service: persistence.HashService, Value: "add"})
	mustInference(t, target.p.db.SubmitHash(ctx, a, pool, "task", "fixture"))
	snapshot := filepath.Join(t.TempDir(), "before.db")
	mustInference(t, target.p.db.Backup(ctx, snapshot))
	mustInference(t, target.p.db.CancelTask(ctx, a, pool, "task"))
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "reader.db"))
	mustInference(t, err)
	t.Cleanup(func() {
		mustInference(t, db.Close())
	})
	mustInference(t, db.Migrate(ctx))
	n := &Runtime{database: db, Keys: actor.device, Personal: actor.person}
	syncAt := func(address string) error {
		t.Helper()
		mustInference(t, db.SaveWorkerAccess(ctx, "fixture", address, pin, a))
		rows, e := n.WorkerDirectory(ctx)
		mustInference(t, e)
		_, e = n.syncOne(ctx, db, rows[0], a.User)
		return e
	}
	check := func() {
		t.Helper()
		rows, e := n.WorkerDirectory(ctx)
		mustInference(t, e)
		tasks, e := db.LocalPoolTasks(ctx, pin, a, pool)
		mustInference(t, e)
		h, e := db.ReplicaPolicyCursor(ctx, pin, a)
		mustInference(t, e)
		if len(rows) != 1 || rows[0].AccessDenied || !rows[0].Admin || rows[0].Inventory == nil || len(tasks) != 1 || tasks[0].Revision != 2 || tasks[0].State != "cancelled" || h != head {
			t.Fatal("lost current reader state", len(tasks), h.Revision)
		}
	}
	mustInference(t, syncAt(target.peer.Address))
	n.beginWorkerReads().rememberInventory(ctx, a.User, pin, domain.WorkerInventory{Observed: 42})
	check()
	// Keep TLS up while the membership store is unavailable. Check
	// both a new login and an existing session before restoring the owner.
	mustInference(t, target.p.db.Close())
	_, inventoryErr := target.c.Inventory(ctx)
	_, syncErr := target.c.Sync(ctx, db)
	for _, failure := range []error{inventoryErr, syncErr, syncAt(target.peer.Address)} {
		if !errors.Is(failure, domain.ErrUnavailable) || errors.Is(failure, httpapi.ErrDenied) {
			t.Fatal("storage outage reported as a membership decision", failure)
		}
	}
	n.refreshInventoryCycle(ctx)
	check()
	target.stop()
	target.p.keys.Lock()
	old := target.store
	old.Database = filepath.Join(t.TempDir(), "older.db")
	mustInference(t, persistence.RestoreBackup(ctx, snapshot, old.Database))
	for i, store := range []receiptStore{old, target.store} {
		p := store.reopen(t)
		l, e := net.Listen("tcp", "127.0.0.1:0")
		mustInference(t, e)
		server := httpapi.ServeWorkerListener(l, t.TempDir(), p.db, p.keys)
		e = syncAt(l.Addr().String())
		mustInference(t, server.Close())
		mustInference(t, p.db.Close())
		p.keys.Lock()
		if i == 0 {
			if !errors.Is(e, persistence.ErrQueueAhead) || errors.Is(e, httpapi.ErrDenied) {
				t.Error("expected queue disagreement without membership denial", e)
			}
		} else {
			mustInference(t, e)
		}
		check()
	}
}

// Reconnect with only the model subscriptions running. No inventory poll
// or ordinary sync can mask a watch that drops the membership denial.
func checkWatchWithdrawal(t *testing.T, n *Runtime, row func(*Runtime) domain.ClusterDevice) {
	t.Helper()
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	done := make(chan struct{})
	go func() {
		defer close(done)
		n.watchModelWorkers(ctx)
	}()
	defer func() {
		stop()
		<-done
	}()
	for ctx.Err() == nil {
		w := row(n)
		if w.AccessDenied && w.Inventory == nil && w.Inference == nil && w.ReplicaRevision == 0 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("model reconnect retained denied worker observations before sync")
}
