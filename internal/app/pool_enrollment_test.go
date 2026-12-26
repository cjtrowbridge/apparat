// Exercises the first GUI authority and worker claim path over pinned TLS.
// Disabling one pool preserves queued requests, other pools and owned attempts.
package app

import (
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestInferencePoolEnrollment(t *testing.T) {
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Pool admin", []byte("fixture password")))
	device := identity.NewSession(t.TempDir())
	mustInference(t, device.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, user, device, provider.port)
	pool := "Chat Pool"
	set := func(value string) {
		view, err := worker.c.Governance(ctx)
		mustInference(t, err)
		edit := identity.PolicyEdit{Kind: "inference_pool", Target: worker.peer.ID, Pool: pool, Cluster: view.Cluster, Epoch: &view.Epoch, Base: view.Head.Revision, ID: commandID(), Value: value}
		mustInference(t, worker.c.SetInferencePool(ctx, user, device, edit, view.Authority, view.Head.Hash))
	}
	access := func(pool, executor string, owned bool) bool {
		yes, err := worker.p.db.InferenceAccess(ctx, worker.c.Access.Cluster, user.Fingerprint(), pool, executor, owned)
		mustInference(t, err)
		return yes
	}
	if !access(pool, worker.peer.ID, false) {
		t.Fatal("new worker did not inherit pool eligibility")
	}
	set("disabled")
	if access(pool, worker.peer.ID, false) || !access(pool, "", false) || !access(pool, worker.peer.ID, true) || !access("Project Pool", worker.peer.ID, false) {
		t.Fatal("pool disable crossed an admission, drain or pool boundary")
	}
	view, err := worker.c.Governance(ctx)
	mustInference(t, err)
	var reported bool
	for _, d := range view.Devices {
		if d.ID == worker.peer.ID && d.PoolControls && len(d.DisabledPools) == 1 && d.DisabledPools[0] == pool {
			reported = true
		}
	}
	if !reported {
		t.Fatal("signed worker view did not report the disabled pool")
	}
	set("enabled")
	if !access(pool, worker.peer.ID, false) {
		t.Fatal("worker did not re-enable")
	}
}

func TestRefreshJoinRoutes(t *testing.T) {
	peers := []domain.InferencePeer{{ID: "paused", Address: "old"}, {ID: "moved", Address: "old"}, {ID: "unknown", Address: "keep"}}
	raw, err := json.Marshal(peers)
	mustInference(t, err)
	directory := []domain.ClusterDevice{{Cluster: "c", Fingerprint: "paused", Paused: true}, {Cluster: "c", Fingerprint: "moved", Address: "new"}, {Cluster: "other", Fingerprint: "unknown", Paused: true}}
	next, changed, err := refreshJoinRoutes(string(raw), directory, "c")
	mustInference(t, err)
	var got []domain.InferencePeer
	err = json.Unmarshal([]byte(next), &got)
	mustInference(t, err)
	if !changed || !slices.Equal(got, []domain.InferencePeer{{ID: "moved", Address: "new"}, peers[2]}) {
		t.Fatal("incorrect resume sources", got)
	}
	_, changed, err = refreshJoinRoutes(next, directory, "c")
	if changed || err != nil {
		t.Fatal("stable endpoints renewed a signed join", err)
	}
}

func TestMeshPoolGrants(t *testing.T) {
	ctx := t.Context()
	owner := fixtureActor(t, "Owner")
	member := fixtureActor(t, "Member")
	provider := newPriorityProvider(t, "fixture", "chosen")
	provider.release()
	target := workerFixture(t, owner.person, owner.device, provider.port)
	_, _ = routeFixtureClients(t, owner.person, owner.device, provider.port, &target)
	admin := target.c
	roster := domain.InferenceRoster{Cluster: admin.Access.Cluster, Peers: []domain.InferencePeer{target.peer}}
	status, err := admin.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: roster})
	mustInference(t, err)
	if status.Roster.Revision() != roster.Revision() {
		t.Fatal("missing voting roster")
	}
	login := func() *httpapi.WorkerClient {
		c, e := httpapi.OpenWorker(ctx, target.peer.Address, target.peer.ID, member.person, member.device)
		mustInference(t, e)
		return c
	}
	guest := login().Access.User
	var revision uint64
	var hash string
	change := func(kind, principal, pool, service, value string) {
		t.Helper()
		edit := identity.PolicyEdit{Kind: kind, ID: commandID(), Base: revision, Cluster: roster.Cluster, Target: principal, Pool: pool, Service: service, Value: value}
		v, e := admin.ChangePolicy(ctx, owner.person, owner.device, edit, hash)
		mustInference(t, e)
		revision++
		hash = v.Hash()
	}
	change("order_on_worker", target.peer.ID, "", admin.Access.Device, admin.Access.User)
	change("user_role", guest, "", "", "approved")
	target.c = login()
	_, _ = routeFixtureClients(t, member.person, member.device, provider.port, &target)
	reader := target.c
	if reader.Access.Admin || reader.Access.User != guest || reader.Access.Admission != "approved" {
		t.Fatal("expected a non-admin second user")
	}
	pools := domain.DefaultPools()
	start := time.Now()
	seq := 0
	submit := func(c *httpapi.WorkerClient, pool string, allowed bool) string {
		t.Helper()
		seq++
		id, e := domain.NewID(start.Add(time.Duration(seq)*time.Millisecond), nil)
		mustInference(t, e)
		packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
		job := domain.InferenceJob{Revision: roster.Revision(), Owner: c.Access.Device, User: c.Access.User, Pool: pool, Packet: packet}
		_, e = c.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
		if allowed {
			mustInference(t, e)
		} else if !errors.Is(e, httpapi.ErrDenied) {
			t.Fatal("expected pool denial", pool, e)
		}
		return id
	}
	read := func(c *httpapi.WorkerClient, id, state string) {
		t.Helper()
		reply, e := c.Inference(ctx, domain.InferenceCommand{Operation: "task", ID: id})
		mustInference(t, e)
		if reply.State != state || reply.Task == nil || reply.Task.Job.User != c.Access.User || reply.Task.Job.Packet.Job != id {
			t.Fatal("wrong task or state", state, reply.State)
		}
	}
	older := submit(admin, pools[3].Name, true)
	for i, pool := range pools {
		change("pool_grant", guest, pool.Name, "decision-generation", "add")
		submit(reader, pool.Name, false)
		change("pool_grant", guest, pool.Name, "text-generation", "add")
		id := submit(reader, pool.Name, true)
		read(reader, id, "queued")
		for _, operation := range []string{"task", "job-state", "result"} {
			reply, e := admin.Inference(ctx, domain.InferenceCommand{Operation: operation, ID: id})
			if !errors.Is(e, httpapi.ErrDenied) || reply.Task != nil || reply.Output != nil {
				t.Fatal("another user could read a private task", operation, e)
			}
		}
		rows, e := reader.Inference(ctx, domain.InferenceCommand{Operation: "tasks", Pool: pool.Name})
		mustInference(t, e)
		if len(rows.Tasks) != 1 || rows.Tasks[0].ID != id {
			t.Fatal("wrong personal task list")
		}
		if !target.p.dispatchNext(ctx) {
			t.Fatal("eligible job stalled")
		}
		if i == 3 {
			read(admin, older, "finished")
			read(reader, id, "queued")
			if !target.p.dispatchNext(ctx) {
				t.Fatal("job behind older peer stalled")
			}
		} else {
			read(admin, older, "queued")
		}
		read(reader, id, "finished")
		change("pool_grant", guest, pool.Name, "text-generation", "remove")
		submit(reader, pool.Name, false)
		read(reader, id, "finished")
		change("pool_grant", guest, pool.Name, "decision-generation", "remove")
	}
	// Withdraw before selection. An authorized lower-priority request must
	// remain runnable, and restoring access must resume the original ID.
	change("pool_grant", guest, pools[0].Name, "text-generation", "add")
	pending := submit(reader, pools[0].Name, true)
	change("pool_grant", guest, pools[0].Name, "text-generation", "remove")
	lower := submit(admin, pools[3].Name, true)
	if !target.p.dispatchNext(ctx) || target.p.dispatchNext(ctx) {
		t.Fatal("revoked submission ran or obstructed authorized work")
	}
	read(admin, lower, "finished")
	read(reader, pending, "queued")
	change("pool_grant", guest, pools[0].Name, "text-generation", "add")
	if !target.p.dispatchNext(ctx) {
		t.Fatal("restored access did not resume queued work")
	}
	read(reader, pending, "finished")
	if target.p.dispatchNext(ctx) || provider.calls.Load() != 7 {
		t.Fatal("wrong number of executions")
	}
}

