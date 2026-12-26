// A sealed attempt keeps its voters across membership changes, even when
// one voter has moved to a different listener while the executor was down.
package app

import (
	"net"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMovedSealedVoter(t *testing.T) {
	for _, tc := range []struct {
		name           string
		client, paused bool
	}{
		{name: "worker"},
		{name: "client", client: true},
		{name: "paused-worker", paused: true},
		{name: "paused-client", client: true, paused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			actor := fixtureActor(t, "Owner")
			provider := newPriorityProvider(t, "fixture", "chosen")
			provider.release()
			executor := workerFixture(t, actor.person, actor.device, provider.port)
			voter := workerFixture(t, actor.person, actor.device, provider.port)
			extra := workerFixture(t, actor.person, actor.device, provider.port)
			first := domain.InferenceRoster{Cluster: executor.c.Access.Cluster, Peers: []domain.InferencePeer{executor.peer, voter.peer}}
			if !tc.client {
				first.Peers = append(first.Peers, extra.peer)
			}
			owner := voter.peer.ID
			if tc.client {
				owner = executor.c.Access.Device
			}
			id, err := domain.NewID(time.Now(), nil)
			mustInference(t, err)
			model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
			packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: model, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
			job := domain.InferenceJob{Revision: first.Revision(), Owner: owner, User: executor.c.Access.User, Pool: "Chat Pool", Packet: packet}
			for _, node := range []inferenceFixture{executor, voter} {
				mustInference(t, node.p.install(ctx, first))
				mustInference(t, node.p.admit(ctx, job))
			}
			claim := sealLocalGrant(t, executor, first, job)
			executor.stop()
			mustInference(t, executor.p.db.Close())
			executor.p.keys.Lock()
			l, err := net.Listen("tcp", "127.0.0.1:0")
			mustInference(t, err)
			defer func() {
				_ = l.Close()
			}()
			voter.stop()
			resumed := executor.store.reopen(t)
			active := domain.InferenceRoster{Cluster: first.Cluster, Peers: []domain.InferencePeer{extra.peer, voter.peer, executor.peer}}
			edit := identity.PolicyEdit{Kind: "device_participation", Cluster: first.Cluster, Target: extra.peer.ID, ID: commandID(), Base: 1, Value: "paused"}
			if tc.paused {
				edit.Target = voter.peer.ID
			}
			pause, err := actor.person.Propose(actor.device, edit)
			mustInference(t, err)
			for _, p := range []*inferencePool{voter.p, resumed} {
				mustInference(t, p.db.SaveParticipation(ctx, pause, true))
				mustInference(t, p.install(ctx, active))
			}
			if resumed.votingRoster().Revision() == claim.Revision {
				t.Fatal("fixture did not change membership")
			}
			for _, addr := range []string{voter.peer.Address, extra.peer.Address} {
				active.Peers[1].Address = addr
				mustInference(t, resumed.install(ctx, active))
				if resumed.dispatchNext(ctx) || provider.calls.Load() != 0 {
					t.Fatal("started without the original voter")
				}
			}
			p := voter.p
			server := httpapi.ServeWorkerListener(l, p.runtime.config.ArtifactsDir, p.db, p.keys, httpapi.WorkerSurface{Inference: p, Inventory: p.inventory, Workspace: p.runtime.serveWorkspace, Metrics: &p.runtime.observations})
			defer func() {
				_ = server.Close()
			}()
			active.Peers[1].Address = l.Addr().String()
			for _, pool := range []*inferencePool{voter.p, resumed} {
				mustInference(t, pool.install(ctx, active))
			}
			// A finish for the earlier revision may need the normal receipt retry.
			resumed.dispatchNext(ctx)
			if tc.paused {
				row, err := resumed.db.InferenceRecord(ctx, id)
				mustInference(t, err)
				if provider.calls.Load() != 0 || row.State != "owned" || row.Claim != claim || row.Output != nil {
					t.Fatal("an active peer replaced a required paused voter")
				}
				return
			}
			if provider.calls.Load() != 1 {
				t.Fatal("sealed attempt did not resume at the new address", provider.calls.Load())
			}
			checkRestoredGrant(t, resumed, claim)
			resumed.deliverPendingResults(ctx)
			checkRestoredGrant(t, voter.p, claim)
			mustInference(t, resumed.db.Close())
			resumed.keys.Lock()
			again := executor.store.reopen(t)
			checkRestoredGrant(t, again, claim)
			pending, err := again.db.PendingInferenceResults(ctx, again.self, "")
			if err != nil || len(pending) != 0 {
				t.Fatal("outstanding receipt after recovery", len(pending), err)
			}
			if again.dispatchNext(ctx) || provider.calls.Load() != 1 {
				t.Fatal("completed attempt ran again")
			}
		})
	}
}
