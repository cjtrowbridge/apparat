// Issue one durable, fenced lease per successful worker poll.
// A signed bounded result is committed only at the owner, in the queue transaction.
package persistence

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type DeviceLease struct {
	Job          DeviceJob
	Lease        string
	Fence, Until int64
}

type DeviceResult struct {
	Lease, JobDigest, Hash string
	Fence                  int64
	Key                    ed25519.PublicKey
	Signature              []byte
}

func (r DeviceResult) message() []byte {
	r.Signature = nil
	raw, _ := json.Marshal(r)
	return append([]byte("apparat/device-result/v1\x00"), raw...)
}

func deviceDigest(j DeviceJob) string {
	raw, _ := json.Marshal(j)
	return identity.ClaimDigest(string(raw))
}

func directHash(input string) string {
	sum := sha256.Sum256([]byte(input))
	return hex.EncodeToString(sum[:])
}

func (r DeviceResult) Matches(j DeviceJob, fence int64) bool {
	return domain.ValidID(r.Lease) && r.Fence == fence && fence > 0 && r.JobDigest == deviceDigest(j) && r.Hash == directHash(j.Input) && len(r.Key) == ed25519.PublicKeySize && identity.Fingerprint(r.Key) == j.Executor && ed25519.Verify(r.Key, r.message(), r.Signature)
}

func (l DeviceLease) Execute(keys *identity.Session) (DeviceResult, error) {
	if !l.Job.Valid() || identity.Fingerprint(keys.Public()) != l.Job.Executor || !domain.ValidID(l.Lease) || l.Fence <= 0 {
		return DeviceResult{}, ErrJobDenied
	}
	result := DeviceResult{Lease: l.Lease, Fence: l.Fence, JobDigest: deviceDigest(l.Job), Hash: directHash(l.Job.Input), Key: keys.Public()}
	sig, err := keys.Sign(result.message())
	result.Signature = sig
	return result, err
}

func claimKey(worker, id string) string {
	return "device-claim/v1/" + worker + "/" + id
}

type attemptRef struct {
	Pool, Task, Lease string
	Fence             int64
}

func findAttempt(ctx context.Context, tx *sql.Tx, worker, id string) (attemptRef, error) {
	var ref attemptRef
	var raw string
	err := tx.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", claimKey(worker, id)).Scan(&raw)
	if err == nil {
		err = json.Unmarshal([]byte(raw), &ref)
	}
	return ref, err
}

// Poll IDs deduplicate successful claims after response loss. The per-worker
// namespace keeps even a guessed poll ID from granting a different peer access.
func (db *DB) ClaimDeviceJob(ctx context.Context, owner, worker, pool, poll string, now time.Time) (DeviceLease, error) {
	var lease DeviceLease
	if !domain.ValidID(poll) {
		return lease, ErrJobDenied
	}
	db.queueMu.Lock()
	defer db.queueMu.Unlock()
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return lease, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	cluster, err := directGrant(ctx, tx, owner, worker, pool)
	if err != nil {
		return lease, err
	}
	ref, err := findAttempt(ctx, tx, worker, poll)
	replay := err == nil
	if !replay && !errors.Is(err, sql.ErrNoRows) {
		return lease, err
	}
	if replay && ref.Pool != pool {
		return lease, ErrJobConflict
	}
	var raw, user string
	at := now.UnixMilli()
	err = tx.QueryRowContext(ctx, `SELECT prompt,creator,fence,lease_until FROM pool_tasks t
 WHERE cluster=?1 AND pool=?2 AND service=?3 AND CASE WHEN service=?3 THEN json_extract(prompt,'$.Executor') END=?4
 AND CASE WHEN service=?3 THEN json_extract(prompt,'$.Owner') END=?5
 AND EXISTS(SELECT 1 FROM cluster_users u JOIN cluster_devices_authorized d USING(cluster,user_id)
  WHERE u.cluster=t.cluster AND u.user_id=t.creator AND d.device_id=json_extract(t.prompt,'$.Device') AND u.admission='approved'
  AND NOT EXISTS(SELECT 1 FROM revoked_devices WHERE cluster=t.cluster AND device=d.device_id)
  AND (u.admin=1 OR (EXISTS(SELECT 1 FROM effective_pool_grants g WHERE g.cluster=t.cluster AND g.pool=t.pool AND g.service=?6 AND g.principal IN(t.creator,'public')) AND EXISTS(SELECT 1 FROM effective_pool_grants g WHERE g.cluster=t.cluster AND g.pool=t.pool AND g.service=?3 AND g.principal IN(t.creator,'public')))))
 AND ((?7 AND id=?8 AND fence=?9 AND state='running' AND lease_worker=?4 AND lease_until>?10)
 OR (NOT ?7 AND (state='queued' OR (state='running' AND lease_until<=?10))
 AND NOT EXISTS(SELECT 1 FROM pool_tasks busy WHERE busy.cluster=?1 AND busy.service=?3 AND busy.lease_worker=?4 AND busy.state='running' AND busy.lease_until>?10)
 AND NOT EXISTS(SELECT 1 FROM local_runtime WHERE key IN ('worker_update_drain_requested','worker_update_installing') AND value='1')))
 ORDER BY created_ms,id LIMIT 1`, cluster, pool, DirectHash, worker, owner, HashService, replay, ref.Task, ref.Fence, at).Scan(&raw, &user, &lease.Fence, &lease.Until)
	if replay && errors.Is(err, sql.ErrNoRows) {
		return lease, ErrJobConflict
	}
	if err != nil {
		return lease, err
	}
	var j deviceEnvelope
	if json.Unmarshal([]byte(raw), &j) != nil || !j.Valid() || directAccess(ctx, tx, Access{Cluster: cluster, User: user, Device: j.Device}, pool) != nil {
		return lease, ErrJobDenied
	}
	lease.Job, lease.Lease = j.DeviceJob, ref.Lease
	if replay {
		return lease, nil
	}
	lease.Lease, err = domain.NewID(now, nil)
	if err != nil {
		return DeviceLease{}, err
	}
	lease.Fence++
	lease.Until = now.Add(time.Minute).UnixMilli()
	_, err = tx.ExecContext(ctx, `UPDATE pool_task_attempts SET outcome='expired' WHERE cluster=? AND pool=? AND task=? AND outcome='active'`, cluster, pool, j.ID)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE pool_tasks SET state='running',fence=?,lease_worker=?,lease_until=?,updated_ms=? WHERE cluster=? AND pool=? AND id=?`, lease.Fence, worker, lease.Until, at, cluster, pool, j.ID)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO pool_task_attempts VALUES(?,?,?,?,?,?,?,'active')`, cluster, pool, j.ID, lease.Fence, worker, at, lease.Until)
	}
	if err == nil {
		record, _ := json.Marshal(attemptRef{pool, j.ID, lease.Lease, lease.Fence})
		_, err = tx.ExecContext(ctx, "INSERT INTO local_runtime VALUES(?1,?2,?3),(?4,?2,?3)", claimKey(worker, poll), string(record), at, claimKey(worker, lease.Lease))
	}
	if err != nil {
		return DeviceLease{}, err
	}
	return lease, db.commitQueue(ctx, tx, queueView{cluster, pool, user})
}

