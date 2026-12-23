// Multiplexes project invalidations on one pinned authenticated WebSocket per active owner.
// Only visible directories are watched, and each published signal rechecks live authorization.
package httpapi

import (
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/adapters/telemetry"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/fsnotify/fsnotify"
	"golang.org/x/net/websocket"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const watchSelectionLimit = 64 << 10

// Include JSON escaping and room for the next 32-byte base64url cursor.
// Legacy workers close the entire stream above 8 KiB.
func (c *WorkerClient) FitsWatches(subs []Watch) bool {
	if len(subs) == 0 || len(subs) > 16 {
		return false
	}
	limit := 8 << 10
	if c.watch64K {
		limit = watchSelectionLimit
	}
	size := 1
	for _, sub := range subs {
		if len(sub.Directory)+len(sub.Project)+len(sub.Session) > limit {
			return false
		}
		sub.After = strings.Repeat("a", 43)
		data, err := json.Marshal(sub)
		size += 1 + len(data)
		if err != nil || size > limit {
			return false
		}
	}
	return true
}

type Watch struct {
	Project, Directory, Session string
	After                       string `json:",omitempty"`
}
type Notice struct {
	Unavailable bool     `json:",omitempty"`
	Cursor      string   `json:",omitempty"`
	Replay      []string `json:",omitempty"`
	Denied      bool     `json:",omitempty"`
	Resource    Watch
	Sequence    uint64
	Reset       bool
	Screen      *domain.WorkspaceView
}

func (a *workerAuth) live(w http.ResponseWriter, r *http.Request, record workerStream) {
	if r.Method != "GET" || !a.db.OwnerConfirmed(r.Context(), record.worker) {
		respond(w, 403, map[string]string{"error": "access_denied"})
		return
	}
	websocket.Server{Handshake: func(*websocket.Config, *http.Request) error {
		if r.Header.Get("Origin") != "https://apparat.invalid" {
			return errors.New("invalid origin")
		}
		return nil
	}, Handler: func(ws *websocket.Conn) {
		defer func() {
			_ = ws.Close()
		}()
		ws.MaxPayloadBytes = watchSelectionLimit
		_ = ws.SetDeadline(time.Now().Add(4 * time.Second))
		var subs []Watch
		if websocket.JSON.Receive(ws, &subs) != nil || len(subs) == 0 || len(subs) > 16 {
			return
		}
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return
		}
		defer func() {
			_ = watcher.Close()
		}()
		ctx := r.Context()
		// Only an explicit authorization loss should clear the reader's view.
		// A locked worker, expiring credential or transient database failure
		// still closes the connection without a withdrawal signal.
		allowed := func(err error, resource Watch) bool {
			if errors.Is(err, sql.ErrNoRows) && r.Header.Get("Apparat-Watch-Denial") == "1" {
				_ = ws.SetWriteDeadline(time.Now().Add(2 * time.Second))
				if r.Header.Get("Apparat-Watch-Replay") != "1" {
					resource = Watch{}
				}
				resource.After = ""
				_ = websocket.JSON.Send(ws, Notice{Denied: true, Resource: resource})
			}
			return err == nil
		}
		locationFor := func(sub Watch) (string, error) {
			scope := "read"
			if sub.Session != "" {
				scope = "terminal-view"
			}
			return a.db.WorkspaceLocation(ctx, sub.Project, record.access.User, scope)
		}
		unavailable := func(sub Watch) {
			if r.Header.Get("Apparat-Watch-Replay") == "1" {
				sub.After = ""
				_ = ws.SetWriteDeadline(time.Now().Add(2 * time.Second))
				_ = websocket.JSON.Send(ws, Notice{Unavailable: true, Resource: sub})
			}
		}
		watchers := map[string][]Watch{}
		for _, sub := range subs {
			if sub.Session != "" && !domain.ValidID(sub.Session) {
				unavailable(sub)
				return
			}
			location, err := locationFor(sub)
			if !allowed(err, sub) {
				return
			}
			if !projectgit.WorkspacePath(sub.Directory) {
				unavailable(sub)
				return
			}
			path := filepath.Join(location, filepath.FromSlash(sub.Directory))
			if sub.Session != "" {
				path = filepath.Join(filepath.Dir(filepath.Dir(a.artifacts)), "terminal", sub.Project, record.access.User, sub.Session)
			}
			real, err := filepath.EvalSymlinks(path)
			if err != nil || real != path {
				unavailable(sub)
				return
			}
			err = watcher.Add(path)
			if err != nil {
				unavailable(sub)
				return
			}
			watchers[path] = append(watchers[path], sub)
		}
		sequence := uint64(0)
		send := func(sub Watch, reset bool) bool {
			err := a.streamAccess(ctx, record)
			if !allowed(err, Watch{}) {
				return false
			}
			_, err = locationFor(sub)
			if !allowed(err, sub) {
				return false
			}
			var screen *domain.WorkspaceView
			if sub.Session != "" {
				view, e := a.workspace(ctx, record.access, domain.WorkspaceRequest{Action: "terminal-screen", ProjectID: sub.Project, Path: ".", ID: sub.Session})
				if e != nil {
					unavailable(sub)
					return false
				}
				screen = &view
			}
			sequence++
			_ = ws.SetWriteDeadline(time.Now().Add(2 * time.Second))
			notice := Notice{Resource: sub, Sequence: sequence, Reset: reset, Screen: screen}
			notice.Resource.After = ""
			if r.Header.Get("Apparat-Watch-Replay") == "1" {
				a.cursors.advance(record, &notice, sub.After)
			}
			payload, err := json.Marshal(notice)
			if err != nil {
				return false
			}
			start := time.Now()
			err = websocket.Message.Send(ws, string(payload))
			if a.metrics != nil {
				a.metrics.Observe(telemetry.Event{Operation: "subscribe", Elapsed: time.Since(start).Microseconds(), Sent: len(payload), Rows: 1, Failed: err != nil})
			}
			return err == nil
		}
		for _, sub := range subs {
			if !send(sub, true) {
				return
			}
		}
		ended := make(chan struct{})
		go func() {
			var unused string
			_ = ws.SetReadDeadline(record.until)
			_ = websocket.Message.Receive(ws, &unused)
			close(ended)
		}()
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		accessTick := time.NewTicker(2 * time.Second)
		defer accessTick.Stop()
		pending := map[Watch]bool{}
		for {
			select {
			case <-a.gitContext.Done():
				return
			case <-ended:
				return
			case _, ok := <-watcher.Errors:
				if !ok {
					return
				}
				for _, sub := range subs {
					pending[sub] = true
				}
			case e, ok := <-watcher.Events:
				if !ok {
					return
				}
				if e.Has(fsnotify.Remove) || e.Has(fsnotify.Rename) {
					for _, sub := range watchers[e.Name] {
						unavailable(sub)
						return
					}
				}
				for _, path := range []string{e.Name, filepath.Dir(e.Name)} {
					for _, sub := range watchers[path] {
						pending[sub] = true
					}
				}
			case <-accessTick.C:
				err := a.streamAccess(ctx, record)
				if !allowed(err, Watch{}) {
					return
				}
				for _, sub := range subs {
					_, err = locationFor(sub)
					if !allowed(err, sub) {
						return
					}
				}
			case <-tick.C:
				for sub := range pending {
					if !send(sub, false) {
						return
					}
					delete(pending, sub)
				}
			}
		}
	}}.ServeHTTP(w, r)
}
func (c *WorkerClient) Watch(ctx context.Context, subs []Watch, receive func(Notice)) error {
	config, err := websocket.NewConfig("wss"+strings.TrimPrefix(c.base, "https")+"/v1/workspace/live", "https://apparat.invalid")
	if err != nil {
		return err
	}
	config.TlsConfig = c.http.Transport.(*http.Transport).TLSClientConfig.Clone()
	config.TlsConfig.MinVersion = tls.VersionTLS13
	config.Header.Set("Apparat-Watch-Denial", "1")
	config.Header.Set("Apparat-Watch-Replay", "1")
	config.Header.Set("Authorization", "Bearer "+c.token)
	ws, err := c.dialSocket(ctx, config)
	if err != nil {
		return err
	}
	defer func() {
		_ = ws.Close()
	}()
	stop := context.AfterFunc(ctx, func() {
		_ = ws.Close()
	})
	defer stop()
	ws.MaxPayloadBytes = 128 << 10
	err = websocket.JSON.Send(ws, subs)
	for err == nil {
		var n Notice
		err = websocket.JSON.Receive(ws, &n)
		if err == nil && n.Unavailable && !n.Denied {
			n.Resource.After = ""
			return watchFailure{n.Resource, domain.ErrUnavailable}
		}
		if err == nil && n.Denied {
			if n.Resource.Project != "" {
				n.Resource.After = ""
				return watchFailure{n.Resource, ErrDenied}
			}
			return ErrDenied
		}
		if err == nil {
			receive(n)
		}
	}
	return err
}

