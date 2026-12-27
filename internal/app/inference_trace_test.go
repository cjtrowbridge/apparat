// Compares transport events with the independent provider in routed chat tests.
// Checks failed writes and suppression of untrusted metadata.
package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/httptrace"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/logging"
)

func traceHandoff(t *testing.T, nodes []inferenceFixture) func(domain.InferenceClaim, bool) {
	t.Helper()
	for _, node := range nodes {
		n := node.p.runtime
		n.config.LogsDir = t.TempDir()
		n.logger = logging.New(filepath.Join(n.config.LogsDir, "apparat.jsonl"), 0, 0)
	}
	return func(claim domain.InferenceClaim, stop bool) {
		t.Helper()
		for _, node := range nodes {
			path := filepath.Join(node.p.runtime.config.LogsDir, "apparat.jsonl")
			data, err := os.ReadFile(path)
			if node.peer.ID != claim.Executor && os.IsNotExist(err) {
				continue
			}
			mustInference(t, err)
			counts := map[string]int{}
			for line := range bytes.Lines(data) {
				var event logging.Event
				mustInference(t, json.Unmarshal(line, &event))
				if event.Component != "inference" {
					continue
				}
				if node.peer.ID != claim.Executor || event.JobID != claim.Job || event.Correlation != claim.Attempt {
					t.Fatal("traffic attributed to another executor or attempt")
				}
				counts[event.Event]++
			}
			if node.peer.ID == claim.Executor && (counts["provider_request_written"] != 1 ||
				counts["provider_write_failed"] != 0 || counts["provider_response_started"] > 1 ||
				(!stop && counts["provider_response_started"] != 1)) {
				t.Fatal("unexpected provider traffic", counts)
			}
		}
	}
}

func TestProviderTrace(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "apparat.jsonl")
	n := &Runtime{logger: logging.New(path, 0, 0)}
	n.config.LogsDir = filepath.Dir(path)
	p := &inferencePool{runtime: n, self: "private executor"}
	job, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	attempt, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	c := domain.InferenceClaim{Executor: p.self, Job: job, Attempt: attempt, Digest: "private digest"}
	provider := &chatprovider.Completions{}
	for _, bad := range []domain.InferenceClaim{
		{Executor: p.self, Job: "private job", Attempt: attempt},
		{Executor: p.self, Job: job, Attempt: "private attempt"},
		{Executor: "remote", Job: job, Attempt: attempt},
	} {
		if p.providerTrace(ctx, bad, provider) != ctx {
			t.Fatal("traced invalid claim")
		}
	}
	if p.providerTrace(ctx, c, nil) != ctx {
		t.Fatal("traced non-native provider")
	}
	trace := httptrace.ContextClientTrace(p.providerTrace(ctx, c, provider))
	if trace == nil {
		t.Fatal("missing trace")
	}
	trace.WroteRequest(httptrace.WroteRequestInfo{Err: errors.New("private address")})
	data, err := os.ReadFile(path)
	mustInference(t, err)
	var event logging.Event
	mustInference(t, json.Unmarshal(data, &event))
	if bytes.Contains(data, []byte("private")) || event.Event != "provider_write_failed" ||
		event.JobID != job || event.Correlation != attempt || event.Component != "inference" {
		t.Fatal("unsafe or missing failed write")
	}
	n.logger = logging.New(filepath.Join(path, "unwritable"), 0, 0)
	unavailable := httptrace.ContextClientTrace(p.providerTrace(ctx, c, provider))
	unavailable.WroteRequest(httptrace.WroteRequestInfo{})
	unavailable.GotFirstResponseByte()
}

func traceLiveAgreement(t *testing.T, nodes []inferenceFixture, live string) func(string) {
	t.Helper()
	if live == "" {
		return nil
	}
	verify := traceHandoff(t, nodes)
	return func(job string) {
		t.Helper()
		record, err := nodes[0].p.db.InferenceRecord(t.Context(), job)
		mustInference(t, err)
		verify(record.Claim, false)
	}
}