// Renewals use an absolute deadline to avoid extending a lease on identical retries.
// A completed replay must be byte-identical and belong to the same lease.
func (db *DB) UpdateDeviceLease(ctx context.Context, owner, worker, pool, id string, fence, until int64, result *DeviceResult, now time.Time) error {
	db.queueMu.Lock()
	defer db.queueMu.Unlock()
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	cluster, err := directGrant(ctx, tx, owner, worker, pool)
	if err != nil {
		return err
	}
	ref, err := findAttempt(ctx, tx, worker, id)
	if err != nil || ref.Pool != pool || ref.Lease != id || ref.Fence != fence {
		return ErrJobDenied
	}
	var raw, user, state string
	var expires, started int64
	err = tx.QueryRowContext(ctx, `SELECT t.prompt,t.creator,t.state,t.lease_until,a.started_ms FROM pool_tasks t JOIN pool_task_attempts a
 ON t.cluster=a.cluster AND t.pool=a.pool AND t.id=a.task AND t.fence=a.fence
 WHERE t.cluster=? AND t.pool=? AND t.id=? AND t.fence=? AND t.lease_worker=? AND t.service=?`, cluster, pool, ref.Task, fence, worker, DirectHash).Scan(&raw, &user, &state, &expires, &started)
	var j deviceEnvelope
	if err != nil || json.Unmarshal([]byte(raw), &j) != nil || j.Owner != owner || j.Executor != worker || directAccess(ctx, tx, Access{Cluster: cluster, User: user, Device: j.Device}, pool) != nil {
		return ErrJobDenied
	}
	at := now.UnixMilli()
	if result != nil {
		if result.Lease != id || !result.Matches(j.DeviceJob, fence) {
			return ErrJobConflict
		}
		if state == "succeeded" {
			var same bool
			b, _ := json.Marshal(result)
			err = tx.QueryRowContext(ctx, "SELECT receipt=? FROM pool_task_artifacts WHERE cluster=? AND pool=? AND task=? AND slot='result'", b, cluster, pool, j.ID).Scan(&same)
			if err == nil && same {
				return nil
			}
			return ErrJobConflict
		}
	}
	if state != "running" || expires <= at {
		return ErrJobConflict
	}
	if result == nil {
		if until < expires || until > started+300000 || until > at+90000 {
			return ErrJobConflict
		}
		if until == expires {
			return nil
		}
		_, err = tx.ExecContext(ctx, "UPDATE pool_task_attempts SET expires_ms=? WHERE cluster=? AND pool=? AND task=? AND fence=?", until, cluster, pool, j.ID, fence)
		if err == nil {
			_, err = tx.ExecContext(ctx, "UPDATE pool_tasks SET lease_until=?,updated_ms=? WHERE cluster=? AND pool=? AND id=?", until, at, cluster, pool, j.ID)
		}
	} else {
		b, _ := json.Marshal(result)
		_, err = tx.ExecContext(ctx, "INSERT INTO pool_task_artifacts VALUES(?,?,?,'result',?,?)", cluster, pool, j.ID, result.Hash, b)
		if err == nil {
			_, err = tx.ExecContext(ctx, "UPDATE pool_task_attempts SET outcome='succeeded' WHERE cluster=? AND pool=? AND task=? AND fence=?", cluster, pool, j.ID, fence)
		}
		if err == nil {
			_, err = tx.ExecContext(ctx, "UPDATE pool_tasks SET state='succeeded',lease_until=0,updated_ms=? WHERE cluster=? AND pool=? AND id=?", at, cluster, pool, j.ID)
		}
	}
	if err != nil {
		return err
	}
	return db.commitQueue(ctx, tx, queueView{cluster, pool, user})
}
