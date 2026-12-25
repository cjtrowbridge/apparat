//go:build linux && !android

// Exercise worker death during a registry pull without a shutdown callback.
// Only the disposable test executable is killed. The two observers stay up.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"golang.org/x/sync/errgroup"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

type transferChild struct {
	Store              receiptStore
	Address, Artifacts string
}

func TestTransferWorkerChild(t *testing.T) {
	if os.Getenv("APPARAT_FIXTURE_CHILD") != "model-worker" {
		t.Skip("subprocess only")
	}
	var args transferChild
	mustInference(t, json.NewDecoder(os.Stdin).Decode(&args))
	p := args.Store.reopen(t)
	l, err := net.Listen("tcp", args.Address)
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(l, args.Artifacts, p.db, p.keys, httpapi.WorkerSurface{Inference: p, Inventory: p.inventory})
	defer func() {
		_ = server.Close()
	}()
	ready := os.NewFile(3, "ready")
	_, err = ready.Write([]byte{1})
	mustInference(t, err)
	_ = ready.Close()
	for t.Context().Err() == nil {
		p.nextSetup(t.Context())
		time.Sleep(20 * time.Millisecond)
	}
}

func (args transferChild) launch(t *testing.T) func() {
	t.Helper()
	body, err := json.Marshal(args)
	mustInference(t, err)
	rd, wr, err := os.Pipe()
	mustInference(t, err)
	defer func() {
		_ = rd.Close()
	}()
	defer func() {
		_ = wr.Close()
	}()
	mustInference(t, rd.SetReadDeadline(time.Now().Add(10*time.Second)))
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTransferWorkerChild$")
	cmd.Env = append(os.Environ(), "APPARAT_FIXTURE_CHILD=model-worker")
	cmd.Stdin = bytes.NewReader(body)
	cmd.ExtraFiles = []*os.File{wr}
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	mustInference(t, cmd.Start())
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	})
	_ = wr.Close()
	var ready [1]byte
	_, err = rd.Read(ready[:])
	mustInference(t, err)
	return func() {
		t.Helper()
		mustInference(t, cmd.Process.Kill())
		err := cmd.Wait()
		if err == nil || cmd.ProcessState.ExitCode() != -1 {
			t.Fatal("worker did not exit by signal")
		}
	}
}

func TestMeshModelProcessRecovery(t *testing.T) {
	const tag = "laya:latest"
	port := stalledModelRegistry(t)
	actor := fixtureActor(t, "Owner")
	a := workerFixture(t, actor.person, actor.device, port)
	a.stop()
	a.p.keys.Lock()
	mustInference(t, a.p.db.Close())
	args := transferChild{a.store, a.peer.Address, a.p.runtime.config.ArtifactsDir}
	kill := args.launch(t)
	observer := a
	second, _ := routeFixtureClients(t, actor.person, fixtureDevice(t), port, &observer)
	first, _ := routeFixtureClients(t, actor.person, actor.device, port, &a)
	watch, cancel := context.WithCancel(t.Context())
	defer cancel()
	consoles := []*Runtime{first, second}
	var displays []policyDirectory
	for _, console := range consoles {
		display, _ := attachFixture(t, console, displayRoot(t))
		displays = append(displays, display)
		console.discoveryWorkers.Go(func() {
			console.watchModelWorkers(watch)
		})
		t.Cleanup(console.discoveryWorkers.Wait)
	}
	user, worker := a.c.Access.User, a.peer.ID
	q := domain.InferenceCommand{Operation: "install-model", Pool: "decision-generation", Model: domain.ModelRef{Worker: worker, Name: tag, Provider: "ollama"}}
	send := func(cmd domain.InferenceCommand) {
		t.Helper()
		c, err := first.openWorkerPaths(watch, domain.ClusterDevice{Fingerprint: worker, Cluster: a.c.Access.Cluster, Address: "127.0.0.1:1"})
		mustInference(t, err)
		_, err = c.Inference(watch, cmd)
		mustInference(t, err)
	}
	checkDisplays := func(expected domain.ModelSetup) {
		t.Helper()
		ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
		defer stop()
		var reads errgroup.Group
		results := make([]domain.ModelSetup, len(displays))
		for i, display := range displays {
			reads.Go(func() error {
				rows, err := display.WorkerDirectory(ctx)
				if err == nil && len(rows) == 1 && rows[0].Fingerprint == worker && !rows[0].AccessDenied && rows[0].Inference != nil {
					results[i] = rows[0].Inference.Setups[tag]
				}
				return err
			})
		}
		mustInference(t, reads.Wait())
		for i, got := range results {
			if got != expected {
				t.Fatal("attached transfer checkpoint", i, expected.Phase, expected.Revision, got.Phase, got.Revision)
			}
		}
	}
	observe := func(phase string, after int64) domain.ModelSetup {
		t.Helper()
		start := time.Now()
		var result domain.ModelSetup
		for i, console := range consoles {
			for {
				row := console.database.TransferReplica(watch, user, worker, tag)
				v, ok := console.peerInference.Load(user + "/" + worker)
				if row.ID == q.ID && row.Phase == "Insufficient disk" {
					t.Skip("worker disk admission requires 2 GiB")
				}
				if ok && (phase != "Downloading" || row.Completed == 32) && row.ID == q.ID && row.Phase == phase && row.Revision > after && v.(domain.InferenceStatus).Setups[tag] == row {
					if i > 0 && result != row {
						t.Fatal("observers disagreed", phase)
					}
					result = row
					break
				}
				if time.Since(start) > 18*time.Second {
					t.Fatal("observer", i, "expected", phase, "got", row.Phase)
				}
				time.Sleep(25 * time.Millisecond)
			}
		}
		checkDisplays(result)
		t.Log("both consoles and displays observed", phase, time.Since(start))
		return result
	}
	q.ID = q.SetupOrderID(a.c.Access.Cluster, "")
	mustInference(t, first.ModelOperation(watch, worker, q))
	active := observe("Downloading", 0)
	if active.Completed != 32 || active.Total != 100 {
		t.Fatal("missing registry progress")
	}
	cached, err := first.workspaceClient(watch, "worker-"+worker)
	mustInference(t, err)
	_, err = cached.Inventory(watch)
	mustInference(t, err)
	kill()
	kill = args.launch(t)
	first.refreshInventoryCycle(watch)
	refreshed, ok := first.peerInventory.Load(user + "/" + worker)
	if !ok || !refreshed.(domain.WorkerInventory).Fresh(time.Now()) || refreshed.(domain.WorkerInventory).Retrying {
		t.Error("first inventory poll did not recover the expired session")
	}
	interrupted := observe("Interrupted", active.Revision)
	if interrupted.Completed != active.Completed || interrupted.Total != active.Total {
		t.Fatal("process restart lost progress")
	}
	send(q)
	q.ID = q.SetupOrderID(a.c.Access.Cluster, interrupted.ID)
	send(q)
	retry := observe("Downloading", interrupted.Revision)
	stop := q
	stop.Operation = "cancel-model"
	send(stop)
	final := observe("Cancelled", retry.Revision)
	kill()
	kill = args.launch(t)
	mustInference(t, first.ModelOperation(watch, worker, q))
	client, err := httpapi.OpenWorker(watch, a.peer.Address, worker, actor.person, actor.device)
	mustInference(t, err)
	reply, err := client.Inference(watch, domain.InferenceCommand{Operation: "status"})
	mustInference(t, err)
	if reply.Status.Setups[tag] != final {
		t.Fatal("restarted worker replayed a cancelled transfer")
	}
	for _, console := range consoles {
		c, err := console.openWorkerPaths(watch, domain.ClusterDevice{Fingerprint: worker, Cluster: a.c.Access.Cluster, Address: "127.0.0.1:1"})
		mustInference(t, err)
		current, err := c.Inference(watch, domain.InferenceCommand{Operation: "status"})
		mustInference(t, err)
		if current.Status.Setups[tag] != final {
			t.Fatal("routed cancellation lost on restart")
		}
	}
	checkDisplays(final)
	cancel()
	for _, console := range consoles {
		console.discoveryWorkers.Wait()
		console.peerInference.Delete(user + "/" + worker)
	}
	checkDisplays(final)
	kill()
}

