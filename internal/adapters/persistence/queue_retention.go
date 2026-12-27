// Compact only superseded pool transitions after a signed owner policy edit.
// Each task keeps its newest state. Attempts, results and policy receipts are separate.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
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

func changesLeaseAssignments(e identity.PolicyEdit) bool {
	return e.Kind == "device_pools" || e.Kind == "pool_service" && e.Value == "remove" &&
		(e.Service == DirectHash || e.Service == HashService)
}

// Capture the difference before device_pools replaces the owner's entire list.
// Removing another worker's local hash service has no effect on our leases.
func leaseWithdrawals(ctx context.Context, tx *sql.Tx, e identity.PolicyEdit, owner string) ([]identity.PolicyEdit, error) {
	if !changesLeaseAssignments(e) {
		return nil, nil
	}
	if e.Kind == "pool_service" && e.Service == DirectHash {
		return []identity.PolicyEdit{e}, nil
	}
	if e.Target != owner {
		return nil, nil
	}
	if e.Kind == "pool_service" {
		return []identity.PolicyEdit{e}, nil
	}
	var selected []string
	err := json.Unmarshal([]byte(e.Value), &selected)
	if err != nil {
		return nil, err
	}
	keep := make(map[string]bool, len(selected))
	for _, pool := range selected {
		keep[pool] = true
	}
	rows, err := tx.QueryContext(ctx, "SELECT pool FROM pool_services WHERE cluster=? AND worker=? AND service=?", e.Cluster, owner, HashService)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var removed []identity.PolicyEdit
	for rows.Next() {
		var pool string
		err = rows.Scan(&pool)
		if err != nil {
			return nil, err
		}
		if !keep[pool] {
			removed = append(removed, identity.PolicyEdit{Cluster: e.Cluster, Pool: pool, Target: owner, Service: HashService})
		}
	}
	return removed, rows.Err()
}

// Each changed task appends one contiguous revision in the same transaction.
// A batch can cross a retention boundary without ending exactly on it.
func expireDirectLeases(ctx context.Context, tx *sql.Tx, e identity.PolicyEdit) (bool, error) {
	result, err := tx.ExecContext(ctx, `UPDATE pool_tasks SET lease_until=0
 WHERE cluster=? AND pool=? AND (? OR lease_worker=?) AND service=? AND state='running' AND lease_until<>0`,
		e.Cluster, e.Pool, e.Service == HashService, e.Target, DirectHash)
	if err != nil {
		return false, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed == 0 {
		return false, err
	}
	var head int64
	err = tx.QueryRowContext(ctx, "SELECT MAX(revision) FROM pool_queue_events WHERE cluster=? AND pool=?", e.Cluster, e.Pool).Scan(&head)
	if err != nil {
		return false, err
	}
	return true, compactQueueBatch(ctx, tx, e.Cluster, e.Pool, head, changed)
}

func compactQueueBatch(ctx context.Context, tx *sql.Tx, cluster, pool string, head, changed int64) error {
	if head%64 >= changed {
		return nil
	}
	return compactQueue(ctx, tx, cluster, pool)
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
