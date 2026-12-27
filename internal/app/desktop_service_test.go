// Verify a locked person can coexist with a separately authenticated relay.
// All peers, key material, listeners and worker data are isolated test fixtures.
package app

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestDeferredDeviceUnlock(t *testing.T) {
	ctx := t.Context()
	keys := identity.NewSession(t.TempDir())
	lookup := func(context.Context, string) string {
		return ""
	}
	state := unlockForTransit(ctx, keys, lookup)
	if state != "setup_required" || keys.State() != "missing" {
		t.Fatal("generated a device key")
	}
	mustInference(t, keys.Install(nil, "", "system", "fixture password", "fixture-ref", true))
	before := identity.Fingerprint(keys.Public())
	keys.Lock()
	state = unlockForTransit(ctx, keys, lookup)
	if state != "waiting_for_os_key" || keys.State() != "system" {
		t.Fatal("expected OS wait", state)
	}
	state = unlockForTransit(ctx, keys, func(_ context.Context, ref string) string {
		if ref != "fixture-ref" {
			t.Fatal("changed credential reference")
		}
		return "fixture password"
	})
	if state != "device_ready" || identity.Fingerprint(keys.Public()) != before {
		t.Fatal("device changed after system unlock", state)
	}
}

func TestDesktopRelayLockedPerson(t *testing.T) {
	t.Run("paired", func(t *testing.T) {
		exerciseDesktopRelay(t, false, false)
	})
	t.Run("workerDirectory", func(t *testing.T) {
		exerciseDesktopRelay(t, true, false)
	})
	t.Run("cancelViaBackup", func(t *testing.T) {
		exerciseDesktopRelay(t, true, true)
	})
}

