//go:build gui

// Merges authenticated planning snapshots on the HUD thread while preserving open drafts.
// Durable sends and renames carry the signed-in user and the original stable turn ID.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"reflect"
	"slices"
	"strings"
	"time"
)

type planningStore interface {
	PlanningUser() string
	SavedPlanningView(context.Context, string, string, bool) (domain.PlanningView, error)
	PlanningView(context.Context, string, string) (domain.PlanningView, error)
	SavePlanning(context.Context, string, string, domain.GlobalRequest) error
}
type planningRead struct {
	user, id string
	view     domain.PlanningView
	err      error
	local    bool
}
type planningSync struct {
	user, notice string
	failedSend   bool
	readNotice   string
	checked      bool
	cancelRead   context.CancelFunc
	pending      chan planningRead
	next         time.Time
}

func (g *Game) savePlanningOperation(op string, q domain.GlobalRequest) bool {
	g.planning.sync.failedSend = op == "global-post"
	store, ok := g.runtimeInfo.Queries.(planningStore)
	if !ok {
		g.planning.sync.notice = "Planning storage is unavailable on this device."
		g.layoutDirty = true
		return false
	}
	p := &g.planning.sync
	user := store.PlanningUser()
	if user != p.user || user == "" {
		p.notice = "Unlock your personal identity to send."
		g.layoutDirty = true
		return false
	}
	if op == "global-post" {
		q.Knowledge = g.chatKnowledge(true)
	}
	if op == "global-post" || op == "global-terminal-result" {
		pane := g.planning.terminals[modelAddress{session: q.Session}]
		if pane != nil {
			q.Bindings.Terminal, q.Bindings.Permission = pane.selected, pane.permission
		}
		q.Bindings.Mode = g.chatShellMode(modelAddress{session: q.Session})
	}
	err := store.SavePlanning(context.Background(), user, op, q)
	if err != nil {
		p.notice = err.Error()
		g.layoutDirty = true
		return false
	}

	p.pending = nil
	p.next = time.Time{}
	p.notice = ""
	return true
}
func (g *Game) pollPlanning() {
	store, ok := g.runtimeInfo.Queries.(planningStore)
	if !ok {
		return
	}
	p := &g.planning.sync
	user := store.PlanningUser()
	if user != p.user {
		g.detachPlanning()
		g.planning = planningUI{sync: planningSync{user: user}}
		g.globalDraft = ""
		g.newPlanning()
		p = &g.planning.sync
	}
	if user == "" || g.shell.Snapshot().ActiveTab().ID() != hud.TabGlobalSession {
		return
	}
	id := ""
	if g.planning.current != nil && g.planning.page != "history" {
		id = g.planning.current.ID
	}
	if p.pending != nil {
		select {
		case r := <-p.pending:
			if r.local {
				if r.user == user && r.id == id && r.err == nil {
					g.mergePlanning(r.view, r.local)
				}
				return
			}
			p.pending = nil
			if r.user == user && r.id == id {
				notice := r.view.ReadNotice
				if r.err != nil {
					notice = strings.TrimSpace(notice + "\nCould not finish the local and cluster read: " + r.err.Error())
				} else {
					g.mergePlanning(r.view, r.local)
				}
				if !p.checked || p.readNotice != notice {
					g.layoutDirty = true
				}
				p.checked = true
				p.readNotice = notice
			}
			p.next = time.Now().Add(2 * time.Second)
		default:
		}
		return
	}
	if time.Now().Before(p.next) {
		return
	}
	result := make(chan planningRead, 2)
	p.pending = result
	parent := g.projects.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	p.cancelRead = cancel
	read := store.PlanningView
	desktop, ok := store.(interface {
		PlanningDesktopView(context.Context, string, string) (domain.PlanningView, error)
	})
	if ok && g.desktopPlanning() {
		read = desktop.PlanningDesktopView
	}
	// Only hydrate missing content on entry. Already displayed content stays in place.
	history := (id == "" || g.desktopPlanning()) && !p.checked
	transcript := !p.checked && id != "" && g.planning.current.loading
	g.projects.workers.Go(func() {
		defer cancel()
		if history || transcript {
			selected := ""
			if transcript {
				selected = id
			}
			v, e := store.SavedPlanningView(ctx, user, selected, history)
			if !history {
				v.Headers = nil
			}
			result <- planningRead{user: user, id: id, view: v, err: e, local: true}
		}
		v, e := read(ctx, user, id)
		result <- planningRead{user: user, id: id, view: v, err: e}
	})
}
func (g *Game) mergePlanning(v domain.PlanningView, local bool) {
	p := &g.planning
	known := map[string]*planningSession{}
	for _, s := range p.sessions {
		known[s.ID] = s
	}
	unconfirmed := map[string]*planningSession{}
	for _, draft := range p.unsent {
		if draft.retryTurn != "" {
			unconfirmed[draft.ID] = draft
		}
	}
	if p.current != nil && p.current.retryTurn != "" {
		unconfirmed[p.current.ID] = p.current
	}
	for _, h := range v.Headers {
		s := known[h.ID]
		if s == nil && unconfirmed[h.ID] != nil {
			s = unconfirmed[h.ID]
			s.loading = true
			p.sessions = append(p.sessions, s)
			p.forgetDraft(s)
			g.layoutDirty = true
		}
		if s == nil {
			s = &planningSession{ChatSession: domain.ChatSession{ChatHeader: h}, scroll: 1, loading: true}
			p.sessions = append(p.sessions, s)
			g.layoutDirty = true
		} else if !local && (s.Description != h.Description || s.Status != h.Status || !s.Updated.Equal(h.Updated)) {
			s.Updated = h.Updated
			s.Status = h.Status
			s.Description = h.Description
			g.layoutDirty = true
		}
	}
	slices.SortStableFunc(p.sessions, func(a, b *planningSession) int {
		return a.Started.Compare(b.Started)
	})
	if p.current != nil && v.Session != nil && p.current.ID == v.Session.ID {
		s := p.current
		if s.retryTurn != "" {
			for _, turn := range v.Session.Turns {
				if turn.ID != s.retryTurn || turn.Input != s.retryInput {
					continue
				}
				if g.globalDraft == s.retryInput {
					g.clearSubmittedDraft(s)
				}
				s.retryTurn, s.retryInput, s.retryParent = "", "", ""
				if p.sync.failedSend {
					p.sync.failedSend = false
					p.sync.notice = ""
				}
				break
			}
		}
		if !slices.Equal(p.current.checks, v.Checks) {
			p.current.checks = v.Checks
			g.layoutDirty = true
		}
		old := p.current.progress
		if old.Job != "" && old.Job == v.Progress.Job && old.Phase > v.Progress.Phase {
			v.Progress.Phase = old.Phase
			v.Progress.Worker = old.Worker
		}
		if p.current.queuedDecision != v.QueuedDecision || p.current.progress != v.Progress || p.current.syncReason != v.SyncReason || p.current.loading || !reflect.DeepEqual(p.current.ChatSession, *v.Session) || p.current.acknowledged != v.Acknowledged {
			p.current.queuedDecision = v.QueuedDecision
			p.current.progress = v.Progress
			p.current.syncReason = v.SyncReason
			p.current.loading = false
			p.current.ChatSession = *v.Session
			p.current.acknowledged = v.Acknowledged
			g.layoutDirty = true
		}
	}
}
