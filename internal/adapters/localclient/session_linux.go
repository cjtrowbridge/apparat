// A live, approved control connection owns a bounded personal lease.
// Bind each additional RPC to the same kernel process and authenticated
// epoch. Never save the lease to disk or reuse it after a disconnect.
package localclient

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type sessionGrant struct {
	Token, User, DeviceKey  string
	NetworkSetup, Discovery bool
}

type lease struct {
	watching, preview atomic.Bool
	pid               int
	user              string
	ctx               context.Context
	active            sync.WaitGroup
	pages             pageCommands
}

type sessionTable struct {
	sync.Mutex
	entries map[string]*lease
}

type consent interface {
	BeginDesktopSession(context.Context, int) (string, func(), error)
	DirectoryOwner() string
}

func (s *Server) personalCall(ctx context.Context, c *net.UnixConn, h greeting, req command) {
	provider, ok := s.service.(consent)
	pid := peerPID(c)
	if !ok || pid <= 0 || req.Edit != nil || req.Display != nil || req.After != 0 {
		return
	}
	if req.Method == "authorize" && req.Access == "" && req.Personal == nil {
		s.authorize(ctx, c, h, provider, pid)
		return
	}
	if req.Method != "personal" || req.Personal != nil || len(req.Access) != 64 {
		return
	}
	s.sessions.Lock()
	session := s.sessions.entries[req.Access]
	if session == nil || session.pid != pid || session.ctx.Err() != nil {
		s.sessions.Unlock()
		return
	}
	session.active.Add(1)
	s.sessions.Unlock()
	defer session.active.Done()
	if provider.DirectoryOwner() != session.user {
		return
	}
	var body personalRequest
	err := s.endpoint.readPersonal(c, h, "input", &body)
	if err != nil || session.ctx.Err() != nil || provider.DirectoryOwner() != session.user {
		return
	}
	duration := 90 * time.Second
	if body.Action == "receive-identity" || body.Action == "pair" {
		duration = 8 * time.Minute
	}
	op, cancel := context.WithTimeout(session.ctx, duration)
	defer cancel()
	_ = c.SetDeadline(time.Now().Add(duration + 5*time.Second))
	go func() {
		var b [1]byte
		_, _ = c.Read(b[:])
		cancel()
	}()
	if session.user == "" {
		reply := s.receiveIdentity(op, provider, body)
		if op.Err() == nil {
			_ = s.endpoint.writePersonal(c, h, "output", reply)
		}
		return
	}
	if body.Action == "watch-directory" || body.Action == "watch-preview" {
		s.stream(op, c, h, session, body)
		return
	}
	reply := s.handlePersonal(op, session, body)
	if op.Err() == nil && provider.DirectoryOwner() == session.user {
		_ = s.endpoint.writePersonal(c, h, "output", reply)
	}
}

func (s *Server) authorize(ctx context.Context, c *net.UnixConn, h greeting, provider consent, pid int) {
	// Count pending consent and draining sessions against the same limit.
	// Never prompt the owner for a display we cannot admit.
	select {
	case s.displays <- struct{}{}:
		defer func() {
			<-s.displays
		}()
	default:
		return
	}
	session, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	_ = c.SetDeadline(time.Now().Add(30 * time.Minute))
	go func() {
		var b [1]byte
		_, _ = c.Read(b[:])
		cancel()
	}()
	prompt, stop := context.WithTimeout(session, 3*time.Minute)
	user, release, err := provider.BeginDesktopSession(prompt, pid)
	stop()
	if err != nil {
		return
	}
	defer release()
	if session.Err() != nil {
		return
	}
	var key [32]byte
	_, _ = rand.Read(key[:])
	token := hex.EncodeToString(key[:])
	entry := &lease{ctx: session, user: user, pid: pid}
	s.sessions.Lock()
	if s.sessions.entries == nil {
		s.sessions.entries = map[string]*lease{}
	}
	s.sessions.entries[token] = entry
	s.sessions.Unlock()
	defer func() {
		cancel()
		s.sessions.Lock()
		delete(s.sessions.entries, token)
		s.sessions.Unlock()
		entry.active.Wait()
	}()
	grant := &sessionGrant{Token: token, User: user}
	device, known := provider.(interface{ DeviceFingerprint() string })
	if known {
		grant.DeviceKey = device.DeviceFingerprint()
	}
	setup, ok := provider.(identityService)
	if ok {
		grant.NetworkSetup = setup.TakeNetworkSetupRequest()
		grant.Discovery = setup.TakePairingDiscoveryRequest()
	}
	if user == "" && !grant.Discovery {
		return
	}
	err = s.endpoint.write(c, "result", h.Nonce[:], result{Code: "ok", Grant: grant})
	if err != nil {
		return
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-session.Done():
			return
		case <-tick.C:
			if user != "" && provider.DirectoryOwner() != user {
				return
			}
		}
	}
}

