//go:build linux && !android

// Drive the real local display protocol around a disposable routed console.
// Only the native dialog response is supplied by the fixture.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
)

func displayRoot(t *testing.T) string {
	t.Helper()
	root, err := os.MkdirTemp("", "app-view-")
	mustInference(t, err)
	t.Cleanup(func() {
		_ = os.RemoveAll(root)
	})
	return root
}

func attachFixture(t *testing.T, n *Runtime, root string) (*localclient.Personal, func()) {
	t.Helper()
	ctx := t.Context()
	n.config.DesktopService = true
	n.config.RootDir = root
	f := &fixtureConsent{Runtime: n}
	server, err := localclient.Publish(ctx, root, realDisplay{n, f})
	mustInference(t, err)
	t.Cleanup(server.Close)
	client, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	_, err = client.Unlock(ctx)
	if err == nil {
		t.Fatal("replacement service inherited display approval")
	}
	f.approved.Store(true)
	lease, err := client.Unlock(ctx)
	mustInference(t, err)
	return lease, server.Close
}

func TestAttachedMeshSaveRecovery(t *testing.T) {
	checkMeshWorkspaceSave(t, displayRoot(t), attachWorkspace)
}

func workspaceConnection(t *testing.T, n *Runtime, attached bool, root string) (workspaceCall, func()) {
	t.Helper()
	if !attached {
		return n.Workspace, func() {}
	}
	return attachWorkspace(t, n, root)
}

func attachWorkspace(t *testing.T, n *Runtime, root string) (workspaceCall, func()) {
	t.Helper()
	if n.Personal.Fingerprint() == "" {
		mustInference(t, n.Personal.Unlock([]byte("test password")))
	}
	client, closeClient := attachFixture(t, n, root)
	return client.Workspace, closeClient
}

// Use the real history and directory methods, not the consent fixture's
// canned responses used for transport tests.
type realDisplay struct {
	*Runtime
	dialog *fixtureConsent
}

func (d realDisplay) BeginDesktopSession(ctx context.Context, pid int) (string, func(), error) {
	return d.dialog.BeginDesktopSession(ctx, pid)
}

func TestAttachedDraftLock(t *testing.T) {
	checkDraftAccessLoss(t, false)
}

func TestAttachedDraftExpiry(t *testing.T) {
	if os.Getenv("APPARAT_TEST_DISPLAY_EXPIRY") != "1" {
		t.Skip("optional 30-minute display lease")
	}
	checkDraftAccessLoss(t, true)
}

func checkDraftAccessLoss(t *testing.T, timed bool) {
	t.Helper()
	n, _, _, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	path := filepath.Join(root, "marker")
	mustInference(t, os.WriteFile(path, []byte("initial"), 0600))
	n.config.DesktopService = true
	n.config.RootDir = displayRoot(t)
	f := &fixtureConsent{Runtime: n}
	server, err := localclient.Publish(ctx, n.config.RootDir, realDisplay{n, f})
	mustInference(t, err)
	defer server.Close()
	display, err := localclient.Attach(ctx, n.config.RootDir)
	mustInference(t, err)
	f.approved.Store(true)
	started := time.Now()
	first, err := display.Unlock(ctx)
	mustInference(t, err)
	read := domain.WorkspaceRequest{ProjectID: id, Path: "marker", Action: "read"}
	file, err := first.Workspace(ctx, read)
	mustInference(t, err)
	draft := domain.WorkspaceRequest{ProjectID: id, Path: read.Path, Action: "draft", Base: file.Base, Text: "unsaved"}
	_, err = first.Workspace(ctx, draft)
	mustInference(t, err)
	f.approved.Store(false)
	wait := 5 * time.Second
	if timed {
		wait = 31 * time.Minute
		t.Log("draft stored, waiting for real display expiry")
	} else {
		n.Personal.Lock()
	}
	select {
	case <-first.Context().Done():
	case <-time.After(wait):
		t.Fatal("display remained active")
	}
	if timed {
		elapsed := time.Since(started)
		t.Log("display disconnected after", elapsed)
		if elapsed < 30*time.Minute || elapsed > 31*time.Minute {
			t.Fatal("unexpected display lifetime")
		}
	}
	mustInference(t, n.Personal.Unlock([]byte("test password")))
	_, err = display.Unlock(ctx)
	if err == nil {
		t.Fatal("display recovered without fresh consent")
	}
	f.approved.Store(true)
	next, err := display.Unlock(ctx)
	mustInference(t, err)
	save := draft
	save.Action = "save"
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = first.Workspace(ctx, save)
	if !errors.Is(err, localclient.ErrPeer) {
		t.Fatal("old display recovered access")
	}
	got, err := next.Workspace(ctx, read)
	mustInference(t, err)
	data, err := os.ReadFile(path)
	mustInference(t, err)
	if got.Text != draft.Text || got.Base != draft.Base || string(data) != "initial" {
		t.Fatal("lock lost the edit or changed the checkout")
	}
}