func TestPoolReviewLifetime(t *testing.T) {
	checkPoolReviewLifetime(t, func(_ *testing.T, n *Runtime) workerControlPages {
		return n
	})
}

func checkPoolReviewLifetime(t *testing.T, attach func(*testing.T, *Runtime) workerControlPages) {
	ctx := t.Context()
	owner := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	w := workerFixture(t, owner.person, owner.device, provider.port)
	n, _ := routeFixtureClients(t, owner.person, owner.device, provider.port, &w)
	_, err := w.c.Sync(ctx, n.database)
	mustInference(t, err)
	display := attach(t, n)
	pool := "Project Pool"
	policy, err := display.ClusterPage(ctx, domain.ClusterRoute{Worker: w.peer.ID, Page: "pool-policy", Pool: pool})
	mustInference(t, err)
	if policy.Title != pool || len(policy.Options) != 1 || policy.Options[0].Run != nil ||
		policy.Options[0].Route != (domain.ClusterRoute{Worker: w.peer.ID, Page: "sync"}) {
		t.Fatal("expected navigation to the ordering review only")
	}
	review, err := display.ClusterPage(ctx, policy.Options[0].Route)
	mustInference(t, err)
	if len(review.Options) != 1 || review.Options[0].Confirm == "" {
		t.Fatal("missing transfer confirmation")
	}
	v, err := w.c.Governance(ctx)
	mustInference(t, err)
	if v.Authority != identity.Fingerprint(owner.device.Public()) {
		t.Fatal("opening policy changed authority")
	}
	open := func() domain.ClusterOption {
		t.Helper()
		page, e := display.ClusterPage(ctx, domain.ClusterRoute{Page: "pool", Pool: pool})
		mustInference(t, e)
		if page.Overview == nil || len(page.Overview.Devices) != 1 || page.Overview.Devices[0].PoolToggle.Run == nil {
			t.Fatal("missing worker eligibility toggle")
		}
		return page.Overview.Devices[0].PoolToggle
	}
	prior, current := open(), open()
	mustInference(t, current.Run(ctx, ""))
	if prior.Run(ctx, "") == nil {
		t.Fatal("accepted stale policy")
	}
	// A direct path stays physically reachable while the pause is pending.
	mustInference(t, n.database.SaveWorkerAccess(ctx, "fixture", w.peer.Address, w.peer.ID, w.c.Access))
	beforeDenial := open()
	_ = n.beginWorkerReads().syncFailure(ctx, w.peer.ID, w.c.Access, httpapi.ErrDenied)
	rows, err := n.WorkerDirectory(ctx)
	mustInference(t, err)
	_, err = n.syncOne(ctx, n.database, rows[0], owner.person.Fingerprint())
	mustInference(t, err)
	if beforeDenial.Run(ctx, "") == nil {
		t.Fatal("readmission revived a withdrawn pool command")
	}
	stale := open()
	pause, err := n.participationPage(ctx, domain.ClusterRoute{Worker: w.peer.ID, Target: "paused"})
	mustInference(t, err)
	mustInference(t, pause.Options[0].Run(ctx, ""))
	if stale.Run(ctx, "") == nil {
		t.Error("delayed enable changed a locally paused worker")
	}
	allowed, err := w.p.db.InferenceAccess(ctx, w.c.Access.Cluster, owner.person.Fingerprint(), pool, w.peer.ID, false)
	mustInference(t, err)
	if allowed {
		t.Fatal("executor policy changed after pause")
	}
}

