// Exercises two device-bound clients and a reopened worker database and listener.
// The second client enters Cluster using the ordinary background discovery path.
package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestInventoryRestoredAcrossDevices(t *testing.T) {
	ctx := t.Context()
	meta := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = fmt.Fprint(w, `{"version":"fixture"}`)
		case "/api/tags":
			_, _ = fmt.Fprint(w, `{"models":[{"name":"shared","digest":"abc","size":100}]}`)
		case "/api/ps":
			_, _ = fmt.Fprint(w, `{"models":[]}`)
		case "/api/show":
			_, _ = fmt.Fprint(w, `{"capabilities":["completion"]}`)
		default:
			t.Error("unexpected metadata request", r.URL.Path)
		}
	}))
	defer meta.Close()
	port := meta.Listener.Addr().(*net.TCPAddr).Port
	root := t.TempDir()
	key := fixtureDevice(t)
	pin := identity.Fingerprint(key.Public())
	actor := fixtureActor(t, "Owner")
	open := func() (*persistence.DB, *inventory.Monitor, *httpapi.Server, string) {
		db, err := persistence.Open(ctx, filepath.Join(root, "worker.db"))
		requireWorkspaceOK(t, err)
		requireWorkspaceOK(t, db.Migrate(ctx))
		saved, err := db.OllamaPort(ctx)
		requireWorkspaceOK(t, err)
		monitor := inventory.New(saved, db.SaveOllamaPort, db.CPUBaseline)
		l, err := net.Listen("tcp", "127.0.0.1:0")
		requireWorkspaceOK(t, err)
		server := httpapi.ServeWorkerListener(l, root, db, key, httpapi.WorkerSurface{Inventory: monitor})
		return db, monitor, server, l.Addr().String()
	}
	db, _, server, addr := open()
	requireWorkspaceOK(t, db.ConfirmOwner(ctx, pin, actor.person.Fingerprint()))
	first, err := httpapi.OpenWorker(ctx, addr, pin, actor.person, actor.device)
	requireWorkspaceOK(t, err)
	firstID := identity.Fingerprint(actor.device.Public())
	_, err = first.MemberHardware(ctx, domain.HardwareCapacity{Threads: 24})
	requireWorkspaceOK(t, err)
	_, err = first.TryOllama(ctx, port)
	requireWorkspaceOK(t, err)
	requireWorkspaceOK(t, server.Close())
	requireWorkspaceOK(t, db.Close())

	db, monitor, server, addr := open()
	defer func() {
		_ = db.Close()
	}()
	defer func() {
		if server != nil {
			_ = server.Close()
		}
	}()
	if !monitor.Snapshot().Configured || monitor.Snapshot().Port != port {
		t.Fatal("lost saved port before first probe")
	}
	_, err = monitor.Refresh(ctx, 0)
	requireWorkspaceOK(t, err)
	secondDB, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "client.db"))
	requireWorkspaceOK(t, err)
	defer func() {
		_ = secondDB.Close()
	}()
	requireWorkspaceOK(t, secondDB.Migrate(ctx))
	second := &Runtime{database: secondDB, Personal: actor.person, Keys: fixtureDevice(t), inventoryHint: make(chan struct{}, 1)}
	var endpoint atomic.Value
	endpoint.Store(addr)
	second.ResolveSaved = func(context.Context, string, string) (string, error) {
		return endpoint.Load().(string), nil
	}
	poll, cancel := context.WithCancel(ctx)
	second.discoveryWorkers.Go(func() {
		second.refreshInventoryPeers(poll)
	})
	defer func() {
		cancel()
		second.discoveryWorkers.Wait()
	}()
	secondClient, err := httpapi.OpenWorker(ctx, addr, pin, actor.person, second.Keys)
	requireWorkspaceOK(t, err)
	reports, err := secondClient.MemberHardware(ctx, domain.HardwareCapacity{Threads: 8})
	requireWorkspaceOK(t, err)
	if reports[firstID].Threads != 24 || reports[secondClient.Access.Device].Threads != 8 {
		t.Fatal("paired device capacities missing after restart", reports)
	}
	requireWorkspaceOK(t, secondDB.SaveWorkerAccess(ctx, "worker", addr, pin, secondClient.Access))
	second.RequestSync()
	heard := int64(0)
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		rows, err := second.KnownWorkers(ctx)
		requireWorkspaceOK(t, err)
		if len(rows) == 1 && rows[0].Inventory != nil {
			v := rows[0].Inventory
			if rows[0].Hardware[firstID].Threads == 24 && rows[0].Hardware[pin].Threads > 0 && v.Configured && v.Port == port && v.HasText(time.Now()) && v.Models[0].Name == "shared" {
				heard = v.LastContact
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if heard == 0 {
		t.Fatal("second device failed to discover the configured worker on entry")
	}
	requireWorkspaceOK(t, server.Close())
	server = nil
	second.RequestSync()
	offline := false
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		rows, e := second.KnownWorkers(ctx)
		requireWorkspaceOK(t, e)
		v := rows[0].Inventory
		if v != nil && v.Retrying && v.LastContact >= heard && v.ReportedText() && !v.HasText(time.Now()) {
			disk, e := secondDB.KnownWorkers(ctx, actor.person.Fingerprint())
			requireWorkspaceOK(t, e)
			if disk[0].Inventory == nil || !disk[0].Inventory.ReportedText() {
				t.Fatal("lost stored service advertisement")
			}
			offline = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !offline {
		t.Fatal("lost service listing or contact time on disconnect")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	requireWorkspaceOK(t, err)
	server = httpapi.ServeWorkerListener(listener, root, db, key, httpapi.WorkerSurface{Inventory: monitor})
	endpoint.Store(listener.Addr().String())
	second.RequestSync()
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		rows, e := second.KnownWorkers(ctx)
		requireWorkspaceOK(t, e)
		if rows[0].Inventory != nil && !rows[0].Inventory.Retrying && rows[0].Address == listener.Addr().String() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("failed to reconnect to restarted worker on its new port")
}

// A narrower signed directory must take effect before the next hardware poll.
// Deliver an old administrator response again after the new view is installed.
func checkCapacityDemotion(t *testing.T, consoles []*Runtime, admin *httpapi.WorkerClient, row func(*Runtime) domain.ClusterDevice, demote func(), refresh func(*Runtime, bool)) {
	t.Helper()
	ctx := t.Context()
	pin, owner := admin.Worker, admin.Access.Device
	_, err := admin.MemberHardware(ctx, domain.HardwareCapacity{Threads: 24})
	mustInference(t, err)
	var late []func()
	for _, n := range consoles {
		client, err := n.workspaceClient(ctx, "worker-"+pin)
		mustInference(t, err)
		a := client.Access
		reports, err := client.MemberHardware(ctx, domain.HardwareCapacity{Threads: 8})
		mustInference(t, err)
		reports[pin] = domain.HardwareCapacity{Threads: 16}
		save := func() {
			mustInference(t, n.database.SaveHardware(ctx, pin, a, reports))
		}
		save()
		if row(n).Hardware[owner].Threads != 24 {
			t.Fatal("administrator did not receive the other user's report")
		}
		late = append(late, func() {
			check := func() {
				h := row(n).Hardware
				_, found := h[owner]
				if found {
					t.Error("demoted reader kept another user's capacity")
				}
				if h[pin].Threads != 16 || h[a.Device].Threads != 8 {
					t.Fatal("lost worker or reader report")
				}
			}
			check()
			save()
			check()
		})
	}
	demote()
	for i, n := range consoles {
		refresh(n, false)
		late[i]()
	}
}
