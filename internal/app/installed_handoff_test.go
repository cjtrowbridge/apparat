// Exercise the real streaming provider while the private relay fixture changes paths.
// Only opt-in qualification uses a preinstalled loopback model and synthetic messages.
package app

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestInstalledHandoff(t *testing.T) {
	if os.Getenv("APPARAT_HANDOFF_MODEL") == "" && os.Getenv("APPARAT_HANDOFF_PORT") == "" {
		t.Skip("requires an approved installed Ollama model and loopback port")
	}
	for _, pool := range []string{"Chat Pool", "Project Pool"} {
		t.Run(pool, func(t *testing.T) {
			exerciseChatHandoff(t, pool, false, true)
		})
		t.Run(pool+" Stop", func(t *testing.T) {
			exerciseChatHandoff(t, pool, true, true)
		})
	}
}

func handoffProvider(t *testing.T, installed bool) (*priorityProvider, domain.ModelRef, time.Duration, func(*testing.T, bool) string) {
	t.Helper()
	ref := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	if !installed {
		return newPriorityProvider(t, ref.Name, ref.Digest), ref, 10 * time.Second, nil
	}
	port, err := strconv.ParseUint(os.Getenv("APPARAT_HANDOFF_PORT"), 10, 16)
	mustInference(t, err)
	if port == 0 {
		t.Fatal("missing provider port")
	}
	base := "http://127.0.0.1:" + strconv.Itoa(int(port))
	transport := &http.Transport{}
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	tags, err := client.Get(base + "/api/tags")
	mustInference(t, err)
	defer func() {
		closeErr := tags.Body.Close()
		if closeErr != nil {
			t.Error("could not close provider response")
		}
	}()
	var inventory struct {
		Models []struct{ Name, Digest string }
	}
	mustInference(t, json.NewDecoder(io.LimitReader(tags.Body, 4<<20)).Decode(&inventory))
	ref.Name = os.Getenv("APPARAT_HANDOFF_MODEL")
	ref.Digest = ""
	for _, m := range inventory.Models {
		if m.Name == ref.Name {
			ref.Digest = m.Digest
		}
	}
	if !ref.Valid() || ref.Digest == "" {
		t.Fatal("requested model unavailable")
	}
	gate := make(chan struct{})
	outcome := make(chan string, 1)
	p := &priorityProvider{entered: make(chan struct{}), release: sync.OnceFunc(func() {
		close(gate)
	})}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprint(w, `{"version":"fixture"}`)
		case "/api/ps":
			_, _ = fmt.Fprint(w, `{"models":[]}`)
		case "/api/tags":
			_, _ = fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q}]}`, ref.Name, ref.Digest)
		case "/api/show":
			_, _ = fmt.Fprint(w, `{"capabilities":["completion"],"serving_context_length":8192}`)
		case "/api/chat":
			if p.calls.Add(1) != 1 {
				t.Error("more than one provider request")
				w.WriteHeader(http.StatusConflict)
				return
			}
			outcome <- forwardHandoff(t, client, base, ref, p, gate, w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	p.port = server.Listener.Addr().(*net.TCPAddr).Port
	t.Cleanup(server.Close)
	t.Cleanup(p.release)
	return p, ref, 90 * time.Second, func(t *testing.T, stop bool) string {
		t.Helper()
		select {
		case text := <-outcome:
			if stop != (strings.TrimSpace(text) == "") {
				t.Fatal("unexpected completion or cancellation")
			}
			if stop {
				t.Log("native request cancelled while stream held")
			} else {
				t.Log("native stream completed, literal OK", text == "OK")
			}
			return text
		case <-time.After(5 * time.Second):
			t.Fatal("provider connection still open")
			return ""
		}
	}
}

func forwardHandoff(t *testing.T, client *http.Client, base string, ref domain.ModelRef, p *priorityProvider, gate <-chan struct{}, w http.ResponseWriter, r *http.Request) string {
	var body struct {
		Model    string          `json:"model"`
		Messages json.RawMessage `json:"messages"`
		Stream   bool            `json:"stream"`
		Options  map[string]int  `json:"options"`
		Think    bool            `json:"think"`
	}
	err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
	if err != nil || body.Model != ref.Name || !body.Stream || body.Options["num_predict"] <= 0 {
		t.Error("invalid handoff request")
		w.WriteHeader(http.StatusBadRequest)
		return ""
	}
	body.Options = map[string]int{"num_predict": min(128, body.Options["num_predict"]), "num_ctx": 8192}
	body.Think = false
	data, err := json.Marshal(body)
	if err != nil {
		t.Error("cannot prepare provider request")
		return ""
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, base+"/api/chat", bytes.NewReader(data))
	if err != nil {
		t.Error("invalid provider request")
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		t.Error("provider request failed")
		return ""
	}
	defer func() {
		closeErr := response.Body.Close()
		if closeErr != nil {
			t.Error("could not close provider response")
		}
	}()
	scan := bufio.NewScanner(io.LimitReader(response.Body, 4<<20))
	scan.Buffer(make([]byte, 8192), 4<<20)
	var text strings.Builder
	started := false
	for scan.Scan() {
		var frame struct {
			Done    bool
			Reason  string `json:"done_reason"`
			Message struct{ Role, Content string }
		}
		if response.StatusCode != 200 || json.Unmarshal(scan.Bytes(), &frame) != nil || frame.Message.Role != "assistant" {
			t.Error("invalid native response")
			return ""
		}
		if !started {
			if frame.Done {
				t.Error("expected an unfinished native reply")
				return ""
			}
			started = true
			close(p.entered)
			select {
			case <-r.Context().Done():
				return ""
			case <-gate:
			}
		}
		text.WriteString(frame.Message.Content)
		_, err = w.Write(append(scan.Bytes(), '\n'))
		if err != nil {
			t.Error("stream copy failed")
			return ""
		}
		if frame.Done {
			if frame.Reason != "stop" {
				t.Error("incomplete model output")
			}
			return text.String()
		}
	}
	t.Error("stream terminated before completion")
	return ""
}
