// Verifies scoped remote operations on an actual SQLite registration and working file.
// Includes conflict handling, lost save acknowledgments, read-cache validation and grant revocation.
package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOwnerWorkspaceLifecycle(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "node.db")
	db, err := persistence.Open(ctx, dbPath)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(err)
	defer func() {
		_ = db.Close()
	}()
	check(db.Migrate(ctx))
	worker, err := identity.Generate()
	check(err)
	device := identity.NewSession(t.TempDir())
	check(device.Install(nil, "", "plain", "", "", true))
	check(device.SetHostname("editor-fixture"))
	person := identity.NewPersonal(t.TempDir())
	check(person.Create("Test", []byte("test secret")))
	pin := identity.Fingerprint(worker.Public)
	check(db.ConfirmOwner(ctx, pin, person.Fingerprint()))
	proof, err := person.SignLogin(device, pin, identity.ClaimDigest("fixture"))
	check(err)
	caller, err := db.Login(ctx, proof)
	check(err)
	dir := t.TempDir()
	const project = "remote-test"
	check(db.RegisterProject(ctx, domain.Project{ID: project, Location: dir, Name: "workspace"}))
	file := filepath.Join(dir, "file")
	check(os.WriteFile(file, []byte("first"), 0600))
	n := Runtime{database: db}
	defer n.pages.Close()
	q := domain.WorkspaceRequest{Action: "read", ProjectID: project, Path: "file"}
	view, err := n.serveWorkspace(ctx, caller, q)
	check(err)
	if view.Text != "first" {
		t.Fatal("admin could not read without a grant")
	}
	fixture, err := sql.Open("sqlite", dbPath)
	check(err)
	defer func() {
		_ = fixture.Close()
	}()
	_, err = fixture.Exec("UPDATE cluster_users SET admin=0 WHERE user_id=?", caller.User)
	check(err)
	// Legacy checkout write grants must never override the current cluster role.
	_, err = fixture.Exec("INSERT INTO workspace_grants VALUES(?,?,?)", project, caller.User, "write")
	check(err)
	caller, err = db.CurrentAccess(ctx, caller.Cluster, caller.User, caller.Device)
	check(err)
	v, err := n.serveWorkspace(ctx, caller, q)
	check(err)
	if !v.ReadOnly {
		t.Fatal("member received editable file")
	}
	q.Known = v.Base
	v, err = n.serveWorkspace(ctx, caller, q)
	check(err)
	if !v.ReadOnly || !v.Unchanged || v.Text != "" {
		t.Fatal("warm read sent redundant content")
	}
	q.Known = ""
	q.Action = "save"
	q.Base = projectgit.Digest("first")
	q.Text = "replacement"
	q.ID, err = domain.NewID(time.Now(), nil)
	check(err)
	_, err = n.serveWorkspace(ctx, caller, q)
	if !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("read grant allowed write")
	}
	scopes, err := db.WorkspaceScopes(ctx, project, caller.User)
	check(err)
	if len(scopes) != 1 || scopes[0] != "read" {
		t.Fatal(scopes)
	}
	check(db.WorkspaceGrant(ctx, project, caller.User, "write", false))
	_, err = fixture.Exec("UPDATE cluster_users SET admin=1 WHERE user_id=?", caller.User)
	check(err)
	check(os.WriteFile(file, []byte("external"), 0600))
	_, err = n.serveWorkspace(ctx, caller, q)
	if !errors.Is(err, httpapi.ErrWorkspaceConflict) {
		t.Fatal("expected conflict", err)
	}
	q.Base = projectgit.Digest("external")
	q.ID, err = domain.NewID(time.Now(), nil)
	check(err)
	_, err = n.serveWorkspace(ctx, caller, q)
	check(err)
	check(os.WriteFile(file, []byte("later"), 0600))
	_, err = n.serveWorkspace(ctx, caller, q)
	check(err)
	body, err := os.ReadFile(file)
	check(err)
	if string(body) != "later" {
		t.Fatal("retry overwrote a later edit")
	}
	_, err = fixture.Exec("UPDATE cluster_users SET admin=0,admission='blocked' WHERE user_id=?", caller.User)
	check(err)
	_, err = n.serveWorkspace(ctx, caller, q)
	if !errors.Is(err, httpapi.ErrDenied) {
		t.Fatal("revoked reader retained write")
	}
}

