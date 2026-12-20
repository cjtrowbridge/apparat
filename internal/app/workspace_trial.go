// Keep the physical workspace acceptance fixture separate from user checkouts.
// The worker continues serving its normal authenticated project endpoints.
package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

// WorkspaceTrial exposes only synthetic data and never changes membership.
func WorkspaceTrial(ctx context.Context, db *persistence.DB, cache string, ready func(string)) (err error) {
	id, err := domain.NewID(time.Now(), nil)
	if err != nil {
		return err
	}
	root, err := os.MkdirTemp(cache, "workspace-trial-")
	if err != nil {
		return err
	}
	original, err := os.Lstat(root)
	if err != nil {
		return err
	}
	defer func() {
		current, check := os.Lstat(root)
		if check != nil || !os.SameFile(original, current) {
			err = errors.Join(err, errors.New("trial directory changed, inspect before cleanup"))
			return
		}
		err = errors.Join(err, os.RemoveAll(root))
	}()
	p, err := projectgit.Create(ctx, "", root, "Apparat-trial-"+id[len(id)-6:])
	if err != nil {
		return err
	}
	p.ID = id
	err = os.WriteFile(filepath.Join(p.Location, "marker.txt"), []byte("Initial test marker\n"), 0600)
	if err != nil {
		return err
	}
	err = db.RegisterProject(ctx, p)
	if err != nil {
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = errors.Join(err, db.RemoveTrialProject(cleanup, id, p.Location))
	}()
	location, err := db.ProjectLocation(ctx, id)
	if err != nil || location != p.Location {
		return errors.New("trial registration unavailable")
	}
	ready(p.Name)
	<-ctx.Done()
	return nil
}
