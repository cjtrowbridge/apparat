// Require current confirmation from a separate pinned peer for administrators
// who do not own the cluster. All role changes use disposable workers.
package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestIndependentWorkerConfirmation(t *testing.T) {
	ctx := t.Context()
	owner := fixtureActor(t, "Owner")
	admin := fixtureActor(t, "Administrator")
	provider := newPriorityProvider(t, "fixture", "chosen")
	login := func(w inferenceFixture) *httpapi.WorkerClient {
		t.Helper()
		c, e := httpapi.OpenWorker(ctx, w.peer.Address, w.peer.ID, admin.person, admin.device)
		mustInference(t, e)
		return c
	}
	makeWorker := func(role string) (inferenceFixture, func(string)) {
		t.Helper()
		w := workerFixture(t, owner.person, owner.device, provider.port)
		control := w.c
		access := control.Access
		member := login(w)
		event, e := control.ChangePolicy(ctx, owner.person, owner.device, identity.PolicyEdit{ID: commandID(), Kind: "order_on_worker", Target: w.peer.ID, Cluster: access.Cluster, Value: access.User, Service: access.Device}, "")
		mustInference(t, e)
		change := func(value string) {
			t.Helper()
			edit := identity.PolicyEdit{ID: commandID(), Kind: "user_role", Target: member.Access.User, Value: value, Base: event.Proposal.Edit.Base + 1, Cluster: access.Cluster}
			next, e := control.ChangePolicy(ctx, owner.person, owner.device, edit, event.Hash())
			mustInference(t, e)
			event = next
		}
		change(role)
		w.c = login(w)
		return w, change
	}
	original, _ := makeWorker("admin")
	replacement, _ := makeWorker("admin")
	witness, role := makeWorker("approved")
	n, relay := routeFixtureClients(t, admin.person, admin.device, provider.port, &original, &witness)
	_, err := original.c.Sync(ctx, n.database)
	mustInference(t, err)
	check := func(label string, confirm, accept bool, during func()) {
		t.Helper()
		asked := false
		err := n.reviewReplacement(ctx, func(body string) string {
			asked = strings.Contains(body, "I verified the fingerprint")
			if during != nil && asked {
				during()
			}
			return `"I verified the fingerprint"`
		}, original.peer.ID, replacement.peer.ID, replacement.peer.Address)
		if asked != confirm || (err == nil) != accept {
			t.Fatalf("%s: confirmation=%t accepted=%t", label, asked, err == nil)
		}
		rows, e := n.WorkerDirectory(ctx)
		mustInference(t, e)
		expected := original.peer.ID
		if accept {
			expected = replacement.peer.ID
		}
		found := false
		for _, row := range rows {
			if row.Fingerprint == expected {
				found = true
			}
		}
		if !found || len(rows) != 2 {
			t.Fatal("unexpected registration after", label)
		}
	}
	check("ordinary membership", false, false, nil)
	role("admin")
	relay.Keys.Lock()
	check("offline", false, false, nil)
	mustInference(t, relay.Keys.Unlock(""))
	check("offline during review", true, false, relay.Keys.Lock)
	mustInference(t, relay.Keys.Unlock(""))
	check("demoted during review", true, false, func() {
		role("approved")
	})
	role("admin")
	check("fresh confirmation", true, true, nil)
}

type workerControlPages interface {
	ClusterPage(context.Context, domain.ClusterRoute) (domain.ClusterPage, error)
}

func TestWorkerControlReview(t *testing.T) {
	checkWorkerControlReview(t, func(_ *testing.T, n *Runtime) workerControlPages {
		return n
	})
}