type Personal struct {
	networkSetup, discovery atomic.Bool
	view                    atomic.Pointer[directoryView]
	syncing                 atomic.Bool
	changed                 chan struct{}
	followUp                atomic.Bool
	*Display
	session  context.Context
	endpoint Endpoint
	grant    sessionGrant
}

func (d *Display) Unlock(ctx context.Context) (*Personal, error) {
	e, err := Discover(d.root)
	if err != nil {
		return nil, err
	}
	session, cancel := context.WithCancel(ctx)
	var control net.Conn
	reply, err := e.request(session, command{Method: "authorize"}, &control, nil)
	if err != nil || reply.Grant == nil || len(reply.Grant.Token) != 64 || (reply.Grant.User == "" && !reply.Grant.Discovery) || control == nil {
		cancel()
		if control != nil {
			_ = control.Close()
		}
		return nil, errors.New("personal session was not authorized")
	}
	context.AfterFunc(session, func() {
		_ = control.Close()
	})
	go func() {
		var b [1]byte
		_, _ = control.Read(b[:])
		cancel()
	}()
	p := &Personal{Display: d, session: session, endpoint: e, grant: *reply.Grant, changed: make(chan struct{}, 1)}
	p.networkSetup.Store(reply.Grant.NetworkSetup)
	p.discovery.Store(reply.Grant.Discovery)
	return p, nil
}

func (p *Personal) Context() context.Context {
	return p.session
}

func (p *Personal) Changed() <-chan struct{} {
	return p.changed
}

// Wake only this lease's directory reader. An acknowledged local choice can
// precede worker confirmation, so allow one extra read without polling faster.
func (p *Personal) participationChanged() {
	signal := func() {
		if p.session.Err() == nil {
			select {
			case p.changed <- struct{}{}:
			default:
			}
		}
	}
	signal()
	if p.followUp.CompareAndSwap(false, true) {
		time.AfterFunc(1500*time.Millisecond, func() {
			p.followUp.Store(false)
			signal()
		})
	}
}

func (p *Personal) call(ctx context.Context, req personalRequest) (personalResult, error) {
	if p.session.Err() != nil {
		return personalResult{}, ErrPeer
	}
	op, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(p.session, cancel)
	defer stop()
	reply, err := p.endpoint.exchange(op, command{Method: "personal", Access: p.grant.Token, Personal: &req})
	if err != nil || reply.Personal == nil || p.session.Err() != nil {
		if req.Action == "workspace" && req.Work != nil && req.Work.Action == "save" {
			return personalResult{}, domain.ErrSaveUnconfirmed
		}
		return personalResult{}, ErrUnavailable
	}
	if reply.Personal.Failed {
		return *reply.Personal, ErrUnavailable
	}
	return *reply.Personal, nil
}

// Keep owner errors and partial file contents out of failed display replies.
func workspaceFailure(action string, err error) personalResult {
	switch {
	case errors.Is(err, domain.ErrWorkerDenied):
		return personalResult{Notice: "workspace_denied"}
	case action == "run" && errors.Is(err, domain.ErrTaskChanged):
		return personalResult{Notice: "task_changed"}
	case (action == "save" || action == "rebase") && errors.Is(err, domain.ErrWorkspaceConflict):
		return personalResult{Notice: "base_changed"}
	}
	return personalResult{}
}

func workspaceReply(action string, r personalResult, err error) (domain.WorkspaceView, error) {
	if err == nil {
		return r.Workspace, nil
	}
	switch {
	case r.Notice == "workspace_denied":
		err = domain.ErrWorkerDenied
	case action == "run" && r.Notice == "task_changed":
		err = domain.ErrTaskChanged
	case (action == "save" || action == "rebase") && r.Notice == "base_changed":
		err = domain.ErrWorkspaceConflict
	}
	return domain.WorkspaceView{}, err
}

// Also discard partial replies from older services that send no notice.
func terminalReply(r personalResult, err error) (domain.WorkspaceView, error) {
	if err == nil {
		return r.Workspace, nil
	}
	if r.Notice == "terminal_unavailable" {
		return domain.WorkspaceView{}, domain.ErrUnavailable
	}
	return domain.WorkspaceView{}, err
}
