// Exercise encoded request sizes independently of decoded workload quotas.
// Only hash submissions need room for a fully escaped four-KiB input.
package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestHashSubmissionEnvelope(t *testing.T) {
	for _, test := range []struct {
		path   string
		target any
		limit  int
	}{
		{"/v1/tasks/submit", &TaskRequest{}, 32768},
		{"/v1/jobs", &persistence.DeviceJob{}, 32768},
		{queuePath("Chat Pool") + "/jobs", &persistence.DeviceJob{}, 32768},
		{"/v1/tasks/changes", &TaskRequest{}, 16384},
		{"/v1/tasks/result", &TaskRequest{}, 16384},
		{"/v1/tasks/cancel", &TaskRequest{}, 16384},
		{"/v1/sync", &persistence.SyncCursor{}, 16384},
		{queuePath("Chat Pool") + "/claims", &JobPoll{}, 16384},
		{"/v1/tasks/submit", &persistence.SyncCursor{}, 16384},
		{"/v1/jobs", &TaskRequest{}, 16384},
	} {
		decode := func(body string) bool {
			r := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			return boundedJSON(httptest.NewRecorder(), r, test.target)
		}
		full := "{}" + strings.Repeat(" ", test.limit-2)
		if !decode(full) || decode(full+" ") || decode("{}{}") || decode(`{"unknown":true}`) {
			t.Errorf("unexpected decoder boundary for %s (%T)", test.path, test.target)
		}
	}
}

func checkSyncCursorErrors(t *testing.T, worker *identity.Session, db *persistence.DB, a persistence.Access, current persistence.SyncCursor) {
	t.Helper()
	auth := newWorkerAuth(db, t.TempDir())
	for _, test := range []struct {
		pool   string
		after  int64
		code   int
		reason string
	}{
		{"interactive", -1, 400, "invalid_sync_request"},
		{"interactive", 4, 409, "queue_cursor_ahead"},
		{"unavailable", 4, 403, "access_denied"},
	} {
		input := persistence.SyncCursor{Revision: current.Revision, Queues: map[string]int64{test.pool: test.after}}
		data, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "/v1/sync", bytes.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		auth.reconcile(w, r, a, worker)
		if w.Code != test.code || strings.TrimSpace(w.Body.String()) != `{"error":"`+test.reason+`"}` {
			t.Fatal("unexpected sync error", test.reason, w.Code)
		}
	}
}
