// Exercise the worker transfer endpoint through a pinned TLS connection.
// Use the public Laya config only. No test needs real weights or internet access.
package app

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/modelstore"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestPeerModelEndpoint(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"version":"0.40.4","models":[]}`))
	}))
	defer provider.Close()
	port := provider.Listener.Addr().(*net.TCPAddr).Port
	ctx := t.Context()
	user := identity.NewPersonal(t.TempDir())
	mustInference(t, user.Create("Fixture", []byte("test password")))
	device := identity.NewSession(t.TempDir())
	mustInference(t, device.Install(nil, "", "plain", "", "", true))
	a := workerFixture(t, user, device, port)
	b := workerFixture(t, user, device, port)
	client, err := b.p.peerClient(a.peer)
	mustInference(t, err)
	dir := t.TempDir()
	a.p.setup.store = modelstore.New(t.TempDir(), dir)
	const tag = "laya:latest"
	config := modelstore.Lookup(tag).Manifest.Config
	file := filepath.Join(dir, strings.Replace(config.Digest, ":", "-", 1))
	const content = `{"model_format":"gguf","model_family":"modern-bert","model_families":["modern-bert"],"model_type":"421.03M","file_type":"BF16","requires":"0.40.4"}` + "\n"
	mustInference(t, os.WriteFile(file, []byte(content), 0600))
	a.p.setup.store.Scan(ctx)
	q := domain.InferenceCommand{Operation: "model-block", Pool: "decision-generation", Model: domain.ModelRef{Name: tag}, Blob: config.Digest}
	_, err = client.RegistryRead(ctx, tag, config, 0)
	if err == nil {
		t.Fatal("unregistered registry read or removed file")
	}
	_, err = client.Call(ctx, q)
	if err == nil {
		t.Fatal("unregistered peer read a blob")
	}
	r := domain.InferenceRoster{Cluster: a.c.Access.Cluster, Peers: []domain.InferencePeer{a.peer, b.peer}}
	_, err = a.c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: r})
	mustInference(t, err)
	reply, err := client.Call(ctx, q)
	mustInference(t, err)
	if string(reply.Block) != content {
		t.Fatal("invalid block")
	}
	raw, err := client.RegistryRead(ctx, tag, config, 0)
	mustInference(t, err)
	if string(raw) != content {
		t.Fatal("invalid range")
	}
	_, err = client.RegistryRead(ctx, tag, config, 1)
	if err == nil {
		t.Fatal("unaligned range")
	}
	_, err = client.RegistryRead(ctx, tag, modelstore.Layer{}, 0)
	if err == nil {
		t.Fatal("incomplete manifest offered")
	}
	mustInference(t, os.Remove(file))
	_, err = client.RegistryRead(ctx, tag, config, 0)
	if err == nil {
		t.Fatal("unregistered registry read or removed file")
	}
	_, err = client.Call(ctx, q)
	if err == nil {
		t.Fatal("stale offer")
	}
}

func TestRegistryProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"digest":"a","total":100,"completed":20}
{"digest":"a","total":100,"completed":90}
{"digest":"b","total":5,"completed":5}
{"status":"success"}`))
	}))
	defer server.Close()
	var steps [][2]int64
	err := pullOllama(t.Context(), server.Listener.Addr().(*net.TCPAddr).Port, "fixture", func(done, total int64) {
		steps = append(steps, [2]int64{done, total})
	})
	mustInference(t, err)
	if len(steps) < 2 || steps[0] != [2]int64{20, 100} || steps[len(steps)-1] != [2]int64{105, 105} {
		t.Fatal(steps)
	}
}
