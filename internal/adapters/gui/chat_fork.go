//go:build gui

// Opens the independently stored fork only if its source is still the active conversation.
// A failed request retains its destination ID for a safe retry after a lost acknowledgement.
package gui

import (
	"context"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type forkResult struct {
	header domain.ChatHeader
	err    error
}
type forkRequest struct {
	address    domain.ChatAddress
	id, notice string
	result     chan forkResult
}

func (g *Game) forkReply(a domain.ChatAddress) {
	store, ok := g.runtimeInfo.Queries.(interface {
		ForkChat(context.Context, domain.ChatAddress, string) (domain.ChatHeader, error)
	})
	if !ok {
		g.planning.fork = forkRequest{address: a, notice: "Chat storage is unavailable."}
		g.layoutDirty = true
		return
	}
	f := &g.planning.fork
	current, ok := g.modelAddress()
	if !ok || current.project != a.Project || current.session != a.Session || f.result != nil {
		return
	}
	if f.id == "" || f.address != a {
		id, err := domain.NewID(time.Now(), nil)
		if err != nil {
			return
		}
		f.id, f.address = id, a
	}
	id := f.id
	result := make(chan forkResult, 1)
	f.result = result
	f.notice = "Creating fork…"
	g.layoutDirty = true
	g.projects.workers.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		h, err := store.ForkChat(ctx, a, id)
		result <- forkResult{h, err}
	})
}

func (g *Game) chatForkStatus(project, session string) string {
	f := g.planning.fork
	if f.address.Project == project && f.address.Session == session {
		return f.notice
	}
	return ""
}

func (g *Game) pollChatFork() {
	f := &g.planning.fork
	select {
	case r := <-f.result:
		f.result = nil
		a := f.address
		g.layoutDirty = true
		if r.err != nil {
			f.notice = "Could not open the fork. Select Fork here to retry. " + r.err.Error()
			return
		}
		*f = forkRequest{}
		current, ok := g.modelAddress()
		if !ok || current.project != a.Project || current.session != a.Session {
			return
		}
		if a.Project != "" {
			g.openProjectConversation(domain.WorkspaceChoice{ID: r.header.ID, Label: r.header.Description, State: "session"})
			return
		}
		s := &planningSession{ChatSession: domain.ChatSession{ChatHeader: r.header}, scroll: 1, loading: true}
		g.planning.sessions = append(g.planning.sessions, s)
		g.openPlanning(s)
	default:
	}
}
