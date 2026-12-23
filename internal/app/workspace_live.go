// Subscribes only while a foreground client is using an owner-backed directory.
// Reconnection requests fresh snapshots after watch loss and backs off on transport errors.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
	"time"
)

func (n *Runtime) WatchDirectory(ctx context.Context, id, dir, session string, update func(*domain.WorkspaceView)) error {
	host, project, _ := strings.Cut(id, "/")
	delay := time.Second
	sub := httpapi.Watch{Project: project, Directory: dir, Session: session}
	for ctx.Err() == nil {
		client, err := n.workspaceClient(ctx, host)
		if err == nil {
			err = n.workspaceConnection.follow(ctx, client, sub, func(note httpapi.Notice) {
				sub.After = watchCursor(note.Cursor)
				delay = time.Second
				update(note.Screen)
			})
			if errors.Is(err, httpapi.ErrDenied) && ctx.Err() == nil {
				update(&domain.WorkspaceView{AccessRevoked: true})
				return err
			}
			// A restarted worker keeps its pin but loses its session table.
			// Closing a view must leave other users of the client alone.
			var scoped watchFailure
			if err != nil && ctx.Err() == nil && !errors.Is(err, errWatchCapacity) && !errors.As(err, &scoped) {
				n.invalidateWorkerClient(client)
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = min(30*time.Second, delay*2)
	}
	return ctx.Err()
}

// A worker session owns a single upstream socket. Replacing the selection
// cancels the old socket before the next dial. A slow callback holds no lock.
type watchFailure interface{ FailedWatch() httpapi.Watch }

var errWatchCapacity = errors.New("workspace watch capacity reached")

type ownerWatch struct {
	readers map[*viewReader]httpapi.Watch
	cancel  context.CancelFunc
}
type viewReader struct {
	updates chan httpapi.Notice
	done    chan error
}

func (cache *ownerConnection) follow(ctx context.Context, client *httpapi.WorkerClient, sub httpapi.Watch, receive func(httpapi.Notice)) error {
	reader := &viewReader{make(chan httpapi.Notice, 1), make(chan error, 1)}
	cache.mu.Lock()
	if cache.watches == nil {
		cache.watches = make(map[*httpapi.WorkerClient]*ownerWatch)
	}
	group := cache.watches[client]
	if !group.accepts(client, sub) {
		cache.mu.Unlock()
		return errWatchCapacity
	}
	if group == nil {
		group = &ownerWatch{readers: make(map[*viewReader]httpapi.Watch)}
		cache.watches[client] = group
		go cache.runWatch(client, group)
	}
	group.readers[reader] = sub
	if group.cancel != nil {
		group.cancel()
	}
	cache.mu.Unlock()
	defer func() {
		cache.mu.Lock()
		defer cache.mu.Unlock()
		_, active := group.readers[reader]
		if active {
			delete(group.readers, reader)
			if group.cancel != nil {
				group.cancel()
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-reader.done:
			return err
		case note := <-reader.updates:
			select {
			case err := <-reader.done:
				return err
			default:
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if note.Screen != nil {
				screen := *note.Screen
				note.Screen = &screen
			}
			receive(note)
			cache.mu.Lock()
			current, ok := group.readers[reader]
			if ok {
				current.After = watchCursor(note.Cursor)
				group.readers[reader] = current
			}
			cache.mu.Unlock()
		}
	}
}

// Check capacity before replacing a healthy socket. Identical selections
// share one cursor reservation even if the readers are at different revisions.
func (group *ownerWatch) accepts(client *httpapi.WorkerClient, sub httpapi.Watch) bool {
	unique := map[httpapi.Watch]bool{resourceOf(sub): true}
	if group != nil {
		if len(group.readers) >= 16 {
			return false
		}
		for _, current := range group.readers {
			unique[resourceOf(current)] = true
		}
	}
	subs := make([]httpapi.Watch, 0, len(unique))
	for key := range unique {
		subs = append(subs, key)
	}
	return client.FitsWatches(subs)
}

func watchCursor(cursor string) string {
	if len(cursor) != 43 || strings.Trim(cursor, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_") != "" {
		return ""
	}
	return cursor
}

func resourceOf(sub httpapi.Watch) httpapi.Watch {
	sub.After = ""
	return sub
}

func (cache *ownerConnection) runWatch(client *httpapi.WorkerClient, group *ownerWatch) {
	for {
		cache.mu.Lock()
		if len(group.readers) == 0 {
			delete(cache.watches, client)
			cache.mu.Unlock()
			return
		}
		selected := make(map[httpapi.Watch]string)
		for _, sub := range group.readers {
			key := resourceOf(sub)
			previous, ok := selected[key]
			if ok && previous != sub.After {
				sub.After = ""
			}
			selected[key] = sub.After
		}
		subs := make([]httpapi.Watch, 0, len(selected))
		for sub, cursor := range selected {
			sub.After = cursor
			subs = append(subs, sub)
		}
		ctx, cancel := context.WithCancel(context.Background())
		group.cancel = cancel
		cache.mu.Unlock()
		err := client.Watch(ctx, subs, func(note httpapi.Notice) {
			cache.mu.Lock()
			defer cache.mu.Unlock()
			if ctx.Err() != nil {
				return
			}
			for reader, sub := range group.readers {
				if resourceOf(sub) != note.Resource {
					continue
				}
				select {
				case <-reader.updates:
				default:
				}
				reader.updates <- note
			}
		})
		cache.mu.Lock()
		changed := ctx.Err() != nil
		cancel()
		group.cancel = nil
		if !changed {
			var scoped watchFailure
			specific := errors.As(err, &scoped)
			if specific {
				_, specific = selected[scoped.FailedWatch()]
			}
			for reader, sub := range group.readers {
				if specific && resourceOf(sub) != scoped.FailedWatch() {
					continue
				}
				reader.done <- err
				delete(group.readers, reader)
			}
		}
		cache.mu.Unlock()
	}
}
