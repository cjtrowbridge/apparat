// Forward owner-backed workspace notices while the client holds focus.
// A fresh challenge and monotonic sequence authenticate each update.
package localclient

import (
	"context"
	"net"
	"strconv"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type event struct {
	View     *domain.WorkspaceView
	Preview  *domain.PreviewFrame
	Finished bool
}

type watcher interface {
	WatchChatPreview(context.Context, string, string, func(domain.PreviewFrame)) error
	WatchDirectory(context.Context, string, string, string, func(*domain.WorkspaceView)) error
}

func (s *Server) stream(ctx context.Context, c net.Conn, h greeting, session *lease, q personalRequest) {
	service, ok := s.service.(interface {
		watcher
		consent
	})
	slot := &session.watching
	if q.Action == "watch-preview" {
		slot = &session.preview
	}
	if !ok || !slot.CompareAndSwap(false, true) {
		return
	}
	defer slot.Store(false)
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	index := 0
	sendEvent := func(view event) {
		if ctx.Err() != nil || service.DirectoryOwner() != session.user {
			stop()
			return
		}
		_ = c.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := s.endpoint.writePersonal(c, h, "notice/"+strconv.Itoa(index), view)
		if err != nil {
			stop()
			return
		}
		index++
	}
	if q.Action == "watch-preview" {
		err := service.WatchChatPreview(ctx, session.user, q.ID, func(frame domain.PreviewFrame) {
			sendEvent(event{Preview: &frame})
		})
		if err == nil {
			sendEvent(event{Finished: true})
		}
		return
	}
	_ = service.WatchDirectory(ctx, q.ID, q.Name, q.Cursor, func(view *domain.WorkspaceView) {
		sendEvent(event{View: view})
	})
}

func (p *Personal) WatchDirectory(ctx context.Context, id, dir, terminal string, update func(*domain.WorkspaceView)) error {
	if update == nil || p.session.Err() != nil {
		return ErrPeer
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	cancel := context.AfterFunc(p.session, stop)
	defer cancel()
	q := personalRequest{Action: "watch-directory", ID: id, Name: dir, Cursor: terminal}
	cmd := command{Method: "personal", Access: p.grant.Token, Personal: &q}
	delay := time.Second
	for ctx.Err() == nil {
		_, err := p.endpoint.request(ctx, cmd, nil, func(view event) {
			delay = time.Second
			if ctx.Err() == nil {
				update(view.View)
			}
		})
		if err == ErrUnavailable {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			delay = min(15*time.Second, 2*delay)
		}
	}
	return ctx.Err()
}

func (e Endpoint) notices(ctx context.Context, c net.Conn, h greeting, update func(event)) error {
	for index := 0; ctx.Err() == nil; index++ {
		var view event
		err := e.readPersonal(c, h, "notice/"+strconv.Itoa(index), &view)
		if err != nil {
			return err
		}
		if view.Finished {
			return nil
		}
		update(view)
		if view.View != nil && view.View.AccessRevoked {
			return ErrUnavailable
		}
	}
	return ctx.Err()
}

func (p *Personal) WatchChatPreview(ctx context.Context, user, job string, update func(domain.PreviewFrame)) error {
	if update == nil || user == "" || user != p.DirectoryOwner() || !domain.ValidID(job) {
		return ErrPeer
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	cancel := context.AfterFunc(p.session, stop)
	defer cancel()
	q := personalRequest{Action: "watch-preview", ID: job}
	cmd := command{Method: "personal", Access: p.grant.Token, Personal: &q}
	_, err := p.endpoint.request(ctx, cmd, nil, func(v event) {
		if ctx.Err() == nil && v.Preview != nil {
			update(*v.Preview)
		}
	})
	return err
}
