# Desktop migration inventory

Starting point for [M0](daemon-migration.md). These are declared entry points. Conditional reachability and actual rendered controls require separate evidence. Review differences with the page catalog when changing a declaration.

## Top-level navigation

- `TabComrades, Label: "Comrades"`
- `TabProjects, Label: "Projects"`
- `TabCluster, Label: "Cluster"`
- `TabResearch, Label: "Research"`
- `"stmpck", Label: "STMPCK"`
- `TabGlobalSession, Label: "Apparat Global Planning Agent"`
- `TabSettings, Label: "Settings"`

## Settings

- `updates` → SE-01.check
- `personal-identity` → SE-02.name
- `api-configuration` → SE-03.card
- `command-directory` → SE-04.directory
- `thinking-default` → SE-05.thinking
- `session-names` → SE-05.naming
- `hud-configuration` → SE-06.appearance
- `navigation-layout` → SE-06.navigation SE-06.window
- `speech-recognition` → SE-06.speech
- `bindings` → SE-06.bindings
- `diagnostics` → SE-09.doctor SE-09.smoke SE-09.logs SE-09.verify
- `local-daemon` → SE-07.status SE-07.startup SE-07.activity SE-07.diagnostics SE-07.repair

## Game setup destinations

- `0 Merge`
- `1 Snake`
- `2 Territory`
- `3 Linear`
- `4 Bounce`
- `5 Flow`
- `6 Caliban`
- `7 Bloom`
- `8 Echo`
- `9 Brick`
- `10 Planets`
- `11 Drift`
- `12 Stack`
- `13 Deduction`
- `14 Bubble Volley`
- `15 Wave`
- `16 Crossing`
- `17 Shift`

## Action provider registrations

