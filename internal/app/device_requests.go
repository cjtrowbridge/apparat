// Serialize incoming device approvals on the owner daemon, independent of HUD lifetime.
// A request belongs to one authenticated connection, device key, purpose and owner.
package app

import (
	"context"
	"errors"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

const requestLifetime = 5 * time.Minute

var errRequest = errors.New("device request unavailable, declined or expired")

type deviceInbox struct {
	sync.Mutex
	pending map[string]*devicePending
}
type devicePending struct {
	view     domain.DeviceRequest
	owner    string
	until    time.Time
	decision chan bool
	ctx      context.Context
}

// The elapsed deadline guards clock rollback. The displayed timestamp also
// expires across suspend on systems that pause the monotonic clock.
func (p *devicePending) live(now time.Time) bool {
	return p.ctx.Err() == nil && now.Before(p.until) && now.UnixMilli() < p.view.Expires
}

// Called with the inbox locked. Release stale slots before checking capacity
// even if the connection goroutine has not yet observed cancellation.
func (box *deviceInbox) prune(now time.Time) {
	for id, p := range box.pending {
		if !p.live(now) {
			delete(box.pending, id)
			p.decision <- false
		}
	}
}

func (n *Runtime) queueDevice(ctx context.Context, peer domain.PoolDevice, addr net.Addr, kind string, now time.Time) (*devicePending, error) {
	owner := n.DirectoryOwner()
	if owner == "" || n.database == nil || ctx.Err() != nil || n.Keys.State() != "unlocked" || peer.ID == identity.Fingerprint(n.Keys.Public()) || !domain.ValidDeviceName(peer.Host) || len(peer.ID) != 43 || kind != "relay" && kind != "identity" {
		return nil, errRequest
	}
	switch peer.OS {
	case "linux", "android", "darwin", "windows", "ios":
	default:
		return nil, errRequest
	}
	host, _, _ := net.SplitHostPort(addr.String())
	id, err := domain.NewID(now, nil)
	if err != nil {
		return nil, err
	}
	box := &n.requests
	box.Lock()
	defer box.Unlock()
	box.prune(time.Now())
	if len(box.pending) >= 4 || !n.database.RequestsAllowed(ctx, peer.ID) {
		return nil, errRequest
	}
	for _, p := range box.pending {
		if p.view.Device == peer.ID {
			return nil, errRequest
		}
	}
	until := now.Add(requestLifetime)
	view := domain.DeviceRequest{ID: id, Kind: kind, Device: peer.ID, Host: peer.Host, OS: peer.OS, Address: host, Expires: until.UnixMilli()}
	p := &devicePending{view: view, owner: owner, until: until, ctx: ctx, decision: make(chan bool, 1)}
	if box.pending == nil {
		box.pending = make(map[string]*devicePending)
	}
	box.pending[id] = p
	return p, nil
}

func (n *Runtime) DeviceRequests(ctx context.Context) ([]domain.DeviceRequest, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	box := &n.requests
	box.Lock()
	defer box.Unlock()
	box.prune(time.Now())
	var views []domain.DeviceRequest
	for _, p := range box.pending {
		if p.owner == n.DirectoryOwner() {
			views = append(views, p.view)
		}
	}
	slices.SortFunc(views, func(a, b domain.DeviceRequest) int {
		return int(a.Expires - b.Expires)
	})
	return views, nil
}

func (n *Runtime) DecideDevice(ctx context.Context, id, action string) error {
	box := &n.requests
	box.Lock()
	defer box.Unlock()
	box.prune(time.Now())
	p := box.pending[id]
	if p == nil || p.owner != n.DirectoryOwner() || ctx.Err() != nil || n.Keys.State() != "unlocked" {
		return errRequest
	}
	switch action {
	case "block":
		err := n.database.BlockDeviceRequests(ctx, p.view.Device)
		if err != nil {
			return err
		}
	case "approve", "deny":
	default:
		return errRequest
	}
	delete(box.pending, id)
	p.decision <- action == "approve"
	return nil
}

func (n *Runtime) clearDeviceRequests() {
	n.requests.Lock()
	defer n.requests.Unlock()
	for key, p := range n.requests.pending {
		delete(n.requests.pending, key)
		p.decision <- false
	}
}

// Close and unexpected input both cancel the pending request. The caller must
// recheck current worker authority before releasing any approved response.
func (n *Runtime) awaitDevice(ctx context.Context, c net.Conn, p *devicePending) bool {
	defer func() {
		n.requests.Lock()
		delete(n.requests.pending, p.view.ID)
		n.requests.Unlock()
	}()
	lost := make(chan struct{})
	go func() {
		var b [1]byte
		_, _ = c.Read(b[:])
		close(lost)
	}()
	timer := time.NewTimer(time.Until(p.until))
	defer timer.Stop()
	select {
	case <-lost:
	case <-timer.C:
	case <-ctx.Done():
	case ok := <-p.decision:
		return ok && ctx.Err() == nil && p.live(time.Now()) && n.DirectoryOwner() == p.owner && n.database.RequestsAllowed(ctx, p.view.Device)
	}
	return false
}
