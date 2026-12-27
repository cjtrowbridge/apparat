// Exercise a lost ordering installation with a surviving personal identity.
// Check durable revocation and policy history after a database restart.
package persistence

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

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
	epoch = 1
	edit.Kind = "revoke_device"
	edit.ID = "revoke-retired-device"
	edit.Target = identity.Fingerprint(nodes[1].Public())
	proposal, err = owner.Propose(nodes[2], edit)
	if err != nil {
		t.Fatal(err)
	}
	event, err = db.CommitPolicy(ctx, proposal, nodes[0])
	if err != nil {
		t.Fatal("revoking retired device", err)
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