- `action_catalog.go / actionCatalog / "tab", "", owner, tab.Title(), "Tabs / "+tab.Title()` → SH-01.tabs
- `action_catalog.go / registerGameActions / "game", owner, strconv.Itoa(id), name, "STMPCK / "+name` → GA-01.setup
- `action_catalog.go / registerSettingsActions / "section", owner, section.ActionID, section.Title, "Settings / "+section.Title` → SE-10.actions
- `action_catalog.go / registerSettingsActions / "screen", owner, "title-model", "Choose naming model", "Settings / Chat session names / Choose naming model"` → SE-05.naming
- `action_catalog.go / registerSettingsActions / "settings", owner, "title-download", "Toggle automatic naming model download", "Settings / Chat session names / Toggle automatic naming model download"` → SE-05.naming
- `action_catalog.go / registerSettingsActions / "title-model", owner, name, name, "Settings / Chat session names / "+name` → SE-05.model
- `action_catalog.go / registerSettingsActions / "screen", owner, "edit-name", "Edit screen name", "Settings / Personal identity / Edit screen name", g.editName` → SE-02.edit
- `action_catalog.go / registerSettingsActions / "screen", owner, "actions", "Command directory", "Settings / Voice Commands / Command directory", g.openActionBrowser` → SE-04.directory
- `action_catalog.go / registerSectionActions / "screen", owner, "cluster-settings", "Cluster settings", "Cluster / Cluster settings"` → CL-04.settings CL-13.clustergear CL-13.statusgear
- `action_catalog.go / registerSectionActions / "performance-command", owner, key, name, path` → CL-14.recent CL-14.paired CL-14.recording CL-14.export
- `action_catalog.go / registerSectionActions / "pool-grant-confirm", o.Route.Worker, o.Route.Pool+"/"+o.Route.Target, o.Label, "Cluster / "+o.Route.Pool+" / Add authorized user / "+o.Label` → CL-09.users
- `action_catalog.go / registerSectionActions / "cluster-page", r.Worker, string(key), o.Label, "Cluster / "+f.page.Title+" / "+o.Label` → CL-04.settings CL-04.people CL-04.groups CL-04.person CL-04.group CL-04.access CL-02.devices CL-09.policy CL-10.detail CL-14.records
- `action_catalog.go / registerSectionActions / "project-github-account", w.host, o.id, o.label, "Projects / New Project / GitHub account / "+o.label` → PR-03.account
- `action_catalog.go / registerSectionActions / "project-host-clone", w.host, g.projects.repo, action.label, "Projects / New Project / "+action.label, action.run` → PR-03.checkout
- `action_catalog.go / registerSectionActions / "project-setup-"+choice.step, g.projects.wizard.host, choice.id, choice.label, "Projects / New Project / "+choice.label` → PR-01.new PR-02.device PR-02.search PR-04.folder
- `action_catalog.go / registerSectionActions / kind, owner, string(key), opt.Label+" for "+s.Title, path+" / "+opt.Label` → CL-09.devices CL-08.remove CL-07.alternate CL-06.providers CL-14.overview CL-02.localname CL-02.clustername
- `action_catalog.go / registerSectionActions / "device-participation", owner, opt.address, opt.Label+" "+s.Title, path+" / "+opt.Label` → CL-07.pause CL-07.rejoin
- `action_catalog.go / registerSectionActions / "check-worker-access", owner, s.ActionID, "Check my access to "+s.Title, path+" / Check my access", check` → CL-04.access
- `action_catalog.go / registerSectionActions / "worker-pool-tasks", owner, s.ActionID, "Pool tasks on "+s.Title, path+" / Pool tasks"` → CL-10.work
- `action_catalog.go / registerSectionActions / "manage-worker", owner, s.ActionID, "Manage "+s.Title, path+" / Worker settings"` → CL-07.registration
- `action_catalog.go / registerSectionActions / "personal-pair-offer", owner, g.lan.device, "Pair another personal device", path+" / Pair another personal device", g.offerPair` → CL-05.send
- `action_catalog.go / registerSectionActions / "personal-pair-receive", owner, g.candidateID(name), "Receive my identity from "+label, path+" / "+label+" / Receive my identity"` → CL-05.receive
- `action_catalog.go / registerSectionActions / "discovered-host", owner, g.candidateID(name), label, path+" / "+label` → CL-05.discovery
- `action_catalog.go / registerSectionActions / kind, owner, key, name, path` → SH-01.stack PR-01.list PR-07.general
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, dest.mode, dest.label+" for "+p.Name, path+" / "+dest.label` → PR-06.chat PR-06.files PR-06.terminal PR-06.tasks
- `action_catalog.go / registerWorkspaceActions / "workspace-edit", p.ID, file.path, "Edit "+file.path, path+" / Editor / "+file.path` → PR-12.edit
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "changes", "Changes for "+p.Name, path+" / Changes"` → PR-13.changes
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "new-thread", "New conversation for "+p.Name, path+" / Chat / New conversation"` → PR-17.new
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "rename-thread/"+file.thread, "Edit session title", path+" / Chat / Edit session title", g.renameProjectChat` → PR-17.rename
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "refresh-chat/"+file.thread, "Refresh conversation", path+" / Chat / Refresh conversation"` → PR-06.chat
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "older-chats/"+file.cursor, "Older sessions", path+" / Chat / Older sessions"` → PR-07.older
- `action_catalog.go / registerWorkspaceActions / "chat", p.ID, thread.ID, thread.Label, path+" / Chat / "+thread.Label` → PR-07.index
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "fork", "Fork here", "Chat / Selected reply / Fork here", t.info.fork` → PR-07.fork AG-01.conversation
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "copy", "Copy message", "Chat / Selected message / Copy", t.copy` → PR-17.copy
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "copy-selection", "Copy selection", "Chat / Selected message / Copy selection"` → PR-17.copy
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "info", "Message information", "Chat / Selected message / Information", t.open` → PR-17.info
- `chat_speech.go / messageSpeechAction / "chat-message", t.info.id, id, label, "Chat / Selected message / "+label, t.speak` → PR-17.playback PR-09.playback AG-01.playback
- `chat_terminal_layout.go / terminalActions / "chat-view", owner, "bottom", "Jump to bottom", "Chat / Jump to bottom"` → PR-06.chat AG-02.conversation
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "review-"+wait.Job, "Review pending command", "Chat / Review pending command"` → PR-10.approve AG-01.permissions
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "retry-decision-"+job, "Retry decision delivery", "Chat / Retry decision delivery"` → PR-10.repeat AG-01.permissions
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "denial-message-"+wait.Job, "Deny with message", "Chat / Deny with message"` → PR-10.reject AG-01.permissions
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "review-exact-"+wait.Job, "Review exact command approval", "Chat / Review exact command approval"` → PR-10.approve AG-01.permissions
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "back", "Back to chat", "Chat / Permissions / Back"` → PR-09.permissions AG-01.permissions
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "permissions", "Chat permissions", "Chat / Permissions"` → PR-09.permissions AG-01.permissions
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "view-"+o.view, o.name, "Chat / "+o.name` → PR-10.terminal AG-02.terminal
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "new-host-account", "New terminal", "Chat / New terminal"` → PR-10.terminal AG-02.terminal
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "sessions", "Terminal sessions", "Chat / Terminal sessions"` → PR-10.terminal AG-02.terminal
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "new-host-account", "New local host-account terminal", "Chat / Terminal sessions / New local host-account terminal"` → PR-10.terminal AG-02.terminal
- `chat_terminal_layout.go / terminalActions / "chat-terminal-session", owner, item.ID, item.Label, "Chat / Terminal sessions / "+item.Label` → PR-10.terminal AG-02.terminal
- `device_alerts.go / deviceAlertActions / "device-request", string(hud.TabCluster), r.ID, title, "Cluster / "+title+" / "+r.Device[:min(8, len(r.Device))]` → CL-05.alert
- `lan_claim.go / registerClaimStart / "claim-dialog", owner, g.candidateID(name), "Claim "+label, path+" / "+label+" / Claim host"` → CL-05.trust
- `lan_claim.go / claimActions / "claim-dialog", owner, id, "Check worker identity", path+" / Check worker identity", g.directClaim` → CL-05.manual
- `lan_claim.go / claimActions / "claim-decision", owner, fmt.Sprintf("claim/%d/%x/%s", c.revision, sha256.Sum256([]byte(q.Message)), choice), choice, path+" / "+g.lan.selected+" / "+choice` → CL-05.trust CL-05.replacement
- `model_labels.go / modelActions / "chat-model", owner, "choose", "Choose chat model", "Project chat / Choose model", g.openModels` → PR-18.picker
- `model_labels.go / modelActions / "chat-model", owner, "cancel", "Cancel model selection", "Chat / Model / Cancel"` → PR-18.cancel AG-01.model
- `model_labels.go / modelActions / "chat-model", owner, t.key("save"), "Save for this chat", "Chat / Model / Save"` → PR-18.save AG-01.model
- `model_labels.go / modelActions / "chat-model", owner, t.key("default"), "Set as default", "Chat / Model / Set default"` → PR-18.default AG-01.model
- `model_labels.go / modelActions / "choose-model", owner, string(key), label, path` → PR-18.picker AG-01.model
- `model_matrix.go / matrixActions / "matrix", "cluster", k.id, k.title+" models by host", path` → CL-12.text CL-12.decision CL-12.image CL-12.tts CL-12.stt CL-12.video
- `model_matrix.go / matrixActions / operation, d.Fingerprint, k.id+"/"+name+"/"+opt.Label+"/"+opt.ModelRevision, opt.Label+" "+name, path+" / "+name+" / "+hostHeading(d, names)+" / "+opt.Label` → CL-12.text CL-12.decision CL-12.image CL-12.tts CL-12.stt CL-12.video
- `network_interfaces.go / registerNetworkActions / "screen", owner, "api-hosting", networkTitle, path+networkTitle, g.configureAPI` → SE-03.selector
- `network_interfaces.go / registerNetworkActions / "screen", owner, "review-diagnostics", diagnosticTitle, path+diagnosticTitle, g.reviewDiagnostics` → SE-07.diagnostics
- `planning.go / planningActions / "planning", owner, id, name, tab.Title()+" / "+name` → AG-02.sessions AG-02.conversation AG-02.terminal AG-01.model
- `planning.go / planningActions / "planning-draft", owner, draft.ID, label, tab.Title()+" / "+label` → AG-02.sessions AG-01.prompt
- `planning.go / planningActions / "planning-session", owner, session.ID, "Resume "+session.Description, tab.Title()+" / "+session.Description+" / "+session.Started.Local().Format("Jan 2 15:04:05")` → AG-02.sessions
- `planning_checklist.go / progressActions / "planning-progress", s.ID+"/"+t.ID, operation, label, fmt.Sprintf("Global chat / %s / Message %d / %s", s.Description, i+1, label)` → AG-01.conversation
- `pool_tabs.go / poolActions / kind, owner, id, name, path+" / "+name` → CL-09.devices CL-09.users CL-09.policy CL-10.filters CL-10.work
- `project_removal.go / registrationActions / "registration-review", p.ID, "remove", "Review project removal", path` → PR-05.registration
- `pull_refresh.go / refreshActions / "refresh", "projects", "catalog", "Refresh projects", "Projects / Refresh projects", g.refreshProjects` → PR-01.refresh
- `pull_refresh.go / refreshActions / "refresh", g.projects.workspace.id, g.projects.workspace.mode, "Refresh list", "Projects / Refresh list", g.refreshWorkspace` → PR-06.chat PR-06.files PR-06.terminal PR-06.tasks PR-13.changes PR-14.history PR-14.branches
- `pull_refresh.go / refreshActions / "refresh", "cluster", "inventory", "Refresh cluster", "Cluster / Refresh cluster", g.refreshCluster` → CL-02.devices
- `pull_refresh.go / refreshActions / "refresh", "planning", "sessions", "Refresh session history", "Session history / Refresh", g.refreshHistory` → AG-02.sessions
- `thinking_settings.go / thinkingSettingsActions / "screen", owner, "thinking-default", "Choose thinking level", "Settings / Default thinking level / Choose level"` → SE-05.thinking
- `thinking_settings.go / thinkingSettingsActions / "thinking-default", owner, string(level), level.Label(), "Settings / Default thinking level / "+level.Label()` → SE-05.thinking
- `workspace_drafts.go / registerProjectDrafts / "chat-draft", project, key.id, key.title(), path+" / Chat / "+key.title()` → PR-07.index PR-17.draft
- `workspace_review.go / workspaceReviewActions / "workspace-"+mode, project, row.id, row.label, "Projects / Changes / "+mode+" / "+row.label` → PR-14.history PR-14.branches PR-14.detail
- `workspace_review.go / workspaceReviewActions / "workspace-review", project, key, control.review, path` → PR-11.delete PR-11.confirm PR-12.discard PR-14.switch PR-14.conflict
- `workspace_tasks.go / taskOutputActions / "project-run-attachment", project, thread, "Attach a run", "Projects / Chat / Attach a run"` → PR-16.attach
- `workspace_tasks.go / taskOutputActions / "task-run-review", project, run, "Review task run", "Projects / Tasks / "+w.selected.Label+" / Review task run"` → PR-16.confirm
- `workspace_tasks.go / taskOutputActions / "task-output-review", project, run, "Review output deletion", "Projects / Tasks / Run history / Output details / Review output deletion"` → PR-16.delete