func checkWorkerControlReview(t *testing.T, attach func(*testing.T, *Runtime) workerControlPages) {
	for _, scenario := range []string{"denied", "changed", "offline"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := t.Context()
			actor := fixtureActor(t, "Owner")
			provider := newPriorityProvider(t, "fixture", "chosen")
			target := workerFixture(t, actor.person, actor.device, provider.port)
			n, relay := routeFixtureClients(t, actor.person, actor.device, provider.port, &target)
			_, err := target.c.Sync(ctx, n.database)
			mustInference(t, err)
			access := target.c.Access
			row := func() domain.ClusterDevice {
				t.Helper()
				rows, e := n.WorkerDirectory(ctx)
				mustInference(t, e)
				return rows[0]
			}
			w := row()
			mustInference(t, n.database.SaveAlternate(ctx, access.User, access.Device, w, "127.0.0.1:3"))
			client := attach(t, n)
			endpoint, err := client.ClusterPage(ctx, domain.ClusterRoute{Page: "worker-endpoint", Worker: w.Fingerprint, Target: w.Cluster})
			mustInference(t, err)
			participation := func(desired string) domain.ClusterOption {
				t.Helper()
				page, e := client.ClusterPage(ctx, domain.ClusterRoute{Page: "device-participation", Worker: w.Fingerprint, Target: desired})
				mustInference(t, e)
				return page.Options[0]
			}
			pause := participation("paused")
			switch scenario {
			case "denied":
				_ = n.beginWorkerReads().syncFailure(ctx, w.Fingerprint, access, httpapi.ErrDenied)
			case "changed":
				mustInference(t, n.database.SaveAlternate(ctx, access.User, access.Device, row(), "127.0.0.1:4"))
				if endpoint.Options[0].Run(ctx, "") == nil || row().Alternate != "127.0.0.1:4" {
					t.Error("older clear overwrote new alternate")
				}
				mustInference(t, participation("paused").Run(ctx, ""))
				mustInference(t, participation("joining").Run(ctx, ""))
				if pause.Run(ctx, "") == nil || !row().Joining {
					t.Error("older pause cancelled a new resume")
				}
				return
			case "offline":
				relay.Keys.Lock()
				mustInference(t, endpoint.Options[0].Run(ctx, ""))
				mustInference(t, pause.Run(ctx, ""))
				if !row().Paused || row().Alternate != "" {
					t.Fatal("offline local controls unavailable")
				}
				return
			}
			if endpoint.Options[0].Run(ctx, "") == nil || row().Alternate != "127.0.0.1:3" {
				t.Error("withdrawn reader cleared alternate")
			}
			if pause.Run(ctx, "") == nil || row().Paused {
				t.Error("withdrawn reader paused worker")
			}
		})
	}
}

func TestRoutedMachineControls(t *testing.T) {
	for _, mode := range []string{"managed", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			ctx := t.Context()
			owner := fixtureActor(t, "Owner")
			provider := newPriorityProvider(t, "fixture", "chosen")
			w := workerWithUpdateMode(t, owner.person, owner.device, provider.port, mode == "managed")
			n, _ := routeFixtureClients(t, owner.person, owner.device, provider.port, &w)
			c := w.c
			route := domain.ClusterRoute{Worker: w.peer.ID, Page: "machine", Target: c.Access.Cluster}
			_, err := n.ClusterPage(ctx, route)
			if err == nil {
				t.Fatal("registration controls before worker ordering")
			}
			_, err = c.ChangePolicy(ctx, owner.person, owner.device, identity.PolicyEdit{
				Kind: "order_on_worker", ID: commandID(), Target: w.peer.ID, Cluster: c.Access.Cluster, Value: c.Access.User, Service: c.Access.Device,
			}, "")
			mustInference(t, err)
			page := func() domain.ClusterPage {
				t.Helper()
				v, e := n.ClusterPage(ctx, route)
				mustInference(t, e)
				if len(v.Options) != 2 || v.Options[0].Confirm == "" || v.Options[1].Confirm == "" {
					t.Fatal("missing confirmation")
				}
				return v
			}
			initial, err := c.Governance(ctx)
			mustInference(t, err)
			first := page()
			mustInference(t, first.Options[0].Run(ctx, ""))
			if first.Options[1].Run(ctx, "") == nil {
				t.Fatal("drain accepted from stale policy page")
			}
			second := page()
			changed, err := c.Governance(ctx)
			mustInference(t, err)
			if changed.RegistrationOpen == initial.RegistrationOpen || second.Options[0].Label == first.Options[0].Label {
				t.Fatal("registration state or action failed to change")
			}
			mustInference(t, second.Options[0].Run(ctx, ""))
			update := page().Options[1]
			mustInference(t, update.Run(ctx, ""))
			mustInference(t, update.Run(ctx, ""))
			final, err := c.Governance(ctx)
			mustInference(t, err)
			if final.RegistrationOpen != initial.RegistrationOpen || final.Head.Revision != initial.Head.Revision+3 {
				t.Fatal("registration or update repeated")
			}
			err = w.p.db.FenceManagedUpdate(ctx)
			if mode == "managed" {
				mustInference(t, err)
				mustInference(t, w.p.db.ResumeManagedUpdate(ctx))
			} else if err == nil || err.Error() != "node is busy" {
				t.Fatal("legacy drain did not block installation")
			}
		})
	}
}

