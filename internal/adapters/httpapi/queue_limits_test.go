// Exercise encoded request sizes independently of decoded workload quotas.
// Only hash submissions need room for a fully escaped four-KiB input.
package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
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
