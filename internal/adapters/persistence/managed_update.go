// Fence new work in the same write transaction that checks for active jobs.
// Only release the installation marker created by this managed owner.
package persistence

import (
	"context"
	"errors"
)

// SelectManagedUpdates runs before this connection is shared with any caller.
func (db *DB) SelectManagedUpdates() {
	db.managed = true
}

func (db *DB) FenceManagedUpdate(ctx context.Context) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	_, err = tx.ExecContext(ctx, `INSERT INTO local_runtime VALUES('managed_update', '1', 0)`)
	if err != nil {
		return err
	}
	var busy bool
	err = tx.QueryRowContext(ctx, `SELECT
 EXISTS(SELECT 1 FROM local_runtime WHERE key IN ('worker_update_installing','worker_update_drain_requested') AND value='1')
 OR EXISTS(SELECT 1 FROM pool_tasks WHERE state='running')
 OR EXISTS(SELECT 1 FROM inference_jobs WHERE state IN ('owned','dispatching') AND json_extract(claim,'$.Executor')=(SELECT worker FROM worker_cluster WHERE singleton=1))
 OR EXISTS(SELECT 1 FROM project_entries WHERE kind='run' AND json_extract(body,'$.State') IN ('pending','queued','running','assigned'))`).Scan(&busy)
	if err != nil {
		return err
	}
	if busy {
		return errors.New("node is busy")
	}
	_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES('worker_update_installing','1',0)")
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) ResumeManagedUpdate(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM local_runtime WHERE key IN ('worker_update_installing','managed_update')
 AND EXISTS(SELECT 1 FROM local_runtime WHERE key='managed_update' AND value='1')`)
	return err
}

// ResumeLegacyUpdate runs before claim listeners and background workers.
// A second writer in the discovery process can prevent an in-flight
// policy or queue read transaction from advancing to its first write.
func (db *DB) ResumeLegacyUpdate(ctx context.Context) error {
	if db.managed {
		return errors.New("legacy update recovery requires a legacy worker")
	}
	_, err := db.sql.ExecContext(ctx, `INSERT OR REPLACE INTO local_runtime
 SELECT 'worker_update_installing','0',0
 UNION ALL SELECT 'worker_update_manual','1',0
 WHERE EXISTS(SELECT 1 FROM local_runtime WHERE key='worker_update_drain_requested' AND value='1')`)
	return err
}