## Direct catalog construction sites and counts

- `action_catalog.go / actionCatalog / 1` → SE-04.directory
- `chat_composer_control.go / bindComposer / 1` → PR-17.send PR-08.steer PR-08.stop AG-01.cancel AG-01.prompt
- `chat_context_meter.go / addContextMeter / 1` → PR-18.context
- `chat_context_picker.go / addContextSizePicker / 2` → PR-18.context
- `chat_thinking.go / addThinkingPicker / 2` → PR-18.thinking
- `terminal_output.go / terminalClipboardActions / 1` → PR-19.copy PR-19.paste
- `terminal_output.go / terminalKeyActions / 1` → PR-19.send PR-19.interrupt PR-19.navigation PR-19.scroll AG-02.terminal
- `terminal_output.go / terminalHistoryTasks / 2` → PR-19.scroll PR-19.navigation AG-02.terminal
- `tool_fork_card.go / toolForkCard / 1` → PR-07.fork AG-01.conversation
- `workspace_terminal.go / workspaceTerminalTasks / 1` → PR-15.input PR-15.resize PR-15.history PR-15.takeover PR-15.stop PR-19.send PR-19.interrupt

## Literal page references

- `access` → CL-04.access
- `capture-export` → CL-14.export
- `capture-legacy` → CL-14.overview
- `capture-pair` → CL-14.paired
- `capture-save` → CL-14.recent
- `capture-start` → CL-14.recording
- `capture-stop` → CL-14.recording
- `device-detail` → CL-06.hardware CL-06.providers CL-06.models CL-06.resources CL-06.usage
- `device-participation` → CL-07.pause CL-07.rejoin
- `device-pools` → CL-09.devices
- `group` → CL-04.group
- `inference-task` → CL-10.detail
- `machine` → CL-07.registration CL-07.update
- `models-by-host` → CL-06.models
- `network-interfaces` → CL-07.network
- `ollama` → CL-06.providers
- `people` → CL-04.people CL-04.groups
- `performance` → CL-14.overview CL-14.records
- `pool` → CL-09.chat CL-09.project CL-09.comrade CL-09.research CL-09.custom
- `pool-add-user` → CL-09.users
- `pool-policy` → CL-09.policy
- `pools` → CL-09.custom
- `remove-worker` → CL-08.remove CL-08.confirmation CL-08.cancel CL-08.retired
- `rename` → CL-02.clustername
- `rename-local` → CL-02.localname
- `settings` → CL-04.settings
- `sync` → CL-04.settings
- `task` → CL-10.detail
- `tasks` → CL-10.queues
- `user` → CL-04.person
- `work` → CL-10.work
- `worker-endpoint` → CL-07.alternate
- `worker-settings` → CL-07.registration CL-07.update CL-07.network CL-07.alternate CL-08.remove

