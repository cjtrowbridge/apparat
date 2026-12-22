// Stores admitted model-step packets and write-once execution and result receipts.
// An interrupted dispatch remains owned. Reopening the database never requeues it.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

const inferenceSchema = `
CREATE TABLE inference_roster(singleton INTEGER PRIMARY KEY CHECK(singleton=1),revision TEXT NOT NULL,body BLOB NOT NULL);
CREATE TABLE inference_jobs(id TEXT PRIMARY KEY,digest TEXT NOT NULL,body BLOB NOT NULL,state TEXT NOT NULL DEFAULT 'queued',claim BLOB,output BLOB,delivered INTEGER NOT NULL DEFAULT 0);
CREATE INDEX inference_pending ON inference_jobs(state,id);`

// Cancellations are durable even when no worker can serve the queued model.
const cancelledJob = `EXISTS(SELECT 1 FROM generation_cancel c WHERE c.job=inference_jobs.id AND c.owner=json_extract(inference_jobs.body,'$.Owner') AND c.user=json_extract(inference_jobs.body,'$.User'))`

const displayedJobState = `CASE WHEN state='queued' AND ` + cancelledJob + ` THEN 'cancelled' ELSE state END AS state`

// InferenceCounts scopes task totals to the admitted user viewing the status page.
func (db *DB) InferenceCounts(ctx context.Context, user string, s *domain.InferenceStatus) error {
	err := db.sql.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE state='queued' AND NOT `+cancelledJob+`),
	count(*) FILTER(WHERE state='owned'),count(*) FILTER(WHERE state='dispatching'),
	count(*) FILTER(WHERE state='finished') FROM inference_jobs WHERE json_extract(CAST(body AS TEXT),'$.User')=?`, user).Scan(&s.Queued, &s.Owned, &s.Dispatching, &s.Finished)
	if err != nil {
		return err
	}
	var oldest string
	err = db.sql.QueryRowContext(ctx, `SELECT count(*),coalesce(min(received_ms),0) FROM inference_intake WHERE user=? AND applied=0`, user).Scan(&s.Received, &s.OldestQueuedMS)
	if err != nil {
		return err
	}
	err = db.sql.QueryRowContext(ctx, `SELECT coalesce(min(id),'') FROM inference_jobs WHERE state='queued' AND NOT `+cancelledJob+` AND json_extract(body,'$.User')=?`, user).Scan(&oldest)
	if oldest != "" {
		at, e := domain.ChatTime(oldest)
		if e == nil && (s.OldestQueuedMS == 0 || at.UnixMilli() < s.OldestQueuedMS) {
			s.OldestQueuedMS = at.UnixMilli()
		}
	}
	if err != nil {
		return err
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,turn,pool,state FROM (
 SELECT id,json_extract(body,'$.Packet.Turn') AS turn,json_extract(body,'$.Pool') AS pool,`+displayedJobState+`
 FROM inference_jobs WHERE json_extract(body,'$.User')=?1
 UNION ALL SELECT turn,turn,'Chat Pool','received' FROM inference_intake WHERE user=?1 AND applied=0)
 ORDER BY id DESC LIMIT 32`, user)
	if err != nil {
		return err
	}
	defer func() {
		_ = rows.Close()
	}()
	for rows.Next() {
		var t domain.TaskObservation
		err = rows.Scan(&t.ID, &t.Turn, &t.Pool, &t.State)
		if err != nil {
			return err
		}
		s.Recent = append(s.Recent, t)
	}
	return rows.Err()
}

func (db *DB) InferenceRoster(ctx context.Context) (r domain.InferenceRoster, err error) {
	var b []byte
	err = db.sql.QueryRowContext(ctx, "SELECT body FROM inference_membership WHERE singleton=1").Scan(&b)
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	return
}
func (db *DB) InstallInferenceRoster(ctx context.Context, r domain.InferenceRoster) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = db.sql.ExecContext(ctx, "INSERT OR IGNORE INTO roster_history VALUES(?,?)", r.Revision(), b)
	if err != nil {
		return err
	}
	_, err = db.sql.ExecContext(ctx, "INSERT INTO inference_membership VALUES(1,?,?) ON CONFLICT(singleton) DO UPDATE SET body=excluded.body,revision=excluded.revision", r.Revision(), b)
	return err
}
func (db *DB) AdmitInference(ctx context.Context, j domain.InferenceJob) error {
	b, err := json.Marshal(j)
	if err != nil {
		return err
	}
	result, err := db.sql.ExecContext(ctx, "INSERT INTO inference_jobs(id,digest,body) VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET id=excluded.id WHERE digest=excluded.digest", j.Packet.Job, domain.InferenceDigest(j), b)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return errors.New("job or roster conflict")
	}
	return err
}

