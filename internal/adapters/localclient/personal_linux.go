// Map personal GUI operations to explicit application methods. Keep user
// identity and worker authorization on the owning side of the connection.
package localclient

import (
	"context"
	"errors"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type personalRequest struct {
	Registry               bool   `json:",omitempty"`
	Variant                string `json:",omitempty"`
	Source                 string `json:",omitempty"`
	Action                 string
	ID, Name, Host, Cursor string
	Settings               *domain.NetworkInterfaces
	PreferenceEdit         *domain.DisplayEdit
	Route                  domain.ClusterRoute
	Pools                  []string
	Project                *domain.LocalProjectSetup
	Git                    *domain.GitRequest
	Work                   *domain.WorkspaceRequest
	Thinking               domain.ThinkingLevel
	Size                   int
	Address                domain.ChatAddress
	Decision               *domain.TerminalDecision
	Model                  domain.ModelRef
	Edit                   *domain.ModelEdit
	Options                []domain.ModelOption
	Global                 *domain.GlobalRequest
	History                bool
}

type personalResult struct {
	Requests     []domain.DeviceRequest `json:",omitempty"`
	CatalogRetry bool                   `json:",omitempty"`
	Failed       bool
	Page         *pageView
	ID, Notice   string
	Directory    *directoryView
	Networks     domain.NetworkInterfaces
	Projects     []domain.Project
	Git          domain.GitStatus
	Providers    []domain.GitProvider
	Workspace    domain.WorkspaceView
	Options      []domain.ModelOption
	Settings     domain.ModelSettings
	Header       domain.ChatHeader
	Planning     domain.PlanningView
}

type personalService interface {
	consent
	directoryService
	identityService
	SpeechModel(context.Context) (string, error)
	SetSpeechModel(context.Context, string) error
	ProjectCatalog(context.Context) ([]domain.Project, domain.CatalogStatus, error)
	ProjectPage(context.Context, string, string) ([]domain.Project, error)
	ProjectDefault(context.Context) (string, error)
	SetProjectDefault(context.Context, string) error
	StoreProject(context.Context, string, string, string) error
	RemoveProject(context.Context, string) error
	SetupLocalProject(context.Context, domain.LocalProjectSetup, func(string)) (string, error)
	GitProviders(context.Context, string) ([]domain.GitProvider, error)
	GitSession(context.Context, string) (func(context.Context, domain.GitRequest) (domain.GitStatus, error), error)
	Workspace(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)
	ChatTerminal(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)
	NetworkInterfaces(context.Context, string, *domain.NetworkInterfaces) (domain.NetworkInterfaces, error)
	AvailableChatModels(context.Context) ([]domain.ModelOption, error)
	ChatModelSettings(context.Context, string, string, domain.ModelRef, ...domain.ModelOption) (domain.ModelSettings, error)
	SaveChatModel(context.Context, domain.ModelEdit) (domain.ModelSettings, error)
	SaveSystemThinking(context.Context, domain.ThinkingLevel) error
	ChangePersonalDisplay(context.Context, domain.DisplayEdit) error
	ClusterPage(context.Context, domain.ClusterRoute) (domain.ClusterPage, error)
	ModelOperation(context.Context, string, domain.InferenceCommand) error
	ControlChat(context.Context, domain.ChatAddress, string, string, domain.ThinkingLevel, int) error
	ForkChat(context.Context, domain.ChatAddress, string) (domain.ChatHeader, error)
	DecideChatTerminal(context.Context, domain.ChatAddress, string, domain.TerminalDecision) error
	PlanningDesktopView(context.Context, string, string) (domain.PlanningView, error)
	PlanningView(context.Context, string, string) (domain.PlanningView, error)
	SavedPlanningView(context.Context, string, string, bool) (domain.PlanningView, error)
	SavePlanning(context.Context, string, string, domain.GlobalRequest) error
	RequestSync()
}

func (s *Server) handlePersonal(ctx context.Context, session *lease, q personalRequest) personalResult {
	n, ok := s.service.(personalService)
	var r personalResult
	var err error
	if !ok || ctx.Err() != nil || n.DirectoryOwner() == "" {
		return personalResult{Failed: true}
	}
	switch q.Action {
	case "device-requests", "device-decision":
		inbox, ok := s.service.(deviceInbox)
		if !ok {
			return personalResult{Failed: true}
		}
		if q.Action == "device-decision" {
			err = inbox.DecideDevice(ctx, q.ID, q.Name)
		} else {
			r.Requests, err = inbox.DeviceRequests(ctx)
		}
	case "review-diagnostics", "rename", "check-worker", "pair", "claim":
		return interactive(ctx, n, q)
	case "speech":
		r.ID, err = n.SpeechModel(ctx)
	case "save-speech":
		err = n.SetSpeechModel(ctx, q.ID)
	case "cluster":
		page, e := n.ClusterPage(ctx, q.Route)
		err = e
		if e == nil {
			r.Page = session.pages.encode(page)
		}
	case "page-action":
		err = session.pages.invoke(ctx, q)
		r.Notice = pageNotice(err)
	case "save-personal-display":
		if q.PreferenceEdit == nil {
			return personalResult{Failed: true}
		}
		err = n.ChangePersonalDisplay(ctx, *q.PreferenceEdit)
	case "directory":
		r.Directory, err = loadDirectory(ctx, n, q.Variant == directoryStatus, q.Name == directoryLogin)
	case "refresh":
		n.RequestSync()
	case "catalog":
		var status domain.CatalogStatus
		r.Projects, status, err = n.ProjectCatalog(ctx)
		r.Notice = status.Notice
		r.CatalogRetry = status.Retry
	case "projects":
		r.Projects, err = n.ProjectPage(ctx, q.Host, q.Cursor)
	case "default":
		r.ID, err = n.ProjectDefault(ctx)
	case "set-default":
		err = n.SetProjectDefault(ctx, q.ID)
	case "register":
		err = n.StoreProject(ctx, q.ID, q.Name, q.Host)
	case "remove":
		err = n.RemoveProject(ctx, q.ID)
	case "setup":
		if q.Project == nil {
			return personalResult{Failed: true}
		}
		r.ID, err = n.SetupLocalProject(ctx, *q.Project, nil)
	case "providers":
		r.Providers, err = n.GitProviders(ctx, q.Host)
	case "git":
		if q.Git == nil {
			return personalResult{Failed: true}
		}
		session, e := n.GitSession(ctx, q.Host)
		if e != nil {
			return personalResult{Failed: true}
		}
		r.Git, err = session(ctx, *q.Git)
	case "workspace", "terminal":
		if q.Work == nil {
			return personalResult{Failed: true}
		}
		if q.Action == "workspace" {
			r.Workspace, err = n.Workspace(ctx, *q.Work)
			if errors.Is(err, domain.ErrWorkerDenied) {
				r.Workspace = domain.WorkspaceView{}
				r.Notice = "workspace_denied"
			} else if errors.Is(err, domain.ErrTaskChanged) {
				r.Notice = "task_changed"
			}
		} else {
			r.Workspace, err = n.ChatTerminal(ctx, *q.Work)
			if err != nil {
				r.Workspace = domain.WorkspaceView{}
				if domain.TerminalTransportInterrupted(err) {
					r.Notice = "terminal_unavailable"
				}
			}
		}
	case "network":
		r.Networks, err = n.NetworkInterfaces(ctx, q.Host, q.Settings)
	case "models":
		r.Options, err = n.AvailableChatModels(ctx)
	case "model-settings":
		r.Settings, err = n.ChatModelSettings(ctx, q.ID, q.Name, q.Model, q.Options...)
	case "model-save":
		if q.Edit == nil {
			return personalResult{Failed: true}
		}
		r.Settings, err = n.SaveChatModel(ctx, *q.Edit)
	case "thinking":
		err = n.SaveSystemThinking(ctx, q.Thinking)
	case "install-model", "cancel-model":
		err = n.ModelOperation(ctx, q.Host, domain.InferenceCommand{Operation: q.Action, Source: q.Source, Variant: q.Variant, Registry: q.Registry, Model: q.Model, Pool: q.Name, ID: q.ID})
		if err != nil {
			r.Notice = domain.ModelErrorLabel(err)
		}
	case "control":
		err = n.ControlChat(ctx, q.Address, q.Name, q.ID, q.Thinking, q.Size)
	case "fork":
		r.Header, err = n.ForkChat(ctx, q.Address, q.ID)
	case "decision":
		if q.Decision == nil {
			return personalResult{Failed: true}
		}
		err = n.DecideChatTerminal(ctx, q.Address, q.ID, *q.Decision)
	case "planning":
		if q.History {
			r.Planning, err = n.PlanningDesktopView(ctx, n.DirectoryOwner(), q.ID)
		} else {
			r.Planning, err = n.PlanningView(ctx, n.DirectoryOwner(), q.ID)
		}
	case "saved-planning":
		r.Planning, err = n.SavedPlanningView(ctx, n.DirectoryOwner(), q.ID, q.History)
	case "save-planning":
		if q.Global == nil {
			return personalResult{Failed: true}
		}
		err = n.SavePlanning(ctx, n.DirectoryOwner(), q.Name, *q.Global)
	default:
		return personalResult{Failed: true}
	}
	r.Failed = err != nil
	return r
}

func (p *Personal) ProjectCatalog(ctx context.Context) ([]domain.Project, domain.CatalogStatus, error) {
	r, err := p.call(ctx, personalRequest{Action: "catalog"})
	return r.Projects, domain.CatalogStatus{Notice: r.Notice, Retry: r.CatalogRetry}, err
}

func (p *Personal) Projects(ctx context.Context) ([]domain.Project, error) {
	rows, _, err := p.ProjectCatalog(ctx)
	return rows, err
}

func (p *Personal) ProjectPage(ctx context.Context, host, cursor string) ([]domain.Project, error) {
	r, err := p.call(ctx, personalRequest{Action: "projects", Host: host, Cursor: cursor})
	return r.Projects, err
}

func (p *Personal) ProjectDefault(ctx context.Context) (string, error) {
	r, err := p.call(ctx, personalRequest{Action: "default"})
	return r.ID, err
}

func (p *Personal) SetProjectDefault(ctx context.Context, id string) error {
	_, err := p.call(ctx, personalRequest{Action: "set-default", ID: id})
	return err
}

func (p *Personal) StoreProject(ctx context.Context, id, path, account string) error {
	_, err := p.call(ctx, personalRequest{Action: "register", ID: id, Name: path, Host: account})
	return err
}

func (p *Personal) RemoveProject(ctx context.Context, id string) error {
	_, err := p.call(ctx, personalRequest{Action: "remove", ID: id})
	return err
}

func (p *Personal) SetupLocalProject(ctx context.Context, q domain.LocalProjectSetup, progress func(string)) (string, error) {
	if progress != nil {
		progress("Waiting for the local daemon to register the checkout…")
	}
	r, err := p.call(ctx, personalRequest{Action: "setup", Project: &q})
	return r.ID, err
}

func (p *Personal) GitProviders(ctx context.Context, host string) ([]domain.GitProvider, error) {
	r, err := p.call(ctx, personalRequest{Action: "providers", Host: host})
	return r.Providers, err
}

func (p *Personal) GitSession(ctx context.Context, host string) (func(context.Context, domain.GitRequest) (domain.GitStatus, error), error) {
	if ctx.Err() != nil || p.session.Err() != nil {
		return nil, ErrUnavailable
	}
	return func(call context.Context, q domain.GitRequest) (domain.GitStatus, error) {
		r, err := p.call(call, personalRequest{Action: "git", Host: host, Git: &q})
		return r.Git, err
	}, nil
}

func (p *Personal) Workspace(ctx context.Context, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	r, err := p.call(ctx, personalRequest{Action: "workspace", Work: &q})
	if err != nil && r.Notice == "workspace_denied" {
		return domain.WorkspaceView{}, domain.ErrWorkerDenied
	}
	if err != nil && q.Action == "run" && r.Notice == "task_changed" {
		return domain.WorkspaceView{}, domain.ErrTaskChanged
	}
	return r.Workspace, err
}

func (p *Personal) ChatTerminal(ctx context.Context, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	r, err := p.call(ctx, personalRequest{Action: "terminal", Work: &q})
	return terminalReply(r, err)
}

func (p *Personal) NetworkInterfaces(ctx context.Context, host string, selection *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	r, err := p.call(ctx, personalRequest{Action: "network", Host: host, Settings: selection})
	return r.Networks, err
}

func (p *Personal) AvailableChatModels(ctx context.Context) ([]domain.ModelOption, error) {
	r, err := p.call(ctx, personalRequest{Action: "models"})
	return r.Options, err
}

func (p *Personal) ChatModelSettings(ctx context.Context, project, session string, ref domain.ModelRef, options ...domain.ModelOption) (domain.ModelSettings, error) {
	r, err := p.call(ctx, personalRequest{Action: "model-settings", ID: project, Name: session, Model: ref, Options: options})
	return r.Settings, err
}

func (p *Personal) SaveChatModel(ctx context.Context, edit domain.ModelEdit) (domain.ModelSettings, error) {
	r, err := p.call(ctx, personalRequest{Action: "model-save", Edit: &edit})
	return r.Settings, err
}

func (p *Personal) SaveSystemThinking(ctx context.Context, level domain.ThinkingLevel) error {
	_, err := p.call(ctx, personalRequest{Action: "thinking", Thinking: level})
	return err
}

func (p *Personal) ModelOperation(ctx context.Context, worker string, q domain.InferenceCommand) error {
	if q.Operation != "install-model" && q.Operation != "cancel-model" {
		return errors.New("unsupported local model operation")
	}
	r, err := p.call(ctx, personalRequest{Action: q.Operation, Source: q.Source, Variant: q.Variant, Registry: q.Registry, Host: worker, Model: q.Model, Name: q.Pool, ID: q.ID})
	if err != nil {
		return domain.ModelError(r.Notice)
	}
	return err
}

func (p *Personal) ControlChat(ctx context.Context, address domain.ChatAddress, next, guidance string, level domain.ThinkingLevel, size int) error {
	_, err := p.call(ctx, personalRequest{Action: "control", Address: address, Name: next, ID: guidance, Thinking: level, Size: size})
	return err
}

func (p *Personal) ForkChat(ctx context.Context, address domain.ChatAddress, id string) (domain.ChatHeader, error) {
	r, err := p.call(ctx, personalRequest{Action: "fork", Address: address, ID: id})
	return r.Header, err
}

func (p *Personal) DecideChatTerminal(ctx context.Context, address domain.ChatAddress, id string, decision domain.TerminalDecision) error {
	_, err := p.call(ctx, personalRequest{Action: "decision", Address: address, ID: id, Decision: &decision})
	return err
}

func (p *Personal) PlanningUser() string {
	return p.DirectoryOwner()
}

func (p *Personal) PlanningView(ctx context.Context, user, id string) (domain.PlanningView, error) {
	return p.readPlanning(ctx, user, id, false)
}

func (p *Personal) PlanningDesktopView(ctx context.Context, user, id string) (domain.PlanningView, error) {
	return p.readPlanning(ctx, user, id, true)
}

func (p *Personal) readPlanning(ctx context.Context, user, id string, history bool) (domain.PlanningView, error) {
	if user == "" || user != p.PlanningUser() {
		return domain.PlanningView{}, ErrPeer
	}
	r, err := p.call(ctx, personalRequest{Action: "planning", ID: id, History: history})
	return r.Planning, err
}

func (p *Personal) SavedPlanningView(ctx context.Context, user, id string, history bool) (domain.PlanningView, error) {
	if user == "" || user != p.PlanningUser() {
		return domain.PlanningView{}, ErrPeer
	}
	r, err := p.call(ctx, personalRequest{Action: "saved-planning", ID: id, History: history})
	return r.Planning, err
}

func (p *Personal) SavePlanning(ctx context.Context, user, op string, q domain.GlobalRequest) error {
	if user == "" || user != p.PlanningUser() {
		return ErrPeer
	}
	_, err := p.call(ctx, personalRequest{Action: "save-planning", Name: op, Global: &q})
	return err
}

func (p *Personal) SpeechModel(ctx context.Context) (string, error) {
	r, err := p.call(ctx, personalRequest{Action: "speech"})
	return r.ID, err
}

func (p *Personal) SetSpeechModel(ctx context.Context, id string) error {
	_, err := p.call(ctx, personalRequest{Action: "save-speech", ID: id})
	return err
}