func exerciseDesktopRelay(t *testing.T, synced, stop bool) {
	ctx := t.Context()
	dir := t.TempDir()
	user := identity.NewPersonal(dir)
	mustInference(t, user.Create("Test", []byte("fixture password")))
	key := fixtureDevice(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	requester := workerFixture(t, user, key, provider.port)
	destination := workerFixture(t, user, key, provider.port)
	relayKey := fixtureDevice(t)
	id := identity.Fingerprint(relayKey.Public())
	profile, binding, err := user.Credentials(relayKey.Public())
	mustInference(t, err)
	path, _ := windowFixture(t)
	relay := openWindow(t, path)
	relay.Keys = relayKey
	relay.Personal = identity.NewPersonal(dir)
	relay.config.DesktopService = true
	target := destination.peer.ID
	cluster := destination.c.Access.Cluster
	mustInference(t, relay.database.SaveWorkerAccess(ctx, "target", destination.peer.Address, target, destination.c.Access))
	phone := identity.Fingerprint(key.Public())
	var desktop *httpapi.WorkerClient
	if synced {
		desktop, err = httpapi.OpenWorker(ctx, destination.peer.Address, target, user, relayKey)
		mustInference(t, err)
		_, err = desktop.Sync(ctx, relay.database)
		mustInference(t, err)
	} else {
		mustInference(t, relay.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: phone, Host: "phone"}))
	}
	if len(relay.meshDirectory(ctx, cluster).workers) != 0 {
		t.Fatal("transit without local signed binding")
	}
	mustInference(t, relay.database.RememberDevice(ctx, profile, binding))
	n := Runtime{Keys: key, Personal: user, database: requester.p.db}
	n.ResolveSaved = func(context.Context, string, string) (string, error) {
		return "", domain.ErrUnavailable
	}
	mustInference(t, n.database.SaveWorkerAccess(ctx, "target", "127.0.0.1:1", target, destination.c.Access))
	mustInference(t, n.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: id, Host: "desktop"}))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	defer func() {
		_ = l.Close()
	}()
	relay.mesh.fixture = map[string]string{target: destination.peer.Address}
	n.mesh.fixture = map[string]string{id: l.Addr().String()}
	session, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		relay.acceptMesh(session, l)
	}()
	defer func() {
		cancel()
		<-done
	}()
	w := domain.ClusterDevice{Fingerprint: target, Cluster: cluster, Address: "127.0.0.1:1"}
	client, err := n.openSavedWorker(ctx, w)
	mustInference(t, err)
	who, err := client.WhoAmI(ctx)
	mustInference(t, err)
	if who.Device != identity.Fingerprint(key.Public()) || relay.Personal.Fingerprint() != "" || relay.inference != nil {
		t.Fatal("wrong caller, personal unlock or accidental compute enrollment")
	}
	stream, err := n.meshDial(ctx, cluster, target)
	mustInference(t, err)
	if relay.PrepareManagedUpdate(ctx) {
		_ = stream.Close()
		t.Fatal("managed upgrade accepted during active transit")
	}
	if relay.PrepareInferenceUpdate(ctx) {
		_ = stream.Close()
		t.Fatal("worker upgrade accepted during active transit")
	}
	mustInference(t, stream.Close())
	deadline := time.Now().Add(3 * time.Second)
	for !relay.PrepareInferenceUpdate(ctx) {
		if time.Now().After(deadline) {
			t.Fatal("relay did not drain after stream closed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	denied, err := n.meshDial(ctx, cluster, target)
	if err == nil {
		_ = denied.Close()
		t.Fatal("accepted a new hop while draining")
	}
	relay.CancelInferenceUpdate(ctx)
	_, err = client.RemoteProjects(ctx)
	mustInference(t, err)
	if len(relay.meshDirectory(ctx, "other").workers) > 0 {
		t.Fatal("leaked cross-cluster targets")
	}
	roster := domain.InferenceRoster{Cluster: cluster, Peers: []domain.InferencePeer{destination.peer}}
	_, err = client.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: roster})
	mustInference(t, err)
	jobID, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	packet := domain.ChatRequest{
		ChatAddress: domain.ChatAddress{Session: jobID, Turn: jobID}, Job: jobID,
		Model:           domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"},
		MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}},
	}
	job := domain.InferenceJob{Revision: roster.Revision(), Owner: who.Device, User: who.User, Pool: "Project Pool", Packet: packet}
	for range 2 {
		_, err = client.Inference(ctx, domain.InferenceCommand{Operation: "submit", Job: job})
		mustInference(t, err)
	}
	// Warm the first path before registering a second eligible relay.
	var backup *Runtime
	if synced {
		backup = addBackupRelay(t, &n, destination, user, dir)
	}
	finished := make(chan bool, 1)
	go func() {
		finished <- destination.p.dispatchNext(ctx)
	}()
	defer provider.release()
	select {
	case <-provider.entered:
	case <-finished:
		t.Fatal("dispatch ended before provider entry")
	case <-time.After(10 * time.Second):
		t.Fatal("provider never entered")
	}
	relay.Keys.Lock()
	if backup != nil {
		progress, err := client.Inference(ctx, domain.InferenceCommand{Operation: "job-state", ID: jobID})
		mustInference(t, err)
		if progress.Executor.ID != target || progress.State != "dispatching" {
			t.Fatal("alternate bridge lost the running claim")
		}
		backup.Keys.Lock()
	}
	resultRequest := domain.InferenceCommand{Operation: "result", ID: jobID}
	_, err = client.Inference(ctx, resultRequest)
	if err == nil {
		t.Fatal("reachable with every bridge locked")
	}
	if stop {
		verifyMeshCancellation(t, client, destination, relay, backup, job, finished, provider)
		return
	}
	provider.release()
	if !<-finished || provider.calls.Load() != 1 {
		t.Fatal("accepted work failed or was duplicated during route loss")
	}
	if backup != nil {
		mustInference(t, backup.Keys.Unlock(""))
	} else {
		mustInference(t, relay.Keys.Unlock(""))
	}
	result, err := client.Inference(ctx, resultRequest)
	mustInference(t, err)
	if result.State != "finished" || result.Output == nil || provider.calls.Load() != 1 || relay.Personal.Fingerprint() != "" {
		t.Fatal("relay recovery changed the result, job count or personal lock")
	}
	if backup != nil {
		backup.Keys.Lock()
		mustInference(t, relay.Keys.Unlock(""))
		task, err := client.Inference(ctx, domain.InferenceCommand{Operation: "task", ID: jobID})
		mustInference(t, err)
		if task.Task == nil || task.Task.Claim.Executor != target || task.Task.Claim.Job != jobID || task.State != "finished" || destination.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
			t.Fatal("return to primary changed receipt or repeated execution")
		}
		_, proof, err := user.Credentials(key.Public())
		mustInference(t, err)
		q := meshRequest{Cluster: cluster, Target: target, Binding: proof}
		allowed := func() bool {
			return relay.permitMesh(ctx, q, phone, relay.meshDirectory(ctx, cluster))
		}
		if !allowed() {
			t.Fatal("lost signed directory after device unlock")
		}
		directory := relay.meshDirectory(ctx, cluster)
		directory.workers[requester.peer.ID] = requester.peer.Address
		other := meshRequest{Cluster: cluster, Target: requester.peer.ID, Binding: proof}
		if relay.permitMesh(ctx, other, phone, directory) || relay.permitMesh(ctx, q, id, directory) {
			t.Fatal("accepted another destination or mismatched caller")
		}
		mustInference(t, relay.database.ForgetReplica(ctx, target, desktop.Access))
		if allowed() {
			t.Fatal("forgotten directory still admits caller")
		}
		_, err = desktop.Sync(ctx, relay.database)
		mustInference(t, err)
		if !allowed() {
			t.Fatal("resync did not restore membership")
		}
		pause, err := user.Propose(relayKey, identity.PolicyEdit{Kind: "device_participation", ID: "pause", Cluster: cluster, Base: 1, Target: phone, Value: "paused"})
		mustInference(t, err)
		mustInference(t, relay.database.SaveParticipation(ctx, pause, false))
		if allowed() {
			t.Fatal("directory overrode a pause")
		}
	}
	relay.Keys.Lock()
	if len(relay.meshDirectory(ctx, cluster).workers) > 0 {
		t.Fatal("retained routes after device lock")
	}
}

