// Exercise more than one reconciliation cycle on two synthetic consoles.
// Compare retained task states after access withdrawal and readmission.
package app

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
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
