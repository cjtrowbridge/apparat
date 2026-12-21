// Compact only superseded pool transitions after a signed owner policy edit.
// Each task keeps its newest state. Attempts, results and policy receipts are separate.
package persistence

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/cjtrowbridge/apparat/internal/identity"
)

func queueHistoryKey(cluster, pool string) string {
	return "queue-history/v1/" + cluster + "/" + pool
}

func setQueueHistory(ctx context.Context, tx *sql.Tx, e identity.PolicyEdit) error {
	keep, err := strconv.Atoi(e.Value)
	if err != nil || keep < 0 || keep > 65536 || strconv.Itoa(keep) != e.Value || e.Pool == "" || e.Service != "" || e.Target == "" {
		return errors.New("invalid queue history policy")
	}
	var owner string
	err = tx.QueryRowContext(ctx, `SELECT worker FROM worker_cluster JOIN cluster_pools USING(cluster)
 WHERE cluster=? AND pool=?`, e.Cluster, e.Pool).Scan(&owner)
	if err != nil {
		return errors.New("unknown queue pool")
	}
	if e.Target != owner {
		// The same signed log may be replayed by other workers. Each owns
		// its own journal and cannot discard history on another's behalf.
		return nil
	}
	_, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime(key,value,updated_at_ms) VALUES(?,?,0)", queueHistoryKey(e.Cluster, e.Pool), e.Value)
	if err != nil {
		return err
	}
	return compactQueue(ctx, tx, e.Cluster, e.Pool)
}

func compactQueue(ctx context.Context, tx *sql.Tx, cluster, pool string) error {
	var keep int
	err := tx.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", queueHistoryKey(cluster, pool)).Scan(&keep)
	if errors.Is(err, sql.ErrNoRows) || err == nil && keep == 0 {
		return nil
	}
	if err != nil || keep < 1 || keep > 65536 {
		return errors.New("unreadable queue history policy")
	}
	// Retaining each creator's last task rows preserves all reader heads and
	// the global maximum used by the revision trigger, including across restart.
	_, err = tx.ExecContext(ctx, `DELETE FROM pool_queue_events WHERE cluster=?1 AND pool=?2
 AND revision <= (SELECT max(revision)-?3 FROM pool_queue_events WHERE cluster=?1 AND pool=?2)
 AND revision NOT IN (SELECT max(revision) FROM pool_queue_events WHERE cluster=?1 AND pool=?2 GROUP BY creator,task)`, cluster, pool, keep)
	return err
}
