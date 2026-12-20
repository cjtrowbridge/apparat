// Verify a locked person can coexist with a separately authenticated relay.
// All peers, key material, listeners and worker data are isolated test fixtures.
package app

import (
	"context"
	"net"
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
		exerciseDesktopRelay(t, false)
	})
	t.Run("workerDirectory", func(t *testing.T) {
		exerciseDesktopRelay(t, true)
	})
}

func exerciseDesktopRelay(t *testing.T, synced bool) {
	ctx := t.Context()
	dir := t.TempDir()
	user := identity.NewPersonal(dir)
	mustInference(t, user.Create("Test", []byte("fixture password")))
	key := identity.NewSession(t.TempDir())
	mustInference(t, key.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	requester := workerFixture(t, user, key, provider.port)
	destination := workerFixture(t, user, key, provider.port)
	relayKey := identity.NewSession(t.TempDir())
	mustInference(t, relayKey.Install(nil, "", "plain", "", "", true))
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
	// The requester loses the only usable path after the commit.
	relay.Keys.Lock()
	provider.release()
	if !destination.p.dispatchNext(ctx) || provider.calls.Load() != 1 {
		t.Fatal("accepted work failed or was duplicated during route loss")
	}
	resultRequest := domain.InferenceCommand{Operation: "result", ID: jobID}
	_, err = client.Inference(ctx, resultRequest)
	if err == nil {
		t.Fatal("locked device continued forwarding")
	}
	mustInference(t, relay.Keys.Unlock(""))
	result, err := client.Inference(ctx, resultRequest)
	mustInference(t, err)
	if result.State != "finished" || result.Output == nil || provider.calls.Load() != 1 || relay.Personal.Fingerprint() != "" {
		t.Fatal("relay recovery changed the result, job count or personal lock")
	}
	if synced {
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
