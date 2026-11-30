// Exercises the first GUI authority and worker claim path over pinned TLS.
// Disabling one pool preserves queued requests, other pools and owned attempts.
package app

import (
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"slices"
	"testing"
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
