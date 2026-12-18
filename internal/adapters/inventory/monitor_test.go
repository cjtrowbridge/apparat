// Tests installed and loaded inventory, failed reconfiguration and expiry.
// Only metadata URLs are permitted by the loopback fixture.
package inventory

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestOllamaInventory(t *testing.T) {
	var shows atomic.Int32
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprint(w, `{"version":"0.14.1"}`)
		case "/api/tags":
			_, _ = fmt.Fprint(w, `{"models":[{"name":"test-model","size":100,"digest":"123"},{"name":"embed","size":45,"digest":"456"}]}`)
		case "/api/ps":
			_, _ = fmt.Fprint(w, `{"models":[{"name":"test-model","context_length":32768}]}`)
		case "/api/show":
			shows.Add(1)
			if r.Method != "POST" {
				t.Error("unexpected method")
			}
			var b [128]byte
			n, _ := r.Body.Read(b[:])
			if strings.Contains(string(b[:n]), "embed") {
				_, _ = fmt.Fprint(w, `{"capabilities":["embedding"],"parameters":"num_ctx 1.048576e+06","serving_context_length":1048576}`)
			} else {
				_, _ = fmt.Fprint(w, `{"capabilities":["completion","thinking"],"serving_context_length":65536,"model_info":{"general.architecture":"fixture","fixture.context_length":65536},"thinking":{"values":[false,"low","high"],"default":"low"}}`)
			}
		default:
			t.Error("unexpected request", r.URL.Path)
		}
	}))
	defer fixture.Close()
	port, err := strconv.Atoi(strings.Split(fixture.URL, ":")[2])
	if err != nil {
		t.Fatal(err)
	}
	saved := 0
	m := New(0, func(_ context.Context, value int) error {
		saved = value
		return nil
	}, func(context.Context, func() float64) (float64, error) {
		return 10, nil
	})
	// First discovery at the fallback port must persist it even without a port change.
	m.port = port
	v, err := m.Refresh(t.Context(), 0)
	if err != nil || saved != port || !v.HasText(time.Now()) || v.HasText(time.Now().Add(3*time.Minute)) || len(v.Models) != 2 || v.Models[0].Text || !v.Models[1].Loaded || v.Models[1].ContextTokens != 32768 || v.Models[0].ContextTokens != 1048576 || shows.Load() != 2 {
		t.Fatal(v, err)
	}
	// Exercise the same JSON boundary used by authenticated inventory readers.
	wire, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var received domain.WorkerInventory
	err = json.Unmarshal(wire, &received)
	if err != nil {
		t.Fatal(err)
	}
	legacy := v
	legacy.Models = []domain.InventoryModel{{Name: "test-model", Digest: "123", Text: true}}
	catalog := domain.ChatModelCatalog(legacy, domain.PoolDevice{ID: "older", Host: "B"}, []domain.ClusterDevice{{Fingerprint: "current", Host: "A", Inventory: &received}}, time.Now())
	if len(catalog) != 1 || len(catalog[0].Offerings) != 2 {
		t.Fatal("missing node offerings", catalog)
	}
	node := catalog[0].Offerings[0]
	levels, err := json.Marshal(node.Thinking)
	if err != nil || string(levels) != `{"Values":[false,"low","high"],"Default":"low"}` || node.MaxContextTokens != 65536 || node.ContextTokens != 32768 || !node.Fresh || node.Worker != "current" || catalog[0].Offerings[1].Thinking != nil {
		t.Fatal("capabilities changed on their way to the chooser", node, string(levels))
	}

	v, err = m.Refresh(t.Context(), 0)
	if err != nil || shows.Load() != 2 || v.Resources.CPUs < 1 {
		t.Fatal(v, err)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, fixture.URL+r.URL.Path, http.StatusFound)
	}))
	defer bad.Close()
	badPort, _ := strconv.Atoi(strings.Split(bad.URL, ":")[2])
	v, err = m.Refresh(t.Context(), badPort)
	if err == nil || !strings.Contains(err.Error(), "HTTP 302") || v.Port != port || saved != port || !v.HasText(time.Now()) {
		t.Fatal("lost existing configuration", v, err)
	}
	fixture.Close()
	v, err = m.Refresh(t.Context(), 0)
	if err == nil || !v.Configured || v.HasText(time.Now()) || len(v.Models) != 0 || v.Problem == "" {
		t.Fatal("stale inventory after outage", v, err)
	}
}

func TestCPUThroughputSample(t *testing.T) {
	first := cpuFP32()
	if first <= 0 || math.IsNaN(first) || math.IsInf(first, 0) || cpuFP32() != first {
		t.Fatal("invalid cached CPU throughput", first)
	}
}

func TestVersionedThinkingDiscovery(t *testing.T) {
	info := ollamaModelInfo{Capabilities: []string{"thinking"}, Modelfile: "RENDERER qwen3.8"}
	options := info.thinkingOptions("0.34.2")
	wire, err := json.Marshal(options)
	if err != nil || string(wire) != `{"Values":[false,"low","medium","high"],"Default":"high"}` || info.thinkingOptions("0.34.1") != nil {
		t.Fatal("unexpected renderer compatibility", string(wire))
	}
	info.Modelfile = `SYSTEM """
RENDERER qwen3.8
"""`
	if info.thinkingOptions("0.34.2") != nil {
		t.Fatal("matched model content as a renderer directive")
	}
	info.Thinking = json.RawMessage(`{"values":[true,false],"default":false}`)
	options = info.thinkingOptions("0.34.2")
	wire, err = json.Marshal(options)
	if err != nil || string(wire) != `{"Values":[true,false],"Default":false}` {
		t.Fatal("lost boolean type or provider ordering", string(wire))
	}
}
