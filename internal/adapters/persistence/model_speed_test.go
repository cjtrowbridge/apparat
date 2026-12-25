// Verifies historical Ollama token rates for one executor and exact model identity.
// Includes cached input, unequal durations, missing telemetry and replicated jobs.
package persistence

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"testing"
)

func TestModelSpeed(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, t.TempDir()+"/worker.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	err = db.Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	model := domain.ModelRef{Provider: "ollama", Name: "a", Digest: "digest"}
	otherServedModel := domain.ModelRef{Provider: "ollama", Name: "a", Digest: "actual"}
	user := ""
	record := func(id, executor string, ref domain.ModelRef, metrics map[string]float64) {
		t.Helper()
		job := domain.InferenceJob{User: user, Packet: domain.ChatRequest{Job: id, Model: ref}}
		claim := domain.InferenceClaim{Job: id, Executor: executor, Digest: domain.InferenceDigest(job)}
		err := db.AdmitInference(ctx, job)
		if err == nil {
			err = db.SealInference(ctx, claim)
		}
		if err == nil {
			if id == "other-model" {
				err = db.StartInference(ctx, claim, otherServedModel)
			}
		}
		if err == nil {
			err = db.FinishInference(ctx, claim, domain.ChatOutput{Finish: "stop", Metrics: metrics})
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	m := map[string]float64{"prompt_eval_count": 221, "prompt_eval_cached_count": 20, "prompt_eval_duration": 1e9, "eval_count": 120, "eval_duration": 2e9}
	record("a", "worker", model, m)
	record("b", "worker", model, map[string]float64{"eval_count": 180, "eval_duration": 1e9, "prompt_eval_count": 103, "prompt_eval_duration": 3e9})
	record("replica", "other", model, m)
	other := model
	other.Digest = "other"
	record("other-model", "worker", other, m)
	record("missing", "worker", model, nil)
	record("a", "worker", model, m)
	usage, err := db.DeviceUsage(ctx, "worker")
	if err != nil || usage.Prompts != 4 || usage.Tokens != 420 {
		t.Fatal("executor usage after replay", usage, err)
	}
	v, err := db.ModelSpeed(ctx, "worker", model)
	if err != nil || v.Prefill == nil || *v.Prefill != 76 || v.Eval == nil || *v.Eval != 100 {
		t.Fatalf("wrong measured rates: %+v %v", v, err)
	}
	v, err = db.ModelSpeed(ctx, "worker", otherServedModel)
	if err != nil || v.Eval == nil || *v.Eval != 60 {
		t.Fatal("missing actual model measurements", v, err)
	}
	v, err = db.ModelSpeed(ctx, "worker", other)
	if err != nil || v.Eval != nil {
		t.Fatal("attributed measurements to unserved version", v, err)
	}
	for _, id := range []string{"latest1", "latest2", "latest3", "latest4", "latest5"} {
		record(id, "worker", model, m)
	}
	_, err = db.sql.ExecContext(ctx, "UPDATE inference_jobs SET completed_ms=9876543210000 WHERE id LIKE 'latest%'")
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		id, finish    string
		prefill, eval int
	}{
		{"boundary-input", "stop", 100, 101},
		{"boundary-output", "stop", 101, 100},
		{"cancel", "cancelled", 101, 101},
		{"aborted", "error", 101, 101},
		{"unknown", "indeterminate", 101, 101},
		{"short", "stop", 101, 1},
	} {
		record(sample.id, "worker", model, m)
		_, err = db.sql.ExecContext(ctx, `UPDATE inference_jobs SET completed_ms=9876543210001, output=json_set(output,'$.finish',?,'$.metrics.prompt_eval_count',?,'$.metrics.eval_count',?) WHERE id=?`, sample.finish, sample.prefill+20, sample.eval, sample.id)
		if err != nil {
			t.Fatal(err)
		}
	}
	other.Name = "second"
	record("older-model-sample", "worker", other, m)
	recent, err := db.RecentBenchmarks(ctx, "", "worker")
	if err != nil || len(recent) != 2 || recent[0].Tasks != 5 || recent[0].CompletedMS != 9876543210000 || recent[0].Prefill == nil || *recent[0].Prefill != 201 || *recent[0].Eval != 60 || recent[0].Model != "a" || recent[1].Model != "second" || recent[1].Tasks != 1 {
		t.Fatal("last five executor tasks", recent, err)
	}
	v, err = db.ModelSpeed(ctx, "unused", model)
	if err != nil || v.Prefill != nil || v.Eval != nil {
		t.Fatal("expected missing measurements", v, err)
	}

	before, err := db.DeviceUsage(ctx, "worker")
	if err != nil {
		t.Fatal(err)
	}
	user = "one"
	record("user-one", "worker", model, m)
	record("elsewhere", "other", model, m)
	user = "two"
	record("user-two", "worker", model, map[string]float64{"eval_count": 240, "eval_duration": 1e9, "prompt_eval_count": 601, "prompt_eval_duration": 1e9})
	for name, want := range map[string]float64{"one": 60, "two": 240} {
		rows, e := db.RecentBenchmarks(ctx, name, "worker")
		if e != nil || len(rows) != 1 || rows[0].Tasks != 1 || rows[0].Eval == nil || *rows[0].Eval != want {
			t.Fatal("personal speed samples crossed identity or executor", e)
		}
	}
	after, err := db.DeviceUsage(ctx, "worker")
	if err != nil || after.Prompts != before.Prompts+2 || after.Tokens != before.Tokens+360 {
		t.Fatal("executor totals omitted users or included another executor", err)
	}
}
