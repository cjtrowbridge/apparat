// Exercise real SQLite and private transport with disposable accounts and roots.
// Keep the same contract checks on direct and socket-backed clients.
package app

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func windowFixture(t *testing.T) (string, localclient.Endpoint) {
	t.Helper()
	dir := t.TempDir()
	mustInference(t, os.Chmod(dir, 0700))
	e := localclient.Endpoint{Path: filepath.Join(dir, "client.sock"), Installation: "fixture"}
	_, _ = rand.Read(e.Secret[:])
	return filepath.Join(dir, "node.db"), e
}

func openWindow(t *testing.T, path string) *Runtime {
	t.Helper()
	db, err := persistence.Open(t.Context(), path)
	mustInference(t, err)
	mustInference(t, db.Migrate(t.Context()))
	t.Cleanup(func() {
		_ = db.Close()
	})
	return &Runtime{database: db}
}

func TestLocalWindowContract(t *testing.T) {
	for _, transport := range []string{"direct", "socket"} {
		t.Run(transport, func(t *testing.T) {
			db, e := windowFixture(t)
			n := openWindow(t, db)
			ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			var client domain.WindowService = n
			if transport == "socket" {
				server, err := localclient.Listen(ctx, e, n)
				mustInference(t, err)
				defer server.Close()
				client = e
			}
			first, err := client.ReadWindow(ctx)
			mustInference(t, err)
			if first.Revision != 0 {
				t.Fatal(first)
			}
			changed := make(chan domain.WindowSnapshot, 1)
			go func() {
				snapshot, _ := client.WatchWindow(ctx, first.Revision)
				changed <- snapshot
			}()
			edit := domain.WindowEdit{ID: strings.Repeat("a", 32), State: domain.WindowState{Width: 800, Height: 600}}
			next, err := client.ChangeWindow(ctx, edit)
			mustInference(t, err)
			if next.Revision != 1 || next.State != edit.State || <-changed != next {
				t.Fatal("watch missed committed state")
			}
			duplicate, err := client.ChangeWindow(ctx, edit)
			mustInference(t, err)
			if duplicate != next {
				t.Fatal("duplicate edit")
			}
			edit.State.Width++
			_, err = client.ChangeWindow(ctx, edit)
			if !errors.Is(err, domain.ErrWindowConflict) {
				t.Fatal("changed payload reused ID", err)
			}
			edit.ID = strings.Repeat("b", 32)
			_, err = client.ChangeWindow(ctx, edit)
			if !errors.Is(err, domain.ErrWindowConflict) {
				t.Fatal("stale writer accepted", err)
			}
			edit.Base = 1
			edit.State.Width = 0
			_, err = client.ChangeWindow(ctx, edit)
			if !errors.Is(err, domain.ErrWindowInvalid) {
				t.Fatal("invalid geometry accepted", err)
			}
			mustInference(t, n.SaveWindowState(ctx, domain.WindowState{Width: 600, Height: 700}))
			resumed, err := client.WatchWindow(ctx, 1)
			mustInference(t, err)
			if resumed.Revision != 2 || resumed.State.Height != 700 {
				t.Fatal(resumed)
			}
			expired, stop := context.WithCancel(ctx)
			stop()
			_, err = client.WatchWindow(expired, 2)
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		})
	}
}

func TestLocalWindowRestart(t *testing.T) {
	path, e := windowFixture(t)
	n := openWindow(t, path)
	ctx := t.Context()
	server, err := localclient.Listen(ctx, e, n)
	mustInference(t, err)
	defer server.Close()
	other := e
	other.Secret[0] ^= 1
	_, err = other.ReadWindow(ctx)
	if !errors.Is(err, localclient.ErrPeer) {
		t.Fatal("wrong client capability", err)
	}
	other = e
	other.Installation = "foreign"
	_, err = other.ReadWindow(ctx)
	if !errors.Is(err, localclient.ErrPeer) {
		t.Fatal("wrong node", err)
	}
	edit := domain.WindowEdit{ID: strings.Repeat("7", 32), State: domain.WindowState{Width: 780, Height: 690}}
	_, err = e.ChangeWindow(ctx, edit)
	mustInference(t, err)
	server.Close()
	mustInference(t, n.database.Close())
	_, err = e.ReadWindow(ctx)
	if err == nil {
		t.Fatal("connected to stopped owner")
	}
	second := openWindow(t, path)
	secondServer, err := localclient.Listen(ctx, e, second)
	mustInference(t, err)
	defer secondServer.Close()
	saved, err := e.ChangeWindow(ctx, edit)
	mustInference(t, err)
	if saved.Revision != 1 || saved.State != edit.State {
		t.Fatal(saved)
	}
}

type observedWindow struct {
	*Runtime
	start, stop chan struct{}
}

func (w observedWindow) WatchWindow(ctx context.Context, after uint64) (domain.WindowSnapshot, error) {
	close(w.start)
	defer close(w.stop)
	return w.Runtime.WatchWindow(ctx, after)
}

