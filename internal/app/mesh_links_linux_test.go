//go:build linux && !android

// Measure authenticated recovery across disconnected virtual Ethernet segments.
// The coordinator is a GUI relay. Its client and worker have private network stacks.
package app

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

const linkLegacy = "192.0.2.6:40001"
const linkCurrent = "192.0.2.6:44571"
const linkBridge = "198.51.100.1:44572"

type linkSetup struct {
	User, Device, Bridge, Target, Endpoint string
	Access                                 persistence.Access
	Store                                  receiptStore
}
type linkNode struct {
	cmd      *exec.Cmd
	commands io.WriteCloser
	replies  *bufio.Scanner
}

func (n linkNode) exchange(t *testing.T, command string) {
	t.Helper()
	_, err := fmt.Fprintln(n.commands, command)
	mustInference(t, err)
	for n.replies.Scan() {
		if n.replies.Text() == "ack "+command {
			return
		}
		t.Log(n.replies.Text())
	}
	t.Fatal("namespace stopped before", command)
}
func linkIP(t *testing.T, args ...string) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "ip", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("private link setup: %v %s", err, out)
	}
}
func spawnLink(t *testing.T, ctx context.Context, role string, config linkSetup) linkNode {
	t.Helper()
	cmd := exec.CommandContext(ctx, "unshare", "--net", "--", os.Args[0], "-test.run=^TestMeshPrivateLinks$", "-test.v")
	cmd.Env = append(os.Environ(), "APPARAT_LINK_ROLE="+role, "TMPDIR="+t.TempDir())
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	mustInference(t, err)
	stdout, err := cmd.StdoutPipe()
	mustInference(t, err)
	mustInference(t, cmd.Start())
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	n := linkNode{cmd, stdin, bufio.NewScanner(stdout)}
	mustInference(t, json.NewEncoder(stdin).Encode(config))
	n.exchange(t, "ready")
	return n
}
func (n linkNode) pid() string {
	return strconv.Itoa(n.cmd.Process.Pid)
}

func TestMeshPrivateLinks(t *testing.T) {
	if os.Getenv("APPARAT_TEST_PRIVATE_LINKS") != "1" {
		t.Skip("requires private Linux network namespaces")
	}
	role := os.Getenv("APPARAT_LINK_ROLE")
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Second)
	defer cancel()
	if role == "" {
		cmd := exec.CommandContext(ctx, "unshare", "--user", "--map-root-user", "--net", "--", os.Args[0], "-test.run=^TestMeshPrivateLinks$", "-test.v")
		cmd.Env = append(os.Environ(), "APPARAT_LINK_ROLE=bridge")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated mesh: %v %s", err, out)
		}
		t.Log(string(out))
		return
	}
	devices, err := net.Interfaces()
	mustInference(t, err)
	if len(devices) != 1 || devices[0].Name != "lo" {
		t.Fatal("expected empty private network")
	}
	linkIP(t, "link", "set", "lo", "up")
	if role != "bridge" {
		serveLink(t, ctx, role)
		return
	}
	setup := linkSetup{User: t.TempDir(), Device: t.TempDir(), Endpoint: linkLegacy}
	user := identity.NewPersonal(setup.User)
	mustInference(t, user.Create("Fixture", []byte("test password")))
	device := identity.NewSession(setup.Device)
	mustInference(t, device.Install(nil, "", "plain", "", "", true))
	provider := newPriorityProvider(t, "fixture", "chosen")
	worker := workerFixture(t, user, device, provider.port)
	relay := workerFixture(t, user, device, provider.port)
	worker.stop()
	worker.p.keys.Lock()
	mustInference(t, worker.p.db.Close())
	setup.Store, setup.Access = worker.store, worker.c.Access
	setup.Bridge, setup.Target = relay.peer.ID, worker.peer.ID
	b := &Runtime{Keys: relay.p.keys, Personal: user, database: relay.p.db}
	mustInference(t, b.database.SaveWorkerAccess(ctx, "target", linkLegacy, setup.Target, setup.Access))
	mustInference(t, b.database.RememberGUIPeer(ctx, user.Fingerprint(), domain.PoolDevice{ID: setup.Access.Device, Host: "client", OS: "linux"}))
	connect := func(n linkNode, name, addr string) {
		linkIP(t, "link", "add", name, "type", "veth", "peer", "name", "edge", "netns", n.pid())
		linkIP(t, "addr", "add", addr, "dev", name)
		linkIP(t, "link", "set", name, "up")
		n.exchange(t, "online")
	}
	client := spawnLink(t, ctx, "client", setup)
	connect(client, "wan", "198.51.100.1/30")
	listener, err := net.Listen("tcp", linkBridge)
	mustInference(t, err)
	go b.acceptMesh(ctx, listener)
	start := func() linkNode {
		// Peer namespace cleanup may lag process exit. Reuse the name only
		// after the kernel has removed the previous veth and its connected route.
		deadline := time.Now().Add(3 * time.Second)
		for {
			_, err := net.InterfaceByName("workers")
			if err != nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("worker link survived namespace teardown")
			}
			time.Sleep(10 * time.Millisecond)
		}
		n := spawnLink(t, ctx, "worker", setup)
		connect(n, "workers", "192.0.2.5/30")
		return n
	}
	old := start()
	readLink(t, ctx, b, setup, "legacy direct")
	client.exchange(t, "absent")
	old.exchange(t, "stop")
	for old.replies.Scan() {
	}
	mustInference(t, old.cmd.Wait())
	client.exchange(t, "absent")
	setup.Endpoint = linkCurrent
	current := start()
	client.exchange(t, "routed")
	client.exchange(t, "watch")
	killed := time.Now()
	mustInference(t, current.cmd.Process.Kill())
	if current.cmd.Wait() == nil {
		t.Fatal("worker did not terminate")
	}
	client.exchange(t, "lost")
	fmt.Println("worker loss observed", time.Since(killed))
	client.exchange(t, "absent")
	current = start()
	client.exchange(t, "routed")
	linkIP(t, "link", "add", "local", "type", "veth", "peer", "name", "return", "netns", current.pid())
	linkIP(t, "link", "set", "local", "netns", client.pid())
	current.exchange(t, "lan")
	client.exchange(t, "direct")
	mustInference(t, listener.Close())
	client.exchange(t, "direct")
	client.exchange(t, "watch")
	client.exchange(t, "stop")
	current.exchange(t, "stop")
}

