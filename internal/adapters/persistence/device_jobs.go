// Persist explicitly targeted hash requests alongside the existing owner queue.
// Keep submission identity immutable and check live caller and executor grants.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

const DirectHash = "direct-hash-text"

var ErrJobDenied = errors.New("device job unavailable")
var ErrJobConflict = errors.New("device job conflict")

type DeviceJob struct {
	Version                                            int
	ID, Cluster, Owner, Pool, Executor, Service, Input string
}

type deviceEnvelope struct {
	DeviceJob
	Device string
}

type JobStatus struct {
	ID, Owner, Pool, Executor, State string
	Fence                            int64
	Result                           *DeviceResult `json:",omitempty"`
}

func (j DeviceJob) Valid() bool {
	return j.Version == 1 && domain.ValidID(j.ID) && j.Cluster != "" && len(j.Owner) == 43 && j.Executor != j.Owner && len(j.Executor) == 43 && j.Service == DirectHash && j.Pool != "" && len(j.Pool) <= 128 && !domain.RetiredPool(j.Pool) && len(j.Input) <= 4096 && utf8.ValidString(j.Input) && utf8.ValidString(j.Pool)
}

// Policy on the authoritative worker must explicitly name the executor.
// A grant for the legacy local hash service alone never sends data to peers.
func directGrant(ctx context.Context, tx *sql.Tx, owner, executor, pool string) (string, error) {
	var cluster string
	err := tx.QueryRowContext(ctx, `SELECT w.cluster FROM worker_cluster w JOIN pool_services s USING(cluster)
 WHERE w.worker=? AND s.pool=? AND s.worker=? AND s.service=?
 AND EXISTS(SELECT 1 FROM pool_services h WHERE h.cluster=w.cluster AND h.pool=s.pool AND h.worker=w.worker AND h.service='hash-text')
 AND NOT EXISTS(SELECT 1 FROM device_participation p WHERE p.cluster=w.cluster AND p.target IN(w.worker,s.worker) AND p.paused=1)
 AND NOT EXISTS(SELECT 1 FROM revoked_devices r WHERE r.cluster=w.cluster AND r.device=s.worker)`, owner, pool, executor, DirectHash).Scan(&cluster)
	if err != nil {
		return "", ErrJobDenied
	}
	return cluster, nil
}

