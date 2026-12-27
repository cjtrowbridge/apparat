// Exercise a lost ordering installation with a surviving personal identity.
// Check durable revocation and policy history after a database restart.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestLostOrderingDeviceRecovery(t *testing.T) {
	ctx := context.Background()
	path := t.TempDir() + "/worker.db"
	db, err := Open(ctx, path)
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
	nodes := []*identity.Session{}
	for _, name := range []string{"worker-fixture", "original-fixture", "replacement-fixture"} {
		keys := identity.NewSession(t.TempDir())
		err = keys.Install(nil, "", "plain", "", "", true)
		if err != nil {
			t.Fatal(err)
		}
		err = keys.SetHostname(name)
		if err != nil {
			t.Fatal(err)
		}
		nodes = append(nodes, keys)
	}
	owner := identity.NewPersonal(t.TempDir())
	err = owner.Create("Owner", []byte("regression password"))
	if err != nil {
		t.Fatal(err)
	}
	var access Access
	worker := identity.Fingerprint(nodes[0].Public())
	err = db.ConfirmOwner(ctx, worker, owner.Fingerprint())
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range nodes[1:] {
		login, err := owner.SignLogin(device, worker, identity.ClaimDigest("challenge"))
		if err != nil {
			t.Fatal(err)
		}
		access, err = db.Login(ctx, login)
		if err != nil {
			t.Fatal(err)
		}
	}
	epoch := uint64(0)
	edit := identity.PolicyEdit{ID: "recover", Kind: "recover_order", Cluster: access.Cluster, Epoch: &epoch, Value: access.User, Service: identity.Fingerprint(nodes[1].Public()), Target: worker}
	proposal, err := owner.Propose(nodes[2], edit)
	if err != nil {
		t.Fatal(err)
	}
	event, err := db.CommitPolicy(ctx, proposal, nodes[0])
	if err != nil {
		t.Fatal(err)
	}
	view, err := db.Governance(ctx, access)
	if err != nil || view.Epoch != 1 || view.Authority != worker || identity.Fingerprint(view.OriginalDevice.Binding.Device) != edit.Service || view.Head.Hash != event.Hash() {
		t.Fatal("failed to fence old authority", err)
	}
	edit.ID = "stale"
	edit.Kind = "poll_seconds"
	edit.Value = "200"
	edit.Base = 1
	proposal, err = owner.Propose(nodes[1], edit)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.CommitPolicy(ctx, proposal, nodes[1])
	if err == nil {
		t.Fatal("retired authority accepted")
	}
	_, err = db.CommitPolicy(ctx, proposal, nodes[0])
	if err == nil {
		t.Fatal("stale epoch accepted")
	}
	original := access
	original.Device = identity.Fingerprint(nodes[1].Public())
	oldGrant, releaseOld, err := db.WatchModelSetup(ctx, original, worker)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseOld()
	currentGrant, releaseCurrent, err := db.WatchModelSetup(ctx, access, worker)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseCurrent()
	epoch = 1
	edit.Kind = "revoke_device"
	edit.ID = "revoke-retired-device"
	edit.Target = identity.Fingerprint(nodes[1].Public())
	proposal, err = owner.Propose(nodes[2], edit)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.CommitPolicy(ctx, proposal, nodes[1])
	if err == nil || oldGrant.Err() != nil || currentGrant.Err() != nil {
		t.Fatal("rejected proposal changed setup authorization")
	}
	event, err = db.CommitPolicy(ctx, proposal, nodes[0])
	if err != nil {
		t.Fatal("revoking retired device", err)
	}
	if oldGrant.Err() == nil || currentGrant.Err() != nil {
		t.Fatal("revocation must stop only the affected device's setup")
	}
	_, _, err = db.WatchModelSetup(ctx, original, worker)
	if !errors.Is(err, domain.ErrSetupDenied) {
		t.Fatal("revoked device acquired another setup watch", err)
	}
	releaseCurrent()
	if len(db.routes) != 0 {
		t.Fatal("setup watch leaked")
	}
	_, err = db.CurrentAccess(ctx, access.Cluster, access.User, edit.Target)
	if err == nil {
		t.Fatal("revoked device retained access")
	}

	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = reopened.Close()
	}()
	err = reopened.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = reopened.CurrentAccess(ctx, access.Cluster, access.User, edit.Target)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("retired device access after restart", err)
	}
	for _, device := range nodes[1:] {
		login, err := owner.SignLogin(device, worker, identity.ClaimDigest("after-restart"))
		if err != nil || !login.Valid() {
			t.Fatal("invalid fresh proof", err)
		}
		active, err := reopened.Login(ctx, login)
		if device == nodes[1] {
			if err == nil {
				t.Fatal("revoked device rejoined after restart")
			}
			continue
		}
		if err != nil || active != access || !active.Admin {
			t.Fatal("replacement lost access after restart", err)
		}
	}
	current, err := reopened.CurrentAccess(ctx, access.Cluster, access.User, access.Device)
	if err != nil || current != access {
		t.Fatal("replacement access did not persist", err)
	}
	after, err := reopened.Governance(ctx, current)
	if err != nil || after.Authority != worker || after.Epoch != epoch || after.Head.Revision != 2 || after.Head.Hash != event.Hash() || identity.Fingerprint(after.OriginalDevice.Binding.Device) != edit.Target {
		t.Fatal("recovered policy changed after restart", err)
	}
}