func TestRegistryPagesAndReaderVisibility(t *testing.T) {
	ctx := context.Background()
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	err = db.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 70; i++ {
		id := fmt.Sprintf("remote-%03d", i)
		err = db.RegisterProject(ctx, domain.Project{ID: id, Name: id, Location: id})
		if err != nil {
			t.Fatal(err)
		}
	}
	before := ""
	seen := map[string]bool{}
	for {
		page, err := db.RegistryPage(ctx, before)
		if err != nil || len(page) == 0 || len(page) > 32 {
			t.Fatal(len(page), err)
		}
		for _, p := range page {
			if seen[p.ID] {
				t.Fatal("duplicate cursor result")
			}
			seen[p.ID] = true
		}
		before = page[len(page)-1].NextCursor
		if before == "" {
			break
		}
	}
	if len(seen) != 70 {
		t.Fatal("incomplete catalog")
	}
}

func TestWorkspaceLoginDuringDemotion(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	n := Runtime{Personal: actor.person, Keys: actor.device}
	access := persistence.Access{User: actor.person.Fingerprint(), Device: identity.Fingerprint(actor.device.Public()), Admission: "approved", Admin: true}
	admin := &httpapi.WorkerClient{Worker: "target", Access: access}
	member := access
	member.Admin = false
	other := &httpapi.WorkerClient{Worker: "other", Access: access}
	open := func() (*httpapi.WorkerClient, error) {
		return other, nil
	}
	_, err := n.cachedWorker(t.Context(), "worker-other", open)
	mustInference(t, err)
	_, err = n.cachedWorker(t.Context(), "worker-target", func() (*httpapi.WorkerClient, error) {
		n.workspaceConnection.refreshRole("target", member)
		return admin, nil
	})
	if !errors.Is(err, domain.ErrWorkerSessionExpired) {
		t.Fatal("delayed administrator login survived demotion", err)
	}
	retry, err := n.cachedWorker(t.Context(), "worker-target", func() (*httpapi.WorkerClient, error) {
		return &httpapi.WorkerClient{Worker: "target", Access: member}, nil
	})
	mustInference(t, err)
	if retry.Access.Admin {
		t.Fatal("demoted login was cached")
	}
	kept, err := n.cachedWorker(t.Context(), "worker-other", func() (*httpapi.WorkerClient, error) {
		return nil, errors.New("unrelated credential evicted")
	})
	mustInference(t, err)
	if kept != other {
		t.Fatal("wrong worker credential")
	}
}

func TestOwnerWatchCapacity(t *testing.T) {
	legacy := &httpapi.WorkerClient{}
	active := httpapi.Watch{Project: "fixture", Directory: strings.Repeat("&", 900)}
	extra := active
	extra.Directory += "x"
	closed := false
	group := &ownerWatch{readers: map[*viewReader]httpapi.Watch{new(viewReader): active}, cancel: func() {
		closed = true
	}}
	cache := ownerConnection{watches: map[*httpapi.WorkerClient]*ownerWatch{legacy: group}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := cache.follow(ctx, legacy, extra, nil)
	if !errors.Is(err, errWatchCapacity) || closed || len(group.readers) != 1 {
		t.Fatal("extra selection disturbed active session")
	}
	active.After = strings.Repeat("x", 43)
	if !group.accepts(legacy, active) {
		t.Fatal("duplicate resource was charged twice")
	}
	for len(group.readers) < 16 {
		group.readers[new(viewReader)] = active
	}
	if group.accepts(legacy, active) {
		t.Fatal("reader count ignored")
	}
}

// A cached login may still permit reads after the worker withdraws write access.
func checkReadOnlyReview(t *testing.T, actor workspaceActor, client *httpapi.WorkerClient, read domain.WorkspaceRequest, owner domain.WorkspaceView, role func(string)) {
	t.Helper()
	ctx := t.Context()
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "client.db"))
	requireWorkspaceOK(t, err)
	defer func() {
		_ = db.Close()
	}()
	requireWorkspaceOK(t, db.Migrate(ctx))
	n := &Runtime{Personal: actor.person, Keys: actor.device, database: db}
	_, err = n.cachedWorker(ctx, "fixture", func() (*httpapi.WorkerClient, error) {
		return client, nil
	})
	requireWorkspaceOK(t, err)
	read.ProjectID = "fixture/" + read.ProjectID
	user := actor.person.Fingerprint()
	requireWorkspaceOK(t, db.PutRemoteDraft(ctx, user, read.ProjectID, read.Path, "opening", "private draft", ""))
	checkDraft := func() {
		t.Helper()
		recovered, e := n.remoteWorkspace(ctx, read)
		requireWorkspaceOK(t, e)
		if recovered.ReadOnly || recovered.Text != "private draft" || recovered.Base != "opening" {
			t.Fatal("fresh administrator read lost private draft")
		}
	}
	checkDraft()
	role("approved")
	for _, action := range []string{"read", "compare", "rebase"} {
		req := read
		req.Action = action
		req.Base = "opening"
		req.Text = "private draft"
		req.Argument = owner.Base
		view, e := n.remoteWorkspace(ctx, req)
		requireWorkspaceOK(t, e)
		if !view.ReadOnly || view.ComparedBase != "" || view.Text != owner.Text || view.Base != owner.Base {
			t.Errorf("%s returned a draft or offered a rebase after demotion", action)
		}
	}
	base, body, _, found, err := db.RemoteDraft(ctx, user, read.ProjectID, read.Path)
	requireWorkspaceOK(t, err)
	if !found || base != "opening" || body != "private draft" {
		t.Fatal("read-only review changed the private draft or its base")
	}
	role("admin")
	checkDraft()
	role("approved")
}