func serveLink(t *testing.T, ctx context.Context, role string) {
	commands := bufio.NewScanner(os.Stdin)
	if !commands.Scan() {
		t.Fatal("missing fixture")
	}
	var setup linkSetup
	mustInference(t, json.Unmarshal(commands.Bytes(), &setup))
	var n Runtime
	var lost <-chan error
	lan := false
	for commands.Scan() {
		cmd := commands.Text()
		switch cmd {
		case "ready":
		case "online":
			if role == "worker" {
				linkIP(t, "addr", "add", "192.0.2.6/30", "dev", "edge")
				linkIP(t, "link", "set", "edge", "up")
				setup.Store.Port = newPriorityProvider(t, "fixture", "chosen").port
				p := setup.Store.reopen(t)
				l, err := net.Listen("tcp", setup.Endpoint)
				mustInference(t, err)
				server := httpapi.ServeWorkerListener(l, t.TempDir(), p.db, p.keys, httpapi.WorkerSurface{Inventory: p.inventory, Inference: p})
				defer func() {
					mustInference(t, server.Close())
				}()
			} else {
				linkIP(t, "addr", "add", "198.51.100.2/30", "dev", "edge")
				linkIP(t, "link", "set", "edge", "up")
				n.Personal = identity.NewPersonal(setup.User)
				mustInference(t, n.Personal.Unlock([]byte("test password")))
				n.Keys = identity.NewSession(setup.Device)
				mustInference(t, n.Keys.Unlock(""))
				db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "client.db"))
				mustInference(t, err)
				defer func() {
					_ = db.Close()
				}()
				mustInference(t, db.Migrate(ctx))
				n.database = db
				mustInference(t, db.SaveWorkerAccess(ctx, "target", linkLegacy, setup.Target, setup.Access))
				mustInference(t, db.RememberGUIPeer(ctx, n.Personal.Fingerprint(), domain.PoolDevice{ID: setup.Bridge, Host: "bridge", OS: "linux"}))
				n.mesh.fixture = map[string]string{setup.Bridge: linkBridge}
			}
		case "watch":
			lost = watchLink(t, ctx, &n)
			// Exclude delayed TCP acknowledgements after the first signal.
			time.Sleep(300 * time.Millisecond)
			before := linkTraffic(t)
			select {
			case <-lost:
				t.Fatal("quiet subscription closed")
			case <-time.After(5 * time.Second):
			}
			delta := linkTraffic(t).since(before)
			fmt.Println("idle 5s direct", lan, delta)
			if delta.opens != 0 || delta.in+delta.out > 4 {
				t.Fatal("unexpected idle TCP activity")
			}
		case "lost":
			select {
			case <-lost:
			case <-time.After(6 * time.Second):
				t.Fatal("worker exit did not interrupt the stream")
			}
		case "lan":
			linkIP(t, "addr", "add", "203.0.113.1/30", "dev", "return")
			linkIP(t, "link", "set", "return", "up")
		case "direct", "routed", "absent":
			if cmd == "direct" && !lan {
				lan = true
				linkIP(t, "addr", "add", "203.0.113.2/30", "dev", "local")
				linkIP(t, "link", "set", "local", "up")
				linkIP(t, "route", "add", "192.0.2.6/32", "via", "203.0.113.1")
			}
			readLink(t, ctx, &n, setup, cmd)
		case "stop":
			fmt.Println("ack stop")
			return
		default:
			t.Fatal("unknown command")
		}
		fmt.Println("ack " + cmd)
	}
}
func readLink(t *testing.T, ctx context.Context, n *Runtime, setup linkSetup, mode string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if mode == "routed" || mode == "absent" {
		c, err := net.DialTimeout("tcp", linkCurrent, time.Second)
		if err == nil {
			_ = c.Close()
			t.Fatal("unexpected direct path")
		}
	}
	saved := func() domain.ClusterDevice {
		rows, err := n.WorkerDirectory(ctx)
		mustInference(t, err)
		if len(rows) != 1 || rows[0].Fingerprint != setup.Target {
			t.Fatal("registration changed")
		}
		return rows[0]
	}
	before := saved()
	base := linkTraffic(t)
	started := time.Now()
	client, err := n.openSavedWorker(ctx, before)
	if mode == "absent" {
		if err == nil || saved().Address != linkLegacy {
			t.Fatal("missing route changed registration")
		}
		return
	}
	mustInference(t, err)
	access, err := client.WhoAmI(ctx)
	mustInference(t, err)
	elapsed := time.Since(started)
	logged := linkTraffic(t)
	if client.Worker != setup.Target || access.Device != identity.Fingerprint(n.Keys.Public()) || access.User != setup.Access.User {
		t.Fatal("incorrect worker or caller")
	}
	_, err = client.Inventory(ctx)
	mustInference(t, err)
	status, err := client.Inference(ctx, domain.InferenceCommand{Operation: "status"})
	mustInference(t, err)
	if status.Protocol != 2 {
		t.Fatal("missing negotiated status")
	}
	after := saved()
	if mode == "routed" {
		if after.LoginRelays != 1 || after.Path != "Apparat mesh" || after.Address != linkLegacy {
			t.Fatal("missing authenticated relay evidence")
		}
	} else if after.LoginRelays != 0 || after.Path != "saved address" || mode == "direct" && after.Address != linkCurrent {
		t.Fatal("incorrect direct recovery")
	}
	refresh := linkTraffic(t).since(logged)
	fmt.Println(mode, elapsed, "login", logged.since(base), "refresh", refresh)
	if refresh.opens != 2 {
		t.Fatal("unexpected TCP opens for inventory and status")
	}
}

