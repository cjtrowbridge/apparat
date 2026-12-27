// Exercise policy and pool catch-up on the same authenticated route.
// Retain only disposable reader state over the restart and role changes.
package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type policyDirectory interface {
	WorkerDirectory(context.Context) ([]domain.ClusterDevice, error)
}

func TestMeshPolicyRecovery(t *testing.T) {
	checkMeshPolicyRecovery(t, func(n *Runtime) policyDirectory {
		return n
	})
}
func checkMeshPolicyRecovery(t *testing.T, connect func(*Runtime) policyDirectory) {
	t.Helper()
	ctx := t.Context()
	owner, member := fixtureActor(t, "Owner"), fixtureActor(t, "Second")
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
	checkStaleReaderBackup(t, db, reader, pool, func() {
		role("approved")
	})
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
	other := target
	second, _ := routeFixtureClients(t, member.person, fixtureDevice(t), provider.port, &other)
	consoles := []*Runtime{origin, second}
	user := reader.Access.User
	displays := map[*Runtime]policyDirectory{origin: connect(origin), second: connect(second)}
	row := func(n *Runtime) domain.ClusterDevice {
		t.Helper()
		rows, e := displays[n].WorkerDirectory(ctx)
		mustInference(t, e)
		if len(rows) != 1 || rows[0].Fingerprint != pin {
			t.Fatal("lost pinned worker")
		}
		return rows[0]
	}
	const tag = "laya:latest"
	progress := domain.InferenceStatus{Setups: map[string]domain.ModelSetup{tag: {ID: commandID(), Phase: "Downloading", Revision: 7, Completed: 41, Total: 123}}}
	refresh := func(n *Runtime, wantAdmin bool) {
		t.Helper()
		_, e := n.syncOne(ctx, n.database, row(n), user)
		mustInference(t, e)
		c, e := n.workspaceClient(ctx, "worker-"+pin)
		mustInference(t, e)
		if row(n).AccessDenied || c.Access.Admin != wantAdmin || row(n).Admin != wantAdmin {
			t.Error("cached role disagrees with worker", wantAdmin)
		}
		n.beginWorkerReads().rememberInventory(ctx, user, pin, domain.WorkerInventory{Observed: 1})
		n.beginWorkerReads().rememberStatus(ctx, user, pin, progress)
		if row(n).Inference == nil || row(n).Inventory == nil {
			t.Fatal("missing authorized observations")
		}
	}
	for _, n := range consoles {
		refresh(n, true)
		for _, failure := range []error{context.DeadlineExceeded, errors.Join(httpapi.ErrDenied, domain.ErrWorkerSessionExpired)} {
			_ = n.beginWorkerReads().syncFailure(ctx, pin, persistence.Access{User: user, Cluster: access.Cluster, Device: identity.Fingerprint(n.Keys.Public())}, failure)
			kept := row(n)
			if !kept.Admin || kept.Inventory == nil || kept.Inference == nil {
				t.Fatal("transient failure cleared authorized state")
			}
		}
	}
	checkCapacityDemotion(t, consoles, admin, row, func() {
		role("approved")
	}, refresh)
	checkDivergentQueues(t, consoles, target, pool, role, change, refresh)
	pendingReads := pendingWorkerReads(consoles)
	closed := idleModelStreams(t, reader)
	role("blocked")
	closed()
	for _, n := range consoles {
		checkColdDirectory(t, n, connect, pin, tag, progress.Setups[tag], true)
		if n == second {
			checkWatchWithdrawal(t, n, row)
			checkColdDirectory(t, n, connect, pin, tag, progress.Setups[tag], false)
		}
		_, err = n.syncOne(ctx, n.database, row(n), user)
		if !errors.Is(err, httpapi.ErrDenied) {
			t.Fatal("expected explicit denial", err)
		}
		n.beginWorkerReads().inferenceOffline(user + "/" + pin)
		n.beginWorkerReads().rememberStatus(ctx, user, pin, progress)
		n.beginWorkerReads().rememberInventory(ctx, user, pin, domain.WorkerInventory{Observed: 1})
		w := row(n)
		if !w.AccessDenied || w.ReplicaRevision != 0 || w.Inventory != nil || w.Inference != nil || n.database.TransferReplica(ctx, user, pin, tag).Revision != 0 {
			t.Error("denied console retained worker data", w.ReplicaRevision, w.Inventory != nil, w.Inference != nil)
		}
		checkColdDirectory(t, n, connect, pin, tag, progress.Setups[tag], false)
	}
	role("approved")
	for _, n := range consoles {
		refresh(n, false)
		checkReadmission(t, pendingReads[n], user, pin, tag, row)
		checkColdDirectory(t, n, connect, pin, tag, progress.Setups[tag], true)
	}
	checkPauseWithdrawal(t, consoles, user, pin, role, refresh, row)
}

