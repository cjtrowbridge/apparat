// Signed role changes must stop the original model setup even after readmission.
// Use a disposable worker, a routed administrator and a stalled loopback registry.
package app

import (
	"context"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestModelAccessWithdrawal(t *testing.T) {
	for _, phase := range []string{"withdraw", "queued", "active"} {
		t.Run(phase, func(t *testing.T) {
			checkModelWithdrawal(t, phase)
		})
	}
}

func checkModelWithdrawal(t *testing.T, phase string) {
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
	if phase == "queued" {
		change("user_role", user, "approved", "")
		change("user_role", user, "admin", "")
	}
	done := make(chan bool, 1)
	go func() {
		done <- a.p.nextSetup(run)
	}()
	if phase != "queued" {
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
		if phase == "active" {
			change("user_role", user, "admin", "")
		}
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		stop()
		<-done
		t.Fatal("withdrawal did not stop transfer", s.snapshot()[tag].Completed)
	}
	if s.snapshot()[tag].Phase != "Access withdrawn" {
		t.Fatal("missing withdrawal status", s.snapshot()[tag].Phase)
	}
	if phase != "withdraw" {
		result := s.snapshot()[tag]
		if result.ID != q.ID || phase == "queued" && result.Completed != 0 || phase == "active" && result.Completed != 32 {
			t.Fatal("incorrect withdrawn progress", result.Completed)
		}
		fresh := login()
		q.ID = commandID()
		_, err = fresh.Inference(ctx, q)
		mustInference(t, err)
		q.Operation = "cancel-model"
		_, err = fresh.Inference(ctx, q)
		mustInference(t, err)
		if s.snapshot()[tag].Phase != "Cancelled" {
			t.Fatal("new authorization could not cancel its own attempt")
		}
		return
	}
	q.ID = commandID()
	if a.p.orderModel(ctx, a.c.Access, q) == nil {
		t.Fatal("stale role started another download")
	}
}