func watchLink(t *testing.T, ctx context.Context, n *Runtime) <-chan error {
	t.Helper()
	workers, err := n.WorkerDirectory(ctx)
	mustInference(t, err)
	client, err := n.openSavedWorker(ctx, workers[0])
	mustInference(t, err)
	started := make(chan bool, 1)
	done := make(chan error, 1)
	go func() {
		done <- client.WatchInference(ctx, func() {
			select {
			case started <- true:
			default:
			}
		})
	}()
	select {
	case <-started:
	case <-done:
		t.Fatal("watch stopped before an event")
	case <-time.After(6 * time.Second):
		t.Fatal("no routed event")
	}
	return done
}

// The client namespace contains only this test. Count active TCP opens,
// including refused ports, and segments in both directions without payloads.
type linkCounts struct{ opens, in, out int64 }

func (c linkCounts) since(b linkCounts) linkCounts {
	return linkCounts{c.opens - b.opens, c.in - b.in, c.out - b.out}
}
func linkTraffic(t *testing.T) linkCounts {
	t.Helper()
	data, err := os.ReadFile("/proc/net/snmp")
	mustInference(t, err)
	var header []string
	for line := range strings.Lines(string(data)) {
		if !strings.HasPrefix(line, "Tcp:") {
			continue
		}
		fields := strings.Fields(line)
		if header == nil {
			header = fields
			continue
		}
		if len(fields) != len(header) {
			t.Fatal("TCP field count changed")
		}
		value := func(name string) int64 {
			for i, key := range header {
				if key == name {
					v, err := strconv.ParseInt(fields[i], 10, 64)
					mustInference(t, err)
					return v
				}
			}
			t.Fatal("missing TCP counter", name)
			return 0
		}
		return linkCounts{value("ActiveOpens"), value("InSegs"), value("OutSegs")}
	}
	t.Fatal("TCP counters unavailable")
	return linkCounts{}
}