func TestMeshIdlePause(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	target := workerFixture(t, actor.person, actor.device, port)
	admin := target.c
	_, _ = routeFixtureClients(t, actor.person, actor.device, port, &target)
	closed := idleModelStreams(t, target.c)
	time.Sleep(2200 * time.Millisecond)
	pause, err := actor.person.Propose(actor.device, identity.PolicyEdit{Kind: "device_participation", Cluster: admin.Access.Cluster, Target: target.peer.ID, ID: commandID(), Base: 1, Value: "paused"})
	mustInference(t, err)
	_, err = admin.Participation(t.Context(), &pause)
	mustInference(t, err)
	closed()
}

func TestIdleWorkerLock(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	target := workerFixture(t, actor.person, actor.device, stalledModelRegistry(t))
	closed := idleModelStreams(t, target.c)
	target.p.keys.Lock()
	closed()
}

func TestModelAccessWithdrawal(t *testing.T) {
	ctx := t.Context()
	owner, guest := fixtureActor(t, "Owner"), fixtureActor(t, "Guest")
	port := stalledModelRegistry(t)
	a := workerFixture(t, owner.person, owner.device, port)
	admin := a.c
	login := func() *httpapi.WorkerClient {
		t.Helper()
		client, err := httpapi.OpenWorker(ctx, a.peer.Address, a.peer.ID, guest.person, guest.device)
		mustInference(t, err)
		return client
	}
	user := login().Access.User
	var base uint64
	var hash string
	change := func(kind, target, value, service string) {
		t.Helper()
		edit := identity.PolicyEdit{ID: commandID(), Kind: kind, Target: target, Value: value, Service: service, Cluster: admin.Access.Cluster, Base: base}
		event, err := admin.ChangePolicy(ctx, owner.person, owner.device, edit, hash)
		mustInference(t, err)
		hash = event.Hash()
		base++
	}
	change("order_on_worker", a.peer.ID, admin.Access.User, admin.Access.Device)
	change("user_role", user, "admin", "")
	a.c = login()
	_, _ = routeFixtureClients(t, guest.person, guest.device, port, &a)
	const tag = "laya:latest"
	q := domain.InferenceCommand{ID: commandID(), Operation: "install-model", Pool: "decision-generation", Model: domain.ModelRef{Worker: a.peer.ID, Name: tag, Provider: "ollama"}}
	_, err := a.c.Inference(ctx, q)
	mustInference(t, err)
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	s := &a.p.setup
	s.mu.Lock()
	err = a.p.cancelQueuedSetup(stopped, tag, s.results[tag])
	intact := s.pending != nil && s.results[tag].Phase == "Queued"
	s.mu.Unlock()
	if err == nil || !intact {
		t.Fatal("failed cancellation lost queued setup")
	}
	run, stop := context.WithTimeout(ctx, 12*time.Second)
	defer stop()
	done := make(chan bool, 1)
	go func() {
		done <- a.p.nextSetup(run)
	}()
	for s.snapshot()[tag].Completed != 32 {
		select {
		case <-done:
			t.Fatal("setup did not reach registry", s.snapshot()[tag].Phase)
		case <-run.Done():
			t.Fatal("setup did not start")
		case <-time.After(25 * time.Millisecond):
		}
	}
	change("user_role", user, "approved", "")
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("withdrawal did not stop transfer")
	}
	if s.snapshot()[tag].Phase != "Access withdrawn" {
		t.Fatal("missing withdrawal status", s.snapshot()[tag].Phase)
	}
	q.ID = commandID()
	if a.p.orderModel(ctx, a.c.Access, q) == nil {
		t.Fatal("stale role started another download")
	}
}

