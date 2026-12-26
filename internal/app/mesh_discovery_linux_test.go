//go:build linux && !android

// Verify an explicitly selected physical worker through saved-name discovery.
// Exercise changed endpoints separately on isolated network links.
// Restrict the physical TLS probe to the independently approved endpoint. Never log pins.
package app

import (
	"context"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestMeshPhysicalDiscovery(t *testing.T) {
	host := os.Getenv("APPARAT_TEST_WORKER_NAME")
	if host == "" {
		t.Skip("physical worker not selected")
	}
	expected := os.Getenv("APPARAT_TEST_WORKER_ADDRESS")
	target, err := netip.ParseAddrPort(expected)
	pin := os.Getenv("APPARAT_TEST_WORKER_PIN")
	if err != nil || !target.Addr().Is4() || !target.Addr().IsPrivate() || target.Port() == 0 || len(pin) != 43 {
		t.Fatal("supply a private IPv4 endpoint and independent worker fingerprint")
	}
	previous := os.Getenv("APPARAT_TEST_PREVIOUS_ADDRESS")
	if previous == "" {
		previous = expected
	}
	device := os.Getenv("APPARAT_TEST_WORKER_LOOKUP")
	timeout := 12 * time.Second
	if device == "hostname" {
		timeout = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	if device != "" && previous != expected {
		t.Fatal("previous address applies to saved discovery only")
	}
	start := time.Now()
	var found string
	switch device {
	case "":
		found, err = discovery.ResolveSaved(ctx, host, previous)
	case "hostname":
		if !domain.ValidDeviceName(host) {
			t.Fatal("invalid host label")
		}
		if !slices.Contains(workerNameAddresses(ctx, host), expected) {
			t.Fatal("approved address absent from hostname candidates")
		}
		found = expected
	default:
		found, err = discovery.ResolveWorker(ctx, device, host)
	}
	if err != nil {
		t.Fatal(err)
	}
	if found != expected {
		t.Fatal("unexpected discovery result, no connection attempted")
	}
	resolved := time.Now()
	observed, err := httpapi.ProbeWorker(ctx, found)
	if err != nil {
		t.Fatal("worker TLS verification failed")
	}
	if observed != pin {
		t.Fatal("worker identity changed")
	}
	t.Logf("saved address changed=%t discovery=%v TLS=%v", previous != found, resolved.Sub(start), time.Since(resolved))
}

// TestMeshPrivateLinks restarts the same worker on a different isolated LAN.
const movedWorker = "10.213.57.6:44571"

func startLinkWorker(t *testing.T, ctx context.Context, setup linkSetup) *inferencePool {
	linkIP(t, "addr", "add", strings.Split(setup.Endpoint, ":")[0]+"/30", "dev", "edge")
	linkIP(t, "link", "set", "edge", "up")
	setup.Store.Port = newPriorityProvider(t, "fixture", "chosen").port
	p := setup.Store.reopen(t)
	if setup.Endpoint == movedWorker {
		mustInference(t, p.db.RegisterProject(ctx, domain.Project{ID: "remote-after-move", Name: "New checkout", Location: t.TempDir()}))
	}
	return p
}

// Namespace teardown can outlive its child. Wait for the old route to go away.
func waitLinkRemoval(t *testing.T, name string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		_, err := net.InterfaceByName(name)
		if err != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("private link survived namespace teardown")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func finishLink(t *testing.T, n linkNode) {
	t.Helper()
	n.exchange(t, "stop")
	for n.replies.Scan() {
	}
	mustInference(t, n.cmd.Wait())
}

func coldLinkRelay(t *testing.T, ctx context.Context, setup linkSetup, store receiptStore, owner *identity.Personal, client linkNode) {
	t.Helper()
	path, _ := windowFixture(t)
	seed := openWindow(t, path)
	keys := identity.NewSession(store.Keys)
	mustInference(t, keys.Unlock(""))
	profile, binding, err := owner.Credentials(keys.Public())
	mustInference(t, err)
	mustInference(t, seed.database.RememberDevice(ctx, profile, binding))
	mustInference(t, seed.database.SaveWorkerAccess(ctx, "target", linkLegacy, setup.Target, setup.Access))
	mustInference(t, seed.database.RememberGUIPeer(ctx, owner.Fingerprint(), domain.PoolDevice{ID: setup.Access.Device, Host: "client", OS: "linux"}))
	mustInference(t, seed.database.Close())
	relay := openWindow(t, path)
	relay.Keys = keys
	relay.Personal = identity.NewPersonal(setup.User)
	relay.config.DesktopService = true
	checkColdBoundaries(t, ctx, setup, relay)
	relay.workerNameLookup = func(_ context.Context, host string) []string {
		if host != "target" {
			t.Error("unexpected hostname")
			return nil
		}
		return []string{movedWorker}
	}
	listener, err := net.Listen("tcp", linkBridge)
	mustInference(t, err)
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		relay.acceptMesh(run, listener)
	}()
	defer func() {
		cancel()
		<-done
	}()
	client.exchange(t, "cold")
	if relay.Personal.Fingerprint() != "" || relay.meshDirectory(ctx, setup.Access.Cluster).workers[setup.Target] != linkLegacy {
		t.Fatal("transit unlocked the owner or persisted an unapproved endpoint")
	}
}

func coldLinkRead(t *testing.T, ctx context.Context, setup linkSetup, n *Runtime) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", movedWorker, time.Second)
	if err == nil {
		_ = conn.Close()
		t.Fatal("reachable directly")
	}
	rows, err := n.WorkerDirectory(ctx)
	mustInference(t, err)
	if len(rows) != 1 || rows[0].Address != linkLegacy || rows[0].Fingerprint != setup.Target || len(n.mesh.routes) != 0 {
		t.Fatal("expected cold client with original registration")
	}
	client, err := n.openSavedWorker(ctx, rows[0])
	mustInference(t, err)
	who, err := client.WhoAmI(ctx)
	mustInference(t, err)
	projects, err := client.RemoteProjects(ctx)
	mustInference(t, err)
	if who.Device != setup.Access.Device || client.Worker != setup.Target || len(projects) != 1 || projects[0].ID != "remote-after-move" {
		t.Fatal("missing fresh project or original caller")
	}
	readLink(t, ctx, n, setup, "routed")
}

func checkColdBoundaries(t *testing.T, ctx context.Context, setup linkSetup, relay *Runtime) {
	t.Helper()
	q := meshRequest{Cluster: setup.Access.Cluster, Target: setup.Target}
	d := relay.meshDirectory(ctx, q.Cluster)
	if d.workers[q.Target] != linkLegacy || d.user != setup.Access.User {
		t.Fatal("missing locked relay registration")
	}
	refuse := func(directory meshDirectory) {
		t.Helper()
		conn := relay.movedTransitWorker(ctx, q, directory, &net.Dialer{})
		if conn != nil {
			_ = conn.Close()
			t.Fatal("unexpected forwarding")
		}
	}
	relay.workerNameLookup = func(context.Context, string) []string {
		t.Fatal("dedicated grant attempted lookup")
		return nil
	}
	dedicated := d
	dedicated.allowed = map[string][]string{q.Target: {setup.Access.Device}}
	refuse(dedicated)
	const wrong = "10.213.57.5:44571"
	l, err := net.Listen("tcp", wrong)
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(l, t.TempDir(), relay.database, relay.Keys)
	defer func() {
		mustInference(t, server.Close())
	}()
	pin, err := httpapi.ProbeWorker(ctx, wrong)
	mustInference(t, err)
	if pin != setup.Bridge || pin == setup.Target {
		t.Fatal("wrong identity fixture invalid")
	}
	relay.workerNameLookup = func(context.Context, string) []string {
		return []string{wrong, "127.0.0.1:44571", "10.213.57.6:44572", "192.0.2.7:44571", movedWorker}
	}
	refuse(d)
	relay.workerNameLookup = func(context.Context, string) []string {
		mustInference(t, relay.database.SaveWorkerAccess(ctx, "changed", linkLegacy, setup.Target, setup.Access))
		return []string{movedWorker}
	}
	refuse(d)
	mustInference(t, relay.database.SaveWorkerAccess(ctx, "target", linkLegacy, setup.Target, setup.Access))
}

func TestPrivateWorkerCandidate(t *testing.T) {
	const old = "10.213.57.9:40001"
	for _, addr := range []string{movedWorker, "[fd01::2]:44571"} {
		if !privateWorkerCandidate(addr, old) {
			t.Errorf("refused private candidate %s", addr)
		}
	}
	for _, addr := range []string{
		"target:44571", "192.0.2.6:44571", "10.213.57.6:40001", "127.0.0.1:44571",
		"10.213.57.9:44571", "[::ffff:10.213.57.9]:44571", "[fd01::2%edge]:44571",
		"[::1]:44571", "[fe80::1]:44571", "169.254.1.1:44571", "100.64.0.1:44571",
	} {
		if privateWorkerCandidate(addr, old) {
			t.Errorf("accepted invalid candidate %s", addr)
		}
	}
}
