//go:build linux && !android

// Exercise desktop methods through the private socket. The runtime owns the
// temporary database. Synthetic callbacks replace dialogs and external effects.
package app

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type methodDisplay struct {
	realDisplay
	events      chan string
	peerFailure *atomic.Bool
}

func (d methodDisplay) GUIPeers(ctx context.Context) ([]domain.PoolDevice, error) {
	if d.peerFailure.Load() {
		return []domain.PoolDevice{{ID: "partial"}}, domain.ErrUnavailable
	}
	return d.Runtime.GUIPeers(ctx)
}

func (d methodDisplay) WorkerDirectory(ctx context.Context) ([]domain.ClusterDevice, error) {
	if d.peerFailure.Load() {
		return []domain.ClusterDevice{{AccessDenied: true, Admin: true, Fingerprint: "worker"}}, nil
	}
	return d.Runtime.WorkerDirectory(ctx)
}

func (d methodDisplay) List(context.Context) ([]domain.Service, error) {
	return []domain.Service{{Name: "fixture"}}, nil
}

func (d methodDisplay) LocalDiagnostics(_ context.Context, issue bool) (string, string, error) {
	if issue {
		return "fixture", "synthetic", nil
	}
	return "fixture", "", nil
}

func (d methodDisplay) ModelOperation(_ context.Context, worker string, q domain.InferenceCommand) error {
	if worker != "worker" || q.Pool != "pool" || q.Model.Name != "fixture" || q.ID != "request" {
		return domain.ErrUnavailable
	}
	d.events <- q.Operation
	return nil
}

func (d methodDisplay) EditScreenName(context.Context, identity.Dialog) {
	d.events <- "rename"
}

func (d methodDisplay) CheckWorker(_ context.Context, worker string, _ identity.Dialog) {
	d.events <- "check/" + worker
}

func (d methodDisplay) PairDialog(_ context.Context, network, host string, _ identity.Dialog) {
	d.events <- "pair/" + network + "/" + host
}

func (d methodDisplay) RequestSync() {
	d.events <- "refresh"
}

func (d methodDisplay) NetworkInterfaces(_ context.Context, host string, next *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	if host != "worker" || next == nil || next.Revision != "old" || !slices.Equal(next.Transit, []string{"relay"}) {
		return domain.NetworkInterfaces{}, domain.ErrUnavailable
	}
	return domain.NetworkInterfaces{Revision: "new", Selected: next.Transit}, nil
}

func (d methodDisplay) SetupLocalProject(_ context.Context, q domain.LocalProjectSetup, _ func(string)) (string, error) {
	return q.Mode + "/" + q.Parent + "/" + q.Name, nil
}

func (d methodDisplay) StoreProject(_ context.Context, id, path, account string) error {
	d.events <- "store/" + id + "/" + path + "/" + account
	return nil
}

func (d methodDisplay) RemoveProject(_ context.Context, id string) error {
	d.events <- "remove/" + id
	return nil
}

func (d methodDisplay) GitProviders(_ context.Context, host string) ([]domain.GitProvider, error) {
	return []domain.GitProvider{{Name: host}}, nil
}

func (d methodDisplay) GitSession(_ context.Context, host string) (func(context.Context, domain.GitRequest) (domain.GitStatus, error), error) {
	return func(_ context.Context, q domain.GitRequest) (domain.GitStatus, error) {
		return domain.GitStatus{State: host + "/" + q.Provider + "/" + q.Operation}, nil
	}, nil
}

func (d methodDisplay) AvailableChatModels(context.Context) ([]domain.ModelOption, error) {
	return []domain.ModelOption{{Model: domain.ModelRef{Name: "fixture"}, Fresh: true}}, nil
}

func (d methodDisplay) ChatModelSettings(_ context.Context, project, session string, ref domain.ModelRef, opts ...domain.ModelOption) (domain.ModelSettings, error) {
	if project != "project" || session != "session" || len(opts) != 1 || opts[0].Model != ref || !opts[0].Fresh {
		return domain.ModelSettings{}, domain.ErrUnavailable
	}
	return domain.ModelSettings{Session: ref}, nil
}

func (d methodDisplay) SaveChatModel(_ context.Context, q domain.ModelEdit) (domain.ModelSettings, error) {
	if q.Project != "project" || q.Session != "session" || q.ContextSize == nil || *q.ContextSize != 8192 {
		return domain.ModelSettings{}, domain.ErrUnavailable
	}
	return domain.ModelSettings{Session: q.Model}, nil
}

func (d methodDisplay) SaveSystemThinking(_ context.Context, level domain.ThinkingLevel) error {
	d.events <- "thinking/" + string(level)
	return nil
}

func (d methodDisplay) ControlChat(_ context.Context, a domain.ChatAddress, action, id string, level domain.ThinkingLevel, size int) error {
	if a.Project != "project" || a.Session != "session" || action != "stop" || id != "request" || level != "medium" || size != 8192 {
		return domain.ErrUnavailable
	}
	d.events <- "control"
	return nil
}

