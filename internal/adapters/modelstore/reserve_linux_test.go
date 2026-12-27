// Use a disposable two-block package. Exercise actual Linux file reservation
// and injected allocation errors without filling or modifying a live volume.
package modelstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"golang.org/x/sys/unix"
)

func TestModelStagingPressure(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	small := os.Getenv("APPARAT_TEST_STAGING_TMPFS")
	if small != "" {
		var fs unix.Statfs_t
		err := unix.Statfs(small, &fs)
		if err != nil || fs.Type != unix.TMPFS_MAGIC || fs.Blocks*uint64(fs.Bsize) != 3<<20 {
			t.Fatal("expected private 3 MiB tmpfs")
		}
		root, err = os.MkdirTemp(small, "staging-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			err := os.RemoveAll(root)
			if err != nil {
				t.Error(err)
			}
		})
	}
	tag := "fixture-pressure:latest"
	config := []byte("{}")
	weights := bytes.Repeat([]byte("r"), Block+32768)
	layer := func(kind string, data []byte) Layer {
		return Layer{"application/vnd.ollama.image." + kind, fmt.Sprintf("sha256:%x", sha256.Sum256(data)), int64(len(data))}
	}
	model := layer("model", weights)
	pack := Package{Digest: "fixture"}
	pack.Manifest.Config = layer("config", config)
	pack.Manifest.Layers = []Layer{model}
	packages[tag] = pack
	defer delete(packages, tag)
	store := New(root)
	reads := 0
	get := func(ctx context.Context, l Layer, offset int64) ([]byte, error) {
		reads++
		if l == model {
			return weights[offset:min(l.Size, offset+Block)], nil
		}
		return config, nil
	}
	ignore := func(int64, int64) {
	}
	for _, reason := range []error{unix.ENOSPC, unix.EDQUOT} {
		store.reserve = func(*os.File, int64, int64) (func(), error) {
			return nil, &os.PathError{Op: "reserve", Path: "fixture", Err: reason}
		}
		err := store.Receive(ctx, tag, get, ignore)
		if err != ErrSpace || reads != 0 || store.Offers()[tag] != 0 {
			t.Fatal("capacity failure allowed transfer or publication")
		}
	}
	store.reserve = func(f *os.File, start, end int64) (func(), error) {
		release, err := reserveComponent(f, start, end)
		if err != nil {
			return nil, err
		}
		var stat unix.Stat_t
		err = unix.Fstat(int(f.Fd()), &stat)
		if err != nil || stat.Size != start || stat.Blocks*512 < end {
			t.Fatal("reservation changed length or failed to allocate the component")
		}
		return release, nil
	}
	interrupted, cancel := context.WithCancel(ctx)
	defer cancel()
	err := store.Receive(interrupted, tag, get, func(done, total int64) {
		if done >= Block {
			nested := store.Receive(ctx, tag, get, ignore)
			if nested != ErrUnavailable {
				t.Fatal("concurrent receiver admitted")
			}
			cancel()
		}
	})
	if err == nil || store.Offers()[tag] != 0 {
		t.Fatal("incomplete offer after interruption")
	}
	part := filepath.Join(store.cache, model.name()+".partial")
	info, err := os.Stat(part)
	if err != nil || info.Size() != Block {
		t.Fatal("allocation advanced restart offset")
	}
	store = New(root)
	store.Scan(ctx)
	reads = 0
	if small != "" {
		// The complete first block must survive a real ENOSPC on resume.
		var fs unix.Statfs_t
		err = unix.Statfs(root, &fs)
		if err != nil || fs.Bavail < 2 {
			t.Fatal("missing test capacity", err)
		}
		padding := filepath.Join(root, "padding")
		err = os.WriteFile(padding, make([]byte, (fs.Bavail-1)*uint64(fs.Bsize)), 0600)
		if err != nil {
			t.Fatal(err)
		}
		err = store.Receive(ctx, tag, get, ignore)
		info, statErr := os.Stat(part)
		if err != ErrSpace || reads != 0 || statErr != nil || info.Size() != Block || store.Offers()[tag] != 0 {
			t.Fatal("capacity failure changed an interrupted transfer", err)
		}
		t.Log("kernel refused reservation, first block preserved")
		err = os.Remove(padding)
		if err != nil {
			t.Fatal(err)
		}
		store = New(root)
		store.Scan(ctx)
	}
	err = store.Receive(ctx, tag, func(ctx context.Context, l Layer, offset int64) ([]byte, error) {
		if offset != Block || l != model {
			t.Fatal("repeated a completed range")
		}
		return get(ctx, l, offset)
	}, ignore)
	if err != nil || reads != 1 || store.Offers()[tag] != pack.Size() {
		t.Fatal("resumed transfer failed", err)
	}
	volume := os.Getenv("APPARAT_TEST_OLLAMA_TMPFS")
	if volume != "" {
		testProviderPressure(t, store, volume, tag, model)
		store = New(root)
		store.Scan(ctx)
		err = store.Receive(ctx, tag, get, ignore)
		if err != nil || reads != 1 || store.Offers()[tag] != pack.Size() {
			t.Fatal("provider failure invalidated verified staging", err)
		}
		testProviderRetry(t, store, volume, tag, model, weights)
	}
	var uploads, creates atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/blobs/" + model.Digest:
			data, e := io.ReadAll(r.Body)
			if e != nil || !bytes.Equal(weights, data) {
				t.Error("unverified provider bytes")
			}
			uploads.Add(1)
			w.WriteHeader(http.StatusCreated)
		case "/api/create":
			creates.Add(1)
			_, _ = io.WriteString(w, `{"status":"success"}`)
		default:
			t.Error("unexpected provider operation")
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	port := server.Listener.Addr().(*net.TCPAddr).Port
	err = store.Import(ctx, port, tag, func() bool {
		return uploads.Load() == 0
	})
	if err != ErrAdmission || uploads.Load() != 1 || creates.Load() != 0 {
		t.Fatal("admission loss did not prevent create")
	}
	store = New(root)
	store.Scan(ctx)
	err = store.Receive(ctx, tag, get, ignore)
	if err != nil || reads != 1 {
		t.Fatal("retry refetched verified weights")
	}
	err = store.Import(ctx, port, tag, func() bool {
		return true
	})
	if err != nil || creates.Load() != 1 {
		t.Fatal("provider retry failed", err)
	}
}

