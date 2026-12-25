// Require current confirmation from a separate pinned peer for administrators
// who do not own the cluster. All role changes use disposable workers.
package app

import (
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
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
