// Persists voluntary worker withdrawal and its replay fence across updater restarts.
// A returning worker imports the surviving replicas' receipts before it can vote.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

type WorkerWithdrawal struct{ Worker, Generation, Phase string }

func (db *DB) Withdrawal(ctx context.Context) (w WorkerWithdrawal, err error) {
	err = db.sql.QueryRowContext(ctx, "SELECT worker,generation,phase FROM inference_withdrawals WHERE phase!='released'").Scan(&w.Worker, &w.Generation, &w.Phase)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return
}
func (db *DB) SetWithdrawal(ctx context.Context, w WorkerWithdrawal) error {
	result, err := db.sql.ExecContext(ctx, `INSERT INTO inference_withdrawals VALUES(?,?,?) ON CONFLICT(worker) DO UPDATE SET generation=excluded.generation,phase=excluded.phase
 WHERE (excluded.generation>generation AND phase='released') OR excluded.generation=generation AND (phase=excluded.phase OR phase!='released' AND (excluded.phase IN ('closing','releasing','released') OR phase='prepared' AND excluded.phase='away'))`, w.Worker, w.Generation, w.Phase)
	return inferenceChange(result, err)
}
func (db *DB) OpenOwnership(ctx context.Context) (bool, error) {
	var busy bool
	err := db.sql.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inference_jobs WHERE state IN ('owned','dispatching') OR state='finished' AND delivered=0 AND json_extract(claim,'$.Executor')=(SELECT worker FROM worker_cluster)
 AND (active_delivered=0 OR NOT EXISTS(SELECT 1 FROM deferred_results WHERE job=inference_jobs.id)
 OR EXISTS(SELECT 1 FROM deferred_results d LEFT JOIN device_participation p ON p.target=d.worker AND p.cluster=(SELECT cluster FROM worker_cluster)
 WHERE d.job=inference_jobs.id AND COALESCE(p.paused,0)=0)))`).Scan(&busy)
	return busy, err
}
func (db *DB) NextInferenceRecord(ctx context.Context, after string) (r domain.InferenceRecord, err error) {
	return scanInference(db.sql.QueryRowContext(ctx, "SELECT body,state,claim,output FROM inference_jobs WHERE id>? ORDER BY id LIMIT 1", after))
}
func (db *DB) RestoreInferenceRecord(ctx context.Context, r domain.InferenceRecord) error {
	if !r.Job.Valid() || r.State != "queued" && r.State != "finished" {
		return errors.New("invalid recovery record")
	}
	if r.State == "queued" {
		return db.AdmitInference(ctx, r.Job)
	}
	if r.Output == nil || r.Claim.Job != r.Job.Packet.Job || !domain.ValidID(r.Claim.Attempt) || r.Claim.Executor == "" || r.Claim.Revision == "" || r.Claim.Digest != domain.InferenceDigest(r.Job) {
		return errors.New("invalid completed receipt")
	}
	body, err := json.Marshal(r.Job)
	if err != nil {
		return err
	}
	claim, err := json.Marshal(r.Claim)
	if err != nil {
		return err
	}
	output, err := json.Marshal(r.Output)
	if err != nil {
		return err
	}
	// A terminal receipt must never be visible as runnable during recovery.
	result, err := db.sql.ExecContext(ctx, `INSERT INTO inference_jobs(id,digest,body,state,claim,output,delivered)
 VALUES(?,?,?,'finished',?,?,CASE WHEN ?=(SELECT worker FROM worker_cluster LIMIT 1) THEN 0 ELSE 1 END)
 ON CONFLICT(id) DO UPDATE SET state='finished',claim=excluded.claim,output=excluded.output,
 delivered=CASE WHEN excluded.delivered=0 THEN inference_jobs.delivered ELSE 1 END
 WHERE inference_jobs.digest=excluded.digest AND
 (inference_jobs.state='queued' OR inference_jobs.state='owned' AND inference_jobs.claim=excluded.claim
 OR inference_jobs.state='finished' AND inference_jobs.claim=excluded.claim AND inference_jobs.output=excluded.output)`,
		r.Job.Packet.Job, r.Claim.Digest, body, claim, output, r.Claim.Executor)
	return inferenceChange(result, err)
}
