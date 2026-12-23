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

- `updates`
- `personal-identity`
- `api-configuration`
- `command-directory`
- `thinking-default`
- `session-names`
- `hud-configuration`
- `navigation-layout`
- `speech-recognition`
- `bindings`
- `diagnostics`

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

- `action_catalog.go / actionCatalog / "tab", "", owner, tab.Title(), "Tabs / "+tab.Title()`
- `action_catalog.go / registerGameActions / "game", owner, strconv.Itoa(id), name, "STMPCK / "+name`
- `action_catalog.go / registerSettingsActions / "section", owner, section.ActionID, section.Title, "Settings / "+section.Title`
- `action_catalog.go / registerSettingsActions / "screen", owner, "title-model", "Choose naming model", "Settings / Chat session names / Choose naming model"`
- `action_catalog.go / registerSettingsActions / "settings", owner, "title-download", "Toggle automatic naming model download", "Settings / Chat session names / Toggle automatic naming model download"`
- `action_catalog.go / registerSettingsActions / "title-model", owner, name, name, "Settings / Chat session names / "+name`
- `action_catalog.go / registerSettingsActions / "screen", owner, "edit-name", "Edit screen name", "Settings / Personal identity / Edit screen name", g.editName`
- `action_catalog.go / registerSettingsActions / "screen", owner, "actions", "Command directory", "Settings / Voice Commands / Command directory", g.openActionBrowser`
- `action_catalog.go / registerSectionActions / "screen", owner, "cluster-settings", "Cluster settings", "Cluster / Cluster settings"`
- `action_catalog.go / registerSectionActions / "performance-command", owner, o.Label, o.Label, "Cluster / Performance / "+o.Label`
- `action_catalog.go / registerSectionActions / "pool-grant-confirm", o.Route.Worker, o.Route.Pool+"/"+o.Route.Target, o.Label, "Cluster / "+o.Route.Pool+" / Add authorized user / "+o.Label`
- `action_catalog.go / registerSectionActions / "cluster-page", r.Worker, string(key), o.Label, "Cluster / "+f.page.Title+" / "+o.Label`
- `action_catalog.go / registerSectionActions / "project-github-account", w.host, o.id, o.label, "Projects / New Project / GitHub account / "+o.label`
- `action_catalog.go / registerSectionActions / "project-host-clone", w.host, g.projects.repo, action.label, "Projects / New Project / "+action.label, action.run`
- `action_catalog.go / registerSectionActions / "project-setup-"+choice.step, g.projects.wizard.host, choice.id, choice.label, "Projects / New Project / "+choice.label`
- `action_catalog.go / registerSectionActions / kind, owner, string(key), opt.Label+" for "+s.Title, path+" / "+opt.Label`
- `action_catalog.go / registerSectionActions / "device-participation", owner, s.ActionID, opt.Label+" "+s.Title, path+" / "+opt.Label`
- `action_catalog.go / registerSectionActions / "check-worker-access", owner, s.ActionID, "Check my access to "+s.Title, path+" / Check my access", check`
- `action_catalog.go / registerSectionActions / "worker-pool-tasks", owner, s.ActionID, "Pool tasks on "+s.Title, path+" / Pool tasks"`
- `action_catalog.go / registerSectionActions / "manage-worker", owner, s.ActionID, "Manage "+s.Title, path+" / Worker settings"`
- `action_catalog.go / registerSectionActions / "personal-pair-offer", owner, g.lan.device, "Pair another personal device", path+" / Pair another personal device", g.offerPair`
- `action_catalog.go / registerSectionActions / "personal-pair-receive", owner, g.candidateID(name), "Receive my identity from "+label, path+" / "+label+" / Receive my identity"`
- `action_catalog.go / registerSectionActions / "discovered-host", owner, g.candidateID(name), label, path+" / "+label`
- `action_catalog.go / registerSectionActions / kind, owner, key, name, path`
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, dest.mode, dest.label+" for "+p.Name, path+" / "+dest.label`
- `action_catalog.go / registerWorkspaceActions / "workspace-edit", p.ID, file.path, "Edit "+file.path, path+" / Editor / "+file.path`
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "changes", "Changes for "+p.Name, path+" / Changes"`
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "new-thread", "New conversation for "+p.Name, path+" / Chat / New conversation"`
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "rename-thread", "Edit session title", path+" / Chat / Edit session title", g.renameProjectChat`
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "refresh-chat", "Refresh conversation", path+" / Chat / Refresh conversation"`
- `action_catalog.go / registerWorkspaceActions / "workspace", p.ID, "older-chats", "Older sessions", path+" / Chat / Older sessions"`
- `action_catalog.go / registerWorkspaceActions / "chat", p.ID, thread.ID, thread.Label, path+" / Chat / "+thread.Label`
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "fork", "Fork here", "Chat / Selected reply / Fork here", t.info.fork`
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "copy", "Copy message", "Chat / Selected message / Copy", t.copy`
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "copy-selection", "Copy selection", "Chat / Selected message / Copy selection"`
- `chat_details.go / bubbleActions / "chat-message", t.info.id, "info", "Message information", "Chat / Selected message / Information", t.open`
- `chat_speech.go / messageSpeechAction / "chat-message", t.info.id, id, label, "Chat / Selected message / "+label, t.speak`
- `chat_terminal_layout.go / terminalActions / "chat-view", owner, "bottom", "Jump to bottom", "Chat / Jump to bottom"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "review-"+wait.Job, "Review pending command", "Chat / Review pending command"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "retry-decision-"+job, "Retry decision delivery", "Chat / Retry decision delivery"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "denial-message-"+wait.Job, "Deny with message", "Chat / Deny with message"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "review-exact-"+wait.Job, "Review exact command approval", "Chat / Review exact command approval"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "back", "Back to chat", "Chat / Permissions / Back"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "permissions", "Chat permissions", "Chat / Permissions"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "view-"+o.view, o.name, "Chat / "+o.name`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "new-host-account", "New terminal", "Chat / New terminal"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "sessions", "Terminal sessions", "Chat / Terminal sessions"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal", owner, "new-host-account", "New local host-account terminal", "Chat / Terminal sessions / New local host-account terminal"`
- `chat_terminal_layout.go / terminalActions / "chat-terminal-session", owner, item.ID, item.Label, "Chat / Terminal sessions / "+item.Label`
- `device_alerts.go / deviceAlertActions / "device-request", string(hud.TabCluster), r.ID, title, "Cluster / "+title+" / "+r.Device[:min(8, len(r.Device))]`
- `lan_claim.go / registerClaimStart / "claim-dialog", owner, g.candidateID(name), "Claim "+label, path+" / "+label+" / Claim host"`
- `lan_claim.go / claimActions / "claim-dialog", owner, "manual-endpoint", "Check worker identity", path+" / Check worker identity", g.directClaim`
- `lan_claim.go / claimActions / "claim-decision", owner, fmt.Sprintf("%s/%x/%s", g.candidateID(g.lan.selected), sha256.Sum256([]byte(q.Message)), choice), choice, path+" / "+g.lan.selected+" / "+choice`
- `model_labels.go / modelActions / "chat-model", owner, "choose", "Choose chat model", "Project chat / Choose model", g.openModels`
- `model_labels.go / modelActions / "chat-model", owner, "cancel", "Cancel model selection", "Chat / Model / Cancel", g.closeModels`
- `model_labels.go / modelActions / "chat-model", owner, "save", "Save for this chat", "Chat / Model / Save"`
- `model_labels.go / modelActions / "chat-model", owner, "default", "Set as default", "Chat / Model / Set default"`
- `model_labels.go / modelActions / "choose-model", owner, string(key), label, path`
- `model_matrix.go / matrixActions / "matrix", "cluster", k.id, k.title+" models by host", path`
- `model_matrix.go / matrixActions / operation, d.Fingerprint, k.id+"/"+name+"/"+opt.Label+"/"+opt.ModelRevision, opt.Label+" "+name, path+" / "+name+" / "+hostHeading(d)+" / "+opt.Label`
- `network_interfaces.go / registerNetworkActions / "screen", owner, "api-hosting", networkTitle, path+networkTitle, g.configureAPI`
- `network_interfaces.go / registerNetworkActions / "screen", owner, "review-diagnostics", diagnosticTitle, path+diagnosticTitle, g.reviewDiagnostics`
- `planning.go / planningActions / "planning", owner, id, name, tab.Title()+" / "+name`
- `planning.go / planningActions / "planning-session", owner, session.ID, "Resume "+session.Description, tab.Title()+" / "+session.Description+" / "+session.Started.Local().Format("Jan 2 15:04:05")`
- `planning_checklist.go / progressActions / "planning-progress", s.ID+"/"+t.ID, operation, label, fmt.Sprintf("Global chat / %s / Message %d / %s", s.Description, i+1, label)`
- `pool_tabs.go / poolActions / kind, owner, id, name, path+" / "+name`
- `pull_refresh.go / refreshActions / "refresh", "projects", "catalog", "Refresh projects", "Projects / Refresh projects", g.refreshProjects`
- `pull_refresh.go / refreshActions / "refresh", g.projects.workspace.id, g.projects.workspace.mode, "Refresh list", "Projects / Refresh list", g.refreshWorkspace`
- `pull_refresh.go / refreshActions / "refresh", "cluster", "inventory", "Refresh cluster", "Cluster / Refresh cluster", g.refreshCluster`
- `pull_refresh.go / refreshActions / "refresh", "planning", "sessions", "Refresh session history", "Session history / Refresh", g.refreshHistory`
- `thinking_settings.go / thinkingSettingsActions / "screen", owner, "thinking-default", "Choose thinking level", "Settings / Default thinking level / Choose level"`
- `thinking_settings.go / thinkingSettingsActions / "thinking-default", owner, string(level), level.Label(), "Settings / Default thinking level / "+level.Label()`
- `workspace_tasks.go / taskOutputActions / "task-output-review", project, run, "Review output deletion", "Projects / Tasks / Run history / Output details / Review output deletion"`

## Direct catalog construction sites and counts

- `action_catalog.go / actionCatalog / 1`
- `chat_composer_control.go / bindComposer / 1`
- `chat_context_meter.go / addContextMeter / 1`
- `chat_context_picker.go / addContextSizePicker / 2`
- `chat_thinking.go / addThinkingPicker / 2`
- `terminal_output.go / terminalClipboardActions / 1`
- `tool_fork_card.go / toolForkCard / 1`

## Literal page references

- `device-detail`
- `device-participation`
- `device-pools`
- `ollama`
- `performance`
- `pool`
- `remove-worker`
- `rename-local`
- `settings`
- `worker-endpoint`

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
- `inline.ForkChat(context.Context, domain.ChatAddress, string) (domain.ChatHeader, error)`
- `inline.RequestSync()`
- `inline.RequestSync()`
- `inline.SaveSystemThinking(context.Context, domain.ThinkingLevel) error`
- `inline.TakeNetworkSetupRequest() bool`
- `inline.TakePairingDiscoveryRequest() bool`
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