func acceptDeviceJob(ctx context.Context, tx *sql.Tx, a Access, j DeviceJob, now int64) error {
	cluster, err := directGrant(ctx, tx, j.Owner, j.Executor, j.Pool)
	if err != nil || cluster != a.Cluster || cluster != j.Cluster || directAccess(ctx, tx, a, j.Pool) != nil {
		return ErrJobDenied
	}
	raw, err := json.Marshal(deviceEnvelope{j, a.Device})
	if err != nil {
		return err
	}
	var old string
	err = tx.QueryRowContext(ctx, "SELECT prompt FROM pool_tasks WHERE cluster=? AND service=? AND id=? AND creator=?", cluster, DirectHash, j.ID, a.User).Scan(&old)
	if err == nil {
		if old != string(raw) {
			return ErrJobConflict
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var available bool
	err = tx.QueryRowContext(ctx, `SELECT count(*)<coalesce((SELECT max_active FROM pool_limits WHERE cluster=?1 AND pool=?2),64)
 AND NOT EXISTS(SELECT 1 FROM local_runtime WHERE key IN ('worker_update_drain_requested','worker_update_installing') AND value='1')
 FROM pool_tasks WHERE cluster=?1 AND pool=?2 AND creator=?3 AND state IN ('queued','running')`, cluster, j.Pool, a.User).Scan(&available)
	if err != nil || !available {
		return ErrJobConflict
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO pool_tasks(cluster,pool,id,creator,service,prompt,created_ms,updated_ms,state)
 VALUES(?,?,?,?,?,?,?,?,'queued')`, cluster, j.Pool, j.ID, a.User, DirectHash, string(raw), now, now)
	return err
}

func (db *DB) SubmitDeviceJob(ctx context.Context, a Access, j DeviceJob) error {
	if !j.Valid() {
		return ErrJobDenied
	}
	db.queueMu.Lock()
	defer db.queueMu.Unlock()
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	err = acceptDeviceJob(ctx, tx, a, j, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	return db.commitQueue(ctx, tx, queueView{a.Cluster, j.Pool, a.User})
}

func (db *DB) DeviceJobStatus(ctx context.Context, a Access, owner, id string, cancel bool) (JobStatus, error) {
	var status JobStatus
	db.queueMu.Lock()
	defer db.queueMu.Unlock()
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return status, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	var raw string
	err = tx.QueryRowContext(ctx, `SELECT prompt,state,fence FROM pool_tasks WHERE cluster=? AND creator=? AND service=? AND id=?`, a.Cluster, a.User, DirectHash, id).Scan(&raw, &status.State, &status.Fence)
	var j deviceEnvelope
	if err != nil || json.Unmarshal([]byte(raw), &j) != nil || j.Owner != owner || j.Device != a.Device || queueAccess(ctx, tx, a, j.Pool) != nil {
		return JobStatus{}, ErrJobDenied
	}
	status.Owner, status.ID, status.Pool, status.Executor = owner, id, j.Pool, j.Executor
	if cancel && status.State != "cancelled" {
		if status.State == "succeeded" {
			return JobStatus{}, ErrJobConflict
		}
		_, err = tx.ExecContext(ctx, `UPDATE pool_tasks SET state='cancelled',lease_until=0,updated_ms=? WHERE cluster=? AND pool=? AND id=?`, time.Now().UnixMilli(), a.Cluster, j.Pool, id)
		if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE pool_task_attempts SET outcome='cancelled' WHERE cluster=? AND pool=? AND task=? AND outcome='active'`, a.Cluster, j.Pool, id)
		}
		if err != nil {
			return JobStatus{}, err
		}
		status.State = "cancelled"
		return status, db.commitQueue(ctx, tx, queueView{a.Cluster, j.Pool, a.User})
	}
	if status.State == "succeeded" {
		var b []byte
		err = tx.QueryRowContext(ctx, `SELECT receipt FROM pool_task_artifacts WHERE cluster=? AND pool=? AND task=? AND slot='result'`, a.Cluster, j.Pool, id).Scan(&b)
		var result DeviceResult
		if err != nil || json.Unmarshal(b, &result) != nil || !result.Matches(j.DeviceJob, status.Fence) {
			return JobStatus{}, ErrJobConflict
		}
		status.Result = &result
	}
	return status, nil
}

// Save before sending. A transport failure leaves the same ID available for
// reconciliation without turning the requester into a second queue owner.
func outboxKey(a Access, owner, id string) string {
	return "device-outbox/v1/" + a.Cluster + "/" + a.User + "/" + a.Device + "/" + owner + "/" + id
}

func (db *DB) StageDeviceJob(ctx context.Context, a Access, j DeviceJob) error {
	if !j.Valid() || a.Cluster != j.Cluster || a.Device == "" || a.User == "" {
		return ErrJobDenied
	}
	raw, err := json.Marshal(j)
	if err != nil {
		return err
	}
	res, err := db.sql.ExecContext(ctx, `INSERT INTO local_runtime VALUES(?,?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value WHERE value=excluded.value`, outboxKey(a, j.Owner, j.ID), string(raw), time.Now().UnixMilli())
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil || count != 1 {
		return ErrJobConflict
	}
	return nil
}

func (db *DB) OutboundDeviceJob(ctx context.Context, a Access, owner, id string) (DeviceJob, error) {
	var j DeviceJob
	var raw string
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", outboxKey(a, owner, id)).Scan(&raw)
	if err != nil || json.Unmarshal([]byte(raw), &j) != nil || !j.Valid() || j.Owner != owner || j.ID != id || j.Cluster != a.Cluster {
		return DeviceJob{}, ErrJobDenied
	}
	return j, nil
}

