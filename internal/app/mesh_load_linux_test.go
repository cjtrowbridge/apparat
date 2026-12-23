//go:build linux && !android

// Measure bounded owner reads and terminal fan-out through real loopback relays.
// All registrations, files, terminal sessions and identities belong to the test.
package app

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

type rosterVersionFixture struct {
	httpapi.InferenceAPI
	peer    domain.InferencePeer
	version atomic.Int32
	updates atomic.Int32
}

func (f *rosterVersionFixture) InferenceUser(ctx context.Context, a persistence.Access, q domain.InferenceCommand) (domain.InferenceReply, error) {
	if len(q.Roster.Peers) != 0 {
		f.updates.Add(1)
	}
	r := domain.InferenceRoster{Cluster: a.Cluster, Peers: []domain.InferencePeer{f.peer}}
	return domain.InferenceReply{Protocol: int(f.version.Load()), Roster: r, Status: domain.InferenceStatus{Host: "candidate"}}, nil
}

func TestMeshRosterCompatibility(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	owner := workerFixture(t, actor.person, actor.device, port)
	n, _ := routeFixtureClients(t, actor.person, actor.device, port, &owner)
	target := workerFixture(t, actor.person, actor.device, port)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	mustInference(t, err)
	f := &rosterVersionFixture{InferenceAPI: target.p, peer: target.peer}
	f.peer.Address = l.Addr().String()
	server := httpapi.ServeWorkerListener(l, target.p.runtime.config.ArtifactsDir, target.p.db, target.p.keys, httpapi.WorkerSurface{Inference: f, Inventory: target.p.inventory})
	t.Cleanup(func() {
		_ = server.Close()
	})
	ctx := t.Context()
	views := map[string]domain.InferenceRoster{owner.peer.ID: {Cluster: owner.c.Access.Cluster, Peers: []domain.InferencePeer{owner.peer, f.peer}}}
	f.version.Store(2)
	checkStaleRoster(t, n, owner, views)
	if f.updates.Load() != 0 {
		t.Fatal("delayed roster changed the new candidate")
	}
	for _, version := range []int32{3, 2} {
		f.version.Store(version)
		clients := map[string]*httpapi.WorkerClient{owner.peer.ID: owner.c}
		rows, err := n.WorkerDirectory(ctx)
		mustInference(t, err)
		n.beginWorkerReads().convergeMemberships(ctx, views, clients, rows)
		rows, err = n.WorkerDirectory(ctx)
		mustInference(t, err)
		if version == 3 && (clients[f.peer.ID] != nil || f.updates.Load() != 0 || len(rows) != 1) {
			t.Error("unsupported peer entered convergence", len(rows), f.updates.Load())
		}
		if version == 2 && (clients[f.peer.ID] == nil || f.updates.Load() != 1 || len(rows) != 2) {
			t.Error("compatible peer failed to join", len(rows), f.updates.Load())
		}
	}
}

func TestMeshStreamLimits(t *testing.T) {
	run := func(t *testing.T, exercise func(*testing.T, net.Conn, net.Conn, context.CancelFunc)) {
		synctest.Test(t, func(t *testing.T) {
			a, left := net.Pipe()
			right, b := net.Pipe()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			defer func() {
				_ = a.Close()
				_ = b.Close()
			}()
			done := make(chan struct{})
			go func() {
				defer close(done)
				pumpMesh(ctx, left, left, right, 2*time.Minute, func() bool {
					return true
				})
			}()
			exercise(t, a, b, cancel)
			synctest.Wait()
			select {
			case <-done:
			default:
				t.Error("stream remained open")
			}
		})
	}
	run(t, func(t *testing.T, a, b net.Conn, cancel context.CancelFunc) {
		for range 3 {
			time.Sleep(50 * time.Second)
			go func() {
				_, _ = b.Write([]byte{1})
			}()
			_, err := io.ReadFull(a, make([]byte, 1))
			mustInference(t, err)
			synctest.Wait()
		}
		time.Sleep(2 * time.Minute)
	})
	run(t, func(t *testing.T, a, b net.Conn, cancel context.CancelFunc) {
		for range 4 {
			time.Sleep(time.Minute)
			go func() {
				_, _ = a.Write([]byte{1})
			}()
			_, err := io.ReadFull(b, make([]byte, 1))
			mustInference(t, err)
			synctest.Wait()
		}
		time.Sleep(time.Minute)
	})
	run(t, func(t *testing.T, a, b net.Conn, cancel context.CancelFunc) {
		n, err := a.Write(make([]byte, 32<<10))
		mustInference(t, err)
		synctest.Wait()
		_ = a.SetWriteDeadline(time.Now().Add(time.Second))
		_, err = a.Write([]byte{1})
		if n != 32<<10 || !os.IsTimeout(err) {
			t.Error("blocked destination did not apply backpressure")
		}
		cancel()
	})
	run(t, func(t *testing.T, a, b net.Conn, cancel context.CancelFunc) {
		start := time.Now()
		go func() {
			buf := make([]byte, 32<<10)
			for {
				_, err := a.Write(buf)
				if err != nil {
					return
				}
			}
		}()
		count, err := io.Copy(io.Discard, b)
		mustInference(t, err)
		if count != 32<<20 || time.Since(start) != 4*time.Second-time.Second/32 {
			t.Error("forwarding limits", count, time.Since(start))
		}
	})
}