func (d methodDisplay) ForkChat(_ context.Context, a domain.ChatAddress, id string) (domain.ChatHeader, error) {
	return domain.ChatHeader{ForkSource: a.Session, ForkTurn: id}, nil
}

func (d methodDisplay) PlanningView(_ context.Context, owner, id string) (domain.PlanningView, error) {
	return domain.PlanningView{Acknowledged: owner == d.DirectoryOwner() && id == "session"}, nil
}

func (d methodDisplay) SavePlanning(_ context.Context, owner, op string, q domain.GlobalRequest) error {
	if owner != d.DirectoryOwner() || q.Session != "session" {
		return domain.ErrUnavailable
	}
	d.events <- "planning/" + op
	return nil
}

func TestAttachedMethodScope(t *testing.T) {
	ctx := t.Context()
	n, _, _, _, _, _ := meshWorkspace(t)
	root := displayRoot(t)
	n.config.DesktopService = true
	n.config.RootDir = root
	consent := &fixtureConsent{Runtime: n}
	d := methodDisplay{realDisplay{n, consent}, make(chan string, 16), &atomic.Bool{}}
	server, err := localclient.Publish(ctx, root, d)
	mustInference(t, err)
	defer server.Close()
	display, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	list, err := display.List(ctx)
	mustInference(t, err)
	if len(list) != 1 || list[0].Name != "fixture" {
		t.Fatal("missing service response")
	}
	checkDisplayCalls(t, display, root)
	_, err = display.Unlock(ctx)
	if err == nil {
		t.Fatal("unapproved display gained a lease")
	}
	consent.approved.Store(true)
	session, cancel := context.WithCancel(ctx)
	defer cancel()
	p, err := display.Unlock(session)
	mustInference(t, err)
	want := func(expected string) {
		t.Helper()
		select {
		case got := <-d.events:
			if got != expected {
				t.Fatal("wrong dispatch", expected)
			}
		case <-time.After(4 * time.Second):
			t.Fatal("missing dispatch", expected)
		}
	}
	checkDisplaySettings(t, p, n)
	if p.Changed() == nil || p.Context().Err() != nil {
		t.Fatal("missing private display session")
	}
	_, err = p.WorkerDirectory(ctx)
	mustInference(t, err)
	peers, err := p.GUIPeers(ctx)
	mustInference(t, err)
	if len(peers) == 0 || p.LocalClusterDevice().ID != n.LocalClusterDevice().ID || p.ChatTerminalDevice() != p.DeviceFingerprint() || p.ProjectHostname() != n.ProjectHostname() || p.LocalInventory().Port != n.LocalInventory().Port {
		t.Fatal("inconsistent personal directory")
	}
	d.peerFailure.Store(true)
	workers, err := p.WorkerDirectory(ctx)
	mustInference(t, err)
	peers, err = p.GUIPeers(ctx)
	if !errors.Is(err, localclient.ErrUnavailable) || peers != nil || len(workers) != 1 || !workers[0].AccessDenied || workers[0].Admin {
		t.Fatal("partial peer failure masked worker withdrawal")
	}
	d.peerFailure.Store(false)
	_, err = p.WorkerDirectory(ctx)
	mustInference(t, err)
	peers, err = p.GUIPeers(ctx)
	mustInference(t, err)
	if len(peers) == 0 {
		t.Fatal("paired devices did not recover")
	}
	_, err = p.Projects(ctx)
	mustInference(t, err)
	p.EditName()
	want("rename")
	p.CheckWorker("worker")
	want("check/worker")
	p.PairPersonal("link", "peer")
	want("pair/link/peer")
	p.RequestSync()
	want("refresh")
	selection := &domain.NetworkInterfaces{Revision: "old", Transit: []string{"relay"}}
	reply, err := p.NetworkInterfaces(ctx, "worker", selection)
	mustInference(t, err)
	if reply.Revision != "new" || !slices.Equal(reply.Selected, selection.Transit) {
		t.Fatal("wrong network reply")
	}
	_, err = p.NetworkInterfaces(ctx, "other", selection)
	if err == nil {
		t.Fatal("lost network refusal")
	}
	id, err := p.SetupLocalProject(ctx, domain.LocalProjectSetup{Mode: "empty", Parent: "parent", Name: "fixture"}, nil)
	mustInference(t, err)
	if id != "empty/parent/fixture" {
		t.Fatal("setup arguments changed")
	}
	mustInference(t, p.StoreProject(ctx, "project", "path", "account"))
	want("store/project/path/account")
	providers, err := p.GitProviders(ctx, "host")
	mustInference(t, err)
	if len(providers) != 1 || providers[0].Name != "host" {
		t.Fatal("wrong provider")
	}
	git, err := p.GitSession(ctx, "host")
	mustInference(t, err)
	status, err := git(ctx, domain.GitRequest{Provider: "fixture", Operation: "status"})
	mustInference(t, err)
	if status.State != "host/fixture/status" {
		t.Fatal("wrong Git target")
	}
	mustInference(t, p.RemoveProject(ctx, "project"))
	want("remove/project")
	checkDisplayModels(t, p, want)
	cancel()
	peers, err = p.GUIPeers(ctx)
	if err == nil || len(peers) != 0 || p.LocalClusterDevice().ID != "" || p.ChatTerminalDevice() != "" || p.ProjectHostname() != "" || p.ScreenName() != "" {
		t.Fatal("closed lease retained the directory")
	}
	_, err = git(ctx, domain.GitRequest{Operation: "status"})
	if err == nil || p.RemoveProject(ctx, "project") == nil || p.SetSpeechModel(ctx, "late") == nil {
		t.Fatal("closed lease accepted a personal operation")
	}
	speech, err := n.SpeechModel(ctx)
	mustInference(t, err)
	if speech != "fixture" || len(d.events) != 0 {
		t.Fatal("stale operation reached owner")
	}
}