func TestMeshPrivateStreamPause(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	target := workerFixture(t, actor.person, actor.device, port)
	admin := target.c
	project := domain.Project{ID: "fixture", Name: "fixture", Location: t.TempDir()}
	mustInference(t, target.p.db.RegisterProject(ctx, project))
	job, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	target.p.previews.Store(job, &liveGeneration{user: admin.Access.User, stage: "working"})
	_, _ = routeFixtureClients(t, actor.person, actor.device, port, &target)
	workspace := make(chan error, 3)
	preview := make(chan error, 3)
	go func() {
		workspace <- target.c.Watch(ctx, []httpapi.Watch{{Project: project.ID, Directory: "."}}, func(httpapi.Notice) {
			workspace <- nil
		})
	}()
	go func() {
		preview <- target.c.WatchPreview(ctx, job, func(domain.PreviewFrame) {
			preview <- nil
		})
	}()
	check := func(ended bool) {
		t.Helper()
		timeout := time.NewTimer(4 * time.Second)
		defer timeout.Stop()
		for name, stream := range map[string]chan error{"preview": preview, "workspace": workspace} {
			select {
			case err := <-stream:
				if (err != nil) != ended || errors.Is(err, httpapi.ErrDenied) {
					t.Fatal("unexpected stream event", name, err)
				}
			case <-timeout.C:
				t.Fatal("idle stream timed out", name, "waiting for closure", ended)
			}
		}
	}
	check(false)
	pause, err := actor.person.Propose(actor.device, identity.PolicyEdit{Kind: "device_participation", Cluster: admin.Access.Cluster, Target: target.peer.ID, ID: commandID(), Base: 1, Value: "paused"})
	mustInference(t, err)
	_, err = admin.Participation(ctx, &pause)
	mustInference(t, err)
	check(true)
}

// Device revocation and closed registration do not replace the personal key.
func checkOwnerKeyBoundary(t *testing.T, target inferenceFixture, owner *identity.Personal, device *identity.Session, before persistence.GovernanceView) {
	t.Helper()
	ctx := t.Context()
	edit := identity.PolicyEdit{ID: commandID(), Kind: "admission_open", Value: "0", Cluster: before.Cluster, Epoch: &before.Epoch, Base: before.Head.Revision}
	event, err := target.c.ChangePolicy(ctx, owner, device, edit, before.Head.Hash)
	mustInference(t, err)
	other := fixtureActor(t, "Owner")
	worker := target.peer.ID
	if target.p.db.ConfirmOwner(ctx, worker, other.person.Fingerprint()) == nil {
		t.Fatal("owner replacement without a transition")
	}
	_, err = httpapi.OpenWorker(ctx, target.peer.Address, worker, other.person, other.device)
	if err == nil {
		t.Fatal("same display name admitted under closed registration")
	}
	restored, err := httpapi.OpenWorker(ctx, target.peer.Address, worker, owner, fixtureDevice(t))
	mustInference(t, err)
	v, err := restored.Governance(ctx)
	mustInference(t, err)
	if !restored.Access.Admin || v.Owner != before.Owner || v.RegistrationOpen || v.Authority != worker || v.Epoch != before.Epoch || v.Head.Hash != event.Hash() {
		t.Fatal("restored owner or policy head changed")
	}
}