// A denial with no resource applies to the entire credential.
type watchFailure struct {
	resource Watch
	cause    error
}

func (d watchFailure) Error() string {
	return d.cause.Error()
}
func (d watchFailure) Unwrap() error {
	return d.cause
}
func (d watchFailure) FailedWatch() Watch {
	return d.resource
}

// Each cursor represents a coalesced invalidation. Retain no screen or file
// contents. The final fresh snapshot also covers changes while disconnected.
type watchKey struct {
	worker, cluster, user, device string
	resource                      Watch
}
type watchHistory struct {
	mu   sync.Mutex
	rows map[watchKey][]string
}

func (h *watchHistory) advance(record workerStream, n *Notice, after string) {
	key := watchKey{record.worker, record.access.Cluster, record.access.User, record.access.Device, n.Resource}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rows == nil {
		h.rows = make(map[watchKey][]string)
	}
	row := h.rows[key]
	if row == nil && len(h.rows) >= 128 {
		for old := range h.rows {
			delete(h.rows, old)
			break
		}
	}
	if n.Reset && after != "" {
		index := slices.Index(row, after)
		if index >= 0 {
			n.Replay = slices.Clone(row[index+1:])
		}
	}
	n.Cursor = nonce()
	if len(row) == 32 {
		row = row[:copy(row, row[1:])]
	}
	h.rows[key] = append(row, n.Cursor)
}