func TestDesktopServiceFlags(t *testing.T) {
	for _, arg := range []string{"--mode=gui", "--restore-backup=data", "--services", "--doctor", "--smoke-test", "--demo-services"} {
		_, err := config.Load(config.Options{BinaryName: "apparatd", DefaultMode: config.ModeHeadless, Args: []string{"--desktop-service", arg}})
		if err == nil {
			t.Fatal("unsafe desktop invocation", arg)
		}
	}
}

// Use a distinct device, signed directory and listener. Neither bridge receives
// personal credentials and the client keeps its existing route hint.
func addBackupRelay(t *testing.T, n *Runtime, destination inferenceFixture, user *identity.Personal, dir string) *Runtime {
	t.Helper()
	ctx := t.Context()
	path, _ := windowFixture(t)
	backup := openWindow(t, path)
	backup.Keys = fixtureDevice(t)
	backup.Personal = identity.NewPersonal(dir)
	backup.config.DesktopService = true
	profile, binding, err := user.Credentials(backup.Keys.Public())
	mustInference(t, err)
	mustInference(t, backup.database.RememberDevice(ctx, profile, binding))
	peer := destination.peer
	client, err := httpapi.OpenWorker(ctx, peer.Address, peer.ID, user, backup.Keys)
	mustInference(t, err)
	mustInference(t, backup.database.SaveWorkerAccess(ctx, "target", peer.Address, peer.ID, client.Access))
	_, err = client.Sync(ctx, backup.database)
	mustInference(t, err)
	id := identity.Fingerprint(backup.Keys.Public())
	mustInference(t, n.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: id, Host: "backup"}))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	backup.mesh.fixture = map[string]string{peer.ID: peer.Address}
	n.mesh.fixture[id] = listener.Addr().String()
	done := make(chan struct{})
	go func() {
		defer close(done)
		backup.acceptMesh(ctx, listener)
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		<-done
	})
	return backup
}

func verifyMeshCancellation(t *testing.T, client *httpapi.WorkerClient, destination inferenceFixture, primary, backup *Runtime, job domain.InferenceJob, finished <-chan bool, provider *priorityProvider) {
	t.Helper()
	ctx := t.Context()
	q := domain.InferenceCommand{Operation: "cancel-generation", ID: job.Packet.Job}
	_, err := client.Inference(ctx, q)
	if err == nil {
		t.Fatal("stop acknowledged without a route")
	}
	cancelled, err := destination.p.db.GenerationCancelled(ctx, job)
	mustInference(t, err)
	if cancelled {
		t.Fatal("unreachable stop changed owner state")
	}
	mustInference(t, backup.Keys.Unlock(""))
	progress, err := client.Inference(ctx, domain.InferenceCommand{Operation: "job-state", ID: q.ID})
	mustInference(t, err)
	if progress.State != "dispatching" || progress.Executor.ID != destination.peer.ID {
		t.Fatal("lost the original running claim")
	}
	for range 2 {
		reply, err := client.Inference(ctx, q)
		mustInference(t, err)
		if reply.State != "cancelled" {
			t.Fatal("missing cancellation acknowledgement")
		}
	}
	select {
	case ok := <-finished:
		if !ok {
			t.Fatal("executor failed to persist cancellation")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("provider did not release the slot")
	}
	backup.Keys.Lock()
	mustInference(t, primary.Keys.Unlock(""))
	result, err := client.Inference(ctx, domain.InferenceCommand{Operation: "result", ID: q.ID})
	mustInference(t, err)
	if result.State != "finished" || result.Output == nil || result.Output.Finish != "cancelled" || result.Output.Text != "" {
		t.Fatal("primary did not recover the cancelled result")
	}
	if destination.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("cancellation replayed the job")
	}
}

func TestDesktopFirstUnlock(t *testing.T) {
	root := t.TempDir()
	mustInference(t, os.Chmod(root, 0700))
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd", Args: []string{"--runtime-dir", root, "--desktop-service"}})
	mustInference(t, err)
	n, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	mustInference(t, n.Initialize(ctx))
	defer func() {
		_ = n.Close()
	}()
	wait := func(want string) {
		for n.DesktopStatus().Transit != want {
			if ctx.Err() != nil {
				t.Fatal("status did not refresh", want, n.DesktopStatus().Transit)
			}
			time.Sleep(time.Millisecond)
		}
	}
	wait("setup_required")
	mustInference(t, n.Keys.Install(nil, "", "plain", "", "", true))
	mustInference(t, n.Personal.Create("Fixture", []byte("test only")))
	_, release, err := n.beginDesktopSession(ctx, os.Getpid(), func(string) string {
		return `"Allow this client"`
	})
	mustInference(t, err)
	defer release()
	wait("transit_disabled")
	pending, err := n.database.NeedsNetworkSelection(ctx)
	mustInference(t, err)
	if !pending {
		t.Fatal("changed grants during setup")
	}
}
