// Serializes human approvals at the transcript owner and resumes on the bound terminal.
// The worker derives the command from the accepted transcript and rechecks host permissions.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
	"time"
	"unicode/utf8"
)

func (n *Runtime) DecideChatTerminal(ctx context.Context, a domain.ChatAddress, call string, d domain.TerminalDecision) error {
	if a.Project != "" {
		_, err := n.Workspace(ctx, domain.WorkspaceRequest{Action: "agent-terminal-decide", ProjectID: a.Project, Thread: a.Session, ID: a.Turn, Path: ".", Argument: call, Decision: &d})
		return err
	}
	user := n.PlanningUser()
	c, err := n.globalWriterClient(ctx, user, a.Session)
	if err != nil {
		return err
	}
	v, err := c.Inference(ctx, domain.InferenceCommand{Operation: "global-terminal-decide", Global: domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Input: call, Decision: &d}})
	if err != nil {
		return err
	}
	if v.Artifact == nil || v.Artifact.User != user || v.Artifact.Session.ID != a.Session {
		return errors.New("missing decision acknowledgement")
	}
	return n.database.PutGlobalArtifact(ctx, *v.Artifact, false)
}

func (n *Runtime) driveApprovedTerminal(ctx context.Context, work persistence.ChatWork, s domain.ChatSession) {
	w := s.TerminalWait()
	var v domain.WorkspaceView
	if s.Scope == domain.GlobalChat && domain.ValidID(s.Bindings.Checkout) && s.Bindings.Host != n.ChatTerminalDevice() {
		p := n.inference
		roster := p.votingRoster()
		for _, peer := range roster.Peers {
			if peer.ID != s.Bindings.Host {
				continue
			}
			c, err := p.peerClient(peer)
			if err != nil {
				return
			}
			r, err := c.Call(ctx, domain.InferenceCommand{Operation: "approved-terminal", ID: w.Job, Job: domain.InferenceJob{User: work.User}, Global: domain.GlobalRequest{Session: s.ID}})
			if err != nil || r.Terminal == nil {
				return
			}
			v = *r.Terminal
			break
		}
	} else {
		if s.Scope == domain.GlobalChat && !domain.ValidID(s.Bindings.Checkout) {
			return
		}
		project := work.Project
		if s.Scope == domain.GlobalChat {
			project = s.Bindings.Checkout
		}
		v = n.runApprovedTerminal(ctx, work.User, project, s, false)
	}
	if v.Detail == "" || v.Detail == "Running" {
		return
	}
	_, _ = n.withChat(ctx, work.Project, s.ID, nil, func(current *domain.ChatSession) (bool, error) {
		finished := current.FinishTerminalWait(w.Job, v.Report, v.Detail != "Exited 0")
		if finished && w.Open && v.Detail == "Exited 0" {
			current.Bindings.Terminal = w.Job
		}
		return finished, nil
	})
}

func (p *inferencePool) approvedTerminalPeer(ctx context.Context, caller string, q domain.InferenceCommand) (domain.InferenceReply, error) {
	a, err := p.db.GlobalArtifact(ctx, q.Job.User, q.Global.Session)
	s := a.Session
	w := s.TerminalWait()
	if err != nil || s.Home != caller || s.Bindings.Host != p.self || !domain.ValidID(s.Bindings.Checkout) || w == nil || w.Job != q.ID || w.Approver == "" {
		return domain.InferenceReply{}, httpapi.ErrDenied
	}
	v := p.runtime.runApprovedTerminal(ctx, a.User, s.Bindings.Checkout, s, false)
	return domain.InferenceReply{Terminal: &v}, nil
}

func (n *Runtime) drivePersonalApproval(ctx context.Context, user, id string, c *httpapi.WorkerClient) {
	a, err := n.database.GlobalArtifact(ctx, user, id)
	s := a.Session
	w := s.TerminalWait()
	if err != nil || s.Home != c.Worker || w == nil || w.Approver == "" || s.TerminalHost != n.ChatTerminalDevice() || domain.ValidID(s.Bindings.Checkout) {
		return
	}
	v := n.runApprovedTerminal(ctx, user, "", s, true)
	if v.Detail == "Running" || v.Detail == "" {
		return
	}
	t := s.Turns[len(s.Turns)-1]
	base := "ok"
	if w.Open && v.Detail == "Exited 0" {
		s.Bindings.Terminal = w.Job
	}
	if v.Detail != "Exited 0" {
		base = "failed"
	}
	_, _ = c.Inference(ctx, domain.InferenceCommand{Operation: "global-terminal-result", Global: domain.GlobalRequest{Session: id, Turn: w.Job, Input: v.Report, Base: base, Decision: t.Steps[len(t.Steps)-1].Decision, Bindings: s.Bindings}})
}

