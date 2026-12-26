// Verifies signed directory upgrades across a GUI capability change.
// A cached view can have the current revision and still require refreshed fields.
package httpapi

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/telemetry"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func checkPoolDirectoryUpgrade(t *testing.T, worker *identity.Session, other *WorkerClient, replicaDB *persistence.DB, cached persistence.SignedReplica, cursor persistence.SyncCursor) {
	t.Helper()
	ctx := t.Context()
	for i := range cached.View.Devices {
		cached.View.Devices[i].PoolControls = false
	}
	rawView, err := json.Marshal(cached.View)
	if err != nil {
		t.Fatal(err)
	}
	cached.Signature, err = worker.Sign(rawView)
	if err != nil {
		t.Fatal(err)
	}
	err = replicaDB.ApplyReplica(ctx, other.Worker, other.Access, cursor, persistence.SyncPage{Snapshot: &cached})
	if err != nil {
		t.Fatal(err)
	}
	_, err = other.Sync(ctx, replicaDB)
	if err != nil {
		t.Fatal(err)
	}
	cached, _, err = replicaDB.LocalReplica(ctx, other.Worker, other.Access)
	if err != nil || !slices.ContainsFunc(cached.View.Devices, func(d domain.PoolDevice) bool {
		return d.Worker && d.PoolControls
	}) {
		t.Fatal("same-revision cached pool controls were not repaired", err)
	}
}

// Only the temporary TestPinnedWorkerClaim owner is compacted. Keep the
// highest revision of each task, including tasks whose first event was lost.
func checkQueueCatchup(t *testing.T, c, behind *WorkerClient, owner *persistence.DB, cached persistence.SignedReplica, person *identity.Personal, phone *identity.Session, head *persistence.PolicyCursor) {
	t.Helper()
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	const pool = "interactive"
	// An offline installation holds only the first event for the approved pool.
	replicaPath := t.TempDir() + "/offline.db"
	open := func() *persistence.DB {
		db, err := persistence.Open(ctx, replicaPath)
		check(err)
		check(db.Migrate(ctx))
		return db
	}
	replica := open()
	t.Cleanup(func() {
		check(replica.Close())
	})
	check(replica.ApplyReplica(ctx, c.Worker, c.Access, persistence.SyncCursor{}, persistence.SyncPage{Snapshot: &cached}))
	initial, err := owner.QueueAfter(ctx, c.Access, pool, 0)
	check(err)
	if len(initial) != 3 {
		t.Fatal("missing original task transitions")
	}
	check(replica.ApplyReplica(ctx, c.Worker, c.Access, persistence.SyncCursor{Revision: cached.View.Revision},
		persistence.SyncPage{Queues: map[string][]persistence.QueueChange{pool: initial[:1]}}))
	_, start, err := replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	if start.Queues[pool] != 1 {
		t.Fatal("wrong initial cursor")
	}
	for i := range 65 {
		id := fmt.Sprintf("past-%d", i)
		check(owner.SubmitHash(ctx, c.Access, pool, id, "fixture"))
		check(owner.CancelTask(ctx, c.Access, pool, id))
	}
	edit := identity.PolicyEdit{Kind: "pool_history", ID: "retain", Cluster: c.Access.Cluster, Pool: pool, Target: c.Worker, Value: "1", Base: head.Revision}
	event, err := c.ChangePolicy(ctx, person, phone, edit, head.Hash)
	check(err)
	*head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	// Refresh the signed policy first. The missing transition must not
	// invalidate the disconnected reader's previously confirmed cursor.
	_, err = c.Sync(ctx, replica)
	check(err)
	_, start, err = replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	if start.Queues[pool] != 1 || start.Revision <= cached.View.Revision || !c.queuePages {
		t.Fatal("history change lost the offline cursor")
	}
	var page persistence.SyncPage
	check(c.call(ctx, "POST", "/v1/sync", start, &page))
	check(verifyQueuePage(cached.Key, c.Access, start, page))
	if len(page.Queues[pool]) != 64 || page.Queues[pool][0].Revision != 3 {
		t.Fatal("unexpected first retained page")
	}
	wrong := c.Access
	wrong.Device = "different"
	if verifyQueuePage(cached.Key, wrong, start, page) == nil {
		t.Fatal("page accepted for another device")
	}
	replayed := start
	replayed.Queues = map[string]int64{pool: 0}
	if verifyQueuePage(cached.Key, c.Access, replayed, page) == nil {
		t.Fatal("wrong starting cursor accepted")
	}
	unsigned := page
	unsigned.QueueSignature = nil
	if verifyQueuePage(cached.Key, c.Access, start, unsigned) == nil {
		t.Fatal("missing signature accepted")
	}
	page.Queues[pool][0].State = "running"
	if verifyQueuePage(cached.Key, c.Access, start, page) == nil {
		t.Fatal("modified page accepted")
	}
	seconds, err := c.Sync(ctx, replica)
	check(err)
	if seconds != 0 {
		t.Fatal("full page did not request catch-up")
	}
	check(replica.Close())
	replica = open()
	_, partial, err := replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	if partial.Queues[pool] != 129 {
		t.Fatal("partial page cursor")
	}
	_, err = c.Sync(ctx, replica)
	check(err)
	_, final, err := replica.LocalReplica(ctx, c.Worker, c.Access)
	check(err)
	rows, err := replica.LocalPoolTasks(ctx, c.Worker, c.Access, pool)
	check(err)
	if final.Queues[pool] != 133 || len(rows) != 66 {
		t.Fatal("missing task after compaction", len(rows))
	}
	for _, row := range rows {
		if row.ID == "sync-test" && row.State != "succeeded" || row.ID != "sync-test" && row.State != "cancelled" {
			t.Fatal("incorrect restored state")
		}
	}
	t.Run("ConcurrentQueueCatchup", func(t *testing.T) {
		checkQuietQueue(t, *c, *behind, cached.Key, start, final)
	})
	legacy := *c
	legacy.queuePages = false
	var old persistence.SyncPage
	check(legacy.call(ctx, "POST", "/v1/sync", start, &old))
	if len(old.QueueSignature) != 0 || len(old.Queues[pool]) != 64 {
		t.Fatal("legacy response changed")
	}
}