func TestRouteWithdrawalScope(t *testing.T) {
	ctx := t.Context()
	db := serviceDB(t)
	person := identity.NewPersonal(t.TempDir())
	key := identity.NewSession(t.TempDir())
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(person.Create("Owner", []byte("test password")))
	check(key.Install(nil, "", "plain", "", "", true))
	cluster := identity.ClaimDigest("cluster")
	peer := identity.ClaimDigest("bridge")
	edit := func(id, state string, rev uint64) identity.Proposal {
		t.Helper()
		p, err := person.Propose(key, identity.PolicyEdit{Cluster: cluster, ID: id, Kind: "device_participation", Target: peer, Base: rev, Value: state})
		check(err)
		return p
	}
	var called []string
	watch := func(c, id, label string) func() {
		t.Helper()
		stop, err := db.WatchRoute(ctx, c, [3]string{id}, func() {
			called = append(called, label)
		})
		check(err)
		return stop
	}
	release := watch(cluster, peer, "released")
	release()
	release()
	other := watch(identity.ClaimDigest("other"), peer, "other cluster")
	watch(cluster, identity.ClaimDigest("neighbor"), "other peer")
	old := watch(cluster, peer, "old")
	check(db.SaveParticipation(ctx, edit("active", "active", 2), false))
	check(db.SaveParticipation(ctx, edit("late", "paused", 1), false))
	bad := edit("invalid", "paused", 3)
	bad.Edit.Base++
	if db.SaveParticipation(ctx, bad, false) == nil || len(called) != 0 {
		t.Fatal("unchanged permission interrupted a stream")
	}
	pause := edit("pause", "paused", 3)
	check(db.SaveParticipation(ctx, pause, false))
	old()
	_, err := db.WatchRoute(ctx, cluster, [3]string{peer}, func() {
		t.Error("blocked watch was retained")
	})
	if err == nil {
		t.Fatal("allowed a new stream while paused")
	}
	check(db.SaveParticipation(ctx, edit("resume", "active", 4), false))
	watch(cluster, peer, "new")
	check(db.SaveParticipation(ctx, pause, false))
	if !slices.Equal(called, []string{"old"}) {
		t.Fatal("wrong route interrupted", called)
	}
	check(db.SaveParticipation(ctx, edit("joining", "joining", 5), false))
	other()
	check(db.Close())
	if !slices.Equal(called, []string{"old", "new", "other peer"}) || len(db.routes) != 0 {
		t.Fatal("wrong routes at shutdown", called)
	}
}