func TestPolicyPeopleTargets(t *testing.T) {
	ids := []string{"12345678east", "12345678west"}
	v := persistence.GovernanceView{Groups: []string{"reviewers"}}
	for _, id := range ids {
		v.Users = append(v.Users, persistence.Member{ID: id, Name: "Sam", Admission: "approved"})
	}
	page := func(kind, target string) domain.ClusterPage {
		b := clusterPageBuilder{view: v, route: domain.ClusterRoute{Worker: "worker", Page: kind, Target: target, Pool: "test"}}
		switch kind {
		case "pool-add-user":
			b.poolAddUser()
		case "access":
			b.poolAccess()
		default:
			mustInference(t, b.people())
		}
		return b.ClusterPage
	}
	for _, kind := range []string{"people", "group", "pool-add-user", "access", "user"} {
		for i, id := range ids {
			target := "reviewers"
			if kind == "user" {
				target = id
			}
			p := page(kind, target)
			index := i
			if kind == "access" {
				index = 6 + 3*i
			}
			if kind == "user" {
				index = 0
			}
			opt := p.Options[index]
			label := opt.Label
			if kind == "user" {
				label = p.Title
			}
			if !strings.Contains(label, id) || kind != "people" && !strings.Contains(opt.Confirm, id) {
				t.Error("indistinguishable identity in option or confirmation", kind, i)
			}
			if (kind == "people" || kind == "pool-add-user") && opt.Route.Target != id {
				t.Fatal("changed target")
			}
		}
	}
}

