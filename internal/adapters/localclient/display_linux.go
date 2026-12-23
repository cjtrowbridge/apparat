// Attach the desktop HUD to a daemon without opening node files or acquiring
// ownership. Only read operations rediscover a restarted service automatically.
package localclient

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type Display struct {
	root        string
	mu          sync.Mutex
	window      *domain.WindowSnapshot
	preferences *domain.Preferences
}

func Attach(ctx context.Context, root string) (*Display, error) {
	d := &Display{root: root}
	_, err := d.LocalStatus(ctx)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (d *Display) LocalStatus(ctx context.Context) (domain.DesktopStatus, error) {
	e, err := Discover(d.root)
	if err != nil {
		return domain.DesktopStatus{}, err
	}
	return e.Status(ctx)
}

func (d *Display) Changed() <-chan struct{} {
	// The existing service projection also polls on a bounded interval.
	return nil
}

func (d *Display) List(ctx context.Context) ([]domain.Service, error) {
	e, err := Discover(d.root)
	if err != nil {
		return nil, err
	}
	reply, err := e.exchange(ctx, command{Method: "services"})
	if err != nil || reply.Code != "ok" {
		return nil, ErrUnavailable
	}
	return reply.Services, nil
}

func (e Endpoint) Preferences(ctx context.Context) (domain.Preferences, error) {
	err := e.check()
	if err != nil {
		return domain.Preferences{}, err
	}
	reply, err := e.exchange(ctx, command{Method: "display"})
	if err != nil || reply.Code != "ok" || reply.Preferences == nil || !reply.Preferences.Valid() {
		return domain.Preferences{}, ErrUnavailable
	}
	return *reply.Preferences, nil
}

func (e Endpoint) CheckDisplayEdit(ctx context.Context, edit domain.DisplayEdit) error {
	_, err := e.call(ctx, command{Method: "display-check", Display: &edit})
	return err
}

func (e Endpoint) ChangeDisplay(ctx context.Context, edit domain.DisplayEdit) error {
	_, err := e.call(ctx, command{Method: "display-save", Display: &edit})
	return err
}

func (d *Display) Preferences(ctx context.Context) (domain.Preferences, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	e, err := Discover(d.root)
	if err != nil {
		return domain.Preferences{}, err
	}
	p, err := e.Preferences(ctx)
	if err == nil {
		d.preferences = &p
	}
	return p, err
}

func editID() string {
	var id [16]byte
	_, _ = rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func (d *Display) SavePreferences(ctx context.Context, p domain.Preferences) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.preferences == nil {
		return ErrUnavailable
	}
	e, err := Discover(d.root)
	if err != nil {
		return err
	}
	edit := domain.DisplayEdit{ID: editID(), Base: *d.preferences, State: p}
	err = e.ChangeDisplay(ctx, edit)
	if err != nil && ctx.Err() == nil && !errors.Is(err, domain.ErrWindowInvalid) && !errors.Is(err, domain.ErrWindowConflict) {
		err = d.reconcileDisplay(ctx, edit, err)
	}
	if err == nil {
		d.preferences = &p
	}
	return err
}

// A lost acknowledgment permits reads only. The accepted operation may
// already have been superseded by a different display.
func (d *Display) reconcileDisplay(ctx context.Context, edit domain.DisplayEdit, original error) error {
	e, err := Discover(d.root)
	if err != nil || e.CheckDisplayEdit(ctx, edit) != nil {
		return original
	}
	current, err := e.Preferences(ctx)
	if err != nil {
		return original
	}
	if current != edit.State {
		return domain.ErrWindowConflict
	}
	return nil
}

func (d *Display) WindowState(ctx context.Context) (domain.WindowState, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	e, err := Discover(d.root)
	if err != nil {
		return domain.WindowState{}, err
	}
	snapshot, err := e.ReadWindow(ctx)
	if err == nil {
		d.window = &snapshot
	}
	return snapshot.State, err
}

func (d *Display) SaveWindowState(ctx context.Context, w domain.WindowState) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.window == nil {
		return ErrUnavailable
	}
	e, err := Discover(d.root)
	if err != nil {
		return err
	}
	next, err := e.ChangeWindow(ctx, domain.WindowEdit{ID: editID(), Base: d.window.Revision, State: w})
	if err == nil {
		d.window = &next
	}
	return err
}

func (p *Personal) SavePreferences(ctx context.Context, next domain.Preferences) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.preferences == nil {
		return ErrUnavailable
	}
	edit := domain.DisplayEdit{ID: editID(), Base: *p.preferences, State: next}
	_, err := p.call(ctx, personalRequest{Action: "save-personal-display", PreferenceEdit: &edit})
	if err == nil {
		p.preferences = &next
	}
	return err
}
