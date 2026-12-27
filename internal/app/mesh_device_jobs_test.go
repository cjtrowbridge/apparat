// Exercise owner-only job transitions over real TLS and a separate transit path.
// All identities, service grants, payloads and artifacts are disposable.
package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMeshDeviceJobs(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	actor := workspaceActor{identity.NewPersonal(dir), fixtureDevice(t)}
	mustInference(t, actor.person.Create("Owner", []byte("fixture password")))
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := workerFixture(t, actor.person, actor.device, provider.port)
	origin, relay := routeFixtureClients(t, actor.person, actor.device, provider.port, &target)
	client := target.c
	access := client.Access
	runner := workerFixture(t, actor.person, actor.device, provider.port)
	keys := runner.p.keys
	executor := identity.Fingerprint(keys.Public())
	const pool = "direct jobs"
	var head persistence.PolicyCursor
	change := func(edit identity.PolicyEdit) {
		t.Helper()
		edit.Cluster, edit.Base, edit.ID = access.Cluster, head.Revision, fmt.Sprintf("device-%d", head.Revision)
		event, err := client.ChangePolicy(ctx, actor.person, actor.device, edit, head.Hash)
		mustInference(t, err)
		head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	}
	change(identity.PolicyEdit{Kind: "order_on_worker", Target: target.peer.ID, Value: access.User, Service: access.Device})
	change(identity.PolicyEdit{Kind: "add_pool", Pool: pool})
	change(identity.PolicyEdit{Kind: "pool_service", Pool: pool, Target: target.peer.ID, Service: persistence.HashService, Value: "add"})
	next := func() string {
		id, e := domain.NewID(time.Now(), nil)
		mustInference(t, e)
		return id
	}
	j := persistence.DeviceJob{Version: 1, ID: next(), Cluster: access.Cluster, Owner: target.peer.ID, Pool: pool, Executor: executor, Service: persistence.DirectHash, Input: "example"}
	submit := func(job persistence.DeviceJob) error {
		return client.SubmitDeviceJob(ctx, origin.database, job)
	}
	if submit(j) == nil {
		t.Fatal("local enrollment allowed delegation")
	}
	grant := identity.PolicyEdit{Kind: "pool_service", Pool: pool, Target: executor, Service: persistence.DirectHash, Value: "add"}
	change(grant)
	mustInference(t, submit(j))
	mustInference(t, submit(j))
	other := j
	other.Input = "different"
	if submit(other) == nil || client.Cancel(ctx, pool, j.ID) == nil {
		t.Fatal("conflict or cancellation through legacy route accepted")
	}
	// The worker's TLS certificate must identify the enrolled executor even
	// when its HTTP request traverses the same pinned relay as the submitter.
	route := func(call context.Context, _, _ string) (net.Conn, error) {
		return origin.meshDial(call, access.Cluster, target.peer.ID)
	}
	peer, err := httpapi.NewDeviceExecutor(target.peer, keys, route)
	mustInference(t, err)
	defer peer.Close()
	wrong, err := httpapi.NewDeviceExecutor(target.peer, fixtureDevice(t), route)
	mustInference(t, err)
	defer wrong.Close()
	_, err = wrong.Claim(ctx, pool, next())
	if err == nil {
		t.Fatal("unauthorized worker polled queue")
	}
	poll := next()
	lease, err := peer.Claim(ctx, pool, poll)
	mustInference(t, err)
	if lease.Job != j || lease.Fence != 1 {
		t.Fatal("wrong assignment")
	}
	again, err := peer.Claim(ctx, pool, poll)
	mustInference(t, err)
	if lease != again {
		t.Fatal("lost claim acknowledgement created a new attempt")
	}
	empty, err := peer.Claim(ctx, pool, next())
	mustInference(t, err)
	if empty.Lease != "" {
		t.Fatal("leased occupied job")
	}
	for range 2 {
		mustInference(t, peer.Update(ctx, lease, lease.Until+5000, nil))
	}
	result, err := lease.Execute(keys)
	mustInference(t, err)
	bad := result
	bad.Hash = "not a hash"
	if peer.Update(ctx, lease, 0, &bad) == nil {
		t.Fatal("invalid result accepted")
	}
	change(identity.PolicyEdit{Kind: "pool_service", Pool: pool, Target: identity.Fingerprint(actor.device.Public()), Service: persistence.DirectHash, Value: "add"})
	fake, err := httpapi.NewDeviceExecutor(target.peer, actor.device, route)
	mustInference(t, err)
	defer fake.Close()
	copied := lease
	copied.Job.Executor = access.Device
	if fake.Update(ctx, copied, 0, &result) == nil {
		t.Fatal("another enrolled peer completed the lease")
	}
	grant.Value = "remove"
	change(grant)
	if peer.Update(ctx, lease, 0, &result) == nil {
		t.Fatal("withdrawn executor completed the lease")
	}
	expired, err := client.QueueChanges(ctx, pool, 3)
	mustInference(t, err)
	if len(expired) != 1 || expired[0].Revision != 4 {
		t.Fatal("revocation lost queue cursor")
	}
	grant.Value = "add"
	change(grant)
	if peer.Update(ctx, lease, 0, &result) == nil {
		t.Fatal("restored grant revived old lease")
	}
	lease, err = peer.Claim(ctx, pool, next())
	mustInference(t, err)
	result, err = lease.Execute(keys)
	mustInference(t, err)
	mustInference(t, peer.Update(ctx, lease, 0, &result))
	confirmed, err := client.DeviceJobStatus(ctx, origin.database, j.ID, false)
	mustInference(t, err)
	stale := confirmed
	stale.State, stale.Result = "running", nil
	if origin.database.RememberDeviceStatus(ctx, access, stale) == nil {
		t.Fatal("late running status overwrote terminal receipt")
	}
	relay.Keys.Lock()
	_, err = client.DeviceJobStatus(ctx, origin.database, j.ID, false)
	if err == nil {
		t.Fatal("read bypassed route loss")
	}
	last, err := origin.database.LastDeviceStatus(ctx, access, target.peer.ID, j.ID)
	mustInference(t, err)
	if last.State != "succeeded" || last.Result == nil {
		t.Fatal("lost last confirmed result")
	}
	backup := addBackupRelay(t, origin, target, actor.person, dir)
	mustInference(t, peer.Update(ctx, lease, 0, &result))
	status, err := client.DeviceJobStatus(ctx, origin.database, j.ID, false)
	mustInference(t, err)
	if status.State != "succeeded" || status.Fence != 2 || status.Result == nil || status.Result.Hash != result.Hash {
		t.Fatal("lost authoritative result")
	}
	backup.Keys.Lock()
	mustInference(t, relay.Keys.Unlock(""))
	changes, err := client.QueueChanges(ctx, pool, 0)
	mustInference(t, err)
	if len(changes) != 6 || changes[5].State != "succeeded" {
		t.Fatal("duplicate transition", len(changes))
	}
	j.ID = next()
	mustInference(t, submit(j))
	for range 2 {
		_, err = client.DeviceJobStatus(ctx, origin.database, j.ID, true)
		mustInference(t, err)
	}

	j.ID = next()
	mustInference(t, submit(j))
	roster := domain.InferenceRoster{Cluster: access.Cluster, Peers: []domain.InferencePeer{target.peer, runner.peer}}
	mustInference(t, runner.p.install(ctx, roster))
	runner.p.pollDirectJobs(ctx)
	status, err = client.DeviceJobStatus(ctx, origin.database, j.ID, false)
	mustInference(t, err)
	if status.State != "queued" {
		t.Fatal("executor polled before local enrollment")
	}
	// A policy write can itself cross the ordinary 64-event retention boundary.
	previous := j
	j.Pool, j.ID = "withdrawal history", next()
	change(identity.PolicyEdit{Kind: "add_pool", Pool: j.Pool})
	change(identity.PolicyEdit{Kind: "pool_service", Pool: j.Pool, Target: j.Owner, Service: persistence.HashService, Value: "add"})
	withdrawal := grant
	withdrawal.Pool = j.Pool
	change(withdrawal)
	change(identity.PolicyEdit{Kind: "pool_history", Pool: j.Pool, Target: j.Owner, Value: "1"})
	mustInference(t, submit(j))
	held, err := peer.Claim(ctx, j.Pool, next())
	mustInference(t, err)
	for i := int64(1); i <= 61; i++ {
		mustInference(t, peer.Update(ctx, held, held.Until+i, nil))
	}
	withdrawal.Value = "remove"
	change(withdrawal)
	history, err := client.QueueChanges(ctx, j.Pool, 0)
	mustInference(t, err)
	if len(history) != 1 || history[0].Revision != 64 || history[0].ID != j.ID {
		t.Error("withdrawal missed retention boundary", len(history))
	}
	withdrawal.Value = "add"
	change(withdrawal)
	withdrawal.Value = "remove"
	change(withdrawal)
	extra, err := client.QueueChanges(ctx, j.Pool, 64)
	mustInference(t, err)
	if len(extra) != 0 {
		t.Error("unchanged expired lease advanced history", len(extra))
	}
	withdrawal.Value = "add"
	change(withdrawal)
	reclaimed, err := peer.Claim(ctx, j.Pool, next())
	mustInference(t, err)
	if reclaimed.Fence != held.Fence+1 || reclaimed.Job != j {
		t.Fatal("withdrawal lost the fenced assignment")
	}
	ownerGrant := identity.PolicyEdit{Kind: "pool_service", Target: j.Owner, Pool: j.Pool, Service: persistence.HashService, Value: "add"}
	selection := identity.PolicyEdit{Kind: "device_pools", Target: j.Owner, Value: `["direct jobs","withdrawal history"]`}
	change(selection)
	unrelated := ownerGrant
	unrelated.Target = executor
	change(unrelated)
	unrelated.Value = "remove"
	change(unrelated)
	mustInference(t, peer.Update(ctx, reclaimed, reclaimed.Until, nil))
	for i, restore := range []identity.PolicyEdit{ownerGrant, selection} {
		stale, err := reclaimed.Execute(keys)
		mustInference(t, err)
		remove := restore
		remove.Value = "remove"
		if remove.Kind == "device_pools" {
			remove.Value = `["direct jobs"]`
		}
		change(remove)
		change(restore)
		if peer.Update(ctx, reclaimed, 0, &stale) == nil || peer.Update(ctx, reclaimed, reclaimed.Until, nil) == nil {
			t.Fatal("restoring owner assignment revived lease", restore.Kind)
		}
		rows, err := client.QueueChanges(ctx, j.Pool, int64(65+2*i))
		mustInference(t, err)
		if len(rows) != 1 || rows[0].Revision != int64(66+2*i) {
			t.Fatal("owner withdrawal lost queue progress", restore.Kind, len(rows))
		}
		fence := reclaimed.Fence
		reclaimed, err = peer.Claim(ctx, j.Pool, next())
		mustInference(t, err)
		if reclaimed.Job != j || reclaimed.Fence != fence+1 {
			t.Fatal("owner withdrawal failed to advance fence")
		}
	}
	_, err = client.DeviceJobStatus(ctx, origin.database, j.ID, true)
	mustInference(t, err)
	j = previous
	client = runner.c
	head = persistence.PolicyCursor{}
	change(identity.PolicyEdit{Kind: "order_on_worker", Target: executor, Value: access.User, Service: access.Device})
	change(identity.PolicyEdit{Kind: "add_pool", Pool: pool})
	change(identity.PolicyEdit{Kind: "pool_service", Pool: pool, Target: target.peer.ID, Service: persistence.HashService, Value: "add"})
	change(grant)
	runner.p.pollDirectJobs(ctx)
	status, err = target.c.DeviceJobStatus(ctx, origin.database, j.ID, false)
	mustInference(t, err)
	if status.State != "succeeded" || status.Fence != 1 {
		t.Fatal("enrolled executor failed to complete job", status.State)
	}
	// The HTTP client escapes ampersands and control bytes as six ASCII
	// bytes each. Hash the full decoded value, including its final byte.
	client = target.c
	for _, input := range []string{strings.Repeat("&", 4096), strings.Repeat("\x00", 4093) + "雪"} {
		id := next()
		mustInference(t, client.SubmitHash(ctx, pool, id, input))
		mustInference(t, client.SubmitHash(ctx, pool, id, input))
		body, err := client.Result(ctx, pool, id)
		mustInference(t, err)
		want := fmt.Sprintf("%x", sha256.Sum256([]byte(input)))
		if body != want+"\n" || client.SubmitHash(ctx, pool, next(), input+"x") == nil {
			t.Fatal("local hash input limit or result mismatch")
		}
		j.ID, j.Input = next(), input
		mustInference(t, submit(j))
		mustInference(t, submit(j))
		runner.p.pollDirectJobs(ctx)
		status, err = client.DeviceJobStatus(ctx, origin.database, j.ID, false)
		mustInference(t, err)
		if status.Result == nil || status.Result.Hash != want || status.Fence != 1 {
			t.Fatal("direct hash result mismatch")
		}
		j.ID, j.Input = next(), input+"x"
		if submit(j) == nil {
			t.Fatal("oversized direct input accepted")
		}
	}
}