func scanInference(row interface{ Scan(...any) error }) (r domain.InferenceRecord, err error) {
	var body, claim, output []byte
	err = row.Scan(&body, &r.State, &claim, &output)
	if err == nil {
		err = json.Unmarshal(body, &r.Job)
	}
	if err == nil && len(claim) > 0 {
		err = json.Unmarshal(claim, &r.Claim)
	}
	if err == nil && len(output) > 0 {
		err = json.Unmarshal(output, &r.Output)
	}
	return
}

// VisibleInferenceRecord applies the same Stop projection as task lists.
// Keep claim recovery on the original persisted state.
func (db *DB) VisibleInferenceRecord(ctx context.Context, id string) (domain.InferenceRecord, error) {
	return scanInference(db.sql.QueryRowContext(ctx, "SELECT body,"+displayedJobState+",claim,output FROM inference_jobs WHERE id=?", id))
}

func (db *DB) InferenceRecord(ctx context.Context, id string) (domain.InferenceRecord, error) {
	return scanInference(db.sql.QueryRowContext(ctx, "SELECT body,state,claim,output FROM inference_jobs WHERE id=?", id))
}
func (db *DB) InferenceRecords(ctx context.Context, visit func(domain.InferenceRecord) error) error {
	rows, err := db.sql.QueryContext(ctx, "SELECT body,state,claim,output FROM inference_jobs")
	if err != nil {
		return err
	}
	defer func() {
		_ = rows.Close()
	}()
	for rows.Next() {
		r, err := scanInference(rows)
		if err != nil {
			return err
		}
		err = visit(r)
		if err != nil {
			return err
		}
	}
	return rows.Err()
}

// Seal is idempotent. A conflicting attempt cannot obtain a receipt after restart.
func (db *DB) SealInference(ctx context.Context, c domain.InferenceClaim) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	result, err := db.sql.ExecContext(ctx, "UPDATE inference_jobs SET claim=?,state=CASE WHEN state='queued' THEN 'owned' ELSE state END WHERE id=? AND digest=? AND (state='queued' OR claim=?)", b, c.Job, c.Digest, b)
	return inferenceChange(result, err)
}

// RecoverInterrupted records an explicit unknown outcome for a locally interrupted dispatch.
func (db *DB) RecoverInterrupted(ctx context.Context, self string) error {
	receipt, err := json.Marshal(domain.ChatOutput{Finish: "indeterminate", Interruption: domain.ModelRestart})
	if err != nil {
		return err
	}
	_, err = db.sql.ExecContext(ctx, `UPDATE inference_jobs SET state='finished',output=? WHERE state='dispatching' AND json_extract(claim,'$.Executor')=?`, receipt, self)
	return err
}
func (db *DB) StartInference(ctx context.Context, c domain.InferenceClaim, model domain.ModelRef) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	local, err := json.Marshal(model)
	if err != nil {
		return err
	}
	result, err := db.sql.ExecContext(ctx, "UPDATE inference_jobs SET served_model=?,state='dispatching' WHERE id=? AND state='owned' AND claim=? AND NOT EXISTS(SELECT 1 FROM local_runtime WHERE key='worker_update_installing' AND value='1')", local, c.Job, b)
	return inferenceChange(result, err)
}
func (db *DB) FinishInference(ctx context.Context, c domain.InferenceClaim, out domain.ChatOutput) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return err
	}
	result, err := db.sql.ExecContext(ctx, "UPDATE inference_jobs SET state='finished',output=? WHERE id=? AND claim=? AND state IN ('owned','dispatching','finished') AND (output IS NULL OR output=?)", raw, c.Job, b, raw)
	return inferenceChange(result, err)
}
func inferenceChange(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		return errors.New("inactive or conflicting inference attempt")
	}
	return err
}