// A console can lose confirmation after durable admission. Submit the same
// intent through the other adapter without first observing worker progress.
func TestAttachedModelAdmission(t *testing.T) {
	const tag = "laya:latest"
	port := stalledModelRegistry(t)
	actor := fixtureActor(t, "Owner")
	a := workerFixture(t, actor.person, actor.device, port)
	n, _ := routeFixtureClients(t, actor.person, actor.device, port, &a)
	display, closeDisplay := attachFixture(t, n, displayRoot(t))
	ctx := t.Context()
	worker, cluster := a.peer.ID, a.c.Access.Cluster
	q := domain.InferenceCommand{Operation: "install-model", Pool: "decision-generation", Model: domain.ModelRef{Worker: worker, Name: tag, Provider: "ollama"}}
	q.ID = "setup-v1-" + domain.InferenceDigest([]any{cluster, "", q.Operation, q.Pool, q.Model, q.Source, q.Variant, q.Registry})
	mustInference(t, display.ModelOperation(ctx, worker, q))
	first := a.p.setup.snapshot()[tag]
	if first.ID != q.ID {
		t.Error("display lost setup request identity")
	}
	err := n.ModelOperation(ctx, worker, q)
	if err != nil {
		t.Error("direct replay failed", err)
	}
	cancel := q
	cancel.ID = first.ID
	cancel.Operation = "cancel-model"
	mustInference(t, n.ModelOperation(ctx, worker, cancel))
	final := a.p.setup.snapshot()[tag]
	if final.Phase != "Cancelled" {
		t.Fatal("queued operation did not cancel")
	}
	closeDisplay()
	mustInference(t, n.Personal.Unlock([]byte("acceptance fixture password")))
	display, _ = attachFixture(t, n, displayRoot(t))
	mustInference(t, display.ModelOperation(ctx, worker, q))
	got := a.p.setup.snapshot()[tag]
	if got != final {
		t.Fatal("display retry after cancellation started a second transfer", got.Phase)
	}

	// A different stale order was never admitted and cannot replace this attempt.
	stale := q
	stale.ID = stale.SetupOrderID(cluster, "unrelated")
	if !errors.Is(display.ModelOperation(ctx, worker, stale), domain.ErrSetupChanged) {
		t.Fatal("stale predecessor was accepted")
	}
	changed := q
	changed.Variant = "changed"
	if !errors.Is(n.ModelOperation(ctx, worker, changed), domain.ErrSetupChanged) {
		t.Fatal("request changed under an admitted ID")
	}
	next := q
	next.ID = next.SetupOrderID(cluster, final.ID)
	mustInference(t, n.ModelOperation(ctx, worker, next))
	if a.p.setup.snapshot()[tag].ID != next.ID {
		t.Fatal("fresh attempt failed")
	}
	if !errors.Is(display.ModelOperation(ctx, worker, q), domain.ErrSetupChanged) {
		t.Fatal("retired attempt acknowledged")
	}
	cancel.ID = next.ID
	mustInference(t, display.ModelOperation(ctx, worker, cancel))
}
