// Emits invalidation hints without project IDs, model names or message contents.
// Clients re-read through the ordinary authenticated API after hints and reconnects.
package httpapi

import (
	"context"
	"crypto/tls"
	"errors"
	"golang.org/x/net/websocket"
	"net/http"
	"strings"
	"time"
)

func (a *workerAuth) modelPulse() {
	a.Lock()
	defer a.Unlock()
	if a.modelChanged != nil {
		close(a.modelChanged)
	}
	a.modelChanged = make(chan struct{})
}
func (a *workerAuth) modelSignal() <-chan struct{} {
	a.Lock()
	defer a.Unlock()
	if a.modelChanged == nil {
		a.modelChanged = make(chan struct{})
	}
	return a.modelChanged
}
func (a *workerAuth) modelLive(w http.ResponseWriter, r *http.Request, c credential) {
	a.watchChanges(w, r, c, a.modelSignal)
}
func (a *workerAuth) watchChanges(w http.ResponseWriter, r *http.Request, c credential, changed func() <-chan struct{}) {
	if r.Method != "GET" {
		respond(w, 405, "GET required")
		return
	}
	websocket.Server{Handshake: func(_ *websocket.Config, r *http.Request) error {
		if r.Header.Get("Origin") != "https://apparat.invalid" {
			return errors.New("invalid origin")
		}
		return nil
	}, Handler: func(ws *websocket.Conn) {
		defer func() {
			_ = ws.Close()
		}()
		end := time.NewTimer(time.Until(c.until))
		defer end.Stop()
		for {
			signal := changed()
			_, err := a.db.CurrentAccess(r.Context(), c.access.Cluster, c.access.User, c.access.Device)
			if err != nil {
				return
			}
			_ = ws.SetWriteDeadline(time.Now().Add(2 * time.Second))
			if websocket.JSON.Send(ws, true) != nil {
				return
			}
			select {
			case <-signal:
			case <-end.C:
				return
			case <-a.gitContext.Done():
				return
			case <-r.Context().Done():
				return
			}
		}
	}}.ServeHTTP(w, r)
}
func (c *WorkerClient) WatchModels(ctx context.Context, hint func()) error {
	return c.watchChanges(ctx, "/v1/chat/models/live", hint)
}
func (c *WorkerClient) WatchInference(ctx context.Context, hint func()) error {
	return c.watchChanges(ctx, "/v1/inference/live", hint)
}
func (c *WorkerClient) watchChanges(ctx context.Context, path string, hint func()) error {
	ws, err := c.openSocket(ctx, path)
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
	ws.MaxPayloadBytes = 32
	for {
		var changed bool
		err = websocket.JSON.Receive(ws, &changed)
		if err != nil {
			return err
		}
		if changed {
			hint()
		}
	}
}

func (c *WorkerClient) openSocket(ctx context.Context, path string) (*websocket.Conn, error) {
	config, err := websocket.NewConfig("wss"+strings.TrimPrefix(c.base, "https")+path, "https://apparat.invalid")
	if err != nil {
		return nil, err
	}
	config.TlsConfig = c.http.Transport.(*http.Transport).TLSClientConfig.Clone()
	config.Header.Set("Authorization", "Bearer "+c.token)
	ws, err := c.dialSocket(ctx, config)
	if err != nil {
		return nil, err
	}
	return ws, nil
}

func (c *WorkerClient) dialSocket(ctx context.Context, config *websocket.Config) (*websocket.Conn, error) {
	dial := c.http.Transport.(*http.Transport).DialContext
	if dial == nil {
		return config.DialContext(ctx)
	}
	conn, err := dial(ctx, "tcp", config.Location.Host)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stop()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	ws, err := websocket.NewClient(config, tls.Client(conn, config.TlsConfig))
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return ws, nil
}