// The requester vanishes after admission. No change poll may drive execution.
func TestOfflineHashAssignment(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := workerFixture(t, actor.person, actor.device, provider.port)
	origin, relay := routeFixtureClients(t, actor.person, actor.device, provider.port, &target)
	reader := target.c
	access := reader.Access
	db := target.p.db
	node := target.p.runtime
	node.config.WorkerService = true
	const pool = "offline"
	var head persistence.PolicyCursor
	for _, edit := range []identity.PolicyEdit{
		{Kind: "order_on_worker", Target: target.peer.ID, Value: access.User, Service: access.Device},
		{Kind: "add_pool", Pool: pool},
		{Kind: "pool_service", Pool: pool, Target: target.peer.ID, Service: persistence.HashService, Value: "add"},
	} {
		edit.Cluster, edit.Base, edit.ID = access.Cluster, head.Revision, edit.Kind
		event, err := reader.ChangePolicy(ctx, actor.person, actor.device, edit, head.Hash)
		mustInference(t, err)
		head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	}
	mustInference(t, db.SubmitHash(ctx, access, pool, "expired", "first"))
	old, err := db.LeaseHash(ctx, access.Cluster, target.peer.ID, time.Now().Add(-2*time.Minute))
	mustInference(t, err)
	mustInference(t, db.SubmitHash(ctx, access, pool, "pending", "second"))
	relay.Keys.Lock()
	target.stop()
	node.Keys.Lock()
	mustInference(t, db.Close())
	restored := target.store.reopen(t)
	db = restored.db
	node = &Runtime{database: db, inference: restored, Keys: restored.keys, config: node.config, state: "ready"}
	artifacts := filepath.Join(node.config.ArtifactsDir, "pool")
	node.Keys.Lock()
	mustInference(t, httpapi.ResumeLocalHash(ctx, db, artifacts, node.Keys))
	mustInference(t, node.Keys.Unlock(""))
	rows, err := db.QueueAfter(ctx, access, pool, 0)
	mustInference(t, err)
	if len(rows) != 3 {
		t.Fatal("locked worker attempted recovery")
	}
	work, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go node.supervise(work, NewServices(db, nil, time.Now, nil), done)
	defer func() {
		cancel()
		<-done
	}()
	deadline := time.Now().Add(14 * time.Second)
	for {
		rows, err := db.QueueAfter(ctx, access, pool, 0)
		mustInference(t, err)
		if len(rows) == 7 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no offline recovery, got %d of 7 transitions", len(rows))
		}
		time.Sleep(100 * time.Millisecond)
	}
	body := fmt.Sprintf("%x\n", sha256.Sum256([]byte(old.Prompt)))
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	if db.CommitResult(ctx, old, node.Keys, digest, time.Now()) == nil {
		t.Fatal("expired attempt completed after recovery")
	}
	listener, err := net.Listen("tcp", target.peer.Address)
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(listener, artifacts, db, node.Keys)
	defer func() {
		_ = server.Close()
	}()
	mustInference(t, relay.Keys.Unlock(""))
	reader, err = origin.openWorkerPaths(ctx, domain.ClusterDevice{Address: "127.0.0.1:1", Fingerprint: target.peer.ID, Cluster: access.Cluster})
	mustInference(t, err)
	for id, prompt := range map[string]string{"expired": "first", "pending": "second"} {
		result, err := reader.Result(ctx, pool, id)
		mustInference(t, err)
		if result != fmt.Sprintf("%x\n", sha256.Sum256([]byte(prompt))) {
			t.Fatal("wrong recovered result")
		}
	}
}