func TestMeshReplayCapacity(t *testing.T) {
	q := meshRequest{Version: 1, Cluster: "fixture", Target: "worker", Path: []string{"client"}, Nonce: strings.Repeat("a", 32), Expires: time.Now().Unix() + 10}
	m := meshState{seen: map[string]int64{}}
	invalid := q
	invalid.Nonce = strings.Repeat("x", 32)
	if m.admit(invalid, "client", "relay") {
		t.Fatal("non-hexadecimal nonce accepted")
	}
	invalid = q
	invalid.Path = []string{"", "client"}
	if m.admit(invalid, "client", "relay") {
		t.Fatal("empty path member accepted")
	}
	invalid = q
	invalid.Expires = time.Now().Unix()
	if m.admit(invalid, "client", "relay") {
		t.Fatal("expired request consumed a replay slot")
	}
	invalid = q
	invalid.Nonce = strings.ToUpper(q.Nonce)
	if !m.admit(invalid, "client", "relay") || m.admit(q, "client", "relay") {
		t.Fatal("nonce case changed replay identity")
	}
	clear(m.seen)
	for i := range 2048 {
		m.seen[fmt.Sprintf("%032x", i)] = q.Expires
	}
	if m.admit(q, "client", "relay") {
		t.Fatal("replay cache exceeded capacity")
	}
	m.seen[strings.Repeat("0", 32)] = time.Now().Unix() - 1
	if !m.admit(q, "client", "relay") || len(m.seen) != 2048 || m.admit(q, "client", "relay") {
		t.Fatal("expiration did not restore exactly one slot")
	}
}

func TestMeshWorkspaceLoad(t *testing.T) {
	n, _, owner, id, root, _ := meshWorkspace(t)
	ctx := t.Context()
	host, _, _ := strings.Cut(id, "/")
	for i := range 255 {
		name := fmt.Sprintf("fixture-%04d", i)
		mustInference(t, owner.p.db.RegisterProject(ctx, domain.Project{ID: name, Name: name, Location: filepath.Join(root, name)}))
	}
	seen := map[string]bool{}
	before := ""
	start := time.Now()
	for {
		rows, err := n.ProjectPage(ctx, host, before)
		mustInference(t, err)
		if len(rows) == 0 || len(rows) > 32 {
			t.Fatal("invalid page size", len(rows))
		}
		for _, row := range rows {
			if seen[row.ID] {
				t.Fatal("duplicate project")
			}
			seen[row.ID] = true
		}
		before = rows[len(rows)-1].NextCursor
		if before == "" {
			break
		}
	}
	if !seen[id] || len(seen) != 256 {
		t.Fatal("missing projects", len(seen))
	}
	t.Log("256 routed catalog entries", time.Since(start))
	git := func(args ...string) {
		t.Helper()
		flags := []string{"-C", root, "-c", "user.name=Fixture", "-c", "user.email=test@localhost", "-c", "commit.gpgSign=false", "-c", "core.hooksPath=/dev/null"}
		mustInference(t, exec.CommandContext(ctx, "git", append(flags, args...)...).Run())
	}
	git("init")
	for i := range 2048 {
		mustInference(t, os.WriteFile(filepath.Join(root, fmt.Sprintf("entry-%04d", i)), []byte("base"), 0600))
	}
	git("add", ".")
	git("commit", "-m", "fixture")
	mustInference(t, os.WriteFile(filepath.Join(root, "entry-2047"), []byte("edited"), 0600))
	start = time.Now()
	v, err := n.Workspace(ctx, domain.WorkspaceRequest{Action: "directory-status", Path: ".", ProjectID: id})
	mustInference(t, err)
	if len(v.Changes) != 1 || v.Changes[0].Path != "entry-2047" || v.Changes[0].Marker != "C" {
		t.Fatal("incorrect change set", len(v.Changes))
	}
	t.Log("routed status for 2048 files", time.Since(start))
}

