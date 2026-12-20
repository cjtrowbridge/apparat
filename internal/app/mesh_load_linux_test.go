//go:build linux && !android

// Measure bounded owner reads and terminal fan-out through real loopback relays.
// All registrations, files, terminal sessions and identities belong to the test.
package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestMeshWorkspaceLoad(t *testing.T) {
	n, _, owner, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	host, _, _ := strings.Cut(id, "/")
	for i := range 255 {
		name := fmt.Sprintf("fixture-%04d", i)
		mustInference(t, owner.p.db.RegisterProject(ctx, domain.Project{ID: name, Name: name, Location: filepath.Join(root, name)}))
	}
	seen := map[string]bool{}
	before := ""
	start := time.Now()
	for {
		rows, err := n.ProjectPage(ctx, host, before)
		mustInference(t, err)
		if len(rows) == 0 || len(rows) > 32 {
			t.Fatal("invalid page size", len(rows))
		}
		for _, row := range rows {
			if seen[row.ID] {
				t.Fatal("duplicate project")
			}
			seen[row.ID] = true
		}
		before = rows[len(rows)-1].NextCursor
		if before == "" {
			break
		}
	}
	if !seen[id] || len(seen) != 256 {
		t.Fatal("missing projects", len(seen))
	}
	t.Log("256 routed catalog entries", time.Since(start))
	git := func(args ...string) {
		t.Helper()
		flags := []string{"-C", root, "-c", "user.name=Fixture", "-c", "user.email=test@localhost", "-c", "commit.gpgSign=false", "-c", "core.hooksPath=/dev/null"}
		mustInference(t, exec.CommandContext(ctx, "git", append(flags, args...)...).Run())
	}
	git("init")
	for i := range 2048 {
		mustInference(t, os.WriteFile(filepath.Join(root, fmt.Sprintf("entry-%04d", i)), []byte("base"), 0600))
	}
	git("add", ".")
	git("commit", "-m", "fixture")
	mustInference(t, os.WriteFile(filepath.Join(root, "entry-2047"), []byte("edited"), 0600))
	start = time.Now()
	v, err := n.Workspace(ctx, domain.WorkspaceRequest{Action: "directory-status", Path: ".", ProjectID: id})
	mustInference(t, err)
	if len(v.Changes) != 1 || v.Changes[0].Path != "entry-2047" || v.Changes[0].Marker != "C" {
		t.Fatal("incorrect change set", len(v.Changes))
	}
	t.Log("routed status for 2048 files", time.Since(start))
}

func TestMeshTerminalFanout(t *testing.T) {
	requireMeshTerminal(t)
	n, primary, owner, id, _, dir := meshWorkspace(t)
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()
	call := func(action, arg string) {
		t.Helper()
		_, err := n.Workspace(ctx, domain.WorkspaceRequest{ProjectID: id, ID: session, Path: ".", Action: action, Argument: arg})
		mustInference(t, err)
	}
	call("terminal-start", "")
	backup := addBackupRelay(t, n, owner, n.Personal, dir)
	backup.Keys.Lock()
	const readers = 8
	ready := make(chan struct{}, readers)
	result := make(chan struct{}, readers)
	for range readers {
		wg.Go(func() {
			var first, final sync.Once
			_ = n.WatchDirectory(ctx, id, ".", session, func(v *domain.WorkspaceView) {
				if v == nil || v.AccessRevoked {
					return
				}
				first.Do(func() {
					ready <- struct{}{}
				})
				if strings.Contains(v.Report, "receipt-1") {
					final.Do(func() {
						result <- struct{}{}
					})
				}
			})
		})
	}
	wait := func(ch chan struct{}) {
		t.Helper()
		for i := range readers {
			select {
			case <-ch:
			case <-ctx.Done():
				t.Fatal("incomplete terminal fan-out", i)
			}
		}
	}
	wait(ready)
	primary.Keys.Lock()
	// Keep both routes unavailable for a full two-second authorization interval.
	time.Sleep(2500 * time.Millisecond)
	start := time.Now()
	// Use the owner's existing session to emit output while readers reconnect.
	_, project, _ := strings.Cut(id, "/")
	_, err = owner.p.runtime.serveWorkspace(ctx, owner.c.Access, domain.WorkspaceRequest{ProjectID: project, ID: session, Path: ".", Action: "terminal-input", Argument: "printf 'receipt-%d\\n' $((++seen))\r"})
	mustInference(t, err)
	mustInference(t, backup.Keys.Unlock(""))
	wait(result)
	t.Log("eight readers received output after primary lock", time.Since(start))
	call("terminal-stop", "")
}
