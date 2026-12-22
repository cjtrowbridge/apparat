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

- `"tab", "", owner, tab.Title(), "Tabs / "+tab.Title()`
- `"game", owner, strconv.Itoa(id), name, "STMPCK / "+name`
- `"section", owner, section.ActionID, section.Title, "Settings / "+section.Title`
- `"screen", owner, "title-model", "Choose naming model", "Settings / Chat session names / Choose naming model"`
- `"settings", owner, "title-download", "Toggle automatic naming model download", "Settings / Chat session names / Toggle automatic naming model download"`
- `"title-model", owner, name, name, "Settings / Chat session names / "+name`
- `"screen", owner, "edit-name", "Edit screen name", "Settings / Personal identity / Edit screen name", g.editName)`
- `"screen", owner, "actions", "Command directory", "Settings / Voice Commands / Command directory", g.openActionBrowser)`
- `"screen", owner, "cluster-settings", "Cluster settings", "Cluster / Cluster settings"`
- `"performance-command", owner, o.Label, o.Label, "Cluster / Performance / "+o.Label`
- `"pool-grant-confirm", o.Route.Worker, o.Route.Pool+"/"+o.Route.Target, o.Label, "Cluster / "+o.Route.Pool+" / Add authorized user / "+o.Label`
- `"cluster-page", r.Worker, string(key), o.Label, "Cluster / "+f.page.Title+" / "+o.Label`
- `"project-github-account", w.host, o.id, o.label, "Projects / New Project / GitHub account / "+o.label`
- `"project-host-clone", w.host, g.projects.repo, action.label, "Projects / New Project / "+action.label, action.run)`
- `"project-setup-"+choice.step, g.projects.wizard.host, choice.id, choice.label, "Projects / New Project / "+choice.label`
- `kind, owner, string(key), opt.Label+" for "+s.Title, path+" / "+opt.Label`
- `"device-participation", owner, s.ActionID, opt.Label+" "+s.Title, path+" / "+opt.Label`
- `"check-worker-access", owner, s.ActionID, "Check my access to "+s.Title, path+" / Check my access", check)`
- `"worker-pool-tasks", owner, s.ActionID, "Pool tasks on "+s.Title, path+" / Pool tasks"`
- `"manage-worker", owner, s.ActionID, "Manage "+s.Title, path+" / Worker settings"`
- `"personal-pair-offer", owner, g.lan.device, "Pair another personal device", path+" / Pair another personal device", g.offerPair)`
- `"personal-pair-receive", owner, g.candidateID(name), "Receive my identity from "+label, path+" / "+label+" / Receive my identity"`
- `"discovered-host", owner, g.candidateID(name), label, path+" / "+label`
- `kind, owner, key, name, path`
- `"workspace", p.ID, dest.mode, dest.label+" for "+p.Name, path+" / "+dest.label`
- `"workspace-edit", p.ID, file.path, "Edit "+file.path, path+" / Editor / "+file.path`
- `"workspace", p.ID, "changes", "Changes for "+p.Name, path+" / Changes"`
- `"workspace", p.ID, "new-thread", "New conversation for "+p.Name, path+" / Chat / New conversation"`
- `"workspace", p.ID, "rename-thread", "Edit session title", path+" / Chat / Edit session title", g.renameProjectChat)`
- `"workspace", p.ID, "refresh-chat", "Refresh conversation", path+" / Chat / Refresh conversation"`
- `"workspace", p.ID, "older-chats", "Older sessions", path+" / Chat / Older sessions"`
- `"chat", p.ID, thread.ID, thread.Label, path+" / Chat / "+thread.Label`
- `"screen", owner, "api-hosting", networkTitle, path+networkTitle, g.configureAPI)`
- `"screen", owner, "review-diagnostics", diagnosticTitle, path+diagnosticTitle, g.reviewDiagnostics)`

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
