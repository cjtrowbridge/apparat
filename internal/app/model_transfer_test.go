// Exercise the worker transfer endpoint through a pinned TLS connection.
// Use the public Laya config only. No test needs real weights or internet access.
package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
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

func stalledModelRegistry(t *testing.T) int {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = w.Write([]byte(`{"version":"0.40.4"}`))
		case "/api/ps", "/api/tags":
			_, _ = w.Write([]byte(`{"models":[]}`))
		case "/api/pull":
			_, _ = w.Write([]byte(`{"digest":"fixture","total":100,"completed":32}` + "\n"))
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
			case <-time.After(15 * time.Second):
				t.Error("mock registry request remained active")
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.Listener.Addr().(*net.TCPAddr).Port
}

func TestMeshModelRetry(t *testing.T) {
	const tag = "laya:latest"
	port := stalledModelRegistry(t)
	actor := fixtureActor(t, "Owner")
	a := workerFixture(t, actor.person, actor.device, port)
	observer := a
	second, _ := routeFixtureClients(t, actor.person, fixtureDevice(t), port, &observer)
	n, relay := routeFixtureClients(t, actor.person, actor.device, port, &a)
	ctx := t.Context()
	user := a.c.Access.User
	worker := a.peer.ID
	q := domain.InferenceCommand{Operation: "install-model", ID: commandID(), Pool: "decision-generation", Model: domain.ModelRef{Worker: worker, Name: tag, Provider: "ollama"}}
	send := func(cmd domain.InferenceCommand) error {
		_, err := a.c.Inference(ctx, cmd)
		return err
	}
	status := func() domain.InferenceStatus {
		t.Helper()
		reply, err := a.c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
		mustInference(t, err)
		return reply.Status
	}
	start := func() (context.CancelFunc, <-chan bool, domain.InferenceStatus) {
		t.Helper()
		mustInference(t, send(q))
		run, cancel := context.WithTimeout(ctx, 12*time.Second)
		t.Cleanup(cancel)
		done := make(chan bool, 1)
		go func() {
			done <- a.p.nextSetup(run)
		}()
		for {
			v := status()
			current := v.Setups[tag]
			if current.ID == q.ID && current.Completed == 32 && current.Total == 100 && current.Phase == "Downloading" {
				return cancel, done, v
			}
			select {
			case <-done:
				final := status().Setups[tag]
				if final.Phase == "Insufficient disk" {
					t.Skip("worker disk admission requires 2 GiB")
				}
				t.Fatal("missing registry progress", final.Phase)
			case <-run.Done():
				t.Fatal("registry progress timed out")
			case <-time.After(25 * time.Millisecond):
			}
		}
	}
	// Two independent consoles must recover via the normal watch loop.
	// The driver's status reads never populate either console's cache.
	watch, stopWatch := context.WithCancel(ctx)
	defer stopWatch()
	for _, console := range []*Runtime{n, second} {
		console.discoveryWorkers.Go(func() {
			console.watchModelWorkers(watch)
		})
		t.Cleanup(console.discoveryWorkers.Wait)
	}
	observe := func(want domain.ModelSetup) {
		t.Helper()
		started := time.Now()
		for i, console := range []*Runtime{n, second} {
			for {
				v, ok := console.peerInference.Load(user + "/" + worker)
				if ok && v.(domain.InferenceStatus).Setups[tag] == want && console.database.TransferReplica(ctx, user, worker, tag) == want {
					break
				}
				if time.Since(started) > 15*time.Second {
					t.Fatal("console did not converge", i, want.Phase)
				}
				time.Sleep(25 * time.Millisecond)
			}
		}
		t.Log("both consoles observed", want.Phase, time.Since(started))
	}
	original := q
	interrupt, done, first := start()
	observe(first.Setups[tag])
	mustInference(t, send(q))
	changed := q
	changed.Source = identity.Fingerprint(actor.device.Public())
	if !errors.Is(send(changed), domain.ErrSetupChanged) {
		t.Error("changed request reused a live setup ID")
	}
	relay.Keys.Lock()
	stop := q
	stop.Operation = "cancel-model"
	if send(stop) == nil {
		t.Fatal("unreachable cancellation succeeded")
	}
	interrupt()
	if !<-done {
		t.Fatal("interrupted attempt was never admitted")
	}
	// Shutdown cancels the persistence context. Restart the listener and pool
	// over the durable progress row before asking for the recovered state.
	a.stop()
	pool, err := newInferencePool(ctx, a.p.db, a.p.keys, a.p.inventory)
	mustInference(t, err)
	listener, err := net.Listen("tcp", a.peer.Address)
	mustInference(t, err)
	replacement := httpapi.ServeWorkerListener(listener, a.p.runtime.config.ArtifactsDir, pool.db, pool.keys, httpapi.WorkerSurface{Inference: pool})
	t.Cleanup(func() {
		mustInference(t, replacement.Close())
	})
	a.p = pool
	mustInference(t, relay.Keys.Unlock(""))
	a.c, err = n.openWorkerPaths(ctx, domain.ClusterDevice{Fingerprint: worker, Cluster: a.c.Access.Cluster, Address: "127.0.0.1:1"})
	mustInference(t, err)
	observer.c, err = second.openWorkerPaths(ctx, domain.ClusterDevice{Fingerprint: worker, Cluster: a.c.Access.Cluster, Address: "127.0.0.1:1"})
	mustInference(t, err)
	interrupted := status().Setups[tag]
	observe(interrupted)
	if interrupted.Phase != "Interrupted" || interrupted.ID != q.ID || interrupted.Revision <= first.Setups[tag].Revision {
		t.Fatal("interruption was lost", interrupted.Phase)
	}
	q.ID = commandID()
	_, done, retry := start()
	observe(retry.Setups[tag])
	if !errors.Is(send(stop), domain.ErrSetupChanged) {
		t.Fatal("old cancellation affected the retry")
	}
	stop.ID = q.ID
	mustInference(t, send(stop))
	if !<-done {
		t.Fatal("retry did not run")
	}
	final := status().Setups[tag]
	observe(final)
	stopWatch()
	n.discoveryWorkers.Wait()
	second.discoveryWorkers.Wait()
	mustInference(t, send(q))
	if !errors.Is(send(original), domain.ErrSetupChanged) {
		t.Fatal("delayed admission revived superseded model transfer")
	}
	if final.Phase != "Cancelled" || final.ID != q.ID || final.Revision <= retry.Setups[tag].Revision {
		t.Fatal("retry cancellation was lost")
	}
	for _, delayed := range []domain.InferenceStatus{retry, first} {
		n.beginWorkerReads().rememberStatus(ctx, user, worker, delayed)
		mustInference(t, n.database.SaveTransferReplica(ctx, user, worker, tag, delayed.Setups[tag]))
	}
	cached, ok := n.peerInference.Load(user + "/" + worker)
	if !ok || cached.(domain.InferenceStatus).Setups[tag] != final || n.database.TransferReplica(ctx, user, worker, tag) != final {
		t.Fatal("late progress revived a cancelled retry")
	}
	// A fresh client has no in-memory status to fence delayed responses.
	key := user + "/" + worker
	n.peerInference.Delete(key)
	n.beginWorkerReads().rememberStatus(ctx, user, worker, domain.InferenceStatus{})
	n.beginWorkerReads().rememberStatus(ctx, user, worker, retry)
	late, _ := n.peerInference.Load(key)
	if late.(domain.InferenceStatus).Setups[tag] != final {
		t.Error("cold client displayed a cancelled retry as active")
	}
	conflicting := retry
	conflicting.Setups = map[string]domain.ModelSetup{tag: retry.Setups[tag]}
	stale := conflicting.Setups[tag]
	stale.Revision = final.Revision
	conflicting.Setups[tag] = stale
	n.beginWorkerReads().rememberStatus(ctx, user, worker, conflicting)
	late, _ = n.peerInference.Load(key)
	if late.(domain.InferenceStatus).Setups[tag] != final {
		t.Error("equal revision changed a terminal result")
	}
	// Unsupported status data cannot replace a known result, even at a higher revision.
	stale.Revision++
	conflicting.Setups[tag] = stale
	n.beginWorkerReads().observeWorkerStatus(ctx, user, worker, domain.InferenceReply{Protocol: 3, Status: conflicting})
	rows, err := n.WorkerDirectory(ctx)
	mustInference(t, err)
	if len(rows) != 1 || !rows[0].Incompatible || rows[0].Inference != nil || n.database.TransferReplica(ctx, user, worker, tag) != final {
		t.Fatal("incompatible status affected progress or appeared usable")
	}
	n.beginWorkerReads().observeWorkerStatus(ctx, user, worker, domain.InferenceReply{Protocol: 2, Status: retry})
	rows, err = n.WorkerDirectory(ctx)
	mustInference(t, err)
	if len(rows) != 1 || rows[0].Incompatible || rows[0].Inference == nil || rows[0].Inference.Setups[tag] != final {
		t.Fatal("compatible status did not recover the terminal result")
	}
	restarted, err := newInferencePool(ctx, a.p.db, a.p.keys, a.p.inventory)
	mustInference(t, err)
	mustInference(t, restarted.orderModel(ctx, a.c.Access, q))
	if !errors.Is(restarted.orderModel(ctx, a.c.Access, original), domain.ErrSetupChanged) {
		t.Fatal("worker restart forgot old model admission")
	}
	if !errors.Is(restarted.orderModel(ctx, observer.c.Access, q), domain.ErrSetupChanged) {
		t.Fatal("second device reused the first device's operation")
	}
	if restarted.setup.snapshot()[tag] != final || restarted.nextSetup(ctx) {
		t.Fatal("reloaded worker lost or restarted cancelled setup")
	}

	// No provider bytes arrive after the first progress event. Pausing the
	// destination must interrupt the stream without a console cancellation.
	q.ID = commandID()
	stopPull, finished, active := start()
	defer stopPull()
	pause, err := actor.person.Propose(actor.device, identity.PolicyEdit{Kind: "device_participation", Cluster: a.c.Access.Cluster, Target: worker, ID: commandID(), Base: 1, Value: "paused"})
	mustInference(t, err)
	_, err = observer.c.Participation(ctx, &pause)
	mustInference(t, err)
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		stopPull()
		<-finished
		t.Fatal("paused worker retained a stalled download")
	}
	paused := pool.setup.snapshot()[tag]
	if paused.ID != q.ID || paused.Phase != "Access withdrawn" || paused.Revision <= active.Setups[tag].Revision {
		t.Fatal("missing terminal pause status", paused.Phase)
	}
	q.ID = commandID()
	if pool.orderModel(ctx, a.c.Access, q) == nil {
		t.Fatal("paused worker accepted a new install")
	}
}

func idleModelStreams(t *testing.T, client *httpapi.WorkerClient) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	type event struct {
		name  string
		ended bool
	}
	events := make(chan event, 8)
	for name, watch := range map[string]func(context.Context, func()) error{"settings": client.WatchModels, "inference": client.WatchInference} {
		go func() {
			send := func(ended bool) {
				select {
				case events <- event{name, ended}:
				case <-ctx.Done():
				}
			}
			_ = watch(ctx, func() {
				send(false)
			})
			send(true)
		}()
	}
	wait := func(ended bool) {
		t.Helper()
		timeout := time.NewTimer(4 * time.Second)
		defer timeout.Stop()
		pending := map[string]bool{"settings": true, "inference": true}
		for len(pending) > 0 {
			select {
			case e := <-events:
				if !pending[e.name] || e.ended != ended {
					t.Fatal("unexpected idle stream event", e)
				}
				delete(pending, e.name)
			case <-timeout.C:
				t.Fatal("idle stream timeout", pending, "waiting for closure", ended)
			}
		}
	}
	wait(false)
	return func() {
		t.Helper()
		wait(true)
	}
}
