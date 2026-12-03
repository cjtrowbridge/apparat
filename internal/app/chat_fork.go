// Creates an independent transcript through a completed reply on the repository owner.
// Destination IDs fence retries. Forks copy recorded turns without scheduling their tools or model jobs.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"os"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func forkTranscript(source domain.ChatSession, turn, id string, list func(string) ([]domain.ChatHeader, error)) (domain.ChatSession, error) {
	at, err := domain.ChatTime(id)
	if err != nil || id == source.ID {
		return domain.ChatSession{}, errors.New("invalid fork destination")
	}
	end := 0
	for i, t := range source.Turns {
		if t.ID == turn && t.Reply != "" {
			end = i + 1
			break
		}
	}
	if end == 0 {
		return domain.ChatSession{}, errors.New("select a completed assistant reply")
	}
	used := map[string]bool{}
	cursor := ""
	for {
		page, err := list(cursor)
		if err != nil {
			return domain.ChatSession{}, err
		}
		for _, h := range page {
			used[h.Description] = true
		}
		if len(page) < 32 {
			break
		}
		cursor = page[len(page)-1].ID
	}
	base := source.Description
	for number := 0; ; number++ {
		prefix := "Forked: "
		if number > 0 {
			prefix = fmt.Sprintf("Forked(%d): ", number)
		}
		title := prefix + base
		if len(title) > 512 {
			title = strings.TrimSpace(strings.ToValidUTF8(title[:512], ""))
		}
		if !used[title] {
			source.Description = title
			break
		}
	}
	source.Bindings = domain.ChatBindings{}
	source.ContextOverride = 0
	source.ThinkingOverride = ""
	source.ForkSource = source.ID
	source.ForkTurn = turn
	source.ID = id
	source.Started = at
	source.Status = "done"
	source.Turns = source.Turns[:end:end]
	return source, source.Validate()
}

func forkMatches(s domain.ChatSession, source, turn string) error {
	if s.ForkSource != source || s.ForkTurn != turn {
		return errors.New("destination belongs to another conversation")
	}
	return nil
}

func projectFork(location string, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	var v domain.WorkspaceView
	existing, err := projectgit.WithChat(location, q.ID, nil, nil)
	if err == nil {
		return domain.WorkspaceView{Base: q.ID, Detail: existing.Description}, forkMatches(existing, q.Thread, q.Argument)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return v, err
	}
	source, err := projectgit.WithChat(location, q.Thread, nil, nil)
	if err != nil {
		return v, err
	}
	if source.Scope != domain.ProjectChat {
		return v, errors.New("select a project conversation")
	}
	fork, err := forkTranscript(source, q.Argument, q.ID, func(cursor string) ([]domain.ChatHeader, error) {
		return projectgit.ChatHeaders(location, cursor)
	})
	if err != nil {
		return v, err
	}
	_, err = projectgit.WithChat(location, q.ID, &fork.ChatHeader, func(s *domain.ChatSession) (bool, error) {
		s.Turns = fork.Turns
		return true, nil
	})
	return domain.WorkspaceView{Base: q.ID, Detail: fork.Description}, err
}

func (p *inferencePool) globalFork(ctx context.Context, access persistence.Access, q domain.GlobalRequest) (domain.InferenceReply, error) {
	var v domain.InferenceReply
	if !domain.ValidID(q.Destination) || q.Session == q.Destination || access.Device == "" {
		return v, errors.New("invalid fork destination or device")
	}
	p.forkMu.Lock()
	defer p.forkMu.Unlock()
	existing, err := p.db.GlobalArtifact(ctx, access.User, q.Destination)
	if err == nil {
		v.Headers = []domain.ChatHeader{existing.Session.ChatHeader}
		return v, forkMatches(existing.Session, q.Session, q.Turn)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return v, err
	}
	a, err := p.db.GlobalArtifact(ctx, access.User, q.Session)
	if err != nil {
		return v, err
	}
	fork, err := forkTranscript(a.Session, q.Turn, q.Destination, func(cursor string) ([]domain.ChatHeader, error) {
		return p.db.GlobalHeaders(ctx, access.User, cursor)
	})
	if err != nil {
		return v, err
	}
	fork.TerminalHost = access.Device
	fork.Home = p.self
	home, err := p.db.SessionHome(ctx, access.User, fork.ID, p.self)
	if err != nil {
		return v, err
	}
	if home != p.self {
		return v, errors.New("fork belongs to another writer")
	}
	_, err = p.runtime.withChat(ctx, "global/"+access.User, fork.ID, &fork.ChatHeader, func(s *domain.ChatSession) (bool, error) {
		if s.ForkSource != fork.ForkSource || s.ForkTurn != fork.ForkTurn {
			return false, errors.New("destination already exists")
		}
		s.Turns = fork.Turns
		return true, nil
	})
	v.Headers = []domain.ChatHeader{fork.ChatHeader}
	return v, err
}

func (n *Runtime) ForkChat(ctx context.Context, a domain.ChatAddress, id string) (domain.ChatHeader, error) {
	var h domain.ChatHeader
	if a.Project != "" {
		v, e := n.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-fork", Path: ".", Thread: a.Session, ProjectID: a.Project, Argument: a.Turn, ID: id})
		h.ID, h.Description = v.Base, v.Detail
		return h, e
	}
	user := n.PlanningUser()
	c, err := n.globalWriterClient(ctx, user, a.Session)
	if err != nil {
		return h, err
	}
	v, err := c.Inference(ctx, domain.InferenceCommand{Operation: "global-fork", Global: domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Destination: id}})
	if err != nil {
		return h, err
	}
	if len(v.Headers) != 1 || v.Headers[0].ID != id {
		return h, errors.New("missing fork acknowledgement")
	}
	_, err = n.database.SessionHome(ctx, user, id, v.Headers[0].Home)
	return v.Headers[0], err
}

func (n *Runtime) globalWriterClient(ctx context.Context, user, session string) (*httpapi.WorkerClient, error) {
	source, err := n.database.GlobalArtifact(ctx, user, session)
	if err != nil {
		return nil, err
	}
	roster, clients, reason := n.planningClients(ctx, user)
	home := source.Session.Home
	if home == "" {
		home, _ = n.database.SessionHome(ctx, user, session, "")
		if home == "" {
			home = roster.GlobalWriter(user, session)
		}
	}
	c := clients[home]
	if c == nil {
		return nil, fmt.Errorf("session writer unavailable: %s", reason)
	}
	if c.Access.User != user {
		return nil, errors.New("session identity changed")
	}
	return c, nil
}

// ControlChat addresses the turn observed by the initiating client, including on remote checkouts.
func (n *Runtime) ControlChat(ctx context.Context, a domain.ChatAddress, next, guidance string, thinking domain.ThinkingLevel, size int) error {
	if a.Project != "" {
		_, err := n.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-control", Path: ".", Thread: a.Session, ProjectID: a.Project, Base: a.Turn, ID: next, Argument: guidance, ContextSize: size, Thinking: thinking})
		return err
	}
	user := n.PlanningUser()
	c, err := n.globalWriterClient(ctx, user, a.Session)
	if err != nil {
		return err
	}
	v, err := c.Inference(ctx, domain.InferenceCommand{Operation: "global-control", Global: domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Destination: next, Input: guidance, ContextSize: size, Thinking: thinking}})
	if err != nil {
		return err
	}
	if v.Artifact == nil || v.Artifact.User != user || v.Artifact.Session.ID != a.Session {
		return errors.New("missing chat control acknowledgement")
	}
	// The acknowledgement is header-only. The normal read fetches the versioned transcript.
	return nil
}
