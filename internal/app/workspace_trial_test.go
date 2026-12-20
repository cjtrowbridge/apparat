// Verify temporary registration and cancellation against a disposable database.
// Reassigning the trial ID must never remove the new checkout on exit.
package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestWorkspaceTrial(t *testing.T) {
	ctx := t.Context()
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "owner.db"))
	mustInference(t, err)
	defer func() {
		_ = db.Close()
	}()
	mustInference(t, db.Migrate(ctx))
	original := domain.Project{ID: "keep", Name: "keep", Location: t.TempDir()}
	mustInference(t, db.RegisterProject(ctx, original))
	cache := t.TempDir()
	for _, replace := range []bool{false, true} {
		run, cancel := context.WithCancel(ctx)
		defer cancel()
		replacement := t.TempDir()
		var trial domain.Project
		err = WorkspaceTrial(run, db, cache, func(name string) {
			rows, e := db.Projects(ctx)
			mustInference(t, e)
			for _, p := range rows {
				if p.Name == name {
					trial = p
				}
			}
			if trial.ID == "" || trial.ID == original.ID {
				t.Fatal("missing isolated registration")
			}
			_, e = os.Stat(filepath.Join(trial.Location, "marker.txt"))
			mustInference(t, e)
			if replace {
				mustInference(t, db.UpdateProject(ctx, trial.ID, replacement, "renamed", ""))
			}
			cancel()
		})
		if (err != nil) != replace {
			t.Fatal("unexpected trial cleanup outcome", err)
		}
		rows, e := db.Projects(ctx)
		mustInference(t, e)
		if !replace && len(rows) != 1 || replace && len(rows) != 2 {
			t.Fatal("wrong retained registrations")
		}
		kept, e := db.ProjectLocation(ctx, original.ID)
		mustInference(t, e)
		if kept != original.Location {
			t.Fatal("original checkout changed")
		}
		if replace {
			kept, e = db.ProjectLocation(ctx, trial.ID)
			mustInference(t, e)
			if kept != replacement {
				t.Fatal("replacement checkout changed")
			}
		}
		entries, e := os.ReadDir(cache)
		mustInference(t, e)
		if len(entries) != 0 {
			t.Fatal("temporary directory retained")
		}
	}
}
