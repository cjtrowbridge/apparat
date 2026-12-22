// Compare signed reader snapshots over two independent mesh connections.
// Only the owner edits policy and compacts its task history.
package app

import (
	"errors"
	"fmt"
	"maps"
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
		if len(rows) != count {
			t.Fatalf("expected %d visible tasks, got %d", count, len(rows))
		}
		out := map[string]persistence.QueueChange{}
		for _, row := range rows {
			out[row.ID] = row
		}
		return out
	}
	role("admin")
	for _, n := range consoles {
		refresh(n, true)
		read(n, 64)
	}
	online, offline := consoles[0], consoles[1]
	snapshot, old, err := offline.database.LocalReplica(ctx, pin, access(offline))
	mustInference(t, err)
	before := read(offline, 64)
	for i := range 64 {
		mustInference(t, target.p.db.CancelTask(ctx, reader, pool, fmt.Sprint(i)))
	}
	change(identity.PolicyEdit{Kind: "pool_history", Pool: pool, Target: pin, Value: "1"})
	refresh(online, true)
	expected := read(online, 64)
	for id, row := range expected {
		if before[id].State != "queued" || row.State != "cancelled" || row.Revision <= before[id].Revision {
			t.Fatal("compaction lost the latest task state")
		}
	}
	if !maps.Equal(read(offline, 64), before) {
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
		refresh(n, true)
		if !maps.Equal(read(n, 64), expected) {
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
