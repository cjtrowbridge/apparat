// Applies a pinned worker's view and authorized queue pages atomically.
// Newly hidden pools lose their cached rows when a new view is installed.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"slices"
)

type SyncPage struct {
	QueueSignature []byte                   `json:",omitempty"`
	Usage          *domain.DeviceUsage      `json:",omitempty"`
	Snapshot       *SignedReplica           `json:",omitempty"`
	Queues         map[string][]QueueChange `json:",omitempty"`
}

func (db *DB) ApplyReplica(ctx context.Context, w string, a Access, cursor SyncCursor, page SyncPage) error {
	if page.Snapshot == nil && len(page.Queues) == 0 && page.Usage == nil {
		return nil
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	var stored uint64
	var raw []byte
	err = tx.QueryRowContext(ctx, "SELECT revision,body FROM worker_replicas WHERE worker=? AND user=? AND device=?", w, a.User, a.Device).Scan(&stored, &raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if stored != cursor.Revision {
		return errors.New("concurrent replica change")
	}
	var r SignedReplica
	if page.Snapshot != nil {
		r = *page.Snapshot
		if !r.Valid(w, a) || r.View.Revision < stored || r.View.Admin != a.Admin {
			return errors.New("invalid worker snapshot")
		}
		raw, err = json.Marshal(r)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO worker_replicas VALUES(?,?,?,?,?) ON CONFLICT(worker,user,device) DO UPDATE SET revision=excluded.revision,body=excluded.body", w, a.User, a.Device, r.View.Revision, raw)
		if err != nil {
			return err
		}
		if !r.View.Admin {
			_, err = tx.ExecContext(ctx, "DELETE FROM replica_policy WHERE worker=? AND user=? AND device=?", w, a.User, a.Device)
			if err != nil {
				return err
			}
		}
		// Another sync can fill a previously empty queue after this request
		// captured its cursor. Prune the actual cache against the signed view.
		_, err = tx.ExecContext(ctx, `DELETE FROM replica_queue
			WHERE worker=? AND user=? AND device=?
			AND NOT EXISTS (SELECT 1 FROM json_each(?, '$.View.Pools') WHERE value=replica_queue.pool)`,
			w, a.User, a.Device, string(raw))
		if err != nil {
			return err
		}
	} else {
		err = json.Unmarshal(raw, &r)
		if err != nil || !r.Valid(w, a) || a.Admin != r.View.Admin {
			return errors.New("missing current authorization snapshot")
		}
	}
	for pool, changes := range page.Queues {
		if !slices.Contains(r.View.Pools, pool) {
			return errors.New("unexpected pool")
		}
		var head int64
		err = tx.QueryRowContext(ctx, "SELECT coalesce(max(revision),0) FROM replica_queue WHERE worker=? AND user=? AND device=? AND pool=?", w, a.User, a.Device, pool).Scan(&head)
		if err != nil || head != cursor.Queues[pool] {
			return errors.New("stale queue page")
		}
		for _, e := range changes {
			if e.Revision <= head || e.ID == "" {
				return errors.New("invalid queue revision")
			}
			data, err := json.Marshal(e)
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO replica_queue VALUES(?,?,?,?,?,?)", w, a.User, a.Device, pool, e.Revision, data)
			if err != nil {
				return err
			}
			head = e.Revision
		}
		// This reader stores current observations. Only the owner needs the
		// transition journal. Retain the maximum revision for every task,
		// which also preserves the page cursor across a restart.
		if len(changes) > 0 {
			_, err = tx.ExecContext(ctx, `DELETE FROM replica_queue WHERE worker=?1 AND user=?2 AND device=?3 AND pool=?4
 AND revision NOT IN (SELECT MAX(revision) FROM replica_queue WHERE worker=?1 AND user=?2 AND device=?3 AND pool=?4 GROUP BY json_extract(body,'$.ID'))`, w, a.User, a.Device, pool)
			if err != nil {
				return err
			}
		}
	}
	if page.Usage != nil {
		raw, err := json.Marshal(page.Usage)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE claimed_workers SET usage=? WHERE worker=? AND owner=? AND cluster=? AND usage IS NOT ?", raw, w, a.User, a.Cluster, raw)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (db *DB) ForgetReplica(ctx context.Context, w string, a Access) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	for _, stmt := range []string{"DELETE FROM replica_policy WHERE worker=? AND user=? AND device=?", "DELETE FROM replica_queue WHERE worker=? AND user=? AND device=?", "DELETE FROM worker_replicas WHERE worker=? AND user=? AND device=?"} {
		_, err = tx.ExecContext(ctx, stmt, w, a.User, a.Device)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "UPDATE claimed_workers SET hardware=NULL,roster_hardware=NULL,usage=NULL,inventory=NULL,heard=0 WHERE worker=? AND owner=?", w, a.User)
	if err != nil {
		return err
	}
	return tx.Commit()
}
