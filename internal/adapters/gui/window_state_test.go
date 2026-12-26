//go:build gui

// Model two displays sharing one revisioned geometry record. A stale write
// must not keep a later resize from being saved or overwrite another display.
package gui

import (
	"context"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type placementFixture struct {
	state         domain.WindowState
	stale         bool
	readErr       error
	reads, writes int
}

func (p *placementFixture) WindowState(context.Context) (domain.WindowState, error) {
	p.reads++
	if p.readErr == nil {
		p.stale = false
	}
	return p.state, p.readErr
}

func (p *placementFixture) SaveWindowState(_ context.Context, w domain.WindowState) error {
	p.writes++
	if p.stale {
		return domain.ErrWindowConflict
	}
	p.state = w
	return nil
}

func TestPlacementConflict(t *testing.T) {
	winner := domain.WindowState{Width: 820, Height: 580}
	stale := domain.WindowState{Width: 850, Height: 630}
	fresh := domain.WindowState{Width: 901, Height: 651}
	store := &placementFixture{state: winner, stale: true}
	g := &Game{}
	g.window.store = store
	g.window.latest = stale
	g.flushPlacement()
	if store.state != winner || store.reads != 1 || store.writes != 1 {
		t.Fatal("conflict must reload without replacing the other display", store)
	}
	g.flushPlacement()
	if store.state != winner || store.writes != 1 {
		t.Fatal("retried rejected placement")
	}
	g.window.latest = fresh
	g.flushPlacement()
	if store.state != fresh || store.writes != 2 {
		t.Fatal("new resize did not use current revision")
	}

	for _, move := range []bool{false, true} {
		pending := &placementFixture{state: winner, stale: true}
		g.window = windowTracker{store: pending, latest: stale}
		g.window.startSave(stale)
		want, writes := winner, 1
		if move {
			want, writes = fresh, 2
			g.window.latest = fresh
		}
		g.flushPlacement()
		if pending.reads != 1 || pending.state != want || pending.writes != writes {
			t.Fatal("wrong placement after pending conflict at shutdown", move, pending)
		}
	}
	offline := &placementFixture{state: winner, stale: true, readErr: context.DeadlineExceeded}
	if settlePlacement(offline, stale) != context.DeadlineExceeded || offline.writes != 1 || offline.state != winner {
		t.Fatal("failed reload treated as settled")
	}
}