// InferenceAccess checks present user and pool policy before accepting or executing work.
func (db *DB) InferenceAccess(ctx context.Context, cluster, user, pool, worker string, owned bool, decisions ...bool) (bool, error) {
	service := "text-generation"
	if len(decisions) > 0 && decisions[0] {
		service = "decision-generation"
	}
	var yes bool
	err := db.sql.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM cluster_users u WHERE u.cluster=? AND u.user_id=? AND u.admission='approved'
 AND (u.admin=1 OR EXISTS(SELECT 1 FROM effective_pool_grants g WHERE g.cluster=u.cluster AND g.pool=? AND g.service=? AND g.principal IN (u.user_id,'public')))

 AND (?='' OR ? OR NOT EXISTS(SELECT 1 FROM device_participation WHERE cluster=u.cluster AND target=? AND paused=1))
 AND (?='' OR ? OR NOT EXISTS(SELECT 1 FROM inference_pool_settings s WHERE s.cluster=u.cluster AND s.worker=? AND s.pool=? AND s.enabled=0))
 AND (?='' OR NOT EXISTS(SELECT 1 FROM local_runtime WHERE (key='worker_update_installing' OR (key='worker_update_drain_requested' AND ?=0)) AND value='1')))`, cluster, user, pool, service, worker, owned, worker, worker, owned, worker, pool, worker, owned).Scan(&yes)
	return yes, err
}

// Resume after the last observed ordering key. Offset pagination shifts when
// other workers claim, cancel or admit jobs between two bounded reads.
func (db *DB) RunnableInference(ctx context.Context, self string, ready bool, after *domain.InferenceRecord, limit int) ([]domain.InferenceRecord, error) {
	if !ready {
		return nil, nil
	}
	state, pool, id := -1, 0, ""
	order := domain.DefaultPools()
	if after != nil {
		state = 1
		if after.State == "owned" {
			state = 0
		}
		pool = len(order) - 1
		for i, p := range order {
			if p.Name == after.Job.Pool {
				pool = i
				break
			}
		}
		id = after.Job.Packet.Job
	}
	rows, err := db.sql.QueryContext(ctx, `WITH candidates AS (
 SELECT body,state,claim,output,id,CASE state WHEN 'owned' THEN 0 ELSE 1 END AS ownership,
 CASE json_extract(body,'$.Pool') WHEN ? THEN 0 WHEN ? THEN 1 WHEN ? THEN 2 ELSE 3 END AS priority
 FROM inference_jobs WHERE (state='queued' AND NOT `+cancelledJob+`) OR
 (state='owned' AND json_extract(claim,'$.Executor')=?))
 SELECT body,state,claim,output FROM candidates WHERE (ownership,priority,id)>(?,?,?)
 ORDER BY ownership,priority,id LIMIT ?`, order[0].Name, order[1].Name, order[2].Name, self, state, pool, id, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var out []domain.InferenceRecord
	for rows.Next() {
		r, e := scanInference(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Tasks returns a bounded user-scoped metadata page for the pool browser.
func (db *DB) InferenceTasks(ctx context.Context, user, pool, cursor string) ([]domain.PoolTaskRow, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id,state FROM (
 SELECT id,`+displayedJobState+` FROM inference_jobs WHERE json_extract(body,'$.User')=?1 AND json_extract(body,'$.Pool')=?2
 UNION ALL
 SELECT turn,'queued' FROM inference_intake r WHERE user=?1 AND ?2='Chat Pool' AND (applied=0 OR EXISTS(SELECT 1 FROM chat_work w WHERE w.user=r.user AND w.session=r.session AND w.turn=r.turn))
 AND NOT EXISTS(SELECT 1 FROM inference_jobs j WHERE json_extract(j.body,'$.User')=r.user AND json_extract(j.body,'$.Packet.Turn')=r.turn))
 WHERE (?3='' OR id<?3) ORDER BY id DESC LIMIT 64`, user, pool, cursor)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var out []domain.PoolTaskRow
	for rows.Next() {
		var t domain.PoolTaskRow
		err = rows.Scan(&t.ID, &t.State)
		if err != nil {
			return nil, err
		}
		at, _ := domain.ChatTime(t.ID)
		t.Changed = at.UnixMilli()
		out = append(out, t)
	}
	return out, rows.Err()
}

