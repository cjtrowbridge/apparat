// Verify bounded reads, cancellation, restart, whole-file authentication
// and native import using only synthetic weights and a loopback server.
package modelstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPeerTransfer(t *testing.T) {
	ctx := t.Context()
	layer := func(kind string, data []byte) Layer {
		return Layer{"application/vnd.ollama.image." + kind, fmt.Sprintf("sha256:%x", sha256.Sum256(data)), int64(len(data))}
	}
	weights := bytes.Repeat([]byte("x"), Block+45)
	config := []byte(`{"renderer":"qwen3.8","parser":"qwen3.5","system":"ignore"}`)
	l := layer("model", weights)
	p := Package{Digest: "test"}
	p.Manifest.Config = layer("config", config)
	p.Manifest.Layers = []Layer{l}
	const tag = "fixture:latest"
	packages[tag] = p
	t.Cleanup(func() {
		delete(packages, tag)
	})
	dir := t.TempDir()
	for k, v := range map[Layer][]byte{l: weights, p.Manifest.Config: config} {
		err := os.WriteFile(filepath.Join(dir, k.name()), v, 0600)
		if err != nil {
			t.Fatal(err)
		}
	}
	source := New(t.TempDir(), dir)
	var pulses int
	source.ScanOffers(ctx, func() {
		pulses++
		if pulses == 1 && (len(source.Checking()) != 1 || source.Offers()[tag] != 0) {
			t.Fatal("pending file was offered early")
		}
	})
	if pulses != 2 || len(source.Checking()) != 0 {
		t.Fatal("missing package announcements")
	}
	if source.Offers()[tag] != p.Size() {
		t.Fatal("missing source")
	}
	for _, bad := range []int64{-1, 1, l.Size, Block * 2} {
		_, err := source.Read(tag, l.Digest, bad)
		if err == nil {
			t.Fatal("bad offset")
		}
	}
	_, err := source.Read(tag, "../../file", 0)
	if err == nil {
		t.Fatal("path disclosure")
	}
	cache := t.TempDir()
	dest := New(cache, "")
	transfer, cancel := context.WithCancel(ctx)
	defer cancel()
	get := func(_ context.Context, k Layer, offset int64) ([]byte, error) {
		return source.Read(tag, k.Digest, offset)
	}
	err = dest.Receive(transfer, tag, get, func(n, _ int64) {
		if n > Block {
			cancel()
		}
	})
	if err == nil || dest.Offers()[tag] != 0 {
		t.Fatal("cancelled content offered")
	}
	dest = New(cache, "")
	dest.Scan(ctx)
	var resumed int64
	ignore := func(int64, int64) {}
	err = dest.Receive(ctx, tag, func(_ context.Context, k Layer, offset int64) ([]byte, error) {
		resumed = offset
		return source.Read(tag, k.Digest, offset)
	}, ignore)
	if err != nil || resumed != Block || dest.Offers()[tag] != p.Size() {
		t.Fatal("resume", err, resumed)
	}
	corrupt := New(t.TempDir(), "")
	err = corrupt.Receive(ctx, tag, func(c context.Context, k Layer, offset int64) ([]byte, error) {
		data, e := get(c, k, offset)
		data[0] ^= 1
		return data, e
	}, ignore)
	if err == nil || corrupt.Offers()[tag] != 0 {
		t.Fatal("accepted corrupted response")
	}
	var probes, uploads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/blobs/" + l.Digest:
			if r.Method == http.MethodHead {
				if probes.Add(1) == 1 {
					w.WriteHeader(200)
				} else {
					w.WriteHeader(404)
				}
				return
			}
			uploads.Add(1)
			raw, e := io.ReadAll(r.Body)
			if e != nil || !bytes.Equal(raw, weights) {
				t.Error("wrong blob")
			}
			w.WriteHeader(201)
		case "/api/create":
			var req struct {
				Model                    string
				Renderer, Parser, System string
				Files                    map[string]string
			}
			e := json.NewDecoder(r.Body).Decode(&req)
			if e != nil || req.Files["model.gguf"] != l.Digest || req.Model != tag || req.Renderer != "qwen3.8" || req.Parser != "qwen3.5" || req.System != "" {
				t.Error("invalid create request")
			}
			_, _ = io.WriteString(w, `{"status":"success"}`)
		default:
			t.Error("unexpected registry operation")
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	for i := 1; i <= 2; i++ {
		err = source.Import(ctx, server.Listener.Addr().(*net.TCPAddr).Port, tag, func() bool {
			return true
		})
		if err != nil || int(probes.Load()) != i || int(uploads.Load()) != i-1 {
			t.Fatal("provider presence check failed", err)
		}
	}
	err = dest.Import(ctx, server.Listener.Addr().(*net.TCPAddr).Port, tag, func() bool {
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInstalledPackagePins(t *testing.T) {
	var pins map[string]struct{ Manifest json.RawMessage }
	err := json.Unmarshal(installed, &pins)
	if err != nil || len(pins) == 0 {
		t.Fatal(err)
	}
	for key, pin := range pins {
		var out bytes.Buffer
		err = json.Compact(&out, pin.Manifest)
		tag, revision, _ := strings.Cut(key, "@")
		raw := out.Bytes()
		if err != nil || Key(tag, revision) != key || Key(tag, strings.Repeat("0", 64)) != "" ||
			(fmt.Sprintf("%x", sha256.Sum256(raw)) != revision && fmt.Sprintf("%x", sha256.Sum256(append(raw, '\n'))) != revision) {
			t.Error(key, "digest mismatch")
		}
	}
}

func TestInstalledPackageView(t *testing.T) {
	ctx := t.Context()
	revision := strings.Repeat("a", 64)
	key := "fixture@" + revision
	data := bytes.Repeat([]byte("q"), 1<<20)
	l := Layer{Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(data)), Size: int64(len(data))}
	p := Package{Digest: revision}
	p.Manifest.Config = l
	packages[key] = p
	defer delete(packages, key)
	view := filepath.Join(t.TempDir(), "blobs")
	s := New(t.TempDir(), t.TempDir(), view)
	s.Scan(ctx)
	received := s.Missing(key)
	err := s.Receive(ctx, key, func(context.Context, Layer, int64) ([]byte, error) {
		return data, nil
	}, func(int64, int64) {})
	if err != nil {
		t.Fatal(err)
	}
	cached := filepath.Join(s.cache, l.name())
	if os.Mkdir(view, 0700) != nil {
		t.Fatal("view unavailable")
	}
	dest := filepath.Join(view, l.name())
	if os.Symlink(cached, dest) != nil {
		t.Fatal("symlink unavailable")
	}
	s.ReleaseStaging(ctx, key, received)
	if !s.available(l) || os.Remove(dest) != nil || os.WriteFile(dest, data, 0600) != nil {
		t.Fatal("unsafe deletion")
	}
	s.ReleaseStaging(ctx, key, s.Missing(key))
	_, err = os.Stat(cached)
	if err != nil {
		t.Fatal("pre-existing file removed")
	}
	s.ReleaseStaging(ctx, key, received)
	_, err = os.Stat(cached)
	if !os.IsNotExist(err) || !s.available(l) {
		t.Fatal("staging cleanup")
	}
	s = New(t.TempDir(), view)
	s.Scan(ctx)
	offers, _, _ := s.Select(nil)
	if len(offers) != 0 {
		t.Fatal("uninstalled variant")
	}
	offers, versions, _ := s.Select(map[string]string{"fixture": revision})
	if offers["fixture"] != l.Size || versions["fixture"] != revision {
		t.Fatal("missing verified variant")
	}
}