func TestLocalWindowDisconnect(t *testing.T) {
	path, e := windowFixture(t)
	node := observedWindow{openWindow(t, path), make(chan struct{}), make(chan struct{})}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	server, err := localclient.Listen(ctx, e, node)
	mustInference(t, err)
	defer server.Close()
	watch, stop := context.WithCancel(ctx)
	defer stop()
	done := make(chan error, 1)
	go func() {
		_, err := e.WatchWindow(watch, 0)
		done <- err
	}()
	select {
	case <-node.start:
	case <-ctx.Done():
		t.Fatal("watch never started")
	}
	stop()
	err = <-done
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case <-node.stop:
	case <-time.After(time.Second):
		t.Fatal("disconnected watch retained slot")
	}
	var times []time.Duration
	for range 100 {
		start := time.Now()
		_, err = e.ReadWindow(ctx)
		mustInference(t, err)
		times = append(times, time.Since(start))
	}
	slices.Sort(times)
	t.Logf("100 local reads median %v p95 %v", times[49], times[94])
	if times[94] > 50*time.Millisecond {
		t.Fatal("local read budget exceeded")
	}
}

func TestDisplayReplay(t *testing.T) {
	for _, transport := range []string{"direct", "socket"} {
		t.Run(transport, func(t *testing.T) {
			path, endpoint := windowFixture(t)
			ctx := t.Context()
			n := openWindow(t, path)
			var client domain.DisplayService = n
			if transport == "socket" {
				server, err := localclient.Listen(ctx, endpoint, n)
				mustInference(t, err)
				defer server.Close()
				client = endpoint
			}
			base, err := client.Preferences(ctx)
			mustInference(t, err)
			changed := base
			changed.Font = 18
			first := domain.DisplayEdit{ID: strings.Repeat("a", 32), Base: base, State: changed}
			restore := domain.DisplayEdit{ID: strings.Repeat("b", 32), Base: changed, State: base}
			err = client.CheckDisplayEdit(ctx, first)
			if !errors.Is(err, domain.ErrDisplayUnknown) {
				t.Fatal("unseen ID reported as accepted", err)
			}
			mustInference(t, client.ChangeDisplay(ctx, first))
			mustInference(t, client.CheckDisplayEdit(ctx, first))
			mustInference(t, client.ChangeDisplay(ctx, first))
			mustInference(t, client.ChangeDisplay(ctx, restore))
			mustInference(t, client.CheckDisplayEdit(ctx, first))
			mustInference(t, client.CheckDisplayEdit(ctx, restore))
			other := first
			other.State.Font = 20
			err = client.CheckDisplayEdit(ctx, other)
			if !errors.Is(err, domain.ErrWindowConflict) {
				t.Fatal("changed content confirmed", err)
			}
			other.State.TitleModel = "model:latest"
			err = client.CheckDisplayEdit(ctx, other)
			if !errors.Is(err, domain.ErrWindowInvalid) {
				t.Fatal("personal operation checked with display grant", err)
			}
			err = client.ChangeDisplay(ctx, first)
			if !errors.Is(err, domain.ErrWindowConflict) {
				t.Fatal("delayed retry accepted after restore", err)
			}
			got, err := client.Preferences(ctx)
			if err != nil || got != base {
				t.Fatal("restored preference lost")
			}
			mustInference(t, n.database.Close())
			n = openWindow(t, path)
			mustInference(t, n.CheckDisplayEdit(ctx, first))
			mustInference(t, n.CheckDisplayEdit(ctx, restore))
			err = n.ChangeDisplay(ctx, first)
			if !errors.Is(err, domain.ErrWindowConflict) {
				t.Fatal("accepted old operation after restart", err)
			}
			first.ID = strings.Repeat("c", 32)
			mustInference(t, n.ChangeDisplay(ctx, first))
		})
	}
}

type uncertainDisplay struct {
	*Runtime
	calls atomic.Int32
}

func (*uncertainDisplay) DesktopStatus() domain.DesktopStatus {
	return domain.DesktopStatus{Role: "relay"}
}

func (s *uncertainDisplay) ChangeDisplay(ctx context.Context, edit domain.DisplayEdit) error {
	call := s.calls.Add(1)
	if call == 3 {
		return domain.ErrUnavailable
	}
	err := s.Runtime.ChangeDisplay(ctx, edit)
	if err != nil {
		return err
	}
	if call == 2 {
		err = s.SavePreferences(ctx, edit.Base)
		if err != nil {
			return err
		}
	}
	return domain.ErrUnavailable
}

func TestDisplayReconciliation(t *testing.T) {
	ctx := t.Context()
	path, _ := windowFixture(t)
	root := filepath.Dir(path)
	source := &uncertainDisplay{Runtime: openWindow(t, path)}
	server, err := localclient.Publish(ctx, root, source)
	mustInference(t, err)
	defer server.Close()
	d, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	p, err := d.Preferences(ctx)
	mustInference(t, err)
	p.Font = 18
	mustInference(t, d.SavePreferences(ctx, p))
	p.Font = 20
	err = d.SavePreferences(ctx, p)
	if !errors.Is(err, domain.ErrWindowConflict) {
		t.Fatal("superseded acceptance reported as current", err)
	}
	err = d.SavePreferences(ctx, p)
	if !errors.Is(err, localclient.ErrUnavailable) {
		t.Fatal("unconfirmed operation reported as accepted", err)
	}
	current, err := d.Preferences(ctx)
	if err != nil || current.Font != 18 || source.calls.Load() != 3 {
		t.Fatal("reconciliation retried a mutation or changed the winning preference")
	}
}
