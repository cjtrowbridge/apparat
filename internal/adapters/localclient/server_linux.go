// Serve one local display operation per connection with bounded admission.
// Only the owner of a live runtime may start and close this server.
package localclient

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type Server struct {
	admission sync.RWMutex
	drained   chan struct{}
	sessions  sessionTable
	displays  chan struct{}
	locator   string
	cleanup   sync.Once
	endpoint  Endpoint
	service   domain.WindowService
	epoch     [16]byte
	listener  *net.UnixListener
	cancel    context.CancelFunc
	done      chan struct{}
}

func Listen(ctx context.Context, e Endpoint, service domain.WindowService) (*Server, error) {
	err := e.check()
	if err != nil {
		return nil, err
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: e.Path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	err = os.Chmod(e.Path, 0600)
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	s := &Server{displays: make(chan struct{}, 4), drained: make(chan struct{}), endpoint: e, service: service, listener: listener, cancel: cancel, done: make(chan struct{})}
	_, _ = rand.Read(s.epoch[:])
	go s.serve(ctx)
	return s, nil
}

func (s *Server) Close() {
	s.cancel()
	<-s.done
	s.cleanup.Do(func() {
		if s.locator != "" {
			_ = os.Remove(s.locator)
		}
	})
}

func (s *Server) serve(ctx context.Context) {
	defer close(s.done)
	defer s.cancel()
	var active sync.WaitGroup
	defer active.Wait()
	stop := context.AfterFunc(ctx, func() {
		_ = s.listener.Close()
	})
	defer stop()
	slots := make(chan struct{}, 16)
	for {
		c, err := s.listener.AcceptUnix()
		if err != nil {
			return
		}
		select {
		case slots <- struct{}{}:
			active.Go(func() {
				defer func() {
					<-slots
				}()
				s.handle(ctx, c)
			})
		default:
			_ = c.Close()
		}
	}
}

func (s *Server) handle(ctx context.Context, c *net.UnixConn) {
	defer func() {
		_ = c.Close()
	}()
	if !sameUser(c) {
		return
	}
	stop := context.AfterFunc(ctx, func() {
		_ = c.Close()
	})
	defer stop()
	_ = c.SetDeadline(time.Now().Add(lifetime))
	var client [32]byte
	nonce, err := receive(c)
	if err != nil || len(nonce) != len(client) {
		return
	}
	copy(client[:], nonce)
	hello := greeting{Version: version, Epoch: s.epoch}
	_, _ = rand.Read(hello.Nonce[:])
	err = s.endpoint.write(c, "hello", client[:], hello)
	if err != nil {
		return
	}
	var req command
	err = s.endpoint.read(c, "request", hello.Nonce[:], &req)
	if err != nil {
		return
	}
	if req.Method == "prepare-upgrade" {
		s.prepare(ctx, c, hello, req)
		return
	}
	if !s.admission.TryRLock() {
		return
	}
	defer s.admission.RUnlock()
	select {
	case <-s.drained:
		return
	default:
	}
	if req.Method == "authorize" || req.Personal != nil || req.Access != "" {
		s.personalCall(ctx, c, hello, req)
		return
	}
	op, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// The client sends one request and keeps its write side open until
	// the response. Release a watch slot as soon as its client goes away.
	if req.Method == "watch" {
		go func() {
			var extra [1]byte
			_, _ = c.Read(extra[:])
			cancel()
		}()
	}
	reply := s.run(op, req)
	_ = s.endpoint.write(c, "result", hello.Nonce[:], reply)
}

func (s *Server) run(ctx context.Context, r command) result {
	if r.Display != nil && r.Method != "display-save" && r.Method != "display-check" {
		return result{Code: "invalid"}
	}
	var snapshot domain.WindowSnapshot
	var err error
	switch {
	case (r.Method == "api-address" || r.Method == "api-token") && r.Edit == nil && r.After == 0:
		provider, ok := s.service.(interface {
			LocalDiagnostics(context.Context, bool) (string, string, error)
		})
		if !ok {
			return result{Code: "unavailable"}
		}
		address, token, e := provider.LocalDiagnostics(ctx, r.Method == "api-token")
		if e != nil {
			return result{Code: "unavailable"}
		}
		return result{Code: "ok", Diagnostics: &Diagnostics{Address: address, Token: token}}
	case r.Method == "services" && r.Edit == nil && r.After == 0:
		provider, ok := s.service.(interface {
			List(context.Context) ([]domain.Service, error)
		})
		if !ok {
			return result{Code: "unavailable"}
		}
		list, e := provider.List(ctx)
		if e != nil {
			return result{Code: "unavailable"}
		}
		return result{Code: "ok", Services: list}
	case (r.Method == "display" || r.Method == "display-save" || r.Method == "display-check") && r.After == 0 && r.Edit == nil:
		provider, ok := s.service.(domain.DisplayService)
		if !ok {
			return result{Code: "unavailable"}
		}
		if r.Method == "display" {
			prefs, e := provider.Preferences(ctx)
			if e != nil {
				return result{Code: "unavailable"}
			}
			return result{Code: "ok", Preferences: &prefs}
		}
		if r.Display == nil {
			return result{Code: "invalid"}
		}
		if r.Method == "display-check" {
			err = provider.CheckDisplayEdit(ctx, *r.Display)
		} else {
			err = provider.ChangeDisplay(ctx, *r.Display)
		}
	case r.Method == "status" && r.Edit == nil && r.After == 0:
		provider, ok := s.service.(interface{ DesktopStatus() domain.DesktopStatus })
		if !ok {
			return result{Code: "unavailable"}
		}
		state := provider.DesktopStatus()
		return result{Code: "ok", Status: &state}
	case r.Method == "read" && r.Edit == nil && r.After == 0:
		snapshot, err = s.service.ReadWindow(ctx)
	case r.Method == "change" && r.Edit != nil && r.After == 0:
		snapshot, err = s.service.ChangeWindow(ctx, *r.Edit)
	case r.Method == "watch" && r.Edit == nil:
		snapshot, err = s.service.WatchWindow(ctx, r.After)
	default:
		return result{Code: "invalid"}
	}
	switch {
	case err == nil:
		return result{Code: "ok", Snapshot: snapshot}
	case errors.Is(err, domain.ErrDisplayUnknown):
		return result{Code: "unknown"}
	case errors.Is(err, domain.ErrWindowConflict):
		return result{Code: "conflict"}
	case errors.Is(err, domain.ErrWindowInvalid):
		return result{Code: "invalid"}
	case errors.Is(err, context.DeadlineExceeded) && r.Method == "watch":
		return result{Code: "resume"}
	default:
		return result{Code: "unavailable"}
	}
}

func (s *Server) Drained() <-chan struct{} {
	return s.drained
}

func (s *Server) prepare(ctx context.Context, c *net.UnixConn, h greeting, r command) {
	provider, ok := s.service.(interface{ PrepareManagedUpdate(context.Context) bool })
	if !ok || r.Access != "" || r.After != 0 || r.Edit != nil || r.Personal != nil || r.Display != nil {
		return
	}
	peer, err := os.Stat("/proc/" + strconv.Itoa(peerPID(c)) + "/exe")
	own, ownErr := os.Stat("/proc/self/exe")
	if err != nil || ownErr != nil || !os.SameFile(peer, own) || !s.admission.TryLock() {
		return
	}
	defer s.admission.Unlock()
	select {
	case <-s.drained:
		return
	default:
	}
	_ = c.SetDeadline(time.Now().Add(50 * time.Second))
	op, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if !provider.PrepareManagedUpdate(op) {
		return
	}
	_ = s.endpoint.write(c, "result", h.Nonce[:], result{Code: "ok"})
	close(s.drained)
}
