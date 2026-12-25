//go:build linux && !android

// Check stale capture controls across a private display and its owning service.
// The routed worker and all telemetry files belong to this disposable fixture.
package app

import (
	"os"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestAttachedCaptureWithdrawal(t *testing.T) {
	ctx := t.Context()
	n, _, owner, _, _, _ := meshWorkspace(t)
	_, err := owner.c.Sync(ctx, n.database)
	mustInference(t, err)
	display, _ := attachFixture(t, n, displayRoot(t))
	defer n.stopCapture()
	lookup := func(operation string) domain.ClusterOption {
		t.Helper()
		p, e := display.ClusterPage(ctx, domain.ClusterRoute{Page: "performance"})
		mustInference(t, e)
		for _, o := range p.Options {
			if o.Route.Page == operation {
				return o
			}
		}
		return domain.ClusterOption{}
	}
	command := func(operation string) domain.ClusterOption {
		t.Helper()
		o := lookup(operation)
		if o.Run == nil {
			t.Fatal("missing command", operation)
		}
		return o
	}
	pair := command("capture-pair")
	if pair.Route.Worker != owner.peer.ID || pair.Route.Target != owner.c.Access.Cluster {
		t.Fatal("lost worker binding")
	}
	n.mu.Lock()
	n.workerAccess = map[string]workerAccessState{n.Personal.Fingerprint() + "/" + owner.peer.ID: {denied: true}}
	n.mu.Unlock()
	if pair.Run(ctx, "") == nil || lookup("capture-pair").Run != nil {
		t.Fatal("withdrawn administrator retained paired capture")
	}
	files, err := os.ReadDir(n.captureDir())
	if len(files) != 0 || err != nil && !os.IsNotExist(err) {
		t.Fatal("stale selection wrote a capture", err)
	}
	start := command("capture-start")
	staleStart := command("capture-start")
	mustInference(t, start.Run(ctx, ""))
	staleStop := command("capture-stop")
	mustInference(t, command("capture-stop").Run(ctx, ""))
	if staleStart.Run(ctx, "") == nil {
		t.Fatal("stale start opened another recording")
	}
	mustInference(t, command("capture-start").Run(ctx, ""))
	stop := command("capture-stop")
	if staleStop.Route == stop.Route || staleStop.Run(ctx, "") == nil {
		t.Fatal("stale stop accepted on replacement recording")
	}
	mustInference(t, stop.Run(ctx, ""))
}

func TestCaptureNames(t *testing.T) {
	a := domain.ClusterDevice{Host: "lab", Fingerprint: "12345678a", Admin: true}
	b := a
	b.Fingerprint = "12345678b"
	workers := []domain.ClusterDevice{a, b}
	if pairedCaptureLabel(a, workers) == pairedCaptureLabel(b, workers) {
		t.Fatal("labels collide after short ID")
	}
	workers[1].Admin = false
	if pairedCaptureLabel(a, workers) != "Save capture with lab" {
		t.Fatal("ineligible worker affected command")
	}
}
