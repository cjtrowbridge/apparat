// Reports the last five qualifying executions per model for an authenticated user's worker.
// Legacy rows retain their measurements but have no recorded completion timestamp.
package persistence

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

const completionTimeSchema = `
ALTER TABLE inference_jobs ADD COLUMN completed_ms INTEGER NOT NULL DEFAULT 0;
CREATE TRIGGER stamp_inference_completion AFTER UPDATE OF state ON inference_jobs
WHEN OLD.state!='finished' AND NEW.state='finished'
BEGIN UPDATE inference_jobs SET completed_ms=CAST(unixepoch('subsec')*1000 AS INTEGER) WHERE id=NEW.id; END;
CREATE INDEX worker_recent_completions ON inference_jobs(json_extract(body,'$.User'),json_extract(claim,'$.Executor'),completed_ms DESC,id DESC)
WHERE state='finished';`

const benchmarkEligible = `json_extract(output,'$.finish') IN ('stop','tool_calls','length') AND p>100 AND e>100 AND pt>0 AND et>0`

func (db *DB) RecentBenchmarks(ctx context.Context, user, executor string) ([]domain.WorkerBenchmark, error) {
	rows, err := db.sql.QueryContext(ctx, `WITH samples AS (
      SELECT coalesce(json_extract(served_model,'$.name'),json_extract(body,'$.Packet.model.name'),'Unreported model') AS model,id,completed_ms,
      json_extract(output,'$.metrics.prompt_eval_count')-coalesce(json_extract(output,'$.metrics.prompt_eval_cached_count'),0) AS p,
      json_extract(output,'$.metrics.prompt_eval_duration') AS pt,json_extract(output,'$.metrics.eval_count') AS e,
      json_extract(output,'$.metrics.eval_duration') AS et FROM inference_jobs
      WHERE state='finished' AND json_extract(body,'$.User')=? AND json_extract(claim,'$.Executor')=?
      AND `+benchmarkEligible+`
      ), ranked AS (SELECT *,row_number() OVER (PARTITION BY model ORDER BY completed_ms DESC,id DESC) AS rank FROM samples)
      SELECT model,count(*),max(completed_ms),1e9*total(p)/total(pt),
      1e9*total(e)/total(et) FROM ranked WHERE rank<=5 GROUP BY model ORDER BY model`, user, executor)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var result []domain.WorkerBenchmark
	for rows.Next() {
		var b domain.WorkerBenchmark
		err = rows.Scan(&b.Model, &b.Tasks, &b.CompletedMS, &b.Prefill, &b.Eval)
		if err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}