// Device removal also narrows a directory when the administrator role is
// unchanged. Check the stored map separately from the display projection.
func TestCachedHardwareScope(t *testing.T) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	path := t.TempDir() + "/reader.db"
	db, err := Open(ctx, path)
	check(err)
	defer func() {
		check(db.Close())
	}()
	check(db.Migrate(ctx))
	key := identity.NewSession(t.TempDir())
	check(key.Install(nil, "", "plain", "", "", true))
	worker := identity.Fingerprint(key.Public())
	a := Access{Cluster: "c", User: "owner", Device: "reader", Admin: true}
	check(db.SaveWorkerAccess(ctx, "worker", "127.0.0.1:1", worker, a))
	view := func(extra ...string) SyncPage {
		t.Helper()
		_, cursor, err := db.LocalReplica(ctx, worker, a)
		check(err)
		r := Replica{Domain: "apparat/worker-replica/v1", Worker: worker, Cluster: a.Cluster, User: a.User, Device: a.Device, Admin: a.Admin, Revision: cursor.Revision + 1}
		for _, id := range append([]string{a.Device, "visible"}, extra...) {
			r.Devices = append(r.Devices, domain.PoolDevice{ID: id})
		}
		body, err := json.Marshal(r)
		check(err)
		sig, err := key.Sign(body)
		check(err)
		return SyncPage{Snapshot: &SignedReplica{Key: key.Public(), View: r, Signature: sig}}
	}
	check(db.ApplyReplica(ctx, worker, a, SyncCursor{}, view("removed")))
	keep := map[string]domain.HardwareCapacity{worker: {Threads: 4}, a.Device: {Threads: 6}, "visible": {Threads: 8}}
	before := maps.Clone(keep)
	before["removed"] = domain.HardwareCapacity{Threads: 12}
	check(db.SaveHardware(ctx, worker, a, before))
	stored := func(want map[string]domain.HardwareCapacity) {
		t.Helper()
		var raw []byte
		check(db.sql.QueryRowContext(ctx, "SELECT hardware FROM claimed_workers WHERE worker=?", worker).Scan(&raw))
		var got map[string]domain.HardwareCapacity
		if raw != nil {
			check(json.Unmarshal(raw, &got))
		}
		if !maps.Equal(got, want) {
			t.Fatal("stored capacity does not match signed visibility")
		}
	}
	stored(before)
	_, cursor, err := db.LocalReplica(ctx, worker, a)
	check(err)
	broken := view()
	broken.Queues = map[string][]QueueChange{"unexpected": {{ID: "task", Revision: 1}}}
	if db.ApplyReplica(ctx, worker, a, cursor, broken) == nil {
		t.Fatal("invalid queue page replaced the directory")
	}
	stored(before)
	check(db.ApplyReplica(ctx, worker, a, cursor, view()))
	stored(keep)
	check(db.SaveHardware(ctx, worker, a, before))
	stored(keep)
	if len(before) != 4 {
		t.Fatal("mutated the caller's delayed sample")
	}
	// Simulate an older release retaining a broader map after synchronization.
	raw, err := json.Marshal(before)
	check(err)
	_, err = db.sql.ExecContext(ctx, "UPDATE claimed_workers SET hardware=?", raw)
	check(err)
	check(db.Close())
	db, err = Open(ctx, path)
	check(err)
	check(db.Migrate(ctx))
	rows, err := db.WorkerSummaries(ctx, a.User, a.Device)
	check(err)
	if len(rows) != 1 || !maps.Equal(rows[0].Hardware, keep) {
		t.Fatal("reopened directory exposed a withdrawn device")
	}
	check(db.ForgetReplica(ctx, worker, a))
	check(db.SaveHardware(ctx, worker, a, before))
	stored(nil)
}