// Exercise the authenticated display socket with synthetic daemon outcomes.
// A failure must not forward the underlying message, even from an older host.
type claimDisplay struct{ realDisplay }

func (d claimDisplay) ClaimWorker(_ context.Context, _, host string, _, _ identity.Dialog) (string, error) {
	switch host {
	case "decline":
		return "suppressed", domain.ErrWorkerDeclined
	case "stale":
		return "suppressed", domain.ErrWorkerReviewChanged
	case "failure":
		return "suppressed", errors.New("internal detail")
	}
	return "accepted", nil
}

func TestAttachedClaimOutcome(t *testing.T) {
	ctx := t.Context()
	n, _, _, _, _, _ := meshWorkspace(t)
	root := displayRoot(t)
	n.config.DesktopService = true
	n.config.RootDir = root
	f := &fixtureConsent{Runtime: n}
	f.approved.Store(true)
	server, err := localclient.Publish(ctx, root, claimDisplay{realDisplay{n, f}})
	mustInference(t, err)
	t.Cleanup(server.Close)
	client, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	lease, err := client.Unlock(ctx)
	mustInference(t, err)
	for _, test := range []struct {
		host, notice string
		expected     error
	}{
		{"decline", "", domain.ErrWorkerDeclined},
		{"stale", "", domain.ErrWorkerReviewChanged},
		{"failure", "", localclient.ErrUnavailable},
		{"accepted", "accepted", nil},
	} {
		message, e := lease.ClaimHost(ctx, "manual-endpoint", test.host, nil)
		if !errors.Is(e, test.expected) || message != test.notice {
			t.Errorf("wrong worker claim disposition for %s", test.host)
		}
	}
}

func TestAttachedWorkerControlReview(t *testing.T) {
	checkWorkerControlReview(t, func(t *testing.T, n *Runtime) workerControlPages {
		client, _ := attachFixture(t, n, displayRoot(t))
		return client
	})
}

func TestAttachedParticipationRefresh(t *testing.T) {
	ctx := t.Context()
	actor := fixtureActor(t, "Owner")
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := workerFixture(t, actor.person, actor.device, provider.port)
	n, relay := routeFixtureClients(t, actor.person, actor.device, provider.port, &target)
	_, err := target.c.Sync(ctx, n.database)
	mustInference(t, err)
	display, _ := attachFixture(t, n, displayRoot(t))
	changes := display.Changed()
	relay.Keys.Lock()
	page, err := display.ClusterPage(ctx, domain.ClusterRoute{Page: "device-participation", Worker: target.peer.ID, Target: "paused"})
	mustInference(t, err)
	mustInference(t, page.Options[0].Run(ctx, ""))
	select {
	case <-changes:
	default:
		t.Fatal("attached display must refresh immediately after a local choice")
	}
	rows, err := display.WorkerDirectory(ctx)
	mustInference(t, err)
	if len(rows) != 1 || !rows[0].ParticipationPending || !rows[0].Paused {
		t.Fatal("expected saved pending pause")
	}
	select {
	case <-changes:
	case <-time.After(3 * time.Second):
		t.Fatal("missing follow-up read for acknowledgement")
	}
	if page.Options[0].Run(ctx, "") == nil {
		t.Fatal("reused pause handle accepted")
	}
	select {
	case <-changes:
		t.Fatal("a rejected command reported success to the display")
	default:
	}
}

func TestAttachedPoolReviewLifetime(t *testing.T) {
	checkPoolReviewLifetime(t, func(t *testing.T, n *Runtime) workerControlPages {
		client, _ := attachFixture(t, n, displayRoot(t))
		return client
	})
}