func TestPauseOnlyWorker(t *testing.T) {
	ctx := t.Context()
	owner := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	w := workerFixture(t, owner.person, owner.device, provider.port)
	n, relay := routeFixtureClients(t, owner.person, owner.device, provider.port, &w)
	_, err := w.c.Sync(ctx, n.database)
	mustInference(t, err)
	n.syncHint = make(chan struct{}, 1)
	choose := func(state string) {
		t.Helper()
		page, e := n.participationPage(ctx, domain.ClusterRoute{Worker: w.peer.ID, Target: state})
		mustInference(t, e)
		mustInference(t, page.Options[0].Run(ctx, ""))
	}
	read := func() domain.ClusterDevice {
		t.Helper()
		rows, e := n.WorkerDirectory(ctx)
		mustInference(t, e)
		return rows[0]
	}
	relay.Keys.Lock()
	choose("paused")
	stale := read()
	if !stale.ParticipationPending {
		t.Fatal("offline single worker incorrectly acknowledged")
	}
	ordinary := n.meshDirectory(ctx, stale.Cluster)
	control := n.routeDirectory(ctx, stale.Cluster, true)
	if len(ordinary.workers)+len(ordinary.gui) != 0 || len(control.gui) != 1 ||
		n.permitMesh(ctx, meshRequest{Target: stale.Fingerprint}, n.ChatTerminalDevice(), control) {
		t.Fatal("pause control route changed ordinary transit eligibility")
	}
	mustInference(t, relay.Keys.Unlock(""))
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
	wait := func(state string) {
		t.Helper()
		until := time.Now().Add(12 * time.Second)
		for time.Now().Before(until) {
			events, e := w.p.db.DeviceParticipation(ctx, w.c.Access.Cluster)
			mustInference(t, e)
			row := read()
			if len(events) == 1 && events[0].Edit.Value == state && !row.ParticipationPending && row.Paused == (state == "paused") {
				return
			}
			time.Sleep(40 * time.Millisecond)
		}
		t.Fatal("worker and console did not converge", state)
	}
	wait("paused")
	relay.Keys.Lock()
	_, err = n.syncOne(ctx, n.database, stale, owner.person.Fingerprint())
	mustInference(t, err)
	mustInference(t, relay.Keys.Unlock(""))
	_, err = w.c.Inventory(ctx)
	if err == nil {
		t.Fatal("worker still served inventory after confirmed pause")
	}
	choose("joining")
	wait("active")
	_, err = w.c.Inventory(ctx)
	mustInference(t, err)
	choose("paused")
	wait("paused")
}

// Each console has a local signed choice and stale admin, inventory and model
// observations. The owner revokes access before either can deliver the change.
func checkPauseWithdrawal(t *testing.T, consoles []*Runtime, user, pin string, role func(string), refresh func(*Runtime, bool), row func(*Runtime) domain.ClusterDevice) {
	t.Helper()
	ctx := t.Context()
	role("admin")
	for i, n := range consoles {
		refresh(n, true)
		p, err := n.participationPage(ctx, domain.ClusterRoute{Worker: pin, Target: "paused"})
		mustInference(t, err)
		mustInference(t, p.Options[0].Run(ctx, ""))
		if i == 1 {
			p, err = n.participationPage(ctx, domain.ClusterRoute{Worker: pin, Target: "joining"})
			mustInference(t, err)
			mustInference(t, p.Options[0].Run(ctx, ""))
		}
	}
	role("blocked")
	for _, n := range consoles {
		_, err := n.syncOne(ctx, n.database, row(n), user)
		w := row(n)
		if err == nil || !w.AccessDenied || w.Admin || w.Inventory != nil || w.Inference != nil || w.ReplicaRevision != 0 || !w.ParticipationPending {
			t.Error("pending pause retained stale authority or observations after denial")
		}
	}
}
