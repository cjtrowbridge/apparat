// Exercises real notifications over the pinned TLS worker with two subscriptions.
// Blocking an active member closes the socket before another directory event can be disclosed.
package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func exerciseWorkspaceWatch(t *testing.T, c *WorkerClient, db *persistence.DB, dbPath string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	dir := t.TempDir()
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	check(os.Mkdir(filepath.Join(dir, "sub"), 0700))
	const p = "live-test"
	check(db.RegisterProject(ctx, domain.Project{ID: p, Name: "fixture", Location: dir}))
	exerciseDeepWatch(t, c, dir, p)
	// An approved administrator watches without an explicit checkout grant.
	events := make(chan Notice, 8)
	done := make(chan error, 1)
	go func() {
		done <- c.Watch(ctx, []Watch{{Project: p, Directory: "."}, {Project: p, Directory: "sub"}}, func(n Notice) {
			events <- n
		})
	}()
	next := func() Notice {
		select {
		case n := <-events:
			return n
		case err := <-done:
			t.Fatal(err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		return Notice{}
	}
	first, second := next(), next()
	if !first.Reset || !second.Reset {
		t.Fatal("new watch missing snapshot signal")
	}
	check(os.WriteFile(filepath.Join(dir, "sub", "new"), []byte("value"), 0600))
	n := next()
	if n.Reset || n.Resource.Directory != "sub" {
		t.Fatal(n)
	}
	// A new connection resumes from the previously delivered subdirectory
	// cursor. Recover the missed notification with a fresh reset.
	resume, stop := context.WithCancel(ctx)
	defer stop()
	var replay Notice
	_ = c.Watch(resume, []Watch{{Project: p, Directory: "sub", After: second.Cursor}}, func(note Notice) {
		replay = note
		stop()
	})
	if !replay.Reset || replay.Cursor == "" || len(replay.Replay) == 0 || replay.Replay[0] != n.Cursor {
		t.Fatal("missing cross-connection invalidation replay")
	}
	fixture, err := sql.Open("sqlite", dbPath)
	check(err)
	defer func() {
		_ = fixture.Close()
	}()
	_, err = fixture.Exec("UPDATE cluster_users SET admin=0 WHERE user_id=?", c.Access.User)
	check(err)
	defer func() {
		_, restoreErr := fixture.Exec("UPDATE cluster_users SET admin=1,admission='approved' WHERE user_id=?", c.Access.User)
		check(restoreErr)
	}()

	page, err := c.CatalogPage(ctx, "")
	check(err)
	visible := false
	for _, item := range page {
		if item.ID == p {
			visible = true
		}
	}
	if !visible {
		t.Fatal("approved member missing registered checkout")
	}
	check(os.WriteFile(filepath.Join(dir, "sub", "new"), []byte("member can watch"), 0600))
	_ = next()
	_, err = fixture.Exec("UPDATE cluster_users SET admission='blocked' WHERE user_id=?", c.Access.User)
	check(err)
	_, err = c.CatalogPage(ctx, "")
	if err == nil {
		t.Fatal("blocked member retained catalog access")
	}

	// Revocation must reach the reader even if nobody edits the directory.
	select {
	case reason := <-done:
		if !errors.Is(reason, ErrDenied) {
			t.Fatal("missing explicit watch denial", reason)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("idle watch did not close after revoke")
	}
}

func TestWatchCompaction(t *testing.T) {
	var history watchHistory
	var stream workerStream
	stream.worker = "worker"
	stream.access.User = "user"
	stream.access.Device = "device"
	next := func(after string) Notice {
		n := Notice{Resource: Watch{Project: "p", Directory: "."}, Reset: true}
		history.advance(stream, &n, after)
		return n
	}
	first := next("").Cursor
	second := next("").Cursor
	stream.access.Device = "different"
	if len(next(first).Replay) != 0 {
		t.Fatal("cursor crossed device identity")
	}
	stream.access.Device = "device"
	resumed := next(first)
	if len(resumed.Replay) != 1 || resumed.Replay[0] != second {
		t.Fatal("missing invalidation")
	}
	for range 32 {
		next("")
	}
	expired := next(first)
	if len(expired.Replay) != 0 || expired.Cursor == "" || !expired.Reset {
		t.Fatal("compact history must reset")
	}
	for i := range 150 {
		stream.access.Device = fmt.Sprint(i)
		next("")
	}
	if len(history.rows) != 128 {
		t.Fatal("history bound")
	}
}

func exerciseDeepWatch(t *testing.T, c *WorkerClient, dir, project string) {
	t.Helper()
	var subs []Watch
	for i := 0; i < 16; i++ {
		path := strings.Repeat(strings.Repeat("a", 119)+"/", 4) + fmt.Sprint(i)
		err := os.MkdirAll(filepath.Join(dir, path), 0700)
		if err != nil {
			t.Fatal(err)
		}
		subs = append(subs, Watch{Project: project, Directory: path, After: nonce()})
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	seen := map[string]bool{}
	err := c.Watch(ctx, subs, func(n Notice) {
		if n.Reset && n.Cursor != "" {
			seen[n.Resource.Directory] = true
		}
		if len(seen) == len(subs) {
			cancel()
		}
	})
	if len(seen) != len(subs) {
		t.Fatal("deep subscriptions delivered", len(seen), err)
	}
}

func TestWatchByteBudget(t *testing.T) {
	for _, large := range []bool{false, true} {
		c := WorkerClient{watch64K: large}
		limit := 8192
		if large {
			limit = 65536
		}
		s := Watch{Project: "example", Directory: "a&b", After: nonce()}
		body, err := json.Marshal([]Watch{s})
		if err != nil {
			t.Fatal(err)
		}
		s.After = ""
		s.Directory += strings.Repeat("a", limit-len(body))
		if !c.FitsWatches([]Watch{s}) {
			t.Fatal("full selection refused", large)
		}
		s.Directory += "a"
		if c.FitsWatches([]Watch{s}) {
			t.Fatal("missing cursor reservation", large)
		}
	}
}
