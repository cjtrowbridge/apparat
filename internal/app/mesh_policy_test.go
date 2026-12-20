// Exercise policy and pool catch-up on the same authenticated route.
// Retain only disposable reader state over the restart and role changes.
package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMeshPolicyRecovery(t *testing.T) {
	ctx := t.Context()
	owner := fixtureActor(t, "Owner")
	member := fixtureActor(t, "Second")
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := workerFixture(t, owner.person, owner.device, provider.port)
	pin := target.peer.ID
	admin := target.c
	access := admin.Access
	login := func() *httpapi.WorkerClient {
		t.Helper()
		c, err := httpapi.OpenWorker(ctx, target.peer.Address, pin, member.person, member.device)
		mustInference(t, err)
		return c
	}
	guest := login()
	var head persistence.PolicyCursor
	change := func(edit identity.PolicyEdit) {
		t.Helper()
		edit.Cluster, edit.Base, edit.ID = access.Cluster, head.Revision, fmt.Sprintf("owner-%d", head.Revision)
		event, err := admin.ChangePolicy(ctx, owner.person, owner.device, edit, head.Hash)
		mustInference(t, err)
		head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	}
	change(identity.PolicyEdit{Kind: "order_on_worker", Target: pin, Value: access.User, Service: access.Device})
	role := func(value string) {
		change(identity.PolicyEdit{Kind: "user_role", Target: guest.Access.User, Value: value})
	}
	role("admin")
	const pool = "fixture"
	change(identity.PolicyEdit{Kind: "add_pool", Pool: pool})
	change(identity.PolicyEdit{Kind: "pool_service", Pool: pool, Target: pin, Service: persistence.HashService, Value: "add"})
	target.c = login()
	origin, relay := routeFixtureClients(t, member.person, member.device, provider.port, &target)
	reader := target.c
	if !reader.Access.Admin || reader.Access.User == access.User {
		t.Fatal("expected independent administrator")
	}
	edit := identity.PolicyEdit{Cluster: access.Cluster, ID: "independent", Base: head.Revision, Kind: "poll_seconds", Value: "90"}
	event, err := reader.ChangePolicy(ctx, member.person, member.device, edit, head.Hash)
	mustInference(t, err)
	edit.ID = "stale"
	_, err = admin.ChangePolicy(ctx, owner.person, owner.device, edit, head.Hash)
	if err == nil {
		t.Fatal("stale edit committed")
	}
	head = persistence.PolicyCursor{Revision: edit.Base + 1, Hash: event.Hash()}
	for head.Revision < 66 {
		change(identity.PolicyEdit{Kind: "poll_seconds", Value: fmt.Sprint(100 + head.Revision)})
	}
	for i := range 64 {
		mustInference(t, target.p.db.SubmitHash(ctx, reader.Access, pool, fmt.Sprint(i), "fixture"))
	}
	path := filepath.Join(t.TempDir(), "reader.db")
	open := func() *persistence.DB {
		db, err := persistence.Open(ctx, path)
		mustInference(t, err)
		mustInference(t, db.Migrate(ctx))
		t.Cleanup(func() {
			_ = db.Close()
		})
		return db
	}
	db := open()
	syncReader := func() {
		t.Helper()
		_, err := reader.Sync(ctx, db)
		mustInference(t, err)
	}
	cursor := func() persistence.PolicyCursor {
		c, err := db.ReplicaPolicyCursor(ctx, pin, reader.Access)
		mustInference(t, err)
		return c
	}
	syncReader()
	syncReader()
	first := cursor()
	snapshot, queues, err := db.LocalReplica(ctx, pin, reader.Access)
	mustInference(t, err)
	if queues.Queues[pool] != 64 || first.Revision != 64 {
		t.Fatal("expected both first pages")
	}
	delayed, err := reader.Policy(ctx, first)
	mustInference(t, err)
	relay.Keys.Lock()
	_, err = reader.Sync(ctx, db)
	if err == nil || cursor() != first {
		t.Fatal("interruption changed installed policy")
	}
	mustInference(t, db.Close())
	db = open()
	mustInference(t, relay.Keys.Unlock(""))
	syncReader()
	if cursor() != head {
		t.Fatal("receipt chain did not resume after restart")
	}
	role("approved")
	_, err = reader.Sync(ctx, db)
	if err == nil {
		t.Fatal("stale administrator session did not request fresh login")
	}
	downgraded, _, err := db.LocalReplica(ctx, pin, reader.Access)
	mustInference(t, err)
	if downgraded.View.Admin || downgraded.View.Governance != nil || cursor().Revision != 0 || downgraded.View.Revision <= snapshot.View.Revision {
		t.Fatal("demoted reader retained administrative state")
	}
	err = db.ApplyReceiptPage(ctx, pin, reader.Access, snapshot, first, delayed)
	if err == nil || cursor().Revision != 0 {
		t.Fatal("delayed policy page restored withdrawn access")
	}
	_, err = reader.Policy(ctx, persistence.PolicyCursor{})
	if !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("demoted user could read policy")
	}
	role("admin")
	reader, err = origin.openWorkerPaths(ctx, domain.ClusterDevice{Address: "127.0.0.1:1", Fingerprint: pin, Cluster: access.Cluster})
	mustInference(t, err)
	for range 3 {
		syncReader()
	}
	if cursor() != head {
		t.Fatal("new administrator session did not rebuild receipts")
	}
}
