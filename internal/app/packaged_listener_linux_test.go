// Check fresh mobile runtime socket ownership without inspecting other apps.
// A separate process hosts a pinned worker so client counts include loopback.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

// Count listening streams and bound IP datagrams without a remote peer.
// A descriptor can disappear between listing the directory and querying it.
func checkClientSockets(t *testing.T, streams, datagrams int) {
	t.Helper()
	fds, err := os.ReadDir("/proc/self/fd")
	mustInference(t, err)
	listeners, bound := 0, 0
	for _, entry := range fds {
		fd, err := strconv.Atoi(entry.Name())
		mustInference(t, err)
		listening, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_ACCEPTCONN)
		if errors.Is(err, syscall.ENOTSOCK) || errors.Is(err, syscall.EBADF) {
			continue
		}
		mustInference(t, err)
		if listening != 0 {
			listeners++
			continue
		}
		kind, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_TYPE)
		if errors.Is(err, syscall.EBADF) || errors.Is(err, syscall.ENOTSOCK) {
			continue
		}
		mustInference(t, err)
		if kind != syscall.SOCK_DGRAM {
			continue
		}
		_, err = syscall.Getpeername(fd)
		if err == nil || errors.Is(err, syscall.EBADF) {
			continue
		}
		if !errors.Is(err, syscall.ENOTCONN) {
			t.Fatal(err)
		}
		local, err := syscall.Getsockname(fd)
		if errors.Is(err, syscall.EBADF) {
			continue
		}
		mustInference(t, err)
		switch a := local.(type) {
		case *syscall.SockaddrInet4:
			if a.Port != 0 {
				bound++
			}
		case *syscall.SockaddrInet6:
			if a.Port != 0 {
				bound++
			}
		}
	}
	if listeners != streams || bound != datagrams {
		t.Fatalf("listening streams and bound datagrams: got %d/%d, want %d/%d", listeners, bound, streams, datagrams)
	}
}

func serveClientProbe(t *testing.T, user string) {
	ctx := t.Context()
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "worker.db"))
	mustInference(t, err)
	defer func() {
		_ = db.Close()
	}()
	mustInference(t, db.Migrate(ctx))
	keys := fixtureDevice(t)
	pin := identity.Fingerprint(keys.Public())
	mustInference(t, db.ConfirmOwner(ctx, pin, user))
	provider := newPriorityProvider(t, "fixture", "chosen")
	monitor := inventory.New(provider.port, db.SaveOllamaPort, db.CPUBaseline)
	_, err = monitor.Refresh(ctx, provider.port)
	mustInference(t, err)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	mustInference(t, err)
	server := httpapi.ServeWorkerListener(listener, t.TempDir(), db, keys, httpapi.WorkerSurface{Inventory: monitor})
	defer func() {
		_ = server.Close()
	}()
	peer := domain.InferencePeer{ID: pin, Address: listener.Addr().String()}
	mustInference(t, json.NewEncoder(os.Stdout).Encode(peer))
	_, err = io.Copy(io.Discard, os.Stdin)
	mustInference(t, err)
}

func clientProbeWorker(t *testing.T, user string) domain.InferencePeer {
	exe, err := os.Executable()
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestPackagedClientSockets$")
	cmd.Env = append(os.Environ(), "APPARAT_TEST_SOCKET_OWNER="+user)
	in, err := cmd.StdinPipe()
	mustInference(t, err)
	out, err := cmd.StdoutPipe()
	mustInference(t, err)
	mustInference(t, cmd.Start())
	t.Cleanup(func() {
		_ = in.Close()
		mustInference(t, cmd.Wait())
	})
	var peer domain.InferencePeer
	mustInference(t, json.NewDecoder(out).Decode(&peer))
	return peer
}

// Sample beyond the immediate callback while the observers start or drain.
func sampleClientSockets(t *testing.T) {
	t.Helper()
	for range 5 {
		checkClientSockets(t, 0, 0)
		time.Sleep(40 * time.Millisecond)
	}
}

func TestPackagedClientSockets(t *testing.T) {
	user := os.Getenv("APPARAT_TEST_SOCKET_OWNER")
	if user != "" {
		serveClientProbe(t, user)
		return
	}
	ctx := t.Context()
	checkClientSockets(t, 0, 0)
	for _, address := range []string{"127.0.0.1:0", "[::1]:0"} {
		control, err := net.Listen("tcp", address)
		if address == "[::1]:0" && (errors.Is(err, syscall.EAFNOSUPPORT) || errors.Is(err, syscall.EADDRNOTAVAIL)) {
			t.Log("no IPv6 loopback control")
			continue
		}
		mustInference(t, err)
		packet, err := net.ListenPacket("udp", address)
		mustInference(t, err)
		checkClientSockets(t, 1, 1)
		mustInference(t, packet.Close())
		mustInference(t, control.Close())
	}
	root := t.TempDir()
	env := map[string]string{"APPARAT_ANDROID_FILES_DIR": root, "XDG_DATA_HOME": root}
	cfg, err := config.Load(config.Options{Env: env, DefaultMode: config.ModeGUI, BinaryName: "apparat"})
	mustInference(t, err)
	cfg.Demo = true
	cfg.OutboundOnly = runtime.GOOS == "linux"
	var owner PackagedOwner
	defer func() {
		_ = owner.Shutdown()
	}()
	var peer domain.InferencePeer
	for cycle := range 2 {
		n, err := owner.Attach(cfg, func(n *Runtime) {
			n.SetDisplayActive(false)
		})
		mustInference(t, err)
		checkClientSockets(t, 0, 0)
		password := []byte("temporary password")
		if cycle == 0 {
			mustInference(t, n.Keys.Install(nil, "", "plain", "", "", true))
			mustInference(t, n.Keys.SetHostname("mobile-fixture"))
			mustInference(t, n.Personal.Create("Owner", password))
			peer = clientProbeWorker(t, n.Personal.Fingerprint())
			client, err := httpapi.OpenWorker(ctx, peer.Address, peer.ID, n.Personal, n.Keys)
			mustInference(t, err)
			mustInference(t, n.database.SaveWorkerAccess(ctx, "fixture", peer.Address, peer.ID, client.Access))
		} else {
			mustInference(t, n.Keys.Unlock(""))
			_, err = httpapi.OpenWorker(ctx, peer.Address, peer.ID, n.Personal, n.Keys)
			if err == nil {
				t.Fatal("restarted client signed in before personal unlock")
			}
			sampleClientSockets(t)
			mustInference(t, n.Personal.Unlock(password))
		}
		for pass := range 2 {
			n.SetDisplayActive(true)
			workers, err := n.KnownWorkers(ctx)
			mustInference(t, err)
			if len(workers) != 1 {
				t.Fatal("expected only the disposable peer")
			}
			client, err := n.openSavedWorker(ctx, workers[0])
			mustInference(t, err)
			report, err := client.Inventory(ctx)
			mustInference(t, err)
			if client.Worker != peer.ID || !report.Fresh(time.Now()) || len(report.Models) != 1 || report.Models[0].Digest != "chosen" {
				t.Fatal("missing pinned outbound inventory")
			}
			sampleClientSockets(t)
			n.SetDisplayActive(false)
			sampleClientSockets(t)
			t.Log("owner cycle", cycle, "foreground pass", pass, "fresh pinned inventory, no listeners")
		}
		mustInference(t, owner.Shutdown())
		checkClientSockets(t, 0, 0)
	}
}
