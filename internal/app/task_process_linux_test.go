// Exercise the gap between artifact publication and recording task completion.
// The SQLite fault and unclean exit affect only the test child's private owner.
package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

type taskCrashFixture struct {
	Root, Checkout string
	Request        domain.WorkspaceRequest
}

func interruptTaskCommit(t *testing.T) {
	var f taskCrashFixture
	mustInference(t, json.NewDecoder(os.Stdin).Decode(&f))
	n := childRuntime(t, f.Root)
	ctx := t.Context()
	mustInference(t, n.database.RegisterProject(ctx, domain.Project{ID: f.Request.ProjectID, Name: "fixture", Location: f.Checkout}))
	inject, err := sql.Open("sqlite", n.config.DatabasePath)
	mustInference(t, err)
	_, err = inject.ExecContext(ctx, `CREATE TRIGGER interrupt_task BEFORE UPDATE OF body ON project_entries
	WHEN NEW.kind='run' AND json_extract(NEW.body,'$.State')='completed'
	BEGIN SELECT RAISE(ABORT, 'fixture interrupted completion'); END`)
	mustInference(t, err)
	_, err = n.projectTask(ctx, f.Checkout, f.Request)
	if err == nil || !strings.Contains(err.Error(), "fixture interrupted completion") {
		t.Fatal("missed final write failure", err)
	}
	published, err := os.ReadFile(filepath.Join(n.config.ArtifactsDir, projectgit.Digest("original")))
	mustInference(t, err)
	if string(published) != "original" {
		t.Fatal("artifact was not published")
	}
	_, err = inject.ExecContext(ctx, "DROP TRIGGER interrupt_task")
	mustInference(t, err)
	os.Exit(47)
}

func TestOwnerTaskProcessRecovery(t *testing.T) {
	if os.Getenv("APPARAT_FIXTURE_CHILD") == "task-commit" {
		interruptTaskCommit(t)
		return
	}
	root, checkout := t.TempDir(), t.TempDir()
	mustInference(t, os.Mkdir(filepath.Join(checkout, ".apparat"), 0700))
	spec := `{"version":1,"tasks":[{"id":"snapshot","label":"Save fixture","enabled":true,"action":"snapshot-text","path":"input.txt"}]}`
	mustInference(t, os.WriteFile(filepath.Join(checkout, ".apparat", "tasks.json"), []byte(spec), 0600))
	path := filepath.Join(checkout, "input.txt")
	mustInference(t, os.WriteFile(path, []byte("original"), 0600))
	project, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	run, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	q := domain.WorkspaceRequest{ProjectID: project, ID: run, Approved: true, Action: "run", Argument: "snapshot", Path: "."}
	body, err := json.Marshal(taskCrashFixture{root, checkout, q})
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestOwnerTaskProcessRecovery$")
	cmd.Env = append(os.Environ(), "APPARAT_FIXTURE_CHILD=task-commit")
	cmd.Stdin = bytes.NewReader(body)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 47 {
		t.Fatal("owner missed interruption boundary", err)
	}
	n := childRuntime(t, root)
	mustInference(t, os.WriteFile(path, []byte("replacement"), 0600))
	for _, action := range []string{"run", "artifact"} {
		check := q
		check.Action = action
		view, err := n.projectTask(ctx, checkout, check)
		if err == nil || err.Error() != "run state: interrupted" || view.Report != "" {
			t.Fatal("interrupted run replayed or exposed an artifact", action, err)
		}
	}
	history := domain.WorkspaceRequest{Action: "runs", ProjectID: q.ProjectID}
	view, err := n.projectTask(ctx, checkout, history)
	mustInference(t, err)
	if len(view.Choices) != 1 || view.Choices[0].State != "interrupted" || view.Choices[0].ID != q.ID {
		t.Fatal("recovered history did not preserve the original ID")
	}
	q.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = n.projectTask(ctx, checkout, q)
	mustInference(t, err)
	q.Action = "artifact"
	view, err = n.projectTask(ctx, checkout, q)
	mustInference(t, err)
	if view.Report != "Verified input.txt\nreplacement" {
		t.Fatal("new run returned an earlier artifact")
	}
}

func outputOwner(t *testing.T, root string) *Runtime {
	t.Helper()
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd", Args: []string{"--runtime-dir", root, "--desktop-service"}})
	mustInference(t, err)
	n, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	mustInference(t, n.Initialize(t.Context()))
	t.Cleanup(func() {
		_ = n.Close()
	})
	return n
}