func TestPendingLocalFileSave(t *testing.T) {
	for _, c := range []struct {
		checkout, draft, state string
	}{
		{"opening", "edit", "interrupted"},
		{"edit", "", "applied"},
		{"outside", "edit", "conflicted"},
		{"edit", "later", "applied"},
	} {
		t.Run(c.state+"-"+c.draft, func(t *testing.T) {
			ctx := t.Context()
			path := filepath.Join(t.TempDir(), "node.db")
			root := t.TempDir()
			open := func() *Runtime {
				db, err := persistence.Open(ctx, path)
				mustInference(t, err)
				mustInference(t, db.Migrate(ctx))
				return &Runtime{database: db}
			}
			n := open()
			defer func() {
				_ = n.database.Close()
			}()
			project, err := domain.NewID(time.Now(), nil)
			mustInference(t, err)
			mustInference(t, n.database.RegisterProject(ctx, domain.Project{ID: project, Name: "local", Location: root}))
			id, err := domain.NewID(time.Now(), nil)
			mustInference(t, err)
			save := domain.WorkspaceRequest{Action: "save", ID: id, ProjectID: project, Path: "example", Base: projectgit.Digest("opening"), Text: "edit"}
			file := filepath.Join(root, save.Path)
			mustInference(t, os.WriteFile(file, []byte("opening"), 0600))
			tx := fileTransaction{Path: save.Path, Base: save.Base, Result: projectgit.Digest(save.Text), State: "pending"}
			raw, err := json.Marshal(tx)
			mustInference(t, err)
			mustInference(t, n.database.PrepareWorkspaceSave(ctx, save, string(raw)))
			if c.draft == "later" {
				mustInference(t, n.database.SaveDraft(ctx, project, save.Path, save.Base, c.draft))
			}
			mustInference(t, n.database.Close())
			mustInference(t, os.WriteFile(file, []byte(c.checkout), 0600))
			n = open()
			read := domain.WorkspaceRequest{Action: "read", ProjectID: project, Path: save.Path}
			v, err := n.Workspace(ctx, read)
			mustInference(t, err)
			if c.draft != "" && (v.Text != c.draft || v.Base != save.Base) {
				t.Fatal("lost draft or original revision")
			}
			mustInference(t, n.database.Close())
			n = open()
			kind, record, err := n.database.ProjectEntry(ctx, project, id)
			mustInference(t, err)
			var got fileTransaction
			mustInference(t, json.Unmarshal([]byte(record), &got))
			if kind != "save" || got.State != c.state || got.Result != tx.Result {
				t.Fatal("incorrect durable outcome", got.State)
			}
			_, err = n.Workspace(ctx, save)
			if (err != nil) != (c.state == "conflicted") || err != nil && !errors.Is(err, domain.ErrWorkspaceConflict) {
				t.Fatal("incorrect retry outcome", err)
			}
			want := save.Text
			if c.state == "conflicted" {
				want = c.checkout
			}
			data, err := os.ReadFile(file)
			mustInference(t, err)
			if string(data) != want {
				t.Fatal("retry changed an independent edit or failed to apply")
			}
			_, body, found, err := n.database.Draft(ctx, project, save.Path)
			mustInference(t, err)
			if found != (c.state == "conflicted" || c.draft == "later") || found && body != c.draft {
				t.Fatal("incorrect retained draft after retry")
			}
		})
	}
}
