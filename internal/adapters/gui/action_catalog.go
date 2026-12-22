//go:build gui

// Projects the current HUD and workspace destinations into addressable navigation actions.
// Invocation resolves the address again before entering the existing selection path.
package gui

import (
	"context"
	"ebe-boilerplate/surface"
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

type catalogAction struct {
	hud.Destination
	open func()
}

type registerAction func(kind, owner, id, name, path string, open func())

func (g *Game) actionCatalog() []catalogAction {
	actions := append(g.terminalClipboardActions(), g.planning.resultActions...)
	if g.planning.composerAction != nil && !g.planning.composerButton.GetWidget().Disabled {
		actions = append(actions, g.planning.composerAction())
	}
	add := func(kind, owner, id, name, path string, open func()) {
		key := hud.ActionAddress{Operation: "open", Kind: kind, Owner: owner, Target: id}
		actions = append(actions, catalogAction{hud.Destination{Address: key, Name: name, Path: path}, open})
	}
	g.bubbleActions(add)
	g.deviceAlertActions(add)
	g.refreshActions(add)
	g.matrixActions(add)
	g.modelActions(add)
	g.terminalActions(add)
	for index, tab := range g.shell.Snapshot().Tabs {
		if !tab.Descriptor.Enabled || !tab.Descriptor.Visible {
			continue
		}
		owner := string(tab.ID())
		add("tab", "", owner, tab.Title(), "Tabs / "+tab.Title(), func() {
			g.selectTab(index, nil)
		})
		switch tab.ID() {
		case hud.TabGlobalSession:
			g.planningActions(add, index, tab)
		case "stmpck":
			g.registerGameActions(add, index, owner)
		case hud.TabSettings:
			g.registerSettingsActions(add, index, g.desktopSettings(tab))
		default:
			g.registerSectionActions(add, index, tab)
		}
	}
	return actions
}
func (g *Game) registerGameActions(add registerAction, index int, owner string) {
	for id, name := range surface.GameNames() {
		add("game", owner, strconv.Itoa(id), name, "STMPCK / "+name, func() {
			g.selectTab(index, nil)
			session := g.gallerySession()
			for session.Settings || session.Selected >= 0 {
				session.Back()
			}
			session.SetTab(0)
			session.Open(slices.Index(session.Order(), id))
		})
	}
}
func (g *Game) registerSettingsActions(add registerAction, index int, tab hud.Tab) {
	owner := string(tab.ID())
	for _, section := range tab.Sections {
		add("section", owner, section.ActionID, section.Title, "Settings / "+section.Title, func() {
			g.prefs.titlePicker = false
			g.prefs.thinkingPicker = false
			g.prefs.reveal = section.ActionID
			g.selectTab(index, nil)
		})
	}
	attached := g.displayOnly()
	if !attached {
		add("screen", owner, "title-model", "Choose naming model", "Settings / Chat session names / Choose naming model", func() {
			g.selectTab(index, nil)
			g.openTitleModels()
		})
		add("settings", owner, "title-download", "Toggle automatic naming model download", "Settings / Chat session names / Toggle automatic naming model download", func() {
			p := g.prefs.Preferences
			p.DownloadTitleModel = !p.DownloadTitleModel
			g.savePreferences(p)
		})
		g.thinkingSettingsActions(add, index)
		if g.prefs.titlePicker {
			for _, name := range g.prefs.titleChoices {
				add("title-model", owner, name, name, "Settings / Chat session names / "+name, func() {
					g.chooseTitleModel(name)
				})
			}
		}
	}
	if g.runtimeInfo.EditName != nil && g.serviceProjection.ScreenName != "" {
		add("screen", owner, "edit-name", "Edit screen name", "Settings / Personal identity / Edit screen name", g.editName)
	}
	if runtime.GOOS == "linux" && !attached {
		add("screen", owner, "api-hosting", networkTitle, "Settings / Network interfaces / "+networkTitle, g.configureAPI)
	}
	add("screen", owner, "actions", "Command directory", "Settings / Voice Commands / Command directory", g.openActionBrowser)
}
func (g *Game) registerSectionActions(add registerAction, index int, tab hud.Tab) {
	owner := string(tab.ID())
	if tab.ID() == hud.TabCluster {
		add("screen", owner, "cluster-settings", "Cluster settings", "Cluster / Cluster settings", func() {
			g.selectTab(index, nil)
			g.openClusterSettings()
		})
		f := g.clusterTop()
		if f != nil {
			g.poolActions(add, index, f)
			for _, o := range f.page.Options {
				if o.Run != nil && f.route.Page == "performance" {
					add("performance-command", owner, o.Label, o.Label, "Cluster / Performance / "+o.Label, func() {
						g.clusterSelect(o)
					})
				}
				if o.Run != nil && o.Route.Page == "pool-add-user" {
					add("pool-grant-confirm", o.Route.Worker, o.Route.Pool+"/"+o.Route.Target, o.Label, "Cluster / "+o.Route.Pool+" / Add authorized user / "+o.Label, func() {
						g.selectTab(index, nil)
						g.clusterSelect(o)
					})
				}
				if o.Run == nil {
					r := o.Route
					key, _ := json.Marshal(r)
					add("cluster-page", r.Worker, string(key), o.Label, "Cluster / "+f.page.Title+" / "+o.Label, func() {
						g.selectTab(index, nil)
						g.clusterSelect(o)
					})
				}
			}
		}
	}
	if tab.ID() == hud.TabProjects && g.projects.store != nil && g.projects.pending == nil && g.selectedSections[hud.TabProjects] == 1 {
		w := &g.projects.wizard
		if w.mode == "clone" && (strings.HasPrefix(w.host, "worker-") || w.host == "local") {
			value := &w.remoteAccount
			if w.host == "local" {
				value = &g.projects.account
			}
			for _, o := range g.accountOptions(w.host, value) {
				add("project-github-account", w.host, o.id, o.label, "Projects / New Project / GitHub account / "+o.label, func() {
					g.selectTab(index, nil)
					o.run()
				})
			}
		}
		action := g.remoteCloneOption()
		if action != nil {
			add("project-host-clone", w.host, g.projects.repo, action.label, "Projects / New Project / "+action.label, action.run)
		}
		for _, choice := range g.projectChoices() {
			add("project-setup-"+choice.step, g.projects.wizard.host, choice.id, choice.label, "Projects / New Project / "+choice.label, func() {
				g.selectTab(index, nil)
				g.chooseProject(choice)
			})
		}
	}
	counts := make(map[string]int)
	if tab.ID() == hud.TabProjects {
		for _, p := range g.projects.rows {
			counts[hud.CommandWords(p.Name)]++
		}
	}
	for i, s := range g.presentedTab(tab).Sections {
		if s.IsSelectorHeading() || (s.ProjectID != "" && s.ProjectID == g.projects.withdrawnProject) {
			continue
		}
		kind, key := "section", s.ActionID
		switch {
		case s.ProjectID != "":
			kind, key = "project", s.ProjectID
		case s.ContentKind == hud.ContentChat:
			kind = "chat"
		case projectEntryAction(s.ContentKind):
			key = string(s.ContentKind)
		case s.ContentKind == hud.ContentProject || s.ContentKind == hud.ContentPipeline:
			kind = "project"
		}
		path := tab.Title() + " / " + s.Title
		for _, opt := range g.deviceManagementLinks(s.ActionID) {
			key, _ := json.Marshal(opt.Route)
			kind := "device-pools"
			if opt.Route.Page == "remove-worker" || opt.Route.Page == "worker-endpoint" {
				kind = opt.Route.Page
			}
			if opt.Route.Page == "ollama" {
				kind = "configure-ollama"
			}
			if opt.Route.Page == "performance" {
				kind = "performance"
			}
			if opt.Route.Page == "rename" || opt.Route.Page == "rename-local" {
				kind = "rename-device"
			}
			add(kind, owner, string(key), opt.Label+" for "+s.Title, path+" / "+opt.Label, func() {
				g.selectTab(index, nil)
				g.selectSection(tab.ID(), i)
				g.clusterOpen(opt.Route)
			})
		}
		opt := g.participationLink(s.ActionID)
		if tab.ID() == hud.TabCluster && opt.Label != "" {
			add("device-participation", owner, s.ActionID, opt.Label+" "+s.Title, path+" / "+opt.Label, func() {
				g.selectTab(index, nil)
				g.applyParticipation(opt)
			})
		}
		check := g.workerAction(s.ActionID, g.runtimeInfo.CheckWorker)
		if tab.ID() == hud.TabCluster && check != nil {
			add("check-worker-access", owner, s.ActionID, "Check my access to "+s.Title, path+" / Check my access", check)
		}
		pool := g.workerPage(s.ActionID, "work", false)
		if tab.ID() == hud.TabCluster && pool != nil {
			add("worker-pool-tasks", owner, s.ActionID, "Pool tasks on "+s.Title, path+" / Pool tasks", func() {
				g.selectTab(index, nil)
				g.selectSection(tab.ID(), i)
				pool()
			})
		}
		manage := g.workerPage(s.ActionID, "worker-settings", true)
		if tab.ID() == hud.TabCluster && manage != nil {
			add("manage-worker", owner, s.ActionID, "Manage "+s.Title, path+" / Worker settings", func() {
				g.selectTab(index, nil)
				g.selectSection(tab.ID(), i)
				manage()
			})
		}
		if s.ActionID == "add-new-device" {
			g.claimActions(add, owner, path)
			if g.canOfferPair() {
				add("personal-pair-offer", owner, g.lan.device, "Pair another personal device", path+" / Pair another personal device", g.offerPair)
			}
			for _, name := range g.discoverableNames() {
				label := g.discoveryLabel(name)
				if g.lan.claim == nil && g.runtimeInfo.PairPersonal != nil {
					add("personal-pair-receive", owner, g.candidateID(name), "Receive my identity from "+label, path+" / "+label+" / Receive my identity", func() {
						g.pairFrom(name)
					})
				}
				g.registerClaimStart(add, owner, path, name, label, func() {
					g.selectTab(index, nil)
					g.selectSection(tab.ID(), i)
				})
				add("discovered-host", owner, g.candidateID(name), label, path+" / "+label, func() {
					g.selectTab(index, nil)
					g.selectSection(tab.ID(), i)
					g.openPeer(name)
				})
			}
		}
		name := s.Title
		if s.ProjectID != "" {
			p := g.projects.rows[i-len(projectEntrySections)]
			name = p.Name
			if counts[hud.CommandWords(p.Name)] > 1 {
				path += " (" + p.Location + ")"
			}
			if p.Available {
				g.registerWorkspaceActions(add, index, i, p, path)
			}
		}
		add(kind, owner, key, name, path, func() {
			g.selectTab(index, nil)
			g.selectSection(tab.ID(), i)
		})
	}
}
func (g *Game) registerWorkspaceActions(add registerAction, index, i int, p domain.Project, path string) {
	selectWorkspace := func() {
		if g.projects.workspace.id != p.ID {
			g.projects.workspace = workspacePanel{id: p.ID, dir: ".", mode: "files"}
		}
		g.selectTab(index, nil)
		g.selectSection(hud.TabProjects, i)
	}
	for _, dest := range workspaceDestinations {
		add("workspace", p.ID, dest.mode, dest.label+" for "+p.Name, path+" / "+dest.label, func() {
			selectWorkspace()
			g.openWorkspaceTab(dest.mode, dest.action)
		})
	}
	file := &g.projects.workspace
	if file.id == p.ID && file.mode == "file" && !file.readOnly && !file.editing && g.projects.pending == nil {
		add("workspace-edit", p.ID, file.path, "Edit "+file.path, path+" / Editor / "+file.path, func() {
			selectWorkspace()
			g.beginDocumentEdit(file)
		})
	}
	if p.RemoteHost == "" {
		add("workspace", p.ID, "changes", "Changes for "+p.Name, path+" / Changes", func() {
			selectWorkspace()
			g.workspaceGo("changes", "changes")
		})
	}
	if g.projects.pending == nil {
		add("workspace", p.ID, "new-thread", "New conversation for "+p.Name, path+" / Chat / New conversation", func() {
			selectWorkspace()
			g.newProjectChat()
		})
	}
	if file.id == p.ID && file.mode == "conversation" && file.agentThread && !file.chatDraft && g.projects.pending == nil {
		add("workspace", p.ID, "rename-thread", "Edit session title", path+" / Chat / Edit session title", g.renameProjectChat)
		add("workspace", p.ID, "refresh-chat", "Refresh conversation", path+" / Chat / Refresh conversation", func() {
			g.workspaceRequest("chat")
		})
	}
	if file.id == p.ID && file.mode == "chat" && file.cursor != "" && g.projects.pending == nil {
		add("workspace", p.ID, "older-chats", "Older sessions", path+" / Chat / Older sessions", func() {
			g.workspaceRequest("older-sessions")
		})
	}
	threads := p.Threads
	if file.id == p.ID && file.mode == "chat" && file.choices != nil {
		threads = file.choices
	}
	if len(threads) == 0 && !(file.id == p.ID && file.mode == "chat" && (file.readingChat != "" || file.readIssue != "")) {
		threads = []domain.WorkspaceChoice{{ID: "General", Label: "General"}}
	}
	w := &g.projects.workspace
	if w.id == p.ID && w.mode == "conversation" && !w.chatDraft && w.thread != "" && !slices.ContainsFunc(threads, func(t domain.WorkspaceChoice) bool {
		return t.ID == w.thread
	}) {
		current := domain.LocalThreadChoice(w.thread)
		if w.agentThread {
			current.Label = w.threadTitle
			current.State = "session"
		}
		threads = append(slices.Clone(threads), current)
	}
	for _, thread := range threads {
		add("chat", p.ID, thread.ID, thread.Label, path+" / Chat / "+thread.Label, func() {
			selectWorkspace()
			g.openProjectConversation(thread)
		})
	}
}
func (g *Game) openConversation(id string) {
	g.projects.workspace.chatDraft = false
	g.projects.workspace.threadTitle = domain.LocalThreadChoice(id).Label
	g.projects.workspace.agentThread = false
	g.projects.workspace.setThread(id)
	g.workspaceGo("conversation", "chat")
}
func (g *Game) queryActions(query string, voice bool) hud.ActionMatches {
	actions := g.actionCatalog()
	destinations := make([]hud.Destination, 0, len(actions))
	for _, a := range actions {
		destinations = append(destinations, a.Destination)
	}
	return hud.QueryActions(destinations, query, voice)
}
func (g *Game) invokeAction(id hud.ActionAddress) {
	for _, a := range g.actionCatalog() {
		if a.Address != id {
			continue
		}
		if (id.Owner == string(hud.TabProjects) || id.Kind == "workspace" || id.Kind == "chat" && id.Owner != string(hud.TabComrades)) && g.projects.pending != nil {
			g.actionNotice("Projects is busy. Try again when the current operation finishes.", nil)
			return
		}
		g.closeActionScreen()
		a.open()
		return
	}
	g.actionNotice("That destination is no longer available.", nil)
}

// During the initial registry read, an apparent unique name may still collide.
func (g *Game) awaitProjectCatalog() bool {
	f := &g.projects
	if f.store == nil || !f.catalogInitialized || f.catalogLoaded {
		return false
	}
	if f.pending == nil {
		g.changeProjects(func(context.Context) error {
			return nil
		})
	}
	return true
}
func (g *Game) openProjectConversation(item domain.WorkspaceChoice) {
	g.projects.workspace.chatDraft = false
	g.projects.workspace.setThread(item.ID)
	g.projects.workspace.agentThread = item.State == "session"
	g.projects.workspace.threadTitle = item.Label
	g.workspaceGo("conversation", "chat")
}
