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