func (n *Runtime) runApprovedTerminal(ctx context.Context, user, project string, s domain.ChatSession, personal bool) domain.WorkspaceView {
	w := s.TerminalWait()
	t := s.Turns[len(s.Turns)-1]
	decision := t.Steps[len(t.Steps)-1].Decision
	fail := func(message string) domain.WorkspaceView {
		return domain.WorkspaceView{Detail: "Failed", Report: message}
	}
	if decision == nil {
		return fail("Missing approval")
	}
	q := domain.WorkspaceRequest{ProjectID: project, Path: ".", Thread: s.ID, ID: w.Job, Argument: w.Command, Approved: true, Decision: decision}
	prefix := "chat-terminal-"
	execute := func(q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
		if personal {
			return n.personalGlobalTerminal(ctx, user, q)
		}
		if n.inference == nil || s.Scope == domain.ProjectChat && s.Bindings.Sender == n.ChatTerminalDevice() && n.PlanningUser() == user {
			if n.PlanningUser() != user {
				return domain.WorkspaceView{}, httpapi.ErrDenied
			}
			return n.routeChatTerminal(ctx, q)
		}
		cluster, err := n.database.HostModelCluster(ctx)
		if err != nil {
			return domain.WorkspaceView{}, err
		}
		allowed, err := n.database.TerminalApproverAllowed(ctx, cluster, user, w.Approver)
		if err != nil || !allowed {
			return domain.WorkspaceView{}, httpapi.ErrDenied
		}
		controller := s.Bindings.Sender
		if s.Scope == domain.GlobalChat {
			controller = s.TerminalHost
			q.Action = "global-" + q.Action
		}
		access, err := n.database.CurrentAccess(ctx, cluster, user, controller)
		if err != nil {
			return domain.WorkspaceView{}, err
		}
		return n.ownerTerminal(ctx, access, q)
	}
	q.Action = prefix + "permissions"
	policy, err := execute(q)
	if err != nil {
		return fail(err.Error())
	}
	q.RelatedRun = s.Bindings.Terminal
	if q.RelatedRun == "" {
		q.RelatedRun = policy.Text
	}
	if !domain.ValidID(q.RelatedRun) {
		q.RelatedRun = s.ID
	}
	if !w.Open {
		q.Action = prefix + "result"
		previous, readErr := execute(q)
		if readErr == nil {
			return approvedCommandOutput(previous, false)
		}
	}
	q.Action = prefix + "shared-command"
	if decision.Kind == "automatic" {
		q.Action = prefix + "repeat-command"
		q.Approved = false
	}
	if decision.Kind == "always" {
		q.Action = prefix + "remember-command"
	}
	if w.Open {
		q.Action = prefix + "open"
	}
	if !w.Open {
		seconds := w.TimeoutSeconds
		if seconds <= 0 {
			seconds = int(time.Until(w.Deadline).Seconds())
			if seconds <= 0 {
				return fail("Command deadline expired.")
			}
		}
		q.Deadline = time.Now().Add(time.Duration(seconds) * time.Second)
	}
	v, err := execute(q)
	if err != nil {
		return fail(err.Error())
	}
	return approvedCommandOutput(v, w.Open)
}

func approvedCommandOutput(v domain.WorkspaceView, open bool) domain.WorkspaceView {
	if open {
		return domain.WorkspaceView{Detail: "Exited 0", Report: "Opened a fresh shell on the selected host. " + v.ComparedBase}
	}
	if v.Detail != "Running" {
		v.Report = v.Detail + "\n" + v.Report
		if len(v.Report) > 4096 {
			v.Report = strings.ToValidUTF8(v.Report[:4088], "�")
			for len(v.Report) > 4096 {
				_, size := utf8.DecodeLastRuneInString(v.Report)
				v.Report = v.Report[:len(v.Report)-size]
			}
		}
	}
	return v
}