func TestPolicyReviewWithdrawal(t *testing.T) {
	checkPolicyReviewWithdrawal(t, func(_ *testing.T, n *Runtime) workerControlPages {
		return n
	})
}
func checkPolicyReviewWithdrawal(t *testing.T, attach func(*testing.T, *Runtime) workerControlPages) {
	ctx := t.Context()
	owner := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	w := workerFixture(t, owner.person, owner.device, provider.port)
	n, _ := routeFixtureClients(t, owner.person, owner.device, provider.port, &w)
	_, err := w.c.Sync(ctx, n.database)
	mustInference(t, err)
	display := attach(t, n)
	review := func() domain.ClusterOption {
		page, e := display.ClusterPage(ctx, domain.ClusterRoute{Page: "sync", Worker: w.peer.ID})
		mustInference(t, e)
		return page.Options[0]
	}
	reconnect := func() {
		t.Helper()
		_ = n.beginWorkerReads().syncFailure(ctx, w.peer.ID, w.c.Access, httpapi.ErrDenied)
		rows, err := n.WorkerDirectory(ctx)
		mustInference(t, err)
		_, err = n.syncOne(ctx, n.database, rows[0], owner.person.Fingerprint())
		mustInference(t, err)
	}
	old := review()
	reconnect()
	if old.Run(ctx, "") == nil {
		t.Fatal("readmission revived a withdrawn ordering review")
	}
	active := review()
	mustInference(t, active.Run(ctx, ""))
	rename, err := display.ClusterPage(ctx, domain.ClusterRoute{Page: "rename", Worker: w.peer.ID, Target: w.peer.ID})
	mustInference(t, err)
	if len(rename.Options) != 1 || rename.Options[0].Run == nil {
		t.Fatal("missing worker rename action")
	}
	reconnect()
	before, err := w.c.Governance(ctx)
	mustInference(t, err)
	if rename.Options[0].Run(ctx, "Stale-review") == nil {
		t.Fatal("readmission revived a withdrawn rename")
	}
	after, err := w.c.Governance(ctx)
	mustInference(t, err)
	if after.Head != before.Head {
		t.Fatal("withdrawn name reached policy")
	}
	interval := review()
	devices, e := display.ClusterPage(ctx, domain.ClusterRoute{Page: "device-pools", Worker: w.peer.ID, Target: w.peer.ID})
	mustInference(t, e)
	if devices.SavePools == nil {
		t.Fatal("expected device pool assignment")
	}
	pause, err := n.participationPage(ctx, domain.ClusterRoute{Worker: w.peer.ID, Target: "paused"})
	mustInference(t, err)
	mustInference(t, pause.Options[0].Run(ctx, ""))
	if devices.SavePools(ctx, devices.Assigned) == nil {
		t.Fatal("delayed pool assignment reached a paused worker")
	}
	if interval.Run(ctx, "90") == nil {
		t.Fatal("delayed interval edit reached a paused worker")
	}
}