func directAccess(ctx context.Context, tx *sql.Tx, a Access, pool string) error {
	if queueAccess(ctx, tx, a, pool) != nil {
		return ErrJobDenied
	}
	var allowed bool
	err := tx.QueryRowContext(ctx, `SELECT admin OR EXISTS(SELECT 1 FROM effective_pool_grants WHERE cluster=?1 AND pool=?3 AND service=?4 AND principal IN(?2,'public')) FROM cluster_users WHERE cluster=?1 AND user_id=?2`, a.Cluster, a.User, pool, DirectHash).Scan(&allowed)
	if err != nil || !allowed {
		return ErrJobDenied
	}
	return nil
}

// Require local enrollment and an explicit hash service assignment for the owner.
func (db *DB) DirectPools(ctx context.Context, cluster, worker, owner string) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT s.pool FROM pool_services s JOIN pool_services h USING(cluster,pool)
 JOIN worker_cluster w ON w.cluster=s.cluster AND w.worker=s.worker
 WHERE s.cluster=? AND s.worker=? AND s.service=? AND h.worker=? AND h.service=?
 AND NOT EXISTS(SELECT 1 FROM device_participation WHERE cluster=s.cluster AND target IN(s.worker,h.worker) AND paused=1)
 AND NOT EXISTS(SELECT 1 FROM revoked_devices WHERE cluster=s.cluster AND device IN(s.worker,h.worker))
 AND NOT EXISTS(SELECT 1 FROM local_runtime WHERE key IN ('worker_update_drain_requested','worker_update_installing') AND value='1')
 ORDER BY s.pool`, cluster, worker, DirectHash, owner, HashService)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var pools []string
	for rows.Next() {
		var pool string
		err = rows.Scan(&pool)
		if err != nil {
			return nil, err
		}
		if !domain.RetiredPool(pool) {
			pools = append(pools, pool)
		}
	}
	return pools, rows.Err()
}

// A cached observation is never an authorization decision or a live read.
// Retain terminal outcomes and reject older attempts after a route change.
func (s JobStatus) ValidFor(j DeviceJob) bool {
	if s.ID != j.ID || s.Owner != j.Owner || s.Executor != j.Executor || s.Pool != j.Pool || s.Fence < 0 {
		return false
	}
	switch s.State {
	case "queued":
		return s.Result == nil && s.Fence == 0
	case "running":
		return s.Result == nil && s.Fence > 0
	case "cancelled":
		return s.Result == nil
	case "succeeded":
		return s.Result != nil && s.Result.Matches(j, s.Fence)
	}
	return false
}

func (db *DB) RememberDeviceStatus(ctx context.Context, a Access, s JobStatus) error {
	j, err := db.OutboundDeviceJob(ctx, a, s.Owner, s.ID)
	if err != nil || !s.ValidFor(j) {
		return ErrJobDenied
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	res, err := db.sql.ExecContext(ctx, `INSERT INTO local_runtime VALUES(?,?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at_ms=excluded.updated_at_ms WHERE value=excluded.value OR
 (json_extract(value,'$.State') IN ('queued','running') AND json_extract(value,'$.Fence')<=json_extract(excluded.value,'$.Fence'))`, outboxKey(a, s.Owner, s.ID)+"/status", string(raw), time.Now().UnixMilli())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return ErrJobConflict
	}
	return nil
}

func (db *DB) LastDeviceStatus(ctx context.Context, a Access, owner, id string) (JobStatus, error) {
	j, err := db.OutboundDeviceJob(ctx, a, owner, id)
	if err != nil {
		return JobStatus{}, err
	}
	var raw string
	var s JobStatus
	err = db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", outboxKey(a, owner, id)+"/status").Scan(&raw)
	if err != nil || json.Unmarshal([]byte(raw), &s) != nil || !s.ValidFor(j) {
		return JobStatus{}, ErrJobDenied
	}
	return s, nil
}
