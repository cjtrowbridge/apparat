// Exercises the worker-only download request with a disposable loopback registry adapter.
// The fixture verifies administrator scope, model identity and the status returned by Ollama.
package app

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestTitleModelDownload(t *testing.T) {
	model := domain.ModelRef{Provider: "ollama", Name: domain.DefaultTitleModel}
	p := inferencePool{titleDownloads: make(chan string, 1)}
	if p.ensureTitleModel(false, model) == nil || len(p.titleDownloads) != 0 {
		t.Fatal("download accepted without administrator access")
	}
	if p.ensureTitleModel(true, model) != nil || <-p.titleDownloads != model.Name {
		t.Fatal("selected model not queued")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model  string
			Stream bool
		}
		if r.Method != "POST" || r.URL.Path != "/api/pull" || json.NewDecoder(r.Body).Decode(&body) != nil || body.Model != model.Name || body.Stream {
			t.Error("unexpected model download request")
		}
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	defer srv.Close()
	err := pullTitleModel(t.Context(), srv.Listener.Addr().(*net.TCPAddr).Port, model.Name)
	if err != nil {
		t.Fatal(err)
	}
}