// The test runner starts a disposable Ollama on a private loopback interface.
// Stop after the blob upload. Synthetic bytes must never reach model creation.
func importBlobOnly(t *testing.T, store *Store, tag string, want error) {
	t.Helper()
	checks := 0
	err := store.Import(t.Context(), 17341, tag, func() bool {
		checks++
		return checks == 1
	})
	if err != want {
		t.Fatalf("blob import returned %v, expected %v", err, want)
	}
}

func testProviderPressure(t *testing.T, store *Store, volume, tag string, model Layer) {
	t.Helper()
	links, err := net.Interfaces()
	if err != nil || len(links) != 1 || links[0].Flags&net.FlagLoopback == 0 {
		t.Fatal("expected isolated loopback network")
	}
	var fs unix.Statfs_t
	err = unix.Statfs(volume, &fs)
	if err != nil || fs.Type != unix.TMPFS_MAGIC || fs.Blocks*uint64(fs.Bsize) != 4<<20 {
		t.Fatal("expected private 4 MiB provider tmpfs")
	}
	dir, err := os.MkdirTemp(volume, "pressure-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		err := os.RemoveAll(dir)
		if err != nil {
			t.Error(err)
		}
	}()
	err = os.WriteFile(filepath.Join(dir, "padding"), make([]byte, 3<<20), 0600)
	if err != nil {
		t.Fatal(err)
	}
	importBlobOnly(t, store, tag, ErrBlobImport)
	_, err = os.Stat(filepath.Join(volume, "blobs", model.name()))
	if !os.IsNotExist(err) {
		t.Fatal("failed upload left a published blob", err)
	}
}

func testProviderRetry(t *testing.T, store *Store, volume, tag string, model Layer, weights []byte) {
	t.Helper()
	importBlobOnly(t, store, tag, ErrAdmission)
	got, err := os.ReadFile(filepath.Join(volume, "blobs", model.name()))
	if err != nil || !bytes.Equal(got, weights) {
		t.Fatal("provider retry failed to restore the exact blob", err)
	}
	t.Log("provider rejected upload under pressure and recovered from verified staging")
}
