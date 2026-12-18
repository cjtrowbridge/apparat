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
	"testing"
)

func TestPeerTransfer(t *testing.T) {
	ctx := t.Context()
	layer := func(kind string, data []byte) Layer {
		return Layer{"application/vnd.ollama.image." + kind, fmt.Sprintf("sha256:%x", sha256.Sum256(data)), int64(len(data))}
	}
	weights := bytes.Repeat([]byte("x"), Block+45)
	config := []byte("{}")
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
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/blobs/" + l.Digest:
			raw, e := io.ReadAll(r.Body)
			if e != nil || !bytes.Equal(raw, weights) {
				t.Error("wrong blob")
			}
			w.WriteHeader(201)
		case "/api/create":
			var req struct {
				Model string
				Files map[string]string
			}
			e := json.NewDecoder(r.Body).Decode(&req)
			if e != nil || req.Files["model.gguf"] != l.Digest || req.Model != tag {
				t.Error("invalid create request")
			}
			_, _ = io.WriteString(w, `{"status":"success"}`)
		default:
			t.Error("unexpected registry operation")
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	err = dest.Import(ctx, server.Listener.Addr().(*net.TCPAddr).Port, tag, func() bool {
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
}