## Client interfaces

- `ServiceQueries.Changed() <-chan struct{}`
- `ServiceQueries.List(context.Context) ([]domain.Service, error)`
- `chatTerminalStore.ChatTerminal(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)`
- `clusterSource.ClusterPage(context.Context, domain.ClusterRoute) (domain.ClusterPage, error)`
- `desktopSource.LocalStatus(context.Context) (domain.DesktopStatus, error)`
- `diagnosticSource.ReviewLocalDiagnostics(context.Context) error`
- `directoryWatcher.WatchDirectory(context.Context, string, string, string, func(*domain.WorkspaceView)) error`
- `geometryStore.SaveWindowState(context.Context, domain.WindowState) error`
- `geometryStore.WindowState(context.Context) (domain.WindowState, error)`
- `inline.ChatTerminalDevice() string`
- `inline.ChatTerminalDevice() string`
- `inline.ChatTerminalDevice() string`
- `inline.ControlChat(context.Context, domain.ChatAddress, string, string, domain.ThinkingLevel, int) error`
- `inline.DeviceFingerprint() string`
- `inline.DeviceFingerprint() string`
- `inline.DirectoryOwner() string`
- `inline.ForkChat(context.Context, domain.ChatAddress, string) (domain.ChatHeader, error)`
- `inline.GUIPeers(context.Context) ([]domain.PoolDevice, error)`
- `inline.LocalClusterDevice() domain.PoolDevice`
- `inline.LocalInventory() domain.WorkerInventory`
- `inline.PlanningDesktopView(context.Context, string, string) (domain.PlanningView, error)`
- `inline.ProjectCatalog(context.Context) ([]domain.Project, domain.CatalogStatus, error)`
- `inline.ProjectHostname() string`
- `inline.RequestSync()`
- `inline.RequestSync()`
- `inline.SaveSystemThinking(context.Context, domain.ThinkingLevel) error`
- `inline.ScreenName() string`
- `inline.TakeNetworkSetupRequest() bool`
- `inline.TakePairingDiscoveryRequest() bool`
- `inline.WorkerDirectory(context.Context) ([]domain.ClusterDevice, error)`
- `modelStore.AvailableChatModels(context.Context) ([]domain.ModelOption, error)`
- `modelStore.ChatModelSettings(context.Context, string, string, domain.ModelRef, ...domain.ModelOption) (domain.ModelSettings, error)`
- `modelStore.SaveChatModel(context.Context, domain.ModelEdit) (domain.ModelSettings, error)`
- `networkSource.NetworkInterfaces(context.Context, string, *domain.NetworkInterfaces) (domain.NetworkInterfaces, error)`
- `planningStore.PlanningUser() string`
- `planningStore.PlanningView(context.Context, string, string) (domain.PlanningView, error)`
- `planningStore.SavePlanning(context.Context, string, string, domain.GlobalRequest) error`
- `planningStore.SavedPlanningView(context.Context, string, string, bool) (domain.PlanningView, error)`
- `preferenceStore.Preferences(context.Context) (domain.Preferences, error)`
- `preferenceStore.SavePreferences(context.Context, domain.Preferences) error`
- `previewReader.PlanningUser() string`
- `previewReader.WatchChatPreview(context.Context, string, string, func(domain.PreviewFrame)) error`
- `projectPager.ProjectPage(context.Context, string, string) ([]domain.Project, error)`
- `projectProviders.GitProviders(context.Context, string) ([]domain.GitProvider, error)`
- `projectProviders.GitSession(context.Context, string) (func(context.Context, domain.GitRequest) (domain.GitStatus, error), error)`
- `projectStore.ProjectDefault(context.Context) (string, error)`
- `projectStore.Projects(context.Context) ([]domain.Project, error)`
- `projectStore.RemoveProject(context.Context, string) error`
- `projectStore.SetProjectDefault(context.Context, string) error`
- `projectStore.SetupLocalProject(context.Context, domain.LocalProjectSetup, func(string)) (string, error)`
- `projectStore.StoreProject(context.Context, string, string, string) error`
- `requestSource.DecideDevice(context.Context, string, string) error`
- `requestSource.DeviceRequests(context.Context) ([]domain.DeviceRequest, error)`
- `setupSource.ModelOperation(context.Context, string, domain.InferenceCommand) error`
- `sharedDecisionStore.DecideChatTerminal(context.Context, domain.ChatAddress, string, domain.TerminalDecision) error`
- `speech.Selection`
- `workspaceStore.Workspace(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)`

## Composition dependencies

- `CanvasFitsKeyboard bool`
- `CopyText func(string) error`
- `PasteText func() (string, error)`
- `DeviceName string`
- `BrowseLAN func(bool) string`
- `CheckWorker func(string)`
- `PairPersonal func(string, string)`
- `ClaimHost func(context.Context, string, string, identity.Dialog) (string, error)`
- `EditName func()`
- `PlayMessage func(string)`
- `MessagePlaying func() bool`
- `SpeakChoice func(string)`
- `MicrophoneReady func() bool`
- `PromptValue func(string, string, bool) (string, bool)`
- `ProjectPicker interface{ ChooseFolder() string }`
- `WorkingDir string`
- `RuntimePath string`
- `BinaryPath string`
- `Queries ServiceQueries`