// ModelSpeed aggregates native token counts and nanoseconds on the actual executor.
// Finished replicas of another worker's jobs never contribute to this worker's rate.
func (db *DB) ModelSpeed(ctx context.Context, executor string, model domain.ModelRef) (v domain.ModelSpeed, err error) {
	err = db.sql.QueryRowContext(ctx, `WITH executions AS (
      SELECT output,coalesce(served_model,json_extract(body,'$.Packet.model')) AS model
      FROM inference_jobs WHERE state='finished' AND json_extract(claim,'$.Executor')=?
    ), samples AS (
      SELECT output,json_extract(output,'$.metrics.prompt_eval_count') - coalesce(json_extract(output,'$.metrics.prompt_eval_cached_count'),0) AS p,
             json_extract(output,'$.metrics.prompt_eval_duration') AS pt,
             json_extract(output,'$.metrics.eval_count') AS e, json_extract(output,'$.metrics.eval_duration') AS et
      FROM executions WHERE json_extract(model,'$.provider')=? AND json_extract(model,'$.name')=?
        AND coalesce(json_extract(model,'$.digest'),'')=?
        AND coalesce(json_extract(model,'$.worker'),'')=?)
      SELECT 1e9*total(p)/total(pt),1e9*total(e)/total(et)
      FROM samples WHERE `+benchmarkEligible, executor, model.Provider, model.Name, model.Digest, model.Worker).Scan(&v.Prefill, &v.Eval)
	return
}

// Maintain one counter per executor from immutable completion receipts, including existing history.
const usageSchema = `
ALTER TABLE claimed_workers ADD COLUMN usage BLOB;
ALTER TABLE claimed_workers ADD COLUMN roster_hardware BLOB;
CREATE TABLE inference_usage(executor TEXT PRIMARY KEY, prompts INTEGER NOT NULL, tokens INTEGER NOT NULL);
` + populateUsage

const populateUsage = `INSERT INTO inference_usage SELECT json_extract(claim,'$.Executor'),count(*),sum(max(0,coalesce(CAST(json_extract(output,'$.metrics.eval_count') AS INTEGER),0)))
 FROM inference_jobs WHERE state='finished' AND json_extract(output,'$.finish') NOT IN ('error','indeterminate')
 AND json_extract(claim,'$.Executor') IS NOT NULL GROUP BY json_extract(claim,'$.Executor');
CREATE TRIGGER completed_inference_usage AFTER UPDATE OF state ON inference_jobs
 WHEN OLD.state!='finished' AND NEW.state='finished' AND json_extract(NEW.output,'$.finish') NOT IN ('error','indeterminate')
 BEGIN INSERT INTO inference_usage VALUES(json_extract(NEW.claim,'$.Executor'),1,max(0,coalesce(CAST(json_extract(NEW.output,'$.metrics.eval_count') AS INTEGER),0)))
 ON CONFLICT(executor) DO UPDATE SET prompts=prompts+1,tokens=tokens+excluded.tokens; END;`

func (db *DB) DeviceUsage(ctx context.Context, executor string) (*domain.DeviceUsage, error) {
	var v domain.DeviceUsage
	err := db.sql.QueryRowContext(ctx, "SELECT prompts,tokens FROM inference_usage WHERE executor=?", executor).Scan(&v.Prompts, &v.Tokens)
	if errors.Is(err, sql.ErrNoRows) {
		return &v, nil
	}
	return &v, err
}

// PendingInferenceResults pages the executor's durable delivery backlog independently of its model slot.
func (db *DB) PendingInferenceResults(ctx context.Context, self, after string) ([]domain.InferenceRecord, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT body,state,claim,output FROM inference_jobs WHERE state='finished' AND delivered=0 AND (active_delivered=0 OR EXISTS(SELECT 1 FROM deferred_results d JOIN device_participation p ON p.target=d.worker AND p.paused=0 WHERE d.job=inference_jobs.id)) AND json_extract(claim,'$.Executor')=? AND id>? ORDER BY id LIMIT 16`, self, after)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var page []domain.InferenceRecord
	for rows.Next() {
		r, e := scanInference(rows)
		if e != nil {
			return nil, e
		}
		page = append(page, r)
	}
	return page, rows.Err()
}

func (db *DB) CancelGeneration(ctx context.Context, owner, user, job string) error {
	_, err := db.sql.ExecContext(ctx, "INSERT OR IGNORE INTO generation_cancel(owner,user,job) VALUES(?,?,?)", owner, user, job)
	return err
}

func (db *DB) GenerationCancelled(ctx context.Context, j domain.InferenceJob) (bool, error) {
	var cancelled bool
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM generation_cancel WHERE owner=? AND user=? AND job=?)", j.Owner, j.User, j.Packet.Job).Scan(&cancelled)
	return cancelled, err
}