func TestMeshTerminalFanout(t *testing.T) {
	requireMeshTerminal(t)
	n, primary, owner, id, _, dir := meshWorkspace(t)
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()
	call := func(action, arg string) {
		t.Helper()
		_, err := n.Workspace(ctx, domain.WorkspaceRequest{ProjectID: id, ID: session, Path: ".", Action: action, Argument: arg})
		mustInference(t, err)
	}
	call("terminal-start", "")
	backup := addBackupRelay(t, n, owner, n.Personal, dir)
	backup.Keys.Lock()
	const readers = 8
	ready := make(chan struct{}, readers)
	result := make(chan struct{}, readers)
	for range readers {
		wg.Go(func() {
			var first, final sync.Once
			_ = n.WatchDirectory(ctx, id, ".", session, func(v *domain.WorkspaceView) {
				if v == nil || v.AccessRevoked {
					return
				}
				first.Do(func() {
					ready <- struct{}{}
				})
				if strings.Contains(v.Report, "receipt-1") {
					final.Do(func() {
						result <- struct{}{}
					})
				}
			})
		})
	}
	wait := func(ch chan struct{}) {
		t.Helper()
		for i := range readers {
			select {
			case <-ch:
			case <-ctx.Done():
				t.Fatal("incomplete terminal fan-out", i)
			}
		}
	}
	wait(ready)
	primary.Keys.Lock()
	// Keep both routes unavailable for a full two-second authorization interval.
	time.Sleep(2500 * time.Millisecond)
	start := time.Now()
	// Use the owner's existing session to emit output while readers reconnect.
	_, project, _ := strings.Cut(id, "/")
	_, err = owner.p.runtime.serveWorkspace(ctx, owner.c.Access, domain.WorkspaceRequest{ProjectID: project, ID: session, Path: ".", Action: "terminal-input", Argument: "printf 'receipt-%d\\n' $((++seen))\r"})
	mustInference(t, err)
	mustInference(t, backup.Keys.Unlock(""))
	wait(result)
	t.Log("eight readers received output after primary lock", time.Since(start))
	call("terminal-stop", "")
}

type measuredMeshConn struct {
	net.Conn
	total *atomic.Int64
}

func (c measuredMeshConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.total.Add(int64(n))
	return n, err
}

func (c measuredMeshConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.total.Add(int64(n))
	return n, err
}

func TestMeshRefreshCost(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	target := workerFixture(t, actor.person, actor.device, port)
	n, _ := routeFixtureClients(t, actor.person, actor.device, port, &target)
	for _, route := range []string{"direct", "mesh"} {
		t.Run(route, func(t *testing.T) {
			ctx := t.Context()
			var attempts, total atomic.Int64
			dial := func(call context.Context, network, address string) (net.Conn, error) {
				attempts.Add(1)
				var c net.Conn
				var err error
				if route == "mesh" {
					c, err = n.meshDial(call, target.c.Access.Cluster, target.peer.ID)
				} else {
					c, err = new(net.Dialer).DialContext(call, network, address)
				}
				if err != nil {
					return nil, err
				}
				return measuredMeshConn{Conn: c, total: &total}, nil
			}
			start := time.Now()
			c, err := httpapi.OpenRoutedWorker(ctx, target.peer.Address, target.peer.ID, actor.person, actor.device, dial)
			mustInference(t, err)
			_, err = c.Inventory(ctx)
			mustInference(t, err)
			t.Log("login and first inventory", time.Since(start), "attempts", attempts.Load(), "inner bytes", total.Load())
			if attempts.Swap(0) != 3 {
				t.Fatal("unexpected login cost")
			}
			total.Store(0)
			_, err = c.Inventory(ctx)
			mustInference(t, err)
			reply, err := c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
			mustInference(t, err)
			t.Log("warm inventory and status", attempts.Load(), "inner bytes", total.Load())
			if attempts.Swap(0) != 2 || reply.Protocol != 2 {
				t.Fatal("unexpected refresh cost or incompatible worker")
			}
			watch, cancel := context.WithTimeout(ctx, 12*time.Second)
			defer cancel()
			ready, done := make(chan struct{}), make(chan error, 1)
			go func() {
				done <- c.WatchInference(watch, sync.OnceFunc(func() {
					close(ready)
				}))
			}()
			select {
			case <-ready:
			case err = <-done:
				t.Fatal("early subscription close", err)
			case <-watch.Done():
				t.Fatal("no initial signal")
			}
			total.Store(0)
			time.Sleep(2500 * time.Millisecond)
			t.Log("idle 2.5s", attempts.Load(), "subscription dials and", total.Load(), "inner bytes after first signal")
			if attempts.Load() != 1 || total.Load() != 0 {
				t.Error("unexpected quiet watch activity")
			}
			cancel()
			<-done
		})
	}
}