func TestInterruptedOutputRemoval(t *testing.T) {
	ctx := t.Context()
	if os.Getenv("APPARAT_FIXTURE_CHILD") == "output-removal" {
		var f taskCrashFixture
		mustInference(t, json.NewDecoder(os.Stdin).Decode(&f))
		n := childRuntime(t, f.Root)
		q := f.Request
		mustInference(t, n.database.RegisterProject(ctx, domain.Project{ID: q.ProjectID, Name: "fixture", Location: f.Checkout}))
		for _, body := range []string{"unused", "shared"} {
			mustInference(t, os.WriteFile(filepath.Join(f.Checkout, "input.txt"), []byte(body), 0600))
			q.Action = "run"
			id, err := domain.NewID(time.Now(), nil)
			mustInference(t, err)
			q.ID = id
			_, err = n.Workspace(ctx, q)
			mustInference(t, err)
			file := filepath.Join(n.config.ArtifactsDir, projectgit.Digest(body))
			// Deny removal after the history write, even when tests run as root.
			mustInference(t, os.Rename(file, file+".hold"))
			mustInference(t, os.Mkdir(file, 0700))
			blocker := filepath.Join(file, "block")
			mustInference(t, os.WriteFile(blocker, nil, 0600))
			q.Action = "delete-artifact"
			_, err = n.Workspace(ctx, q)
			if err == nil {
				t.Fatal("missed removal failure")
			}
			mustInference(t, os.Remove(blocker))
			mustInference(t, os.Remove(file))
			mustInference(t, os.Rename(file+".hold", file))
		}
		// A new completed run can acquire the same bytes before restart.
		_, err := n.Workspace(ctx, f.Request)
		mustInference(t, err)
		os.Exit(48)
	}
	root, checkout := t.TempDir(), t.TempDir()
	mustInference(t, os.Mkdir(filepath.Join(checkout, ".apparat"), 0700))
	spec := `{"version":1,"tasks":[{"id":"snapshot","enabled":true,"action":"snapshot-text","path":"input.txt"}]}`
	mustInference(t, os.WriteFile(filepath.Join(checkout, ".apparat", "tasks.json"), []byte(spec), 0600))
	project, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	run, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	q := domain.WorkspaceRequest{ProjectID: project, ID: run, Approved: true, Action: "run", Argument: "snapshot", Path: "."}
	body, err := json.Marshal(taskCrashFixture{root, checkout, q})
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestInterruptedOutputRemoval$")
	cmd.Env = append(os.Environ(), "APPARAT_FIXTURE_CHILD=output-removal")
	cmd.Stdin = bytes.NewReader(body)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 48 {
		t.Fatal("missed interruption boundary", err)
	}
	for range 2 {
		n := outputOwner(t, root)
		q.Action = "runs"
		history, err := n.Workspace(ctx, q)
		mustInference(t, err)
		deleted := 0
		for _, row := range history.Choices {
			if row.State == "deleted" && row.ID != run {
				deleted++
			}
		}
		if deleted != 2 || len(history.Choices) != 3 {
			t.Fatal("lost run state")
		}
		q.Action = "artifact"
		v, err := n.Workspace(ctx, q)
		mustInference(t, err)
		source, err := os.ReadFile(filepath.Join(checkout, "input.txt"))
		mustInference(t, err)
		if v.Report != "Verified input.txt\nshared" || string(source) != "shared" {
			t.Fatal("shared output or source lost")
		}
		_, err = os.Stat(filepath.Join(n.config.ArtifactsDir, projectgit.Digest("unused")))
		if !os.IsNotExist(err) {
			t.Fatal("deleted output left on disk after restart", err)
		}
		mustInference(t, n.Close())
	}
}

