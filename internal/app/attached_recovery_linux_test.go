//go:build linux && !android

// Drive the real local display protocol around a disposable routed console.
// Only the native dialog response is supplied by the fixture.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"os"
	"path/filepath"
	"strings"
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
	checkMeshWorkspaceSave(t, true)
}

type workspaceCall func(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)

func workspaceConnection(t *testing.T, n *Runtime, attached bool, root string) (workspaceCall, func()) {
	t.Helper()
	if !attached {
		return n.Workspace, func() {}
	}
	if n.Personal.Fingerprint() == "" {
		mustInference(t, n.Personal.Unlock([]byte("test password")))
	}
	client, closeClient := attachFixture(t, n, root)
	return client.Workspace, closeClient
}

func TestMeshWorkspaceSaveRecovery(t *testing.T) {
	checkMeshWorkspaceSave(t, false)
}

func checkMeshWorkspaceSave(t *testing.T, attached bool) {
	n, relay, owner, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	clientPath := filepath.Join(displayRoot(t), "reader.db")
	open := func() *Runtime {
		db, err := persistence.Open(ctx, clientPath)
		mustInference(t, err)
		mustInference(t, db.Migrate(ctx))
		t.Cleanup(func() {
			_ = db.Close()
		})
		client := &Runtime{database: db, Personal: n.Personal, Keys: n.Keys}
		client.mesh.fixture = n.mesh.fixture
		return client
	}
	n = open()
	mustInference(t, n.database.SaveWorkerAccess(ctx, "owner", "127.0.0.1:1", owner.peer.ID, owner.c.Access))
	for peer := range n.mesh.fixture {
		mustInference(t, n.database.RememberGUIPeer(ctx, n.Personal.Fingerprint(), domain.PoolDevice{ID: peer, Host: "relay"}))
	}
	file := filepath.Join(root, "marker")
	mustInference(t, os.WriteFile(file, []byte("initial"), 0600))
	read := domain.WorkspaceRequest{ProjectID: id, Path: "marker", Action: "read"}
	workspace, closeClient := workspaceConnection(t, n, attached, filepath.Dir(clientPath))
	first, err := workspace(ctx, read)
	mustInference(t, err)
	if first.Text != "initial" || first.ReadOnly {
		t.Fatal("wrong initial read")
	}
	operation, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	save := domain.WorkspaceRequest{ProjectID: id, Path: read.Path, Base: first.Base, ID: operation, Text: strings.Repeat("&", domain.WorkspaceTextLimit-4) + "🌐", Action: "save"}
	relay.Keys.Lock()
	_, err = workspace(ctx, save)
	if err == nil {
		t.Fatal("saved without a route")
	}
	data, err := os.ReadFile(file)
	mustInference(t, err)
	if string(data) != "initial" {
		t.Fatal("failed save mutated owner checkout")
	}
	tooLarge := save
	tooLarge.Text += "x"
	tooLarge.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	mustInference(t, relay.Keys.Unlock(""))
	_, err = workspace(ctx, tooLarge)
	if err == nil {
		t.Fatal("oversize edit accepted")
	}
	data, err = os.ReadFile(file)
	mustInference(t, err)
	if string(data) != "initial" {
		t.Fatal("oversize edit changed the checkout")
	}
	closeClient()
	mustInference(t, n.database.Close())
	n = open()
	old := workspace
	workspace, _ = workspaceConnection(t, n, attached, filepath.Dir(clientPath))
	if attached {
		_, err = old(ctx, save)
		if err == nil {
			t.Fatal("retired desktop session saved pending edit")
		}
	}
	base, body, pending, found, err := n.database.RemoteDraft(ctx, n.Personal.Fingerprint(), id, read.Path)
	mustInference(t, err)
	if !found || base != first.Base || body != save.Text || pending != operation {
		t.Fatal("pending edit changed across rejection and reopen")
	}
	draft, err := workspace(ctx, read)
	mustInference(t, err)
	if draft.Text != save.Text || !draft.Editing {
		t.Fatal("lost the local draft")
	}
	retry := save
	retry.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = workspace(ctx, retry)
	mustInference(t, err)
	_, _, _, found, err = n.database.RemoteDraft(ctx, n.Personal.Fingerprint(), id, read.Path)
	mustInference(t, err)
	if found {
		t.Fatal("completed edit remained pending")
	}
	data, err = os.ReadFile(file)
	mustInference(t, err)
	if string(data) != save.Text {
		t.Fatal("owner did not receive edit")
	}
	mustInference(t, os.WriteFile(file, []byte("later"), 0600))
	_, project, _ := strings.Cut(id, "/")
	save.ProjectID = project
	_, err = owner.c.Workspace(ctx, save)
	mustInference(t, err)
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = owner.c.Workspace(ctx, save)
	if !errors.Is(err, httpapi.ErrWorkspaceConflict) {
		t.Fatal("new operation with stale base did not conflict")
	}
	current, err := workspace(ctx, read)
	mustInference(t, err)
	if current.Text != "later" {
		t.Fatal("retry overwrote later edit or returned stale text")
	}
	save.ProjectID = id
	save.Base = current.Base
	save.Text = first.Text
	save.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = workspace(ctx, save)
	mustInference(t, err)
	data, err = os.ReadFile(file)
	mustInference(t, err)
	if string(data) != first.Text {
		t.Fatal("reversible edit failed")
	}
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