// Pair one up-to-date read with each signed backlog page. Use the transport's
// received byte counts so encoder whitespace is included in the measurement.
func checkQuietQueue(t *testing.T, current, behind WorkerClient, key ed25519.PublicKey, start, final persistence.SyncCursor) {
	t.Helper()
	ctx := t.Context()
	const pool = "interactive"
	if current.Access.Device == behind.Access.Device || current.Access.User != behind.Access.User || current.Worker != behind.Worker {
		t.Fatal("need two devices of one reader on the same owner")
	}
	current.metrics = &telemetry.Ring{}
	type observation struct {
		begin, end time.Time
		body       json.RawMessage
		err        error
	}
	var durations []time.Duration
	for range 10 {
		cursor := start
		for _, count := range []int{64, 2} {
			done := make(chan observation, 1)
			go func() {
				value := observation{begin: time.Now()}
				value.err = current.call(ctx, "POST", "/v1/sync", final, &value.body)
				value.end = time.Now()
				done <- value
			}()
			var page persistence.SyncPage
			begin := time.Now()
			err := behind.call(ctx, "POST", "/v1/sync", cursor, &page)
			end := time.Now()
			quiet := <-done
			if quiet.err != nil || string(quiet.body) != "{}" {
				t.Fatal("current reader received changes", quiet.err)
			}
			if quiet.begin.Before(end) && quiet.end.After(begin) {
				durations = append(durations, quiet.end.Sub(quiet.begin))
			}
			if err != nil || len(page.Queues[pool]) != count || verifyQueuePage(key, behind.Access, cursor, page) != nil {
				t.Fatal("invalid catch-up page", count, err)
			}
			if verifyQueuePage(key, current.Access, cursor, page) == nil {
				t.Fatal("queue signature crossed devices")
			}
			cursor.Queues = map[string]int64{pool: page.Queues[pool][count-1].Revision}
		}
		if cursor.Queues[pool] != final.Queues[pool] {
			t.Fatal("catch-up missed final revision")
		}
	}
	events := current.metrics.Snapshot("display", "fixture", 0).Events
	if len(events) != 20 || len(durations) == 0 {
		t.Fatal("missing concurrent measurements")
	}
	for _, event := range events {
		if event.Operation != "http-sync" || event.Failed || event.Received != 2 {
			t.Fatal("unexpected quiet HTTP response", event.Received)
		}
	}
	slices.Sort(durations)
	n := len(durations)
	median := (durations[(n-1)/2] + durations[n/2]) / 2
	t.Logf("quiet sync during signed queue catch-up: %d/20 overlapping calls, 2 body bytes, median %v, p95 %v", n, median, durations[(95*n-1)/100])
}

// Manipulate only the fixture owner's result file. Neither recovery from
// storage loss nor another administrator may create a second execution.
func checkArtifactRecovery(t *testing.T, artifacts string, db *persistence.DB, submitter, paired, other *WorkerClient) {
	t.Helper()
	ctx := t.Context()
	const pool, task, prompt = "interactive", "sync-test", "Apparat"
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	access, err := other.WhoAmI(ctx)
	check(err)
	if !access.Admin || access.User == submitter.Access.User || paired.Access.User != submitter.Access.User || paired.Access.Device == submitter.Access.Device {
		t.Fatal("need two authorized submitter devices and an independent administrator")
	}
	want := fmt.Sprintf("%x\n", sha256.Sum256([]byte(prompt)))
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(want)))
	path := filepath.Join(artifacts, digest)
	receipt, err := db.ResultReceipt(ctx, submitter.Access, pool, task, digest)
	check(err)
	if !receipt.Valid(submitter.Worker) || receipt.Fence != 1 {
		t.Fatal("missing initial signed attempt")
	}
	visible := func() {
		t.Helper()
		for _, c := range []*WorkerClient{submitter, paired} {
			got, err := c.Result(ctx, pool, task)
			if err != nil || got != want {
				t.Fatal("authorized result unavailable", err)
			}
		}
		got, err := other.Result(ctx, pool, task)
		if !errors.Is(err, ErrDenied) || got != "" {
			t.Fatal("administrator received another user's result")
		}
	}
	visible()
	check(os.Rename(path, path+".saved"))
	for _, damaged := range []string{"", "short", want + "x", "x" + want[1:]} {
		if damaged != "" {
			check(os.WriteFile(path, []byte(damaged), 0600))
		}
		check(paired.SubmitHash(ctx, pool, task, prompt))
		for _, c := range []*WorkerClient{submitter, paired} {
			got, err := c.Result(ctx, pool, task)
			if !errors.Is(err, ErrDenied) || got != "" {
				t.Fatal("missing or invalid output was returned")
			}
		}
	}
	check(os.Remove(path))
	check(os.Rename(path+".saved", path))
	visible()
	after, err := db.ResultReceipt(ctx, submitter.Access, pool, task, digest)
	check(err)
	changes, err := paired.QueueChanges(ctx, pool, 3)
	check(err)
	if len(changes) != 0 || !after.Valid(submitter.Worker) || !slices.Equal(receipt.Signature, after.Signature) {
		t.Fatal("retry changed signed result or advanced queue")
	}
}