// Interrupt the transaction before commit and after unlink. A later retry
// must tolerate missing bytes and preserve a replacement at the same path.
func TestOutputRemovalBoundaries(t *testing.T) {
	ctx := t.Context()
	root, checkout := t.TempDir(), t.TempDir()
	n := outputOwner(t, root)
	project, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	mustInference(t, n.database.RegisterProject(ctx, domain.Project{ID: project, Name: "fixture", Location: checkout}))
	inject, err := sql.Open("sqlite", n.config.DatabasePath)
	mustInference(t, err)
	defer func() {
		_ = inject.Close()
	}()
	execSQL := func(stmt string) {
		t.Helper()
		_, e := inject.ExecContext(ctx, stmt)
		mustInference(t, e)
	}
	seed := func(text string, expires int64) (domain.WorkspaceRequest, string) {
		t.Helper()
		id, e := domain.NewID(time.Now(), nil)
		mustInference(t, e)
		digest := projectgit.Digest(text)
		data, e := json.Marshal(artifactRun{State: "completed", Digest: digest, Expires: expires, Path: "input.txt"})
		mustInference(t, e)
		ok, e := n.database.ReserveEntry(ctx, project, id, "run", string(data))
		mustInference(t, e)
		if !ok {
			t.Fatal("failed to reserve run")
		}
		mustInference(t, publishArtifact(n.config.ArtifactsDir, digest, text))
		return domain.WorkspaceRequest{ProjectID: project, ID: id, Action: "delete-artifact", Approved: true, Path: "."}, filepath.Join(n.config.ArtifactsDir, digest)
	}
	q, path := seed("before", 0)
	execSQL(`CREATE TRIGGER stop_marker BEFORE INSERT ON local_runtime WHEN NEW.key GLOB 'pending_output/*'
 BEGIN SELECT RAISE(ABORT,'fixture interrupted marker'); END`)
	_, err = n.Workspace(ctx, q)
	if err == nil || !strings.Contains(err.Error(), "fixture interrupted marker") {
		t.Fatal("marker fault was missed")
	}
	execSQL("DROP TRIGGER stop_marker")
	q.Action = "artifact"
	v, err := n.Workspace(ctx, q)
	mustInference(t, err)
	if v.Report != "Verified input.txt\nbefore" {
		t.Fatal("failed transaction lost completed output")
	}
	execSQL(`CREATE TRIGGER stop_clear BEFORE DELETE ON local_runtime WHEN OLD.key GLOB 'pending_output/*'
 BEGIN SELECT RAISE(ABORT,'fixture interrupted clear'); END`)
	q.Action = "delete-artifact"
	_, err = n.Workspace(ctx, q)
	if err == nil {
		t.Fatal("missed post-removal error")
	}
	_, err = os.Stat(path)
	if !os.IsNotExist(err) {
		t.Fatal("file still present before cleanup acknowledgement")
	}
	execSQL("DROP TRIGGER stop_clear")
	expiry, other := seed("expiry", 1)
	expiry.Action = "artifact"
	mustInference(t, os.WriteFile(other, []byte("replacement"), 0600))
	_, err = n.Workspace(ctx, expiry)
	if err == nil {
		t.Fatal("overwritten file accepted")
	}
	pending, err := n.database.PendingOutputs(ctx, "")
	mustInference(t, err)
	if len(pending) != 2 {
		t.Fatal("pending references", len(pending))
	}
	mustInference(t, n.Close())
	n = outputOwner(t, root)
	pending, err = n.database.PendingOutputs(ctx, "")
	mustInference(t, err)
	data, err := os.ReadFile(other)
	mustInference(t, err)
	if len(pending) != 1 || pending[0] != projectgit.Digest("expiry") || string(data) != "replacement" {
		t.Fatal("missing file blocked recovery or modified output was removed")
	}
	_, err = n.Workspace(ctx, expiry)
	if err == nil || err.Error() != "run state: expired" {
		t.Fatal("expired output became readable")
	}
	mustInference(t, os.WriteFile(other, []byte("expiry"), 0600))
	mustInference(t, n.Close())
	n = outputOwner(t, root)
	pending, err = n.database.PendingOutputs(ctx, "")
	mustInference(t, err)
	_, err = os.Stat(other)
	if len(pending) != 0 || !os.IsNotExist(err) {
		t.Fatal("last retry failed")
	}
}

func TestOutputRecoveryPages(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	n := outputOwner(t, root)
	db, err := sql.Open("sqlite", n.config.DatabasePath)
	mustInference(t, err)
	tx, err := db.BeginTx(ctx, nil)
	mustInference(t, err)
	// Keep the earliest marker blocked through two complete pages.
	blocked := strings.Repeat("0", 64)
	link := filepath.Join(n.config.ArtifactsDir, blocked)
	sentinel := filepath.Join(t.TempDir(), "keep")
	mustInference(t, os.WriteFile(sentinel, []byte("keep"), 0600))
	mustInference(t, os.Symlink(sentinel, link))
	for i := range 130 {
		digest := blocked
		if i != 0 {
			text := strings.Repeat("x", i)
			digest = projectgit.Digest(text)
			mustInference(t, publishArtifact(n.config.ArtifactsDir, digest, text))
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO local_runtime VALUES(?,'',0)", "pending_output/"+digest)
		mustInference(t, err)
	}
	mustInference(t, tx.Commit())
	mustInference(t, db.Close())
	mustInference(t, n.Close())
	probe := childRuntime(t, root)
	rows, err := probe.database.PendingOutputs(ctx, "")
	mustInference(t, err)
	if len(rows) != 64 {
		t.Fatal("smoke test consumed pending removals")
	}
	mustInference(t, probe.Close())
	n = outputOwner(t, root)
	rows, err = n.database.PendingOutputs(ctx, "")
	mustInference(t, err)
	if len(rows) != 1 || rows[0] != blocked {
		t.Fatal("blocked reference stalled later work", len(rows))
	}
	dest, err := os.Readlink(link)
	mustInference(t, err)
	data, err := os.ReadFile(sentinel)
	mustInference(t, err)
	if dest != sentinel || string(data) != "keep" {
		t.Fatal("changed a foreign file")
	}
	for i := range 129 {
		digest := projectgit.Digest(strings.Repeat("x", i+1))
		_, err = os.Stat(filepath.Join(n.config.ArtifactsDir, digest))
		if !os.IsNotExist(err) {
			t.Fatal("left an unreferenced file", i)
		}
	}
}
