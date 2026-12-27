// Exercise signed policy catch-up on both installations in TestTwoHostJoin.
// The private fixture worker is the only rendezvous after pairing.
package app

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type joinReader struct {
	t      *testing.T
	ctx    context.Context
	db     *persistence.DB
	client *httpapi.WorkerClient
	person *identity.Personal
	device *identity.Session
}

func seedJoinPolicy(t *testing.T, n *Runtime, c *httpapi.WorkerClient) {
	edit := identity.PolicyEdit{Kind: "order_on_worker", ID: commandID(), Cluster: c.Access.Cluster, Target: c.Worker, Value: c.Access.User, Service: c.Access.Device}
	_, err := c.ChangePolicy(t.Context(), n.Personal, n.Keys, edit, "")
	mustInference(t, err)
}

func (r joinReader) head(revision uint64) persistence.PolicyCursor {
	r.t.Helper()
	for {
		v, err := r.client.Governance(r.ctx)
		mustInference(r.t, err)
		if v.Head.Revision == revision {
			return v.Head
		}
		if v.Head.Revision > revision || r.ctx.Err() != nil {
			r.t.Fatal("unexpected policy revision", v.Head.Revision, revision)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (r joinReader) cursor() persistence.PolicyCursor {
	r.t.Helper()
	c, err := r.db.ReplicaPolicyCursor(r.ctx, r.client.Worker, r.client.Access)
	mustInference(r.t, err)
	return c
}

func (r joinReader) catchUp(want persistence.PolicyCursor, seconds int) {
	r.t.Helper()
	for range 5 {
		delay, err := r.client.Sync(r.ctx, r.db)
		mustInference(r.t, err)
		if delay == 0 {
			continue
		}
		v, _, err := r.db.LocalReplica(r.ctx, r.client.Worker, r.client.Access)
		mustInference(r.t, err)
		if delay != seconds || v.View.PollSeconds != seconds || v.View.Governance == nil || v.View.Governance.Head != want || r.cursor() != want {
			r.t.Fatal("receipt and signed view did not converge", want.Revision)
		}
		return
	}
	r.t.Fatal("no completed sync", want.Revision)
}

func (r joinReader) change(base persistence.PolicyCursor, seconds int) (persistence.PolicyCursor, error) {
	edit := identity.PolicyEdit{Kind: "poll_seconds", ID: commandID(), Cluster: r.client.Access.Cluster, Base: base.Revision, Value: strconv.Itoa(seconds)}
	event, err := r.client.ChangePolicy(r.ctx, r.person, r.device, edit, base.Hash)
	return persistence.PolicyCursor{Revision: base.Revision + 1, Hash: event.Hash()}, err
}

func checkJoiningSender(t *testing.T, n *Runtime, c *httpapi.WorkerClient, action string) {
	if action != "approve" {
		return
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	r := joinReader{t, ctx, n.database, c, n.Personal, n.Keys}
	head := r.head(2)
	r.catchUp(head, 90)
	for seconds := 101; seconds <= 165; seconds++ {
		var err error
		head, err = r.change(head, seconds)
		mustInference(t, err)
	}
	r.catchUp(r.head(68), 300)
	t.Log("sender applied receiver edits at 2 and 68")
}

func checkJoinedReader(t *testing.T, c *httpapi.WorkerClient, person *identity.Personal, device *identity.Session, db *persistence.DB, path string) {
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	r := joinReader{t, ctx, db, c, person, device}
	first := r.head(1)
	r.catchUp(first, 300)
	second, err := r.change(first, 90)
	mustInference(t, err)
	last := r.head(67)
	_, err = r.change(second, 600)
	if err == nil {
		t.Fatal("accepted a stale policy edit")
	}
	for range 3 {
		_, err = c.Sync(ctx, db)
		mustInference(t, err)
		if r.cursor() != first {
			break
		}
	}
	partial := r.cursor()
	if partial.Revision != 65 {
		t.Fatal("expected first page through 65", partial.Revision)
	}
	mustInference(t, db.Close())
	r.db = openWindow(t, path).database
	if r.cursor() != partial {
		t.Fatal("lost signed cursor on reopen")
	}
	r.catchUp(last, 165)
	final, err := r.change(last, 300)
	mustInference(t, err)
	r.catchUp(final, 300)
	t.Log("receiver restored 65, caught up to 67 and confirmed 68")
}

// A foreground refresh just after a poll must survive the quiet period.
func TestRecentSyncActivity(t *testing.T) {
	ctx := t.Context()
	owner := fixtureActor(t, "Owner")
	port := newPriorityProvider(t, "fixture", "chosen").port
	w := workerFixture(t, owner.person, owner.device, port)
	admin := w.c
	n, _ := routeFixtureClients(t, owner.person, owner.device, port, &w)
	seedJoinPolicy(t, n, admin)
	n.syncHint = make(chan struct{}, 1)
	lifetime, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		n.reconcile(lifetime, n.database)
	}()
	defer func() {
		cancel()
		<-done
	}()
	r := joinReader{t, ctx, n.database, admin, owner.person, owner.device}
	wait := func(head persistence.PolicyCursor) {
		t.Helper()
		until := time.Now().Add(12 * time.Second)
		for time.Now().Before(until) {
			if r.cursor() == head {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("missing signed revision after refresh", head.Revision)
	}
	first := r.head(1)
	wait(first)
	// The cursor commits before the final unchanged sync response.
	time.Sleep(500 * time.Millisecond)
	second, err := r.change(first, 90)
	mustInference(t, err)
	for range 20 {
		n.RequestSync()
	}
	wait(second)
}

func TestActivityDeadline(t *testing.T) {
	start := time.Now()
	poll := start.Add(5 * time.Minute)
	quiet := start.Add(5 * time.Second)
	page := start.Add(time.Second)
	next := poll
	for i := range 50 {
		now := start.Add(time.Duration(i) * 100 * time.Millisecond)
		next = activityDeadline(now, start, next, false)
		if next != quiet || activityDeadline(now, start, page, false) != page ||
			activityDeadline(now, start, poll, true) != poll {
			t.Fatal("activity lost or changed an earlier page or failure deadline", i)
		}
	}
	if activityDeadline(quiet, start, poll, true) != quiet {
		t.Fatal("fresh activity could not retry after cooldown")
	}
}