func TestAttachedPolicyRecovery(t *testing.T) {
	checkMeshPolicyRecovery(t, func(n *Runtime) policyDirectory {
		display, _ := attachFixture(t, n, displayRoot(t))
		return display
	})
}
func TestAttachedPolicyWithdrawal(t *testing.T) {
	checkPolicyReviewWithdrawal(t, func(t *testing.T, n *Runtime) workerControlPages {
		client, _ := attachFixture(t, n, displayRoot(t))
		return client
	})
}

// Hold a successful mutation after durable storage and before
// the attached display receives the reply. Allow all retries after release.
type delayedMutationDisplay struct {
	realDisplay
	saved  chan struct{}
	resume chan struct{}
}

func (d delayedMutationDisplay) Workspace(ctx context.Context, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	v, err := d.Runtime.Workspace(ctx, q)
	if (q.Action == "save" || q.Action == "agent-post") && err == nil {
		d.hold(ctx)
	}
	return v, err
}

func (d delayedMutationDisplay) SavePlanning(ctx context.Context, user, op string, q domain.GlobalRequest) error {
	err := d.Runtime.SavePlanning(ctx, user, op, q)
	if op == "global-post" && err == nil {
		d.hold(ctx)
	}
	return err
}

func (d delayedMutationDisplay) hold(ctx context.Context) {
	select {
	case d.saved <- struct{}{}:
		select {
		case <-d.resume:
		case <-ctx.Done():
		}
	case <-d.resume:
	case <-ctx.Done():
	}
}

func holdMutationReply(t *testing.T, n *Runtime) (*localclient.Personal, func(<-chan error), func()) {
	t.Helper()
	ctx := t.Context()
	n.config.DesktopService = true
	n.config.RootDir = displayRoot(t)
	f := &fixtureConsent{Runtime: n}
	f.approved.Store(true)
	d := delayedMutationDisplay{realDisplay{n, f}, make(chan struct{}), make(chan struct{})}
	server, err := localclient.Publish(ctx, n.config.RootDir, d)
	mustInference(t, err)
	t.Cleanup(server.Close)
	release := sync.OnceFunc(func() {
		close(d.resume)
	})
	t.Cleanup(release)
	display, err := localclient.Attach(ctx, n.config.RootDir)
	mustInference(t, err)
	p, err := display.Unlock(ctx)
	mustInference(t, err)
	return p, func(answer <-chan error) {
		t.Helper()
		select {
		case <-d.saved:
		case err := <-answer:
			t.Fatal("reply escaped before disconnect", err)
		case <-time.After(15 * time.Second):
			t.Fatal("mutation did not reach the daemon")
		}
	}, release
}

func TestAttachedLostSaveReply(t *testing.T) {
	ctx := t.Context()
	n, _, _, id, root, _ := meshWorkspace(t)
	file := filepath.Join(root, "marker")
	mustInference(t, os.WriteFile(file, []byte("base"), 0600))
	p, wait, release := holdMutationReply(t, n)
	q := domain.WorkspaceRequest{ProjectID: id, Path: "marker", Action: "read"}
	v, err := p.Workspace(ctx, q)
	mustInference(t, err)
	q.Action, q.Base, q.Text = "save", v.Base, "confirmed"
	q.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	call, cancel := context.WithCancel(ctx)
	defer cancel()
	answer := make(chan error, 1)
	go func() {
		_, err := p.Workspace(call, q)
		answer <- err
	}()
	wait(answer)
	cancel()
	if !errors.Is(<-answer, domain.ErrSaveUnconfirmed) {
		t.Fatal("missing display reply did not preserve uncertainty")
	}
	release()
	_, _, _, found, err := n.database.RemoteDraft(ctx, n.Personal.Fingerprint(), id, q.Path)
	mustInference(t, err)
	content, err := os.ReadFile(file)
	mustInference(t, err)
	if found || string(content) != q.Text {
		t.Fatal("save had not completed before losing the display reply")
	}
	mustInference(t, os.WriteFile(file, []byte("outside"), 0600))
	_, err = p.Workspace(ctx, q)
	mustInference(t, err)
	content, err = os.ReadFile(file)
	mustInference(t, err)
	if string(content) != "outside" {
		t.Fatal("receipt replay replaced a later edit")
	}
}

func TestAttachedWorkspaceConflict(t *testing.T) {
	for _, zone := range []string{"local", "remote"} {
		t.Run(zone, func(t *testing.T) {
			checkWorkspaceConflict(t, zone == "remote", attachWorkspace, displayRoot(t))
		})
	}
}