func checkDisplayCalls(t *testing.T, display *localclient.Display, root string) {
	t.Helper()
	ctx := t.Context()
	e, err := localclient.Discover(root)
	mustInference(t, err)
	for _, issue := range []bool{false, true} {
		reply, err := e.Diagnostics(ctx, issue)
		mustInference(t, err)
		if reply.Address != "fixture" || (reply.Token == "synthetic") != issue {
			t.Fatal("unexpected local diagnostic response")
		}
	}
	if display.Changed() != nil {
		t.Fatal("display-only access inherited personal events")
	}
	window, err := display.WindowState(ctx)
	mustInference(t, err)
	window.Width, window.Height = 1280, 800
	mustInference(t, display.SaveWindowState(ctx, window))
	got, err := display.WindowState(ctx)
	mustInference(t, err)
	if got != window {
		t.Fatal("window edit did not persist")
	}
}

func checkDisplaySettings(t *testing.T, p *localclient.Personal, n *Runtime) {
	t.Helper()
	ctx := t.Context()
	if p.DeviceFingerprint() == "" || p.DeviceFingerprint() != n.DeviceFingerprint() {
		t.Fatal("device identity changed")
	}
	prefs, err := p.Preferences(ctx)
	mustInference(t, err)
	prefs.Overlay = !prefs.Overlay
	mustInference(t, p.SavePreferences(ctx, prefs))
	actual, err := n.Preferences(ctx)
	mustInference(t, err)
	if actual != prefs {
		t.Fatal("owner did not receive personal settings")
	}
	mustInference(t, p.SetSpeechModel(ctx, "fixture"))
	speech, err := p.SpeechModel(ctx)
	mustInference(t, err)
	if speech != "fixture" {
		t.Fatal("wrong speech selection")
	}
	mustInference(t, p.SetProjectDefault(ctx, "fixture"))
	account, err := p.ProjectDefault(ctx)
	mustInference(t, err)
	if account != "fixture" || p.SetProjectDefault(ctx, "bad account") == nil {
		t.Fatal("project account validation mismatch")
	}
	requests, err := p.DeviceRequests(ctx)
	mustInference(t, err)
	if len(requests) != 0 || p.DecideDevice(ctx, "missing", "approve") == nil {
		t.Fatal("unknown device accepted")
	}
}

func checkDisplayModels(t *testing.T, p *localclient.Personal, want func(string)) {
	t.Helper()
	ctx := t.Context()
	options, err := p.AvailableChatModels(ctx)
	mustInference(t, err)
	if len(options) != 1 || options[0].Model.Name != "fixture" {
		t.Fatal("model choices changed")
	}
	model := options[0].Model
	for _, op := range []string{"install-model", "cancel-model"} {
		q := domain.InferenceCommand{Operation: op, Model: model, Pool: "pool", ID: "request"}
		mustInference(t, p.ModelOperation(ctx, "worker", q))
		want(op)
	}
	settings, err := p.ChatModelSettings(ctx, "project", "session", model, options...)
	mustInference(t, err)
	size := 8192
	saved, err := p.SaveChatModel(ctx, domain.ModelEdit{Project: "project", Session: "session", Model: model, ContextSize: &size})
	mustInference(t, err)
	if settings.Session != model || saved.Session != model {
		t.Fatal("model changed in transit")
	}
	mustInference(t, p.SaveSystemThinking(ctx, "medium"))
	want("thinking/medium")
	a := domain.ChatAddress{Project: "project", Session: "session"}
	mustInference(t, p.ControlChat(ctx, a, "stop", "request", "medium", size))
	want("control")
	header, err := p.ForkChat(ctx, a, "turn")
	mustInference(t, err)
	if header.ForkSource != a.Session || header.ForkTurn != "turn" {
		t.Fatal("fork target changed")
	}
	view, err := p.PlanningView(ctx, p.PlanningUser(), a.Session)
	mustInference(t, err)
	q := domain.GlobalRequest{Session: a.Session}
	if !view.Acknowledged || !errors.Is(p.SavePlanning(ctx, "other", "wrong", q), localclient.ErrPeer) {
		t.Fatal("planning owner check failed")
	}
	mustInference(t, p.SavePlanning(ctx, p.PlanningUser(), "post", q))
	want("planning/post")
}
