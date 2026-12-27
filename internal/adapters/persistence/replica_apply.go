// Applies a pinned worker's view and authorized queue pages atomically.
// Newly hidden pools lose their cached rows when a new view is installed.
package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"slices"
	"time"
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
	var reset string
	err = tx.QueryRowContext(ctx, `SELECT coalesce(r.revision,0),r.body,coalesce(m.value,'')
 FROM (SELECT 1) LEFT JOIN worker_replicas r ON r.worker=? AND r.user=? AND r.device=?
 LEFT JOIN local_runtime m ON m.key=?`, w, a.User, a.Device, replicaResetKey(w, a)).Scan(&stored, &raw, &reset)
	if err != nil {
		return err
	}
	if stored != cursor.Revision || reset != cursor.reset {
		return errors.New("concurrent replica change")
	}
	var r SignedReplica
	if page.Snapshot != nil {
		r = *page.Snapshot
		if !r.Valid(w, a) || r.View.Revision < stored || r.View.Admin != a.Admin {
			return errors.New("invalid worker snapshot")
		}
		err = pruneHardware(ctx, tx, w, a, r.View.Devices)
		if err != nil {
			return err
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
	// Invalidate even outstanding requests made with an empty local view.
	reset, err := NewID()
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime(key,value,updated_at_ms) VALUES(?,?,?)", replicaResetKey(w, a), reset, UTCMillis(time.Now()))
	if err != nil {
		return err
	}
	for _, stmt := range []string{"DELETE FROM replica_policy WHERE worker=? AND user=? AND device=?", "DELETE FROM replica_queue WHERE worker=? AND user=? AND device=?", "DELETE FROM worker_replicas WHERE worker=? AND user=? AND device=?"} {
		_, err = tx.ExecContext(ctx, stmt, w, a.User, a.Device)
		if err != nil {
			return err
		}
	}
	// Match the exact reader and worker. Fingerprints can contain SQL
	// wildcard characters, and other users and cluster replicas must survive.
	prefix := "model-transfer/" + a.User + "/" + w + "/"
	_, err = tx.ExecContext(ctx, "DELETE FROM local_runtime WHERE substr(key,1,length(?))=?", prefix, prefix)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE claimed_workers SET hardware=NULL,roster_hardware=NULL,usage=NULL,inventory=NULL,heard=0 WHERE worker=? AND owner=?", w, a.User)
	if err != nil {
		return err
	}
	return tx.Commit()
}
