# Migration surface register

Use this with the [page requirements](page-hierarchy.md), [28 field definitions](README.md), [declared interfaces](../verification/desktop-inventory.md) and [verification matrix](../verification/daemon-migration.md). Each space-separated child key represents a distinct r1 record. Append it to its family with a dot. Each child inherits the exact family acceptance text and the field rules below. The family remains a separate parent record. Stable child keys are independent of display names. Nested keys include the return path. Instantiate per host fingerprint, project ID, session, provider or other durable entity in the fixture. Never publish real private identifiers.

[Surface test execution on 0.2.132](../../journal/2026-12-27.md#surface-test-execution-on-02132) passed 288 of 289 named tests. Of 311 records, 310 have passing results for every cited test. PR-02.private still needs a valid saved worker login. Field 27 tracks named tests only.

## Field resolution for revision 1

| Fields | Source and required observations |
| --- | --- |
| 1–4 | Use family and child IDs below. Take the label and route from the hierarchy and actual action provider. Record accessible name, glyph and depth independently on each platform. Return to the invoking selection, including native prompt cancellation and voice entry. A missing or different label is an open gap. |
| 5–8 | Apply the hierarchy's success condition, the authority column below and UI-03. Record visible platform flags, actor, operation owner, source revision and receipt age. Compare old and new using the same seeded entities. Preview fixtures have no authenticated remote owner. |
| 9–10 | Enter by each available control and catalog address. Use the named adapter below. Record mutation receipt before invalidation, refresh only affected owners and discard older replies. Cancel subscriptions when the target changes. Local-only controls have no server mutation. |
| 11–14 | Assert the hierarchy's exact columns, units, controls, default choice and validation. Child keys enumerate separate interactions. Test invalid input and cancellation before committing, then denial or failure and recovery. Apply UI-02 and UI-06. A read-only surface has no submission. |
| 15–18 | Record progress, empty, partial, offline, stale, retry, locked, denied, removed and incompatible states from UI-03. Block a stale action after changing access or identity. A purely local preview has no peer error state. |
| 19–20 | Keep an unsent draft through refresh, preserve scroll anchor and pagination by stable ID, discard only with consent. Exercise UI-04 and UI-05 on changing collections. Do not arm refresh over chat, terminal, editor, active game or modal input. |
| 21–24 | Run UI-01, UI-02 and UI-07 with keyboard, controller, touch and voice. Test Back before and after an edit, ownership of arrow keys and native prompts, exact, ambiguous and unavailable commands. Focused text always routes to dictation. |
| 25–26 | Apply UI-08 at narrow and wide sizes, large text and safe insets. Check focus indication, labels and non-color state. Use disposable identities and redact all sensitive evidence. |
| 27–28 | Use V19 for BO/SH/SE, V20 for PR/AG, V21 for CL and V22 for CO/RE/GA. Test ID is gate plus full record ID and platform. InventoryTest checks declarations only. The UI maintainer owns rendered comparisons and the named service owner checks effects. Each comparison starts pending until linked evidence for baseline, candidate and recovery exists. [Pixel observations](pixel-baseline.md) qualify only the explicitly observed fields. |

## Controls and owners

Settings and literal page references in the [desktop inventory](../verification/desktop-inventory.md) name the same records as their action providers. A legacy capture reference may arrive from an older daemon. The models-by-host renderer has no literal launcher in the scanned sources. Neither reference establishes current reachability.

Arrows in the [catalog inventory](../verification/desktop-inventory.md#action-provider-registrations) connect declarations to the child keys below. Shared constructors can cover several controls. The direct construction in actionCatalog builds the command directory entry for each registration. For dynamic destinations, check the selected instance and authority at activation. These links establish static coverage only.

| Family | Stable child keys | Authority and observable effect |
| --- | --- | --- |
| BO-01 | connect unlock retry mismatch repair | DesktopStatus and OS key broker. A failed attach leaves the installation unchanged. |
| BO-02 | welcome adoption profile storage service cancel resume | Installer journal and root lock. Reopen at the last durable step. |
| BO-03 | device protection recovery hostname interfaces personal enrollment fingerprint | Device key store, personal store and InterfaceSelection. Prove separate unlock and selected grants. |
| BO-04 | hardware gpu docker ollama models pools verify finish skip | Inventory, provider and pool owners. Compare actual eligibility with selected compute profile. |
| SH-01 | tabs stack context overlay | Shell selection and layout. Verify last tab and return stack. |
| SH-02 | ptt contextual lock dictation clarification browser | Client microphone and action directory. Only final command dispatch can navigate. |
| SH-03 | password biometric keyboard documents permission installer | Platform callback generation must match the requesting view and operation. |
| SH-04 | confirm error reconnect incompatible updating | Requery the initiating owner before allowing another attempt. |
| CO-01 | self roster detail | Local preview by every listed character. No remote execution. |
| PR-01 | new refresh list | ProjectCatalog and ProjectPage. Preserve successful rows from other hosts. |
| PR-02 | device search public private existing | ProjectDefault and SetupLocalProject on the selected checkout host. |
| PR-03 | enrollment account repository checkout | GitProviders and GitSession. Recheck account and destination before clone. |
| PR-04 | folder tree register default | Platform picker and StoreProject. Restore on permission denial. |
| PR-05 | registration checkout manual vscode | [Local registration removal](#pr-05registration--local-registration-removal), checkout owner, RemoveProject and platform opener. Separate unregister from file deletion. |
| PR-06 | chat files editor terminal tasks | Workspace by checkout ID. Verify labels, spacing and tab focus. |
| PR-07 | index older new general rename fork | Workspace and ForkChat. Preserve source session and pagination. |
| PR-08 | composer attachments send stop steer preview | ControlChat and WatchChatPreview. Verify pending job and final reply separately. |
| PR-09 | model thinking context permissions bubble playback | The Android host owns playback and reports its state. AvailableChatModels, ChatModelSettings and SaveChatModel. Compare session and project scope. |
| PR-10 | approve reject terminal remember repeat | DecideChatTerminal. Only the first accepted decision resumes work. |
| PR-11 | directory older file folder create move delete confirm | Workspace and WatchDirectory. Reconcile invalidations with open editors. |
| PR-12 | open edit save conflict diff discard | Workspace at file base revision. [Reject stale replacement](#pr-12conflict--repeated-changes-during-draft-review). |
| PR-13 | changes review stage commit discard | GitSession against the selected working tree and index. |
| PR-14 | history branches detail switch rebase conflict | GitSession. Preserve unstaged work and show conflict recovery. |
| PR-15 | isolated input resize history attach takeover stop | Terminal host and control lease. Never repeat input after disconnect. |
| PR-16 | definitions confirm runs result output attach delete | Task owner by run ID. Check [durable results and history](#pr-16runs--task-history-and-outputs) after reconnect. |
| PR-17 | history new rename send newline draft copy info playback | Shared conversation controls. Session owner persists titles and turns. The client owns drafts, clipboard, bubble focus and playback. Verify Stop leaves generation running. |
| PR-18 | picker save default thinking context cancel | AvailableChatModels and session settings. Recheck administrator rights for a scope default and keep the previous choice on cancellation or refusal. |
| PR-19 | select copy paste send interrupt navigation scroll | [Live Paste](#pr-19paste--input-to-a-live-chat-terminal). Client clipboard and scroll state. Check the terminal control lease before input. Workspace paste stages a draft while live chat paste sends input. |
| CL-01 | hardware capacity totals | Inventory and peer observations. Count physical hosts once. |
| CL-02 | devices connection route availability usage localname clustername | WorkerDirectory and GUIPeers. Check stale and current samples separately. TestDeniedDirectoryProjection covers explicit denial. |
| CL-03 | performance samples | Worker measurements. Assert the qualifying sample count and units. |
| CL-04 | settings people groups person group access | [ClusterPage with current administrator access](#cl-04settings--ordering-authority). Recheck effective roles. |
| CL-05 | add discovery manual pairing send receive trust replacement alert | [Discovery](#cl-05discovery--nearby-worker-candidates), [worker trust](#cl-05trust--first-worker-fingerprint) and [pairing](#cl-05pairing--personal-device-pairing-entry) have separate authorization paths. [Inline device requests](#cl-05alert--cluster-device-requests) use the approving owner’s inbox. Discovery supplies no authority. |
| CL-06 | hardware providers models resources usage | Selected fingerprint and inventory. Check loaded versus configured model. |
| CL-07 | registration alternate update network pause rejoin | ClusterPage and NetworkInterfaces. Confirm the specific worker and check propagation. |
| CL-08 | remove confirmation cancel retired | Worker membership owner. Test tombstone, preserved history and scratch setup warning on a disposable identity. |
| CL-09 | chat project comrade research custom devices users policy | Pool policy revision, assignments and access controls. Exercise a stale save. |
| CL-10 | routing queues work filters order recent detail | Queue owner and executor receipts. Verify permission before showing payloads. |
| CL-11 | hourly daily weekly monthly webhooks | Keep preview state distinct from persisted task triggers. |
| CL-12 | text decision image tts stt video | TestCachedModelReports checks inventory expiry and rate withdrawal. For each type instantiate .models, .download, .progress, .cancel, .prefill and .eval. Apply all twenty DG checks, including unsupported measurements. ModelOperation needs worker authorization. |
| CL-13 | statusgear clustergear openai cerebras | Shell return path. Disabled provider cards cannot trigger work. |
| CL-14 | overview recent paired recording records export | Local telemetry and the selected administrator-authorized worker. Capture files belong to the installation. Verify output boundaries and denied access. |
| RE-01 | yours cancer aliens opportunities drugs einstein nfs | Local preview. No implied membership or execution. |
| GA-01 | gallery setup start resume play pause return replay | Instantiate by all pinned game IDs in desktop-inventory. Client owns gameplay input. Exercise gallery and voice setup separately. |
| AG-01 | prompt conversation model permissions cancel preview playback | Android playback uses the same client callbacks as PR-09. PlanningView, SavePlanning and job owner. Verify final reply after preview loss. |
| AG-02 | sessions conversation terminal | SavedPlanningView and ChatTerminal. Both panes track selection. |
| AG-03 | drag lock listen stage submit cancel | Client microphone and editor. Staging cannot submit the prompt. |
| SE-01 | check version confirmation install restart | Platform updater. Compare running and installed versions after relaunch. |
| SE-02 | name edit unlock | EditScreenName and personal key store. Verify identity remains unchanged. |
| SE-03 | card selector save reload | NetworkInterfaces. Recheck exact enabled profile, legacy exclusions and inbound sockets. |
| SE-04 | directory search choice spoken | Client action provider. Recheck the selected target immediately before dispatch. |
| SE-05 | thinking naming model | SaveSystemThinking, ChatModelSettings and preferences. Reopen a session with overrides. |
| SE-06 | appearance navigation window speech bindings | Preferences, WindowState and SpeechModel. Compare after restart with a second writer. |
| SE-07 | status startup activity diagnostics repair | DesktopStatus and supervisor. Verify actual readiness independently of unit state. |
| SE-08 | capabilities providers models limits background | Setup journal and provider inventory. Review without re-enrolling. |
| SE-09 | doctor smoke logs verify | Read-only diagnostic paths. Redact payloads and credentials. |
| SE-10 | settings actions | Use each stable Settings action in desktop-inventory. Verify dynamic availability and return focus. |

## CL-05.alert · Cluster device requests

The approving device shows both kinds of request inline. The sender’s setup and the separate worker claim flow have different permissions. The original 0.2.46 observations include later checks of the request lifetime and review paths.

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.alert r1 |
| 2 | Device request · host (OS). The Cluster icon gains a dot. Check the accessible name independently. |
| 3 | Cluster root, depth zero, above the selector rows. |
| 4 | Enter through the tab or Review request action. The latter opens the master pane and moves the selected request to the top. |
| 5 | Decide one pending relay join or encrypted identity transfer. Only the receiver can confirm completion of local setup. |
| 6 | [Linux GUI](../../internal/adapters/gui/device_alerts_test.go) with a request source. Attached personal sessions use device-requests and device-decision. |
| 7 | The directory owner must match the pending request. The device key must be unlocked to decide. |
| 8 | [DeviceRequests](../../internal/app/device_requests.go) prunes expired entries and sorts by expiry. The five-minute deadline belongs to the original request. |
| 9 | DecideDevice takes the request ID and one decision. Deny ends this request. Block device also persists rejection for that device key. Approve permits the displayed exchange only. |
| 10 | Poll every two seconds while idle with the directory unlocked. Discard prior reads and decision channels when the directory locks or the reader changes. Drop the old pending read on decision, then refresh. Expire visible rows locally even during a read. |
| 11 | Show host, OS, purpose, address, local expiry time, device key and block consequences. Identity requests also explain transfer of a password-protected personal key and saved worker directory. |
| 12 | Deny, Approve, Block device in order. While a decision is pending, disable the other decisions. Opening a request makes no choice. |
| 13 | No approval popup or code entry. Any receiving device password prompt belongs to that device. |
| 14 | Check row identity and expiry again before dispatch. An unsuccessful decision explains possible expiry or handling elsewhere. |
| 15 | A badge can appear while another tab stays active. Preserve focus on that tab. |
| 16 | No matching requests means no alert rows. A read failure also clears the list, so absence alone cannot establish a decision. |
| 17 | Retry by polling. Require a new request after expiry and never infer approval from a lost reply. |
| 18 | Reject a changed owner, locked key, already handled request or stale action. An unavailable request source supplies no new rows. |
| 19 | No editable draft. Pending requests are temporary. Blocking a key persists beyond the current request. |
| 20 | The review action scrolls to the top. No paging control. Check focus and scroll after a second request arrives. |
| 21 | Traverse the three buttons in display order. Explicit activation invokes the focused decision. |
| 22 | Use shared navigation. Check physical D-pad traversal and Back without sending a decision. |
| 23 | Tap a single named control. Verify scrolling over a long key never activates a decision. |
| 24 | The open action uses kind device-request, owner cluster and target request ID. Voice can navigate to review. It cannot decide. Matching short keys expand to full keys. Withdrawing a listed request closes clarification before numbers can change. |
| 25 | Rendered at 390 and 1280 pixels wide by 844 high. Verify maximum text scale and safe insets on hardware. |
| 26 | Purpose and expiry are textual. Keep addresses, fingerprints, passwords and identity material out of logs and public captures. |
| 27 | TestClusterDeviceAlerts, TestDeviceRequestInbox and TestDeviceRequestExchange passed on 0.2.46. [TestDeviceReviewLifetime](../../journal/2026-12-27.md#cluster-review-choices-across-expiry-and-lock) covered six cases at both widths. |
| 28 | Cluster and identity owners. [Timed denial and block](../../journal/2026-12-22.md#timed-cluster-alert-and-device-block) and [recovery](../../journal/2026-12-22.md#0246-delivery-and-relay-recheck) used private Linux installations. [Android and Linux requests](../../journal/2026-12-27.md#five-minute-requests-between-the-pixel-and-steam-machine) used isolated USB sockets. Keep V19 and V21 hardware input and accessibility checks open. |

## PR-16.runs · Task history and outputs

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-16.runs r1. Keep one selected project and run through the result and output views. |
| 2 | Tasks, Run history, Older runs, Open output, Output details and Delete output. Check the accessible names separately. |
| 3 | Projects → checkout → Tasks → Run history → result → output → Output details. |
| 4 | Open Tasks from the workspace or project action. Return from result to history, then to Tasks. Output details currently returns to the result. |
| 5 | Reopen verified output for an existing run without starting another task. |
| 6 | Desktop and narrow workspace clients use the same owner requests. Linux fixtures exercise direct execution and routed reads. |
| 7 | The registered owner checks read access to history and output. Remote invocation also requires tasks access. The remote API does not expose deletion. |
| 8 | Query runs by owner and project. Use the run ID for artifact reads. Verify the stored digest before rendering. |
| 9 | Opening a task review prepares an ID. Explicit Run submits it. Built-in execution reserves it once. Reopening output uses the existing ID. Request deletion separately on the local owner. |
| 10 | Requery history after a lost acknowledgment. Treat a missing route as a failed read. Only the owner can report the retained state. |
| 11 | Show task, state, failure reason when present and start time when available. Page newest IDs first, thirty per page. |
| 12 | Next task page and Older runs require a cursor. External definitions have no Run button. Completed runs offer Open output. |
| 13 | Result, output and Output details are child views. Attachment selection returns to the project conversation. |
| 14 | Run requires selection and explicit activation. Deletion changes to Confirm Delete output before dispatch. [Deletion review](#pr-16delete--local-output-deletion) is local only. |
| 15 | Ignore another row activation while the workspace request is pending. Check progress under a slow owner. |
| 16 | Empty history reports No local Task runs. Separate an unsupported executor from an empty catalog. |
| 17 | After route loss, open history or reconcile by the original run ID. An unrelated new ID can start a new run. |
| 18 | Distinguish denied permissions, missing output, failed tasks and deleted or expired artifacts. Never substitute another checkout. |
| 19 | A task result is read-only. Preserve the chosen run ID when attaching to a conversation. |
| 20 | Next task page uses a catalog offset. Older runs uses the last returned ID as the exclusive cursor. Check refresh and scroll restoration with changing history. |
| 21 | Check Tab and Shift+Tab across rows and the paging action. Enter must activate only the focused row. |
| 22 | Verify directional focus and Back through every level on a controller. |
| 23 | Check task row selection, vertical pan and pagination without accidental Run or deletion. |
| 24 | TestCatalogFollowsRegistrations opens the selected project’s Tasks destination by voice. This navigation grants no execution permission. |
| 25 | Verify long reasons and details at both widths and large text size. |
| 26 | State and executor requirements use text. [Performance captures](../workspaces.md#reading-task-timings) contain durations and correlation IDs without private labels, file names or output. |
| 27 | TestMeshTaskHistory, TestMeshProjectTaskRecovery, TestWorkspaceFileAndArtifactProtection and TestTaskTiming exercise owner behavior. |
| 28 | Workspace owner, V20. [Pixel task review](../../journal/2026-12-25.md#project-task-review-and-clipped-digest) exercised touch, stale definitions, reopening verified output and the absence of remote deletion. The [narrow packaged result](../../journal/2026-12-25.md#02103-delivery) included the full digest and verified local confirmation and Escape. [Pixel task output on 0.2.109](../../journal/2026-12-26.md#pixel-task-output-on-02109) showed the full digest twice. Check controller, accessibility and end-to-end load. |

## PR-11.directory · Files and owner changes

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.directory r1. Bind the directory to the registration and its owner. |
| 2 | Files, More files and Next directory page. Check the platform accessibility names for file and folder rows. |
| 3 | Projects → checkout → Files → directory → file. |
| 4 | Back follows the parent directory and returns to Projects from the root. Check the same route from the parent row. |
| 5 | Observe a current listing and open a specific path without changing the checkout. |
| 6 | Local registrations support offline browsing. A remote registration needs its owner for current reads. |
| 7 | The worker verifies membership and project read access. Saving requires current administrator rights. |
| 8 | Read the owner listing, then Git status. Associate each response with its checkout and relative directory. |
| 9 | A directory selection reads a page. Opening a tracked deletion goes to review. A normal file requests its contents. |
| 10 | Focused remote Files subscribes through WatchDirectory. The latest pending invalidation causes a fresh list read. An open editor retains its buffer. |
| 11 | Show the path, parent when nested, icons and Git markers. Sort folders before files within the available results. |
| 12 | Reveal another 24 visible rows with More files. At the end request another owner page when a cursor exists. |
| 13 | Local Folder options exposes New file, New folder and Repository details. Local File options exposes Rename or move, Delete and Discard draft. |
| 14 | Validate the name or destination before applying a local change. Test conflicts and the confirmation boundary in disposable checkouts. |
| 15 | Checking Git status… distinguishes the outstanding Git scan from a file read. A listing reply must not override a foreground request. |
| 16 | Preserve the location and parent navigation when a folder is empty. |
| 17 | A dropped watch backs off and requests current contents on return. Missing directories retry independently with supporting peers. |
| 18 | Explicit withdrawal clears visible rows, suppresses late results and rechecks registration. Confirm removal before abandoning the project selection. |
| 19 | Changing directories clears paging state. Keep a private editor draft separate from the list cache. |
| 20 | Owner pages cover 64 raw entries. Reopen after the one-minute cursor lifetime. Verify scrolling after a rename or deletion. |
| 21 | Exercise Tab in both directions and Enter on a file, parent and page control. |
| 22 | Check directional focus, one activation per press and controller Back from a nested path. |
| 23 | Scroll through long names without opening a file. Verify a single tap opens the selected item. |
| 24 | The workspace action resolves Files for an available project. A duplicate name needs a location. Navigation never submits a save. |
| 25 | Check long paths, narrow page controls, large text and an empty listing at both widths. |
| 26 | Changes use a marker in addition to tint. Keep real names and contents out of captures. |
| 27 | TestDirectoryItemsIncludeDirectChangesAndMissingSubtrees, TestVisibleWorkspaceWithdrawal, TestMeshSharedDirectory and TestMeshWatchMissingDirectory cover the projection and recovery. |
| 28 | V20, Projects and workspace maintainers. [Routed fixture evidence](../../journal/2026-12-22.md#phase-11c-and-stage-05--shared-workspace-watches) complements the earlier Pixel marker check. Physical load and input comparisons remain open. |

## PR-15.isolated · Workspace terminal sessions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-15.isolated r1. Keep the checkout, user and session ID together. |
| 2 | Terminal, Start isolated terminal, Take control, End session, Retained output and Refresh screen. |
| 3 | Projects → checkout → Terminal → session → Retained output. |
| 4 | Back from history reads the current screen. Back from the live view lists sessions. Neither exit sends End session. |
| 5 | Resume a running process on its owner and distinguish current state from retained text. |
| 6 | A Linux owner supplies isolation and process limits. Android can operate a session through an authorized connection. |
| 7 | The owner checks terminal-view separately from terminal-control. One device holds control. |
| 8 | Select by session ID. The initial screen and current status come from the host. A live screen watch follows only the foreground session. |
| 9 | Starting assigns a new ID. Send line appends carriage return. Send text without Enter sends the draft unchanged. |
| 10 | A route change requests the current screen. A reader must never reproduce input to reconstruct missed output. |
| 11 | Show current screen and state. History pages preserve valid UTF-8 across storage boundaries. |
| 12 | Live controls include Enter, Tab, Escape, Interrupt, arrows and sizes 40x20, 80x24 and 120x40. Ended sessions omit input. |
| 13 | More sessions and Older output require cursors. Retained output is a child of the current session. |
| 14 | Taking control is explicit. Test a write from the previous controller immediately afterward and recheck permission at the owner. |
| 15 | A blocked display retains at most one pending screen. Test refresh during an output burst and a pending foreground request. |
| 16 | Check the first session offer on an eligible empty owner and the reason when execution is unavailable. |
| 17 | After disconnect or owner restart, verify the running or ended state before sending new input. |
| 18 | Revoking view clears the screen and returns to the list. A control-only denial must preserve permitted observation. |
| 19 | Switching sessions clears the input draft. A passive screen refresh must leave the current draft alone. |
| 20 | Read up to 4 KiB of source history per page within the retained 8 MiB. Preserve scroll and selection during updates. |
| 21 | Verify editor ownership of typing and Tab navigation separately from sending the terminal Tab key. |
| 22 | Exercise controller focus around the terminal output and input. Back must stay distinct from shell Escape and Interrupt. |
| 23 | Verify long-press selection, copying and live paste into a draft. Sending requires a separate action. |
| 24 | The workspace destination opens Terminal for the selected project. Dictation in Terminal input must remain text. |
| 25 | Exercise each screen size in narrow and wide layouts with wrap, long lines and a visible keyboard. |
| 26 | Keep output inert and out of telemetry. Check readable denial and ended status with a screen reader. |
| 27 | TestChatSandboxReport, TestChatSandboxReportScope, TestProjectSandboxAvailability, TestSandboxProbeReplacement, TestMeshTerminalFanout, TestMeshTerminalRevocation, TestPersonalSessionBoundary, TestProjectTerminalClipboardViews and TestTerminalHistoryScrollSurvivesRefresh exercise this route. |
| 28 | V20, workspace and Linux terminal maintainers. [Project terminal availability on Linux hosts](../../journal/2026-12-27.md#project-terminal-availability-on-linux-hosts) checked missing isolation features and a supported installation. [Attached withdrawal](../../journal/2026-12-22.md#v03--attached-withdrawal-after-a-large-screen) and isolated fan-out passed. Physical controller and clipboard checks remain separate from both chat approval paths. |

## PR-10.approve · Terminal decisions in project chat

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-10.approve r1. Identify the project, thread, waiting job and tool call. |
| 2 | Terminal command needs your approval or Open a new terminal? Show the terminal and checkout context. |
| 3 | Projects → checkout → Chat → thread → pending terminal request. |
| 4 | Return to the same request after closing the permission page. Cancelling a denial restores focus to Deny with message… |
| 5 | Record one informed decision on the matching tool step. |
| 6 | A project shell starts isolated. Host account access requires its own authorization. Check the displayed shell before approval. |
| 7 | DecideChatTerminal addresses the project owner. The host checks the current requester, permissions and terminal before execution. |
| 8 | Project terminal waits come from the conversation view. Compare the rendered wait, project, session, pane, selected terminal, host and shell environment again on activation. |
| 9 | Send agent-terminal-decide with the job, call and decision. A tracked result is separate from accepting the decision. |
| 10 | A pending decision prevents a second click. A changed target requires a new review. A screen refresh can proceed independently. |
| 11 | Show the explanation, exact command or shell opening request, host, terminal and state. Keep long commands in a scrollable area. |
| 12 | Approve once, Deny and Deny with message… apply to both requests. Always allow this exact command is absent for opening a shell. |
| 13 | Deny with message… opens Message to agent. Cancel returns to review without submitting. |
| 14 | Reject whitespace-only text. The denial prefix and raw reply together must fit in 4,096 bytes. Preserve the draft for correction. |
| 15 | Distinguish Waiting for your decision, Waiting for session host and Waiting for command exit. Execution timeout begins on dispatch. |
| 16 | Omit the prompt if no eligible wait exists. Do not show it for passive observation. |
| 17 | Reopen the pending request after a failed decision. A saved result retry must never repeat terminal input. |
| 18 | Changing Read-Only, the terminal, host, shell or command invalidates the old action. Revalidate on the host independently. |
| 19 | Keep the denial draft for its own job only. The ordinary composer and terminal input are separate editors. |
| 20 | Preserve selection while reviewing long commands and returning from permissions. Compare scroll behavior during a transcript refresh. |
| 21 | Check Tab order across decision controls and the denial form. Enter in the denial form uses the same validation as Deny and send. |
| 22 | Exercise directional focus and one activation per confirm. Back must not imply approval or denial. |
| 23 | Verify that dragging the command scroller leaves the request pending and that a touch on a stale control has no effect. |
| 24 | Review pending command and Review exact command approval focus a button. Deny with message opens an editor. Focused speech stays in the field. |
| 25 | Test all decisions at 390 and 1280 pixels. Check large text, the keyboard and command visibility above the composer separately. |
| 26 | Status text accompanies the icons. Keep commands, denial bodies and session labels out of diagnostics. |
| 27 | TestTerminalPermissionRefresh, TestChatTerminalFocus, TestMeshAgreement and TestAttachedTerminalReconnect exercise rendering, focus and isolated recovery. |
| 28 | V10 and V20, workspace and chat owners. [Pixel approval](../../journal/2026-12-25.md#physical-project-shell-and-approval-on-02102) crossed to Chromebase with one receipt. Controller and assistive input checks remain open. |

## AG-02.terminal · Global terminal decisions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-02.terminal r1. Resolve the global session, writer, terminal host, waiting job and call ID for the current user. |
| 2 | Use the terminal decision labels in [project review](#pr-10approve--terminal-decisions-in-project-chat). Opening a host shell describes the selected host's OS account. |
| 3 | Apparat Global Planning Agent → session → pending terminal request. |
| 4 | Switching sessions changes the conversation and terminal together. Return to a pending question by selecting its session. |
| 5 | Let an authorized display submit the user's decision to the session writer. |
| 6 | Wide desktop keeps the terminal beside history and conversation. Narrow displays support Chat, Split and Terminal. |
| 7 | The global writer records the decision. The bound host independently authorizes the terminal operation. A provider slot can serve another job while waiting. |
| 8 | Use the current terminal wait and its session bindings. Check host, sender, checkout, mode, terminal, permission and local ownership before delivery. |
| 9 | Submit global-terminal-decide to the writer. Verify that the returned artifact names the same user and session before local storage. |
| 10 | Display a pending decision immediately. Reconcile on refresh. A completed or superseded job cannot reuse the old controls. |
| 11 | Review the explanation, command, terminal and host. Prefer an explicit terminal on the wait, then the remote binding and session fallback. |
| 12 | Only outstanding human decisions offer approval. Read-Only and a remembered exact rule change eligibility. A changed character requires new review. |
| 13 | The permission view and denial editor own focus separately. Closing either returns to the current chat. |
| 14 | The reply shares the project validation limit. Confirm that an empty message leaves the decision pending. |
| 15 | Acknowledgement, execution and command completion have separate states. A shell can remain active after a command wait expires. |
| 16 | No eligible wait means no approval controls. Verify completed decision cards on reopening the session. |
| 17 | After a failed route, check the writer for an accepted decision before retry. Retried result delivery must reuse the saved outcome. |
| 18 | Changing the remote checkout, terminal or mode on the same host invalidates the old action. Refresh the question before choosing. |
| 19 | Keep the composer, denial text and terminal draft separate when changing the layout or opening permissions. |
| 20 | Preserve the user's reading position during new output. Exercise Jump to bottom separately from approval. |
| 21 | Review by keyboard must move focus without dispatch. Activate the refreshed button explicitly. |
| 22 | Check D-pad and Back in each pane, including a pending approval when the permission view closes. |
| 23 | Test touch selection, a stale tap after a refresh, and a deliberate fresh tap. Verify a single owner decision. |
| 24 | Command search rechecks the visible job. Spoken review can focus the exact approval button. It cannot grant that permission. |
| 25 | Test 390 × 844 and 1280 × 844. Inspect safe insets, readable shell details and the denial keyboard on hardware. |
| 26 | The transcript labels manual, automatic and denied decisions. Keep terminal content and typed replies private. |
| 27 | TestDenyWithMessage, TestExactCommandApproval, TestTerminalPermissionRefresh and TestAttachedTerminalReconnect cover distinct parts of the flow. |
| 28 | V10 and V20, planning writer and terminal host. [Pixel approval](../../journal/2026-12-25.md#global-shell-handoff-on-02107) crossed to Chromebase with one receipt. [Compact review](../../journal/2026-12-25.md#compact-global-terminal-and-review) used a fixture. [Pixel landscape](../../journal/2026-12-26.md#compact-global-on-pixel) showed both host choosers and the composer. [Pixel Global approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) in landscape produced one receipt and verified grant cleanup. |

## PR-16.delete · Local output deletion

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-16.delete r1. Address kind task-output-review, owner project ID, target run ID. |
| 2 | Delete output changes to Confirm Delete output. Check the spoken and accessible names on hardware. |
| 3 | Projects → checkout → Tasks → Run history → result → Open output → Output details. |
| 4 | Back from details cancels confirmation and returns to the selected result. |
| 5 | Delete the local run's output while retaining the history entry and other runs using those bytes. |
| 6 | Shared desktop and narrow detail pane. Remote worker IDs have no local deletion route. |
| 7 | Project owner reads the run by project and ID. Only completed runs enter deletion. |
| 8 | Check the current run state and recorded digest at the owner. A cached label grants no authority. |
| 9 | The first activation changes only the confirmation. The second sends delete-artifact with the same project and run. |
| 10 | The owner marks the record deleted before checking other references. On success the client reloads history. |
| 11 | Details show the verified artifact metadata. Keep content and digest out of diagnostics. |
| 12 | No editable values. Require a valid local project, run and selected detail view without pending work. |
| 13 | Output details is a child view. Confirmation reuses the existing control. |
| 14 | A repeated click on the original button cannot confirm. Changing the run invalidates the prior confirmation. |
| 15 | A pending request prevents a second dispatch. Check the busy label on a slow device. |
| 16 | An interrupted run has no verified output to delete. Remote details remain readable. |
| 17 | If the reply is lost, reopen Run history and check the durable state before any further action. |
| 18 | An old catalog address or button cannot operate on a replacement run. Check removal during review. |
| 19 | No draft is involved. Deleting output leaves the original source file alone. |
| 20 | Check history paging and selection after the refresh and after rotation. |
| 21 | Verify Tab, Shift+Tab and Enter against the current label. Review must never send a request. |
| 22 | Use the shared D-pad route. Back cancels even after the first activation. |
| 23 | Test a touch activation and a repeated tap on the stale control. Confirm only on the rebuilt button. |
| 24 | “Open review output deletion” focuses the local button. A missing or stale target sends no request. |
| 25 | Render at 390 and 1280 pixels wide. Hardware font scaling and safe insets still require observation. |
| 26 | Text distinguishes confirmation without color. Keep private checkout names and outputs out of evidence. |
| 27 | TestTaskOutputControls checks visibility, focus, double activation, stale identity, Back and a synthetic request. TestWorkspaceFileAndArtifactProtection checks retention. |
| 28 | V10 and V20, project owner. TestInterruptedOutputRemoval checks restart after failed removal and preservation of shared bytes. TestOutputRemovalBoundaries checks expiry and transaction failures. Physical input and accessibility remain open. |

## CL-02.route · Last successful worker sign-in

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-02.route r1, Devices table. |
| 2 | Via (relays) and Sign-in ms. Check spoken units on hardware. |
| 3 | Cluster → Cluster Status → Devices, after Last contact. |
| 4 | Back returns to the Cluster selector on narrow screens. |
| 5 | Distinguish a direct login from a relayed login and inspect its duration. |
| 6 | Shared table on wide and narrow displays. |
| 7 | WorkerDirectory supplies the local observation for this user and worker. |
| 8 | Only approved sign-in records a sample. A past path grants no access. |
| 9 | Reading these columns sends no request. |
| 10 | The next successful login replaces the sample. No persistent change. |
| 11 | Count and milliseconds only. Relay names and addresses remain private. |
| 12 | No fields to edit. Zero means direct only with a direct route and known duration. |
| 13 | No child page or modal. Use the existing table viewport. |
| 14 | Reject observations across denial and readmission. |
| 15 | A dash means unavailable. A missing relay report can coexist with a known duration. |
| 16 | Paused and denied workers show neither measurement. |
| 17 | During retries check Last contact. The sample describes an earlier success. |
| 18 | A new process starts without a sample. Older attached clients omit both columns. |
| 19 | No drafts or submission. |
| 20 | Check the same device row after refresh and horizontal travel. |
| 21 | Focus the Columns arrows with Tab and Shift+Tab and activate with Enter. |
| 22 | D-pad moves focus. Confirm moves the viewport. |
| 23 | Check horizontal drag and vertical detail travel independently. |
| 24 | Read-only values add no command. Use Cluster Status. |
| 25 | Scrolled 390×844 and 1280×800 fixtures displayed 2 and 12.50 with both headings. |
| 26 | Text conveys missing readings without color. Verify screen reader and scaling on device. |
| 27 | TestMeshReconnect, TestOverlayFallback, TestDirectoryStatusNegotiation, TestClusterConnectionStates and TestDeviceColumnsNavigation. |
| 28 | Cluster Stage 0.7 and V07. Physical handoff and input checks remain open. |

## AG-02.sessions · Planning session history

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-02.sessions r1. Address by current owner and session ID. Distinguish unsent local prompts from saved sessions. |
| 2 | Session history, plus glyph for New session, Refresh and each session title. Check screen reader names on device. |
| 3 | Apparat Global Planning Agent → Session history. First column on desktop, separate page on narrow screens. |
| 4 | Planning session history focuses the pane or opens the page. Back from narrow chat returns to the list. |
| 5 | Select a prior session. Its own transcript, draft and terminal should replace the previous selection together. |
| 6 | Direct personal runtime and attached Linux personal display. A display-only lease cannot read personal sessions. |
| 7 | Use the current signed-in reader. Discard a response after the reader or selected session changes. |
| 8 | SavedPlanningView reads the private replica. PlanningDesktopView also requests headers while checking the selected transcript with workers. |
| 9 | Selecting a row changes local focus and cancels the previous read. It sends no chat message. |
| 10 | Check the local result before the worker result. Retry after a completed poll. Refresh advances the next check. |
| 11 | Unsent drafts first by most recent departure, then saved sessions by newest start. Show title, status icon and Last Update. Check two sessions with matching titles. |
| 12 | New session, Refresh and Resume by ID. Resize sessions and chat is available with a live desktop divider. |
| 13 | Selecting opens a conversation. Editing its title is a separate action. |
| 14 | Cancel the previous read on selection. A late reply may not replace the selected chat. |
| 15 | Check loading with empty storage and with headers already available. |
| 16 | An empty list explains how to start. Keep saved rows when the remote check is incomplete. |
| 17 | Check the worker notice with no remote hosts. Reconnect and verify the authoritative revision separately. |
| 18 | Lock the reader and check that session titles, drafts and actions disappear. Reauthorize before resuming. |
| 19 | Switch chats with different unsent drafts. Returning restores the in-memory draft for that session. |
| 20 | Local headers page by 32. Scroll past the boundary and select the oldest. Verify Refresh and retained offset. |
| 21 | Use Alt+6 and focus the pane. Check Tab order, arrow traversal and Enter outside editors. |
| 22 | Test D-pad and confirm. Back leaves resize mode before leaving the page. |
| 23 | Activate a title, drag a divider and scroll the list. A scroll gesture must not send a prompt. |
| 24 | Planning session history and Resume use planningActions. Text focus owns dictation. Check ambiguous titles. |
| 25 | Paired packaged Linux displays at 1280×800. Verify narrow history, scaling and safe insets on hardware. |
| 26 | Title and date identify the row. Check non-color status and spoken labels. Record no real transcripts. |
| 27 | TestPlanningUnsentHistory, TestDesktopPlanningSessionSelectionAndResize, TestPersonalSessionBoundary, TestPersonalHistoryLimit and TestAttachedPagedHistoryHandoff. |
| 28 | V03 and V20, planning owner. [Packaged selection](../../journal/2026-12-22.md#m4--first-history-selection-correction) passed with local fixtures. [Attached history in both relay directions](../../journal/2026-12-25.md#attached-history-in-both-relay-directions) passed with isolated services. Physical display handoff remains open. |

## CL-02.devices · Saved device directory

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-02.devices r1. Identify a worker by pin within the current reader's directory. |
| 2 | Cluster Status → Devices. Cluster Devices is the selector group. Check accessible names on hardware. |
| 3 | Cluster → Cluster Status. The Devices table follows Cluster hardware. |
| 4 | Select Cluster Status or return from its settings gear. Narrow Back returns to the selector. |
| 5 | Distinguish a local inventory, an unavailable directory and an authorized empty list before adding a device. |
| 6 | Direct GUI and personal Linux display. A display-only session needs a personal display to inspect saved workers. |
| 7 | Check the reader before and after retrieval. A different user or a locked session loses previous rows. |
| 8 | WorkerDirectory and GUIPeers supply the current projection. Check contact age separately from service state. |
| 9 | Refresh asks for another sync. Opening the table never pairs, approves or updates a worker. |
| 10 | WatchServices coalesces change hints with a ten-second ticker and bounds each query cycle to two seconds. |
| 11 | Order by visible name. Check connection, inference, route, contact age, relay count, sign-in time, hardware and usage. |
| 12 | Columns arrows change horizontal position. The device controls live in the selector. |
| 13 | Open the status gear separately. No cell edits or confirmation on the read-only table. |
| 14 | Retain a previous result after a failed read only for matching personal and local device IDs. Show incomplete refresh. |
| 15 | Check the first read and refresh while an owner is slow. |
| 16 | Only an authorized empty directory should report no saved inference workers. A failed read suggests Refresh. |
| 17 | Retained observations may be stale. Check their age before relying on them and recover with a fresh read. |
| 18 | Locked readers need personal unlock. Check access denied and incompatible status independently on each row. |
| 19 | No editable fields or drafts. |
| 20 | Check the current row and horizontal offset after rebuilding. Scroll the detail view separately. |
| 21 | Alt+3 opens Cluster. Use the shared focus route for status and Columns arrows. |
| 22 | Use D-pad and confirm to scroll. Back returns to the selector on narrow screens. |
| 23 | Vertical swipe reveals Devices. Drag across a row to move columns. Check the lower edge near PTT. |
| 24 | Use Cluster Status. For equal names verify two device paths, a distinct fingerprint under each selector and one match per full path. |
| 25 | Verify wide and narrow states and repeat under font scaling. Compare the signed-out phone with both fixture widths. |
| 26 | Text distinguishes reader and refresh states. Do not record identifiers, peer names or addresses in diagnostics. |
| 27 | TestDistinctDeviceReports, TestDirectoryReadBoundary, TestClusterDirectoryGuidance, TestAttachedDisplayCatalog and TestDeviceColumnsNavigation. |
| 28 | V21, Cluster owner. [Pixel gestures](../../journal/2026-12-22.md#0253-delivery-and-pixel-table-navigation) reached missing readings. [Locked guidance](../../journal/2026-12-22.md#0254-delivery-and-locked-directory) passed. Authenticated live failover remains open. |

## BO-01.connect · Linux display consent

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-01.connect r1. Scope is one installation, daemon lifetime and requesting process. |
| 2 | Connect Apparat display. The explicit approval choice is Allow this client. Verify accessible title and choice labels on hardware. |
| 3 | Launch → attach → personal display. Admission precedes the HUD. |
| 4 | Launch apparat attach --personal for the selected root. Cancel closes the attempt and leaves the daemon available. |
| 5 | Attach a personal client under local authority and release that authority on final disconnect. |
| 6 | Linux private service. The ordinary display connection carries no personal grant. |
| 7 | Check local peer account, secret locator, requester PID and consent or recognized display. The current device and person must permit access. |
| 8 | Discover the current endpoint. The service issues a temporary token tied to the process and current session. |
| 9 | authorize reserves a slot for its control socket. It can initiate local unlock or enrollment but never approves a remote join. |
| 10 | Connection loss cancels the lease. Check service availability independently before opening another client. |
| 11 | Verify the local process description before approving. There are no sortable rows. |
| 12 | Four personal slots include pending approval and cleanup. A fifth caller cannot prompt. Display-only status has its own request. |
| 13 | Native consent can lead to separate node and personal prompts or enrollment. |
| 14 | Reject an unknown process or a display that was not just launched. Reconnect using fresh consent. |
| 15 | Initial connection allows three seconds. Approval has a separate three-minute deadline. |
| 16 | A missing locator, failed approval or full service leaves the client without personal data. |
| 17 | Close an unused display before retrying at capacity. Never launch a fallback writer against the same root. |
| 18 | A stale endpoint cannot open the new daemon. Changing identity ends existing personal access. |
| 19 | Do not persist the session token or credentials in the client. No chat draft is created by consent. |
| 20 | One approval per incoming request. No refresh gesture or automatic approval replay. |
| 21 | Verify native Tab order, Return on the selected choice and Escape cancellation. |
| 22 | Verify controller access to the native prompt and safe cancellation independently of HUD focus. |
| 23 | Check pointer and touch dismissal. A repeated activation cannot authorize a different client. |
| 24 | Consent has no action catalog address. Never route voice input to a private prompt. |
| 25 | Check native dialog sizes on Linux and handhelds. Packaged fixtures use Xvfb. |
| 26 | Record only counts and outcomes. Omit passwords, tokens and local identifiers from evidence. |
| 27 | TestPersonalDisplayCapacity, TestPersonalSessionBoundary and TestDesktopServiceDiscovery. |
| 28 | V02 and V19, desktop service owner. Verify display capacity separately from native input and platform checks. |

## PR-19.paste · Input to a live chat terminal

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-19.paste r1. Resolve the conversation, terminal ID, host and shell environment. |
| 2 | Paste. Check the visible button and the command directory name against the accessible label. |
| 3 | Project chat or Apparat Global Planning Agent → Terminal or Split → live shell. |
| 4 | Enter through the button, Ctrl+Shift+V or the live terminal clipboard task. Return focus to the same shell. |
| 5 | Deliver the requested text, including line breaks, once to the selected terminal. A trailing newline can run a command. |
| 6 | Desktop can show chat and shell together. Narrow layouts share the terminal controls. Check native clipboard access separately. |
| 7 | Require a live selected shell and active chat. The global terminal belongs to its assigned device. The owner checks admission and terminal control. |
| 8 | The client reads the platform clipboard on activation. The terminal owner supplies state and screen updates. Reject a replaced target before reading. |
| 9 | The terminal-clipboard task queues input for chat-terminal-input. Global input carries the expected checkout to the runtime. |
| 10 | Invalidate the old action on target change. Rebuild the surface and check the newly displayed host before another paste. |
| 11 | Review the displayed host, environment, live screen and caret. Keep retained history and live output distinct. |
| 12 | Offer Paste on live input only. A selection enables Copy. An ended terminal and retained history can still support copying. |
| 13 | Permission review, shell choices and history take input ownership. Check that a delayed paste cannot act there. |
| 14 | Reject empty or malformed clipboard text and NUL. The queue holds at most 65,536 bytes. Preserve the selection on a read failure. |
| 15 | Wait for a Running screen. Observe the response before assuming completion. A successful local clipboard read does not establish execution. |
| 16 | Exercise an empty clipboard, non-text content and an empty terminal. Verify the visible diagnostic and a new paste after recovery. |
| 17 | Drop queued input on a failed terminal request or replacement. Inspect the recovered screen before entering anything again. |
| 18 | Test revoked control, a locked personal session, an expired display lease and an older service without the binding check. |
| 19 | The separate Projects terminal stages its input in a draft. Live chat Paste sends immediately. Preserve the unsent chat composer in either case. |
| 20 | Freeze selected output during updates. Check scroll and selection across split layout changes and clear them on a different target. |
| 21 | Ctrl+Shift+V pastes, Ctrl+Shift+C copies, Ctrl+C interrupts and Ctrl+] returns to navigation. Check Tab order around Copy and Paste. |
| 22 | Use the D-pad to focus Paste and activate once. Back from history must restore the selected session without input. |
| 23 | Tap Paste and select output by drag or touch hold. Verify selection remains separate from scroll and resize gestures. |
| 24 | Resolve the terminal-clipboard task against the live address at invocation. Keep focused dictation and command navigation separate. |
| 25 | Exercise 390 and 1280 pixel widths. Check keyboard insets, large type and button reachability on hardware. |
| 26 | Announce focus and error text without exposing clipboard content, terminal bytes or session credentials in logs. |
| 27 | TestChatTerminalHandoff, TestTerminalInputHandoff, TestTerminalOutputClipboard and TestProjectTerminalClipboardViews cover target changes and rendering. TestLandscapeChatKeyboard covers focused editor bounds. |
| 28 | V10 and V20. [Packaged Linux baseline](../../journal/2026-12-22.md#v20--linux-terminal-clipboard-baseline-on-0255) and [fixture handoff](../../journal/2026-12-22.md#v20--terminal-input-handoff). [Pixel Project retries](../../journal/2026-12-26.md#pixel-relay-retries-on-02115) confirmed newline execution. [Pixel Global approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) confirmed a paste without a newline stayed at the prompt. Check landscape IME and native controller separately. |

## PR-05.registration · Local registration removal

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-05.registration r1. Use the selected local project ID and the current rendered review. |
| 2 | Remove from list, then Confirm removal of project records. Check accessible names and confirmation width separately. |
| 3 | Projects → selected checkout → Files → Folder options → Repository details. Missing folders open the registration directly. |
| 4 | Select a row or focus its removal control through Review project removal. Return to Projects after removal. |
| 5 | Remove the selected registration and associated records while preserving the checkout and unrelated registrations. |
| 6 | Exercise a personal desktop client and a narrow local client. A worker summary cannot offer local removal. |
| 7 | The project must be local, selected, present and outside edit mode. Exclude a pending request or withdrawn project. |
| 8 | Read the project catalog by registration ID. Replacing the catalog cancels the current review even if an ID survives. |
| 9 | The first activation only changes the label. Only the new button can call RemoveProject. The owner serializes the change. |
| 10 | Read the catalog again after the request. Confirm the removed ID disappears and no unrelated entry is removed. |
| 11 | Check the host-qualified name, folder, checkout status and available task labels before removal. |
| 12 | Offer Edit registration separately. Hide the removal control while editing or working. |
| 13 | Confirmation stays inline. Opening a different project or leaving the tab must clear it. |
| 14 | Reject an old button, repeated first click or duplicated final click. Inspect removal errors before retrying. |
| 15 | Working and Cancel follow the existing Projects request lifecycle. Verify return after the owner responds. |
| 16 | Test the last local record and a mixed list with an unavailable folder. An empty list still permits New Project. |
| 17 | On a lost response read the list before retrying. Never repeat a removal as part of an automatic refresh. |
| 18 | Reject a stale command after withdrawal. Check unavailable folders retain the local option to remove their registration. |
| 19 | Switching to Edit registration cancels review. Removing project records can affect saved drafts. Do not promise draft recovery after removal. |
| 20 | Refresh the list and check selection by ID after reordered rows. A changed index cannot stand for the old project. |
| 21 | Use keyboard focus and separate activations. Navigation alone must not call the owner. |
| 22 | Use the D-pad to reach the control. Back from narrow detail returns to the list and clears confirmation. |
| 23 | Activate by pointer and touch. Switch to another row before confirming, then return and require the original label. |
| 24 | The registration-review address uses the local project ID. A spoken exact match focuses the current control. It cannot submit either step. |
| 25 | Check 390 and 1280 pixel layouts, safe insets and large type. Ensure confirmation remains readable with long folder names. |
| 26 | Expose the changed label to focus navigation. Keep paths, project contents and private names out of diagnostics. |
| 27 | TestRegistrationRemoval checks selection, voice focus, stale commands, Back, tabs, edit mode, refresh and one confirmed call. TestWithdrawnProjectCatalog covers withdrawal. |
| 28 | V20, project owner. [Baseline and rendered regression](../../journal/2026-12-22.md#v20--registration-removal-review). The Pixel observing withdrawal on a remote owner remains separate. |

## CL-12.decision · Decision Generation transfer controls

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-12.decision r1. Identify a cell by cluster, worker fingerprint and canonical tag. Bind cancellation to the setup ID. |
| 2 | Decision Generation, Models by Host, Copy, Download and Cancel setup. Preserve the check mark in the page title. |
| 3 | Cluster → Decision Generation → Models by Host → destination cell. Prefill TPS and Eval TPS follow the same host order. |
| 4 | Enter by section or catalog. Return from cost review to the matrix. Copy and cancellation stay inline. |
| 5 | Prepare the chosen model on one authorized destination and observe the worker receipt on independent displays. |
| 6 | Compare narrow Android and wide Linux clients. Check a display without personal access separately. |
| 7 | Require administrator authority, a fresh compatible worker and a current operation. Other authorized readers can follow progress. |
| 8 | Compare projected inventory, setup ID, phase and byte counts with the destination. Historical observations have no active controls. |
| 9 | ModelOperation carries install-model or cancel-model. Check the destination, selected source, version and setup ID at invocation. |
| 10 | Poll local requests and follow the worker watch. Discard pending local state on role loss, worker removal or replacement. |
| 11 | Keep installation, prefill and evaluation separate. Keep the phase and recorded source visible. Show byte counts only for a matching attempt with valid totals. Check reported percentages against transferred bytes. |
| 12 | Prefer a verified peer. Inspect the cost before confirming internet transfer. Reject a changed source or attempt. |
| 13 | A busy destination suppresses another install. A second click during cancellation cannot issue a second request. |
| 14 | Confirm cancellation only from the destination. A timeout requires a fresh check before retry. |
| 15 | Check Downloading, Cancelling…, Interrupted and Cancelled. Lose contact just after requesting cancellation. Expect the last seen phase and percentage. |
| 16 | Check no workers, missing model, unavailable source and installed model without qualifying throughput samples. |
| 17 | Restore the route, inspect the attempt, then retry an interrupted setup. An old cancel must never reach the replacement. |
| 18 | Withdraw administration during a pending operation. Reauthorize and deliver the old reply. Check the new cell and command directory. |
| 19 | No editable draft. Cancelling the registry review must leave the destination unchanged. |
| 20 | Scroll the horizontal window through every host. Preserve the selected fingerprint when reports reorder. |
| 21 | Check Tab and Shift+Tab around column controls, cell actions and registry review. |
| 22 | Exercise directional focus at both ends of the table. Back cancels review without installation. |
| 23 | Swipe sideways or tap the column arrows. A scroll must never start a transfer. |
| 24 | Resolve the current operation address including ModelRevision. Check a stale cancellation after a retry and distinct hosts with matching names. |
| 25 | Compare 390 and 1500 pixel layouts. Verify large text, inset clearance and the last row on hardware. |
| 26 | Show status in text independently of color. Keep private names and credentials out of diagnostics. |
| 27 | TestClusterModelMatrix, TestMatrixAttemptDetails, TestModelActionInline, TestModelProgressRecovery, TestModelPendingWithdrawal and TestMeshModelRetry cover controls and worker observations. |
| 28 | V09 and V21. See the [decision audit](../verification/migration-baseline.md#v21--decision-generation-checks-on-0245) and [pending cancellation](../../journal/2026-12-22.md#v21--pending-cancellation). [Pixel and Steam Machine](../../journal/2026-12-25.md#physical-transfer-restart-and-cancellation-on-02107) agreed during a V100 restart, retry and cancellation. [Signed Pixel counters](../../journal/2026-12-26.md#signed-pixel-transfer-counters) agreed with all four records. |

## PR-12.conflict · Repeated changes during draft review

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-12.conflict r1. Identify the owner, registration, relative path and revision used to open the draft. |
| 2 | Edit, Save or Save to host, Compare with saved file, Keep draft against reviewed revision and Cancel. |
| 3 | Projects → checkout → Files → document → Edit → Save. |
| 4 | Successful save returns to Files. Cancel returns to the document after confirmation if the text changed. Check Back with the keyboard open. |
| 5 | Resolve a competing write without losing current input or overwriting a later revision. |
| 6 | Local editing works offline. A remote review needs the current owner. |
| 7 | The local service holds the draft. A remote save requires an administrator on an admitted device. |
| 8 | Compare reads the owner revision separately from the draft’s opening revision. |
| 9 | A confirmed revision conflict identifies the changed file beside Save, leaves the draft editable and offers comparison. A missing private reply shows Save unconfirmed. |
| 10 | A rebase checks the reviewed revision. Save is a separate conditional write. Confirm success against owner bytes and the client draft store. |
| 11 | Show the draft in the editor and the current checkout contents below the editing tools. |
| 12 | Review is explicit. Changing the draft does not submit or approve a save. |
| 13 | Keep draft against reviewed revision replaces Compare only while a comparison is available. |
| 14 | Reject an empty or superseded review. If the owner changes again, compare again before accepting the new base. |
| 15 | While a request is outstanding, check repeated activation and typing during the read. |
| 16 | Exercise an empty document separately from a deleted file. A missing file must not authorize creation through review. |
| 17 | On a failed review, retain the buffer and restore Compare. A retry must read the latest checkout contents. |
| 18 | Ignore results from a different project, path or opening revision. A read-only review freezes the draft and withdraws write controls. Reopen after access returns. |
| 19 | The active draft takes precedence over an older stored copy returned by Compare. Verify selection and composition after resizing. |
| 20 | Scroll below the tools for the owner text. Keep document scrolling distinct from page scrolling. |
| 21 | Check forward and reverse Tab, keyboard activation and text navigation before and after an error. |
| 22 | Verify controller focus reaches Compare after a failed review without activating Save. |
| 23 | Tap Edit and Save on a disposable phone project. Dismiss the keyboard to inspect both versions. |
| 24 | Voice entry in the document must remain dictation. Opening the workspace by name must never apply the draft. |
| 25 | Check narrow and wide layouts and long owner names. Keep the second review reachable at large text sizes. |
| 26 | Explain retry in text. Record only synthetic content and aggregate receipt counts. |
| 27 | TestAttachedWorkspaceConflict, TestDocumentSaveFailurePlacement, TestDocumentReviewDemotion, TestClusterWorkspaceRoleMatrix, TestDocumentReviewRetry, TestLocalWorkspaceOffline, TestMeshWorkspaceSaveRecovery and TestWorkspaceResizePreservesPresentation exercise the editor and owner. |
| 28 | V20, Projects and workspace maintainers. [0.2.141 delivery and competing editors](../../journal/2026-12-27.md#02141-delivery-and-competing-editors) passed on Linux. [Published editor after a missing private reply](../../journal/2026-12-27.md#published-editor-after-a-missing-private-reply) exercised timeout, retry, two editors and comparison. [Physical edits](../../journal/2026-12-24.md#physical-concurrent-edits-and-withdrawal) and [packaged second review](../../journal/2026-12-24.md#0260-delivery-and-packaged-conflict-recovery) passed separately. Hardware input comparisons and repeated conflict on the updated phone remain open. |

## CL-04.settings · Ordering authority

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-04.settings r1. Bind the administrator view to the selected worker and current personal owner. |
| 2 | Cluster settings, Synchronization, Enable worker ordering, Recover lost authority and Change interval. |
| 3 | Cluster → gear → authorized worker → Synchronization. One eligible worker opens directly. |
| 4 | Back cancels the review and returns to Synchronization. A second visit has a separate confirmation. |
| 5 | Transfer ordering to the worker exactly once when the original ordering device is lost. |
| 6 | A paired installation needs the same personal owner identity and its own authorized device. |
| 7 | The worker checks the authenticated actor, owner, prior authority, target, epoch and policy head. |
| 8 | Read the current governance view over the pinned worker session. The durable result is a signed policy receipt. |
| 9 | An original ordering device can initiate handoff. The paired owner sees recovery. Once the worker orders policy, check the interval control instead. |
| 10 | The confirmed recovery uses [the proposal endpoint](../api.md#pinned-worker-api). Verify worker ordering, the advanced epoch and receipt cursor after synchronization. |
| 11 | Show policy revision, check interval and ordering device. Verify the intended destination on the review screen. |
| 12 | No editable fields are required to confirm recovery. Do not infer confirmation from opening the page. |
| 13 | The command retains its initial ID, policy revision and epoch during retry. |
| 14 | Reject a competing confirmation after another device has completed recovery. |
| 15 | While Contacting worker… is visible, repeat activation must not submit a second command. |
| 16 | An empty administrator list must not offer recovery for an unregistered worker. |
| 17 | If contact fails after submission, compare current authority and receipts before deciding whether to retry. |
| 18 | Withdrawal closes the affected stack. Discard late page responses and activations. Revocation is a separate action. |
| 19 | Check the parent scroll and focus bookmark on Back. Never retain a cancelled confirmation as a new decision. |
| 20 | Scroll long fingerprints without losing the target selection. This command has no result pagination. |
| 21 | Exercise forward and reverse Tab and keyboard activation separately on the parent and child pages. |
| 22 | Verify directional focus, single activation and controller Back with an open review. |
| 23 | Tap a worker, open the review, leave and reenter. An old event must not activate the new button. |
| 24 | Recheck stale action addresses after role loss. A navigation match cannot authorize recovery. |
| 25 | Verify 390 and 1280 pixel layouts, large text, long hostnames and back navigation. |
| 26 | Distinguish device loss from personal key compromise in the guide. Keep credentials and private device identifiers out of evidence. |
| 27 | TestMeshOrderingRecovery, TestClusterRecoveryConfirmation, TestClusterRoleWithdrawal and TestClusterSettingsNavigation cover the runtime and rendered interaction separately. |
| 28 | V21, Cluster and policy maintainers. [Isolated ordering recovery](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) passed. Hardware input and live administration remain open. |

## CL-02.connection · Worker contact

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-02.connection r1. Match the reader and device pin across updates. |
| 2 | Connection and Last contact. Check both headings when read aloud. |
| 3 | Cluster → Cluster Status → Devices. |
| 4 | Follow CL-02.devices field 4 and return to the same worker. |
| 5 | Determine whether this console recently heard from this worker. |
| 6 | Native console and personal display with a directory result. |
| 7 | Apply CL-02.devices field 7 before restoring observations. |
| 8 | WorkerInventory.LastContact uses seconds. A nonnegative age through 120 seconds counts as Connected unless retrying or overridden by policy. |
| 9 | The table is read-only. Refresh cluster requests synchronization. |
| 10 | Apply CL-02.devices field 10. Recalculate elapsed time on refresh. |
| 11 | Device order by name. Connection follows Device. Last contact follows Route and shows elapsed time. |
| 12 | Move with Columns arrows or a horizontal drag. No row toggle. |
| 13 | No detail dialog for either value. |
| 14 | A future timestamp is stale even if the displayed duration clamps to zero. |
| 15 | Expect Unknown before the first authenticated response. |
| 16 | This device identifies the local installation. A missing timestamp displays a dash. |
| 17 | Keep a prior path during Retrying. Verify a new owner read after reconnection. |
| 18 | Access denied hides age and route. Paused hides route. An incompatible inference report can coexist with Connected. |
| 19 | No draft or saved choice. |
| 20 | Follow CL-02.devices field 20. Recheck identity after returning from the age column. |
| 21 | Tab to the arrows, activate with Enter and reverse with Shift+Tab. |
| 22 | Move between arrows with the D-pad. Confirm scrolls. Follow CL-02.devices for Back. |
| 23 | Pan from Connection to Last contact without switching tabs. |
| 24 | Cluster Status opens the table. No cell operation to dispatch. |
| 25 | Check both columns at 390 and 1280 pixels and repeat at large type. |
| 26 | Read the state as text. Omit addresses and worker labels from evidence. |
| 27 | TestClusterConnectionStates, TestWorkerPresence, TestMeshReconnect and TestDeviceColumnsNavigation. |
| 28 | V21, Cluster owner. [Live LAN return](../../journal/2026-12-24.md#three-worker-lan-return) covers the phone. Screen reader and mixed display parity remain open. |

## CL-02.availability · Inference readiness

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-02.availability r1. Key each capability report to its own worker. |
| 2 | Inference, a text column without a separate icon. |
| 3 | Cluster → Cluster Status → Devices, between Connection and Route. |
| 4 | Use CL-02.devices field 4. Return to the same table position. |
| 5 | Identify a reachable worker whose inference service cannot serve the requested workload. |
| 6 | Shared console table. Check older local displays separately for status negotiation. |
| 7 | Require an authorized directory. A service label confers no right to execute. |
| 8 | Compare LastContact with Observed. Inventory freshness allows ages from −30 through 120 seconds for a positive timestamp. |
| 9 | Reading the cell neither starts a provider nor submits a task. |
| 10 | Recompute after service status or inventory updates through CL-02.devices field 10. |
| 11 | Check Text available, Decisions available and Text and decisions available on the same named row. |
| 12 | No workload picker in this column. Use the table controls. |
| 13 | No modal or child page. Model setup has a separate destination. |
| 14 | A provider problem makes inference unavailable even when contact succeeds. Clear the problem and require a fresh capability report. |
| 15 | Unknown while waiting for inventory. |
| 16 | A roster entry without its own worker report shows No direct report. Test local inventory separately. |
| 17 | A stale observation can show Unknown alongside Connected. Retrying or a reported inference outage prevents a ready result. |
| 18 | Exercise Access denied with Unavailable, Paused, Catching up, Synchronizing and Incompatible. Verify readmission with fresh observations. |
| 19 | No unsaved choice. |
| 20 | Preserve row and viewport through capability changes. No separate pagination. |
| 21 | Follow CL-02.connection field 21 and reveal the entire heading. |
| 22 | Confirm the right arrow, reverse and use Back as in CL-02.devices. |
| 23 | Drag to Inference then vertically past the card. Verify touch ownership. |
| 24 | Use Cluster Status. No inference action belongs to this value. |
| 25 | Check the longest combined label at both widths, large type and narrow safe insets. |
| 26 | Preserve text without color and keep model names out of diagnostics. |
| 27 | TestWorkerPresence, TestClusterConnectionStates, TestInterruptedWorkerPresentation and TestDirectoryStatusNegotiation. |
| 28 | V21, Cluster and inference owners. Verify hardware clipping, accessibility and older display fallback separately. |

## CL-02.usage · Lifetime provider totals

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-02.usage r1. Compare the same executor across paths. |
| 2 | Tokens generated and Prompts served. Check accessible names with the device context. |
| 3 | Cluster → Cluster Status → Devices, final two columns after Disk GiB. |
| 4 | Enter through CL-02.devices and return left to recover the device name. |
| 5 | Distinguish lifetime output tokens and completed prompts from queue length and recent model throughput. |
| 6 | Shared device table with a saved, observed or roster count. |
| 7 | Use only reports visible to the current reader. No job body is required. |
| 8 | Compare saved and observed usage by prompt count. Keep both counters from the same report. Direct data takes precedence over indirect data. |
| 9 | Reading or scrolling cannot reset counters or invoke a provider. |
| 10 | Requery through CL-02.devices field 10. Compare a controlled completion with the executor receipt. |
| 11 | Two unsigned decimal counts per device. Preserve device order and skip duplicate paths. |
| 12 | Columns arrows move through the hardware columns. Neither total is editable. |
| 13 | No drill-down or private prompt view. |
| 14 | Reject a lower observed prompt count when a newer saved pair exists. Verify the inverse too. |
| 15 | Wait for a report before treating a count as known. |
| 16 | Two dashes distinguish absent information from an explicit zero pair. |
| 17 | Retrying retains earlier counts. A refresh alone cannot establish new execution. |
| 18 | Drop the denied source. Check remaining independent reports and withdraw the prior reader’s values on lock. |
| 19 | No edits or pending draft. |
| 20 | Rebuild at the right edge. Check horizontal offset, vertical anchor and row identity. |
| 21 | Tab to Columns and repeat Enter until both final cells are reachable. |
| 22 | Alternate controller confirmation and keyboard activation. Verify reverse travel and Back. |
| 23 | Drag from the right edge toward the start. A vertical gesture must leave horizontal position unchanged. |
| 24 | Use Cluster Status. Totals have no separate spoken operation. |
| 25 | Verify full final cell bounds at 390 and 1280 pixels. Repeat with scaled fonts and large counters. |
| 26 | Keep units in headings. Exclude prompt text, account names and device addresses from diagnostics. |
| 27 | TestClusterStatusCards and TestDeviceColumnsNavigation. |
| 28 | V21, Cluster and executor owners. [Attached Linux travel](../../journal/2026-12-24.md#mixed-linux-display-and-route-qualification) passed. Android final-column travel and independent provider accounting remain open. |

## CL-01.hardware · Hardware report freshness

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-01.hardware r1. Use the local inventory and the selected reader’s visible directory. |
| 2 | Cluster hardware. Check the title and the saved-report warning with a screen reader. |
| 3 | Cluster → Cluster Status, first detail card above Devices. |
| 4 | Enter through Cluster Status, return from its settings gear, then use Back on a narrow viewport. |
| 5 | Tell which totals may include earlier measurements while a device is offline. |
| 6 | Compare native GUI, personal display and display-only access. A local report can appear without personal unlock. |
| 7 | The service projection drops remote rows on a reader change. Check identity before using a retained directory. |
| 8 | Each contributing device has either current inventory or saved capacity. Current worker capacity requires recent contact and observation, a complete refresh and no pause, denial or retry. |
| 9 | Reading the card cannot contact a provider or change a grant. Refresh cluster requests a new observation. |
| 10 | Check change hints and the ten-second service cycle. Require a redraw when freshness changes even with identical payloads. |
| 11 | Reporting host count, saved-report warning, missing device count, GPU count and unrated GPU count precede the measurements. |
| 12 | No editable values or controls. Use Refresh in the selector. |
| 13 | Gear opens Cluster settings separately. The card has no child dialog. |
| 14 | Reject a future contact as current. Use CL-02.availability for the observation clock tolerance. |
| 15 | Check loading without assuming all saved workers have reported. |
| 16 | No measurements produces an awaiting count when members are known. Missing capacity alone must not trigger the saved-report warning. |
| 17 | “Includes saved reports that may be stale” remains until every contributing report is current or withdrawn. |
| 18 | Remove earlier reader data on lock. Retain permitted paused capacity. Check inference protocol compatibility in Devices. |
| 19 | No edits. The display never writes the capacity cache. |
| 20 | Recheck scroll position after the warning appears or disappears. No pagination. |
| 21 | Alt+3 opens Cluster. Follow the selector focus route and verify the text adds no tab stop. |
| 22 | Confirm Cluster Status with the controller, then Back. The grid does not own directional input. |
| 23 | Scroll vertically across the card. Horizontal table gestures belong to Devices below. |
| 24 | Cluster Status is the existing voice destination. A warning adds no command. |
| 25 | The saved-report warning wraps above the values at 390×844 and fits on one line at 1280×800 in the retry fixture. |
| 26 | Warning uses text. Keep device addresses and persistent identities out of screenshots and diagnostics. |
| 27 | TestClusterHardwareFreshness, TestInventoryFreshnessTransition, TestTimestampHintsDoNotRequestWidgetRebuilds and TestCaptureInventoryDevice. |
| 28 | V21, Cluster owner. Verify the packaged display, Android state changes, scaling and spoken presentation independently. |

## CL-01.capacity · Installed measurements

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-01.capacity r1. Resolve one report per installation before combining hosts. |
| 2 | CPU cores, CPU threads, RAM, GPU VRAM, Disk capacity and Est. INT8 compute. Check units with accessible names. |
| 3 | Measurement grid inside CL-01.hardware. |
| 4 | Enter and return as in CL-01.hardware field 4. |
| 5 | Read installed resources and distinguish incomplete measurement coverage from missing hosts. |
| 6 | Check Linux, Android and older attached data without manufacturing missing metrics. |
| 7 | Apply CL-01.hardware field 7. A saved report cannot grant work. |
| 8 | WorkerInventory.Capacity supplies physical cores, logical CPUs, total RAM and sums of device VRAM and disk sizes. INT8 estimates use four times combined CPU and GPU FP32 rates. |
| 9 | Read-only. Grid construction issues no benchmark, download or setup operation. |
| 10 | Apply CL-01.hardware field 10 and verify the next inventory replaces the previous reading. |
| 11 | Preserve field 2 order. Count cores and threads individually. Use binary byte units and decimal operations per second. |
| 12 | No measurement selector. Use the status section to compare with Devices. |
| 13 | No form or modal. Per-device details have separate routes. |
| 14 | Omit nonpositive and nonfinite contributions. Round scaled values to one decimal place at most. |
| 15 | Wait for a report before showing measurements. |
| 16 | Display a dash for an unreported metric. A fraction beside a label gives contributing hosts over reporting hosts. |
| 17 | Retain installed values during retry and follow the freshness warning from CL-01.hardware. |
| 18 | Remove inaccessible report sources. A GPU without a rate can still contribute memory. |
| 19 | No input, draft or display preference to save. |
| 20 | Preserve the vertical anchor when coverage fractions change. No paging. |
| 21 | Use the parent keyboard route. Metric names do not receive focus. |
| 22 | Verify D-pad travel reaches the adjacent controls without stopping on values. |
| 23 | Drag vertically over the grid and verify the selected device is unchanged. |
| 24 | Follow CL-01.hardware field 24. No executable metric actions. |
| 25 | Verify two columns on the narrow fixture and up to four on desktop. Check scaled units against the widest label. |
| 26 | Use explicit units and visible coverage. A missing measurement has a text equivalent. |
| 27 | TestClusterHardwareTotals, TestClusterStatusCards and TestCaptureInventoryDevice. |
| 28 | V21, inventory owner. Check native GPU reporting and accessibility on each target separately. |

## CL-01.totals · Physical host aggregation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-01.totals r1. Group by host boot digest when present, otherwise by device identity. |
| 2 | Reporting hosts and devices awaiting hardware reports. Confirm singular and plural meanings. |
| 3 | Cluster Status → Cluster hardware summary. |
| 4 | Use CL-01.hardware field 4. Compare with the same membership in Devices. |
| 5 | Count a shared worker and GUI on the same boot once, even across different paths. |
| 6 | Compare same-boot Linux reports with independent hosts and peers without a boot digest. |
| 7 | Membership follows the current authorized directory. Exclude a removed member once its reports disappear. |
| 8 | Resolve directory values, direct reports and local capacity in that order. Empty replacements preserve a prior nonempty observation. |
| 9 | Local calculation only. No command or task ID. |
| 10 | Recompute on service changes. A route change alone must leave the same totals. |
| 11 | Take each metric’s maximum within a boot group and sum across reporting hosts. Use CL-01.capacity units. |
| 12 | No grouping toggle. Host identity is independent of the displayed hostname. |
| 13 | No detail chooser. Inspect individual rows under Devices. |
| 14 | Use the largest observed GPU count and greatest rated count for a common boot. Report the remaining unrated devices. |
| 15 | A newly learned member can await its first report. |
| 16 | Keep devices with no capacity out of the reporting-host denominator. Check a mixed population. |
| 17 | Include retained capacity under the saved-report warning. Never infer that an offline worker can run a task. |
| 18 | A suspended worker can retain capacity. Locked readers lose their prior remote directory. |
| 19 | No editing or saved aggregate. |
| 20 | Refresh after membership loss and recovery. Compare changes by ID before checking scroll alignment. |
| 21 | Follow the same keyboard path as CL-01.hardware. No individual count receives focus. |
| 22 | Confirm and Back follow the containing section. |
| 23 | Vertical drag should leave the totals unchanged. |
| 24 | Use Cluster Status. No action provider for a computed count. |
| 25 | Compare wrapped text at both reference sizes with missing and unrated counts. Check safe insets separately. |
| 26 | Show explicit counts and fractions. Keep boot digests private. |
| 27 | TestClusterHardwareTotals, TestHardwareMembershipChanges and TestClusterHardwareFreshness. |
| 28 | V21, inventory owner. A common boot is observable only where both reports supply the same digest. Verify cross-platform duplicates independently. |

## CL-03.performance · Worker performance table

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-03.performance r1. Key the report by current reader, worker and model name. |
| 2 | Worker performance. Confirm that the accessible title includes Worker. |
| 3 | Cluster → Cluster Status below Devices. |
| 4 | Enter via Cluster Status and scroll past the device totals. Back returns to the selector at narrow width. |
| 5 | Compare qualifying inference rates across active workers without starting another call. |
| 6 | Shared GUI and attached displays when the service supplies inventory and benchmark data. |
| 7 | The executor returns the authenticated user’s measurements. Paused workers leave the active table. |
| 8 | Inference status supplies recent measurements. Match each name against the worker’s current model inventory. |
| 9 | Read-only. The local device’s Performance page owns captures under CL-14. |
| 10 | Rebuild on inventory and status updates and discard the previous reader’s projection on lock. |
| 11 | Hostname, GPU, Model, Prefill TPS, Eval TPS, Samples and Last qualifying call. Keep worker order and group measurements by model. |
| 12 | Use the Columns arrows or horizontal pan. No inline benchmark action. |
| 13 | No dialog. The per-model Text Generation table is separate. |
| 14 | Never attribute another executor’s sample to the current row. Recheck after changing model inventory. |
| 15 | Check the first refresh while workers answer independently. |
| 16 | A worker without a matching sample still has a row. Unavailable measurements show dashes. |
| 17 | Last qualifying call is elapsed time since completion. Verify current connectivity independently in Devices. |
| 18 | Check an incompatible status without a benchmark. Remove revoked data and preserve other authorized reports. |
| 19 | No draft or persisted sort. |
| 20 | Preserve the table’s own horizontal position during refresh, independent of Devices. |
| 21 | Navigate to Columns after the Devices controls and use Enter to reveal Samples. |
| 22 | Check directional movement and confirm on both arrows, then Back. |
| 23 | Verify horizontal swipe stays within the report and vertical scroll returns to Devices. |
| 24 | Use Cluster Status. The performance-command registration operates on diagnostic captures. |
| 25 | Check long GPU and model names, first and last columns, scaled text and safe insets. |
| 26 | Headings identify rates and time. Keep private labels and user identifiers out of test evidence. |
| 27 | TestClusterStatusCards, TestTextBenchmarkLifetimeAndModelRows and TestModelSpeed. |
| 28 | V21, inference owner. Verify populated final columns on both installed clients and distinguish lifetime usage. |

## CL-03.samples · Qualifying measurements

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-03.samples r1. Group the executor’s results by user and served model name. |
| 2 | Prefill TPS, Eval TPS, Samples and Last qualifying call. |
| 3 | Final four columns of CL-03.performance. |
| 4 | Follow the parent table entry and return route. |
| 5 | Confirm how many calls contributed to each rate and how recently the model ran. |
| 6 | Requires executor telemetry. Legacy results without completion time can lack an age. |
| 7 | Filter by authenticated user and executor before ranking. A replicated result does not add a second local execution. |
| 8 | RecentBenchmarks selects up to five qualifying finished jobs per model, newest completion first with descending job ID for ties. |
| 9 | Recalculating a rate neither invokes a model nor changes job history. |
| 10 | Recheck the sample count after a new qualifying result and after one ineligible result. |
| 11 | Divide total eligible tokens by total phase duration in seconds separately for input and output. Show one decimal place. |
| 12 | No editable threshold or sampling controls. |
| 13 | No inspection of individual prompts or jobs from this table. |
| 14 | Require more than 100 uncached input and more than 100 output tokens, positive durations and a stop, tool_calls or length finish. |
| 15 | Test the first qualifying result with no previous measurement. |
| 16 | Distinguish missing telemetry from a reported rate. Totals in CL-02.usage have different inclusion rules. |
| 17 | Verify elapsed seconds for a recent result and clamp future completion times at zero elapsed. |
| 18 | Clear the old reader’s data on denial. Verify a new reader cannot reuse it. |
| 19 | No editable cells. Committed results belong to the executor. |
| 20 | No independent pagination. Preserve the offset with fewer than five samples. |
| 21 | Follow CL-03.performance field 21 through Last qualifying call. |
| 22 | Confirm and reverse through the same table arrows. |
| 23 | Pan to Samples without changing tabs. Return left to verify worker identity. |
| 24 | Read-only values inherit the parent voice route. |
| 25 | Check the narrow layout with a long elapsed time and the wide layout with a fractional rate. |
| 26 | Show textual missing indicators. Use synthetic counts and durations for reproducible comparison. |
| 27 | TestModelSpeed checks unequal durations, cache subtraction, exactly 100 tokens, cancellations and the last five results. TestClusterStatusCards checks the containing view. |
| 28 | V21, persistence and inference owners. Retain the installed-client comparison with actual qualifying calls. |

## CL-14.overview · Local diagnostic performance

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-14.overview r1. Bind to the local installation and selected capture when present. |
| 2 | Performance. Check the local device name in the navigation context. |
| 3 | Cluster → Cluster Devices → this device → Performance. |
| 4 | Select the local device or use its catalog address. Back returns to the device. |
| 5 | Inspect queue health, save bounded diagnostic records and reopen a capture. |
| 6 | Requires a visible local device ID. Export additionally requires an ExportCapture platform adapter. |
| 7 | The local owner supplies local telemetry. Save capture with a worker requires its current administrator permission. |
| 8 | ClusterPage loads queue health, recorder status and completed records from the installation’s telemetry directory. |
| 9 | Save recent telemetry, Save capture with a worker, Record a diagnostic session, Stop recording and Export capture. Preserve a local capture when the paired read fails. |
| 10 | Refresh after saving or stopping. On reopen enumerate completed regular .ndjson files. |
| 11 | Check queued, eligible, running and expired lease counts, oldest eligible wait when shown and the drain message. |
| 12 | Recording and Stop recording are mutually exclusive. Offer Next records only when more data is available. |
| 13 | Open a saved filename to inspect records. Export enters the supported platform document flow. |
| 14 | Reject an invalid filename or cursor. Reject a second concurrent recorder. Keep the source file on export cancellation. |
| 15 | Verify the recording notice and completion after manual stop. |
| 16 | A missing directory leaves the save controls available. A missing health report supplies no counts. |
| 17 | If the worker becomes unreachable, distinguish local-only success from a paired result. Check both correlation records on successful recovery. |
| 18 | Withdraw ineligible worker controls on role change. Check capture access separately from the live service. |
| 19 | No input draft. A recording is bounded by 15 minutes or 4 MiB with periodic snapshots. |
| 20 | Preserve page position when reviewing a file and use the supplied continuation offset. |
| 21 | Use Tab, Shift+Tab, Enter and Escape through commands and saved rows. |
| 22 | Test directional focus from Back to the first action, then confirm and return. |
| 23 | Tap one save action, scroll the records, cancel export and recheck selection. |
| 24 | Check the Performance device link, performance-command for operations and cluster-page for records. Recheck worker access at dispatch. Confirm a voice choice cannot follow a changed worker, file or recording. Legacy attached commands expire with the page. |
| 25 | Check long filenames, wrapped health guidance and narrow export flow at large type. |
| 26 | Redact paths, account names, user content and credentials. Verify synthetic client and worker events share a correlation ID. |
| 27 | TestDeviceDirectoryPoolNavigation, TestPerformanceCommandTargets, TestAttachedCaptureWithdrawal, TestCaptureNames, TestMeshWorkspaceCapture, TestBoundedCapture, TestCapturePageBoundaries and TestCaptureByteLimit. |
| 28 | V21, telemetry owner. Confirm physical recording and export behavior separately on each supported client. |

## CL-14.recent · Save recent telemetry

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-14.recent r1. Identify the current installation and one save invocation. |
| 2 | Save recent telemetry. Check the button name with a screen reader. |
| 3 | Cluster → Cluster Devices → this device → Performance → Save recent telemetry. |
| 4 | Enter on the local page. Remain there after saving. |
| 5 | Publish one readable snapshot of recent local diagnostics. |
| 6 | Available without a registered worker. Verify each platform's private storage. |
| 7 | Use the local runtime or an authorized personal display lease. |
| 8 | Runtime.capture reads the observation ring, queue counts and available inference timing at activation. |
| 9 | capture-save writes capture-*.partial, syncs and closes it, then renames it to .ndjson. |
| 10 | Check the reloaded list after success. The list has no continuous filesystem watch. |
| 11 | Schema 1 header, then up to 1,024 events in sequence order. Compare reported loss with overwritten entries. |
| 12 | One save button. Suppress the command while the page request is pending. |
| 13 | Open a completed filename through CL-14.records. |
| 14 | Check cancellation and an unwritable directory. Show the failure and leave the observer available. |
| 15 | During a pending request check that a second activation cannot start another write. |
| 16 | An empty ring can yield a header alone. Hide unfinished partial files. |
| 17 | Without a worker, save locally. After a lost response inspect the list before retrying. |
| 18 | A disconnected personal display must reconnect. Do not assume that a missing reply means a missing file. |
| 19 | No editable fields. The published file is private and persists across display restarts. |
| 20 | Refresh the page to enumerate completed captures again. Check focus after insertion. |
| 21 | Tab to Save recent telemetry, activate once and check focus on return. |
| 22 | Move down from Back. Check activation and return without a duplicate save. |
| 23 | Drag through the button, then tap once. Count files after each gesture. |
| 24 | Resolve performance-command for capture-save while Performance is open. Verify no entry on the file page. |
| 25 | Check the full label at phone width and the refreshed list at large type. |
| 26 | Read errors without exposing paths or event contents. Verify 0600 permissions in the fixture. |
| 27 | TestBoundedCapture, TestCapturePageBoundaries and TestCaptureByteLimit. |
| 28 | V21. Telemetry owner checks the file. UI owner checks platform focus and accessible status separately. |

## CL-14.paired · Save a paired capture

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-14.paired r1. Key by cluster and worker fingerprint within the local installation. |
| 2 | Save capture with the worker name. Include a distinguishing ID suffix for duplicate labels on current services. |
| 3 | Cluster → Cluster Devices → this device → Performance → Save capture with a worker. |
| 4 | Enter from the local page. Return to it before reviewing the paired file. |
| 5 | Match client and worker observations of a single operation by correlation ID. |
| 6 | Requires a known active worker. Older attached service commands lack durable target metadata. |
| 7 | Read the administrator flag again before opening the pinned worker. The owner enforces permission on the request. |
| 8 | Capture locally first, then request performance-capture over the worker workspace service. |
| 9 | capture-pair writes a paired-*.ndjson file on success. The worker contribution is limited to 512 KiB. |
| 10 | Successful completion reloads the page. On a local-only result refresh to find the saved file. |
| 11 | Compare the two headers. Sequence numbers belong to each reporter independently. |
| 12 | Offer each authorized worker separately. Remove a withdrawn choice on refresh. |
| 13 | Inspect the result through CL-14.records. Use CL-14.export where available. |
| 14 | Deny a stale local grant before saving. Distinguish failed writes from the local-only fallback. |
| 15 | Check one pending command and no second dispatch from the directory. |
| 16 | No authorized worker means no paired option. Keep the local save. |
| 17 | On relay loss preserve local evidence and report that the worker capture was unavailable. |
| 18 | Check paused and demoted workers. Verify that another worker with the same name cannot inherit a command. |
| 19 | No draft. Store the paired file under the installation's telemetry directory. |
| 20 | After a roster change refresh the options. A missing peer does not remove a completed file. |
| 21 | Tab through matching names and check each suffix with focus visible. |
| 22 | Move between the two workers and Back. Verify the selected worker in the resulting header. |
| 23 | Select the second wrapped label on a phone. Check drag cancellation separately. |
| 24 | A shared worker name needs a choice. On older services verify page-scoped option paths expire on refresh. |
| 25 | Check the last ID character on two matching names at 390 and 1280 pixels. |
| 26 | Keep identifiers within authorized views. Compare synthetic correlation counts without retaining payloads. |
| 27 | TestAttachedCaptureWithdrawal, TestCaptureNames, TestPerformanceCommandTargets and TestMeshWorkspaceCapture. |
| 28 | V21. [Pixel pairing and export](../../journal/2026-12-24.md#live-withdrawal-and-android-export) and [fixture withdrawal](../../journal/2026-12-24.md#stage-05-and-v21--diagnostic-targets-and-personal-sample-scope) cover different paths. Check mixed-version interaction separately. |

## CL-14.recording · Bounded diagnostic recording

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-14.recording r1. Identify the installation, operation and recorder revision. |
| 2 | Record a diagnostic session changes to Stop recording. Verify both accessible names. |
| 3 | Cluster → Cluster Devices → this device → Performance → recording control. |
| 4 | Start or stop on the local page. Reopen that page to inspect the current recorder. |
| 5 | Save successive batches until stopped or bounded by the time or size limit. |
| 6 | One recorder per runtime. An attached display can disconnect while its owner continues recording. |
| 7 | Check the current revision and expected running state under the recorder lock. |
| 8 | recordWindow takes an initial snapshot and uses a five-second ticker and the last included sequence. |
| 9 | capture-start advances the revision. capture-stop signals cancellation and waits for finalization. |
| 10 | Reload after a command. Refresh after an automatic stop to inspect the final message. |
| 11 | Check the 15-minute limit, 4 MiB total and segment rollover before a batch crosses 1 MiB. |
| 12 | Show one of the two controls. Refuse a second start and a stop from a previous revision. |
| 13 | Open completed session segments independently under CL-14.records. |
| 14 | A stale command requires refresh. Distinguish directory creation, recording and finalization failures. |
| 15 | Verify the recording message and completed state after Stop. No time estimate is required. |
| 16 | No events can still produce a header. Unpublished segments are absent from the file list. |
| 17 | Reattach to the same runtime and verify the current revision before stopping. |
| 18 | After a lease ends, reject its commands. Check shutdown cleanup at the runtime. |
| 19 | No draft. Preserve completed segments independently of the current in-memory batch. |
| 20 | Refresh the directory before concluding which segments survived interruption. |
| 21 | Use Enter on Start and then Stop. Verify each action fires once. |
| 22 | Back leaves the page. Confirm separately whether the recorder is still running after return. |
| 23 | Tap Start twice rapidly. Verify one session and an explicit Stop path. |
| 24 | Check both performance-command addresses across replacement and an expired attached command. |
| 25 | Wrap the time and size guidance without hiding Stop on narrow layouts. |
| 26 | Check the visible completion or failure text. Keep diagnostic records in private storage. |
| 27 | TestRecordingLimits, TestAttachedCaptureWithdrawal and TestMeshWorkspaceCapture. |
| 28 | V21. [Packaged session handoff](../../journal/2026-12-24.md#0266-delivery-and-capture-across-display-replacement) passed. [Recording limits](../../journal/2026-12-25.md#recording-limits-and-reopening) passed under a simulated clock with real files. Verify physical input separately. |

## CL-14.records · Review saved records

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-14.records r1. Use the installation, basename and byte offset. Keep the same file across pages. |
| 2 | Use the selected filename for the title. Next records advances within that file. |
| 3 | Cluster → Cluster Devices → this device → Performance → file → Next records. |
| 4 | Open from the filename list or the current command directory. Back unwinds one page. |
| 5 | Read each complete record once across page boundaries. |
| 6 | Only completed regular .ndjson entries appear. Check absence of partial and non-regular entries. |
| 7 | Use the installation's authorized local session and private directory. |
| 8 | ReadPage checks the opened file identity against the directory entry and validates the offset. |
| 9 | The performance route carries the basename in Target and the continuation offset in Pool. Reads have no file mutation. |
| 10 | Reopen from the directory on removal. Never silently select a different filename. |
| 11 | Directory entries follow filename order. At most 24 lines and 512 KiB per page. |
| 12 | Next records appears only for a nonzero continuation. Export depends on platform support. |
| 13 | Next records opens another detail page. Export opens the platform picker. |
| 14 | Reject paths outside the directory, negative or out-of-range offsets, mid-record offsets and oversized first records. |
| 15 | Wait for the page load before using the next command. |
| 16 | An empty file has no continuation. An incomplete trailing record must not be rendered as complete. |
| 17 | Previously saved files remain local during worker loss. Handle a vanished source on refresh. |
| 18 | Do not reuse an expired display command. Check denied file access without disclosing contents. |
| 19 | Read-only. Keep the original file unchanged across paging and export. |
| 20 | Verify offsets immediately before and after the second header of a paired capture. |
| 21 | Use Tab and Enter to page. Escape returns to the preceding cursor. |
| 22 | Check focus restoration after Next records and Back. |
| 23 | Scroll a long record, then tap Next records without activating Export. |
| 24 | Resolve cluster-page by the route including its offset. A prior continuation must not open a different file. |
| 25 | Check long basenames, wrapped rows, safe insets and the final line at both widths. |
| 26 | Use synthetic records for captures of the screen. Check screen reader order from title to final line. |
| 27 | TestCapturePageBoundaries, TestCaptureByteLimit, TestCaptureRecordLayout and TestMeshWorkspaceCapture. |
| 28 | V21. Telemetry owner verifies cursors. The [0.2.66 display](../../journal/2026-12-24.md#0266-delivery-and-capture-across-display-replacement) clipped record suffixes. UI owner checks wrapped data and restored focus. |

## CL-14.export · Export a saved capture

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-14.export r1. Bind the operation to the selected capture basename. |
| 2 | Export capture. Verify the native picker displays the suggested filename. |
| 3 | Cluster → Cluster Devices → this device → Performance → file → Export capture. |
| 4 | Enter from a record page. Return to the same file on completion or cancellation. |
| 5 | Copy the full source file to a user-selected document. |
| 6 | Only show the command when the document adapter implements ExportCapture. Android provides it. |
| 7 | Require the local capture and an output URI selected in the native picker. |
| 8 | The mobile adapter passes the selected private source to ProjectDocuments.exportCapture. |
| 9 | capture-export launches ACTION_CREATE_DOCUMENT for application/x-ndjson. Android copies the source in 8 KiB chunks. |
| 10 | On success reload the record page. Inspect the destination separately from source validation. |
| 11 | No table columns. The picker owns provider, folder and filename controls. |
| 12 | Disable competing commands while pending. Never infer a destination from a previous export. |
| 13 | The Android system picker owns the modal interaction and any provider prompts. |
| 14 | Reject a missing source. A cancelled picker, write failure or unavailable adapter cannot report success. |
| 15 | Check that the request stays pending until the picker and stream copy finish. |
| 16 | Check a zero-length file and an interrupted destination independently. Do not infer destination cleanup after a provider error. |
| 17 | The worker may be offline. A remote document provider can still require network access. |
| 18 | Check storage denial and unavailable providers. Preserve the private capture. |
| 19 | Any name edit belongs to the native picker. Do not rename the source. |
| 20 | Check the current cursor on return. Export copies the complete file even from a later page. |
| 21 | Activate Export with Enter. Return through native cancellation to the same capture. |
| 22 | Check D-pad focus before native handoff. Back in the picker cancels the export. |
| 23 | Tap once and verify that a queued tap cannot start a second picker. |
| 24 | Resolve performance-command by file. Dictation in a native text field must not activate another export. |
| 25 | Verify the suggested name, provider controls and return focus with Android safe insets. |
| 26 | Avoid exporting real captures to external providers during qualification. Compare byte counts and schema using local test documents. |
| 27 | TestPerformanceCommandTargets and TestMeshWorkspaceCapture. |
| 28 | V21. [Android local export](../../journal/2026-12-24.md#live-withdrawal-and-android-export) passed earlier. Mobile owner checks denial, interruption and accessible return on the candidate. |

## CL-05.add · Opening discovery

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.add r1 |
| 2 | ➕ Add New Device |
| 3 | Cluster list → detail |
| 4 | Select the row or use the normal section command. Back returns to Cluster. |
| 5 | Reach discovery without giving a device access. |
| 6 | Cluster tab and discovery controls available on this build. |
| 7 | A local display can browse without enabling its own server. |
| 8 | The shell selects add-new-device. The discovery adapter owns announcements. |
| 9 | Opening the row does not claim a host or enable a listener. |
| 10 | Stop browsing when the detail closes. Check a new session on return. |
| 11 | Show the manual field when supported, network controls and nearby hosts. |
| 12 | Select a network or use the manual field. Never select a candidate automatically. |
| 13 | A host opens its details. Use Back to discovery to return. |
| 14 | An unavailable interface requires a new selection. |
| 15 | Check Select a network to browse or the mobile search indication. |
| 16 | A valid empty result must remain distinct from discovery unavailable. |
| 17 | Reopen after an interface change and discard old candidate addresses. |
| 18 | Keep identity checks at the operation that needs the identity. |
| 19 | The endpoint is transient. A new browser session may clear it. |
| 20 | Scroll to the last host. Verify the selected row remains reachable during changes. |
| 21 | Move focus from the selector to the first available control. |
| 22 | Confirm opens details. Back leaves without making a trust decision. |
| 23 | A drag through the list must not open a host. |
| 24 | Check exact and ambiguous section searches. The endpoint editor owns dictation. |
| 25 | Verify split and full-width layouts including the keyboard. |
| 26 | Keep the plus glyph clear of the label. Do not publish the nearby list. |
| 27 | TestDiscoveredHostNavigationExpires and TestMobileDiscovery cover child navigation. |
| 28 | Cluster UI owner. Verify hardware return paths, assistive labels and first focus. |

## CL-05.discovery · Nearby worker candidates

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.discovery r1 |
| 2 | Local network discovery and ➕ hostname |
| 3 | Add New Device → network → candidate |
| 4 | Choose Browse on an interface or use Android Wi-Fi. Return from host detail to search. |
| 5 | Find a candidate without treating its name as evidence of identity. |
| 6 | Linux uses the discovery process. Mobile updates can carry native revisions. |
| 7 | Receiving an announcement grants neither login nor relay rights. |
| 8 | The LAN view combines interface, label and announcement revision. |
| 9 | Opening a host selects it locally. Only a separate action starts a claim. |
| 10 | Invalidate a selected candidate on departure, replacement or network change. A finishing claim may still return its receipt. |
| 11 | Keep up to 128 valid names in report order. Deduplicate case variants and filter known peers. |
| 12 | Show eligible interface choices and a separate row per visible host. |
| 13 | A candidate offers claim or receipt of an identity when those operations are available. |
| 14 | Reject invalid labels and require a new selection after expiry. |
| 15 | Show Searching on the chosen interface. |
| 16 | Distinguish no nearby hosts from no new hosts. |
| 17 | Check goodbye and reappearance with the same name. The previous action must fail. |
| 18 | A browsing error cannot become proof of a worker outage or denial. |
| 19 | Keep manual entry separate from a temporary host selection. |
| 20 | Update changed rows only. Check the scroll position at capacity. |
| 21 | Traverse network controls and each visible host without typing into the address field. |
| 22 | Confirm selects the host. Back returns to the list and then exits search. |
| 23 | A flick across candidates must leave host review closed. |
| 24 | The discovered-host target includes the current candidate revision. |
| 25 | Check long labels at phone width and the adjacent list on desktop. |
| 26 | Read the host label without relying on the plus icon. Redact hostnames. |
| 27 | TestMobileDiscovery, TestDiscoverySessionReplacement and TestDiscoveredHostNavigationExpires. |
| 28 | Discovery owner. Physical roaming, maximum scale and overlapping networks remain open. |

## CL-05.manual · Manual worker endpoint

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.manual r1 |
| 2 | Worker host and port · Check worker identity |
| 3 | Cluster → Add New Device → manual entry |
| 4 | Type a host and port and activate the check. Back leaves the probe. |
| 5 | Resolve the intended address and verify its worker identity before login. |
| 6 | Requires ClaimHost. Render checks used a synthetic worker at two Linux widths. |
| 7 | The runtime requires an unlocked personal identity and device credentials. |
| 8 | The editor owns the unsubmitted value. Manual resolution uses endpointAddresses. |
| 9 | One check starts one asynchronous claim. No concurrent check during review. |
| 10 | Editing the trimmed value changes the catalog target. Ignore stale actions. |
| 11 | One endpoint field followed by the check button. No sorting. |
| 12 | Empty input cannot start a check. Only a nonblank value offers the catalog action. |
| 13 | First contact uses inline trust on the direct display and a daemon-owned native question on attached Linux. An unexpected signer requires replacement review. |
| 14 | Malformed input must leave a way back to edit. Compare a valid current fingerprint. |
| 15 | Checking worker identity… precedes the response. |
| 16 | An empty field permits browsing. No result implies no new authority. |
| 17 | Retry explicitly after correcting the target. A lost reply cannot authorize a second identity. |
| 18 | Unavailable claim support hides this form. Surface authentication failure. |
| 19 | Keep the typed value during inline review. Test cancellation with the keyboard open. |
| 20 | Search updates cannot replace a manual selection. |
| 21 | Verify field to button and reverse traversal. Arrow keys stay in the editor. |
| 22 | Confirm the button deliberately. Back cancels the active check. |
| 23 | Verify scroll and keyboard dismissal do not start a probe. |
| 24 | The claim-dialog target derives from the trimmed endpoint. Dictation edits the field. |
| 25 | Check 390 and 1280 pixel widths with a long address and visible action. |
| 26 | Use the field label. Do not log addresses or catalog target values. |
| 27 | TestClaimAddressLifetime and TestMobileDiscovery. |
| 28 | Cluster UI and identity owners. Rendered action lifetime covered. Physical text entry and controller checks remain. |

## CL-05.trust · First worker fingerprint

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.trust r1 |
| 2 | Claim this host for your cluster · Verify worker fingerprint |
| 3 | Add New Device → host or manual check → trust |
| 4 | Start a claim, then return using Back to discovery. |
| 5 | Check a previously unknown worker against its independently verified key. |
| 6 | Requires the claim handler and a current candidate or manual endpoint. |
| 7 | The worker controls owner reservation, registration and admission. |
| 8 | ProbeWorker reads the presented fingerprint. WorkerPin resolves the saved association. |
| 9 | Explicit acceptance permits pinned login. SaveWorkerAccess stores the resulting registration. |
| 10 | Recheck the active question. On success request synchronization. |
| 11 | Display the target, fingerprint and explicit choices. Preserve all key characters. |
| 12 | Keep disconnected and I verified the fingerprint. No implicit acceptance. |
| 13 | Inline review belongs to this probe. Attached Linux uses the daemon’s native dialog. Changed identities follow replacement review. |
| 14 | Absent, cancelled or unrecognized answers do not approve. |
| 15 | Checking worker identity… changes to Finishing claim… after a decision. |
| 16 | A missing fingerprint must not present a successful registration. |
| 17 | Reprobe after a connection failure and check the key again. |
| 18 | Distinguish pending admission, approved user and administrator access. |
| 19 | No editable secret. Leaving the host cancels the review. |
| 20 | Preserve reading position on long messages. There is no result paging. |
| 21 | Focus and activate the intended choice. Back must not select either answer. |
| 22 | Verify directional focus and cancellation before confirming. |
| 23 | A drag over the fingerprint must never answer the question. |
| 24 | A claim-decision address includes the probe sequence, question digest and choice. |
| 25 | Test full key wrapping at narrow and wide widths. |
| 26 | Use explicit text for the consequence and exclude fingerprints from diagnostics. |
| 27 | TestInlineClaimReview, TestClaimAddressLifetime and TestWorkerFingerprintRequiresExplicitConsent. |
| 28 | Identity owner. Verify actual device entry, screen reader and D-pad separately. |

## CL-05.replacement · Worker identity change

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.replacement r1 |
| 2 | Verify worker fingerprint · saved and presented keys |
| 3 | Claim or Check my access → changed worker key |
| 4 | Review the mismatch from the selected worker. Return without replacing the key on refusal. |
| 5 | Replace only the reviewed registration after independent verification. |
| 6 | The inline claim, native Linux prompt and access check use the same runtime review. |
| 7 | Require administrator status. A non-owner administrator needs confirmation from the same independently pinned worker before and after the choice. |
| 8 | The personal directory, access generation, old device replica and current worker govern acceptance. |
| 9 | ReplaceWorkerPin changes the local key and address and clears old measurements. Historical receipts retain their signer. |
| 10 | Compare the original access generation before login and commit. Recheck registration and device authority in the update. |
| 11 | Display both fingerprints and the endpoint with instructions for checking the worker console. |
| 12 | Keep disconnected is available even when approval is unavailable. |
| 13 | Review the key using the worker console or trusted SSH. The Cluster join alert does not approve this change. |
| 14 | Require an approved administrator login for the same user, device and cluster. |
| 15 | Wait for a separate verified connection when required. |
| 16 | No independent confirmation means no replacement for a non-owner administrator. |
| 17 | An edited address, alternate or withdrawn permission requires a fresh review. Readmission cannot restore a previous answer. |
| 18 | A missing device replica, conflicting target or inactive worker must prevent the update. |
| 19 | The comparison is read-only until acceptance. No stored answer. |
| 20 | Retain the question while reading both keys. Ignore a prior review after reopening. |
| 21 | Check explicit activation of either choice and Escape without acceptance. |
| 22 | Back leaves the saved signer intact. Verify physical directional focus. |
| 23 | Scroll through both keys before a separate activation. |
| 24 | Do not reuse a claim-decision address after the probe changes. |
| 25 | Verify both keys and the final choice remain reachable at narrow and wide widths. |
| 26 | Label saved and presented values independently. Keep their values private. |
| 27 | TestWorkerReplacementReview, TestIndependentWorkerConfirmation, TestApprovedWorkerReplacementPersists, TestAttachedClaimOutcome and TestClaimAddressLifetime. |
| 28 | Worker trust and persistence owners. Independent administrator tests use disposable workers. Physical input and platform checks remain open. |

## CL-05.pairing · Personal device pairing entry

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.pairing r1 |
| 2 | Pair another personal device or Receive my identity from this device |
| 3 | Cluster → Add New Device → selected interface or nearby host |
| 4 | Setup can open discovery. Return to the sender’s Cluster list to review requests. |
| 5 | Connect two installations to one personal identity while keeping independent node keys. |
| 6 | Linux offers sending. The receiver needs a supported discovery and pairing adapter. |
| 7 | Each device controls its own node key and hostname. PairDialog serializes identity operations. |
| 8 | The sender advertises on its approved network. The receiving runtime inspects the peer. |
| 9 | Choose a role first. Only an approved request can transfer encrypted identity material. |
| 10 | Discovery has its own lifetime. Each request expires five minutes after creation. |
| 11 | Show the sender key on the offering device and identify the selected sender on the receiving device. |
| 12 | Separate the send and receive actions. Do not enter a worker claim to pair identities. |
| 13 | Receiver key comparison precedes a request. Sender decisions appear in the Cluster list. |
| 14 | Cancel on either device if the displayed keys do not match. |
| 15 | Allow time for the advertisement and for the request to reach the sender. |
| 16 | An empty search requires checking the network and advertisement. |
| 17 | After expiry start a new request and verify it again. |
| 18 | Keep missing grants, locked identities and blocked devices distinct. |
| 19 | No code exchange. The receiving device handles its recovery password. |
| 20 | Do not replace a selected candidate with an unrelated discovery update. |
| 21 | Check movement between network choices, candidate and the relevant role. |
| 22 | Back from candidate detail returns to search. Verify cancellation of native prompts separately. |
| 23 | Opening a candidate must not submit a request. |
| 24 | Offer and receive use separate catalog kinds. Neither can approve an inbox entry. |
| 25 | Check safe insets and key wrapping on both devices. |
| 26 | Keep host details, personal data and device keys out of logs. |
| 27 | TestPersonalClusterDialogsFollowAvailability and TestDeviceRequestExchange. |
| 28 | Cluster and identity owners. Physical simultaneous discovery and controller checks remain open. |

## CL-05.send · Offering an identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.send r1 |
| 2 | Pair another personal device |
| 3 | Add New Device → Browse interface → offer |
| 4 | Start the offer on Linux, then return to Cluster for the incoming alert. |
| 5 | Advertise the sender for up to five minutes on the chosen network. |
| 6 | Requires an eligible Linux display, fingerprint adapter and active interface. |
| 7 | The desktop service checks the unlocked identity, one enabled rule for the interface and existing transit permission. |
| 8 | The discovery process reads approved network rules. The sender retains control of the personal identity. |
| 9 | PairDialog with an empty host advertises. Only Approve on a matching request permits delivery. |
| 10 | The offer timeout and the individual request deadline are separate. |
| 11 | Show the sender key and five-minute guidance near the offer. |
| 12 | Choose a specific interface. Starting the offer grants no further network access. |
| 13 | The pending request appears inline on Cluster. No code or approval popup. |
| 14 | Resolve multiple network matches or missing transit permission in Settings before retrying. |
| 15 | The receiver must discover the sender while it advertises. |
| 16 | No pending alert can mean the receiver has yet to submit a request. |
| 17 | If advertising fails, verify the chosen interface and retry deliberately. |
| 18 | Reject a locked sender or missing permission even when the command was previously available. |
| 19 | No editable content or persisted offer. |
| 20 | Keep the comparison key readable while nearby devices change. |
| 21 | Reach the offer after choosing an interface and activate it once. |
| 22 | Verify directional traversal and Back to the alert list. |
| 23 | Scroll the full key without starting a second offer. |
| 24 | The personal-pair-offer action targets the current interface. |
| 25 | Test a long key at phone width and adjacent discovery results on desktop. |
| 26 | Use text for the deadline. Keep keys and real network names private. |
| 27 | TestPersonalClusterDialogsFollowAvailability, TestDeviceRequestInbox and TestClusterDeviceAlerts cover separate controls. |
| 28 | Desktop service and Cluster UI owners. Check actual advertisement and sender input independently. |

## CL-05.receive · Receiving an identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-05.receive r1 |
| 2 | Receive my identity from this device |
| 3 | Add New Device → candidate → Verify identity sender |
| 4 | Select a nearby host and compare the sender key. Cancel returns without sending the request. |
| 5 | Import the approved encrypted personal identity and worker directory while retaining the receiver’s device key. |
| 6 | Requires a current candidate and PairPersonal support. |
| 7 | The sender must approve this receiver. The recovery password is entered only on the receiving installation. |
| 8 | Inspect the sender on the resolved transit endpoint and verify its key again on the request connection. |
| 9 | Request my identity submits the receiver-bound request. AcceptPair and RememberPairedDevice handle the approved result. |
| 10 | Remember the GUI peer and request synchronization after successful local enrollment. |
| 11 | Show sender and receiver keys with distinct instructions. |
| 12 | Cancel or Request my identity. Approval remains on the other device. |
| 13 | Unlock paired identity is a receiver-side password prompt after approval. |
| 14 | Decline unexpected keys. Verify login and directory state before retrying an interrupted import. |
| 15 | The pending exchange waits for a decision or expiry. |
| 16 | A missing response or directory cannot establish current worker access. |
| 17 | Retry expired or lost requests through a fresh exchange. Check saved workers separately. |
| 18 | A blocked key cannot obtain a transfer by retrying the same request. |
| 19 | No personal password in the discovery form. Never persist the entered password as a draft. |
| 20 | Verify the selected peer remains the one inspected when the request starts. |
| 21 | Check native cancellation and password field focus. |
| 22 | Verify Back on discovery and native Cancel without sending. |
| 23 | Separate selection, request and confirmation taps. Test with the keyboard open. |
| 24 | The personal-pair-receive target uses the candidate revision. Password entry remains private. |
| 25 | Check both keys above the prompt controls and safe insets on Android. |
| 26 | Label each key by role. Never capture the password or transferred archive. |
| 27 | TestDeviceRequestExchange and TestDiscoverySessionReplacement cover transport and candidate lifetime. |
| 28 | Identity owner. Test physical interruption during import and native assistive input separately. |

## CL-06.hardware · Hardware identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-06.hardware r1 |
| 2 | Selected device name and System resources. Device selector carries capability icons. |
| 3 | Cluster / Devices / selected device, above resource rows. |
| 4 | Select the local or worker record. Back returns to the directory. |
| 5 | Associate measured capacity with the correct installation. |
| 6 | Local report or authenticated worker on a capable client. |
| 7 | Match the installation ID or worker fingerprint under the active identity. |
| 8 | ServiceProjection local and remote inventory, Observed time. |
| 9 | Read only. The adjacent participation toggle is separate. |
| 10 | Reconcile membership on a new projection and drop withdrawn reports. |
| 11 | Host, endpoint, fingerprint, cluster and synchronization for a worker. CPU count and OS/architecture follow the observation. |
| 12 | Selector chooses one installation. No hardware edit. |
| 13 | Resource table and capability cards follow in place. |
| 14 | A changed name must preserve the fingerprint. Avoid merging names. |
| 15 | Expect the selected host before capacity arrives. |
| 16 | No authenticated resource report available. Preserve unknown fields. |
| 17 | Retain an authorized observation with its stale marker. |
| 18 | Discard the old report on lock or removal. Suppress paused, incompatible and denied reports. |
| 19 | No draft. Refresh does not rename the worker. |
| 20 | Scroll the same detail pane through sibling cards. |
| 21 | Select through the directory. Tab reaches actual controls. |
| 22 | D-pad selects the host and Back returns to the list. |
| 23 | Tap the selector and scroll vertically inside detail. |
| 24 | Device destination opens the record. No separate CPU command. |
| 25 | Back above identity on narrow screens. Keep directory alongside details on wide screens. |
| 26 | Ensure readable last contact and keep identifiers out of logs. |
| 27 | TestInventoryDeviceView, TestCaptureInventoryDevice, TestWorkerPresence |
| 28 | GUI inventory fixture. Verify accessible names and changed endpoints on physical clients. |

## CL-06.providers · Provider status and port setup

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-06.providers r1 |
| 2 | Text Generation, Decision Generation, Image Generation, Text-to-Speech, Speech-to-Text and Video Generation. Port page titled Configure Ollama. |
| 3 | Cluster / device / Text Generation / port editor. |
| 4 | Configure Ollama port or Change Ollama port via card or directory. Back retains the host. |
| 5 | Probe the selected installation and publish its model inventory after a successful check. |
| 6 | Local observed inventory or an eligible remote worker. Four discovery placeholders remain. |
| 7 | Remote administrator with current access. Hide setup during retry and while healthy. |
| 8 | Runtime inventoryPage reads the current worker again. Local inventory uses its own service. |
| 9 | configure-ollama opens settings. Test and save port runs the loopback probe for this installation. |
| 10 | Notify service manager after the probe and replace the observation. |
| 11 | Provider version, configuration, last problem and models appear in separate capability cards. |
| 12 | Loopback port defaults to the saved port or 11434. |
| 13 | Child input and submit button. No OS prompt. |
| 14 | Allow integers 1 through 65535. Reject a stale account or lost administrator rights on submit. |
| 15 | Await inventory before reporting health. |
| 16 | Distinguish no reported models from unimplemented discovery. |
| 17 | Keep last contact during automatic retry. Do not start another probe through a stale control. |
| 18 | Close remote editor and drop pending response on pause, denial, removal or demotion. |
| 19 | Back abandons unsent port input. Check persisted state on reopen. |
| 20 | Use the latest observation for a new visit. Avoid replacing input during edits. |
| 21 | Focus Loopback port first. Verify Tab and Shift+Tab through submit and Back. |
| 22 | D-pad and A activate permitted controls. B cancels. |
| 23 | Tap the control in Text Generation. Do not activate it from a scroll. |
| 24 | Re-resolve configure-ollama for this device. Dictate only while editing. |
| 25 | Check full-width and split layouts with the keyboard visible. |
| 26 | Expose status as text. Keep internal service responses out of diagnostics. |
| 27 | TestProviderControlWithdrawal, TestInventoryDeviceView, TestInterruptedWorkerPresentation |
| 28 | GUI and runtime owners. Physical save and reopen with a disposable provider remain open. |

## CL-06.models · Model rows

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-06.models r1 |
| 2 | Text Generation and Decision Generation, table headed Model. |
| 3 | Cluster / device / capability card. |
| 4 | Select device then scroll to the capability. Back returns to Devices. |
| 5 | Distinguish an installed model from a loaded instance and its active context. |
| 6 | Ollama inventory with text or decision reports. |
| 7 | Visible device report. Viewing does not require port management. |
| 8 | Inventory models in report order, eligibility and observation time. |
| 9 | Read only. Model distribution uses its own controls. |
| 10 | Rebuild cells after model or availability updates. |
| 11 | Model, Status, Size GiB, Default context, Native context, Loaded context. |
| 12 | Columns arrows scroll horizontally. No model selected by default. |
| 13 | No dialog or editor within a row. |
| 14 | Show Loaded context only for loaded instances. Unknown counts use a dash. |
| 15 | Wait for a report before listing text models. |
| 16 | Show no decision models or no text models when reported empty. |
| 17 | Retained rows during retry do not assert current routing readiness. |
| 18 | Withdraw the device report on loss of access. A demoted reader retains permitted data. |
| 19 | No changes to selection defaults or deployment. |
| 20 | Vertical pane owns cards. Keep columns aligned on horizontal scroll. |
| 21 | Reach column buttons without focusing each literal value. |
| 22 | Move between buttons and activate with A. Back exits device detail. |
| 23 | Pan the table independently of the tab strip. |
| 24 | Navigate to device. No install or inference operation from a row. |
| 25 | Wrap long names and test first and last contexts at both widths. |
| 26 | Expose Installed and Loaded as text. Avoid logging private model names. |
| 27 | TestCaptureInventoryDevice, TestInventoryDeviceView, TestInterruptedWorkerPresentation |
| 28 | GUI inventory owner. Check final column and rotation on a physical phone. |

## CL-06.resources · Resource measurements

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-06.resources r1 |
| 2 | System resources, table headed Resource. |
| 3 | Cluster / device / System resources. |
| 4 | Select device and scroll past device status. Back restores the selector. |
| 5 | Read measured usage and remaining capacity in consistent units. |
| 6 | Requires a timestamped resource observation. |
| 7 | Device report visible in the active session. |
| 8 | NodeResources with local timestamp and optional CPU utilization. |
| 9 | Display only. No reservation or scheduling change. |
| 10 | Replace measurements on the next authorized report. |
| 11 | Resource, Used GiB, Available GiB, Total GiB for RAM, Swap, GPU VRAM and disks. |
| 12 | Columns buttons change the viewport only. |
| 13 | No row child. Provider cards follow the table. |
| 14 | Check zero versus missing capacity. Suppress a total when unreported. |
| 15 | Show no authenticated report until the first sample. |
| 16 | RAM and Swap retain unknown cells. GPU and disk rows depend on reports. |
| 17 | Mark old observations stale and refresh on reconnection. |
| 18 | Remove measurements on lock or denied access. A paused host has no active report. |
| 19 | No editable values or persistence from this table. |
| 20 | Retain the device on refresh. No server paging. |
| 21 | Tab to Columns arrows. Check keyboard activation. |
| 22 | D-pad and A scroll columns. B returns from details. |
| 23 | Horizontal pan over the grid must not change tabs. |
| 24 | Parent device command only. Column values are read only. |
| 25 | Compare narrow and wide table headers with body cells. |
| 26 | Use unit headings and a textual stale label. Protect local volume names. |
| 27 | TestCaptureInventoryDevice, TestInventoryDeviceView, TestClusterHardwareTotals |
| 28 | GUI owner. Physical checks still need a full multi-disk report and final column. |

## CL-06.usage · Per-device inference usage

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-06.usage r1 |
| 2 | Text Generation, device name and Tasks Completed. |
| 3 | Cluster / Text Generation / device card, separate from the device resource table. |
| 4 | Open the capability selector. Back returns to Cluster. |
| 5 | Compare lifetime prompts and measured rates on each reporting device. |
| 6 | Requires a reported text model and eligible inventory. |
| 7 | Authorized readers including non-admin members. Exclude paused, denied and incompatible workers. |
| 8 | Use the larger reported prompt count from device and inventory. Benchmark rates come from inference status. |
| 9 | Read only. Viewing does not run a benchmark. |
| 10 | Refresh after usage or benchmark changes. Remove ineligible cards. |
| 11 | CPU threads, RAM, VRAM, GPU, Tasks Completed. Model, Prefill TPS and Eval TPS sorted by model within each host. |
| 12 | Scroll the cards. No editable task count. |
| 13 | No task drill-down. See CL-02.usage for cluster totals. |
| 14 | A five-sample benchmark must not replace a lifetime count. |
| 15 | Await a text advertisement before displaying details. |
| 16 | Use a dash for missing rates or counts. Show zero when reported. |
| 17 | A retry may retain authorized values. Check last contact in the device list. |
| 18 | Withdraw reports after denial. Losing admin alone leaves permitted usage readable. |
| 19 | No draft or durable UI mutation. |
| 20 | Requery with Cluster. Preserve the selected capability. |
| 21 | Tab through available controls and scroll within detail. |
| 22 | D-pad reaches capability selector. B returns. |
| 23 | Tap capability then pan long tables without tab changes. |
| 24 | Text Generation destination only. Never dispatch work from usage. |
| 25 | Compare model and rate cells in full-width and split views. |
| 26 | Do not expose prompts, output or user-specific content. |
| 27 | TestTextBenchmarkLifetimeAndModelRows, TestProviderControlWithdrawal, TestDistinctDeviceReports |
| 28 | GUI owner. [Duplicate names](../../journal/2026-12-24.md#same-name-devices-and-usage) passed in fixtures. Verify live increments and distinct paths on hardware. |

## CL-07.registration · Worker registration policy

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-07.registration r1 |
| 2 | Registration and updates opens the worker name. Open registration or Close registration reflects its current policy. |
| 3 | Cluster / device / Worker settings / Registration and updates. |
| 4 | Select the named worker, then its settings. Back returns to that worker. |
| 5 | Set whether the worker accepts new registrations and confirm the resulting policy revision. |
| 6 | Machine page on an active worker with ordering enabled. |
| 7 | Current approved administrator. The console alone cannot commit policy. |
| 8 | Pinned Governance view. Bind cluster, epoch, revision and preceding hash. |
| 9 | Signed admission_open with a new command ID, one for open or zero for closed. |
| 10 | Request sync after commit. Reopen and require the opposite action. |
| 11 | Revision, worker and two separate machine actions. |
| 12 | Registration action is the first choice. Drain is independent. |
| 13 | Confirmation names the requested change and worker. |
| 14 | Decline leaves policy intact. Reject a stale view after another edit. |
| 15 | Fetch policy before displaying the choices. |
| 16 | Explain when Synchronization must enable ordering first. |
| 17 | A lost reply requires a fresh policy read before another change. |
| 18 | Dismiss after role or worker withdrawal. Do not expose controls to an ordinary reader. |
| 19 | No drafts. Persist the signed policy event only on success. |
| 20 | Reopen for the latest revision. No paging on this page. |
| 21 | Navigate to the registration choice after Back. Confirm with Enter. |
| 22 | D-pad selects, A opens confirmation and B cancels. |
| 23 | Tap once and require confirmation before commit. |
| 24 | Manage worker navigates to settings. Navigation alone must not change admission. |
| 25 | Compare target and confirmation on both widths with long names. |
| 26 | Keep names and policy contents out of diagnostic output. |
| 27 | TestRoutedMachineControls, TestClusterRoleWithdrawal |
| 28 | Policy owner. Isolated reversal and ordering passed. UI confirmation on target platforms remains open. |

## CL-07.alternate · Console-specific worker address

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-07.alternate r1 |
| 2 | Alternate endpoint, Host and port and Verify and save. |
| 3 | Cluster / device / Worker settings / Alternate endpoint. |
| 4 | Worker settings or the worker-endpoint destination. Back preserves the current address. |
| 5 | Remember an independently authenticated route for this user on this console. |
| 6 | Existing active worker. No multicast is required. |
| 7 | Current administrator for the selected cluster and worker. Saving a new address requires authenticated confirmation. |
| 8 | Read the worker directory and the saved alternate for the active user. Compare again during the write. |
| 9 | Verify the pinned endpoint then save locally. An empty input clears the local alternate. |
| 10 | Clear cached connections, request sync and notify inventory after successful save. |
| 11 | One host and port field plus one submit button. |
| 12 | Start with the saved value or empty input. |
| 13 | Inline form. A changed key cannot be approved through this editor. |
| 14 | Check port range, explicit IPv6 brackets, pin, cluster and admin. Reject a concurrent replacement. |
| 15 | Read the saved address before focusing input. |
| 16 | An empty value removes the alternate while preserving LAN registration. |
| 17 | Allow a local clear when offline with retained authority. A new address requires contact. |
| 18 | Denial invalidates a delayed clear. A paused worker has no endpoint editor in settings. |
| 19 | Unsaved changes end on Back. The alternate survives page changes. |
| 20 | Reload after conflicts. Never silently retry a superseded edit. |
| 21 | Verify input focus, Tab to Verify and save and Shift+Tab back. |
| 22 | D-pad moves outside editing. Confirm submits and B backs out. |
| 23 | Keep submit reachable with the keyboard open. |
| 24 | worker-endpoint resolves worker and cluster. Input accepts dictation only. |
| 25 | Test hostname, bracketed address and errors on narrow and wide screens. |
| 26 | Keep endpoint details on the private display and out of logs. |
| 27 | TestOverlayFallback, TestWorkerControlReview, TestAttachedWorkerControlReview |
| 28 | Runtime owner. Isolated delayed clear and fallback passed. Physical worker movement remains open. |

## CL-07.update · Worker drain request

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-07.update r1 |
| 2 | Drain and check for update under the worker name. |
| 3 | Cluster / device / Worker settings / Registration and updates. |
| 4 | Open the machine page from the selected worker. Back returns to settings. |
| 5 | Order a worker update request without claiming that the binary has changed. |
| 6 | Worker ordering required. Distinguish legacy drain markers and managed installation ownership. |
| 7 | Current administrator on the authenticated worker. |
| 8 | Governance view supplies the worker ID and policy head. |
| 9 | Signed update_worker targets one worker. Reuse the same receipt ID on replay. |
| 10 | Check the next policy revision and installation state separately. |
| 11 | Registration and drain have separate buttons and confirmations. |
| 12 | Select Drain and check for update. No implicit opt-in on opening the page. |
| 13 | Confirm the drain for the named installation. |
| 14 | Reject an older revision. A repeated accepted request must not append another event. |
| 15 | Wait for the remote policy and separate update readiness. |
| 16 | Missing update status cannot be read as completion. |
| 17 | After a lost reply reconcile the policy cursor and actual version. |
| 18 | Locked or withdrawn administrators cannot confirm a new request. |
| 19 | No UI draft. Managed policy history does not invoke the legacy updater. |
| 20 | Recheck status after service return. Do not issue a second command to poll. |
| 21 | Tab from registration to the drain action. Escape cancels. |
| 22 | D-pad selects and A reviews. B cancels. |
| 23 | Do not carry a tap through the review. |
| 24 | Navigation reaches worker settings. Approval is a separate input. |
| 25 | Keep action, target and result readable at phone and desktop widths. |
| 26 | Report policy acceptance separately from installed version. Never expose credentials. |
| 27 | TestRoutedMachineControls, TestManagedWorkerAttachment |
| 28 | Policy and lifecycle owners. Legacy and managed request tests use disposable databases. End-to-end managed installation from this command remains unproven. |

## CL-07.network · Worker network grants

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-07.network r1 |
| 2 | Select network interfaces for Apparat to use. |
| 3 | Cluster / device / Worker settings / interface selection. |
| 4 | Open from the worker settings page. Return after save or Back. |
| 5 | Choose incoming and transit grants for one verified worker. |
| 6 | Remote network-interfaces capability. Local first setup is a separate entry. |
| 7 | Require remote administrator rights. A reachable VPN never grants trust. |
| 8 | NetworkInterfaces snapshot contains available, selected and transit keys. |
| 9 | Save selection sends copies of selected and transit lists to the chosen worker. |
| 10 | Reload interfaces explicitly requests a new snapshot. Confirm listener state independently. |
| 11 | One choice per interface with checked state and existing inbound-only explanation. |
| 12 | Reselect to enable transit. Leaving every row clear selects client only. |
| 13 | Full-screen selector. No system VPN setup. |
| 14 | Reject stale profiles and report uncertain save. Removing a route can disconnect the caller. |
| 15 | Checking interfaces… and Saving selection… mark outstanding work. |
| 16 | Show unavailable settings when the query capability is absent. |
| 17 | On failure check connectivity and reload before deciding whether to save again. |
| 18 | Close the selection after authority or worker loss. Do not grant through a stale response. |
| 19 | Keep toggles in the page until Save selection. Back discards unsaved changes. |
| 20 | Only one request at a time. The interface call has a fifteen-second timeout. |
| 21 | Check focus through each network, Save selection and Reload interfaces. |
| 22 | D-pad moves, A toggles and B returns. |
| 23 | Tap a single row to toggle it. Long descriptions wrap. |
| 24 | Reach through worker management. Interface selection must stay explicit. |
| 25 | Check long network names, scroll and bottom buttons at both widths. |
| 26 | Explain authenticated transit and disconnection risk. Avoid capturing real addresses. |
| 27 | TestNetworkSelectionRecovery, TestDesktopRelayLockedPerson |
| 28 | Network owner. Local recovery and isolated relay checks are separate from remote grant changes on hardware. |

## CL-07.pause · Pause an enrolled worker

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-07.pause r1 |
| 2 | Pause device. The play icon shows enabled participation and adjacent text describes service. |
| 3 | Cluster / device / participation above System resources. |
| 4 | Select the worker or open its participation command. The explicit icon performs the change. |
| 5 | Suspend service while retaining enrollment, keys and history. |
| 6 | Enabled enrolled worker with an administrative directory view. |
| 7 | Match the user, console key, cluster, worker and current administrator role. |
| 8 | WorkerDirectory plus target participation generation and command ID. |
| 9 | device-participation opens the worker. Explicit action signs paused for the next generation. |
| 10 | Request synchronization and refresh. Pending sync is distinct from remote acknowledgement. |
| 11 | Single toggle with serving or reconnecting status and pending text. |
| 12 | Enabled worker offers Pause device. Paused worker offers Resume device. |
| 13 | No confirmation page. Do not execute on voice navigation. |
| 14 | Reject an old action after withdrawal, another edit or a new join. |
| 15 | Wait for a response while a local request is outstanding. |
| 16 | No control without a matching worker. |
| 17 | Pause the sole worker offline. Expect Pause pending until it acknowledges. Check inventory refusal after delivery and successful inventory after resume. |
| 18 | Demotion removes the action. Losing connectivity alone does not revoke access. |
| 19 | No text input. Persist one signed change locally. |
| 20 | Read back the latest target state before accepting another action. |
| 21 | Focus the participation control and activate explicitly with Enter. |
| 22 | D-pad reaches the icon. A toggles and B returns. |
| 23 | Tap the icon once. Scrolling must not toggle. |
| 24 | Address binds worker, cluster and operation. A command opens the device for review. |
| 25 | Confirm status and toggle remain adjacent at phone and desktop widths. |
| 26 | Show status in text as well as the icon. Verify accessible action naming. |
| 27 | TestParticipationNavigation, TestWorkerControlReview, TestAttachedWorkerControlReview, TestMeshIdlePause, TestPauseOnlyWorker, TestAttachedParticipationRefresh |
| 28 | Cluster owner. Packaged 0.2.71 delivered an offline pause after restart. Check attached refresh latency separately. No live worker was paused. |

## CL-07.rejoin · Resume and cancel resume

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-07.rejoin r1 |
| 2 | Resume device or Cancel resume · Pending. Paused icon remains during catch-up. |
| 3 | Cluster / device / participation above System resources. |
| 4 | Open the paused device. Back returns to the directory. |
| 5 | Resume only after replica catch-up or cancel the pending request. |
| 6 | Enrolled paused worker, including an unreachable returning member. |
| 7 | Require current administrator authority and the same signed worker registration. |
| 8 | Latest participation command and the active roster at review. |
| 9 | Explicit Resume signs joining with peers. Cancel resume signs a newer pause. |
| 10 | Reconcile signed changes and readiness before active participation. |
| 11 | Waiting for replica catch-up and synchronization text distinguish pending states. |
| 12 | Pending join offers Cancel resume. A repeated prior Pause command cannot cancel it. |
| 13 | No new pairing or enrollment dialog. |
| 14 | Reject a prior generation and require a new selection after another console edits the target. |
| 15 | Show waiting status until receipts catch up. |
| 16 | An absent target cannot supply readiness. |
| 17 | Retry a pending return when reachable. Do not infer readiness from TCP alone. |
| 18 | Retirement takes precedence over resume. Drop actions when authority changes. |
| 19 | Persist the signed choice and recover it on reopen. |
| 20 | Observe the next directory revision and per-worker acknowledgement. |
| 21 | Tab to the toggle. Enter submits only the current operation. |
| 22 | D-pad and A activate the current choice. B returns. |
| 23 | Check Cancel resume remains reachable with wrapped pending text. |
| 24 | Resume and Cancel resume have distinct targets. Neither runs on navigation. |
| 25 | Test pending text in narrow and wide device detail. |
| 26 | Use visible text to distinguish disabled participation from an offline but enabled worker. |
| 27 | TestParticipationNavigation, TestWorkerControlReview, TestAttachedWorkerControlReview, TestClusterConnectionStates, TestMeshPolicyRecovery |
| 28 | Cluster owner. Delayed pause cannot override joining in fixtures. Physical catch-up remains open. |

## CL-09.chat · Chat Pool

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.chat r1 |
| 2 | Chat Pool. |
| 3 | Cluster / Routing / Chat Pool. |
| 4 | Open the routing entry and return to its selector. |
| 5 | Trace global planning turns by job ID across executor loss. |
| 6 | Personal display with a synchronized worker directory. |
| 7 | Apply worker membership and separate service grants for Chat Pool. |
| 8 | Read the signed worker replica and reconcile tasks by durable ID. |
| 9 | Open the pool route through ClusterPage and poolOverview. |
| 10 | Refresh the view after reconnect. Never submit a job by opening a pool. |
| 11 | High priority. Compare global and project defaults by device. Show missing prefill or evaluation as a dash and reported speeds in tokens per second. |
| 12 | Devices first, then Tasks and Authorized users. |
| 13 | Opening a row has no policy effect. |
| 14 | Reject a missing or retired selection. |
| 15 | Preserve the selected pool while refreshing. |
| 16 | Check an empty device list and an empty task filter independently. |
| 17 | A saved last sync can outlive worker contact. Check current availability separately. |
| 18 | Exclude denied worker observations. Check readmission against a new replica. |
| 19 | Keep the selected filter and order within the page. |
| 20 | Back from a worker must restore the same pool. |
| 21 | Tab through the three views. Enter opens the focused row. |
| 22 | Move among the views with the D-pad. B returns one level. |
| 23 | Tap Devices then Tasks. Scroll without activating a row. |
| 24 | Resolve the named pool before the pool-tab action. Disambiguate identical labels. |
| 25 | Compare visible titles, priority and rows at both widths. |
| 26 | Verify the selected view has a text label beside the icon group. |
| 27 | TestNextFreeWorkerTakesGlobalChat, TestGlobalChatSkipsUnreachableReplica, TestPoolTabsAndDirectoryReturn, TestPoolOrderingNavigation |
| 28 | Queue owner and HUD maintainer. Physical role changes and platform comparisons remain open. |

## CL-09.project · Project Pool

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.project r1 |
| 2 | Project Pool. |
| 3 | Cluster / Routing / Project Pool. |
| 4 | Open the routing entry and return to its selector. |
| 5 | Trace the project turn to the selected project and preserve its owner on retry. |
| 6 | Personal display with a synchronized worker directory. |
| 7 | Apply worker membership and separate service grants for Project Pool. |
| 8 | Read the signed worker replica and reconcile tasks by durable ID. |
| 9 | Open the pool route through ClusterPage and poolOverview. |
| 10 | Refresh the view after reconnect. Never submit a job by opening a pool. |
| 11 | Medium priority. Check the project assignment separately from the model override. Confirm the project turn survives a relay change. |
| 12 | Devices first, then Tasks and Authorized users. |
| 13 | Opening a row has no policy effect. |
| 14 | Reject a missing or retired selection. |
| 15 | Preserve the selected pool while refreshing. |
| 16 | Check an empty device list and an empty task filter independently. |
| 17 | A saved last sync can outlive worker contact. Check current availability separately. |
| 18 | Exclude denied worker observations. Check readmission against a new replica. |
| 19 | Keep the selected filter and order within the page. |
| 20 | Back from a worker must restore the same pool. |
| 21 | Tab through the three views. Enter opens the focused row. |
| 22 | Move among the views with the D-pad. B returns one level. |
| 23 | Tap Devices then Tasks. Scroll without activating a row. |
| 24 | Resolve the named pool before the pool-tab action. Disambiguate identical labels. |
| 25 | Compare visible titles, priority and rows at both widths. |
| 26 | Verify the selected view has a text label beside the icon group. |
| 27 | TestMeshAgreement, TestAttachedPoolReviewLifetime, TestPoolTabsAndDirectoryReturn |
| 28 | Queue owner and HUD maintainer. Physical role changes and platform comparisons remain open. |

## CL-09.comrade · Comrade Pool

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.comrade r1 |
| 2 | Comrade Pool. |
| 3 | Cluster / Routing / Comrade Pool. |
| 4 | Open the routing entry and return to its selector. |
| 5 | Check that allowed work drains independently of higher priority queues. |
| 6 | Personal display with a synchronized worker directory. |
| 7 | Apply worker membership and separate service grants for Comrade Pool. |
| 8 | Read the signed worker replica and reconcile tasks by durable ID. |
| 9 | Open the pool route through ClusterPage and poolOverview. |
| 10 | Refresh the view after reconnect. Never submit a job by opening a pool. |
| 11 | Low priority. Submit with an approved reader, then withdraw the service grant. Compare queued work with new admission. |
| 12 | Devices first, then Tasks and Authorized users. |
| 13 | Opening a row has no policy effect. |
| 14 | Reject a missing or retired selection. |
| 15 | Preserve the selected pool while refreshing. |
| 16 | Check an empty device list and an empty task filter independently. |
| 17 | A saved last sync can outlive worker contact. Check current availability separately. |
| 18 | Exclude denied worker observations. Check readmission against a new replica. |
| 19 | Keep the selected filter and order within the page. |
| 20 | Back from a worker must restore the same pool. |
| 21 | Tab through the three views. Enter opens the focused row. |
| 22 | Move among the views with the D-pad. B returns one level. |
| 23 | Tap Devices then Tasks. Scroll without activating a row. |
| 24 | Resolve the named pool before the pool-tab action. Disambiguate identical labels. |
| 25 | Compare visible titles, priority and rows at both widths. |
| 26 | Verify the selected view has a text label beside the icon group. |
| 27 | TestMeshPoolGrants, TestMeshPoolBacklog, TestPoolTabsAndDirectoryReturn |
| 28 | Queue owner and HUD maintainer. Physical role changes and platform comparisons remain open. |

## CL-09.research · Research Pool

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.research r1 |
| 2 | Research Pool. |
| 3 | Cluster / Routing / Research Pool. |
| 4 | Open the routing entry and return to its selector. |
| 5 | Observe the last priority queue when competing executors become free. |
| 6 | Personal display with a synchronized worker directory. |
| 7 | Apply worker membership and separate service grants for Research Pool. |
| 8 | Read the signed worker replica and reconcile tasks by durable ID. |
| 9 | Open the pool route through ClusterPage and poolOverview. |
| 10 | Refresh the view after reconnect. Never submit a job by opening a pool. |
| 11 | Last priority. Compare pending and finished job IDs across replicas. Verify only an eligible executor takes the job. |
| 12 | Devices first, then Tasks and Authorized users. |
| 13 | Opening a row has no policy effect. |
| 14 | Reject a missing or retired selection. |
| 15 | Preserve the selected pool while refreshing. |
| 16 | Check an empty device list and an empty task filter independently. |
| 17 | A saved last sync can outlive worker contact. Check current availability separately. |
| 18 | Exclude denied worker observations. Check readmission against a new replica. |
| 19 | Keep the selected filter and order within the page. |
| 20 | Back from a worker must restore the same pool. |
| 21 | Tab through the three views. Enter opens the focused row. |
| 22 | Move among the views with the D-pad. B returns one level. |
| 23 | Tap Devices then Tasks. Scroll without activating a row. |
| 24 | Resolve the named pool before the pool-tab action. Disambiguate identical labels. |
| 25 | Compare visible titles, priority and rows at both widths. |
| 26 | Verify the selected view has a text label beside the icon group. |
| 27 | TestMeshPoolBacklog, TestInferenceAgreement, TestPoolTabsAndDirectoryReturn |
| 28 | Queue owner and HUD maintainer. Physical role changes and platform comparisons remain open. |

## CL-09.custom · Custom pools

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.custom r1 |
| 2 | Saved pool name. |
| 3 | Cluster / Routing / Saved pool name. |
| 4 | Open the routing entry and return to its selector. |
| 5 | Resolve a saved, non-retired pool by its exact name on the selected worker. |
| 6 | Personal display with a synchronized worker directory. |
| 7 | Apply worker membership and separate service grants for Saved pool name. |
| 8 | Read the signed worker replica and reconcile tasks by durable ID. |
| 9 | Open the pool route through ClusterPage and poolOverview. |
| 10 | Refresh the view after reconnect. Never submit a job by opening a pool. |
| 11 | No default priority. Check a newly ordered pool in the directory after synchronization. A custom name alone cannot establish inference eligibility. |
| 12 | Devices first, then Tasks and Authorized users. |
| 13 | Opening a row has no policy effect. |
| 14 | Reject a missing or retired selection. |
| 15 | Preserve the selected pool while refreshing. |
| 16 | Check an empty device list and an empty task filter independently. |
| 17 | A saved last sync can outlive worker contact. Check current availability separately. |
| 18 | Exclude denied worker observations. Check readmission against a new replica. |
| 19 | Keep the selected filter and order within the page. |
| 20 | Back from a worker must restore the same pool. |
| 21 | Tab through the three views. Enter opens the focused row. |
| 22 | Move among the views with the D-pad. B returns one level. |
| 23 | Tap Devices then Tasks. Scroll without activating a row. |
| 24 | Resolve the named pool before the pool-tab action. Disambiguate identical labels. |
| 25 | Compare visible titles, priority and rows at both widths. |
| 26 | Verify the selected view has a text label beside the icon group. |
| 27 | TestMeshPolicyRecovery, TestEffectivePoolUserList, TestPoolTabsAndDirectoryReturn |
| 28 | Queue owner and HUD maintainer. Physical role changes and platform comparisons remain open. |

## CL-09.devices · Devices

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.devices r1 |
| 2 | Devices. |
| 3 | Cluster / Routing / selected pool / Devices. |
| 4 | Open from the pool view. Back restores its selection. |
| 5 | Change admission on one executor for one pool without cancelling an owned attempt. |
| 6 | An authenticated personal display with a current pool. |
| 7 | Check the worker and pool owner. Writes require administrator authority. |
| 8 | Signed device roster, disabled pools and current policy head. |
| 9 | Use pool-enrollment to apply the reviewed direction. Use pool-worker to open the worker. |
| 10 | Read back the signed policy and refresh the selected pool once. |
| 11 | Show eligibility before the device button. A dash means unsupported. |
| 12 | Check enabled and disabled directions independently. |
| 13 | Recheck pin, member, device, pause and authority on both sides of login. |
| 14 | After another edit or a new login, reject the old handle and reopen the pool. |
| 15 | Keep a pending submission single-use. |
| 16 | Check an empty or ineligible roster. |
| 17 | After interruption reconcile the previous edit before repeating it. |
| 18 | Remove privileged actions on denial. Reopening after readmission must not revive old choices. |
| 19 | Retain the current pool while reviewing a change. |
| 20 | Check that a roster reorder preserves the target by ID. |
| 21 | Use Tab and Shift+Tab before Enter. Escape cancels an open review. |
| 22 | Check D-pad reachability, A and B. |
| 23 | Tap each choice and scroll without submitting. |
| 24 | Re-resolve the current pool and worker for voice activation. Protect focused input. |
| 25 | Check wrapping and focus at narrow and wide widths. |
| 26 | Verify accessible labels include the operation and owner. |
| 27 | TestInferencePoolEnrollment, TestPoolCommandDirection, TestPoolReviewLifetime, TestAttachedPoolReviewLifetime |
| 28 | Policy owner and HUD maintainer. Isolated tests cover the named paths. Live permission changes remain open. |

## CL-09.users · Authorized users

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.users r1 |
| 2 | Authorized users. |
| 3 | Cluster / Routing / selected pool / Authorized users. |
| 4 | Open from the pool view. Back restores its selection. |
| 5 | Distinguish direct, group, public and administrator access from executor eligibility. |
| 6 | An authenticated personal display with a current pool. |
| 7 | Check the worker and pool owner. Writes require administrator authority. |
| 8 | Governance users, admission, group memberships and hash service grants. |
| 9 | Open pool-add-user, choose the authority when necessary and review the named principal. |
| 10 | Read back the signed policy and refresh the selected pool once. |
| 11 | Show the current reader and available worker-specific settings. |
| 12 | Only offer approved users who still lack effective access. |
| 13 | Confirm a single grant with the user, pool and worker visible. |
| 14 | Reject withdrawn membership and obsolete policy revisions. |
| 15 | Keep a pending submission single-use. |
| 16 | Check an empty or ineligible roster. |
| 17 | After interruption reconcile the previous edit before repeating it. |
| 18 | Remove privileged actions on denial. Reopening after readmission must not revive old choices. |
| 19 | Retain the current pool while reviewing a change. |
| 20 | Check that a roster reorder preserves the target by ID. |
| 21 | Use Tab and Shift+Tab before Enter. Escape cancels an open review. |
| 22 | Check D-pad reachability, A and B. |
| 23 | Tap each choice and scroll without submitting. |
| 24 | Re-resolve the current pool and worker for voice activation. Protect focused input. |
| 25 | Check wrapping and focus at narrow and wide widths. |
| 26 | Verify accessible labels include the operation and owner. |
| 27 | TestEffectivePoolUserList, TestMeshPoolGrants, TestPoolTabsAndDirectoryReturn |
| 28 | Policy owner and HUD maintainer. Isolated tests cover the named paths. Live permission changes remain open. |

## CL-09.policy · Pool settings

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-09.policy r1 |
| 2 | Pool settings. |
| 3 | Cluster / Routing / selected pool / Pool settings. |
| 4 | Open from the pool view. Back restores its selection. |
| 5 | Review service access, per-user quota and device assignment under one ordering authority. |
| 6 | An authenticated personal display with a current pool. |
| 7 | Check the worker and pool owner. Writes require administrator authority. |
| 8 | Governance epoch and policy head from the selected worker. |
| 9 | Open pool-policy through Authorized users. Use the existing policy editor for each change. |
| 10 | Read back the signed policy and refresh the selected pool once. |
| 11 | Check worker, revision, active task limit, enabled service and Access. If ordering belongs elsewhere, show only the prerequisite and Synchronization link. |
| 12 | Keep public, group and personal grants separate for each service. |
| 13 | Review removals before confirming. Cancel must preserve the policy head. |
| 14 | Reject stale revisions. Exercise invalid quota and missing pool recovery. |
| 15 | Keep a pending submission single-use. |
| 16 | Check an empty or ineligible roster. |
| 17 | After interruption reconcile the previous edit before repeating it. |
| 18 | Remove privileged actions on denial. Reopening after readmission must not revive old choices. |
| 19 | Retain the current pool while reviewing a change. |
| 20 | Check that a roster reorder preserves the target by ID. |
| 21 | Use Tab and Shift+Tab before Enter. Escape cancels an open review. |
| 22 | Check D-pad reachability, A and B. |
| 23 | Tap each choice and scroll without submitting. |
| 24 | Re-resolve the current pool and worker for voice activation. Protect focused input. |
| 25 | Check wrapping and focus at narrow and wide widths. |
| 26 | Verify accessible labels include the operation and owner. |
| 27 | TestMeshPolicyRecovery, TestPoolSelectionSaveAndCancel, TestMeshPoolGrants, TestPoolOrderingNavigation, TestAttachedPoolReviewLifetime |
| 28 | Policy owner and HUD maintainer. Isolated tests cover the named paths. Live permission changes remain open. |

## CL-10.routing · Routing

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-10.routing r1 |
| 2 | Routing. |
| 3 | Cluster / Routing. |
| 4 | Enter via the selector or the matching catalog entry. Return to the previous selection. |
| 5 | Select the pool that owns the work. |
| 6 | Authenticated display with access to the selected worker and pool. |
| 7 | Use the current reader and worker grant. A relay has no independent right to task data. |
| 8 | Read DefaultPools and authorized custom names from WorkerDirectory. |
| 9 | Bind the route to the selected pool and worker. For task destinations retain the kind and durable ID. |
| 10 | Refresh through the current owner. A read never repeats an earlier write. |
| 11 | Heading followed by four default priorities and any visible custom pools. |
| 12 | The heading is explanatory. Select a pool to open it. |
| 13 | Opening the route must leave order and membership intact. |
| 14 | Verify custom names disappear after withdrawal. |
| 15 | While loading, keep submissions single-use and ignore late replies after leaving the scope. |
| 16 | Exercise an empty queue and an empty filter separately. |
| 17 | Distinguish a cached observation from current owner progress. Do not infer a result while offline. |
| 18 | After demotion or denial discard the previous owner view and any delayed selection. |
| 19 | Protect text composition during input. Other queue navigation must leave task bodies unchanged. |
| 20 | Back retains the selected pool, order and filter. Check both directions after Refresh. |
| 21 | Use Tab and Enter to choose routing. Escape returns one level. |
| 22 | Check directional focus and A to activate. B must cancel a confirmation. |
| 23 | Scroll long rows without activation. Tap the intended row once. |
| 24 | Re-resolve the current target before invocation. Dictation owns focused text. |
| 25 | Check narrow and wide bounds with long identifiers and duplicate host labels. |
| 26 | Use visible text for state, worker and operation. Preserve focus and readable contrast. |
| 27 | TestClusterSelectorHeadingsAreTextAndTasksOwnsTheContentPanel, TestDeviceDirectoryPoolNavigation |
| 28 | Queue owner and HUD maintainer. Listed tests provide partial coverage. Physical cross-device acceptance is open. |

## CL-10.queues · Pool task lists

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-10.queues r1 |
| 2 | Pool task lists. |
| 3 | Cluster / Routing / pool / Tasks. |
| 4 | Enter via the selector or the matching catalog entry. Return to the previous selection. |
| 5 | Compare hash and inference history on the same personal display. |
| 6 | Authenticated display with access to the selected worker and pool. |
| 7 | Use the current reader and worker grant. A relay has no independent right to task data. |
| 8 | PoolOverview merges local queue snapshots and signed-in inference reads. |
| 9 | Bind the route to the selected pool and worker. For task destinations retain the kind and durable ID. |
| 10 | Refresh through the current owner. A read never repeats an earlier write. |
| 11 | Devices, Tasks and Authorized users retain separate selections. |
| 12 | Tasks starts on Completed with the newest records first. |
| 13 | Do not treat a missing response as completion. |
| 14 | Use an approved second reader to compare visible IDs after a policy change. |
| 15 | While loading, keep submissions single-use and ignore late replies after leaving the scope. |
| 16 | Exercise an empty queue and an empty filter separately. |
| 17 | Distinguish a cached observation from current owner progress. Do not infer a result while offline. |
| 18 | After demotion or denial discard the previous owner view and any delayed selection. |
| 19 | Protect text composition during input. Other queue navigation must leave task bodies unchanged. |
| 20 | Back retains the selected pool, order and filter. Check both directions after Refresh. |
| 21 | Use Tab and Enter to choose pool task lists. Escape returns one level. |
| 22 | Check directional focus and A to activate. B must cancel a confirmation. |
| 23 | Scroll long rows without activation. Tap the intended row once. |
| 24 | Re-resolve the current target before invocation. Dictation owns focused text. |
| 25 | Check narrow and wide bounds with long identifiers and duplicate host labels. |
| 26 | Use visible text for state, worker and operation. Preserve focus and readable contrast. |
| 27 | TestMeshAgreement, TestMeshPoolGrants, TestPoolOverviewWithdrawal |
| 28 | Queue owner and HUD maintainer. Listed tests provide partial coverage. Physical cross-device acceptance is open. |

## CL-10.work · Pool tasks on a worker

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-10.work r1 |
| 2 | Pool tasks on a worker. |
| 3 | Cluster / worker / Pool tasks. |
| 4 | Enter via the selector or the matching catalog entry. Return to the previous selection. |
| 5 | Visit the selected worker and submit a bounded hash only when explicitly requested. |
| 6 | Authenticated display with access to the selected worker and pool. |
| 7 | Use the current reader and worker grant. A relay has no independent right to task data. |
| 8 | The work route synchronizes the replica. The tasks route reads successive owner revisions. |
| 9 | Bind the route to the selected pool and worker. For task destinations retain the kind and durable ID. |
| 10 | Refresh through the current owner. A read never repeats an earlier write. |
| 11 | Show authorized pools, Submit hash task and the reader’s prior results. |
| 12 | Entering text alone cannot submit. |
| 13 | Use the original request ID to reconcile an ambiguous reply. |
| 14 | Deny submission without the service grant and keep active leases fenced after restart. |
| 15 | While loading, keep submissions single-use and ignore late replies after leaving the scope. |
| 16 | Exercise an empty queue and an empty filter separately. |
| 17 | Distinguish a cached observation from current owner progress. Do not infer a result while offline. |
| 18 | After demotion or denial discard the previous owner view and any delayed selection. |
| 19 | Protect text composition during input. Other queue navigation must leave task bodies unchanged. |
| 20 | Back retains the selected pool, order and filter. Check both directions after Refresh. |
| 21 | Use Tab and Enter to choose pool tasks on a worker. Escape returns one level. |
| 22 | Check directional focus and A to activate. B must cancel a confirmation. |
| 23 | Scroll long rows without activation. Tap the intended row once. |
| 24 | Re-resolve the current target before invocation. Dictation owns focused text. |
| 25 | Check narrow and wide bounds with long identifiers and duplicate host labels. |
| 26 | Use visible text for state, worker and operation. Preserve focus and readable contrast. |
| 27 | TestMeshHashRecovery, TestDeviceJobFencing, TestQueueHistoryWindow |
| 28 | Queue owner and HUD maintainer. Listed tests provide partial coverage. Physical cross-device acceptance is open. |

## CL-10.filters · Filter by task state

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-10.filters r1 |
| 2 | Filter by task state. |
| 3 | Cluster / Routing / pool / Tasks. |
| 4 | Enter via the selector or the matching catalog entry. Return to the previous selection. |
| 5 | Limit visible rows and discoverable commands to the selected state. |
| 6 | Authenticated display with access to the selected worker and pool. |
| 7 | Use the current reader and worker grant. A relay has no independent right to task data. |
| 8 | Match the worker-reported state with poolTaskMatches. |
| 9 | Bind the route to the selected pool and worker. For task destinations retain the kind and durable ID. |
| 10 | Refresh through the current owner. A read never repeats an earlier write. |
| 11 | Completed, Queued, Running, Cancelled and All. |
| 12 | Completed includes succeeded and finished. Running includes owned and dispatching. |
| 13 | Open the choice list once. Selecting a choice closes it. |
| 14 | Verify filtered tasks cannot open from an older command. |
| 15 | While loading, keep submissions single-use and ignore late replies after leaving the scope. |
| 16 | Exercise an empty queue and an empty filter separately. |
| 17 | Distinguish a cached observation from current owner progress. Do not infer a result while offline. |
| 18 | After demotion or denial discard the previous owner view and any delayed selection. |
| 19 | Protect text composition during input. Other queue navigation must leave task bodies unchanged. |
| 20 | Back retains the selected pool, order and filter. Check both directions after Refresh. |
| 21 | Use Tab and Enter to choose filter by task state. Escape returns one level. |
| 22 | Check directional focus and A to activate. B must cancel a confirmation. |
| 23 | Scroll long rows without activation. Tap the intended row once. |
| 24 | Re-resolve the current target before invocation. Dictation owns focused text. |
| 25 | Check narrow and wide bounds with long identifiers and duplicate host labels. |
| 26 | Use visible text for state, worker and operation. Preserve focus and readable contrast. |
| 27 | TestPoolTabsAndDirectoryReturn, TestPoolTaskAddresses |
| 28 | Queue owner and HUD maintainer. Listed tests provide partial coverage. Physical cross-device acceptance is open. |

## CL-10.order · Sort by time

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-10.order r1 |
| 2 | Sort by time. |
| 3 | Cluster / Routing / pool / Tasks. |
| 4 | Enter via the selector or the matching catalog entry. Return to the previous selection. |
| 5 | Compare the same set of task IDs in both directions. |
| 6 | Authenticated display with access to the selected worker and pool. |
| 7 | Use the current reader and worker grant. A relay has no independent right to task data. |
| 8 | Sort by change time, then worker and task ID. Reverse a copy for oldest first. |
| 9 | Bind the route to the selected pool and worker. For task destinations retain the kind and durable ID. |
| 10 | Refresh through the current owner. A read never repeats an earlier write. |
| 11 | Newest first or Oldest first appears alongside the filter. |
| 12 | The default is newest first. Changing the order leaves the filter intact. |
| 13 | Order changes affect presentation only. |
| 14 | Return from details after an update and verify stable ordering for equal timestamps. |
| 15 | While loading, keep submissions single-use and ignore late replies after leaving the scope. |
| 16 | Exercise an empty queue and an empty filter separately. |
| 17 | Distinguish a cached observation from current owner progress. Do not infer a result while offline. |
| 18 | After demotion or denial discard the previous owner view and any delayed selection. |
| 19 | Protect text composition during input. Other queue navigation must leave task bodies unchanged. |
| 20 | Back retains the selected pool, order and filter. Check both directions after Refresh. |
| 21 | Use Tab and Enter to choose sort by time. Escape returns one level. |
| 22 | Check directional focus and A to activate. B must cancel a confirmation. |
| 23 | Scroll long rows without activation. Tap the intended row once. |
| 24 | Re-resolve the current target before invocation. Dictation owns focused text. |
| 25 | Check narrow and wide bounds with long identifiers and duplicate host labels. |
| 26 | Use visible text for state, worker and operation. Preserve focus and readable contrast. |
| 27 | TestPoolTabsAndDirectoryReturn, TestPoolTaskAddresses |
| 28 | Queue owner and HUD maintainer. Listed tests provide partial coverage. Physical cross-device acceptance is open. |

## CL-10.recent · Task rows

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-10.recent r1 |
| 2 | Task rows. |
| 3 | Cluster / Routing / pool / Tasks. |
| 4 | Enter via the selector or the matching catalog entry. Return to the previous selection. |
| 5 | Identify the reporting worker, task type, state and timestamp before opening details. |
| 6 | Authenticated display with access to the selected worker and pool. |
| 7 | Use the current reader and worker grant. A relay has no independent right to task data. |
| 8 | Hash rows use the local replica. Inference reads use the worker cursor and deduplicate job IDs. |
| 9 | Bind the route to the selected pool and worker. For task destinations retain the kind and durable ID. |
| 10 | Refresh through the current owner. A read never repeats an earlier write. |
| 11 | Show the change time, state, kind, ID and device label. |
| 12 | List rows without request or response bodies. |
| 13 | Check duplicate device names and matching task IDs in separate queues. |
| 14 | Compare history after a lost reply and a new relay. Read back one result per job. |
| 15 | While loading, keep submissions single-use and ignore late replies after leaving the scope. |
| 16 | Exercise an empty queue and an empty filter separately. |
| 17 | Distinguish a cached observation from current owner progress. Do not infer a result while offline. |
| 18 | After demotion or denial discard the previous owner view and any delayed selection. |
| 19 | Protect text composition during input. Other queue navigation must leave task bodies unchanged. |
| 20 | Back retains the selected pool, order and filter. Check both directions after Refresh. |
| 21 | Use Tab and Enter to choose task rows. Escape returns one level. |
| 22 | Check directional focus and A to activate. B must cancel a confirmation. |
| 23 | Scroll long rows without activation. Tap the intended row once. |
| 24 | Re-resolve the current target before invocation. Dictation owns focused text. |
| 25 | Check narrow and wide bounds with long identifiers and duplicate host labels. |
| 26 | Use visible text for state, worker and operation. Preserve focus and readable contrast. |
| 27 | TestPoolTaskAddresses, TestMeshTaskHistory, TestMeshAgreement |
| 28 | Queue owner and HUD maintainer. Listed tests provide partial coverage. Physical cross-device acceptance is open. |

## CL-10.detail · Task detail

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-10.detail r1 |
| 2 | Task detail. |
| 3 | Cluster / Routing / pool / Tasks. |
| 4 | Enter via the selector or the matching catalog entry. Return to the previous selection. |
| 5 | Verify a hash receipt or inspect the selected inference input and output. |
| 6 | Authenticated display with access to the selected worker and pool. |
| 7 | Use the current reader and worker grant. A relay has no independent right to task data. |
| 8 | Use task or inference-task with the original worker and ID. |
| 9 | Bind the route to the selected pool and worker. For task destinations retain the kind and durable ID. |
| 10 | Refresh through the current owner. A read never repeats an earlier write. |
| 11 | Check hash state and verified digest or inference model, session, executor and job. |
| 12 | Only pending hash work offers Cancel task. |
| 13 | Require explicit confirmation before cancellation. Back must leave the receipt unchanged. |
| 14 | Verify the authorized reader and the complete digest after reconnect. Never reroute to an arbitrary worker. |
| 15 | While loading, keep submissions single-use and ignore late replies after leaving the scope. |
| 16 | Exercise an empty queue and an empty filter separately. |
| 17 | Distinguish a cached observation from current owner progress. Do not infer a result while offline. |
| 18 | After demotion or denial discard the previous owner view and any delayed selection. |
| 19 | Protect text composition during input. Other queue navigation must leave task bodies unchanged. |
| 20 | Back retains the selected pool, order and filter. Check both directions after Refresh. |
| 21 | Use Tab and Enter to choose task detail. Escape returns one level. |
| 22 | Check directional focus and A to activate. B must cancel a confirmation. |
| 23 | Scroll long rows without activation. Tap the intended row once. |
| 24 | Re-resolve the current target before invocation. Dictation owns focused text. |
| 25 | Check narrow and wide bounds with long identifiers and duplicate host labels. |
| 26 | Use visible text for state, worker and operation. Preserve focus and readable contrast. |
| 27 | TestPoolIdentifierBounds, TestPoolTaskAddresses, TestMeshHashRecovery |
| 28 | Queue owner and HUD maintainer. Listed tests provide partial coverage. Physical cross-device acceptance is open. |

## CL-12.text · Text Generation controls

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-12.text r1. Text Generation by cluster, worker and canonical tag. |
| 2 | Text Generation, Models by Host, Prefill TPS and Eval TPS. |
| 3 | Cluster → Text Generation. Follow the model grid with both rate tables. |
| 4 | Open from the selector or command directory. Return to Cluster with Back. |
| 5 | Locate the installed text model, compare rates and check the intended destination before setup. |
| 6 | Compare personal and locked displays at both widths. |
| 7 | Only a compatible worker with current administrator access offers setup. Authorized readers retain status. |
| 8 | Read text-capable inventory and the destination’s setup ID and byte counts. |
| 9 | Check install-model and cancel-model on the chosen worker. Require the original attempt at cancellation. |
| 10 | Drop a pending order on explicit denial, pause, incompatible report or demotion. |
| 11 | Compare prefill and evaluation in tokens per second. Missing samples display a dash. |
| 12 | Compare the source fingerprint before Copy. Inspect registry cost before Download. |
| 13 | Verify busy, missing and offline source states. Never change a peer retry into a registry request. |
| 14 | Verify completion by digest on the destination. A failed request needs a current observation. |
| 15 | Compare last seen progress during a disconnect with Unavailable on explicit withdrawal. |
| 16 | Check a fresh report with private tags, a missing recommended tag and no active workers. |
| 17 | Reconnect and retry. Keep the old setup ID from cancelling a new attempt. |
| 18 | Discard stale sources and throughput after access loss. Verify readmission before accepting a late response. |
| 19 | Cancel a cost review with Back. Leave the target unchanged. |
| 20 | Scroll all three tables and compare worker identities after reordering. |
| 21 | Check Tab and Shift+Tab through cell buttons, review and Refresh. |
| 22 | Exercise D-pad movement and Back. Keep focus on a visible control. |
| 23 | Check horizontal swipe and column arrows without starting a transfer. |
| 24 | Resolve same-name hosts by public fingerprint. Recheck the revision before dispatch. |
| 25 | Compare 390 and 1500 pixel layouts. Large text and device insets need hardware checks. |
| 26 | Read status without color. Keep real device names out of evidence. |
| 27 | TestMatrixIdentity, TestMatrixAccessLoss, TestRecommendedMatrix and TestModelActionRetryReceipt. |
| 28 | V09 and V21. See the [model checks](../../journal/2026-12-25.md#cl-12-model-matrices). Live paired recovery remains pending. |

## CL-12.image · Image Generation availability

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-12.image r1. Image Generation by cluster, worker and canonical tag. |
| 2 | Image Generation, Models by Host, Prefill TPS and Eval TPS. |
| 3 | Cluster → Image Generation. Follow the model grid with both rate tables. |
| 4 | Open from the selector or command directory. Return to Cluster with Back. |
| 5 | Check that vision inputs or image attachments cannot establish worker support for Image Generation. |
| 6 | Compare personal and locked displays at both widths. |
| 7 | No role can install a model for this category in this build. |
| 8 | Check the empty catalog against an inventory with both text and decision tags. |
| 9 | Refresh requests current observations. No ModelOperation should follow navigation. |
| 10 | Check again after worker replacement. No text transfer may appear in this category. |
| 11 | No throughput samples qualify. Expect no rows or rates in either table. |
| 12 | Expect No supported models reported. Never substitute a text model. |
| 13 | No download, copy, progress or cancellation control is available. |
| 14 | Leaving the page requires no receipt. Check that the setup owner did not change. |
| 15 | While a text package is downloading, switch here and check for stale progress. |
| 16 | Compare zero workers with duplicate worker names. Unsupported status persists. |
| 17 | Refresh after reconnecting. Only the selected type may contribute rows. |
| 18 | Remove a worker and confirm the old header and command targets disappear. |
| 19 | No draft or cost review. Preserve other pages’ drafts. |
| 20 | Scroll all three tables and compare worker identities after reordering. |
| 21 | Check Tab and Shift+Tab between Refresh and any column controls. |
| 22 | Exercise D-pad movement and Back. Keep focus on a visible control. |
| 23 | Check horizontal swipe and column arrows without starting a transfer. |
| 24 | Resolve Image Generation by command. No inherited install address is valid here. |
| 25 | Compare 390 and 1500 pixel layouts. Large text and device insets need hardware checks. |
| 26 | Read status without color. Keep real device names out of evidence. |
| 27 | TestMatrixIdentity checks the rendered empty state and catalog with matching worker names. |
| 28 | V09 and V21. See the [model checks](../../journal/2026-12-25.md#cl-12-model-matrices). Only the current unsupported state is in scope. |

## CL-12.tts · Text-to-Speech availability

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-12.tts r1. Text-to-Speech by cluster, worker and canonical tag. |
| 2 | Text-to-Speech, Models by Host, Prefill TPS and Eval TPS. |
| 3 | Cluster → Text-to-Speech. Follow the model grid with both rate tables. |
| 4 | Open from the selector or command directory. Return to Cluster with Back. |
| 5 | Check that on-device chat playback cannot establish worker support for Text-to-Speech. |
| 6 | Compare personal and locked displays at both widths. |
| 7 | No role can install a model for this category in this build. |
| 8 | Check the empty catalog against an inventory with both text and decision tags. |
| 9 | Refresh requests current observations. No ModelOperation should follow navigation. |
| 10 | Check again after worker replacement. No text transfer may appear in this category. |
| 11 | No throughput samples qualify. Expect no rows or rates in either table. |
| 12 | Expect No supported models reported. Never substitute a text model. |
| 13 | No download, copy, progress or cancellation control is available. |
| 14 | Leaving the page requires no receipt. Check that the setup owner did not change. |
| 15 | While a text package is downloading, switch here and check for stale progress. |
| 16 | Compare zero workers with duplicate worker names. Unsupported status persists. |
| 17 | Refresh after reconnecting. Only the selected type may contribute rows. |
| 18 | Remove a worker and confirm the old header and command targets disappear. |
| 19 | No draft or cost review. Preserve other pages’ drafts. |
| 20 | Scroll all three tables and compare worker identities after reordering. |
| 21 | Check Tab and Shift+Tab between Refresh and any column controls. |
| 22 | Exercise D-pad movement and Back. Keep focus on a visible control. |
| 23 | Check horizontal swipe and column arrows without starting a transfer. |
| 24 | Resolve Text-to-Speech by command. No inherited install address is valid here. |
| 25 | Compare 390 and 1500 pixel layouts. Large text and device insets need hardware checks. |
| 26 | Read status without color. Keep real device names out of evidence. |
| 27 | TestMatrixIdentity checks the rendered empty state and catalog with matching worker names. |
| 28 | V09 and V21. See the [model checks](../../journal/2026-12-25.md#cl-12-model-matrices). Only the current unsupported state is in scope. |

## CL-12.stt · Speech-to-Text availability

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-12.stt r1. Speech-to-Text by cluster, worker and canonical tag. |
| 2 | Speech-to-Text, Models by Host, Prefill TPS and Eval TPS. |
| 3 | Cluster → Speech-to-Text. Follow the model grid with both rate tables. |
| 4 | Open from the selector or command directory. Return to Cluster with Back. |
| 5 | Check that local microphone dictation cannot establish worker support for Speech-to-Text. |
| 6 | Compare personal and locked displays at both widths. |
| 7 | No role can install a model for this category in this build. |
| 8 | Check the empty catalog against an inventory with both text and decision tags. |
| 9 | Refresh requests current observations. No ModelOperation should follow navigation. |
| 10 | Check again after worker replacement. No text transfer may appear in this category. |
| 11 | No throughput samples qualify. Expect no rows or rates in either table. |
| 12 | Expect No supported models reported. Never substitute a text model. |
| 13 | No download, copy, progress or cancellation control is available. |
| 14 | Leaving the page requires no receipt. Check that the setup owner did not change. |
| 15 | While a text package is downloading, switch here and check for stale progress. |
| 16 | Compare zero workers with duplicate worker names. Unsupported status persists. |
| 17 | Refresh after reconnecting. Only the selected type may contribute rows. |
| 18 | Remove a worker and confirm the old header and command targets disappear. |
| 19 | No draft or cost review. Preserve other pages’ drafts. |
| 20 | Scroll all three tables and compare worker identities after reordering. |
| 21 | Check Tab and Shift+Tab between Refresh and any column controls. |
| 22 | Exercise D-pad movement and Back. Keep focus on a visible control. |
| 23 | Check horizontal swipe and column arrows without starting a transfer. |
| 24 | Resolve Speech-to-Text by command. No inherited install address is valid here. |
| 25 | Compare 390 and 1500 pixel layouts. Large text and device insets need hardware checks. |
| 26 | Read status without color. Keep real device names out of evidence. |
| 27 | TestMatrixIdentity checks the rendered empty state and catalog with matching worker names. |
| 28 | V09 and V21. See the [model checks](../../journal/2026-12-25.md#cl-12-model-matrices). Only the current unsupported state is in scope. |

## CL-12.video · Video Generation availability

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-12.video r1. Video Generation by cluster, worker and canonical tag. |
| 2 | Video Generation, Models by Host, Prefill TPS and Eval TPS. |
| 3 | Cluster → Video Generation. Follow the model grid with both rate tables. |
| 4 | Open from the selector or command directory. Return to Cluster with Back. |
| 5 | Check that screen capture or video attachments cannot establish worker support for Video Generation. |
| 6 | Compare personal and locked displays at both widths. |
| 7 | No role can install a model for this category in this build. |
| 8 | Check the empty catalog against an inventory with both text and decision tags. |
| 9 | Refresh requests current observations. No ModelOperation should follow navigation. |
| 10 | Check again after worker replacement. No text transfer may appear in this category. |
| 11 | No throughput samples qualify. Expect no rows or rates in either table. |
| 12 | Expect No supported models reported. Never substitute a text model. |
| 13 | No download, copy, progress or cancellation control is available. |
| 14 | Leaving the page requires no receipt. Check that the setup owner did not change. |
| 15 | While a text package is downloading, switch here and check for stale progress. |
| 16 | Compare zero workers with duplicate worker names. Unsupported status persists. |
| 17 | Refresh after reconnecting. Only the selected type may contribute rows. |
| 18 | Remove a worker and confirm the old header and command targets disappear. |
| 19 | No draft or cost review. Preserve other pages’ drafts. |
| 20 | Scroll all three tables and compare worker identities after reordering. |
| 21 | Check Tab and Shift+Tab between Refresh and any column controls. |
| 22 | Exercise D-pad movement and Back. Keep focus on a visible control. |
| 23 | Check horizontal swipe and column arrows without starting a transfer. |
| 24 | Resolve Video Generation by command. No inherited install address is valid here. |
| 25 | Compare 390 and 1500 pixel layouts. Large text and device insets need hardware checks. |
| 26 | Read status without color. Keep real device names out of evidence. |
| 27 | TestMatrixIdentity checks the rendered empty state and catalog with matching worker names. |
| 28 | V09 and V21. See the [model checks](../../journal/2026-12-25.md#cl-12-model-matrices). Only the current unsupported state is in scope. |

## PR-10.reject · Deny a pending command

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-10.reject r1. Resolve the project, thread, job and tool call. |
| 2 | Deny, Deny with message…, Message to agent, Deny and send and Cancel. |
| 3 | Projects → checkout → Chat → selected thread → tool request. |
| 4 | Keep the pending tool in its original turn when returning from permissions or a different thread. |
| 5 | Deny completes the waiting tool with an error. A denial message gives the agent context without running a command. |
| 6 | Compare the corresponding global session using its own writer and terminal host. |
| 7 | The session owner records the first answer. The terminal host checks its own grants before execution. |
| 8 | Compare the terminal wait with the latest controller, host, environment and terminal selection. |
| 9 | Use DecideChatTerminal with the original tool call ID. Observe command completion separately from acceptance. |
| 10 | Replace the relay and attached display. Reject the old display lease and recover the exact wait. |
| 11 | Reject empty replies and messages over 4,096 bytes including the denial prefix. |
| 12 | Cancel a draft and confirm the request still awaits a decision. While editing, reject an approval delivered by the previous button. |
| 13 | A competing decision cannot replace an accepted one. Verify one receipt and no duplicate dispatch. |
| 14 | Read-Only suppresses automatic command execution. A matching label cannot establish permission. |
| 15 | Compare pending, delivered and completed states. Keep the decision visible on the matching tool step. |
| 16 | Hide unavailable controls when the request is absent, answered or observing output. |
| 17 | After contact loss reopen the saved job before retrying. Keep any completed receipt. |
| 18 | Revoke access before execution and verify that the checkout remains unchanged. |
| 19 | The chat draft must survive a permission change. Keep any denial text separate from the composer. |
| 20 | Scroll long commands inside the review and keep the current call visible. |
| 21 | Check Tab and Shift+Tab through available buttons. Enter in a message field follows validation. |
| 22 | Exercise the D-pad and confirm exactly once. Back must not submit the decision. |
| 23 | Try a touch after a new tool request replaces the old one. The previous callback must do nothing. |
| 24 | Review choices focus the visible control. Check the command directory after a shell or role change. |
| 25 | Compare 390 and 1280 pixel views. Hardware keyboard, scaling and inset checks require separate observations. |
| 26 | Read text independently of color. Exclude command and reply bodies from logs. |
| 27 | TestDenyWithMessage, TestTerminalRuleScope and TestAttachedTerminalReconnect. |
| 28 | V10 and V20. [Approval scope](../../journal/2026-12-25.md#pr-10-terminal-approval-scope) records fixture results. Physical paired checks remain open. |

## PR-10.terminal · Review a shell opening

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-10.terminal r1. Resolve the project, thread, job and tool call. |
| 2 | Open a new terminal?, Approve once, Deny and Deny with message… |
| 3 | Projects → checkout → Chat → selected thread → tool request. |
| 4 | Keep the pending tool in its original turn when returning from permissions or a different thread. |
| 5 | Review the terminal host and shell type before accepting a request for a fresh terminal. |
| 6 | Compare the corresponding global session using its own writer and terminal host. |
| 7 | The session owner records the first answer. The terminal host checks its own grants before execution. |
| 8 | Compare the terminal wait with the latest controller, host, environment and terminal selection. |
| 9 | Use DecideChatTerminal with the original tool call ID. Observe command completion separately from acceptance. |
| 10 | Replace the relay and attached display. Reject the old display lease and recover the exact wait. |
| 11 | Opening has no remembered exact-command option. An approval cannot grant access to another checkout. |
| 12 | Verify a fresh project shell starts in the isolated environment. Verify the host-account grant separately in global chat. |
| 13 | A competing decision cannot replace an accepted one. Verify one receipt and no duplicate dispatch. |
| 14 | Read-Only suppresses automatic command execution. A matching label cannot establish permission. |
| 15 | Compare pending, delivered and completed states. Keep the decision visible on the matching tool step. |
| 16 | Hide unavailable controls when the request is absent, answered or observing output. |
| 17 | After contact loss reopen the saved job before retrying. Keep any completed receipt. |
| 18 | Revoke access before execution and verify that the checkout remains unchanged. |
| 19 | The chat draft must survive a permission change. Keep any denial text separate from the composer. |
| 20 | Scroll long commands inside the review and keep the current call visible. |
| 21 | Check Tab and Shift+Tab through available buttons. Enter in a message field follows validation. |
| 22 | Exercise the D-pad and confirm exactly once. Back must not submit the decision. |
| 23 | Try a touch after a new tool request replaces the old one. The previous callback must do nothing. |
| 24 | Review choices focus the visible control. Check the command directory after a shell or role change. |
| 25 | Compare 390 and 1280 pixel views. Hardware keyboard, scaling and inset checks require separate observations. |
| 26 | Read text independently of color. Exclude command and reply bodies from logs. |
| 27 | TestChatTerminalIsolation, TestGlobalHostTerminalStartAndRecovery and TestTerminalPermissionRefresh. |
| 28 | V10 and V20. [Approval scope](../../journal/2026-12-25.md#pr-10-terminal-approval-scope) records fixture results. Physical paired checks remain open. |

## PR-10.remember · Remember a command

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-10.remember r1. Resolve the project, thread, job and tool call. |
| 2 | Always allow this exact command and Review exact command approval. |
| 3 | Projects → checkout → Chat → selected thread → tool request. |
| 4 | Keep the pending tool in its original turn when returning from permissions or a different thread. |
| 5 | Save a rule on the executing host only after the user accepts a specific command. |
| 6 | Compare the corresponding global session using its own writer and terminal host. |
| 7 | The session owner records the first answer. The terminal host checks its own grants before execution. |
| 8 | Compare the terminal wait with the latest controller, host, environment and terminal selection. |
| 9 | Use DecideChatTerminal with the original tool call ID. Observe command completion separately from acceptance. |
| 10 | Replace the relay and attached display. Reject the old display lease and recover the exact wait. |
| 11 | Require Always Ask and a command. Exclude observations and shell opening. |
| 12 | Check the exact text and selected terminal. Change the host, mode and pending request between focus and activation. |
| 13 | A competing decision cannot replace an accepted one. Verify one receipt and no duplicate dispatch. |
| 14 | Read-Only suppresses automatic command execution. A matching label cannot establish permission. |
| 15 | Compare pending, delivered and completed states. Keep the decision visible on the matching tool step. |
| 16 | Hide unavailable controls when the request is absent, answered or observing output. |
| 17 | After contact loss reopen the saved job before retrying. Keep any completed receipt. |
| 18 | Revoke access before execution and verify that the checkout remains unchanged. |
| 19 | The chat draft must survive a permission change. Keep any denial text separate from the composer. |
| 20 | Scroll long commands inside the review and keep the current call visible. |
| 21 | Check Tab and Shift+Tab through available buttons. Enter in a message field follows validation. |
| 22 | Exercise the D-pad and confirm exactly once. Back must not submit the decision. |
| 23 | Try a touch after a new tool request replaces the old one. The previous callback must do nothing. |
| 24 | Review choices focus the visible control. Check the command directory after a shell or role change. |
| 25 | Compare 390 and 1280 pixel views. Hardware keyboard, scaling and inset checks require separate observations. |
| 26 | Read text independently of color. Exclude command and reply bodies from logs. |
| 27 | TestExactCommandApproval, TestTerminalPermissionRefresh and TestAttachedTerminalReconnect. |
| 28 | V10 and V20. [Approval scope](../../journal/2026-12-25.md#pr-10-terminal-approval-scope) records fixture results. Physical paired checks remain open. |

## PR-10.repeat · Repeat an exact command

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-10.repeat r1. Resolve the project, thread, job and tool call. |
| 2 | Automatically approved by your saved rule. A changed target keeps the ordinary approval controls. |
| 3 | Projects → checkout → Chat → selected thread → tool request. |
| 4 | Keep the pending tool in its original turn when returning from permissions or a different thread. |
| 5 | Run the same command for a distinct job after checking the controller, shell and current host permission. |
| 6 | Compare the corresponding global session using its own writer and terminal host. |
| 7 | The session owner records the first answer. The terminal host checks its own grants before execution. |
| 8 | Compare the terminal wait with the latest controller, host, environment and terminal selection. |
| 9 | Use DecideChatTerminal with the original tool call ID. Observe command completion separately from acceptance. |
| 10 | Replace the relay and attached display. Reject the old display lease and recover the exact wait. |
| 11 | The rule key includes the terminal and unmodified command. Keep device, chat and user scopes independent. |
| 12 | Compare one repeated decision on an existing job with a new job using the same command. Require exactly one execution of each accepted job. |
| 13 | A competing decision cannot replace an accepted one. Verify one receipt and no duplicate dispatch. |
| 14 | Read-Only suppresses automatic command execution. A matching label cannot establish permission. |
| 15 | Compare pending, delivered and completed states. Keep the decision visible on the matching tool step. |
| 16 | Hide unavailable controls when the request is absent, answered or observing output. |
| 17 | After contact loss reopen the saved job before retrying. Keep any completed receipt. |
| 18 | Revoke access before execution and verify that the checkout remains unchanged. |
| 19 | The chat draft must survive a permission change. Keep any denial text separate from the composer. |
| 20 | Scroll long commands inside the review and keep the current call visible. |
| 21 | Check Tab and Shift+Tab through available buttons. Enter in a message field follows validation. |
| 22 | Exercise the D-pad and confirm exactly once. Back must not submit the decision. |
| 23 | Try a touch after a new tool request replaces the old one. The previous callback must do nothing. |
| 24 | Review choices focus the visible control. Check the command directory after a shell or role change. |
| 25 | Compare 390 and 1280 pixel views. Hardware keyboard, scaling and inset checks require separate observations. |
| 26 | Read text independently of color. Exclude command and reply bodies from logs. |
| 27 | TestTerminalRuleScope, TestAttachedTerminalReconnect and TestLocalHostShellGrantsAndRecovery. |
| 28 | V10 and V20. [Approval scope](../../journal/2026-12-25.md#pr-10-terminal-approval-scope) records fixture results. Physical paired checks remain open. |

## PR-19.select · Select terminal text

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-19.select r1. Resolve the displayed project or global chat, terminal and page. |
| 2 | Drag or hold a word. |
| 3 | Open the terminal from a project or global chat. Check the separate Projects terminal where applicable. |
| 4 | Enter from the selected session. Return to that session or its list using Back. |
| 5 | Keep the exact selected range across live refreshes. |
| 6 | Compare compact Terminal and desktop Split views. Check the separate workspace view on Linux. |
| 7 | Check the active session and its read permission before examining the screen. |
| 8 | The visible passage supplies character positions and literal rows. |
| 9 | A local drag freezes the displayed snapshot. |
| 10 | Preserve the start and end of the selected range through a resize. |
| 11 | Check a short row above a blank line, tabs, accents and a wrapped row. |
| 12 | Compare the enabled controls with the current session state after refresh. |
| 13 | Verify that the chooser and permission page retain input ownership. |
| 14 | Check the target again after host, environment, run or page changes. |
| 15 | During a pending poll, check for a single response and no duplicate input. |
| 16 | Empty output has no selection. |
| 17 | After disconnect, inspect the recovered screen before retrying. Never replay keystrokes automatically. |
| 18 | Exercise revocation, a locked display and a session ending on another console. |
| 19 | Preserve unsent chat text and check whether a terminal draft belongs to the same session. |
| 20 | Check selection, caret and scroll when switching between live and retained output. |
| 21 | Use Tab and Shift+Tab around the visible controls. Ctrl+] releases live terminal focus. |
| 22 | Check directional focus and one activation per press. Check Back with the keyboard closed. |
| 23 | Start a touch hold and extend the range past a word. |
| 24 | Check exact and near command matches. Navigation must never dispatch terminal input. |
| 25 | Inspect 390 and 1280 pixel views. Repeat with enlarged type and a software keyboard. |
| 26 | Verify visible focus and readable errors. Keep terminal contents and clipboard bytes out of logs. |
| 27 | TestTerminalHitTestPreservesRows and TestTerminalOutputClipboard. TestLandscapeChatKeyboard covers focused editor bounds. |
| 28 | V20. [Local regression evidence](../../journal/2026-12-25.md#pr-19-terminal-handoffs). [Pixel Global approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) included a one-word touch hold. [Pixel Project retries](../../journal/2026-12-26.md#pixel-relay-retries-on-02115) included a multiline selection. Check landscape IME and native controller separately. |

## PR-19.copy · Copy terminal text

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-19.copy r1. Resolve the displayed project or global chat, terminal and page. |
| 2 | Copy or Copy selection. |
| 3 | Open the terminal from a project or global chat. Check the separate Projects terminal where applicable. |
| 4 | Enter from the selected session. Return to that session or its list using Back. |
| 5 | Write only the selected bytes to the platform clipboard. |
| 6 | Compare compact Terminal and desktop Split views. Check the separate workspace view on Linux. |
| 7 | Check the active session and its read permission before examining the screen. |
| 8 | The frozen snapshot and current host determine which text may be copied. |
| 9 | The terminal-clipboard task checks the active output before writing. |
| 10 | Try changing the project or history page before activating the old Copy control. |
| 11 | Select a range containing tabs and newlines and compare the copied bytes. |
| 12 | Compare the enabled controls with the current session state after refresh. |
| 13 | Verify that the chooser and permission page retain input ownership. |
| 14 | Check the target again after host, environment, run or page changes. |
| 15 | During a pending poll, check for a single response and no duplicate input. |
| 16 | An empty selection disables Copy. |
| 17 | After disconnect, inspect the recovered screen before retrying. Never replay keystrokes automatically. |
| 18 | Exercise revocation, a locked display and a session ending on another console. |
| 19 | Preserve unsent chat text and check whether a terminal draft belongs to the same session. |
| 20 | Check selection, caret and scroll when switching between live and retained output. |
| 21 | Use Tab and Shift+Tab around the visible controls. Ctrl+] releases live terminal focus. |
| 22 | Check directional focus and one activation per press. Check Back with the keyboard closed. |
| 23 | Tap Copy while a refreshed screen is waiting. |
| 24 | Check exact and near command matches. Navigation must never dispatch terminal input. |
| 25 | Inspect 390 and 1280 pixel views. Repeat with enlarged type and a software keyboard. |
| 26 | Verify visible focus and readable errors. Keep terminal contents and clipboard bytes out of logs. |
| 27 | TestProjectTerminalClipboardViews and TestTerminalOutputClipboard. TestLandscapeChatKeyboard covers focused editor bounds. |
| 28 | V20. [Local regression evidence](../../journal/2026-12-25.md#pr-19-terminal-handoffs). [Pixel Global approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) confirmed a single word via native Copy and the pasted result. Check landscape IME and native controller separately. |

## PR-19.send · Send terminal input

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-19.send r1. Resolve the displayed project or global chat, terminal and page. |
| 2 | Send line or Send text without Enter. |
| 3 | Projects → Terminal → select a session. Compare with the live shell in either chat scope. |
| 4 | Enter from the selected session. Return to that session or its list using Back. |
| 5 | Deliver the draft exactly once, appending a carriage return only for Send line. |
| 6 | Compare compact Terminal and desktop Split views. Check the separate workspace view on Linux. |
| 7 | Require a running terminal and a valid control lease. The owner checks the request. |
| 8 | The standalone Projects input field holds a draft. Live chat queues typed characters directly. |
| 9 | The owner receives terminal-input or chat-terminal-input for the selected session. |
| 10 | Change sessions between drawing the button and activating it. Inspect the replacement shell for unexpected input. |
| 11 | Compare Enter, a multiline draft and a draft with no trailing newline. |
| 12 | Compare the enabled controls with the current session state after refresh. |
| 13 | Verify that the chooser and permission page retain input ownership. |
| 14 | Check the target again after host, environment, run or page changes. |
| 15 | During a pending poll, check for a single response and no duplicate input. |
| 16 | Check the difference between an empty line and an empty text send. |
| 17 | After disconnect, inspect the recovered screen before retrying. Never replay keystrokes automatically. |
| 18 | Exercise revocation, a locked display and a session ending on another console. |
| 19 | Preserve unsent chat text and check whether a terminal draft belongs to the same session. |
| 20 | Check selection, caret and scroll when switching between live and retained output. |
| 21 | Use Tab and Shift+Tab around the visible controls. Ctrl+] releases live terminal focus. |
| 22 | Check directional focus and one activation per press. Check Back with the keyboard closed. |
| 23 | Paste into the draft and verify that the shell waits for Send. |
| 24 | Check exact and near command matches. Navigation must never dispatch terminal input. |
| 25 | Inspect 390 and 1280 pixel views. Repeat with enlarged type and a software keyboard. |
| 26 | Verify visible focus and readable errors. Keep terminal contents and clipboard bytes out of logs. |
| 27 | TestWorkspaceTerminalTarget and TestChatTerminalHandoff. TestLandscapeChatKeyboard covers focused editor bounds. |
| 28 | V20. [Local regression evidence](../../journal/2026-12-25.md#pr-19-terminal-handoffs). [Pixel Project retries](../../journal/2026-12-26.md#pixel-relay-retries-on-02115) preserved the pending line after manual reopening. One explicit submission produced one output. Check landscape IME and native controller separately. |

## PR-19.interrupt · Interrupt a running shell

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-19.interrupt r1. Resolve the displayed project or global chat, terminal and page. |
| 2 | Interrupt. |
| 3 | Open the terminal from a project or global chat. Check the separate Projects terminal where applicable. |
| 4 | Enter from the selected session. Return to that session or its list using Back. |
| 5 | Deliver one ETX byte to the intended live session. |
| 6 | Compare compact Terminal and desktop Split views. Check the separate workspace view on Linux. |
| 7 | Require a running terminal and a valid control lease. The owner checks the request. |
| 8 | The owner controls terminal input. The client retains the target during a pending screen poll. |
| 9 | The input request carries the selected session and a single control byte. |
| 10 | Change environment during the poll. Check for a rejected delayed request and a fresh usable control. |
| 11 | Check the running state and inspect the foreground process after delivery. |
| 12 | Compare the enabled controls with the current session state after refresh. |
| 13 | Verify that the chooser and permission page retain input ownership. |
| 14 | Check the target again after host, environment, run or page changes. |
| 15 | During a pending poll, check for a single response and no duplicate input. |
| 16 | Verify an ended session offers no interrupt task. |
| 17 | After disconnect, inspect the recovered screen before retrying. Never replay keystrokes automatically. |
| 18 | Exercise revocation, a locked display and a session ending on another console. |
| 19 | Preserve unsent chat text and check whether a terminal draft belongs to the same session. |
| 20 | Check selection, caret and scroll when switching between live and retained output. |
| 21 | Ctrl+C sends ETX in live input. Ctrl+Shift+C copies a selection. |
| 22 | Check directional focus and one activation per press. Check Back with the keyboard closed. |
| 23 | Press Interrupt once on the intended disposable process. |
| 24 | Check exact and near command matches. Navigation must never dispatch terminal input. |
| 25 | Inspect 390 and 1280 pixel views. Repeat with enlarged type and a software keyboard. |
| 26 | Verify visible focus and readable errors. Keep terminal contents and clipboard bytes out of logs. |
| 27 | TestTerminalControlTarget and TestTerminalOutputClipboard. |
| 28 | V20. [Local regression evidence](../../journal/2026-12-25.md#pr-19-terminal-handoffs). [Pixel Global approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) included Ctrl+C on a pasted line. Interrupting a running process remains a distinct check. Check landscape IME and native controller separately. |

## PR-19.navigation · Leave terminal input and navigate

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-19.navigation r1. Resolve the displayed project or global chat, terminal and page. |
| 2 | Ctrl+] or Back to terminal. |
| 3 | Open the terminal from a project or global chat. Check the separate Projects terminal where applicable. |
| 4 | Enter from the selected session. Return to that session or its list using Back. |
| 5 | Transfer focus without typing a navigation chord into the shell. |
| 6 | Compare compact Terminal and desktop Split views. Check the separate workspace view on Linux. |
| 7 | Check the active session and its read permission before examining the screen. |
| 8 | The focused editor, terminal or surrounding HUD owns each key event. |
| 9 | Returning to the HUD is local. Arrow buttons under Terminal controls explicitly send input. |
| 10 | Open permission review during terminal use and return to the same draft. |
| 11 | Check the focus outline before Tab and each directional move. |
| 12 | Compare the enabled controls with the current session state after refresh. |
| 13 | Verify that the chooser and permission page retain input ownership. |
| 14 | Check the target again after host, environment, run or page changes. |
| 15 | During a pending poll, check for a single response and no duplicate input. |
| 16 | With no live session, check that Back remains reachable. |
| 17 | After disconnect, inspect the recovered screen before retrying. Never replay keystrokes automatically. |
| 18 | Exercise revocation, a locked display and a session ending on another console. |
| 19 | Preserve unsent chat text and check whether a terminal draft belongs to the same session. |
| 20 | Check selection, caret and scroll when switching between live and retained output. |
| 21 | Use Tab and Shift+Tab around the visible controls. Ctrl+] releases live terminal focus. |
| 22 | Check directional focus and one activation per press. Check Back with the keyboard closed. |
| 23 | Tap the live input area, then open controls without starting a selection. |
| 24 | Check exact and near command matches. Navigation must never dispatch terminal input. |
| 25 | Inspect 390 and 1280 pixel views. Repeat with enlarged type and a software keyboard. |
| 26 | Verify visible focus and readable errors. Keep terminal contents and clipboard bytes out of logs. |
| 27 | TestChatTerminalFocus, TestTerminalControlTarget and TestChatTerminalPicker. |
| 28 | V20. [Local regression evidence](../../journal/2026-12-25.md#pr-19-terminal-handoffs). Physical relay, native touch and controller acceptance remain open. |

## PR-19.scroll · Read retained terminal output

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-19.scroll r1. Resolve the displayed project or global chat, terminal and page. |
| 2 | Retained output, Older output or Return to live screen. |
| 3 | Open the terminal from a project or global chat. Check the separate Projects terminal where applicable. |
| 4 | Enter from the selected session. Return to that session or its list using Back. |
| 5 | Read older pages without moving chat history or sending terminal input. |
| 6 | Compare compact Terminal and desktop Split views. Check the separate workspace view on Linux. |
| 7 | Check the active session and its read permission before examining the screen. |
| 8 | The owner supplies a bounded page. The client retains the cursor and reading position. |
| 9 | The history request is bound to the session. Recheck the displayed cursor before paging. |
| 10 | Activate a previous page control after the cursor changes. Reject the old request. |
| 11 | Compare the visible line before and after refresh, drag and explicit page changes. |
| 12 | Compare the enabled controls with the current session state after refresh. |
| 13 | Verify that the chooser and permission page retain input ownership. |
| 14 | Check the target again after host, environment, run or page changes. |
| 15 | During a pending poll, check for a single response and no duplicate input. |
| 16 | Hide Older output at the end of history. |
| 17 | After disconnect, inspect the recovered screen before retrying. Never replay keystrokes automatically. |
| 18 | Exercise revocation, a locked display and a session ending on another console. |
| 19 | Preserve unsent chat text and check whether a terminal draft belongs to the same session. |
| 20 | Check selection, caret and scroll when switching between live and retained output. |
| 21 | Use Tab and Shift+Tab around the visible controls. Ctrl+] releases live terminal focus. |
| 22 | Check directional focus and one activation per press. Check Back with the keyboard closed. |
| 23 | Drag retained output independently of the surrounding transcript. |
| 24 | Check exact and near command matches. Navigation must never dispatch terminal input. |
| 25 | Inspect 390 and 1280 pixel views. Repeat with enlarged type and a software keyboard. |
| 26 | Verify visible focus and readable errors. Keep terminal contents and clipboard bytes out of logs. |
| 27 | TestTerminalHistoryScrollSurvivesRefresh and TestTerminalControlTarget. |
| 28 | V20. [Local regression evidence](../../journal/2026-12-25.md#pr-19-terminal-handoffs). Physical relay, native touch and controller acceptance remain open. |

## PR-01.list · Projects catalog

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-01.list r1. Use owner fingerprint and registration ID for remote rows. |
| 2 | Projects, Project repos and the host://name title. Read the location and checkout status with the title. |
| 3 | Projects → Project repos at the top level. |
| 4 | Select the tab or open a project by command. Return from detail to the same registration if present. |
| 5 | Find the intended checkout even when two workers return the same repository name and ID. |
| 6 | Compare Linux direct and attached displays with Android. Require a project store for live data. |
| 7 | Local registrations survive offline use. Each worker authorizes its own list and workspace. |
| 8 | Compare ProjectCatalog results and notice with the local registry and each reachable worker. Record the observation time per read. |
| 9 | ProjectPage reads one owner and cursor. Opening an available checkout reads Files. Neither action changes the checkout. |
| 10 | On reload, match the selection by ID. Remove the old removal confirmation. Check a withdrawn Files destination. |
| 11 | Keep the heading and pinned New Project above registrations. Preserve returned order and append owner paging choices. |
| 12 | Older projects on and Newest projects on identify their owner. Check matching short names and fingerprint prefixes. |
| 13 | Open Files for an available registration. Inspect registration recovery for a missing local folder. |
| 14 | Reject stale addresses. An empty continuation reports a changed catalog and offers recovery by reopening Projects. |
| 15 | Show reading progress while checking local and saved worker registrations. |
| 16 | Distinguish no projects found from no projects in the available results. Keep other owners visible on partial success. |
| 17 | Exercise PR-01.refresh after transport loss, including a returning owner. |
| 18 | Check denied, locked and incompatible owners separately. Never open the next row when the former owner disappears. |
| 19 | No editable list fields. Check that loading another page never saves a workspace draft. |
| 20 | Replace only the requested owner page. Clear selection on page change and check scrolling back to the pinned entry. |
| 21 | Skip the heading. Traverse New Project, rows and continuation controls with Tab and Shift+Tab. |
| 22 | Use directional movement and activation, then Back from Files. |
| 23 | Contrast a tap with a vertical drag and a pull from the top. Check that scrolling cannot open a row. |
| 24 | Query a duplicated project name, compare both paths and remove one owner before activation. Resolve the full project address again. |
| 25 | Compare 390 and 1280 pixel widths. Inspect long titles and subtitles at large font sizes with insets. |
| 26 | Keep status in text. Exclude private paths, registrations and host identifiers from diagnostics. |
| 27 | TestProjectOwnerChoices, TestMeshCatalogOwners, TestOwnerTitleAndCatalogNavigation and TestWithdrawnProjectCatalog. |
| 28 | V20. See [isolated owner evidence](../../journal/2026-12-25.md#two-project-owners-with-the-same-display-name) and [Pixel baseline](pixel-baseline.md). Simultaneous physical matching owners remain open. |

## PR-01.refresh · Reload project registrations

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-01.refresh r1. Address the projects catalog independently of the selected workspace. |
| 2 | Refresh and the command Refresh projects. |
| 3 | Projects → Project repos, inline in PR-01.list. |
| 4 | Use the button, command or pull at the top of the master list. Remain in Projects. |
| 5 | Recover reachable registrations after a route change without repeating a write. |
| 6 | Check mouse, touch and keyboard on Linux and Android with the store attached. |
| 7 | Apply PR-01.list ownership on each read. Refresh grants no additional permission. |
| 8 | Use ProjectCatalog and its partial status. Record the read interval and compare rows by owner and ID. |
| 9 | The refresh address has owner projects and target catalog. Issue a read only. |
| 10 | Compare the initial read, tab reentry, manual read and scheduled retry. Clear the delay when retries cease. |
| 11 | Preserve PR-01.list order and show the catalog notice alongside results. |
| 12 | Check the pending operation guard with repeated presses. |
| 13 | No dialog is required for reading. Do not start a pull behind command selection. |
| 14 | Abandon a pull if the release target changes, focus is lost or the pointer reverses beyond tolerance. |
| 15 | Show the reading indicator until completion. Verify that the final notice replaces progress. |
| 16 | Exercise zero workers, all empty and one unreachable owner with local and remote successes. |
| 17 | For temporary failures check delays of 10, 20, 40 and 60 seconds, capped at one minute. Manual Refresh can check sooner. |
| 18 | Resolve access and identity problems before retrying. Verify no background write or repeated permission prompt. |
| 19 | Defer timed retries during editing, removal review, messages, open detail, workspace use or another operation. |
| 20 | Check an older page and return to newest. A timed retry must leave paged results alone. |
| 21 | Reach Refresh by keyboard, activate once and inspect retained selection. |
| 22 | Activate by controller. Back should still belong to the current pane. |
| 23 | At scroll top pull down 76 logical pixels. Check cancellation on a second touch or horizontal drift over 42 pixels. |
| 24 | Invoke Projects / Refresh projects. Distinguish the workspace Refresh list command. |
| 25 | Check narrow single pane and wide master and detail layouts, including the boundary between panes. |
| 26 | Pair the busy icon with text. Keep error reports free of private registration data. |
| 27 | TestRefreshGesture, TestProjectCatalogRecovery and TestCatalogAndConversationReadStatus. |
| 28 | V20. Automated gesture and retry checks cover separate paths. Physical combined gesture, route recovery and accessibility checks remain open. |

## PR-01.new · Enter New Project

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-01.new r1. Address the pinned new-project section independently of row order. |
| 2 | ➕ New Project. The section title is New Project. The first label is Choose a device. |
| 3 | Projects → New Project, one detail level. |
| 4 | Activate the pinned entry or its section command. Return to the Projects selector. |
| 5 | Choose the checkout owner before choosing a source. Opening the form must leave the registry unchanged. |
| 6 | Compare desktop inline entry with Android native text entry and a populated service projection. |
| 7 | Offer local setup and preview personal peers. Worker clone and credential actions require a confirmed, eligible administrator destination. |
| 8 | Compare the synchronized local device, roster, peers and workers by fingerprint. Recompute labels when the directory changes. |
| 9 | Selection changes the draft only. PR-03 owns explicit worker operations. |
| 10 | Rebuild when destinations or access change. Withdrawing access invalidates prior provider replies and controls. |
| 11 | This device comes first, then other personal devices and workers. Distinguish colliding names by public fingerprint. |
| 12 | Start with device search. Reveal Repository source after selection and the relevant choices after source selection. |
| 13 | Follow PR-02 for search and source, PR-03 for GitHub and PR-04 for folders. |
| 14 | Never redirect a prior clone button to the current worker. Recheck the destination at activation. |
| 15 | No registration read is required to type a search. An active setup operation owns its inputs. |
| 16 | No matching devices. Keep the chosen host visible when filtering. |
| 17 | Check cached destinations while offline. A visible label alone cannot establish that the host will accept a clone. |
| 18 | Check paused, denied, joining, pending and missing workers. Incompatible inference alone leaves authorized Git operations available. Restore access and require fresh account selection. |
| 19 | Changing the host resets source, mode, account, preview and destination paths. Keep the retry ID for identical requests across access loss. |
| 20 | Keep the entry pinned while the catalog scrolls. The form has no independent paging. |
| 21 | Focus search first. A single nonblank match advances to source. Check reverse traversal and editing ownership. |
| 22 | Move between source options with the D-pad. Activate to focus the next group. Back dismisses native entry first. |
| 23 | Tap one duplicate label by its fingerprint. Confirm dragging the list cannot choose a host. |
| 24 | Compare project-setup-host targets with the visible list. Test ambiguous names, a unique fingerprint and dictation during editing. |
| 25 | Exercise 320, 360, 960 and 1280 pixel layouts. Check full fingerprint wrapping and the final button on hardware. |
| 26 | Indicate selection with a check mark and text. Keep account names, paths and input out of logs. |
| 27 | TestProjectSetupOwners, TestProjectEntryFormsOnlyOfferTheirOwnActions, TestNewProjectFocusSequence and TestNewProjectNativeSearchInitialFocus. |
| 28 | V20. See [rendered chooser evidence](../../journal/2026-12-25.md#new-project-owner-selection). Native hardware, physical access withdrawal and assistive input remain open. |

## CL-04.people · People and groups

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-04.people r1. Bind the directory to the worker and signed-in administrator. |
| 2 | People and groups. Person rows show screen name and role. |
| 3 | Cluster → Cluster settings → eligible worker → People and groups. |
| 4 | Open by gear or page command. Back returns to the same worker settings. |
| 5 | Select the intended member even when names and short fingerprints match. |
| 6 | Compare direct and personal attached clients with two private worker identities. |
| 7 | Check authenticated administrator access and worker ordering. A missing ordering grant points to Synchronization. |
| 8 | Read Governance on the pinned session. Verify policy revision on the selected worker. |
| 9 | Opening the directory reads only. User entries carry the personal ID, group entries the exact name. |
| 10 | Refresh after another administrator changes a role. Drop the page and late responses on access loss. |
| 11 | Show users in returned order, groups below them and Create group last. Use admin in place of admission for administrators. |
| 12 | Distinguish repeated names with the public fingerprint, expanding colliding prefixes. |
| 13 | Open CL-04.person, CL-04.group or CL-04.groups for creation. |
| 14 | Check an obsolete person route and a second user with the same name. Never substitute the second identity. |
| 15 | Contacting worker… precedes the result. Suppress repeated actions during the read. |
| 16 | With no groups, keep people and Create group available. Check a missing administrator separately. |
| 17 | An interrupted page read can retry after ten seconds. Never automatically resubmit a policy edit. |
| 18 | Withdraw administration during the read, restore access and reopen through the gear. |
| 19 | No directory draft. Preserve the scroll bookmark when returning from a child. |
| 20 | Scroll the returned directory as one list. No person cursor is exposed. |
| 21 | Traverse Back, users, groups, creation and Refresh in both directions. |
| 22 | Use D-pad activation to inspect a member and Back to leave without changing roles. |
| 23 | Compare a row tap with a scroll across two equal names. |
| 24 | Verify distinct cluster-page targets and paths for equal names. Re-resolve after withdrawal. |
| 25 | Check multi-line labels at 390 and 1280 pixels, including the final fingerprint characters. |
| 26 | Read the role as text and exclude member names and IDs from logs. |
| 27 | TestPolicyPeopleTargets, TestPolicyChooserTargets, TestClusterRoleWithdrawal and TestClusterSettingsNavigation. |
| 28 | V21. [Policy review targets](../../journal/2026-12-25.md#policy-review-targets) covers constructed records and rendered controls. Physical multi-user administration remains open. |

## CL-04.groups · Create group

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-04.groups r1. Scope creation to the worker and the revision used to build the form. |
| 2 | Create group and Group name. |
| 3 | CL-04.people → Create group. Existing group entries open CL-04.group instead. |
| 4 | Use the last creation option. Cancel with Back or return to People and groups after success. |
| 5 | Verify exactly one new group and no implicit members or grants. |
| 6 | Compare Linux inline and Android native input. |
| 7 | Apply CL-04.people authorization and require the original reader to remain authorized on submission. |
| 8 | Compare the current group list and head with the signed add_group receipt. |
| 9 | The command uses a generated ID, cluster, base revision, epoch and entered group name. |
| 10 | Request synchronization on success and reload the parent. Verify membership separately. |
| 11 | A single name field precedes the submit control. The result appears among group links. |
| 12 | No preselected name. Back leaves the worker untouched. |
| 13 | Exercise the native keyboard and cancellation without closing the parent list. |
| 14 | Try blank, whitespace-padded, duplicate and valid names. A failed edit must leave the prior list intact. |
| 15 | Suppress a second activation while the response is pending. |
| 16 | Check first group creation and a list containing many groups. |
| 17 | On a lost reply, read the list and policy revision before considering another attempt. |
| 18 | Revoke the actor and check a delayed button after readmission. Reopen from an authorized view. |
| 19 | Preserve text across a failed submission in the current frame. Back abandons the draft. |
| 20 | Verify the new group is reachable after parent refresh. No form pagination. |
| 21 | Check Back, text editing and submission order with Tab and Shift+Tab. |
| 22 | Verify D-pad input ownership before and after editing. Back dismisses native input first. |
| 23 | Tap to edit and release outside the submission control. Check no edit was sent. |
| 24 | Use the directory route to reach the parent. Dictate only while editing. Creation requires explicit submission. |
| 25 | Check the last control above the software keyboard and on a wide split pane. |
| 26 | Provide a visible field label and error. Do not log group names or drafts. |
| 27 | TestPolicyReviewWithdrawal and TestAttachedPolicyWithdrawal exercise the common command guard. TestClusterSettingsNavigation covers the parent stack. |
| 28 | V21. Separate native group creation, duplicate handling and receipt comparison remain open. |

## CL-04.person · Member role

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-04.person r1. The user route carries a worker and full personal ID. |
| 2 | Show the qualified screen name, full fingerprint and current role. |
| 3 | CL-04.people → selected member → role confirmation. |
| 4 | Open the user route by row or page command. Back cancels the decision. |
| 5 | Change only the selected member and verify the resulting admission and administrator status. |
| 6 | Compare Linux and Android with two same-name members and a second administrator. |
| 7 | Apply CL-04.people permissions. The last administrator must remain protected. |
| 8 | Read the governance head and member by ID. An administrator has approved admission and a separate admin flag. |
| 9 | Submit user_role with the reviewed member ID and requested role against the original policy head. |
| 10 | Reload the member after success. Refresh the parent when comparing a changed role. |
| 11 | List approved, admin, blocked and pending in that order, omitting the current role. |
| 12 | Set followed by the role opens confirmation. Require a separate activation to send it. |
| 13 | Check the identity, role and worker in the confirmation question. |
| 14 | Compare two simultaneous decisions and reject a stale base. Test last-admin demotion on disposable policy only. |
| 15 | Verify one in-flight request and no repeated submission while busy. |
| 16 | An absent member reports user unavailable. Keep another matching name separate. |
| 17 | After contact loss inspect the current role and receipt before retrying. |
| 18 | Denial on the reviewing console invalidates its prior decision even after readmission. |
| 19 | No text edit. Discard an abandoned confirmation when returning to the person. |
| 20 | Scroll through every alternative without changing the current role. No pagination. |
| 21 | Check Tab and reverse order on options and verification page. |
| 22 | Activate one role by controller and use Back without confirming. |
| 23 | Verify one tap opens the decision without also activating it. |
| 24 | Resolve the person by worker and target. Voice navigation cannot approve the role change. |
| 25 | Check full identifier wrapping, title and review at both CL-04.people widths. |
| 26 | Keep the role visible independently of color. Redact names, identifiers and signed proposals in diagnostics. |
| 27 | TestPolicyPeopleTargets, TestPoolIdentifierBounds, TestMeshPolicyRecovery and TestAttachedPolicyRecovery. |
| 28 | V21. [Two attached readers](../../journal/2026-12-25.md#two-attached-policy-readers) covers demotion and restoration in isolation. Physical role confirmation remains open. |

## CL-04.group · Group membership

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-04.group r1. Address the exact group on a specific worker and changes by personal ID. |
| 2 | Group · name opens the page titled with that group name. |
| 3 | CL-04.people → group → membership confirmation. |
| 4 | Enter by group link or cluster-page command. Return to that same group after submission. |
| 5 | Add or remove one membership and verify dependent service grants separately. |
| 6 | Compare two members with matching names in a disposable worker directory. |
| 7 | Require CL-04.people authority when reading and current administration when signing. |
| 8 | Compare the worker membership pairs of group and user with the returned policy revision. |
| 9 | group_member carries the exact group, target ID and add or remove value. |
| 10 | Request synchronization and reload the group. Compare the updated action with the membership record. |
| 11 | Follow user order. Display Add for nonmembers and Remove for members. |
| 12 | Show one action per member. Preserve the distinguishing public fingerprint in the confirmation. |
| 13 | The review names the change, person and group. Back returns without writing. |
| 14 | Check a competing member change against the original revision. Never retarget a disappeared group. |
| 15 | Verify a single request while Contacting worker… is visible. |
| 16 | Show Add for all users in an empty group. An unknown group returns group unavailable. |
| 17 | On a lost reply inspect membership first. A page read can recover automatically. |
| 18 | Withdraw access at the parent and during confirmation. The prior review cannot survive readmission. |
| 19 | No text draft. Do not persist cancelled membership choices. |
| 20 | Scroll through equal names. Check the last option and retained position after Back. |
| 21 | Verify forward and reverse Tab before and after the action flips. |
| 22 | Use D-pad selection and Back, then reopen and explicitly confirm on a disposable worker. |
| 23 | A drag across Add and Remove cannot toggle either row. |
| 24 | Check the group route and the separate member decision. Navigation alone cannot change membership. |
| 25 | Verify full personal identifiers and long group names at the CL-04.people widths. |
| 26 | Label actions in text. Keep member and group names out of diagnostics. |
| 27 | TestPolicyPeopleTargets and TestPolicyChooserTargets cover matching names and option bounds. TestPolicyReviewWithdrawal covers the shared review guard. |
| 28 | V21. A physical membership change and subsequent effective access comparison remain open. |

## CL-04.access · Pool service access

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-04.access r1. Identify the worker, pool, service, principal and intended grant direction. |
| 2 | Access opens the pool name followed by · Access. |
| 3 | Cluster settings → Pools → selected pool → Pool settings → Access. |
| 4 | Open the access route for the selected worker. Back returns to pool policy. |
| 5 | Verify the exact service grant and independently check effective access for the selected user. |
| 6 | Compare direct and attached personal displays against a disposable worker with ordering enabled. |
| 7 | Require current administration. Check the recipient’s admission and service eligibility separately. |
| 8 | Compare the governance grant tuples, memberships and policy head. An inherited grant may outlive a direct grant. |
| 9 | pool_grant uses public, group:name or a personal identifier with one service and pool. |
| 10 | Synchronize and reload after a signed receipt. Verify queued work and fresh admissions independently. |
| 11 | Public precedes groups and users. For each principal show hash-text, text-generation and decision-generation. |
| 12 | Show Grant or Remove according to that exact tuple. A separate quota control belongs to pool settings. |
| 13 | Review the principal, service and pool together. Compare Add authorized user, which grants hash-text only. |
| 14 | Reject a stale revision. Check another service and another principal after each accepted change. |
| 15 | Show pending contact and prevent double activation. |
| 16 | Without groups keep public and user options. A missing pool must fail before editing. |
| 17 | Read the policy and receipt after a lost reply. A route change alone cannot authorize another grant. |
| 18 | Pause the worker or revoke administration between selection and submission. Require a fresh review. |
| 19 | No free-form permission input. Abandon an unsubmitted choice on Back. |
| 20 | Scroll the full principal list. Check that the final service remains reachable without pagination. |
| 21 | Traverse three services per principal in both directions and inspect focus after return. |
| 22 | Exercise Back on the confirmation and confirm only a separate disposable decision. |
| 23 | Check tapping a wrapped option and scrolling across principal boundaries. |
| 24 | Resolve the access page by worker and pool. The pool-grant-confirm command opens a separate review without submitting it. |
| 25 | Inspect title, full principal, service and final action on narrow Android and wide Linux. |
| 26 | Use explicit text for the grant direction. Exclude group and person identifiers from diagnostics. |
| 27 | TestPolicyPeopleTargets, TestMeshPoolGrants, TestPolicyReviewWithdrawal and TestAttachedPoolReviewLifetime. |
| 28 | V21. Service grant enforcement and review lifetime have fixture evidence. Physical multi-user grant review remains open. |

## CL-13.statusgear · Cluster Status settings button

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-13.statusgear r1. |
| 2 | ⚙ Cluster settings beside Cluster Status. Verify the accessible name independently on each platform. |
| 3 | Cluster → Cluster Status → Cluster settings. |
| 4 | Enter from the status detail and return to the same status view. |
| 5 | Reach the shared administrator page without changing cluster policy. |
| 6 | Compare Android narrow and Linux wide layouts with zero, one and two eligible worker registrations. |
| 7 | The gear opens locally. Only eligible administrators can inspect a worker’s governance view. |
| 8 | Resolve the current directory, then query ClusterPage for the selected worker. Compare the returned revision with CL-04.settings. |
| 9 | Activate openClusterSettings. Reset the prior settings stack. Do not send a mutation. |
| 10 | Recheck withdrawal while opening a worker. Drop stale replies and require fresh selection. |
| 11 | The page starts with Back and Cluster settings. Keep Cloud APIs separate from worker choices. |
| 12 | With one eligible worker open its settings directly. For multiple workers compare qualified names. |
| 13 | Follow People and groups, Pools or Synchronization only on a worker with access. |
| 14 | Cancel an existing review by reopening settings. Confirm no signed command ran. |
| 15 | Check Contacting worker… during an outstanding read. Repeated taps must leave one request. |
| 16 | With no available administrator show guidance and keep the two planned cloud providers disabled. |
| 17 | Observe an interrupted worker read and retry. Back remains available between attempts. |
| 18 | Check a denied registration, a paused worker and an inference-only incompatibility independently. |
| 19 | No draft in the gear. Verify status scroll and current column on return. |
| 20 | Scroll down the status cards, refresh, and verify the settings control on return to the top. |
| 21 | Tab to the gear and activate with the keyboard. Verify reverse traversal after Back. |
| 22 | Move from the status title into the gear, activate and return by controller. |
| 23 | Tap inside the gear and verify the adjacent column controls stay idle. |
| 24 | Resolve Cluster / Cluster settings. Compare the route with the other gear. Voice navigation cannot authorize policy changes. |
| 25 | Check the title and gear on the same row on a narrow device and split pane. |
| 26 | Use a distinguishable focus ring and readable name. Exclude private registration details from logs. |
| 27 | TestClusterStatusCards, TestPolicyChooserTargets and TestClusterRoleWithdrawal. |
| 28 | V21. [Pixel return](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) passed while locked. Assistive names and authenticated worker counts remain open. |

## CL-13.clustergear · Cluster heading settings button

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-13.clustergear r1. |
| 2 | ⚙ Cluster settings beside the Cluster heading. Verify the accessible name independently on each platform. |
| 3 | Cluster → Cluster settings from the main selector. |
| 4 | Enter from the list and restore the preceding list or detail state on Back. |
| 5 | Reach the shared administrator page without changing cluster policy. |
| 6 | Compare Android narrow and Linux wide layouts with zero, one and two eligible worker registrations. |
| 7 | The gear opens locally. Only eligible administrators can inspect a worker’s governance view. |
| 8 | Resolve the current directory, then query ClusterPage for the selected worker. Compare the returned revision with CL-04.settings. |
| 9 | Activate openClusterSettings. Reset the prior settings stack. Do not send a mutation. |
| 10 | Recheck withdrawal while opening a worker. Drop stale replies and require fresh selection. |
| 11 | The page starts with Back and Cluster settings. Keep Cloud APIs separate from worker choices. |
| 12 | With one eligible worker open its settings directly. For multiple workers compare qualified names. |
| 13 | Follow People and groups, Pools or Synchronization only on a worker with access. |
| 14 | Cancel an existing review by reopening settings. Confirm no signed command ran. |
| 15 | Check Contacting worker… during an outstanding read. Repeated taps must leave one request. |
| 16 | With no available administrator show guidance and keep the two planned cloud providers disabled. |
| 17 | Observe an interrupted worker read and retry. Back remains available between attempts. |
| 18 | Check a denied registration, a paused worker and an inference-only incompatibility independently. |
| 19 | No draft in the gear. Verify the prior selector and detail visibility on return. |
| 20 | Check long worker lists with duplicate names and the first and last controls. |
| 21 | Tab to the gear and activate with the keyboard. Verify reverse traversal after Back. |
| 22 | Move from the selector to the heading gear and return without changing the selected section. |
| 23 | Tap inside the gear and verify the adjacent selector buttons stay idle. |
| 24 | Resolve Cluster / Cluster settings. Compare the route with the other gear. Voice navigation cannot authorize policy changes. |
| 25 | Check the heading and last visible selector row on a narrow device and split pane. |
| 26 | Use a distinguishable focus ring and readable name. Exclude private registration details from logs. |
| 27 | TestClusterSettingsNavigation, TestPolicyChooserTargets and TestClusterRoleWithdrawal. |
| 28 | V21. [Pixel return](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) passed while locked. Assistive names and authenticated worker counts remain open. |

## CL-13.openai · OpenAI placeholder

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-13.openai r1. |
| 2 | OpenAI under Cloud APIs, with Cloud connections are planned. |
| 3 | Cluster → Cluster settings → Cloud APIs, first disabled option. |
| 4 | Reach the card from either gear. Back belongs to the settings page. |
| 5 | Keep planned cloud connections visible without implying a configured account. |
| 6 | Compare a local-only Android client with an attached Linux display. |
| 7 | The control remains disabled regardless of worker administration. |
| 8 | Static presentation only. No account, key, balance or provider state is queried by this control. |
| 9 | No operation ID or provider mutation. Activation must remain inert. |
| 10 | Reopening the page must preserve the disabled state through directory changes. |
| 11 | Verify OpenAI is the first control after the Cloud APIs description. |
| 12 | No default selection or enable switch. |
| 13 | No child, confirmation or credential dialog exists. |
| 14 | No input validation applies. A press must keep the current page. |
| 15 | No provider progress or spinner should appear on a tap. |
| 16 | Even without a worker, keep the planned status visible. |
| 17 | No retry or connection attempt applies to this placeholder. |
| 18 | Check denial or lock cannot enable OpenAI. |
| 19 | No credential draft or preference is stored. |
| 20 | Check the complete label remains visible while scrolling the settings page. |
| 21 | Skip OpenAI during Tab and Shift+Tab traversal. |
| 22 | Skip the disabled option during directional traversal. Back leaves settings. |
| 23 | Tap OpenAI and inspect the unchanged view. A drag may only scroll. |
| 24 | Check the command catalog has no executable OpenAI configuration address. |
| 25 | Check the first button and explanatory text on a narrow and wide screen. |
| 26 | Keep the explicit planned status visible independently of button tint. Never request API credentials. |
| 27 | TestClusterSettingsNavigation and TestClusterStatusCards exercise entry from the two gears. |
| 28 | V21. [Pixel taps](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) kept the page unchanged. Assistive input remains open. |

## CL-13.cerebras · Cerebras placeholder

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-13.cerebras r1. |
| 2 | Cerebras under Cloud APIs, with Cloud connections are planned. |
| 3 | Cluster → Cluster settings → Cloud APIs, second disabled option. |
| 4 | Reach the card from either gear. Back belongs to the settings page. |
| 5 | Keep planned cloud connections visible without implying a configured account. |
| 6 | Compare a local-only Android client with an attached Linux display. |
| 7 | The control remains disabled regardless of worker administration. |
| 8 | Static presentation only. No account, key, balance or provider state is queried by this control. |
| 9 | No operation ID or provider mutation. Activation must remain inert. |
| 10 | Reopening the page must preserve the disabled state through directory changes. |
| 11 | Verify Cerebras is the second control after the Cloud APIs description. |
| 12 | No default selection or enable switch. |
| 13 | No child, confirmation or credential dialog exists. |
| 14 | No input validation applies. A press must keep the current page. |
| 15 | No provider progress or spinner should appear on a tap. |
| 16 | Even without a worker, keep the planned status visible. |
| 17 | No retry or connection attempt applies to this placeholder. |
| 18 | Check denial or lock cannot enable Cerebras. |
| 19 | No credential draft or preference is stored. |
| 20 | Check the complete label remains visible while scrolling the settings page. |
| 21 | Skip Cerebras during Tab and Shift+Tab traversal. |
| 22 | Skip the disabled option during directional traversal. Back leaves settings. |
| 23 | Tap Cerebras and inspect the unchanged view. A drag may only scroll. |
| 24 | Check the command catalog has no executable Cerebras configuration address. |
| 25 | Check the second button and explanatory text on a narrow and wide screen. |
| 26 | Keep the explicit planned status visible independently of button tint. Never request API credentials. |
| 27 | TestClusterSettingsNavigation and TestClusterStatusCards exercise entry from the two gears. |
| 28 | V21. [Pixel taps](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) kept the page unchanged. Assistive input remains open. |

## SE-04.directory · Command directory

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-04.directory r1. |
| 2 | Voice Commands, Browse available commands and Command directory. |
| 3 | Settings → Voice Commands → Command directory, full screen. |
| 4 | Open the card button or say What can I say? or Help outside text editing. Back to Settings returns to the tab. |
| 5 | Find a currently available operation by its readable path. |
| 6 | Compare local Android and Linux direct, attached personal and restricted displays. |
| 7 | Derive visibility from the same state as the source control. Discovery adds no permission. |
| 8 | Build the current action catalog from the shell, preferences, entities and connected capabilities. |
| 9 | Opening the directory is local navigation. Activation resolves the chosen address again and calls the existing handler. |
| 10 | Check added and withdrawn destinations while results are visible. Retry project loading separately. |
| 11 | Show the heading, Back to Settings, usage hint, search and available paths. |
| 12 | Check the default unfiltered list. Preserve separate owners for duplicated project names. |
| 13 | SE-04.search filters paths. SE-04.choice handles ambiguous voice input. SE-04.spoken is a sibling preference. |
| 14 | Exercise a disappeared target. Do not substitute the new row at the same index. |
| 15 | Loading project destinations… reports the project catalog read. |
| 16 | No matching actions applies to the current query. Preserve unrelated available paths. |
| 17 | Retry loading project destinations after a failed read. Do not repeat a project change. |
| 18 | A restricted display must exclude unavailable administration and personal operations. |
| 19 | Keep the current query when dismissing a clarification opened over the browser. |
| 20 | Scroll the complete list. Verify the last result remains reachable and the top-level strip stays hidden. |
| 21 | Check Back, search and results with Tab, Shift+Tab and Enter. |
| 22 | Exercise D-pad movement, activation and Back on a long list. |
| 23 | Tap a readable path. Verify a vertical drag does not invoke a destination. |
| 24 | The settings action is Settings / Voice Commands / Command directory. Compare typed and spoken paths. |
| 25 | Verify full screen at 360 and 1280 pixels with inset and large-text checks on hardware. |
| 26 | Distinguish matching destinations by context. No query, private name or transcript belongs in logs. |
| 27 | TestSettingsContentIncludesAllSections, TestActionBrowserAndExclusiveDictation and TestCatalogFollowsRegistrations. |
| 28 | V19. Verify per-platform availability and screen-reader focus independently of rendered tests. |

## SE-04.search · Search actions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-04.search r1. |
| 2 | Search actions in the Command directory. |
| 3 | SE-04.directory → inline search, above results. |
| 4 | Focus the search field by pointer or traversal. Return from clarification to the same filter. |
| 5 | Narrow action paths without accidentally invoking dictated words. |
| 6 | Compare hardware keyboard, Android software input and PTT dictation. |
| 7 | Search only the current client’s registered operations. Recheck permissions at activation. |
| 8 | Use queryActions with the current query and browsing mode. |
| 9 | Typing changes local state only. Selecting a row passes the stable operation address to invokeAction. |
| 10 | Invalidate scroll state when the query changes. Reevaluate newly available and withdrawn entries. |
| 11 | Render the search field and contextual result paths. Keep the instruction above it. |
| 12 | Start empty. Clearing the text restores the available catalog. |
| 13 | A clarification overlay has its own input ownership. Respect native keyboard dismissal first. |
| 14 | Test exact, ambiguous, near and absent queries. Typing alone cannot open a match. |
| 15 | Keep search usable while project destinations are loading. |
| 16 | Show No matching actions for an empty result. Clear or revise the query to recover. |
| 17 | Distinguish missing project entries from a failed catalog load. Preserve local actions. |
| 18 | Remove restricted actions after loss of authority. An old result cannot reassign its target. |
| 19 | Keep the draft while editing. Restore it after dismissing a nested choice. |
| 20 | Start a changed search at the top and check that the last result can be reached. |
| 21 | Keep arrow keys with the editor until focus leaves. Check traversal into and back from results. |
| 22 | Move the D-pad between available results when editing has ended. |
| 23 | Tap the field, edit, then scroll. A swipe must not activate the row under release. |
| 24 | Capture editing ownership when PTT starts. Dictating open Projects must fill the field and leave the directory open. |
| 25 | Verify a long path at both SE-04.directory widths and above the Android keyboard. |
| 26 | Provide a readable placeholder and focus indication. Do not log private search terms. |
| 27 | TestActionBrowserAndExclusiveDictation, TestActionQueryGrammar and TestSingleLineDictationReplacesPartialAtCaret. |
| 28 | V19. Hardware keyboard, IME and device microphone remain separate comparisons. |

## SE-04.choice · Destination clarification

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-04.choice r1. |
| 2 | Multiple destinations match. Which would you like to open? or Did you mean one of these destinations? |
| 3 | Overlay on the invoking page or SE-04.directory. |
| 4 | Enter on ambiguity or a suggested match. Cancel restores the invoking destination. |
| 5 | Route one explicit choice to its current owner. |
| 6 | Compare narrow and wide presentation with and without speech feedback. |
| 7 | Only currently available targets may run. Preserve all confirmation requirements. |
| 8 | Capture candidate addresses, operation kinds and paths. Rebuild the catalog on activation. |
| 9 | Choose by current address. A missing address opens an unavailable notice. |
| 10 | Withdraw one duplicate before selecting by ordinal. Never substitute another target. |
| 11 | Show the prompt, numbered kinds and paths, then Cancel. |
| 12 | A single suggestion still requires selection. Only one exact navigation match can open automatically. |
| 13 | Keep choices modal. An outside press dismisses without activating the underlying control. |
| 14 | An ambiguous follow-up keeps the chooser open. An absent destination permits a retry. |
| 15 | If project destinations are loading, explain the delay and allow cancellation. |
| 16 | With no matching address keep the previous destination and show the no-match message. |
| 17 | Recheck stale network destinations before invocation. Return to a valid page on failure. |
| 18 | Revoke access after displaying choices. Check a stale entry and fresh command availability. |
| 19 | Retain the underlying search draft and restore it on cancel. |
| 20 | Keep Cancel reachable after long numbered paths. Preserve the underlying page. |
| 21 | Tab through choices and Cancel. Verify reverse order and keyboard activation. |
| 22 | Check directional focus, a single activation and Back. |
| 23 | Tap inside empty space, then outside the overlay. Only the second tap should dismiss. |
| 24 | Compare number, ordinal, unique name, path and cancel. Only final speech can dispatch. |
| 25 | Center the chooser at two thirds of viewport width and height. Verify 360 and 1280 pixel displays. |
| 26 | Speak contextual options only when enabled. Keep private choice labels out of diagnostics. |
| 27 | TestActionBrowserAndExclusiveDictation, TestVoiceChoiceKeepsProjectContext and TestDiscoveredHostNavigationExpires. |
| 28 | V19. Rendered comparisons use synthetic inputs. Live speech and assistive controls remain open. |

## SE-04.spoken · Spoken action choices

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-04.spoken r1. |
| 2 | Enable spoken action choices or Disable spoken action choices. |
| 3 | Settings → Voice Commands below Browse available commands. |
| 4 | Use the inline preference button. Remain on the Settings card. |
| 5 | Read the clarification prompt and contextual options when enabled. |
| 6 | Check a platform speech callback, Linux espeak-ng or espeak and an installation without either. |
| 7 | Availability follows local speech support. Speech adds no action permission. |
| 8 | Read the active display preference SpokenChoices and available local output. |
| 9 | Save the changed preference. Starting another announcement stops the preceding one. |
| 10 | Verify the label after saving and reopening Settings. Compare saved state after restart. |
| 11 | Read numbers, kinds and paths in displayed order. |
| 12 | Label the button with the action appropriate to the saved value. |
| 13 | No extra dialog. Exercise the effect through SE-04.choice. |
| 14 | Cancel must stop feedback. Failure to speak cannot select a destination. |
| 15 | The Linux fallback has a 45 second limit. No remote synthesis is required. |
| 16 | With no compatible output, omit the preference and retain visible choices. |
| 17 | Check offline operation with an available local engine. |
| 18 | A spoken option withdrawn during playback still requires fresh eligibility on activation. |
| 19 | Persist only the setting. Keep announcements and user utterances out of persistent logs. |
| 20 | No paging on this control. Reach it by scrolling the Settings card. |
| 21 | Use forward and reverse Tab. Activate once, then check the updated label. |
| 22 | Exercise D-pad selection and Back without toggling a second time. |
| 23 | Tap once and compare the visible state. A drag may only scroll. |
| 24 | The preference controls clarification feedback. Dictation and command capture retain independent input ownership. |
| 25 | Check the complete enable and disable labels at narrow and wide widths. |
| 26 | Use synthetic names for audible tests. Verify no speech is requested on a disabled preference. |
| 27 | TestVoiceChoiceKeepsProjectContext checks contextual speech and cancellation through an inert callback. TestSettingsContentIncludesAllSections checks the parent. |
| 28 | V19. Physical output, installed engine failure and saved preference recovery remain open. |

## CL-08.cancel · Cancel worker removal

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-08.cancel r1. |
| 2 | Cancel, first control on the Remove … from cluster? review. |
| 3 | Cluster → Worker settings → Remove from cluster → Cancel. |
| 4 | Reach the review by the worker link. Check return to the preceding worker page on cancellation. |
| 5 | Discard a review without sending its signed action or transferring it to a new target. |
| 6 | Use a disposable registration or an inert recorder on Linux. Verify touch independently on an isolated phone. |
| 7 | Opening the review requires an authorized worker. Cancellation itself requires no new grant. |
| 8 | Compare the selected worker fingerprint and cluster on entry and verify unchanged local membership on exit. |
| 9 | Cancel calls clusterBack. It does not create a policy receipt. |
| 10 | Reopen the same route and deliver the old confirmation. Reject it even when the stack slot was reused. |
| 11 | Cancel precedes the title, affected pools, permanence warning and Confirm removal. |
| 12 | Check initial focus on Cancel. No Refresh action belongs inside this decision. |
| 13 | Cancel closes the child. Reopening creates a separate review with its own controls. |
| 14 | Recheck the worker after a directory change. Reusing the same hostname cannot reinstate a dismissed decision. |
| 15 | Compare cancellation before submission with an already pending request. Exiting cannot retract a committed receipt. |
| 16 | An absent administrator prevents a new authorized review. Never show an unrelated worker instead. |
| 17 | Cancel an offline review. Restoring connectivity must leave the worker enrolled. |
| 18 | Withdraw access during review. Check the old button after the affected stack closes. |
| 19 | No free text or retained consent. Drop every dismissed choice. |
| 20 | Scroll the warning, then return to Cancel. Check the previous page bookmark after leaving. |
| 21 | Inspect the first focus, Tab to the final action and reverse before activation. |
| 22 | Check D-pad return and Back separately. Verify neither confirms removal. |
| 23 | Tap Cancel, reopen, then deliver a delayed event to the original confirmation using an inert callback. |
| 24 | Voice can navigate to review. There must be no direct removal command in the catalog. |
| 25 | Compare narrow and wide layouts with a full worker fingerprint and long pool list. |
| 26 | Keep Cancel and Confirm removal distinct in text. Use only synthetic identifiers in evidence. |
| 27 | TestClusterReviewReplacement exercises the two buttons. TestClusterRoleWithdrawal exercises an affected settings stack. |
| 28 | V21. [Inert replacement check](../../journal/2026-12-25.md#cancelled-cluster-controls) passed. Complete installed disposal, controller focus and receipt checks remain open. |

## SH-03.biometric · Android device authentication

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-03.biometric r1. |
| 2 | Unlock Apparat node key. The system supplies the authenticator labels and spoken names. |
| 3 | MainActivity startup → NodeKeys → AndroidKeyProtection → Android system prompt above the display. |
| 4 | Activity resume starts setup once per binding. Return the result to that request. No deep link. |
| 5 | Authorize one operation on the saved device credential. Personal identity unlock can follow separately. |
| 6 | Android 11 or later with an eligible authenticator. Pixel 4a build 266 reached the system prompt. |
| 7 | Local OS user with a strong biometric or device credential. No cluster administrator role required. |
| 8 | Android Keystore owns the key. The local identity record identifies the wrapped credential. Resolve on each load. |
| 9 | store creates an alias. load reads a saved one. Each request owns a one-result queue and a cipher. No cluster command. |
| 10 | Activity destruction closes the pending request and cancels authentication. StartupDisplay ignores superseded display completions. |
| 11 | One native prompt. No sortable data. The OS owns credential entry and fallback layout. |
| 12 | Use Android device unlock appears when available. Android controls which methods can proceed. |
| 13 | A credential screen may replace biometric input. Return to the same caller on completion or cancellation. |
| 14 | Invalid reference, cipher failure or cancelled authentication cannot supply a credential. A failed creation prompt requests alias cleanup. |
| 15 | The foreground renderer has a two-second grace period while setup runs. It waits for completion after that interval. |
| 16 | No available authenticator yields no system option. Missing key material cannot create a replacement during load. |
| 17 | Works locally. Network changes do not authorize retries. Resume a new binding to request a fresh operation. |
| 18 | Cancellation leaves protected startup locked. Required authentication is unavailable on older Android versions. |
| 19 | No Apparat draft. Persist a wrapped reference only on successful setup. Never retain OS input. |
| 20 | No paging. On a backgrounded display, completion alone cannot resume rendering. |
| 21 | System owns input and focus. Check external keyboard recovery after dismissing the prompt. |
| 22 | Check system Back cancellation and controller isolation while the prompt covers a chat. |
| 23 | OS handles biometric input, touch and method changes. Verify no underlying action fires. |
| 24 | No voice address or dictation for the credential. A command cannot approve authentication. |
| 25 | Pixel portrait shows the node prompt. Verify rotation, large text and a wider display separately. |
| 26 | Inspect only the public title and focus state. Exclude credentials, key references and biometric data from diagnostics. |
| 27 | TestStartupUsesSavedProtection covers the Go caller. StartupDisplayTest exercises visibility and replacement independently of Android Keystore. |
| 28 | Android lifecycle owner. [Pixel resume](../../journal/2026-12-25.md#0284-delivery) reached the prompt. Real cancellation during creation, replacement races and accessibility remain open. |

## BO-01.unlock · Unlocking a personal display

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-01.unlock r1. |
| 2 | Unlock node and Unlock personal identity are separate password titles. A system broker can provide its own title. |
| 3 | Launch → BO-01.connect → local device and personal identity checks. Precedes the first personal window. |
| 4 | The first admitted personal connection starts setup. Return to the requesting display. There is no remote unlock address. |
| 5 | Restore access to the same saved identities for that session. Device-only relay readiness conveys no personal authority. |
| 6 | Linux desktop service and managed worker. SH-03.biometric documents Android separately. |
| 7 | Require a valid local requesting process, consent when needed and a live request. Additional clients cannot overlap enrollment. |
| 8 | The daemon reads device protection and the personal unlock reference. The OS broker owns its saved secret. |
| 9 | beginDesktopSession serializes entry. Notify the desktop supervisor when the first user is ready and request synchronization. |
| 10 | Final release locks the user, clears device requests and reviewed pins and requests sync. Relay readiness is tracked separately. |
| 11 | One credential per modal step. No host list or queue ordering. |
| 12 | Saved protection selects OS or password. An already unlocked key does not need another password field. |
| 13 | A missing personal identity can enter BO-03 enrollment. Network selection may follow successful startup. |
| 14 | Key remains locked and Personal identity locked distinguish failed credentials. Cancel without generating replacement keys. |
| 15 | Wait for the OS key or interactive setup. A busy session coordinator can refuse another request. |
| 16 | A missing node is setup_required. A userless session requires explicit discovery setup and an unlocked device. |
| 17 | Local unlock is independent of network availability. Reopen a refused connection through consent. |
| 18 | A failed first connection locks the person and clears requests. An enrolled device can still provide approved relay service. |
| 19 | No editable profile in the unlock step. Keep password entry ephemeral and private. |
| 20 | No polling or pagination in the modal. The supervisor consumes the ready notification separately. |
| 21 | Check initial password focus, Return and Escape in the native broker. Keep application shortcuts out. |
| 22 | Verify controller cancellation leaves authorization closed. HUD navigation cannot confirm a background action. |
| 23 | Check dismissal by pointer and touch before reconnect. Do not reuse an earlier confirmation. |
| 24 | No catalog address for password entry or approving a display. Dictation must remain unavailable for secrets. |
| 25 | Check the desktop dialog at handheld width and desktop scale without cropping the password entry. |
| 26 | Verify password masking, accessible labels and focus restoration. Report only state transitions. |
| 27 | TestDeferredDeviceUnlock, TestDesktopFirstUnlock, TestPersonalSessionBoundary and TestDesktopRelayLockedPerson separate the grants. |
| 28 | Desktop identity owner. [Packaged sessions](../../journal/2026-12-24.md#0266-delivery-and-capture-across-display-replacement) covered refusal and release. Native accessibility and held-controller input remain open. |

## BO-01.retry · Retry display attachment

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-01.retry r1. |
| 2 | Cannot authenticate the local desktop service. Check apparatd desktop-status for this installation and retry. |
| 3 | Launch → local attachment before HUD creation. The shell reports the error. |
| 4 | Rerun apparat attach with the same absolute runtime directory after verifying its owner. Return to the invoking shell on failure. |
| 5 | Recover a new connection without creating an embedded node or replaying prior commands. |
| 6 | Linux command-line path. A graphical Retry button remains a parity gap. |
| 7 | Use the local account and the intended installation. Personal access requires separate approval. |
| 8 | The service publishes a private locator for its lifetime. Fetch the current one on each attempt. |
| 9 | desktop-status checks the owner. attach reads display state. Add --personal only for a personal session. |
| 10 | A stopped process invalidates its control socket. Rediscover after restart, including after a crash. |
| 11 | One diagnostic line. No list, selection or sorting. |
| 12 | The operator chooses when to retry. No automatic service restart from attach. |
| 13 | A successful personal retry can reach BO-01.connect. A status check cannot grant personal access. |
| 14 | Distinguish endpoint failure from Personal session unavailable. Verify local key access for the latter. |
| 15 | The initial connection has a three-second budget. Personal authorization has its own deadline. |
| 16 | An empty root remains empty. Do not manufacture a node because an owner is missing. |
| 17 | A leftover locator can outlive the daemon. Confirm a fresh status response before retrying. |
| 18 | Locked personal identity and a healthy daemon can coexist. Missing local authority prevents attach. |
| 19 | No saved editing state in this diagnostic. A failed attach has no display writer. |
| 20 | One attempt per invocation. No polling after exit or result pagination. |
| 21 | Use the shell to repeat the command. No focus target exists in the failed display. |
| 22 | Back and D-pad cannot retry after exit. A controller-accessible recovery route remains open. |
| 23 | Terminal selection and pointer actions belong to the invoking shell. |
| 24 | No action provider before attach. A voice action must not restart the service. |
| 25 | Check wrapping in short terminals and visibility outside a terminal launcher. |
| 26 | Supply readable failure text without locators, secrets or conversation state. Verify screen reader output separately. |
| 27 | TestAttachIndependentOwner and TestDesktopCLI cover empty roots and owner changes. |
| 28 | Desktop client owner. [Two packaged restarts](../../journal/2026-12-25.md#packaged-display-recovery) checked status. Graphical retry and restored personal drafts need separate evidence. |

## BO-01.mismatch · Installation and protocol mismatch

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-01.mismatch r1. |
| 2 | Cannot authenticate the local desktop service. The launcher currently groups mismatch and unavailable service. |
| 3 | Launch → local client discovery → private service greeting before the window opens. |
| 4 | An explicit attach or an existing default locator enters verification. A rejected client exits to its launcher. |
| 5 | Prevent a display from opening the wrong installation or an incompatible owner. |
| 6 | Linux Unix socket implementation. A distinct incompatible-version page remains open. |
| 7 | Check local account, private directory, regular locator, installation binding and peer identity. |
| 8 | Read client-v1.json from the requested root. The current server supplies the greeting version and lifetime. |
| 9 | Discover and Attach check the endpoint before display requests. Do not create a fallback owner. |
| 10 | A new owner publishes fresh connection material. Prior display authorization cannot transfer across restart. |
| 11 | The current diagnostic is a single error. Expected and observed protocol fields are absent from the UI. |
| 12 | No override to accept an unknown peer. Check the running service through desktop-status. |
| 13 | No prompt on a mismatched installation. Use BO-01.repair for component issues only after inspection. |
| 14 | Wrong root, accessible locator and failed greeting require a fresh valid connection. Preserve both installations. |
| 15 | Discovery precedes session consent. Do not show personal rows while the peer is unknown. |
| 16 | Treat an unreadable locator as unusable. Do not infer a fresh installation. |
| 17 | Retry against the intended local owner. Mesh reachability cannot validate the local daemon. |
| 18 | A locked person can have a working status endpoint. Incompatibility cannot authorize unlock. |
| 19 | Read-only failure in the client. Never copy a locator between installations for recovery. |
| 20 | No automatic replacement or scrolling. Each new invocation checks the current owner. |
| 21 | No keyboard bypass. The process exits before opening a focusable HUD. |
| 22 | A controller cannot approve the wrong version. Test future recovery navigation separately. |
| 23 | No touch confirmation exists in this diagnostic. |
| 24 | No action address at this stage. Dictation cannot supply local connection material. |
| 25 | Check visibility when launched without a terminal and with enlarged system text. |
| 26 | Exclude process secrets from diagnostics. The generic message cannot yet distinguish a wrong installation for assistive technology. |
| 27 | TestDesktopServiceDiscovery, TestFrameLimits and TestAttachIndependentOwner cover peer checks and rejected attachment. |
| 28 | Local transport owner. [Wrong root and permissions](../../journal/2026-12-25.md#packaged-display-recovery) passed. [Version checks](../../journal/2026-12-25.md#incompatible-display-versions) passed. Specific user guidance remains open. |

## BO-01.repair · Inspect and restage Linux components

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-01.repair r1. |
| 2 | repair.py describes repair of Linux installation metadata and signed components. No graphical title exists. |
| 3 | Launch failure → external maintenance command. Separate from personal identity recovery. |
| 4 | Use scripts/repair.py with an explicit node, component home, signed bundle and desktop or headless choice. Return to verification. |
| 5 | Restage missing components while preserving the existing node and refusing a conflicting generation. |
| 6 | Linux amd64 and arm64 tooling. This check exercised amd64 desktop staging. |
| 7 | Require private operator paths and an existing installation. Offline selection needs additional checks. |
| 8 | Read node metadata, the signed catalog, installed version floor and component files. Verify bytes before staging. |
| 9 | --dry-run inspects. Staging writes a versioned component directory. Activation and service changes require separate options. |
| 10 | No daemon subscription. Verify the resulting generation and inspect service readiness separately. |
| 11 | JSON includes node, selection and component results. required_bytes measures storage. No sorting controls. |
| 12 | Choose exactly one of --gui and --headless. Keep the releases home outside the runtime root. |
| 13 | No modal. Offline activation requires its own checkpoint. Service management is outside this staging path. |
| 14 | Reject an incomplete generation. Preserve it for investigation. Never reset identity to resolve a conflict. |
| 15 | Progress reports inspection and package checks on stderr. The machine-readable result is separate. |
| 16 | A fresh or missing node cannot be repaired as an installed one. A missing component directory can be staged. |
| 17 | The signed bundle can be checked offline. Repeat on a verified generation without replacing it. |
| 18 | An older or unverifiable package must fail the version and signature checks. No personal unlock is needed for component staging. |
| 19 | Persist the verified generation. Staging alone does not select it or modify the node database. |
| 20 | One report per invocation. No scrolling or pagination outside the terminal. |
| 21 | Use command help and explicit arguments. There is no implicit Return-to-activate choice. |
| 22 | No controller entry in the command line. Require separate evidence for a graphical repair route. |
| 23 | No in-app gesture launches repair. Shell input owns any pointer selection. |
| 24 | No voice action provider for offline maintenance. |
| 25 | Verify readable terminal wrapping. A touch-sized recovery interface is outstanding. |
| 26 | Do not print credential material or local paths in shared reports. Preserve redacted validation outcomes. |
| 27 | TestDesktopCLI covers owner inspection. linux_manifest_test.py covers test_stage_repeat_and_tamper and test_failed_stage_preserves_previous_generation. |
| 28 | Lifecycle owner. [Repair rehearsal](../../journal/2026-12-25.md#offline-repair-rehearsal) passed staging on amd64. Activation, arm64 and accessible repair remain separate. |

## SH-03.documents · Android identity recovery documents

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-03.documents r1. |
| 2 | Find Apparat private key and Save Apparat key backup identify setup steps. Android supplies the chooser title. The suggested export name is apparat-recovery.json. |
| 3 | Identity setup → recovery file or Save recovery copy → system picker. |
| 4 | Start an open or create request from NodeKeys. Return to the originating setup question once. |
| 5 | Read one recovery document or write the protected backup to the selected destination. |
| 6 | Android system document provider. Project documents and screen capture have independent request codes. |
| 7 | Require a live Activity binding, pending setup answer and the matching outstanding request. The provider controls URI access. |
| 8 | KeyDocuments retains the request number, answer owner and optional output in memory. Save only the next number across recreation. |
| 9 | ACTION_OPEN_DOCUMENT reads an openable file. ACTION_CREATE_DOCUMENT requests JSON and writes the selected document. |
| 10 | Consume the matching request before starting file access. A duplicate cannot open the same destination again. |
| 11 | The OS supplies file locations, types and sorting. The import limit is 16 KiB. |
| 12 | The picker controls confirmation. Cancellation supplies no file. A stale result cannot select an operation. |
| 13 | A restored protected key can lead to Restore private key. Export follows Protect recovery copy. |
| 14 | Reject oversized or unreadable data. Retry after a failed save. Never infer success from an empty result. |
| 15 | Wait for the picker. Read and write on the document thread. A missing provider can return failure. |
| 16 | A null URI ends the active request. Invalid key bytes fail setup validation. |
| 17 | Remote storage availability belongs to the provider. Start a fresh operation after interruption. |
| 18 | Closing setup clears the pending export. A different request cannot consume it. Exhausted numbers cannot wrap. |
| 19 | Export bytes are cleared after use. A save can replace the selected document. No persistent URI grant is required here. |
| 20 | One result per request. The provider owns directory refresh and scrolling. |
| 21 | Verify OS keyboard selection and return to the original setup operation. |
| 22 | Check Back cancellation with a controller. Underlying HUD actions must stay inactive. |
| 23 | Check touch cancellation and rotation with a disposable destination. |
| 24 | No action provider can approve a key export. No voice selection of private files. |
| 25 | Verify portrait, landscape and system font scaling on the native chooser. |
| 26 | Never log a URI, key, password or file bytes. Verify the provider announces the selected operation. |
| 27 | TestSetupContinuity covers identity restoration. KeyDocumentsTest covers one-shot callback ownership and cancellation. |
| 28 | Android identity owner. [Callback checks](../../journal/2026-12-25.md#android-recovery-results) used synthetic bytes. Device provider writes and interruption during active I/O remain open. |

## SH-03.password · Android identity passwords

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-03.password r1. |
| 2 | Unlock node and Unlock personal identity distinguish startup prompts. Protect node key and Protect recovery copy name creation steps. |
| 3 | NodeKeys receives the setup question before the HUD owns input. |
| 4 | Enter during startup or recovery. Continue or Cancel returns a single answer to that request. |
| 5 | Accept a local password privately and leave the key locked on cancellation or incorrect unlock. |
| 6 | Android native AlertDialog with single-line EditText and secure window for password questions. |
| 7 | Require an active setup call. Reject a second pending question. No remote caller can authorize by UI label. |
| 8 | The identity setup operation owns validation. The view owns the temporary input text. |
| 9 | Continue quotes the submitted string for the setup caller. Cancel returns no answer value. |
| 10 | Activity close dismisses the dialog and releases the waiting call. An old answer queue cannot satisfy another question. |
| 11 | One masked input after the title and message. No sortable data. |
| 12 | Continue submits the current field. Cancel dismisses it. No default password. |
| 13 | A new password has a second confirmation. A restore step requests the existing password. |
| 14 | Creation requires matching nonempty entries. Key remains locked reports a failed node unlock. |
| 15 | Show on the UI thread. The setup thread waits for the result. |
| 16 | A cancelled field must never act as a confirmed blank password. |
| 17 | No cluster connection is required. Reopen the local setup flow after dismissal. |
| 18 | Failed personal unlock can leave a locally unlocked device without personal access. |
| 19 | Clear text on submission and dismissal. Disable suggestions and request exclusion from autofill on API 26 and later. |
| 20 | No refresh or history. Do not repopulate an entry on recreation. |
| 21 | Check initial field focus, Next, Tab, Shift+Tab and the positive button without exposing the value. |
| 22 | Check D-pad traversal and Back cancellation. No underlying HUD navigation during entry. |
| 23 | Check outside dismissal and rapid touch submission while the keyboard is open. |
| 24 | No password action address. Verify PTT cannot dispatch to the background view. |
| 25 | Check the keyboard leaves buttons reachable in portrait and landscape at large text sizes. |
| 26 | Check secure window and masked speech output. Exclude all entered values from evidence. |
| 27 | TestStartupUsesSavedProtection and TestSetupContinuity cover incorrect answers, continuity and cancellation. |
| 28 | Android identity owner. [Setup replay](../../journal/2026-12-25.md#android-recovery-results) covers caller behavior. Device focus, assistive input and dismissal need disposable credentials. |

## PR-16.definitions · Project task definitions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-16.definitions r1. |
| 2 | Tasks. Row prefixes are Apparat, VS Code task and Launch. Additional controls include Next task page and Run history. |
| 3 | Projects → registered checkout → Tasks, beside Terminal. |
| 4 | Open the workspace tab or its project command. Back from the selected review returns to Tasks. |
| 5 | Distinguish a permitted built-in action from an external definition before attempting execution. |
| 6 | Shared GUI with local and remote checkout owners. External executors remain unavailable here. |
| 7 | The worker checks the enrolled caller and read permission. Listing a definition does not grant execution. |
| 8 | workspaceCatalog reads .apparat/tasks.json and the VS Code tasks and launch JSONC files at the owner. |
| 9 | The tasks request reads one page. A selection opens the review. It cannot reserve a run. |
| 10 | Requery after a catalog change. The Apparat digest covers the built-in configuration only. |
| 11 | Show runnable Apparat entries first, VS Code tasks next and launch configurations last. Keep file order inside groups. |
| 12 | A cursor offers Next task page. Run history remains separate from available definitions. |
| 13 | A built-in entry leads to PR-16.confirm. External detail explains the missing executor. |
| 14 | Reject a bad offset. Use Refresh to inspect current definitions after a failed read. |
| 15 | Ignore selection while the project request is pending. Verify slow checkout presentation. |
| 16 | Report unreadable or malformed definitions without hiding readable entries from the other sources. |
| 17 | Reopen from the original owner after disconnection. Do not substitute a local checkout. |
| 18 | Denied access clears choices. External definitions have no authorized Run action. |
| 19 | No inline file edits or persistent task draft. Edit configuration at its owner first. |
| 20 | At most 32 choices per page. The continuation is an offset. Refresh can change membership. |
| 21 | Check Tab, Shift+Tab and Enter between rows, paging and history. No text editor here. |
| 22 | Navigate with arrows or D-pad and return from the selected definition using Back. |
| 23 | Pan the list without opening a row. A tap must select only one entry. |
| 24 | TestCatalogFollowsRegistrations covers project navigation. The row label alone must not dispatch. |
| 25 | Check long labels, unsupported requirements and paging at phone and desktop widths. |
| 26 | Keep source labels readable with assistive input. Do not log configuration contents. |
| 27 | TestMeshTaskHistory checks grouped choices, unsupported requirements and the second page. TestTaskRunRetry excludes external commands. |
| 28 | V20 workspace owner. Verify physical scrolling, long localized labels and current page restoration on refresh. |

## PR-16.confirm · Review a project task

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-16.confirm r1. |
| 2 | Selected task label and action detail followed by Run. The action directory calls it Review task run. |
| 3 | Projects → checkout → Tasks → selected entry. |
| 4 | Select a built-in entry. The contextual command focuses Run. Back returns to the catalog. |
| 5 | Authorize one run of the reviewed definition. Preserve its ID when a response is lost. |
| 6 | Local and routed clients. Older peers may omit revision support. |
| 7 | Require the same project, review ID and task, no pending operation and no withdrawal. The worker requires read and tasks grants. |
| 8 | Keep the selected task ID and Base from the owner catalog. The owner rereads the definition before reserving a new run. |
| 9 | task-run-review addresses the project and proposed run. Explicit Run sends Approved, ID, Argument and Known. |
| 10 | A pending request blocks duplicate activation. Reopening creates a separate review and invalidates the old control. |
| 11 | Display the built-in label, task ID, action and source leading to a local text artifact. |
| 12 | A VS Code definition has no Run. An active built-in review permits the focused button. |
| 13 | Completion opens PR-16.result. An interrupted request leaves the review available. |
| 14 | A changed configuration returns task_changed before reservation. Reopen Tasks to review the new definition. |
| 15 | An admitted run stores its start and definition before executing. Default timeout is 15 seconds. |
| 16 | A missing or disabled action cannot start a fresh run. Existing completed receipts remain independently readable. |
| 17 | Retry within this review or check Run history. A newly opened review can start distinct work. |
| 18 | Require current owner authorization even for retrieval. A denied request must not yield prior output. |
| 19 | The run ID belongs to this review. The source file contents are read at execution. The configuration digest does not freeze input bytes. |
| 20 | No paging on this child. Back and reopen for updated definitions. |
| 21 | Focus Run with keyboard traversal. Enter must dispatch only once while pending. |
| 22 | Check D-pad activation and Back. Reopening must invalidate the previous review address. |
| 23 | Repeated clicks during one request coalesce. A dismissed button cannot invoke a replacement entry. |
| 24 | Review task run is navigation. Verify the desired review before explicit submission. |
| 25 | TestTaskRunRetry renders at 390 and 1280 pixels. Large text and the OS safe area remain separate checks. |
| 26 | Keep the source legible. The owner returns a bounded change notice without revealing file contents. |
| 27 | TestTaskRunRetry and TestMeshProjectTaskRecovery cover view lifetime, acknowledgment loss and owner state. |
| 28 | V20 workspace owner. [Rendered and owner checks](../../journal/2026-12-25.md#task-review-and-uncertain-responses) passed. Verify real controller and mixed versions separately. |

## PR-16.result · One task result

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-16.result r1. |
| 2 | The selected task label and recorded state identify the result. Open output is the read control. |
| 3 | Projects → checkout → Tasks → Run history → selected run. |
| 4 | Enter after successful execution or from history. Back requests Run history. |
| 5 | Inspect one run and determine whether the owner has output to verify. |
| 6 | Shared owner and attached clients. Execution and history can populate different detail text. |
| 7 | The caller needs owner read access. A prior task grant cannot authorize an output read. |
| 8 | Use project ID and run ID. The owner retains a typed run entry. A display label cannot locate an artifact. |
| 9 | Selecting a completed run prepares an artifact request. Selecting a row must not execute it. |
| 10 | A result is a snapshot. Revisit history after a pending run, interrupted write or expiry. |
| 11 | Show the selected label, any path or reason and the returned report. |
| 12 | Open output appears for completed or unspecified state. The owner still validates it. |
| 13 | Open output leads to PR-16.output. Returning from Output details restores the result. |
| 14 | Reject an invalid run ID or a row for another project. Verify failure and expiry text. |
| 15 | After Run, wait for the owner response before marking the view complete. |
| 16 | A missing detail can accompany a successful immediate response. A failed reservation must not produce a successful row. |
| 17 | Read history to resolve an uncertain completion. Reuse the same reviewed ID while that review remains open. |
| 18 | Owner denial, failed runs and missing routes must never expose a substitute output. |
| 19 | No result editor. A repeated task with a new ID creates a separate history entry. |
| 20 | One run per view. Return to the paged history to choose another. |
| 21 | Focus Open output for a completed run. Verify a failed run has no operable output button. |
| 22 | D-pad and Back return to history without submitting another job. |
| 23 | Selecting a row waits for the current project operation to finish. Test rapid touches across history refresh. |
| 24 | No automatic run from a result label. The review command belongs only to the task review. |
| 25 | Verify long task IDs, reasons and report wrapping at both widths. |
| 26 | Convey status through text. Omit artifact bytes from diagnostic captures. |
| 27 | TestOwnerTaskProcessRecovery and TestMeshTaskHistory cover interrupted recording and durable states. |
| 28 | V20 workspace owner. Verify the rendered read path for a remote expired result on hardware. |

## PR-16.output · Verified task output

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-16.output r1. |
| 2 | Open output leads to the verified path and text. Output details shows metadata. |
| 3 | Projects → checkout → Tasks → result → output → Output details. |
| 4 | Read by selected run. Back from either output view restores the result. |
| 5 | Return the exact stored artifact after verifying its integrity at the owner. |
| 6 | Local and routed output reads use the workspace handler. Only the local view can request deletion. |
| 7 | Require read access to the registered owner project and a completed run. |
| 8 | The run entry provides digest, size, MIME type, checkout revision and optional expiry. |
| 9 | artifact is the read action. The owner may expire a due artifact during this lookup. |
| 10 | No subscription. An intervening deletion or expired retention can invalidate a history row. |
| 11 | Show verified text separately from MIME type, byte count, SHA-256 and checkout revision. |
| 12 | Output details opens metadata. Local deletion is handled by PR-16.delete. |
| 13 | A separate deletion review can require a second activation. Remote clients lack that control. |
| 14 | Reject absent, corrupt or invalid digest metadata and mismatched bytes. |
| 15 | Read bounded data before showing the result. Never render unverified content from a failed owner request. |
| 16 | Empty valid text still has a digest. A missing artifact must produce a failure. |
| 17 | A lost route cannot be replaced by reading the input path again. Reopen from the owner. |
| 18 | Revocation must block a new read. Do not infer access from knowledge of a hash. |
| 19 | Output is immutable. The source file can change after publication without changing this result. |
| 20 | One bounded artifact at a time. Verify vertical scrolling on long content. |
| 21 | Use keyboard focus to move to Output details. The output text does not capture editing keys. |
| 22 | Back returns to the selected result. Test navigation to the separate local deletion review. |
| 23 | Scroll without activating details or a destructive control. |
| 24 | The local Review output deletion destination can focus the deletion control. It cannot confirm deletion. |
| 25 | Check long digest visibility and the final lines of output in narrow and wide panes. |
| 26 | Keep text out of traces. Report byte count and verification state without copying project data. |
| 27 | TestWorkspaceFileAndArtifactProtection, TestMeshProjectTaskRecovery and TestTaskOutputControls cover integrity and deletion visibility. |
| 28 | V20 workspace owner. Hardware text scaling, scrolling and accessibility remain open. |

## PR-16.attach · Attach a task run to project chat

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-16.attach r1. |
| 2 | Attach a run opens the run list. The selected label appears below Message. Older runs loads another page. |
| 3 | Projects → checkout → Chat → conversation → attachments. |
| 4 | Enter from a composer that shows the button. Select a run or use Back to return to the conversation. |
| 5 | Send a reference to an existing project run along with an explicit message. |
| 6 | Project chat only. At reduced height look in the scrolling header instead of the pinned composer. |
| 7 | The owner checks project access and validates the run in the selected project when accepting the message. |
| 8 | The picker reads runs. Retain the selected ID and label with the conversation while composing. |
| 9 | Selection sets RelatedRun on the eventual post. No task start or deletion occurs. |
| 10 | Return to the conversation on selection. A thread change clears the prior attachment. |
| 11 | Use history labels and ordering. The composer shows the selected run beside the draft. |
| 12 | Send still requires nonempty text, a ready model and no blocking work. |
| 13 | The picker is a child view. Its selection does not open the output deletion review. |
| 14 | Reject a run that does not belong to the project. Verify the correct thread before sending. |
| 15 | While runs load, do not accept a second row selection. |
| 16 | Distinguish an empty history from a project without a readable owner. |
| 17 | After reconnect inspect the original message ID and history. Never start the task to recover a reference. |
| 18 | A stale reference cannot bypass permission checks. Validate loss of access during selection separately. |
| 19 | Preserve the draft while choosing. A successful message clears the chosen run. Agent chat includes the run ID. |
| 20 | Use Older runs with the history cursor. Selection restores the original conversation. |
| 21 | Tab between composer controls and picker rows. Keep text input ownership inside Message. |
| 22 | Check Back without selecting, D-pad navigation and restoration of the composer. |
| 23 | Verify scrolling, selection and keyboard dismissal cannot also press Send. Keep the row and its wrapped timestamp clear of the microphone. |
| 24 | A focused message takes dictation. Attach a run opens history for the current conversation. Delayed activation after switching threads is rejected. |
| 25 | Test keyboard-open height, narrow portrait, split terminal and wide conversation layouts. |
| 26 | Avoid reading out task data accidentally. Do not include message contents in diagnostic reports. |
| 27 | TestMeshTaskHistory verifies the list. TestProjectChatViewport checks layout. TestInferenceAgreement and TestMeshAgreement submit a seeded run reference, reject a foreign reference and retry the same turn. |
| 28 | V20 chat and workspace owners. TestRunAttachmentComposer and TestRunAttachmentSelection use rendered fixtures. TestMeshAttachmentWithdrawal uses an isolated owner. A full physical picker and grant change remain open. |

## PR-08.composer · Project message editor

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-08.composer r1. |
| 2 | Message and one contextual button. Inspect the accessible name when the button changes. |
| 3 | Projects → checkout → Chat → conversation. |
| 4 | Open an agent thread or start a new one. Back returns toward the conversation index. |
| 5 | Keep the editor tied to one checkout and conversation while new replies arrive. |
| 6 | Agent threads use model controls. Local non-agent posts can show Post locally. |
| 7 | Require an unlocked writer and an accessible checkout before dispatch. |
| 8 | The display holds workspacePanel.message. The checkout owner supplies conversation rows. |
| 9 | Editing the draft issues no inference. Dispatch uses Send, Stop or Steer as described separately. |
| 10 | Background agent reads check the project and thread. Discard earlier reads on denial. |
| 11 | The transcript and controls sit above the multiline draft. Keep the field adjacent to its button. |
| 12 | Show Send without a pending turn. A pending turn offers Stop on an empty draft or Steer with guidance. |
| 13 | Open model, context, shell or attachment choices separately from the editor. |
| 14 | Whitespace cannot start a new agent turn. Check context limits before sending or steering. |
| 15 | Keep typing possible while a conversation refresh runs. |
| 16 | A new draft can have no turns. Preserve the first input before a title exists. |
| 17 | Return to the same conversation to check an uncertain send. Preserve the draft through transient loss. |
| 18 | On owner denial remove protected rows and run labels. Verify identity and registration before retrying. |
| 19 | Retain the draft through layout rebuilds. Switching threads can clear the buffer. Check unsent changes first. |
| 20 | Read prior replies without forcing the scroll to the bottom on each update. |
| 21 | Tab through the message and its action. Editing arrows belong to the multiline field. |
| 22 | Verify controller entry, text focus and Back through the keyboard before leaving chat. |
| 23 | Check dragging and selection inside the field cannot activate the adjacent button. |
| 24 | A focused field owns dictation. Outside editing, check the available composer action by session. |
| 25 | Test 390 × 462, 390 × 844 and 1280 × 900. Keep the microphone independent. |
| 26 | Use synthetic drafts. Verify label changes are announced and avoid recording message text. |
| 27 | TestProjectChatViewport, TestDirectionalChatEditingSurvivesRefresh and TestRunAttachmentComposer. TestLandscapeChatKeyboard covers focused editor bounds. |
| 28 | V20. [Landscape fixture](../../journal/2026-12-26.md#landscape-chat-editor-bounds). [Pixel Split](../../journal/2026-12-26.md#pixel-landscape-keyboard-reproduction) retained an independent draft during rotation. Check assistive navigation. Check landscape IME and native controller separately. |

## PR-08.attachments · Project chat attachment controls

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-08.attachments r1. |
| 2 | Attach a run, then the selected run label under Message. |
| 3 | Projects → checkout → Chat → conversation → Attach a run. |
| 4 | Use the button or its exact directory entry. Back from the picker returns to chat. |
| 5 | Keep the draft and select a reference for the next explicit post. |
| 6 | In the short layout the scrolling header holds the entry. At regular height use the composer. |
| 7 | Resolve the selected project and conversation again. Suppress activation during an outstanding request. |
| 8 | The owner lists retained runs. The display holds the chosen ID and label until post or deselection by navigation. |
| 9 | The picker requests runs. The message passes RelatedRun through post or agent-post. |
| 10 | On denied foreground or background reads remove the selected label and discard pending conversation reads. |
| 11 | Use the history order and show the selected task state. Measure wrapped time labels independently. |
| 12 | Disable entry while busy or withdrawn. Reject stale controls from another conversation or page. |
| 13 | See [the picker](#pr-16attach--attach-a-task-run-to-project-chat) for individual row behavior. |
| 14 | Validate the ID in the requested checkout at submission. A row in another checkout is insufficient. |
| 15 | While the owner responds, prevent another selection or post. |
| 16 | Keep an empty history distinct from lost access. A draft does not require an attachment. |
| 17 | A timeout leaves the choice available. Inspect the original thread and turn before retrying. |
| 18 | An updated attached service returns workspace_denied. Older services may report unavailable. |
| 19 | Back without a selection keeps the previous choice. Successful submission clears the choice and label. |
| 20 | Older runs requests the displayed cursor. Ignore delayed taps from a replaced list. |
| 21 | Check Tab navigation from the draft to the picker and back to the draft. |
| 22 | Use directional focus to choose a row. Back must leave Send untouched. |
| 23 | Scroll the header at keyboard height. Keep the picker rows clear of the microphone. |
| 24 | Attach a run opens the picker. A focused message takes dictation. |
| 25 | Exercise the split view and chat-only layout at both phone heights and desktop width. |
| 26 | Treat names, dates and run IDs as checkout data. Announce the selection independently of color. |
| 27 | TestRunAttachmentSelection, TestRunAttachmentComposer, TestMeshAttachmentWithdrawal and TestMeshAgreement. |
| 28 | V20 · Workspace and chat owners. [Separate renderer and owner checks](../../journal/2026-12-25.md#pr-16-attachment-selection-and-withdrawal) passed. Check physical end-to-end submission. |

## PR-08.send · Send a project turn

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-08.send r1. |
| 2 | Send beside Message. |
| 3 | Projects → checkout → Chat → agent conversation → Message. |
| 4 | Enter from a new conversation or an existing one without a pending turn. |
| 5 | Commit one user turn to the selected owner's Project Pool. |
| 6 | Applies to agent conversations with a current project selection. Verify separately in global chat. |
| 7 | Check access, session model readiness and draft content. Reject context overflow. |
| 8 | The checkout owner holds the durable turn. The display uses the current project and session IDs. |
| 9 | Workspace agent-post sends an ID. The first draft uses the thread ID. A matching uncertain retry reuses the previous request ID. |
| 10 | The owner reconciles execution. A pending row and an assistant reply are separate observations. |
| 11 | Check the pending row, transcript and current button after each refresh. |
| 12 | Require nonblank text and no blocking work. A pending turn changes the operation. |
| 13 | Use the composer in place. Keep model, attachment and terminal controls separate. |
| 14 | Check that the model, message, turn and optional run reference still match before retry. |
| 15 | Prevent repeat activation during the outstanding operation. |
| 16 | No prior messages are required for a first turn. |
| 17 | Recover the original ID through the same owner. A missing reply alone cannot establish rejection. |
| 18 | Recheck the owner's registration and permissions after rejection. Do not send through a different project. |
| 19 | A successful post clears the draft and run. Verify a new deliberate turn receives a fresh ID. |
| 20 | Preserve reading position while checking the newest owner state. |
| 21 | Check focus order between Message and the action. Editing arrows continue to belong to Message. |
| 22 | Use directional navigation and explicit activation. Back and selection changes must not submit. |
| 23 | Verify that a scroll, selection or microphone gesture cannot activate the button. |
| 24 | The chat-composer provider exposes Send when enabled. Focused editing remains dictation. |
| 25 | Check at 390 × 462, 390 × 844 and 1280 × 900 with the terminal visible and hidden. |
| 26 | Use synthetic turns. Verify the changing accessible label and never log prompt text. |
| 27 | TestRunAttachmentComposer, TestMeshAgreement and TestInferenceAgreement. |
| 28 | V20 · Chat and workspace owners. Direct and relayed owner retries passed with synthetic data. Verify a physical submission during bridge change. |

## PR-08.stop · Stop the pending project turn

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-08.stop r1. |
| 2 | Stop beside the empty draft. |
| 3 | Projects → checkout → Chat → agent conversation → Message. |
| 4 | Enter while the final row identifies a pending turn and the draft is blank. |
| 5 | Request cancellation of the selected turn and reconcile its final state. |
| 6 | Applies to agent conversations with a current project selection. Verify separately in global chat. |
| 7 | Require an active agent thread and a pending ID. Use the same owner that accepted the turn. |
| 8 | The checkout owner holds the durable turn. The display uses the current project and session IDs. |
| 9 | ControlChat targets the project, session and pending turn with empty guidance. |
| 10 | Request a new project chat read after success. Confirm the displayed terminal state independently. |
| 11 | Check the pending row, transcript and current button after each refresh. |
| 12 | Clear guidance to offer Stop. Disable the control while a control call is outstanding. |
| 13 | Use the composer in place. Keep model, attachment and terminal controls separate. |
| 14 | Recheck the turn after session changes. Distinguish a completed reply from an acknowledged cancellation. |
| 15 | Prevent repeat activation during the outstanding operation. |
| 16 | With no pending turn a blank draft has no cancellation target. |
| 17 | Read the original turn after a timeout. Never treat a disconnected preview as a cancellation receipt. |
| 18 | Recheck the owner's registration and permissions after rejection. Do not send through a different project. |
| 19 | Whitespace selects Stop. Verify text entered during the request survives completion. |
| 20 | Preserve reading position while checking the newest owner state. |
| 21 | Check focus order between Message and the action. Editing arrows continue to belong to Message. |
| 22 | Use directional navigation and explicit activation. Back and selection changes must not submit. |
| 23 | Verify that a scroll, selection or microphone gesture cannot activate the button. |
| 24 | The chat-composer Stop address uses the session and pending turn. Verify it disappears on completion. |
| 25 | Check at 390 × 462, 390 × 844 and 1280 × 900 with the terminal visible and hidden. |
| 26 | Use synthetic turns. Verify the changing accessible label and never log prompt text. |
| 27 | TestChatComposerPendingControlsAndContext and TestMeshAgreement. Check actual owner cancellation separately from control dispatch. |
| 28 | V20 · Chat and workspace owners. Repeat queued and executing Stop on a physical routed project conversation. |

## PR-08.steer · Steer a pending project turn

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-08.steer r1. |
| 2 | Steer beside a nonblank draft. |
| 3 | Projects → checkout → Chat → agent conversation → Message. |
| 4 | Enter guidance in Message during a pending turn. Return to the same conversation. |
| 5 | Submit guidance for the outstanding turn without accidentally creating a second user request. |
| 6 | Applies to agent conversations with a current project selection. Verify separately in global chat. |
| 7 | Require a matching pending turn, current scope and available chat controls. |
| 8 | The checkout owner holds the durable turn. The display uses the current project and session IDs. |
| 9 | ControlChat carries the turn address, guidance ID, text, thinking level and context size. |
| 10 | A successful response refreshes the selected project conversation. Check the subsequent owner state. |
| 11 | Check the pending row, transcript and current button after each refresh. |
| 12 | Nonblank input replaces Stop with Steer. Recheck context capacity. |
| 13 | Use the composer in place. Keep model, attachment and terminal controls separate. |
| 14 | Changing text, address, context size or thinking requires a new guidance ID. |
| 15 | Prevent repeat activation during the outstanding operation. |
| 16 | An empty draft offers Stop for the pending turn. A finished turn cannot receive pending guidance. |
| 17 | A lost response permits retry with the same control ID for the unchanged request. Check the owner's turn first. |
| 18 | Recheck the owner's registration and permissions after rejection. Do not send through a different project. |
| 19 | Clear only the acknowledged text when still in that conversation. Keep subsequent edits. |
| 20 | Preserve reading position while checking the newest owner state. |
| 21 | Check focus order between Message and the action. Editing arrows continue to belong to Message. |
| 22 | Use directional navigation and explicit activation. Back and selection changes must not submit. |
| 23 | Verify that a scroll, selection or microphone gesture cannot activate the button. |
| 24 | The chat-composer Steer action names the selected pending turn. Keep spoken guidance in the focused field. |
| 25 | Check at 390 × 462, 390 × 844 and 1280 × 900 with the terminal visible and hidden. |
| 26 | Use synthetic turns. Verify the changing accessible label and never log prompt text. |
| 27 | TestChatComposerPendingControlsAndContext. Check owner application independently. |
| 28 | V20 · Chat and workspace owners. Verify a lost physical acknowledgement with and without a changed draft. |

## PR-08.preview · Project inference preview

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-08.preview r1. |
| 2 | Pending status, preview text and Finishing model step. |
| 3 | Projects → checkout → Chat → agent conversation → pending turn. |
| 4 | Opening the pending conversation selects the live job. Leaving it stops the read. |
| 5 | Show partial output without replacing the durable project reply. |
| 6 | The reader needs WatchChatPreview and a nonempty pending job on an agent thread. |
| 7 | Verify the current planning user, visible job, cluster and executor before reading. |
| 8 | A replica answers job-state. The pinned executor owns the stream. The checkout owner holds the committed turn. |
| 9 | WatchChatPreview takes a user and job ID. It never submits work. |
| 10 | Cancel on user or job change and when opening the action screen. Verify stale frames cannot enter a new thread. |
| 11 | Render the current stage and accumulated text. Check that a finished step can precede another step. |
| 12 | Preview is read-only. The composer independently controls Stop or Steer. |
| 13 | An action overlay suspends the preview. Closing it can reopen the active job. |
| 14 | Check the owner transcript even after the executor reports Done. |
| 15 | Ordinary paint updates are spaced by 125 ms. A stage change or completion can refresh sooner. |
| 16 | No executor or no frames does not prove the job failed. |
| 17 | An interrupted reader waits two seconds before retrying while the same job stays active. |
| 18 | A denied read provides no fresh preview. Verify clearing on permission withdrawal independently. |
| 19 | Streaming must not change the draft. Do not persist partial text as a completed turn. |
| 20 | Test following the bottom and reading an earlier response during updates. |
| 21 | Keep focus in Message during preview redraws. |
| 22 | D-pad navigation and Back must not activate a control in the replacement session. |
| 23 | Dragging the transcript must retain its position while new text arrives. |
| 24 | Preview has no dispatch command. Check command-overlay cancellation and dictation ownership. |
| 25 | Check split terminal, chat-only, keyboard-open and wide layouts. |
| 26 | Keep partial model output private. Use synthetic frames in captured evidence. |
| 27 | TestPreviewAboveGear checks placement. TestProjectChatViewport checks the composer. Verify transport separately. |
| 28 | V20 · Chat and runtime owners. Check a physical lost preview, final owner read and stale display clearing. |

## AG-02.conversation · Active global planning conversation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-02.conversation r1. |
| 2 | Global Planning Agent, selected session title, transcript and Message. |
| 3 | Global Planning Agent → Session history → selected conversation. |
| 4 | Choose a title or resume a saved session. Back at phone width returns to history. |
| 5 | Open the correct transcript without creating a new turn or changing the writer. |
| 6 | A personal attached display can read saved history without a reachable worker. |
| 7 | Check the active personal identity and session ID. Duplicate descriptions cannot select the owner. |
| 8 | SavedPlanningView supplies the local record. Compare it with subsequent worker observations. |
| 9 | Selection loads an existing session. Sending is a separate operation. |
| 10 | Invalidate previous previews and refresh only the selected session. |
| 11 | Check request and answer ordering and the missing-worker notice. |
| 12 | Chat, split and terminal choices change layout. Verify the selected session remains fixed. |
| 13 | Open bubble actions or model choices and return to the same transcript. |
| 14 | When history is unavailable, inspect the owner and retry without fabricating a reply. |
| 15 | Keep the current selection through asynchronous cluster reads. |
| 16 | Distinguish a new empty session from unavailable remote history. |
| 17 | Display cached turns with the connection notice. Refresh against a verified worker before asserting delivery. |
| 18 | After identity lock, check the previous transcript and draft are unavailable to the next user. |
| 19 | Resizing should preserve the open conversation. Verify unsent draft behavior independently. |
| 20 | Read both ends of a history longer than one page and compare the selected transcript after resizing. |
| 21 | Tab through the conversation outside editing. Preserve caret movement in Message. |
| 22 | Check directional focus across panes. Back from the narrow detail returns to history. |
| 23 | Drag the divider without selecting another row or sending a message. |
| 24 | Resolve history and resume targets again at invocation. Message owns focused dictation. |
| 25 | Compare 1280 × 900 split and 390 × 844 chat-only layouts. |
| 26 | Treat all conversation text as private. Check the title and worker-status announcement. |
| 27 | TestDesktopPlanningSessionSelectionAndResize, TestPlanningContentDuringClusterRead and TestPlanningSessionNavigation. |
| 28 | V20 · Planning owner. [Packaged history](../../journal/2026-12-25.md#packaged-history-across-widths) covered synthetic local rows. Live synchronization remains open. |

## SH-02.ptt · Push to talk

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-02.ptt r1. |
| 2 | PTT circle with a persistent label and an additional ring while locked. |
| 3 | HUD → floating microphone. |
| 4 | Start outside another captured gesture. Release returns control to the originating surface. |
| 5 | Capture one local utterance and route the final result according to the original focus. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Require a loaded or loadable speech engine, microphone permission and no earlier active canvas session. |
| 8 | The local speech engine owns capture. The shell records voice state and the original input source. |
| 9 | Press begins one session. Release requests finalization. Cancellation discards an active capture. |
| 10 | Poll the current session only. Stop updating after a terminal result. |
| 11 | The resting circle sits near the rail or inside the reserved composer slot. |
| 12 | Check ready, held and locked feedback. Keep the label visible while recording. |
| 13 | Permission prompts can interrupt the first attempt. Retry only after the permission result. |
| 14 | Granting permission does not itself start a new recording. Check the next press. |
| 15 | Distinguish recording, finishing and a busy decoder. |
| 16 | Silence must not issue a command. A provisional transcript is not a command. |
| 17 | Recognition runs locally. An unavailable destination may still require a fresh directory read. |
| 18 | A blocked microphone shows a permission hint. Check the locked user separately. |
| 19 | Text focus at press owns the edit. Preserve selections during provisional updates. |
| 20 | Capturing a pointer must prevent the underlying list from starting a scroll. |
| 21 | Hold right Ctrl and release. Escape cancels. |
| 22 | Hold L2 and verify idle feedback after release and cancellation on disconnect. |
| 23 | The initiating mouse button or touch ID owns the drag through release. |
| 24 | With no editor, dispatch only a final result to the current action catalog. |
| 25 | Verify right and bottom rails, compact editors and the full command screen. |
| 26 | Inspect the label and ring without relying on color. Do not store audio in test diagnostics. |
| 27 | TestTriggerPTTMatchesPointerFeedbackAndRelease, TestCommandPTTStartsWithoutTextFocus and TestOverlayAndPTTCaptureSuppressUnderlyingActivation. |
| 28 | V19 · Shell and speech. [Linux pointer and private audio](../../journal/2026-12-25.md#packaged-drag-and-voice-input) passed. Verify hardware trigger, permission and touch separately. |

## SH-02.contextual · Command routing at press

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-02.contextual r1. |
| 2 | PTT and the original input field or current destination. |
| 3 | HUD → PTT → command or focused editor. |
| 4 | Start with and without focus. Return to the same field or open a verified destination. |
| 5 | Use one input role for one utterance. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Commands require no editing target. A native editor retains its own capture. |
| 8 | The client binds the field at capture and resolves available addresses at invocation. |
| 9 | A single exact destination can open. Multiple matches and suggestions require a choice. |
| 10 | Refresh the action list after permissions or selection change. Reject stale addresses. |
| 11 | Check destination name, parent and operation when two items share a title. |
| 12 | Hide unavailable commands. Restrict dictation to the original editing target. |
| 13 | Use clarification for multiple matches. Help opens the command browser. |
| 14 | Compare identical synthetic command words with and without text focus. |
| 15 | If Projects is still loading, show the directory notice instead of guessing a target. |
| 16 | A missing result preserves the current destination. |
| 17 | Local navigation may work offline. Do not infer remote success from it. |
| 18 | Reject actions whose owner, device or selection is unavailable. |
| 19 | Insert spoken navigation words literally in an editor. A change of editing target cancels the earlier edit. |
| 20 | Retain reading position when the utterance does not navigate. |
| 21 | Right Ctrl uses the captured field. Check Tab changes while a result is pending. |
| 22 | L2 follows the same role. Test disconnect before finalization. |
| 23 | Hold and release outside the circle without activating the view beneath it. |
| 24 | Compare the directory and spoken result for exact, ambiguous, suggested and absent destinations. |
| 25 | Check phone keyboard height and desktop with another pane focused. |
| 26 | Do not include transcripts or private candidate names in logs. |
| 27 | TestActionBrowserAndExclusiveDictation, TestVoiceChoiceKeepsProjectContext and TestDiscoveredHostNavigationExpires. |
| 28 | V19 · Shell and speech. [The same synthetic phrase](../../journal/2026-12-25.md#packaged-drag-and-voice-input) edited a draft or navigated depending on focus. Native input remains separate. |

## SH-02.lock · PTT lock and release

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-02.lock r1. |
| 2 | PTT, Lock and Agent targets. A second outline marks locked capture. |
| 3 | HUD → PTT → Lock. |
| 4 | Slide up to latch. Slide back down to finish. A double tap is another lock entry. |
| 5 | Continue listening across pointer release and end the same session once. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Require an active recording from the matching input source. |
| 8 | The client retains the lock kind and original pointer center for this capture only. |
| 9 | Slide lock keeps capture active. Returning through its origin calls endPTT. |
| 10 | Clear lock state on completion, cancellation or capture failure. |
| 11 | Lock is above the starting point. Agent is to its left. |
| 12 | The second tap must follow the brief first tap within 350 ms. Check a late second press. |
| 13 | For Agent mode see AG-03. A lock alone does not select a destination. |
| 14 | An unrelated trigger release cannot complete a pointer slide lock. |
| 15 | During recognition keep the PTT label and distinguish the double ring. |
| 16 | Check a silent lock and release creates no work. |
| 17 | The gesture needs no network connection. |
| 18 | A failed capture must not display a successful recording lock. |
| 19 | Under edit focus retain the original field even while the pointer moves. |
| 20 | Moving away must not scroll the underlying conversation. |
| 21 | Use Escape to cancel the active capture. |
| 22 | Double-tap L2. Verify controller removal cancels active listening. |
| 23 | Release on the upper target, pick up the locked circle, then drag down to the origin. |
| 24 | Outside editing only the final recognized command may navigate. |
| 25 | Test 390 × 844 and 1280 × 900, then a reduced viewport and rail changes. |
| 26 | Check both label and ring contrast against the active pane. |
| 27 | TestPTTLockTransitions, TestSlideLockSurvivesReleaseUntilDraggedHome and TestControllerLossCancelsPTTWithoutSubmission. |
| 28 | V19 · Shell and speech. [Packaged slide locking](../../journal/2026-12-25.md#packaged-drag-and-voice-input) passed with X pointer events. Check physical touch and gamepad timing. |

## SH-02.dictation · Focused text dictation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-02.dictation r1. |
| 2 | PTT with insertion in the focused text editor. |
| 3 | HUD → editable field → PTT. |
| 4 | Start with the caret or selection inside the field. Finish in the same editor. |
| 5 | Replace the provisional range exactly once and preserve the surrounding text. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Capture a valid editing target before the first preview arrives. |
| 8 | The active field owns the selection and baseline text. Only an accepted edit updates the draft. |
| 9 | Revisions replace the original range. The final result commits one edit. |
| 10 | Cancel when focus or text ownership changes. Discard stale partial results. |
| 11 | Keep the caret, selection and surrounding lines visible. |
| 12 | A focused command search field also accepts dictation exclusively. |
| 13 | Check the Android system editor separately from canvas focus. |
| 14 | Verify a selected Unicode range, an empty result and a revised final result. |
| 15 | Display provisional words without firing the final change callback repeatedly. |
| 16 | An empty final result can retain the last visible partial after stopping. |
| 17 | Dictation can operate locally without a worker. |
| 18 | Discard a cancelled active recording. Check preservation after recording has already stopped. |
| 19 | Insert at the exact caret. Check adjacent whitespace and Undo as one edit. |
| 20 | Keep the caret visible through wrapping and a layout rebuild. |
| 21 | Verify arrow and selection keys remain with the editor. Manual typing can interrupt capture. |
| 22 | Check focus restoration after trigger release, disconnect and Back. |
| 23 | Tapping another caret location must not apply the previous provisional text there. |
| 24 | A command-shaped phrase belongs to the field and cannot activate a catalog result. |
| 25 | Cover single-line search and multiline chat with the keyboard open. |
| 26 | Keep captured content out of logs. Verify selection and focus cues without color alone. |
| 27 | TestGlobalLockAndInlineRevisions, TestSingleLineDictationReplacesPartialAtCaret and TestStopPreservesVisiblePrompt. |
| 28 | V19 · Shell and speech. [Packaged focused input](../../journal/2026-12-25.md#packaged-drag-and-voice-input) used exact insertion without an automatic space. Verify Android composition separately. |

## SH-02.clarification · Clarifying a command

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-02.clarification r1. |
| 2 | Multiple destinations match, Did you mean, or a no-match notice. |
| 3 | HUD → ambiguous or unavailable command → clarification. |
| 4 | Enter from voice or the command browser. Cancel returns to the prior context. |
| 5 | Require a deliberate choice before opening an ambiguous or suggested destination. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Only currently visible and permitted addresses are eligible. |
| 8 | The action screen retains the choices. Resolve the selected address against the current provider. |
| 9 | Selection invokes one existing handler. Dismissal invokes none. |
| 10 | Reject a stale choice after discovery, policy or registration changes. |
| 11 | Display numbered choices with enough path context to distinguish duplicate names. |
| 12 | No automatic opening for a near match. Keep Cancel available. |
| 13 | Use the centered choice dialog. Dismissing it must consume the outside tap. |
| 14 | Accept a listed number or a unique matching name or path. Prompt again on unresolved input. |
| 15 | While the project catalog loads, show the check-in-progress notice. |
| 16 | An empty set permits another command or cancellation. |
| 17 | Retry after refreshing the relevant catalog. Preserve the current tab on failure. |
| 18 | A withdrawn target cannot be opened by its old address. |
| 19 | Restore the browser query when returning from its child notice. |
| 20 | Keep the active row visible as choices scroll. |
| 21 | Use Tab and directional focus within the choice surface. Verify Escape. |
| 22 | Check D-pad movement, confirm and Back before activating another command. |
| 23 | Tap outside the panel and check the covered control is untouched. |
| 24 | Say a choice number or cancel. Stop optional spoken choices on dismissal. |
| 25 | Check centered two-thirds bounds and overflow at narrow and wide sizes. |
| 26 | Keep private names out of diagnostics. Verify spoken choices follow the setting. |
| 27 | TestVoiceChoiceKeepsProjectContext, TestActionBrowserAndExclusiveDictation and TestDiscoveredHostNavigationExpires. |
| 28 | V19 · Shell and speech. Require physical spoken choice, outside-tap and screen reader comparison. |

## SH-02.browser · Available commands

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-02.browser r1. |
| 2 | Voice Commands → Browse available commands, with Back to Settings. |
| 3 | Settings → Voice Commands → full-screen browser. |
| 4 | Open from the card or ask What can I say outside editing. Back returns to Settings. |
| 5 | Find an available destination by name or path and invoke its existing handler. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Require an active display. Resolve feature eligibility from the same state as the control. |
| 8 | The current client action catalog supplies operation, kind, owner and target. |
| 9 | Typing changes the filter. Explicit activation resolves the address again. |
| 10 | Refresh after registration or selection changes. Discard unavailable addresses. |
| 11 | Show the search field and matching paths. Distinguish duplicate names. |
| 12 | Check navigation, disabled features and operations requiring separate confirmation. |
| 13 | An unavailable result can open a notice. Back should restore the previous query. |
| 14 | Check exact, ambiguous, near and absent queries against the same visible catalog. |
| 15 | A catalog still loading must not trigger a guessed command. |
| 16 | Check an empty search and a query with no result. |
| 17 | An offline worker cannot establish current execution eligibility. |
| 18 | Verify a removed project cannot be opened through an older result. |
| 19 | Keep the search editable. Preserve the query across a child notice. |
| 20 | Test scrolling past one screen and changing the filter while scrolled. |
| 21 | Back is the first focus target. Use Tab and Shift+Tab to traverse search and rows. |
| 22 | Use the D-pad outside editing. Back exits the input before leaving the page. |
| 23 | Tap a result, scroll a list and dismiss the keyboard without a second activation. |
| 24 | In the search field, spoken input edits the filter. Outside editing, Help opens the directory. |
| 25 | Use full-screen bounds on phone and desktop. Verify focus at large font settings. |
| 26 | Read distinct paths with the accessibility service. Do not log search text or private results. |
| 27 | TestActionBrowserAndExclusiveDictation, TestCatalogFollowsRegistrations and TestGameAndTabSpokenNames. |
| 28 | V19 · Shell and speech. [Pixel search and return](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) passed. Verify dynamic authorized targets separately. |

## AG-03.drag · Drag to Global Planning

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-03.drag r1. |
| 2 | PTT with Agent on the left and Lock above. |
| 3 | HUD → PTT → Global Planning Agent. |
| 4 | Press the resting control and move left into Agent. Enter Prompt. |
| 5 | Route a held utterance into the intended planning conversation. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | An active pointer capture must belong to this control. Verify the originating view before navigation. |
| 8 | The GUI owns the pointer, capture and selected planning session. |
| 9 | enterPlanningVoice opens a new draft from other destinations or continues the current conversation. |
| 10 | Clear an action overlay and focus the planning editor. Rebind the recording to that editor. |
| 11 | Keep the original target positions across the tab change. |
| 12 | Only a leftward drag into the target starts Agent mode. Compare an upward drag. |
| 13 | A native dialog can hand the active recording to the HUD. |
| 14 | Check diagonal and incomplete drags. Do not open a second session on the same drag. |
| 15 | Display the active capture and editor after the transition. |
| 16 | The destination may contain an empty draft or an existing session. |
| 17 | A missing worker does not block local draft entry. |
| 18 | Microphone failure must not produce a dispatched prompt. Check denied permission separately. |
| 19 | Preserve the existing conversation draft when already inside its chat. |
| 20 | Leave the original page scroll unchanged by the captured drag. |
| 21 | Keyboard users can select the planning tab and focus the prompt. |
| 22 | Controller users navigate to the same editor before using L2. |
| 23 | Track only the original touch or mouse button. Release does not itself end the slide lock. |
| 24 | The planning prompt takes dictation even for words that name a destination. |
| 25 | Verify the gesture after a rail change and at phone keyboard height. |
| 26 | Describe the Agent target and active ring. Keep drafts private. |
| 27 | TestDragIntoGlobalDraft, TestGlobalLockAndInlineRevisions and TestPlanningVoiceStagesOnly. |
| 28 | V20 · Global Planning and speech. [Linux pointer entry](../../journal/2026-12-25.md#packaged-drag-and-voice-input) passed. Android native handoff remains separate. |

## AG-03.lock · Agent listening lock

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-03.lock r1. |
| 2 | PTT stays at the Agent position with an active double ring. |
| 3 | Global Planning Agent → Prompt → locked PTT. |
| 4 | Release after dragging left. Grasp the active circle and slide back right to finish. |
| 5 | Keep one recording active while the user is hands-free. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Require a successful left lock and the same capture context. |
| 8 | pttLock stores the origin, source, global flag and slide state. |
| 9 | Releasing after entry retains the session. Returning through the origin finishes it once. |
| 10 | Verify cancellation resets capture and a new press does not reuse the previous audio. |
| 11 | The circle is offset left from its original rest position during capture. |
| 12 | A regular upper lock uses a downward return. Test the two directions independently. |
| 13 | No additional confirmation window is expected on an authorized local microphone. |
| 14 | Check press without motion and release without crossing back. |
| 15 | Observe the locked ring throughout partial recognition. |
| 16 | A silent session can end with an empty prompt. |
| 17 | The visual lock must not depend on a worker connection. |
| 18 | Check permission revocation, capture failure and application focus loss. |
| 19 | Keep Prompt focused for continuing transcription. Manual entry should not take stale results. |
| 20 | Verify no scrolling or divider drag occurs while locked. |
| 21 | Escape cancels capture. Verify typing can resume afterward. |
| 22 | L2 release from another input source must not end the pointer lock. |
| 23 | Drag back right on the original target, including after the pane layout changes. |
| 24 | Only recognized text goes to the editor. The locked control has no automatic Send action. |
| 25 | Check original and current button positions on narrow split and wide three-pane layouts. |
| 26 | Verify the visual ring and label remain clear of the edit and submit targets. |
| 27 | TestGlobalLockAndInlineRevisions, TestSlideLockSurvivesReleaseUntilDraggedHome and TestPTTLockTransitions. |
| 28 | V20 · Global Planning and speech. [Linux dual layout](../../journal/2026-12-25.md#packaged-drag-and-voice-input) showed the lock. Touch arbitration over the narrow composer needs hardware proof. |

## AG-03.listen · Planning speech preview

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-03.listen r1. |
| 2 | Prompt receives provisional words while PTT is active. |
| 3 | Global Planning Agent → Prompt → dictation. |
| 4 | Start from Agent mode or focus the editor for ordinary dictation. |
| 5 | Show provisional speech in the intended draft without duplicate insertion. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Require an active recording and unchanged editor ownership. |
| 8 | The local speech Session provides the latest partial result. The editor owns its baseline and selection. |
| 9 | Replace the provisional range during recognition. Do not enqueue a turn from a partial. |
| 10 | Stop consuming old results when switching editors or changing the selection manually. |
| 11 | Show recognized text inline while retaining the original surrounding text. |
| 12 | The recording is distinct from model progress and answer previews. |
| 13 | When a native recording enters the HUD, verify the prompt acquires its editing target. |
| 14 | Check revised, repeated, empty and multiline recognition results. |
| 15 | A decoder may continue finishing after the pointer returns home. |
| 16 | No recognized words must not submit an existing draft. |
| 17 | Local editing is available without the inference pool. |
| 18 | If capture is unavailable, verify the hint and absence of any recording side effect. |
| 19 | Preserve unselected text. Verify undo after finalization and the original range after cancellation. |
| 20 | Keep the active insertion position visible as line wrapping changes. |
| 21 | Test the caret, selection and keyboard ownership before and after press. |
| 22 | Release L2 while editing to finish focused dictation. Test cancellation on device loss. |
| 23 | Changing the caret must not insert a late revision into the new range. |
| 24 | Command-shaped phrases stay inside the focused editor. |
| 25 | Check narrow text wrapping, Android keyboard visibility and large type. |
| 26 | Do not retain intermediate speech or draft text in logs. |
| 27 | TestGlobalLockAndInlineRevisions, TestStopPreservesVisiblePrompt and TestStopThenFocusLossKeepsPrompt. |
| 28 | V20 · Global Planning and speech. [Local synthetic input](../../journal/2026-12-25.md#packaged-drag-and-voice-input) verified final text. Verify partial display timing and physical microphone separately. |

## AG-03.stage · Finish into a draft

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-03.stage r1. |
| 2 | Prompt and the current Send or Steer control. |
| 3 | Global Planning Agent → Prompt → finish. |
| 4 | Slide right from Agent lock. Remain in the selected conversation. |
| 5 | Produce one editable result with zero automatic posts and zero steering calls. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Retain the same focused field until the final result. Test with and without a pending turn. |
| 8 | The editor owns the final draft. No owner receipt is expected at this point. |
| 9 | completeInline commits the final edit. It cannot call submitPlanning. |
| 10 | Finalization clears the canvas capture and lock. Additional polls must be inert. |
| 11 | Keep the recognized text in Prompt above the model and context controls. |
| 12 | Show Send or Steer only according to the current conversation state. |
| 13 | No submission dialog is needed to finish dictation. |
| 14 | Review the draft, session and pending state before any subsequent action. |
| 15 | Keep the last visible words while recognition finishes. |
| 16 | An empty final can retain an accepted partial. Silence must not send preexisting text. |
| 17 | A ready model and an unavailable model must both leave the result editable. |
| 18 | Restoring access cannot turn an unsubmitted draft into queued work. |
| 19 | Preserve prior text at the exact caret and check one-step Undo. |
| 20 | Keep the staged text in view across narrow and wide layout changes. |
| 21 | Allow manual correction. Shift+Enter inserts a newline. |
| 22 | After releasing a trigger, check focus before using a directional action. |
| 23 | Returning the circle over a composer button must not click through. |
| 24 | Spoken names in this field are text, even when matching a known command. |
| 25 | Compare phone and desktop editors with a ready model and with a queued turn. |
| 26 | Check the enabled label without exposing the staged text in diagnostics. |
| 27 | TestPlanningVoiceStagesOnly, TestStopPreservesVisiblePrompt and TestGlobalLockAndInlineRevisions. |
| 28 | V20 · Global Planning and speech. [Ready model regression](../../journal/2026-12-25.md#ag-03-staging-with-a-ready-model) uses synthetic outcomes. Verify mobile handoff separately. |

## AG-03.submit · Explicit planning submission

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-03.submit r1. |
| 2 | Send for a new turn or Steer for nonblank guidance on a pending turn. |
| 3 | Global Planning Agent → edited draft → composer action. |
| 4 | Review the draft and activate the current action. Stay in that session. |
| 5 | Issue one intended operation on the current session after deliberate input. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Require an eligible session, available control and sufficient context. A new turn needs a ready model. |
| 8 | The signed-in device records global-post. Pending guidance targets the exact current turn. |
| 9 | Send generates a turn ID. Steer uses ControlChat with a separate guidance ID. |
| 10 | Reconcile the committed session and pending row. Do not infer completion from cleared text. |
| 11 | Compare prompt, button, context usage, pending row and committed transcript. |
| 12 | A blank draft on a pending turn offers Stop. Verify the label immediately before activation. |
| 13 | Model and context choices must return without submitting the draft. |
| 14 | Do not send when the context limit is exceeded. Verify a change in pending state. |
| 15 | Disable duplicate action during pending control delivery. |
| 16 | An empty prompt cannot start a turn. |
| 17 | Reconcile a saved request using its original ID after a lost acknowledgement. |
| 18 | On locked planning storage verify the notice and preserve the draft. |
| 19 | After a successful post clear that draft. Guidance acknowledgement must preserve newer edits. |
| 20 | Follow pending progress without forcing a reader away from an earlier answer. |
| 21 | Enter submits and Shift+Enter adds a line break. Verify both after dictation. |
| 22 | Check intentional activation with focus on the correct current action. |
| 23 | A release from PTT never substitutes for a button press. |
| 24 | Outside editing, resolve the chat-composer action again. Text entered through PTT remains editable. |
| 25 | Check button position next to the editor at both widths, including the small keyboard layout. |
| 26 | Keep all submitted content out of logs and check the action label through accessibility. |
| 27 | TestPlanningVoiceStagesOnly and TestChatComposerPendingControlsAndContext. |
| 28 | V20 · Global Planning and speech. [Recorded post and steering calls](../../journal/2026-12-25.md#ag-03-staging-with-a-ready-model) passed on a test store. Check live provider receipts separately. |

## AG-03.cancel · Cancel planning dictation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-03.cancel r1. |
| 2 | Escape or cancellation of the active capture. |
| 3 | Global Planning Agent → active recording → cancel. |
| 4 | Cancel before finishing. Remain in the current view unless navigation itself interrupted the recording. |
| 5 | Prevent any late submission, navigation or change to another editor. |
| 6 | Check the Linux canvas and Android HUD separately. Native prompts own their active input. |
| 7 | Cancellation acts on the current recording and original editing range. |
| 8 | The client owns the speech handle, lock and provisional edit. |
| 9 | CancelVoiceCapture and the local capture cancel operation discard outstanding recognition. |
| 10 | Clear the active handle and lock. Recheck focus before the next utterance. |
| 11 | Restore the idle PTT state and the prior selection for an active cancelled edit. |
| 12 | Keep cancellation distinct from Stop on a pending inference turn. |
| 13 | Verify Android native dialog cancellation independently of the canvas. |
| 14 | Check cancellation before partial text, after a partial and after an explicit finish. |
| 15 | Verify an interrupt while the decoder finishes cannot deliver twice. |
| 16 | Cancelling silence must not change the draft. |
| 17 | No worker is required to cancel local speech. |
| 18 | Check device loss, focus change and denied permission without activating the old command. |
| 19 | A stopped visible prompt may be retained. Cancelling before stop restores the original selection. |
| 20 | Ensure a cancelled gesture does not activate a row under the pointer. |
| 21 | Escape during recording should cancel recognition. Verify the resulting navigation focus. |
| 22 | Controller removal should cancel a held L2 recording. |
| 23 | Test cancelled touch, mouse focus loss and a new pointer after cancellation. |
| 24 | A discarded command cannot open a named destination or make a selection. |
| 25 | Check narrow and wide views with the keyboard visible and dismissed. |
| 26 | Use local synthetic speech only in automated captures. Check visible idle state and ring. |
| 27 | TestControllerLossCancelsPTTWithoutSubmission, TestStopThenFocusLossKeepsPrompt and TestGlobalLockAndInlineRevisions. |
| 28 | V20 · Global Planning and speech. [Escape during a packaged command](../../journal/2026-12-25.md#packaged-drag-and-voice-input) stayed on Projects. Verify physical agent cancellation. |

## PR-15.input · Edit a workspace shell command

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-15.input r1. |
| 2 | Terminal input, Send line and Send text without Enter. |
| 3 | Projects → checkout → Terminal → session. |
| 4 | Open a running session. Back returns to its list. |
| 5 | Send only the proposed bytes to the displayed session. |
| 6 | A Linux host runs the shell. Verify both the Linux and Android clients with that same host. |
| 7 | Require view and control, with the current device holding the shell. |
| 8 | A local draft belongs to one shell. The owner supplies its screen and state. |
| 9 | terminal-input addresses the session. Send line adds CR. The other send adds nothing. |
| 10 | The acknowledgment clears matching input. A passive screen update must leave the draft alone. |
| 11 | Place multiline input after the transcript and before the key controls. |
| 12 | Enter, Tab, Escape, Interrupt and direction keys send their own sequences. |
| 13 | Check Android editor acceptance and cancellation separately from the HUD buttons. |
| 14 | Check the 4096 byte limit including any appended CR. Reject oversized input without truncation. |
| 15 | While a request is outstanding a second activation must send nothing. |
| 16 | An empty Send line sends one carriage return. It must never fall back to chat text. |
| 17 | After lost acknowledgment use Refresh screen to inspect the effect before deciding whether to resend. |
| 18 | Control denial allows a fresh read. Losing view removes the terminal draft and output. |
| 19 | Never include unsaved editor text, revision or thread in shell requests. Verify the chat draft independently. |
| 20 | This is an editor. Scroll its text without arming a pull refresh. |
| 21 | Check typed newline, terminal Enter and local Tab traversal separately. |
| 22 | Move from editor to Send line and use A. Back must not send shell Escape. |
| 23 | Paste into the field, check the caret and activate Send separately. |
| 24 | Dictate into the focused field. Send line is a task, never an automatic navigation match. |
| 25 | Check all three visible input rows and the send controls above a narrow keyboard. |
| 26 | Redact commands and screen text. Check that both send options have distinct spoken labels. |
| 27 | TestWorkspaceTerminalIsolation, TestWorkspaceTerminalTarget and TestVisibleWorkspaceWithdrawal. |
| 28 | V20 · Workspace and terminal maintainers. [Draft and shell checks](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts). Verify native paste and keyboard dismissal during a live handoff. |

## PR-15.resize · Set the shell dimensions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-15.resize r1. |
| 2 | 40x20, 80x24 and 120x40. |
| 3 | Projects → checkout → Terminal → running session. |
| 4 | Select a size in the live controls. Keep the same session open. |
| 5 | Set columns and rows on the selected process. |
| 6 | A Linux host runs the shell. Verify both the Linux and Android clients with that same host. |
| 7 | Require current terminal control on this device. |
| 8 | The owner applies the pseudo-terminal dimensions and returns its screen. |
| 9 | terminal-resize carries the size literal and selected session ID. |
| 10 | Compare the next redraw with an independent size query in a disposable shell. |
| 11 | Widths precede heights in the labels. A shell reporting rows first should give 20 then 40 for 40x20. |
| 12 | Offer three actions while live. No automatic size selection on rotation. |
| 13 | A size button acts directly. No extra editor or menu is required. |
| 14 | Test unsupported and out-of-range dimensions at the host. |
| 15 | Suppress duplicate activation during resize and observe the resulting redraw. |
| 16 | A blank screen is possible after resize. Check state before drawing conclusions. |
| 17 | On connection loss reattach and read actual dimensions before any new resize. |
| 18 | Test a previous controller after takeover. An ended shell has no size buttons. |
| 19 | Keep the current command draft and avoid carrying any earlier input into the resize. |
| 20 | Keep the transcript scrollable independently of the size controls. |
| 21 | Tab through the presets. Enter on the focused size must send no CR. |
| 22 | Check D-pad focus through all three sizes and A on the middle one. |
| 23 | Tap once and verify one resize. Test a scroll gesture across the row. |
| 24 | Resolve the exact task against the current session. A size phrase in the editor is text. |
| 25 | Compare a wide terminal in a narrow viewport with a 40-column screen on desktop. |
| 26 | Expose the units to assistive technology. Report failures without copying terminal text. |
| 27 | TestWorkspaceTerminalIsolation checks all three requests. TestIsolatedSession exercises a host resize. |
| 28 | V20 · Workspace and terminal maintainers. [Draft and shell checks](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts). Check real device rotation, output reflow and remote confirmation for each preset. |

## PR-15.history · Read a retained shell page

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-15.history r1. |
| 2 | Retained output and Older output. |
| 3 | Projects → checkout → Terminal → session → Retained output. |
| 4 | Open history from a running or ended session. Back requests the current screen. |
| 5 | Read earlier text without writing to the process. |
| 6 | A Linux host runs the shell. Verify both the Linux and Android clients with that same host. |
| 7 | The owner requires terminal-view even for an ended shell. |
| 8 | The owner supplies one page of retained bytes and a continuation cursor. |
| 9 | terminal-history uses the run ID and optional page cursor. Never send terminal input. |
| 10 | Suspend the current-screen watch while reading. On return fetch terminal-screen. |
| 11 | Preserve literal rows, Unicode and tabs. Check boundaries at 4 KiB pages and the 8 MiB retention limit. |
| 12 | Offer Older output only with a cursor. No control takeover or live key buttons here. |
| 13 | Older output changes the page within history. |
| 14 | Reject a delayed Older output activation after a cursor or session change. |
| 15 | Repeated activation while paging must not skip a page. |
| 16 | An empty page without a cursor has no continuation control. |
| 17 | If the cursor has expired, reopen from the current screen without replaying input. |
| 18 | On denied history read release the displayed output, clipboard target and shell draft. |
| 19 | A normal round trip preserves the unsent shell draft separately from chat. |
| 20 | Preserve selection and reading position during layout changes. No pull refresh. |
| 21 | Check Copy selection and traversal to Older output without typing into the shell. |
| 22 | Check reading scroll and D-pad focus. Back restores the live or ended screen. |
| 23 | Long press selects text. Scrolling must not copy, paste or change tabs. |
| 24 | Older output is a cursor-bound task. Recheck its address after the page changes. |
| 25 | Verify wrapped lines in portrait and full rows on desktop. |
| 26 | Check text access to off-screen lines and keep retained bytes out of diagnostics. |
| 27 | TestWorkspaceTerminalIsolation, TestTerminalHistoryBoundaries, TestTerminalHistoryLimits and TestProjectTerminalClipboardViews. |
| 28 | V20 · Workspace and terminal maintainers. [Draft and shell checks](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts). Verify hardware selection across paging and owner reconnection. |

## PR-15.attach · Reopen a workspace shell

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-15.attach r1. |
| 2 | Terminal, session ID followed by Running or Ended, More sessions and Refresh screen. |
| 3 | Projects → checkout → Terminal → session. |
| 4 | Choose a session row. Back returns to the list without ending the shell. |
| 5 | Recover the selected screen on the owning node without starting another shell. |
| 6 | A Linux host runs the shell. Verify both the Linux and Android clients with that same host. |
| 7 | The owner checks the caller, project, terminal-view and access to the session. |
| 8 | Compare the owner list snapshot with a fresh screen for the selected ID. |
| 9 | terminal-list pages the directory. terminal-screen reads a specific run. |
| 10 | A foreground worker session has a bounded screen watch. Changing session or losing focus cancels it. |
| 11 | Display the session identifier and state together. Keep the session list distinct from history pages. |
| 12 | More sessions requires a list cursor. Refresh screen reuses the selected session. |
| 13 | Select the row to enter current output. Retained output opens a separate view. |
| 14 | Reject callbacks after the checkout, mode or list cursor changes. |
| 15 | Coalesce bursts into one pending screen. Check a delayed read during withdrawal. |
| 16 | Distinguish no sessions from isolation unavailable and from a blank running shell. |
| 17 | After service restart check the retained ended screen. Do not start a replacement implicitly. |
| 18 | On withdrawn view return to the list and remove old output before processing a delayed reply. |
| 19 | Reopening the same session preserves a draft. Selecting a different one resets terminal input. |
| 20 | List pages use More sessions. Do not treat output as a directory refresh gesture. |
| 21 | Tab to a session and press Enter to open it without sending a key. |
| 22 | Check focus on return and Back from live output. A selects only the focused row. |
| 23 | Scroll a long session list and select the intended row by its full ID. |
| 24 | Recheck the selected session before invoking Refresh screen from the directory. |
| 25 | Check that long IDs and states remain distinguishable at both widths. |
| 26 | Use synthetic IDs in evidence. Provide a readable end state independent of color. |
| 27 | TestMeshTerminalFanout, TestMeshTerminalResume and TestVisibleWorkspaceWithdrawal. |
| 28 | V20 · Workspace and terminal maintainers. [Draft and shell checks](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts). Check the same selected shell after a physical route change. |

## PR-15.takeover · Transfer terminal control

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-15.takeover r1. |
| 2 | Take control and Confirm Take control. |
| 3 | Projects → checkout → Terminal → live session. |
| 4 | Activate Take control and inspect the confirmation on the same page. |
| 5 | Move input authority to this device while keeping the same process. |
| 6 | A Linux host runs the shell. Verify both the Linux and Android clients with that same host. |
| 7 | Require terminal-view and terminal-control for the requesting actor. |
| 8 | The terminal owner retains one controlling device. Verify it with an authorized write from each device. |
| 9 | Only the confirmation sends terminal-take for the displayed session. |
| 10 | Re-read the screen after takeover. Test the former controller immediately. |
| 11 | Show the confirmation where the initial task was offered. |
| 12 | A live session exposes the task. The first activation arms a session-specific token. |
| 13 | There is no separate confirmation window. Back leaves the current page. |
| 14 | Repeated clicks on the original button cannot confirm. Switch targets and test the old confirmation. |
| 15 | Ignore confirmation while another workspace operation is pending. |
| 16 | A missing run ID gives no control task. |
| 17 | After a lost reply establish which device controls the shell before sending input. |
| 18 | Control denial must leave permitted viewing possible. Revoking view closes the session page. |
| 19 | Do not send either device’s staged input as part of takeover. |
| 20 | A list or history page cannot claim control. |
| 21 | Move focus to the confirmation and activate it separately. |
| 22 | Check controller A twice with a redraw between activations and B before confirmation. |
| 23 | Compare rapid double tap on the old control with a deliberate second press. |
| 24 | Resolve the confirmation task against the current project, run, state and token. |
| 25 | Verify that the confirmation fits next to other session actions at large font sizes. |
| 26 | Check that the selected shell and consequence are identifiable before confirmation. |
| 27 | TestIsolatedSession checks viewer refusal then transfer. TestWorkspaceTerminalTarget exercises the shared confirmation guard for End session. |
| 28 | V20 · Workspace and terminal maintainers. [Draft and shell checks](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts). Observe takeover and loss of control on separate physical devices. |

## PR-15.stop · End a workspace shell

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-15.stop r1. |
| 2 | End session and Confirm End session. |
| 3 | Projects → checkout → Terminal → live session. |
| 4 | Choose End session. Back before confirming must leave the process running. |
| 5 | End the selected process and preserve its readable output. |
| 6 | A Linux host runs the shell. Verify both the Linux and Android clients with that same host. |
| 7 | Require control permission and ownership of the current input lease. |
| 8 | The host process state is authoritative. A request acknowledgment can precede exit. |
| 9 | Only Confirm End session sends terminal-stop with the selected run ID. |
| 10 | Wait for Ended or refresh the current screen. Verify the process is gone. |
| 11 | Keep the ended output available alongside Retained output and Refresh screen. |
| 12 | Remove draft entry, key, resize and destructive controls on Ended. |
| 13 | Confirmation replaces the initial task on the same page. |
| 14 | Reject the previous confirmation after selecting a different session or changing state. |
| 15 | Test a second press while waiting for the terminal owner. |
| 16 | An ended screen with no retained text must still identify its state. |
| 17 | A disconnection is not evidence of termination. Reopen the same ID and check. |
| 18 | Verify denial from a viewer. Clear protected output if view is lost. |
| 19 | Do not send the input draft during shutdown or reuse it in another shell. |
| 20 | Check that history remains pageable after the process ends. |
| 21 | Separate keyboard activation of End session from the Interrupt task. |
| 22 | Check D-pad navigation around Take control. Back must not terminate the shell. |
| 23 | The original button cannot confirm by receiving a second deferred tap. |
| 24 | Both stages are tasks. Navigation cannot end a session. |
| 25 | Verify visible confirmation and ended state in a short portrait viewport and on desktop. |
| 26 | Announce the process state in text. Do not include output in the confirmation. |
| 27 | TestWorkspaceTerminalTarget checks stale and matching confirmations. TestIsolatedSession waits for Ended. |
| 28 | V20 · Workspace and terminal maintainers. [Draft and shell checks](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts). Check termination during route loss with both devices observing. |

## PR-06.chat · Chat in the selected checkout

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-06.chat r1. |
| 2 | Chat 💬. Verify the visible label precedes the icon and the accessible name omits the code point. |
| 3 | Projects → selected checkout → Chat. |
| 4 | Enter via Chat or its project action. Back from the composer opens session history. |
| 5 | Resume unsent text or an attached run on the same checkout. Allow a deliberate fresh start. |
| 6 | Check the Android and Linux Projects HUD with local and worker registrations. |
| 7 | Check project and chat access again before reading a saved conversation or posting. |
| 8 | The draft is local. The owner supplies saved turns by checkout and thread ID. |
| 9 | A new draft allocates an ID without posting. Returning to saved work reads chat or agent-chat. |
| 10 | Refresh a saved conversation on return. Reject a late reply for a different project. |
| 11 | Back precedes Chat, Files, Editor, Terminal and Tasks. Check the selected background and eight-pixel grid spacing. |
| 12 | Check Message, model controls and the applicable send action. |
| 13 | Verify the history index and explicit New conversation separately. |
| 14 | Select two identically titled sessions and verify their IDs before any edit. |
| 15 | Check that pending workspace work prevents a second tab request and that the result names the selected checkout. |
| 16 | A fresh composer has neither previous text nor a selected run. |
| 17 | Keep unsent text across a failed history read. Check the original receipt before retrying a post. |
| 18 | After withdrawal remove protected titles, transcript and attachment choices. |
| 19 | Compare text-only, attachment-only and combined cases after visiting Terminal. |
| 20 | Keep older-session paging separate from conversation following and draft focus. |
| 21 | Tab into Message and ensure typing stays in the composer. Test Shift+Enter before submission. |
| 22 | Use D-pad movement to cross row breaks, A to open Chat and Back to leave its child page. |
| 23 | Tap both label and icon. A drag through the gutter must not activate a neighbor. |
| 24 | Compare Chat for the selected project with its workspace catalog target chat. Disambiguate duplicate names by path. |
| 25 | Test the 44-pixel minimum at 390 and 1280 pixels and the wrapped toolbar above the keyboard. |
| 26 | Read the host and checkout before activation. Test the selected state and focus without relying on color. |
| 27 | TestWorkspaceChatReturn, TestProjectChatViewport and TestOwnerTitleAndCatalogNavigation. |
| 28 | V20 · Workspace maintainers. [Return checks](../../journal/2026-12-25.md#chat-return-from-terminal). Repeat on Android with an active IME. |

## PR-06.files · Files in the selected checkout

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-06.files r1. |
| 2 | Files 📁. Verify the visible label precedes the icon and the accessible name omits the code point. |
| 3 | Projects → selected checkout → Files. |
| 4 | Open the current directory. Back from a nested folder moves up one level. |
| 5 | Navigate the selected owner’s tree without crossing the root. |
| 6 | Check the Android and Linux Projects HUD with local and worker registrations. |
| 7 | Require discovery and read access. Evaluate mutation permission separately. |
| 8 | Use the directory snapshot for the current project and relative path. |
| 9 | list reads a page. next-directory continues the listing using its cursor. |
| 10 | Keep one foreground worker watch. Invalidate only the displayed directory and cancel it on exit. |
| 11 | Back precedes Chat, Files, Editor, Terminal and Tasks. Check the selected background and eight-pixel grid spacing. |
| 12 | Check folder rows, file rows and Folder options. Local Changes has its own route. |
| 13 | Opening a file leads to Editor. A subfolder replaces the current listing. |
| 14 | Reject stale directory responses after a new selection. Check path boundaries at the owner. |
| 15 | Check that pending workspace work prevents a second tab request and that the result names the selected checkout. |
| 16 | Differentiate an empty folder from an unreadable one and a partial page. |
| 17 | Retry from the same owner and path. Never label another folder’s rows as current. |
| 18 | Remove entries and protected editor state on loss of read access. |
| 19 | Verify unsaved document and conversation state independently of a directory refresh. |
| 20 | Check pull at the top, directory paging and return to the selected row. |
| 21 | Activate a folder with Enter and return to its parent without activating a file. |
| 22 | Use D-pad movement to cross row breaks, A to open Files and Back to leave its child page. |
| 23 | Tap both label and icon. A drag through the gutter must not activate a neighbor. |
| 24 | Compare Files for the selected project with its workspace catalog target files. Disambiguate duplicate names by path. |
| 25 | Test the 44-pixel minimum at 390 and 1280 pixels and the wrapped toolbar above the keyboard. |
| 26 | Read the host and checkout before activation. Test the selected state and focus without relying on color. |
| 27 | TestFailedFolderReplacesPreviousListing, TestVisibleWorkspaceWithdrawal and TestDirectoryItemsIncludeDirectChangesAndMissingSubtrees. |
| 28 | V20 · Workspace maintainers. Check physical selection and scrolling while a second console changes the directory. |

## PR-06.editor · Editor in the selected checkout

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-06.editor r1. |
| 2 | Editor ✏️. Verify the visible label precedes the icon and the accessible name omits the code point. |
| 3 | Projects → selected checkout → Editor. |
| 4 | Select a file in Files or return to the active file through Editor. |
| 5 | View the selected revision and preserve the in-progress edit. |
| 6 | Check the Android and Linux Projects HUD with local and worker registrations. |
| 7 | Reading and editing are separate grants. A read-only member can still select text. |
| 8 | The owner supplies the file and base revision. The editor retains its own document surface. |
| 9 | Returning through Editor with a path and base reopens the file view. Saving requires explicit activation. |
| 10 | Compare the current revision on save and after a concurrent owner update. |
| 11 | Back precedes Chat, Files, Editor, Terminal and Tasks. Check the selected background and eight-pixel grid spacing. |
| 12 | Expose Edit only when permitted. Check selection in both read and edit modes. |
| 13 | Exercise Save, compare and conflict recovery on the document page. |
| 14 | Validate file identity and expected revision before replacing any bytes. |
| 15 | Check that pending workspace work prevents a second tab request and that the result names the selected checkout. |
| 16 | Without a selected file prompt the user to open one in Files. |
| 17 | Keep a recoverable draft after transient failure. Check the saved revision before retrying. |
| 18 | Losing write access prevents saving. Apply read withdrawal separately. |
| 19 | Return after visiting Terminal with the same text. Shell requests must exclude the file. |
| 20 | Scroll the document without triggering directory refresh. |
| 21 | Verify caret, selection, undo and IME cancellation when switching tabs. |
| 22 | Use D-pad movement to cross row breaks, A to open Editor and Back to leave its child page. |
| 23 | Tap both label and icon. A drag through the gutter must not activate a neighbor. |
| 24 | Compare Editor for the selected project with its workspace catalog target editor. Disambiguate duplicate names by path. |
| 25 | Test the 44-pixel minimum at 390 and 1280 pixels and the wrapped toolbar above the keyboard. |
| 26 | Read the host and checkout before activation. Test the selected state and focus without relying on color. |
| 27 | TestDocumentViewEditSave, TestDocumentReviewDemotion and TestWorkspaceTerminalIsolation. |
| 28 | V20 · Workspace maintainers. Check the active glyph, focus and Android editor handoff on the selected device. |

## PR-06.terminal · Terminal in the selected checkout

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-06.terminal r1. |
| 2 | Terminal 💻. Verify the visible label precedes the icon and the accessible name omits the code point. |
| 3 | Projects → selected checkout → Terminal. |
| 4 | Open the workspace session list. Back from a session returns to the list. |
| 5 | Select or start a shell independently of the chat terminal. |
| 6 | Check the Android and Linux Projects HUD with local and worker registrations. |
| 7 | Require view for the list and control for starting or changing a shell. |
| 8 | The Linux owner enumerates sessions for the user and device. |
| 9 | terminal-list fetches the list. Selecting an existing run requests terminal-screen. |
| 10 | Switching away releases the live session watch. Reopen using the current run ID. |
| 11 | Back precedes Chat, Files, Editor, Terminal and Tasks. Check the selected background and eight-pixel grid spacing. |
| 12 | Check More sessions and Start isolated terminal when available. |
| 13 | Follow the selected session to input, control changes or retained output. |
| 14 | Resolve the list cursor and run at activation. A stale row cannot select a different shell. |
| 15 | Check that pending workspace work prevents a second tab request and that the result names the selected checkout. |
| 16 | Distinguish missing isolation support from no previous sessions. |
| 17 | Check current state on reconnect before offering input. |
| 18 | Reset the session and protected output after revoked view permission. |
| 19 | Keep the terminal draft separate from the conversation. Switching sessions clears terminal input. |
| 20 | Scroll and page through sessions without sending shell keys. |
| 21 | Move through the list with Tab. Enter on a session should attach without submitting shell input. |
| 22 | Use D-pad movement to cross row breaks, A to open Terminal and Back to leave its child page. |
| 23 | Tap both label and icon. A drag through the gutter must not activate a neighbor. |
| 24 | Compare Terminal for the selected project with its workspace catalog target terminal. Disambiguate duplicate names by path. |
| 25 | Test the 44-pixel minimum at 390 and 1280 pixels and the wrapped toolbar above the keyboard. |
| 26 | Read the host and checkout before activation. Test the selected state and focus without relying on color. |
| 27 | TestWorkspaceTerminalIsolation, TestWorkspaceChatReturn and TestWorkspaceTerminalTarget. |
| 28 | V20 · Workspace maintainers. [Separate drafts](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts). Check physical controller handoff. |

## PR-06.tasks · Tasks in the selected checkout

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-06.tasks r1. |
| 2 | Tasks ☑️. Verify the visible label precedes the icon and the accessible name omits the code point. |
| 3 | Projects → selected checkout → Tasks. |
| 4 | Enter the current checkout’s task list. Back from a definition returns to the list. |
| 5 | Identify available tasks and existing runs without starting work. |
| 6 | Check the Android and Linux Projects HUD with local and worker registrations. |
| 7 | Check listing, invocation and artifact permissions independently. |
| 8 | The owner supplies task definitions, revision and per-run metadata. |
| 9 | tasks reads definitions. Only reviewed Run can invoke a definition. |
| 10 | Check for changes to the definition revision before approving a run. |
| 11 | Back precedes Chat, Files, Editor, Terminal and Tasks. Check the selected background and eight-pixel grid spacing. |
| 12 | Expose task names and the corresponding run-history controls. |
| 13 | Follow a task into review or past runs, then inspect a selected result. |
| 14 | Recheck the definition and project target at confirmation. |
| 15 | Check that pending workspace work prevents a second tab request and that the result names the selected checkout. |
| 16 | Distinguish no definitions from a failed lookup or a truncated page. |
| 17 | On a lost response check the original run ID before retrying. |
| 18 | Clear previously readable details when the owner denies access. |
| 19 | Keep pending task arguments separate from chat and shell input. |
| 20 | Exercise list refresh and older runs separately from output scrolling. |
| 21 | Use Enter on the row to inspect the definition. Test confirmation focus separately. |
| 22 | Use D-pad movement to cross row breaks, A to open Tasks and Back to leave its child page. |
| 23 | Tap both label and icon. A drag through the gutter must not activate a neighbor. |
| 24 | Compare Tasks for the selected project with its workspace catalog target tasks. Disambiguate duplicate names by path. |
| 25 | Test the 44-pixel minimum at 390 and 1280 pixels and the wrapped toolbar above the keyboard. |
| 26 | Read the host and checkout before activation. Test the selected state and focus without relying on color. |
| 27 | TestTaskRunRetry, TestTaskOutputControls and TestRunAttachmentSelection. |
| 28 | V20 · Workspace maintainers. Check long task names and result navigation on the live narrow client. |

## AG-01.prompt · Open a planning draft

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-01.prompt r1. |
| 2 | Global Planning Agent, Prompt and Send. Check the visible label for each form factor. |
| 3 | Global Planning Agent → current prompt. |
| 4 | Use the top-level tab or drag PTT left. Back from the phone prompt returns to history. |
| 5 | Enter or revise a private prompt without requesting work. |
| 6 | Check global scope on the attached Linux display and the Android client. |
| 7 | Check personal unlock, active session and whether a model is ready separately. |
| 8 | The local composer owns unsent text. The selected session has its own draft. |
| 9 | openGlobalPrompt focuses the field. Only the explicit composer action submits. |
| 10 | Cancel stale previews and preserve the draft when a session is detached. |
| 11 | Check prompt alignment beside Send and the model and permission row below. |
| 12 | Before a turn, Send is distinct from Stop and Steer during a turn. |
| 13 | Choose the model, return and inspect the same prompt. |
| 14 | Do not allow an over-budget prompt to dispatch. Keep it editable. |
| 15 | The composer remains available while earlier history loads. |
| 16 | A new prompt may be empty. Empty submission must not create work. |
| 17 | Keep the unsent draft on loss of a worker. Check delivery separately after explicit Send. |
| 18 | A locked identity must not expose a prior user’s text. |
| 19 | Compare two saved sessions and their independent unsent edits. |
| 20 | Check multiline scrolling and live transcript following independently. |
| 21 | Manual focus permits keyboard editing. Voice entry focuses without opening the IME. |
| 22 | Move to the editor with D-pad. Back must not activate Send. |
| 23 | Tap to edit. Distinguish vertical recording lock from horizontal navigation. |
| 24 | A final utterance while editing is text. Check the explicit action after staging. |
| 25 | Inspect keyboard clearance, prompt bounds and the PTT circle on phone and desktop. |
| 26 | Use synthetic prompts. Check spoken feedback for the current composer action. |
| 27 | TestGlobalKeyboardEditsSameVoiceDraft, TestPlanningVoiceStagesOnly and TestPlanningSessionNavigation. TestLandscapeChatKeyboard covers focused editor bounds. |
| 28 | V20. [Landscape fixture](../../journal/2026-12-26.md#landscape-chat-editor-bounds). [Packaged staging](../../journal/2026-12-25.md#packaged-voice-and-navigation-on-0288) used a virtual monitor. Check landscape IME and native controller separately. |

## AG-01.conversation · Submit a global turn

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-01.conversation r1. |
| 2 | Global Planning Agent, Send and Current Request Status. |
| 3 | Global Planning Agent → selected session → conversation. |
| 4 | Resume a saved session or submit from the current draft. Preserve the originating session on return. |
| 5 | Follow an explicitly submitted request through acknowledgment and completion. |
| 6 | Check global scope on the attached Linux display and the Android client. |
| 7 | Require the current user, an authorized pool and an eligible model. |
| 8 | The originating device persists the turn. Its session home owns the ordered transcript. |
| 9 | Use the existing turn ID and the selected model. Check the local outbox and forwarded receipt. |
| 10 | Reconcile later transcript revisions and delayed acknowledgments against the exact turn. |
| 11 | Check request, tool activity, status, reply and displayed timing in order. |
| 12 | While pending, Stop or Steer takes the place of Send. |
| 13 | Follow approval, bubble details and model pages back to the current thread. |
| 14 | Distinguish received and applied. Reconcile an uncertain post before attempting another. |
| 15 | Track local persistence, worker receipt, queue wait and execution without claiming a reply early. |
| 16 | Show a new-session message when no turns exist and a separate notice on incomplete history. |
| 17 | Resume by session and turn after disconnect. Check pending state on both consoles. |
| 18 | Recheck personal access and terminal authority. Reject unapproved project access in global tools. |
| 19 | Keep a next-turn draft while an earlier turn finishes. |
| 20 | Keep the user’s reading position unless following the latest reply. |
| 21 | Check Shift+Enter for newline and the explicit keyboard submission route. |
| 22 | Test D-pad navigation from transcript to controls and back without dispatch. |
| 23 | Scroll earlier replies while work is pending. Avoid selection on divider drag. |
| 24 | A session name can navigate. A command match cannot submit a turn. |
| 25 | Check status text in narrow chat, split and three-column desktop layouts. |
| 26 | Do not expose prompts, answers or command output in logs. Check textual progress. |
| 27 | TestGlobalSendMilestones, TestPlanningContentDuringClusterRead and TestMeshAgreement. |
| 28 | V20 · Global Planning. [Physical handoff](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) and private agreement cover different paths. Recheck current hardware. |

## AG-01.model · Global conversation model

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-01.model r1. |
| 2 | Choose model, Save for this chat and Set as global default. |
| 3 | Global Planning Agent → active session → model picker. |
| 4 | Activate the selected model below the prompt. Back returns to the same draft. |
| 5 | Choose an eligible text model for the session or change the starting model for global chats. |
| 6 | Check global scope on the attached Linux display and the Android client. |
| 7 | Check personal access and Chat Pool eligibility. Project defaults are a different scope. |
| 8 | Use the saved session model, global default and current host offers with their availability. |
| 9 | Save the selected model by provider, name and digest through the picker’s session or default operation. |
| 10 | Re-read availability after a roster or inventory change before enabling the action. |
| 11 | List model names alphabetically and show eligible hosts for the exact model. |
| 12 | Keep an unavailable saved choice visible. Do not silently substitute another digest. |
| 13 | Open a model’s choices before saving. Test return to the conversation. |
| 14 | Verify the context size and thinking choice against the replacement model. |
| 15 | Test repeated activation during save with only one pending operation. |
| 16 | Distinguish no candidates from a missing saved model or an unreachable host. |
| 17 | Refresh the affected hosts after reconnect. Keep the unsent prompt visible on return. |
| 18 | Revoke a pool grant and verify the stale selection cannot authorize inference. |
| 19 | An explicit default change must leave unrelated project overrides unchanged. |
| 20 | Keep the selected model visible in long lists. |
| 21 | Check Tab traversal through Back and the available models. Enter should activate only the focused choice. |
| 22 | Use D-pad and B to return without saving a highlighted choice. |
| 23 | Scroll to the final model and release without selecting its neighbor. |
| 24 | Check a model name shared by two providers. A choice cannot save by navigation alone. |
| 25 | Check long names and digest suffixes on the phone and host details on desktop. |
| 26 | Give the disabled state a textual reason. Do not log personal provider names. |
| 27 | TestPlanningModelPickerReturnsToDraft, TestGlobalSavedModelAvailability and TestDisabledPoolModelLabel. |
| 28 | V20 · Global Planning. Compare both default and effective model after a physical host moves. |

## AG-01.permissions · Global chat terminal authority

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-01.permissions r1. |
| 2 | Chat permissions with 🔒 Read-Only, 🔍 Always Ask or 🦅 Yolo. |
| 3 | Global Planning Agent → current session → Chat permissions. |
| 4 | Use the permission button beside the model. Back to chat returns to the invoking button. |
| 5 | Control agent access to the selected terminal without granting access to another host. |
| 6 | Check global scope on the attached Linux display and the Android client. |
| 7 | Verify terminal ownership and host account authority. A remote observer cannot change the host setting. |
| 8 | The terminal host resolves the active chat and shell. Compare displayed permission with its latest reply. |
| 9 | Choosing a mode requests chat-terminal-permission-set. Opening the page makes no change. |
| 10 | Re-read after the host replies or changes. Invalidate old terminal targets. |
| 11 | Back, title and mode descriptions must disclose the benefit and risk of each mode. |
| 12 | Read-Only allows observation. Always Ask offers review. Yolo permits automatic agent commands. |
| 13 | Check one-time and remembered approvals separately in the conversation. |
| 14 | Explain host account privileges and network access before any automatic execution choice. |
| 15 | During a pending change wait for the host response before relying on the new mode. |
| 16 | An unassigned terminal has no verified effective mode. |
| 17 | Recover the latest mode from the selected shell after reconnect. |
| 18 | On denial expose the unavailable state. Do not infer a new grant from a previous request. |
| 19 | Retain the chat draft. Scope exact rules by device, user, session and terminal. |
| 20 | Scroll the explanation independently of the underlying conversation. |
| 21 | Check initial focus and Escape. Never pass modal keystrokes to the live shell. |
| 22 | Navigate all three modes with the D-pad. B returns to the permission button. |
| 23 | Check outside taps and prevent click-through to the underlying composer. |
| 24 | Chat permissions opens a review. Changing authority requires a separate selection. |
| 25 | Verify the full host account warning on a small display and keyboard-height view. |
| 26 | Use text alongside the lock, magnifier and eagle icons. Keep reviewed commands private. |
| 27 | TestTerminalPermissionRefresh, TestExactCommandApproval and TestTerminalRuleScope. |
| 28 | V20 · Global Planning. Use a disposable host to verify approval handoff in both physical displays. |

## AG-01.cancel · Stop a pending global turn

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-01.cancel r1. |
| 2 | Stop on the composer. Distinguish Stop on a playing bubble. |
| 3 | Global Planning Agent → pending turn → Stop. |
| 4 | Clear the composer or leave only whitespace. Inspect the pending request before activation. |
| 5 | Cancel the intended turn while preserving other sessions. |
| 6 | Check global scope on the attached Linux display and the Android client. |
| 7 | Require an active user and the exact pending session and turn. |
| 8 | The worker transcript and job receipt determine whether the turn stopped or completed. |
| 9 | ControlChat with an empty draft requests cancellation. A nonempty draft offers Steer. |
| 10 | Reconcile saved status after acknowledgment. A late terminal reply must match the same turn. |
| 11 | Display the current request state independently of partial answer text. |
| 12 | Allow only one pending control. Recompute the action after typing or clearing the field. |
| 13 | Return from details before operating the composer. Check the error notice on failed control. |
| 14 | Recheck the addressed turn before sending Stop. Never convert a pending draft to cancellation. |
| 15 | During control latency suppress duplicate requests and retain a visible status. |
| 16 | With no pending turn the button returns to Send. |
| 17 | After a timeout check the existing turn. Do not submit a fresh request as a retry. |
| 18 | Revocation must prevent late delivery to the previous session. |
| 19 | A failed edit must preserve unsent content. Stop carries no thinking override. |
| 20 | Keep the selected turn visible without forcing the user away from earlier history. |
| 21 | Check keyboard activation while the composer is empty and after entering text. |
| 22 | Focus Stop outside editing. Back must never act as Stop. |
| 23 | A single tap must cancel only the current request and leave bubble audio controls distinct. |
| 24 | Re-resolve the chat-composer target. Focused dictation may change the visible action to Steer. |
| 25 | Compare the rectangular Stop with the PTT target at both widths. |
| 26 | Verify the cancelled state in text and keep job contents out of diagnostics. |
| 27 | TestChatComposerPendingControlsAndContext and TestPlanningVoiceStagesOnly. |
| 28 | V20 · Global Planning. [Physical cancellation](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) was observed on an earlier build. Check the candidate during failover. |

## AG-01.preview · Streaming global answer

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-01.preview r1. |
| 2 | Current Request Status and Finishing model step. |
| 3 | Global Planning Agent → selected conversation → pending response. |
| 4 | Return to the latest pending turn to observe its preview. |
| 5 | Distinguish streaming content from the stored answer and terminal receipt. |
| 6 | Check global scope on the attached Linux display and the Android client. |
| 7 | Require a signed-in planning user and a visible pending job. |
| 8 | Resolve the job’s executor through the authenticated roster. Only the transcript owner commits the final reply. |
| 9 | WatchChatPreview subscribes by user and job. Opening it cannot start another generation. |
| 10 | Replace the watch on user or job change. Opening the action directory drops the visible preview target. |
| 11 | Check update order, phase indicator and final replacement above the progress controls. |
| 12 | Only show a preview for the active turn. Stop and Steer remain separate controls. |
| 13 | Navigate to a different session during streaming and return after completion. |
| 14 | Do not interpret end-of-stream as a committed answer. |
| 15 | Paint updates at 125 ms intervals with immediate phase changes. Check the latest pending frame. |
| 16 | A stage can have no text. Keep its progress distinct from an empty completed reply. |
| 17 | On read failure retry after two seconds while still active. Check for duplicate text after reconnect. |
| 18 | Clear the previous identity’s preview on lock. Recheck authorization before reading again. |
| 19 | A preview must not overwrite the prompt, become a draft or be replayed as the final response. |
| 20 | Retain position when reading history and follow only at the live edge. |
| 21 | Check Page Up while frames arrive and keyboard input while the composer is focused. |
| 22 | Verify right-stick scroll and Back during an in-flight update. |
| 23 | Select a finished response beside live output. Avoid jumping to the newest row while selecting. |
| 24 | A spoken navigation choice leaves the stream. Dictating in Prompt cannot dispatch it. |
| 25 | Compare the preview above the status controls in narrow split and wide conversation columns. |
| 26 | Keep generated fragments private. Check that progress has a text equivalent. |
| 27 | TestPreviewAboveGear, TestChatJumpReturnsToLatest and checkLivePreview. |
| 28 | V20 · Global Planning. Repeat during physical route loss while the job is still producing text. |

## AG-01.playback · Read a global message aloud

| Field | Observation or acceptance check |
| --- | --- |
| 1 | AG-01.playback r1. |
| 2 | Play or Stop on an eligible message. |
| 3 | Global Planning Agent → conversation → selected message. |
| 4 | Use a bubble’s own action. Stay on the same transcript. |
| 5 | Read the selected content locally and return the control to Play after stopping. |
| 6 | Check global scope on the attached Linux display and the Android client. |
| 7 | Require an eligible message and available playback and status callbacks. |
| 8 | The selected bubble owns a stable ID. The local player reports whether it is still active. |
| 9 | PlayMessage receives the selected text. Stop cancels playback without controlling the model. |
| 10 | Poll playback state. Restore the active button on redraw and stop when the target disappears. |
| 11 | Check requests and answers separately, including rendered Markdown. |
| 12 | Hide unavailable controls. Starting another bubble stops the previous one. |
| 13 | No additional send or permission prompt belongs to playback. |
| 14 | Check rapid selection changes, natural completion and cancellation between sentences. |
| 15 | The active bubble reads Stop while the player is running. |
| 16 | Skip whitespace-only content. Check fallback when rendered plain text is empty. |
| 17 | Speech playback must not require the original worker to be reachable. |
| 18 | On session lock verify that private audio stops and the old target cannot be invoked. |
| 19 | Reading a message must leave the draft, transcript and pending job untouched. |
| 20 | Observe the visible selection across redraw and scroll out of view. |
| 21 | Activate with the keyboard and return focus to the same message. |
| 22 | Move to Play using D-pad and use A again to stop. |
| 23 | Check the minimum 64 × 44 target independently of text selection. |
| 24 | Compare Play message and Stop reading message task addresses with the current bubble. |
| 25 | Inspect playback alongside copy and information controls on narrow and wide clients. |
| 26 | Keep message text and audio out of logs. Expose the state in the button label. |
| 27 | TestChatSpeech exercises the HUD callbacks and redraw. |
| 28 | V20 · Global Planning. Check Android availability and visible toggling. A callback test cannot establish sound quality. |

## SE-03.card · Network interfaces

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-03.card r1. |
| 2 | Network interfaces. Choose where this device accepts incoming Apparat connections. |
| 3 | Settings, top-level card api-configuration. |
| 4 | Use Settings or the exact network command. Closing the child restores the caller. |
| 5 | Explain client-only operation and offer a local interface review. |
| 6 | Linux personal Settings. Attached displays omit the local card. Worker settings use the selected worker. |
| 7 | Require a personal display for local hosting and an eligible source for diagnostics. |
| 8 | Local platform and runtime determine eligibility. Read grants on entry to the child. |
| 9 | api-hosting opens a read. review-diagnostics starts a separate local approval. |
| 10 | Rebuild from current attachment and diagnostic state. Do not reuse a detached action. |
| 11 | Interface selection precedes diagnostic review. |
| 12 | Select network interfaces for Apparat to use. On other platforms show the client-only notice. |
| 13 | Full-screen selector or native approval. Opening the card grants nothing. |
| 14 | A failed diagnostic request points to the loopback grant and unlocked session. |
| 15 | Loading or saving hides all form operations except Back. |
| 16 | No available profiles still permits clearing existing grants with a valid revision. |
| 17 | Reopen the selector to fetch live settings. Do not infer availability from saved rules. |
| 18 | Hide local configuration on an attached display and omit unsupported diagnostic actions. |
| 19 | The card holds no editable grant state. |
| 20 | Scroll the full page. No paging or timed refresh. |
| 21 | Tab through selector then review. Enter opens the focused operation. |
| 22 | D-pad moves focus. Confirm opens one operation and Back leaves its child. |
| 23 | Tap the labeled action. Dragging through the card must not request access. |
| 24 | Settings registers api-hosting and eligible review-diagnostics. No text entry. |
| 25 | Check 390 and 1280 widths with wrapped addresses and status. Keep Back visible. |
| 26 | Show interface and address only to the operator. Keep network identifiers and keys out of logs. |
| 27 | TestNetworkSelectionRecovery at both widths. Check real listeners separately. |
| 28 | Node identity and REST, Stage 0.4. Confirm installed platform support and effective socket scope before acceptance. |

## SE-03.selector · Review incoming connections

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-03.selector r1. |
| 2 | Select network interfaces for Apparat to use. |
| 3 | Settings → Network interfaces or Cluster → Worker settings. |
| 4 | Initial Linux request, card, Worker settings or command. Back restores the caller. |
| 5 | Review exact incoming and transit scope for the named device before editing. |
| 6 | Linux personal Settings. Attached displays omit the local card. Worker settings use the selected worker. |
| 7 | Use an eligible local session or permission on the specific worker. |
| 8 | NetworkInterfaces returns the owner's revision, available profiles, selected grants and transit. |
| 9 | Each row toggles the complete profile key in the page draft only. |
| 10 | Reload requests another snapshot. Leaving the page detaches its pending result. |
| 11 | Sorted unique available and selected profiles. Show interface and address, Tailscale and remote port. |
| 12 | Checked rows may be removed. Only available profiles may be added. |
| 13 | Full-page Back, title, target explanation, wrapped rows, Save selection and Reload interfaces. |
| 14 | Mark unavailable profiles. Existing inbound only requires removal and reselection to add transit. |
| 15 | Loading or saving hides all form operations except Back. |
| 16 | No available profiles still permits clearing existing grants with a valid revision. |
| 17 | After uncertainty request a new revision. Never invent a profile. |
| 18 | Missing access must not produce a successful selection. |
| 19 | Checking a new row adds both grants. Clearing it drops both. Back abandons unsaved choices. |
| 20 | Scroll the full page. No paging or timed refresh. |
| 21 | Focus Back before rows and footer. Enter toggles one row. |
| 22 | D-pad follows displayed order. Controller confirm toggles. Back abandons edits. |
| 23 | Use the full wrapped row as one hit target. Scrolling must not toggle. |
| 24 | Open through api-hosting on a personal Linux display. No profile dictation. |
| 25 | Check 390 and 1280 widths with wrapped addresses and status. Keep Back visible. |
| 26 | Show interface and address only to the operator. Keep network identifiers and keys out of logs. |
| 27 | TestNetworkSelectionRecovery at both widths. Check real listeners separately. |
| 28 | Node identity and REST, Stage 0.4. Confirm installed platform support and effective socket scope before acceptance. |

## SE-03.save · Apply a network selection

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-03.save r1. |
| 2 | Save selection. |
| 3 | Full-screen interface review, below the profile rows. |
| 4 | Enter from Settings, first setup or Worker settings. Confirmed save returns to the calling surface. |
| 5 | Commit the reviewed inbound and transit lists to the intended device. |
| 6 | Linux personal Settings. Attached displays omit the local card. Worker settings use the selected worker. |
| 7 | Require its configuration authority and a nonempty snapshot revision. |
| 8 | NetworkInterfaces submits a copy of Selected and Transit with the original revision. |
| 9 | One explicit activation writes the profile set. Removing the active path can disconnect this display. |
| 10 | Wait for the owner's response. Reopen to compare persisted grants with effective listeners. |
| 11 | One button between the sorted list and Reload interfaces. |
| 12 | Show after a revision arrives. Empty selection means client only. |
| 13 | No second prompt. Explain transit and disconnection on the page before submission. |
| 14 | Owner checks revision, availability and transit subset. Never add transit to untouched legacy grants. |
| 15 | Loading or saving hides all form operations except Back. |
| 16 | No available profiles still permits clearing existing grants with a valid revision. |
| 17 | An uncertain result leaves Back and Reload interfaces. Do not replay automatically. |
| 18 | A denial or lost worker cannot count as confirmed. Return and recheck owner access. |
| 19 | Copy both lists before sending. A pending write can finish after navigation away. |
| 20 | Scroll the full page. No paging or timed refresh. |
| 21 | Tab past choices. Enter submits a single snapshot. |
| 22 | Controller confirm saves. Back during the call cannot undo an issued request. |
| 23 | Tap Save selection once. Scrolling past it must not submit. |
| 24 | The local network command opens review only. It cannot commit the selection. |
| 25 | Check 390 and 1280 widths with wrapped addresses and status. Keep Back visible. |
| 26 | Show interface and address only to the operator. Keep network identifiers and keys out of logs. |
| 27 | TestNetworkSelectionRecovery at both widths. Check real listeners separately. |
| 28 | Node identity and REST, Stage 0.4. Confirm installed platform support and effective socket scope before acceptance. |

## SE-03.reload · Reload the current profiles

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-03.reload r1. |
| 2 | Reload interfaces. |
| 3 | Last control in the interface review. |
| 4 | Open review, request a new read and stay on the same target. |
| 5 | Replace uncertain state with the owner's current revision and profiles. |
| 6 | Linux personal Settings. Attached displays omit the local card. Worker settings use the selected worker. |
| 7 | Require read access to this device or selected worker. |
| 8 | Call NetworkInterfaces with no selection. Retain one pending channel per page instance. |
| 9 | Read only. No policy update, activation or subscription. |
| 10 | A successful read replaces the snapshot. Ignore replies to a closed page. |
| 11 | One action below Save selection, also present after a failed read. |
| 12 | Allow retry without an earlier revision. Hide while a call is pending. |
| 13 | Remain on the page. The next successful response rebuilds rows. |
| 14 | Check target and new revision before another edit. Empty selection may be intentional. |
| 15 | Loading or saving hides all form operations except Back. |
| 16 | No available profiles still permits clearing existing grants with a valid revision. |
| 17 | Show recovery instructions on timeout. Hide previous rows and Save selection until the owner returns a fresh revision. |
| 18 | Unavailable owner or unsupported runtime cannot provide a new revision. |
| 19 | Successful reload replaces unsaved edits. Do not merge previously selected grants. |
| 20 | Scroll the full page. No paging or timed refresh. |
| 21 | Tab to the last button. Enter reloads and Shift+Tab navigates back. |
| 22 | D-pad confirm requests one read. Back closes review. |
| 23 | Tap Reload interfaces. Scrolling must not discard edits. |
| 24 | Open the selector by command and activate Reload interfaces separately. |
| 25 | Check 390 and 1280 widths with wrapped addresses and status. Keep Back visible. |
| 26 | Show interface and address only to the operator. Keep network identifiers and keys out of logs. |
| 27 | TestNetworkSelectionRecovery at both widths. Check real listeners separately. |
| 28 | Node identity and REST, Stage 0.4. Confirm installed platform support and effective socket scope before acceptance. |

## SH-03.keyboard · Native editor and keyboard

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-03.keyboard r1. |
| 2 | Caller title, Cancel, Done and floating PTT. |
| 3 | Android dialog over the requesting field. |
| 4 | Open an editable field. Dismissal returns to its page. |
| 5 | Apply one confirmed edit to the same authorized field. |
| 6 | Android DocumentEditor and PromptGameView. |
| 7 | Require a live Activity, eligible field and current control rights. |
| 8 | Caller supplies draft and single-line flag. |
| 9 | Done returns the edited value. It does not send a shell command. |
| 10 | Cancel voice on dismissal. Recheck focus before showing the keyboard. |
| 11 | Single-line text reserves space beside PTT. Multiline starts at the top. |
| 12 | Place the cursor at the end. Show Cancel and Done. |
| 13 | Request the system IME after showing the dialog. |
| 14 | Discard the result on control withdrawal. |
| 15 | Show the keyboard only while the field owns focus. |
| 16 | Distinguish empty confirmed text from cancellation. |
| 17 | Recheck the shell target on reconnect. |
| 18 | Dismiss the editor on Activity destruction. Keep denied fields read-only. |
| 19 | Keep local edits until Done. Voice cancellation restores the selection. |
| 20 | Use native text scrolling. Never refresh from another draft. |
| 21 | Focus input first. Verify IME Done and Tab in both directions. |
| 22 | Keep D-pad focus in the native dialog. Check Back with IME visible and hidden. |
| 23 | Tap the field to place the cursor. Check drag cancellation. |
| 24 | Use dictation only for a focused field. |
| 25 | Verify keyboard resize and clearance around PTT on phone and wide displays. |
| 26 | Use native focus. Keep spoken and written text out of logs. |
| 27 | TestNativeTerminalWithdrawal and the 0.2.89 native field withdrawal check. |
| 28 | Daemon M0 and V17. Verify IME interaction separately on Android. |

## SH-03.permission · Microphone access

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-03.permission r1. |
| 2 | Android microphone permission and the editor hint “Allow microphone access, then hold PTT again.” |
| 3 | System sheet over HUD PTT or the native editor. |
| 4 | Press PTT without permission. Return to the originating surface. |
| 5 | Get explicit device permission before capture. |
| 6 | Android ActionVoice and VoiceInput. |
| 7 | Require RECORD_AUDIO and an active recording request. |
| 8 | Android owns permission state. Check each new press. |
| 9 | Request code 42 for HUD or 219 for the editor. No automatic recording. |
| 10 | Recheck on the next press after a permission change. |
| 11 | System-owned choices and a local editor hint. |
| 12 | Android provides the choices. Apparat waits for another press. |
| 13 | Open the native microphone access prompt only if needed. |
| 14 | Denial or dismissal must not submit speech or text. |
| 15 | Leave capture inactive during permission review. |
| 16 | No audio and no transcript while denied. |
| 17 | The system decision requires no cluster connection. |
| 18 | Keep protected fields unavailable. Never retry capture on an old screen. |
| 19 | Preserve the current draft. Android remembers its grant. |
| 20 | No polling. Check again on deliberate input. |
| 21 | OS focus owns the prompt. Return to the current caller. |
| 22 | Back dismisses according to system policy. No command dispatch. |
| 23 | Release the original hold. A later hold starts a new operation. |
| 24 | Respect the current input role at the new press. |
| 25 | Check system prompt and editor hint with IME open. |
| 26 | Keep recordings and transcripts out of permission diagnostics. |
| 27 | TestActionBrowserAndExclusiveDictation covers input roles. Inspect VoiceInput.begin and ActionVoice.microphone. Replay deny, dismiss and re-press on a disposable installation. |
| 28 | Daemon M0 and V17. The private Linux speech trial provides no system permission evidence. |

## SH-03.installer · Update permission and installer

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-03.installer r1. |
| 2 | Permission needed, Opening installer… and Installer opened. |
| 3 | Android Settings update action, then system settings or installer. |
| 4 | Explicit Download update. Return to Apparat and request again after granting permission. |
| 5 | Hand one eligible APK to the system on behalf of the current foreground request. |
| 6 | Android MainActivity, AndroidUpdater, UpdateTransfer and UpdateEligibility. |
| 7 | Require a foreground Activity, explicit request and eligible package. Android decides installation. |
| 8 | One process-wide transfer owns the partial file until completion. Verify installed and offered metadata. |
| 9 | Download over HTTPS and request a temporary read grant to the update provider. |
| 10 | Pause cancels handoff. Replacing an Activity must not let an earlier completion open a prompt. |
| 11 | Show progress, hash check, verification and platform handoff. |
| 12 | Allow one transfer. A new attempt waits until the previous writer exits. |
| 13 | System source permission and Android installer are distinct prompts. |
| 14 | Require the expected package, one matching signer and a strictly newer version. Recheck before handoff. |
| 15 | Report bytes and total when known. Enforce idle, duration and size limits. |
| 16 | Discard a partial download on failure. Equal hashes indicate current installation. |
| 17 | Retry deliberately after a network failure or cancellation. |
| 18 | Report denied source permission, invalid metadata and missing installer without claiming success. |
| 19 | Only the system can apply the package. The delivery status does not prove replacement. |
| 20 | Refresh installed metadata on return. Never replay an old completion. |
| 21 | System settings owns keyboard navigation during handoff. |
| 22 | Keep controller input in the active platform prompt. Back returns without approving installation. |
| 23 | Require deliberate user input. Background completion cannot open the installer. |
| 24 | No voice approval of a system installation. |
| 25 | Verify Settings progress and return on narrow and wide Android displays. |
| 26 | Show safe reason codes. Do not log APK contents, private paths or credentials. |
| 27 | TestAndroidDownloadProgress, UpdateTransferTest and UpdateEligibilityTest. Check published and installed versions separately. |
| 28 | Daemon V17. ADB qualification does not cover system installer refusal or real foreground replacement. |

## SE-01.check · Find an update

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-01.check r1. |
| 2 | Check for update or Retry update check. |
| 3 | Settings → Updates. |
| 4 | Open Settings from the strip. Reenter after the one-minute cache interval. |
| 5 | Find an applicable release while leaving the installed file untouched on automatic entry. |
| 6 | Android and standalone Linux. An attached Linux display delegates updates to its installer. Windows and macOS expose manual instructions. |
| 7 | Require a registered updater and a supported installation. |
| 8 | Android checks the published manifest. Linux reads signed release metadata and compares the executable digest. |
| 9 | Automatic entry reads only. The standalone Linux button also permits replacement when an update is found. |
| 10 | Coalesce pending reads. Reenter after the cooldown or explicitly retry. |
| 11 | Action above the comparison or retry detail. |
| 12 | No APK transfer on an Android check. Enable Download update for a newer release. |
| 13 | No separate dialog for version discovery. |
| 14 | Reject wrong package or unreadable metadata. Explain private Git access. |
| 15 | Checking status while reading the published release. |
| 16 | No installed Android metadata means the comparison cannot begin. |
| 17 | Retry after connectivity returns. Keep the existing app. |
| 18 | An attached display shows managed installation text. |
| 19 | Check results live in the current GUI session. |
| 20 | Keep this status in the Settings scroll area. No pagination. |
| 21 | Use Tab and Shift+Tab to reach or leave the enabled control. Enter activates the current label. |
| 22 | D-pad follows card order. Confirm once. An external prompt owns Back until it returns. |
| 23 | Use the labeled touch target. A vertical scroll cannot initiate an update. |
| 24 | Settings navigation can reveal Updates. Require explicit input for installation. |
| 25 | Check narrow phone and wide desktop layouts. Keep version details and failure recovery visible. |
| 26 | Show safe reason text and progress. Omit private paths and credentials. |
| 27 | TestReleaseDiscovery, TestLinuxUpdateSingleActivation, TestAttachedDisplayCatalog and TestUpdateStatusCodesHaveSafeActionableText. |
| 28 | Daemon M0, M8 and V17. Verify private and public metadata access separately. |

## SE-01.version · Compare versions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-01.version r1. |
| 2 | Installed and Published. |
| 3 | Settings → Updates. |
| 4 | Read the status below the action after Settings opens. |
| 5 | Compare the running release with eligible published content. |
| 6 | Android and standalone Linux. An attached Linux display delegates updates to its installer. Windows and macOS expose manual instructions. |
| 7 | Use the local package metadata or verified Linux executable. |
| 8 | Android compares integer codes. Linux compares the digest and running version. |
| 9 | Display a comparison. Never grant installation authority from a version string. |
| 10 | Refresh on a completed lookup or explicit check. |
| 11 | Installed version first. Published follows on the same detail line. |
| 12 | Read-only text. The associated action reflects the result. |
| 13 | No version picker. |
| 14 | Ignore older Android codes. A replaced Linux executable may require relaunch. |
| 15 | Show unknown until Linux metadata returns. |
| 16 | Missing remote metadata cannot establish currency. |
| 17 | Retain the installed release in the retry detail when available. |
| 18 | Report verification failure without presenting the candidate as installed. |
| 19 | Rediscover after process replacement. |
| 20 | Keep this status in the Settings scroll area. No pagination. |
| 21 | Use Tab and Shift+Tab to reach or leave the enabled control. Enter activates the current label. |
| 22 | D-pad follows card order. Confirm once. An external prompt owns Back until it returns. |
| 23 | Use the labeled touch target. A vertical scroll cannot initiate an update. |
| 24 | Settings navigation can reveal Updates. Require explicit input for installation. |
| 25 | Check narrow phone and wide desktop layouts. Keep version details and failure recovery visible. |
| 26 | Show safe reason text and progress. Omit private paths and credentials. |
| 27 | TestReleaseDiscovery, TestLinuxUpdateSingleActivation and TestQualifiedUpdatePinnedAndInstalledAtomically. |
| 28 | Daemon M0, M8 and V17. Compare running and installed versions after a real restart. |

## SE-01.confirmation · Authorize an update

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-01.confirmation r1. |
| 2 | Download update. On Android, Permission needed or Installer opened. |
| 3 | Settings → Updates. |
| 4 | Activate the enabled control. Return from Android source settings and request again. |
| 5 | Keep discovery separate from user consent to replace the installed software. |
| 6 | Android and standalone Linux. An attached Linux display delegates updates to its installer. Windows and macOS expose manual instructions. |
| 7 | Require explicit input. Android may require source permission and an installer decision. |
| 8 | Android rechecks package, signer and version. Linux rechecks the pinned release. |
| 9 | One Linux activation can install and restart. Android hands the candidate to the system. |
| 10 | Suppress duplicate requests while the operation is active. |
| 11 | Keep the action and explanation together. |
| 12 | System installation choices belong to Android. |
| 13 | See SH-03.installer for Android permission and confirmation. |
| 14 | Refusal gives no evidence of replacement. Recheck the installed version. |
| 15 | Wait for transfer and verification before handoff. |
| 16 | No signed candidate means no installer. |
| 17 | A lost reply requires a new comparison before claiming installation. |
| 18 | A paused or replaced Android caller cannot approve a queued handoff. |
| 19 | Return from source settings without automatic installation. |
| 20 | Keep this status in the Settings scroll area. No pagination. |
| 21 | Use Tab and Shift+Tab to reach or leave the enabled control. Enter activates the current label. |
| 22 | D-pad follows card order. Confirm once. An external prompt owns Back until it returns. |
| 23 | Use the labeled touch target. A vertical scroll cannot initiate an update. |
| 24 | Settings navigation can reveal Updates. Require explicit input for installation. |
| 25 | Check narrow phone and wide desktop layouts. Keep version details and failure recovery visible. |
| 26 | Show safe reason text and progress. Omit private paths and credentials. |
| 27 | TestLinuxUpdateSingleActivation, TestAndroidDownloadProgress and UpdateTransferTest. |
| 28 | Daemon M0, M8 and V17. Hardware confirmation and denial remain separate. |

## SE-01.install · Transfer and install

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-01.install r1. |
| 2 | Downloading, Verifying update or Updating. |
| 3 | Settings → Updates. |
| 4 | Continue after a deliberate request. |
| 5 | Keep a usable installed version through transfer and validation. |
| 6 | Android and standalone Linux. An attached Linux display delegates updates to its installer. Windows and macOS expose manual instructions. |
| 7 | Require the owning updater, write access and current package policy. |
| 8 | Android owns the APK cache. Linux owns a temporary candidate beside the executable. |
| 9 | Download, verify and hand off on Android or replace the standalone Linux executable. |
| 10 | Update the status from the active transfer and consume a single completion. |
| 11 | Report transferred bytes and total when known. |
| 12 | Suppress repeated activation while busy. |
| 13 | Android opens its system installer. Linux installs in place. |
| 14 | Handle download, signature, size, disk and install failures distinctly where available. |
| 15 | Show progress, then verify the candidate before handoff. |
| 16 | Unknown length must still show bytes received. |
| 17 | A stalled Android read times out. Retry after connectivity returns. |
| 18 | Rejected metadata must leave the original installation usable. |
| 19 | Clean partial files on failure. Recheck after interruption. |
| 20 | Keep this status in the Settings scroll area. No pagination. |
| 21 | Use Tab and Shift+Tab to reach or leave the enabled control. Enter activates the current label. |
| 22 | D-pad follows card order. Confirm once. An external prompt owns Back until it returns. |
| 23 | Use the labeled touch target. A vertical scroll cannot initiate an update. |
| 24 | Settings navigation can reveal Updates. Require explicit input for installation. |
| 25 | Check narrow phone and wide desktop layouts. Keep version details and failure recovery visible. |
| 26 | Show safe reason text and progress. Omit private paths and credentials. |
| 27 | TestAndroidDownloadProgress, TestQualifiedUpdatePinnedAndInstalledAtomically and UpdateTransferTest. |
| 28 | Daemon M0, M8 and V17. Physical download interruption and low storage need device evidence. |

## SE-01.restart · Restart the installed version

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-01.restart r1. |
| 2 | Restart Apparat on standalone Linux. |
| 3 | Settings → Updates. |
| 4 | Use the action if the current executable is already on disk but the process still reports the old version. |
| 5 | Reopen the same installation and confirm the running version. |
| 6 | Android and standalone Linux. An attached Linux display delegates updates to its installer. Windows and macOS expose manual instructions. |
| 7 | Require a completed install or an already verified executable. |
| 8 | Compare the running version, release metadata and digest on disk. |
| 9 | Return the restart signal to the host. Join update work on shutdown. |
| 10 | Recheck after relaunch. Do not carry the old action into a new process. |
| 11 | Explain when the published executable is already installed. |
| 12 | Only one restart may be pending. |
| 13 | Android returns from its own installer. Managed installations use their supervisor. |
| 14 | Keep the existing runtime state if update verification fails. |
| 15 | Show install and restart progress until handoff. |
| 16 | Unknown published version cannot establish that relaunch is sufficient. |
| 17 | If release comparison fails, present the retry action. |
| 18 | Require the same runtime and identity boundaries after restart. |
| 19 | Reopen saved settings with normal unlock and recovery. |
| 20 | Keep this status in the Settings scroll area. No pagination. |
| 21 | Use Tab and Shift+Tab to reach or leave the enabled control. Enter activates the current label. |
| 22 | D-pad follows card order. Confirm once. An external prompt owns Back until it returns. |
| 23 | Use the labeled touch target. A vertical scroll cannot initiate an update. |
| 24 | Settings navigation can reveal Updates. Require explicit input for installation. |
| 25 | Check narrow phone and wide desktop layouts. Keep version details and failure recovery visible. |
| 26 | Show safe reason text and progress. Omit private paths and credentials. |
| 27 | TestLinuxUpdateSingleActivation and TestAttachedDisplayCatalog. |
| 28 | Daemon M0, M8 and V17. Verify actual restart separately from a queued relaunch signal. |

## PR-17.info · Message information

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.info r1. |
| 2 | Message information uses the information icon. Back to conversation returns to the transcript. |
| 3 | Projects → project conversation → selected message → Message information. |
| 4 | Select a user or assistant bubble, then open its information button or command. Back restores that row if present. |
| 5 | Read measurements for this message without changing the turn, draft or queue. |
| 6 | Shared chat details on narrow and wide consoles. No provider dependency to open recorded measurements. |
| 7 | Requires a visible conversation with a selected turn in the current project and thread. |
| 8 | The session owner supplies WorkspaceChoice.Detail. The client decodes the measurements when building each row. |
| 9 | chat-message / info opens the local page. No worker command is submitted. |
| 10 | Capture the displayed measurements at entry. Rebuild from the current conversation on return. |
| 11 | Model call number and finish precede a two-column table. Prefill excludes cached prompt tokens. Show rates in tok/s, durations in time units and remaining keys in sorted order. |
| 12 | The selected row exposes the information icon. The page offers Back. |
| 13 | No additional child pages or native prompts. |
| 14 | Omit unavailable rates. A missing metric does not imply zero work. |
| 15 | Opening is local and immediate. |
| 16 | Separate empty messages for prompts, replies and calls without measurements. |
| 17 | A disconnected view can explain recorded samples only. Use Refresh conversation for newer state after reconnect. |
| 18 | An unavailable conversation cannot supply a replacement target. Preserve normal access checks. |
| 19 | The draft stays in the workspace. The information snapshot is local to this scope. |
| 20 | Retain the transcript scroll fraction separately from scrolling on the information page. |
| 21 | Tab to Message information and activate. Return to its button with keyboard navigation active. |
| 22 | D-pad selects the button. Back reopens the matching controls, never a row at the same index in another session. |
| 23 | Hover or tap the bubble and activate the icon. Preserve passage selection gestures. |
| 24 | Message information is available through the selected chat-message address. Text fields keep dictation. |
| 25 | Wrap metric keys within the detail width. Exercise 390 and 1280 pixel layouts. |
| 26 | Give the icon its text name. Show measurements locally without logging source text. |
| 27 | TestProjectBubbleControls and TestBubbleActionsAndReturn in internal/adapters/gui. Compare a reply with measurements against a prompt with none. |
| 28 | GUI owner. See [bubble return](../../journal/2026-12-25.md#message-information-return). Verify the physical controller and mobile scroll behavior separately. |

## PR-17.copy · Copy message and selection

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.copy r1. |
| 2 | Copy message uses a clipboard icon. Copy selection uses a text button. |
| 3 | Projects → project conversation → selected message. |
| 4 | Reveal the row from a bubble. Return by dismissing the selection or selecting another bubble. |
| 5 | Copy the source in full or the rendered passage alone, leaving the agent and shell idle. |
| 6 | Client clipboard capability. A failing host transfer must be visible. |
| 7 | Resolve the selected bubble within the active project and thread. Require a highlighted passage for Copy selection. |
| 8 | The displayed message supplies original Markdown and a separate plain-text layout. |
| 9 | chat-message / copy and copy-selection write only the local clipboard. |
| 10 | Rebuild action availability on selection changes. Never carry highlights to another message. |
| 11 | Copy message and Message information share the control row with optional Play and Copy selection. |
| 12 | Copy selection is hidden until text is selected. The whole-message control remains independent. |
| 13 | No dialog or shell paste is part of copying. |
| 14 | On transfer failure report the host error and keep the message available for retry. |
| 15 | No inference or network wait. Android may retry a brief foreground loss. |
| 16 | No highlight means no passage command. Display wrapping must not rewrite the original. |
| 17 | Copying an available message works without a fresh provider response. A failed transfer does not initiate a remote read. |
| 18 | Recheck the active conversation. Remove actions on lock or loss of the selected message. |
| 19 | The clipboard can outlive the app. Keep the draft unchanged. |
| 20 | Do not refresh, append to history or change the transcript position for Copy. |
| 21 | Ctrl+C copies the highlighted passage. A focused text field owns its own copy shortcut. |
| 22 | D-pad reaches the selected row. Back leaves the conversation through its normal route. |
| 23 | Drag over completed text or hold a word on touch. Distinguish text selection from vertical scroll. |
| 24 | Copy message and Copy selection appear in the action directory only for the current selection. |
| 25 | Exercise the row with and without playback on phone and desktop widths. |
| 26 | Use synthetic text and an injected clipboard. Exclude copied content from diagnostics. |
| 27 | TestProjectBubbleControls verifies formatted source. TestBubbleActionsAndReturn checks exact whitespace, selection and removal. |
| 28 | Display owner. See [bubble return](../../journal/2026-12-25.md#message-information-return). Physical clipboard during failover remains open. |

## PR-09.bubble · Project message details

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-09.bubble r1. |
| 2 | Message information opens the selected turn’s measurements. User and reply bubbles have separate controls. |
| 3 | Projects → checkout → conversation → message. |
| 4 | Choose a message then its information control. Back returns to the original conversation. |
| 5 | Explain the measurements of a specific prompt or answer without changing model settings. |
| 6 | Shared GUI rendering. Project replies can also expose Fork here. |
| 7 | Require a permitted project and selected thread. A global turn with a matching local ID is a different message. |
| 8 | The session owner supplies choices via agent-chat. Prefix the turn with project and thread and append the message role. |
| 9 | chat-message / info opens the local snapshot. Fork has a separate action. |
| 10 | Keep detail measurements stable while open. Resolve the current row anew on Back. |
| 11 | Use the [message measurement table](#pr-17info--message-information) including rates and raw provider counters when present. |
| 12 | Expose Copy message and Message information for the chosen row. Gate playback by host capabilities. |
| 13 | The child page starts with Back to conversation. It has no editable fields. |
| 14 | Absent counters have an explanatory empty state. Do not substitute estimates. |
| 15 | Read the existing choice with no new generation. |
| 16 | Exercise prompts and replies with missing metrics and incomplete steps. |
| 17 | Do not imply cached metrics describe the latest worker state. |
| 18 | A different thread must not receive the old information action even if its turn ID matches. |
| 19 | Keep the conversation draft. Separate this page from Global Planning Agent details. |
| 20 | The information page has its own scroll. On return reuse the saved position for the matching row. |
| 21 | Tab to the row and open the information icon. Keyboard focus should return to that control. |
| 22 | Back resolves the same project, thread, turn and role before restoring directional focus. |
| 23 | Pointer and touch may select the row without engaging directional focus. |
| 24 | The selected message supplies the information action. Focused editors own dictation. |
| 25 | Check project layout at 390 and 1280 pixels with the composer still present on return. |
| 26 | Show numeric measurements without including body text in diagnostics. |
| 27 | TestProjectBubbleControls checks the draft, controls, measurement count and reused turn ID. TestProjectChatViewport covers keyboard heights. |
| 28 | GUI owner. [Return checks](../../journal/2026-12-25.md#message-information-return) use synthetic data. Confirm physical D-pad behavior separately. |

## PR-09.playback · Read a project message aloud

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-09.playback r1. |
| 2 | Play and Stop appear on a selected project bubble with a supported player. |
| 3 | Projects → project conversation → selected user or reply row. |
| 4 | Select the message and start or stop reading. Stay in the open conversation. |
| 5 | Hear the selected message while the agent continues to work independently. |
| 6 | The Android host provides PlayMessage and MessagePlaying. A host missing either callback omits the button. |
| 7 | Require a visible nonblank source for the addressed project and thread. |
| 8 | The client owns playback. Use the selected passage layout or matching preview when available. |
| 9 | chat-message / play and stop target the selected row. Neither operation writes to the checkout. |
| 10 | Poll the player for completion. Reattach the Stop button only to the same playing ID. |
| 11 | Check prompts, Markdown replies and available preview separately. |
| 12 | Play changes to Stop. Switching messages stops the previous player before starting the next. |
| 13 | No model, shell or permissions dialog opens. |
| 14 | If speech cannot start, the inactive host status must restore Play. |
| 15 | The button reflects the current reading until the host reports inactive. |
| 16 | No speakable text means no new request. Omit the control without a player. |
| 17 | Packaged playback does not need the owner to synthesize audio. |
| 18 | Drop the playing row on removal. An old Play action cannot follow a reused turn into another thread. |
| 19 | Keep the draft, pending generation and job ID. Playback is local and transient. |
| 20 | Restore Stop through a redraw when the same target is still present. |
| 21 | The selected row participates in the shared keyboard order. |
| 22 | D-pad should reach Play and activate Stop on the same row. |
| 23 | Tap to select the row and then activate playback. Preserve text selection. |
| 24 | Play message and Stop reading message use the same local handlers. |
| 25 | Check the 64 by 44 minimum button on narrow and wide layouts. |
| 26 | No audio, preview or message text in diagnostic output. |
| 27 | TestProjectBubbleControls uses simulated callbacks while a second turn remains pending. TestChatSpeech checks natural completion and replacement. |
| 28 | Display and Android owners. [Return checks](../../journal/2026-12-25.md#message-information-return) do not measure device audio. |

## PR-17.playback · Playback while a turn is pending

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.playback r1. |
| 2 | Play toggles to Stop on the speaking message. |
| 3 | Conversation → selected message → Play. |
| 4 | Start with an earlier reply while another request is running. Activate Stop on the same row. |
| 5 | Stop speech and preserve the active generation, composer draft and selected thread. |
| 6 | Requires both host callbacks. The Android player is local to the display. |
| 7 | Resolve the current conversation and selected message before invocation. |
| 8 | Use the rendered passage text for a completed response. Match preview by job ID. |
| 9 | PlayMessage receives text to start and an empty string to stop. Model cancellation uses a separate command. |
| 10 | Poll MessagePlaying and reset button state on completion. A changed thread invalidates the target. |
| 11 | Independent controls for the speaking row and running turn. |
| 12 | Stop reading message is available for the active message. Select a different one to replace playback. |
| 13 | No confirmation or navigation is needed to stop local speech. |
| 14 | Verify an unavailable callback removes Play. Reject stale command addresses. |
| 15 | Check Play before starting, Stop while active and Play after completion. |
| 16 | A blank source cannot start playback. A missing preview falls back to the displayed source. |
| 17 | A local player finishing cannot report remote completion. |
| 18 | Remove the target when the conversation is no longer present. |
| 19 | No playback state belongs in the persisted job, approval or terminal record. |
| 20 | Do not replay the text on refresh. Check active and removed rows through a rebuild. |
| 21 | Use Tab to reach the playback control without changing the composer. |
| 22 | Controller activation toggles one control. Back retains the normal page hierarchy. |
| 23 | Use the row button without triggering submit, steering or text selection. |
| 24 | Distinguish Stop reading message from a turn command. Preserve dictation mode while editing. |
| 25 | Check narrow and wide layouts in [project playback](#pr-09playback--read-a-project-message-aloud) and [global playback](#ag-01playback--read-a-global-message-aloud). |
| 26 | Keep the selected message and synthesized samples inside the display process and host playback path. |
| 27 | TestChatSpeech, TestProjectBubbleControls and TestChatComposerPendingControlsAndContext cover the two independent state changes. |
| 28 | Display owner. See [bubble return](../../journal/2026-12-25.md#message-information-return). Device listening remains a separate check. |

## PR-17.draft · Unsent project message

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.draft r1. |
| 2 | Message labels the editable multiline draft beside the active submit control. |
| 3 | Projects → conversation → Message. |
| 4 | Focus the composer, edit, inspect a message or switch to Terminal and return to Chat within the same checkout. |
| 5 | Keep unsent input local and distinguish later edits from a submitted turn. |
| 6 | The project display owns the draft. Verify remote, local agent and local document conversations separately. |
| 7 | Require the current workspace, conversation and editor. Block stale input from a previous selection. |
| 8 | workspacePanel.message and the optional run selection belong to the current checkout and thread. |
| 9 | Typing edits the client draft. A send captures the argument and optional run for a distinct operation. |
| 10 | An acknowledgement consumes only matching fields. A timeout retains the last request for retry. |
| 11 | The draft and attached run label remain separate from the transcript and shell. |
| 12 | Allow editing while a response is pending. Check the current button label before activation. |
| 13 | Attach a run opens the project task history. Message information has a separate return path. |
| 14 | On denial remove inaccessible run details. Keep the unsent text where the conversation remains open. |
| 15 | The new composer starts blank. A pending receipt must not erase newer input. |
| 16 | Check text alone, attachment alone and both together. |
| 17 | After a timeout keep the draft and retry identity. Recheck the latest owner state before changing the request. |
| 18 | Discard protected selection after withdrawal. Never put a draft from one owner into a replacement workspace. |
| 19 | The display holds unsent input by thread and chat type within the current project. Restore it on return. A personal lock or workspace replacement discards drafts. |
| 20 | Restore the active caret and selection across compatible redraws. Do not refresh the transcript from a keystroke. |
| 21 | Focused editing owns arrows and selection shortcuts. Shift+Enter inserts a line. |
| 22 | Back opens the index. Check that Terminal and Chat keep separate drafts when switching panes. |
| 23 | Preserve the composer at keyboard height. Test touch selection and IME cancellation. |
| 24 | A focused editor receives dictation exclusively. |
| 25 | Check narrow keyboard and wide conversation layouts with the microphone slot reserved. |
| 26 | Use synthetic drafts only. Keep input, dictation and copied text out of logs. |
| 27 | TestProjectDraftDuringPost, TestWorkspaceChatReturn, TestRunAttachmentComposer and TestDirectionalChatEditingSurvivesRefresh. |
| 28 | Project display owner. [Delayed acknowledgement](../../journal/2026-12-25.md#delayed-project-acknowledgement) uses fixture replies. Physical interruption remains open. |

## PR-17.send · Submit a project message

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.send r1. |
| 2 | Send for an agent conversation. Post locally or Post to project for a local-format thread. |
| 3 | Projects → conversation → composer action. |
| 4 | Activate the button or submit from the editor. Observe the same conversation for acknowledgement. |
| 5 | Deliver a single turn to the selected owner and retain edits made after submission. |
| 6 | Agent requests require a ready model and supported scope. Local posting follows the checkout capability. |
| 7 | Resolve project, thread, current turn and owner permissions at activation. |
| 8 | The display sends a workspace request to the session owner. The owner stores a transcript and queues applicable agent work. |
| 9 | agent-post or post carries the turn and optional related run. The agent action uses chat-composer / send when eligible. |
| 10 | Refresh from the owner receipt. Pending turns use explicit Stop or Steer rules. |
| 11 | Place the submit control beside Message. Keep the run label outside the message text. |
| 12 | Require nonblank content for Send and check busy, model and context state. Disable duplicate submission while saving. |
| 13 | Keep model selection and run attachment on their own pages. |
| 14 | On rejection surface the owner error. Retain the exact request for an unchanged retry following a lost reply. |
| 15 | Show submission separately from queued, dispatching and finished states. |
| 16 | An empty next draft is distinct from an absent worker result. |
| 17 | Compare request identity before resubmitting. No route means no confirmed completion. |
| 18 | Withdraw protected run details on denial. Do not redirect a pending post to a different node. |
| 19 | An acknowledgement consumes the matching original text and run. Keep changed fields for the next request. |
| 20 | Use workspace updates and turn observations. Preserve the reading position above the bottom. |
| 21 | Enter and keypad Enter activate the current submit handler. Shift+Enter edits. |
| 22 | Tab and D-pad navigate to the button. Back must not submit. |
| 23 | A tap on the button invokes its handler. Confirm the first tap did not merely close the keyboard. |
| 24 | Use the active operation label and turn. Dictation cannot send a message while editing. |
| 25 | Verify composer alignment at narrow and wide sizes and with the keyboard open. |
| 26 | Keep submitted text and provider bodies out of diagnostic events. |
| 27 | TestProjectDraftDuringPost, TestChatComposerPendingControlsAndContext, TestRunAttachmentComposer and TestMeshChatHandoff. |
| 28 | Project and queue owners. [Delayed acknowledgement](../../journal/2026-12-25.md#delayed-project-acknowledgement) and [routed Stop](../../journal/2026-12-25.md#stop-with-an-offline-replica) are isolated checks. |

## PR-17.newline · Insert a line in a conversation draft

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.newline r1. |
| 2 | Shift+Enter in the Message field. There is no separate newline button. |
| 3 | Conversation → Message → text insertion at the caret. |
| 4 | Focus the shared multiline editor and hold Shift while pressing Enter. |
| 5 | Insert one line break without posting, steering or stopping a turn. |
| 6 | Applies to both conversation scopes with hardware keyboard events. Check Android IME behavior separately. |
| 7 | The enabled composer owns input. A terminal, dialog or another text field must keep its own keystrokes. |
| 8 | The local document surface updates the active draft and selection. |
| 9 | documentSurface.enter with Shift inserts a newline. No worker request or durable turn is created. |
| 10 | A draft update can change the context estimate. It cannot acknowledge or finish a job. |
| 11 | Keep logical lines distinct from visual wrapping. |
| 12 | Unmodified Enter and keypad Enter use the current submit action when enabled. |
| 13 | Native text composition remains inside the focused editor. |
| 14 | Do not submit a blank line as a prompt. Preserve the line break inside nonblank text on submission. |
| 15 | Immediate editor update with no loading state. |
| 16 | A leading or trailing blank line does not create another turn. |
| 17 | Offline editing does not require provider contact. Retry is a separate explicit action. |
| 18 | Avoid dispatching shortcuts into hidden or withdrawn editors. |
| 19 | Respect caret position, text selection, undo and clipboard behavior. |
| 20 | Editor and transcript scroll separately. Refresh must not move a typed line to another conversation. |
| 21 | Shift+Enter inserts a newline. Verify the keypad variant with a physical keyboard. |
| 22 | D-pad editing keeps input ownership. Confirm or Back must not generate a hidden newline. |
| 23 | Touch keyboard composition must preserve its text and focus through inset changes. |
| 24 | Focused speech input is dictation. Do not interpret typed lines as navigation commands. |
| 25 | Verify the multiline field at full height and with keyboard insets. |
| 26 | Record counts and state only, never draft contents. |
| 27 | TestPlanningSessionNavigation uses the shared handler and checks that the next Enter delivers exactly one multiline input. TestProjectDraftDuringPost checks retained newlines. |
| 28 | GUI owner. [Delayed acknowledgement](../../journal/2026-12-25.md#delayed-project-acknowledgement) covers the project draft. Physical keypad and IME checks remain separate. |

## PR-07.index · Project session history

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-07.index r1. |
| 2 | Back opens conversation history. Unsent draft rows show the creation time and a short identifier. |
| 3 | Projects → checkout → Chat → session history. |
| 4 | Use Back from the conversation, then select a saved title or a local draft. Return to this list from the composer. |
| 5 | Open the intended transcript without submitting, duplicating or moving pending work. |
| 6 | Agent sessions use a filesystem checkout. Local-format threads can also appear for document providers. |
| 7 | Require the current project, available history and correct thread type. Recheck draft actions after withdrawal and owner confirmation. |
| 8 | The owner supplies threads. The display merges unposted drafts from the current workspace without serializing them to the owner. |
| 9 | threads lists conversations. chat opens a saved row. chat-draft opens an unposted composer locally by project and thread ID. |
| 10 | Poll the current page and ignore responses to other project, thread and cursor combinations. |
| 11 | Local drafts appear first, newest ID first. Saved rows show the owner’s update time and status where available. |
| 12 | Select a row, Older sessions when a continuation is present, General on an eligible empty list or New conversation. |
| 13 | Selecting a local draft opens a composer directly. Saved sessions request their transcript. |
| 14 | If the owner already returned the same ID, suppress the local entry. A stale draft button must not reopen it. |
| 15 | Show a reading notice during the owner request. Disable unposted navigation until the page is available. |
| 16 | An empty saved list can still have unsent drafts. Preserve the distinction in the status text. |
| 17 | After contact loss retain typed content. Retry history through the same project. |
| 18 | Suppress local draft actions on project withdrawal, owner error or personal lock. Never restore an inaccessible attachment. |
| 19 | Keep unsent content by thread ID and type within the active workspace. Replacing that workspace ends the cache. |
| 20 | Pull to refresh only on the index. Page with the supplied cursor. |
| 21 | Tab to a session title, then activate. The status icon is separate. |
| 22 | D-pad reaches each title. Back from the selected conversation returns to history. |
| 23 | Tap the title. Scrolling across rows must not post a message. |
| 24 | The draft command title excludes entered text. Resolve the current action address before activation. |
| 25 | Check 390 and 1280 pixel layouts and titles wrapped beside the status column. |
| 26 | Do not use the message body for the accessible name, command description or logs. |
| 27 | TestUnpostedProjectDrafts, TestProjectDraftHistory and TestProjectDraftLock cover index commands, duplicate titles and identity transitions. |
| 28 | Project display and session owner. [Draft navigation](../../journal/2026-12-25.md#project-draft-navigation) covers isolated controls. Verify both platforms separately. |

## PR-07.older · Older project sessions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-07.older r1. |
| 2 | Older sessions. |
| 3 | Projects → checkout → Chat → history → Older sessions. |
| 4 | Activate the continuation below the current page. Open an older session from its returned row. |
| 5 | Reach owner history beyond the first page without creating a session. |
| 6 | Filesystem agent transcripts page separately from local-format threads. |
| 7 | Require a cursor for the selected project and no pending workspace operation. |
| 8 | projectgit.ChatHeaders reads owner transcript headers before the cursor. The project database supplies local threads. |
| 9 | workspace / older-chats requests threads with the previous cursor in Known. |
| 10 | The active history query retains its page boundary for subsequent refresh. Reject delayed responses for other boundaries. |
| 11 | Read up to 32 eligible headers in descending filename order. Keep stable session IDs even when titles match. |
| 12 | Offer Older sessions only with a continuation. A full last page can require one more read. |
| 13 | Selecting a returned title opens the conversation. |
| 14 | A missing or invalid header should produce a visible read error. Never repair history by posting. |
| 15 | Indicate that the saved session list is being read. |
| 16 | A short page clears the cursor. Do not infer another agent session from local-format entries. |
| 17 | Retry against the original owner. A previous page cannot confirm the status of newer work. |
| 18 | On denial clear owner rows and the continuation. A different checkout has its own history. |
| 19 | No draft is sent by paging. |
| 20 | Apply the response to the current page. Refresh must keep the selected boundary. |
| 21 | Keyboard activation uses the same workspace request as pointer activation. |
| 22 | D-pad reaches the continuation after the session rows. Back follows the current page hierarchy. |
| 23 | Scroll to the end before tapping. Check drag cancellation on the last row. |
| 24 | Older sessions resolves in the selected project. Dictation stays in focused editors. |
| 25 | Check that the bottom rows can scroll clear of the microphone in narrow mode. |
| 26 | Do not log titles, transcript paths or draft contents. |
| 27 | TestHundredSessionsCanWaitWhileOneFinishes checks header paging. TestWorkspaceAgentSession checks workspace visibility. |
| 28 | Owner and display teams. [Overlapping history](../../journal/2026-12-25.md#packaged-display-with-overlapping-session-ids) seeded 35 project transcripts. Verify the last page separately. |

## PR-07.new · New project conversation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-07.new r1. |
| 2 | New conversation uses a plus icon in the conversation toolbar and a text button in history. |
| 3 | Projects → project → Chat → New conversation. |
| 4 | Use the plus, the history button or the command for the intended checkout. Back opens history. |
| 5 | Start a blank composer with a distinct ID, preserving other unsent input in this workspace. |
| 6 | Filesystem checkouts support agent threads. A document-provider project uses local-format posting. |
| 7 | Require an active eligible project. Suppress creation during a pending workspace request. |
| 8 | The display generates the ID. The session owner receives the first post only after explicit submission. |
| 9 | workspace / new-thread opens the composer. agent-post or post performs a subsequent submission. |
| 10 | An unposted draft has no owner transcript to poll. Refresh an acknowledged session from its owner. |
| 11 | Show the title, empty message area and appropriate submission and model controls. |
| 12 | No inherited message, attachment or previous turn. Expose rename after an agent session is saved. |
| 13 | Back opens the index. A nonempty unposted draft can be resumed there. |
| 14 | If creating an ID fails, report the error. Do not reuse a previous thread to submit. |
| 15 | No network delay is required to create the draft. |
| 16 | With no saved messages show how to start the session. |
| 17 | Creation does not imply connectivity. Preserve retry identity if the first response is lost. |
| 18 | Changing checkout or losing the personal session discards display-local drafts. |
| 19 | Retain typed text when opening another conversation in the same project. Ignore late edits from detached fields. |
| 20 | Do not schedule refresh or history creation from an empty draft alone. |
| 21 | Tab or keyboard activation opens the composer. Enter in the editor follows submission rules. |
| 22 | D-pad reaches the plus and Back. Verify that a second activation allocates a different ID. |
| 23 | Tap the plus separately from the neighboring title or pencil. |
| 24 | New conversation includes the project name. A focused editor receives dictation. |
| 25 | Exercise the toolbar and empty draft at phone and desktop widths. |
| 26 | No draft excerpts in the directory. Retain no unrelated workspace buffer with retry data. |
| 27 | TestOwnerTitleAndCatalogNavigation and TestUnpostedProjectDrafts exercise fresh IDs and local resumption. |
| 28 | Display owner. [Draft navigation](../../journal/2026-12-25.md#project-draft-navigation) uses fixture replies and an injected request recorder. |

## PR-07.general · General project thread

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-07.general r1. |
| 2 | General |
| 3 | Projects / open project / Chat / General |
| 4 | Empty history button or chat destination. Return to the index. |
| 5 | Read the project's ordinary thread and let the user compose a message. |
| 6 | Shared project display. Distinguish ordinary entries from agent session headers. |
| 7 | Require the selected project and current access. Resolve the project again on command activation. |
| 8 | Workspace chat reads the owner's project entries for chat:General. |
| 9 | Opening reads only. Post uses an entry ID and validates any related run in this project. |
| 10 | Refresh after posting. Discard results for a replaced workspace. |
| 11 | Render the conversation and composer in the available detail pane. |
| 12 | Show General on an empty settled index. Disable a second request during submission. |
| 13 | Back returns to history. |
| 14 | Reject blank posts and unavailable attached runs. Preserve the draft on failure. |
| 15 | Wait for history before presenting the empty fallback. |
| 16 | A missing page due to error must not imply empty history. |
| 17 | Distinguish a pending local message from a confirmed agent response. |
| 18 | Hide unavailable project actions after withdrawal. Clear drafts on personal lock. |
| 19 | Keep input separate from agent drafts even if a thread name matches a session ID. |
| 20 | Use the entry page from the selected project. Avoid automatic posts while scrolling. |
| 21 | Move focus from history to conversation controls. Editor owns typed input. |
| 22 | D-pad selects General. Back must not submit. |
| 23 | Tap the row once and check vertical scroll does not activate it. |
| 24 | Resolve chat by project ID and General. Disambiguate matching project paths. |
| 25 | Check the empty fallback remains reachable above phone insets and in the desktop detail pane. |
| 26 | Do not include message text or attached run contents in diagnostics. |
| 27 | TestProjectDraftHistory checks display switching. TestOwnerTitleAndCatalogNavigation covers related saved-session navigation. |
| 28 | Workspace owner. Check the empty index and action provider under pending and failed reads separately. |

## PR-07.rename · Edit project session title

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-07.rename r1. |
| 2 | Edit session title (✏), Session title, Save title |
| 3 | Projects / Chat / saved agent conversation / Edit session title |
| 4 | Header pencil or workspace command. Return to the same session. |
| 5 | Change the title without changing the session address. |
| 6 | Shared project GUI for saved agent sessions. |
| 7 | Require an available project, current saved agent session and idle workspace. |
| 8 | Use the owner description as the initial value and optimistic base. |
| 9 | Save sends agent-rename with original title, session ID and requested title. |
| 10 | Refresh the owner title after acknowledgement. Refresh before retry on conflict. |
| 11 | One text field followed by Save title. |
| 12 | Prepopulate with the current title. Ignore whitespace-only save. |
| 13 | Back cancels the form without a rename. |
| 14 | Trim input. Accept a repeat of the current description. Reject a changed base when the requested value differs. |
| 15 | Keep progress visible until the workspace reply. |
| 16 | Leave the conversation accessible if title validation fails. |
| 17 | On a lost reply read the owner state before resubmitting changes. |
| 18 | Remove stale actions on project loss or a switch to an unposted thread. |
| 19 | A title edit must leave the message draft intact. Only Save title persists the change. |
| 20 | Use the same ID on the next history read. Avoid duplicate rows. |
| 21 | Check Tab and Shift+Tab between the field and Save title. Arrows edit the text. |
| 22 | D-pad reaches the pencil and Save title outside text editing. Back cancels. |
| 23 | Tap pencil, edit, then explicitly save once. |
| 24 | Use workspace rename-thread for the project. Focused speech goes into the title. |
| 25 | Check long titles with a narrow toolbar and a wide project pane. |
| 26 | Provide the accessible name Edit session title. Keep titles out of traces. |
| 27 | TestWorkspaceAgentSession and TestOwnerTitleAndCatalogNavigation exercise related owner and catalog behavior. |
| 28 | Workspace owner. Retain separate checks for concurrent renames, keyboard order and stale form submission. |

## PR-07.fork · Fork a project reply

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-07.fork r1. |
| 2 | Fork here |
| 3 | Projects / Chat / saved conversation / selected reply |
| 4 | Reply details or selected message command. Success opens an independent conversation. |
| 5 | Copy recorded turns through the chosen answer without rerunning the recorded work. |
| 6 | Requires ForkChat support and an eligible completed answer. |
| 7 | Match the current project, session and selected turn. Require owner access. |
| 8 | Owner reads the source transcript and checks source and turn on retry. |
| 9 | Submit agent-fork with a new destination ID. No tool or model submission. |
| 10 | On success open only if still viewing the same source. Refresh history to find the new session later. |
| 11 | Details action, operation notice and destination transcript. |
| 12 | Allow one fork request at a time. |
| 13 | Open the copied conversation on acknowledgement, with Back to history. |
| 14 | Reject an invalid destination or missing source. Do not overwrite a different fork. |
| 15 | Display Creating fork… while awaiting the reply. |
| 16 | No eligible reply means no fork action. |
| 17 | After a lost response retry the same address with the same destination ID. |
| 18 | Show unavailability or owner rejection. Do not switch projects on a delayed reply. |
| 19 | Source remains unchanged. Destination receives its own description and saved history. |
| 20 | Retain the source position on failure. Do not replay work while paging. |
| 21 | Focus the selected reply controls. Activate Fork here once. |
| 22 | Check D-pad access and Back from details. |
| 23 | Tap the action separately from message scrolling and text selection. |
| 24 | Resolve chat-message fork against the selected reply only. |
| 25 | Check the action and retry notice fit narrow and wide layouts. |
| 26 | Keep source content and copied tool results out of diagnostics. |
| 27 | TestOpenForkFromReply covers the GUI flow. TestMeshAgreement exercises owner behavior through the terminal continuation fixture. |
| 28 | Chat and workspace owners. Keep packaged project navigation and device acceptance distinct from fixture results. |

## PR-17.history · Return to session history

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.history r1. |
| 2 | Back in project chat, Back to sessions in compact planning, Session history on desktop planning |
| 3 | Projects / Chat or Apparat Global Planning Agent / conversation |
| 4 | Use Back from the conversation or select the desktop history pane. |
| 5 | Resume a specific conversation without sending a turn. |
| 6 | Project history is scoped to the checkout. Global history is scoped to the signed-in user. |
| 7 | Resolve the active owner, session and current permission before entering the transcript. |
| 8 | Read project threads from the owner. Global history merges saved headers with current results by ID. |
| 9 | Project reads use threads and chat or agent-chat. Global uses SavedPlanningView and the synchronized view. |
| 10 | Retain selected transcript and draft during a header refresh. Suppress stale page commands. |
| 11 | Each row has a title, status and last update. Compare equal names using stable IDs. |
| 12 | Offer Refresh and an explicit way to create another conversation. |
| 13 | Back from message information returns to its bubble before leaving the transcript. |
| 14 | Discard delayed selections if the source row or project was replaced. |
| 15 | Display the owner read status while loading. |
| 16 | Do not present a failed list as an empty list. |
| 17 | Reopen after an interrupted read. Preserve existing content where permitted. |
| 18 | Withdraw owner rows on denial. Do not restore cached command targets from an older project list. |
| 19 | Keep unsent text separate from history titles. Check scope changes with matching IDs. |
| 20 | Page project history with the returned cursor. Preserve the desktop planning list position. |
| 21 | Check the focus route into an item and back to the composer. |
| 22 | Use D-pad selection and Back without entering text. |
| 23 | Scroll through history without sending an accidental row click. |
| 24 | Resolve Resume by global session ID and project Chat by project and thread. |
| 25 | Check compact Back at keyboard height and split desktop navigation. |
| 26 | Do not expose transcript excerpts in diagnostics. |
| 27 | TestProjectHistorySelection, TestDesktopPlanningSessionSelectionAndResize and TestPlanningSessionNavigation cover selection behavior. |
| 28 | Display owners. [Packaged project history](../../journal/2026-12-25.md#packaged-project-history-on-0295) used a private desktop and synthetic history. |

## PR-17.new · Start another conversation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.new r1. |
| 2 | New conversation in Projects and New session in global planning (➕) |
| 3 | Chat toolbar or session history |
| 4 | Plus or the corresponding new session command. Back opens history. |
| 5 | Present an empty composer without contacting a provider. |
| 6 | Project and global chat with their respective draft owners. |
| 7 | Require an available workspace for the project route. Check the active personal session on global entry. |
| 8 | Assign a local session identity. The first submitted turn creates owner history. |
| 9 | A project uses a fresh ID. Global planning can reuse the current untouched empty composer. |
| 10 | Do not add a duplicate row when an owner header confirms the draft. |
| 11 | Use an empty transcript and composer with scoped model controls. |
| 12 | Check New conversation stays bound to its project through deferred events. |
| 13 | Open the conversation. Do not start a terminal command. |
| 14 | Do not replace another checkout after a delayed project callback. |
| 15 | No model progress indicator before submission. |
| 16 | Omit untouched empty drafts from saved history. |
| 17 | Opening a draft does not require an inference response. Check send status separately. |
| 18 | Clear private composer state on identity change. |
| 19 | Preserve other session drafts. Verify unsubmitted drafts separately from durable outbox entries. |
| 20 | Avoid a history fetch on each keystroke. |
| 21 | Place focus in the new conversation without accidental Enter. |
| 22 | Reach the plus from the header or history and return with Back. |
| 23 | Keep the plus accessible near long titles. |
| 24 | Use New planning session or New conversation for the named project. Focused dictation remains text input. |
| 25 | Check compact and wide controls, including the desktop history header. |
| 26 | Use the full accessible label for the glyph. No message text enters a draft row. |
| 27 | TestWorkspaceChatReturn, TestUnpostedProjectDrafts and TestPlanningSessionNavigation cover new and empty composers. |
| 28 | Display owners. [Project draft navigation](../../journal/2026-12-25.md#project-draft-navigation) covers recovery before first submission in Projects. TestPlanningUnsentHistory covers global recovery at both widths. |

## PR-17.rename · Change the conversation title

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-17.rename r1. |
| 2 | Edit session title (✏), Session title in Projects or Title in planning, Save title |
| 3 | Conversation header / Edit session title |
| 4 | Pencil or title action. Return to the edited session. |
| 5 | Change the description while keeping the same conversation ID. |
| 6 | Saved project agent sessions and global planning sessions. |
| 7 | Require the matching owner and session. A pending workspace request excludes another submission. |
| 8 | Start from the displayed title. Pass the original description as the base for an owner rename. |
| 9 | Use agent-rename or global-rename. A planning session with no turns updates its local title only. |
| 10 | Show the owner's result and refresh the history description. |
| 11 | A single title field and explicit save. |
| 12 | Keep the existing title when entering the form. |
| 13 | Back returns without saving. Native single-line entry on supported platforms. |
| 14 | Ignore blank input. Global planning rejects line breaks and titles over 512 bytes. |
| 15 | Keep the pending owner save separate from assistant progress. |
| 16 | A failed save cannot create another session. |
| 17 | Re-read the current description on concurrent change. |
| 18 | A stale project button cannot apply the edit to a replacement session. |
| 19 | Protect the unsent message while editing the independent title. |
| 20 | Do not scroll the conversation to a different session during save. |
| 21 | Check Tab and Shift+Tab and preserve arrow key text editing. |
| 22 | D-pad opens the pencil and reaches Save title. Back cancels. |
| 23 | Verify a single tap activates only the intended field or button. |
| 24 | Disambiguate Edit planning session title from Edit session title in a project. |
| 25 | Check the pencil beside a clipped title in phone and desktop headers. |
| 26 | Keep full titles available to the editor and out of diagnostic events. |
| 27 | TestProjectTitleSelection covers the active target and owner base. TestPlanningSessionNavigation checks the planning toolbar. |
| 28 | Display owners. [Packaged history](../../journal/2026-12-25.md#packaged-project-history-on-0295) exercised the desktop project title form. Native title interaction still needs independent evidence. |

## PR-12.open · Open a project document

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-12.open r1. |
| 2 | File path, Select all, Copy selection and Edit where allowed |
| 3 | Projects / checkout / Files / selected file |
| 4 | Open a file row. Back returns to its containing directory. |
| 5 | Read the intended path without placing it in edit mode. |
| 6 | Shared viewer for supported local and worker files. Check platform folder grants separately. |
| 7 | Require the current owner and read grant. An administrator-only edit restriction still permits authorized viewing. |
| 8 | Workspace read returns the opening revision. For local files reconcile pending saves before consulting the private draft. |
| 9 | Read by project ID and path. A read alone never writes the checkout. |
| 10 | On return from a save or draft discard, refresh from the owner. |
| 11 | Show the relative path, read-only or recovery notice and document contents. |
| 12 | Allow selection and copy. Offer editing only when writable. |
| 13 | File options belong to the local viewer. Editing is a separate state. |
| 14 | If the stored draft base differs from the saved file, show a conflict and retain draft text. |
| 15 | Use pending project status until the read completes. |
| 16 | An empty file is a successful read. Preserve empty lines. |
| 17 | Show a failed read separately from an empty body. Reopen after reconnect. |
| 18 | A denied file read clears cached lines, base and selected path. Check delayed reads on withdrawal. |
| 19 | Treat recovered draft text as private. Typing in the viewer cannot alter the file. |
| 20 | Scroll through a long multiline document and check Back restores the directory. |
| 21 | Verify keyboard selection and Copy without modifying the viewer. |
| 22 | D-pad reaches Edit and the copy controls. Back must not trigger Save. |
| 23 | Check text selection and scrolling separately from row activation. |
| 24 | Use Files for the checkout and verify the current path before selecting Edit. Check directory coverage for viewer actions. |
| 25 | Check the path and read-only notice wrap on phones and at larger font sizes. |
| 26 | Exclude file contents, clipboard data and sensitive paths from test output. |
| 27 | TestDocumentViewEditSave verifies view mode and opening revision. TestMemberOpensRemoteFileReadOnly checks restricted access. |
| 28 | Workspace owner. Verify both owner types and denied reopen in the deployed clients. |

## PR-12.edit · Enter document editing

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-12.edit r1. |
| 2 | Edit, Document, Undo, Redo, Paste |
| 3 | Projects / Files / selected path / Edit |
| 4 | Open from the writable viewer or the path-specific Edit command. Cancel returns to viewing. |
| 5 | Revise a private document buffer while preserving the opening content and revision. |
| 6 | Built-in multiline editor. External exchange depends on platform capabilities. |
| 7 | Require write eligibility, an idle workspace and a document outside edit mode. |
| 8 | Capture the original lines and base. Scope the draft to the open project and path. |
| 9 | Entering Edit resets undo and redo. A draft change requests draft persistence. |
| 10 | Invalidate pending discard confirmation on text change. |
| 11 | Keep the path, save controls, multiline field, selection and edit tools accessible. |
| 12 | Select all and Copy selection operate on the same surface in both modes. |
| 13 | External editing uses a separate working copy. Check the returned revision before import. |
| 14 | Surface draft persistence errors with the edited text still present. |
| 15 | Do not accept overlapping edits while a workspace mutation is pending. |
| 16 | Allow entry in an empty document and preserve line breaks. |
| 17 | Check private draft recovery before retrying an interrupted owner save. |
| 18 | Freeze edits and cancel input composition when write access changes. |
| 19 | Local draft persistence can clear a draft whose content matches the opening digest. Save remains explicit. |
| 20 | Preserve the live editor on rebuild. Keep the caret in view after a paste. |
| 21 | Check keyboard cut, copy, paste, Undo and Redo. Text input owns arrow keys. |
| 22 | Verify D-pad traversal outside the field and return without implicit submission. |
| 23 | Select text by touch or pointer. Check the keyboard does not cover the insertion point. |
| 24 | The workspace-edit address uses project ID and path. Dictation belongs to the focused editor. |
| 25 | Check wrapping, long lines, desktop resize and keyboard-height layout. |
| 26 | Avoid logging input text, external copy locations and clipboard contents. |
| 27 | TestDocumentViewEditSave covers undo and redo. TestDocumentControlLifetime checks rendered keyboard and D-pad activation and delayed clicks after replacement or closure. TestExternalDocumentRoundTrip covers the returned copy. |
| 28 | Workspace owner. Verify physical IME, controller and grant loss during editing separately. |

## PR-12.save · Save an edited file

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-12.save r1. |
| 2 | Save or Save to followed by the remote host |
| 3 | Projects / Files / Document / Save |
| 4 | From the active editor. Acknowledgement returns to the containing directory. |
| 5 | Write the intended version once and preserve a competing edit. |
| 6 | Built-in editor with local storage or the authorized owner service. |
| 7 | Require an active writable edit and no pending workspace operation. |
| 8 | Bind project, path, base revision and text to the save transaction. |
| 9 | Send save with a transaction ID. The local runtime prepares a pending record before writing and then records the outcome. |
| 10 | Reconcile pending saves on reopen. Check the directory listing after successful save. |
| 11 | Show the owner-specific button and save result with the selected path. |
| 12 | Do not allow overlapping saves while pending. |
| 13 | On conflict return to the draft and make Compare with saved file available. |
| 14 | A reused local transaction ID requires identical path, base and result digest. A prior conflict retains its reason. |
| 15 | Wait for acknowledgement before clearing the editor. |
| 16 | An empty file can be a deliberate result. Check input length separately from a missing response. |
| 17 | Inspect the owner's revision after a lost reply. On a missing private reply, retry explicitly from the same editor with identical inputs and verify the operation ID. A changed revision or new edit starts a new request. |
| 18 | Enforce owner permission again before applying changes. Check lease expiry during the operation. |
| 19 | Finish a local transaction even after request cancellation. Do not erase unrelated drafts. |
| 20 | Reload the parent directory after success. A read can reconcile an interrupted transaction. |
| 21 | Keyboard focus must reach Save from the editor without turning Enter inside the text into a save. |
| 22 | Activate Save once by controller. Verify directory focus on return. |
| 23 | Test a double tap against a delayed owner and verify one effect. |
| 24 | Naming a project or file must not save it. Verify explicit action eligibility in the command directory. |
| 25 | Check long owner names, small display heights and large type. |
| 26 | Record operation outcome and counts without file text or private paths. |
| 27 | TestDocumentViewEditSave, TestAttachedMeshSaveRecovery and TestMeshWorkspaceSaveRecovery exercise local and routed acknowledgement. TestDocumentSaveRetry, TestMissingSaveResponse and TestAttachedLostSaveReply cover a lost private response. |
| 28 | V03 and V20. [Physical edits](../../journal/2026-12-24.md#physical-concurrent-edits-and-withdrawal) cover one worker setup. Check target release and other owners separately. |

## PR-12.diff · Compare a draft with its saved file

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-12.diff r1. |
| 2 | Compare with saved file and Keep draft against reviewed revision |
| 3 | Projects / Files / Document / review after an error |
| 4 | From a writable edit with a report. Return to editing before Save. |
| 5 | Show the saved version alongside the current private draft and bind the next review to that version. |
| 6 | Built-in file review for owners that support compare and rebase. |
| 7 | Require an active writable editor. Recheck owner authorization on each read. |
| 8 | The compare response supplies the current checkout text and its revision separately from the original base. |
| 9 | Compare reads the file. Rebase requires the returned revision and records a draft against that base. |
| 10 | Invalidate review when the file changes again. Require another comparison. |
| 11 | Keep the document visible and show the owner's current contents in the report. |
| 12 | Offer Compare before review and Keep draft only after receiving a comparison base. |
| 13 | Return to explicit Save after accepting a base. Never apply the draft just by viewing differences. |
| 14 | A mismatch must explain that the checkout changed again. Check recovery without replacing the live buffer. |
| 15 | Keep the active draft while waiting for the owner response. |
| 16 | Compare a deliberately empty saved file as well as a partial or denied reply. |
| 17 | Preserve the user's draft through a transport interruption. Retry a failed review. |
| 18 | Freeze the editor on loss of write permission and offer reopening the saved copy. |
| 19 | The displayed edit wins over earlier persisted text in the comparison response. |
| 20 | Scroll the saved contents separately from caret movement in the editor. |
| 21 | Check focus traversal from the comparison action to the reviewed revision action. |
| 22 | Check D-pad return to Compare after another revision change. |
| 23 | Dismiss the keyboard and inspect both versions before acting. |
| 24 | Focused speech edits the draft. A navigation command cannot accept a revision. |
| 25 | Verify report wrapping in narrow layouts and independent scrolling at desktop size. |
| 26 | Keep comparison text out of logs. Use a synthetic owner changing revisions in tests. |
| 27 | TestDocumentReviewRetry and TestDocumentReviewDemotion cover changed revisions and permission loss. |
| 28 | V20 workspace owner. [Packaged conflict recovery](../../journal/2026-12-24.md#0260-delivery-and-packaged-conflict-recovery) is desktop evidence. Verify the same sequence on hardware. |

## PR-12.discard · Cancel an edit or discard a stored draft

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-12.discard r1. |
| 2 | Cancel, Discard changes?, Discard draft and Confirm Discard draft |
| 3 | Projects / Files / Document or local File options |
| 4 | Cancel in the live editor or Discard draft in local file options. Return to file viewing. |
| 5 | Undo the current editing session or explicitly remove the stored draft for this path. |
| 6 | Cancel is shared. The file options route is local. |
| 7 | Require the selected checkout and document. Block editor cancellation during a pending mutation. |
| 8 | Cancel retains the opening text and revision. Local discard addresses the draft by project and path. |
| 9 | Cancel restores the original buffer and updates draft storage when necessary. Confirmed discard clears the draft and reads the checkout. |
| 10 | Invalidate the cancel confirmation after further typing. Refresh the viewer after discard. |
| 11 | Show confirmation on the same action with wording appropriate to the operation. |
| 12 | Unmodified Cancel returns immediately. Changed text requires a second activation. |
| 13 | File options is a child of the local viewer. Check Back without confirming. |
| 14 | Verify each confirmation remains bound to the document on which it was offered. |
| 15 | Wait for draft restoration before leaving the editor. |
| 16 | An originally empty file must return to empty content. Absence of a draft must not delete a file. |
| 17 | On failed draft restoration retain the edited buffer and explain the error. |
| 18 | Remove stale file options after grant loss. Do not release private draft contents to another user. |
| 19 | Cancel input composition, clear review state and rebuild the viewer on successful cancellation. |
| 20 | Reopen to distinguish the original recovered draft from current saved bytes. |
| 21 | Verify Tab order and explicit confirmation after keyboard edits. |
| 22 | D-pad reaches Cancel and the second confirmation. Back must not accept it. |
| 23 | Check deliberate taps and intervening text edits separately. |
| 24 | A voice navigation result cannot confirm a discard. Verify directory availability independently. |
| 25 | Keep the full confirmation visible on a phone and in the desktop detail pane. |
| 26 | Avoid recording contents of either version in recovery logs. |
| 27 | TestDocumentViewEditSave checks changed-buffer confirmation and original text recovery. TestLocalWorkspaceOffline exercises local files. |
| 28 | V20 workspace owner. Exercise explicit stored draft removal and stale confirmation on a disposable checkout before acceptance. |

## PR-11.delete · Delete a local working file

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.delete r1. |
| 2 | Delete followed by the relative path, then Confirm Delete and the same path |
| 3 | Projects / Files / document / File options |
| 4 | Open a local writable file and enter File options. Back abandons the request. |
| 5 | Remove only the selected working file after explicit confirmation. |
| 6 | Local checkout. Check platform document provider capabilities separately. |
| 7 | Require an available checkout, the active file options page and an idle workspace. |
| 8 | The selected path and opening digest identify the reviewed version. |
| 9 | Only the confirmation button issues delete. File removal and staging a deletion are separate operations. |
| 10 | Refresh Changes after success. Reopen the containing folder to verify absence. |
| 11 | Display the relative path in both button states. |
| 12 | Review file deletion focuses the button. First activation changes the label. |
| 13 | Back returns to the document without accepting a confirmation. |
| 14 | Reject a replaced path or base. For a filesystem checkout the owner rereads the leaf and checks the opening digest. |
| 15 | Allow only one pending workspace operation. |
| 16 | Verify a missing file produces an error without modifying another path. |
| 17 | If a reply is lost, inspect the folder before retrying. |
| 18 | Reject stale controls after project withdrawal. |
| 19 | Check any private draft separately before confirming deletion. |
| 20 | A directory refresh must not act on the previously selected row. |
| 21 | Use Tab to reach the action. Repeated activation of the first button cannot confirm. |
| 22 | D-pad confirm selects the first step. Verify the replacement button before confirming. |
| 23 | Double click the original button and check that no request reaches the owner. |
| 24 | Review file deletion resolves the current address and only moves focus. |
| 25 | Verify that a long relative path is readable at both layout widths. |
| 26 | Do not log names or contents. Use temporary files only for actual removal tests. |
| 27 | TestWorkspaceConfirmationTarget checks the button and command. TestWorkspaceFileAndArtifactProtection covers owner boundaries. |
| 28 | V20 workspace owner. [Repeated activation](../../journal/2026-12-25.md#workspace-confirmation-before-redraw) used a recorder. Keep real device acceptance separate. |

## PR-11.confirm · Review a workspace operation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.confirm r1. |
| 2 | Confirm followed by the operation, or Discard changes? for a dirty editor |
| 3 | File options, document editing, branch detail or conflict review |
| 4 | First activation asks for confirmation. A separate rendered button accepts it. |
| 5 | Ensure that one double click cannot cross a confirmation step. |
| 6 | Shared Projects navigation and in-place confirmation. |
| 7 | Resolve the current project and page again. Refuse pending or withdrawn targets. |
| 8 | Bind the target to the checkout, path, revision and selected branch where applicable. |
| 9 | Confirmation state is local. Only the second control invokes the existing operation. |
| 10 | Moving to another page clears confirmation. Input changes invalidate dirty cancellation. |
| 11 | Display the affected action with its new label. |
| 12 | Keep focus-only commands distinct from explicit acceptance. |
| 13 | Back exits without accepting. Check return focus. |
| 14 | Do not accept an event queued by the preceding widget after the new state appears. |
| 15 | A second click on the confirmed control cannot send a concurrent request. |
| 16 | Missing targets must not become implicit defaults. |
| 17 | Recheck the owner result after interruption before another operation. |
| 18 | Withdraw buttons and directory entries when their project disappears. |
| 19 | Cancelling dirty edits restores the opening buffer. Discard draft is a separate operation. |
| 20 | Check that a refresh cannot apply a confirmation to another path. |
| 21 | Tab to the button and inspect the label before activating it. |
| 22 | Check D-pad navigation after a rebuild and Back between steps. |
| 23 | Exercise queued events before a redraw at both widths. |
| 24 | Review navigation moves focus only. Re-resolve a previous address after changing the target. |
| 25 | Inspect 390 and 1280 pixel layouts. Preserve touch size with wrapped labels. |
| 26 | Use text confirmation and an accessible name. Keep private file data outside traces. |
| 27 | TestWorkspaceConfirmationTarget and TestDocumentCancelConfirmation exercise delayed input. TestTaskOutputControls covers an independent artifact action. |
| 28 | Display owner. [Workspace confirmation](../../journal/2026-12-25.md#workspace-confirmation-before-redraw) records fixture scope. Verify physical controller input separately. |

## PR-14.switch · Switch the checkout branch

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-14.switch r1. |
| 2 | Switch branch, then Confirm Switch branch |
| 3 | Projects / Files / Changes / Branches / selected branch |
| 4 | Select a branch name. Back returns to Branches. |
| 5 | Switch the selected checkout to the intended local branch without losing changes. |
| 6 | Local Git workspace. No remote fetch or push. |
| 7 | Require active project access and a clean index and working tree. |
| 8 | Use the branch name read from the repository and resolve it again for checkout. |
| 9 | Only the second button issues switch. A successful switch refreshes project metadata. |
| 10 | Reload Changes and verify the current branch on the project heading. |
| 11 | Show the selected name above the action. |
| 12 | Review branch switch focuses the button. A fresh confirmation performs the operation. |
| 13 | Back from branch detail abandons the selection. |
| 14 | Validate the branch reference and reject a dirty working tree or index. |
| 15 | Wait for checkout and project list reload before issuing another request. |
| 16 | No selected branch means no switch. Keep the empty or failed list distinguishable. |
| 17 | Re-read the active branch after an interrupted response. |
| 18 | Remove the review action after withdrawal or selection change. |
| 19 | Preserve local work. Do not stash or force checkout. |
| 20 | Reload branch names on re-entry. A stale button cannot switch to a different selection. |
| 21 | Use keyboard selection and verify the focused control before confirm. |
| 22 | D-pad traverses the list and reaches switch on the child page. |
| 23 | A repeated click on the original button cannot confirm. |
| 24 | Review branch switch resolves to the visible branch and moves focus only. |
| 25 | Verify long names remain legible on narrow screens. |
| 26 | Exclude private references from diagnostics. Test only with temporary repositories. |
| 27 | TestWorkspaceConfirmationTarget covers changed targets. TestWorkspaceGitActions exercises checkout in a fixture. |
| 28 | Projects owner. Verify switches between different branches and refusal with local changes on both clients. |

## PR-14.conflict · Review and resolve a Git conflict

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-14.conflict r1. |
| 2 | Review conflict, Resolve using saved file and Confirm Resolve using saved file |
| 3 | Projects / Changes / selected file / conflict |
| 4 | Open from review of a conflicting path. Back returns to the file review. |
| 5 | Replace conflict stages for just the selected file with the reviewed working copy. |
| 6 | Local Git index with unmerged stages. |
| 7 | Require current checkout access and the reviewed path and revision. |
| 8 | Read the index stage numbers and hashes. Include eligible bounded text from each stage. |
| 9 | Conflict is a read. Confirmed resolve updates the index under its lock. |
| 10 | Refresh Changes on success and verify whether other paths remain unresolved. |
| 11 | Display stages separately from the working file used to resolve them. |
| 12 | A conflict cannot be resolved with ordinary Stage file. |
| 13 | Back does not choose a side or change the index. |
| 14 | Check changed working content, a busy index and missing entries. Retain other paths. |
| 15 | Prevent overlap while the index request is pending. |
| 16 | Large or unsupported blobs may show only stage metadata. |
| 17 | Inspect the current index after interruption before retrying. |
| 18 | Do not act on a stale confirmation after project loss. |
| 19 | Use the saved working file. Keep private unsaved edits separate. |
| 20 | Scroll the report and verify the selected path before acting. |
| 21 | Verify confirm is distinct from keyboard navigation through the report. |
| 22 | D-pad and Back must leave unresolved stages intact until accepted. |
| 23 | A double click before redraw must not resolve the file. |
| 24 | Review conflict resolution focuses the relevant button and never changes the index. |
| 25 | Check report scrolling and confirmation labels at both layout widths. |
| 26 | Do not record file data or merge messages in diagnostics. |
| 27 | TestWorkspaceGitActions constructs three index stages. TestWorkspaceConfirmationTarget checks explicit acceptance. |
| 28 | V20 Git owner. Confirmed resolution and a subsequent commit require independent checks. |

## PR-13.changes · Changed file list

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-13.changes r1. |
| 2 | Changes and Clean working tree |
| 3 | Projects / Files / Changes |
| 4 | Use Changes on the local Files page or its project command. Back returns to Files. |
| 5 | Distinguish working copy changes from staged changes before choosing a file. |
| 6 | The Files page offers this route for a local checkout. |
| 7 | Require project availability. Recheck access on every Git request. |
| 8 | Workspace changes reads repository status for the selected project. |
| 9 | Opening this page sends a read. It cannot modify the Git index. |
| 10 | Requery after stage, unstage, resolve, switch, delete or commit. |
| 11 | Sort paths by name. Show Staged, Unstaged, Staged + unstaged or Conflict. |
| 12 | Offer file review and separate History, Branches and Save history controls. |
| 13 | Selecting a row opens review with its path and status flags. |
| 14 | Ignore unsafe paths. Display read errors independently from status. |
| 15 | Clear the previous change list before loading. |
| 16 | Display Clean working tree only for a completed empty result without a report. |
| 17 | Refresh before acting after an interruption. An unavailable checkout does not imply a clean tree. |
| 18 | Remove commands when the project is unavailable or withdrawn. |
| 19 | Review leaves private editor drafts and working files intact. |
| 20 | Check list position when a mutation removes the selected row. |
| 21 | Navigate between rows and history links with Tab and the arrow keys. |
| 22 | Verify D-pad traversal through the full list and Back to Files. |
| 23 | Dragging a long change list must not select a path. |
| 24 | Changes for the selected project uses the project ID. Distinguish equal project names. |
| 25 | Check wrapped paths and status at 390 and 1280 pixels. |
| 26 | Use text for stage state. Avoid recording filenames. |
| 27 | TestDirectoryStatusScope and TestWorkspaceGitActions cover related owner queries and mutations. |
| 28 | V20 workspace owner. Verify staged and unstaged changes together on the rendered clients. |

## PR-13.review · Review a changed file

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-13.review r1. |
| 2 | The chosen path, its diff and eligible actions |
| 3 | Projects / Files / Changes / selected path |
| 4 | Choose a changed path. Back returns to Changes. |
| 5 | Bind review to the observed contents before offering an index change. |
| 6 | Local checkout through the project Git adapter. |
| 7 | Require a current path inside the checkout. |
| 8 | The owner returns a digest or a deletion marker after verifying absence. |
| 9 | Review reads the selected path and computes the diff. |
| 10 | Reset the previous base when entering a different review. |
| 11 | Show the relative path, action choices and diff text. |
| 12 | Stage an unstaged change. Offer Unstage and Commit for staged paths. Offer Review conflict for unmerged files. |
| 13 | Commit and conflict review have separate pages. |
| 14 | Treat other read failures independently from a removed file. |
| 15 | Do not show index operations until the review returns a base. |
| 16 | Show the deletion case even though no current bytes remain. |
| 17 | A stale comparison requires opening the file again before staging. |
| 18 | Suppress operations after loss of workspace access. |
| 19 | A review cannot save the editor buffer or write an index entry. |
| 20 | Check scrolling through the complete diff and returning to the action group. |
| 21 | Verify Tab order on staged and partially staged changes. |
| 22 | D-pad Back returns to the change list without altering Git state. |
| 23 | Check selecting a file after scrolling versus starting a drag. |
| 24 | Resolve the project before navigating to Changes. Check individual file command coverage separately. |
| 25 | Verify readable line wrapping, long paths and touch targets in compact mode. |
| 26 | Keep diff bodies and file data out of traces. |
| 27 | TestWorkspaceGitActions exercises index state. TestWorkspaceGitPublicationRecovery checks a related interrupted publication. |
| 28 | V20 Git owner. Verify rendered review of deletion, mixed stage state and conflict separately. |

## PR-13.stage · Stage or unstage one file

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-13.stage r1. |
| 2 | Stage file and Unstage file |
| 3 | Projects / Changes / review |
| 4 | Activate the matching control for the selected path. Success returns to Changes. |
| 5 | Change the index entry for just one reviewed file. |
| 6 | Local project Git adapter. |
| 7 | Require a current checkout and reviewed path. Preserve conflicts until explicit resolution. |
| 8 | Use the opening digest or a deletion marker. Read the current index under its lock. |
| 9 | Stage, stage-deletion and unstage have separate owner actions. |
| 10 | Requery Changes on success. Inspect both index and working tree after an error. |
| 11 | Show both actions when a staged file also contains later edits. |
| 12 | Require the expected stage state. A deletion must remain absent. |
| 13 | Use the conflict page for unresolved index stages. |
| 14 | Reject changed file content, nonregular files, an unavailable index lock and a reappeared deletion. |
| 15 | Permit one pending mutation. |
| 16 | Unstaging a newly added path can remove its index entry while preserving the working file. |
| 17 | Check the index after a lost response before retrying. |
| 18 | Do not permit a delayed click to act on another project or page. |
| 19 | Unstage restores the entry from HEAD when present. Preserve other entries and file contents. |
| 20 | Verify updated flags after refreshing the change list. |
| 21 | Tab and Shift+Tab must distinguish Stage file from Unstage file. |
| 22 | Verify D-pad activation sends the selected action once. |
| 23 | Check delayed taps after switching the review target. |
| 24 | Check command coverage independently. Selecting Changes cannot stage a file. |
| 25 | Verify both actions remain visible when paths wrap. |
| 26 | Do not expose staged content in logs. |
| 27 | TestWorkspaceGitActions verifies unstage and staged deletion. TestWorkspaceGitPublicationRecovery covers the index publication boundary. |
| 28 | Git owner. Test lock contention and staged plus unstaged changes on a disposable checkout. |

## PR-13.commit · Commit the selected staged file

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-13.commit r1. |
| 2 | Commit…, Commit message and Commit file |
| 3 | Projects / Changes / file review / commit |
| 4 | Open from the staged file. Back returns to review. |
| 5 | Create a local commit for exactly the reviewed staged file. |
| 6 | Local Git checkout. No publication to a remote on this route. |
| 7 | Require the selected file to be staged, all conflicts resolved and no other staged path. |
| 8 | Verify the current digest and indexed blob or confirm the staged deletion. Read the current HEAD. |
| 9 | Commit takes the selected path, review base and message. Preserve valid merge parents. |
| 10 | Refresh Changes and the project catalog after the commit. Check History for the resulting ID. |
| 11 | Show the path and destination branch above the message. |
| 12 | Use a multiline field and an explicit Commit file button. |
| 13 | Return to review before changing the intended stage. |
| 14 | Reject blank messages, an occupied index lock, other staged paths and working bytes that differ from the staged version. |
| 15 | Wait for owner completion. Do not accept a second commit from a repeated action. |
| 16 | An unstaged or empty selection cannot create a commit. |
| 17 | Inspect History before retry after a lost response. Report leftover merge metadata separately from commit creation. |
| 18 | Do not commit after project withdrawal. |
| 19 | Preserve other working changes and private editor drafts. |
| 20 | Check the new commit at the top of history and the remaining status rows. |
| 21 | Enter inside the message editor inserts text. Tab out to activate the button. |
| 22 | Use D-pad to leave the editor and return to review. |
| 23 | Check keyboard dismissal and deliberate activation on touch. |
| 24 | Message dictation is input. A navigation command cannot commit. |
| 25 | Check long branch names, multiline messages and keyboard-height layout. |
| 26 | Keep author data, message and diff out of diagnostics. |
| 27 | TestWorkspaceGitActions commits a staged deletion. TestWorkspaceGitPublicationRecovery exercises interruption. |
| 28 | Git owner. Run only in temporary checkouts. Rendered message validation remains a separate check. |

## PR-14.history · Commit history

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-14.history r1. |
| 2 | History and commit titles with an eight-character ID prefix |
| 3 | Projects / Changes / History |
| 4 | Choose History or return from commit detail. Back returns to Changes. |
| 5 | Find a commit in the selected repository and preserve its full identity. |
| 6 | Local repository log from the project Git adapter. |
| 7 | Require access to the checkout and the current project context. |
| 8 | The owner reads up to 30 entries from the repository log. |
| 9 | History queries never alter refs, index or worktree. |
| 10 | Refresh after a commit or branch switch. |
| 11 | Show the first message line and a short ID in log order. Expand matching prefixes to full IDs. |
| 12 | Make valid commit rows selectable. Display notices separately. |
| 13 | Selection opens detail using the full object ID. |
| 14 | Do not interpret a status line as an arbitrary revision expression. |
| 15 | Display pending status while reading. |
| 16 | An unborn repository reports No commits yet. |
| 17 | Check history after a lost commit response before repeating work. |
| 18 | Clear unavailable project actions after grant loss. |
| 19 | Preserve pending document and chat edits. |
| 20 | Check scrolling to the thirtieth entry. Record the limit for longer histories. |
| 21 | Verify keyboard focus reaches duplicate titles individually. |
| 22 | Verify D-pad Back to Changes with no selected commit. |
| 23 | Check a scroll gesture cannot request a different commit. |
| 24 | Check navigation through Changes. Record direct history command coverage separately. |
| 25 | Keep the short ID readable alongside long subjects. |
| 26 | Do not record private commit subjects or author names in test traces. |
| 27 | TestWorkspaceGitActions checks retrieval of a known commit. Verify truncation and duplicate subjects separately. |
| 28 | Git owner. The current view has a bounded window. Longer history access requires separate acceptance. |

## PR-14.detail · Inspect a selected commit

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-14.detail r1. |
| 2 | Full commit ID, author and message |
| 3 | Projects / Changes / History / commit detail |
| 4 | Select a titled history row. Back returns to the log. |
| 5 | Display the exact commit selected even when several subjects match. |
| 6 | Local Git object lookup. |
| 7 | Require the same authorized checkout at selection. |
| 8 | Resolve all 40 characters from the row. The short ID is for presentation. |
| 9 | Send commit-detail with the full hash as the argument. |
| 10 | Discard the previous detail when changing the selection. |
| 11 | Show full ID, author, changed paths and message. Compare merges to the first parent and initial commits to an empty tree. |
| 12 | This is a read-only report. |
| 13 | Back to History is the return route. |
| 14 | Reject malformed IDs and missing objects. |
| 15 | Check the pending indication before the owner returns. |
| 16 | Do not fabricate details for notice rows or empty history. |
| 17 | Retry on the same repository after interruption. |
| 18 | Avoid carrying private details across a project change or lock. |
| 19 | Cannot mutate the commit or working files. |
| 20 | Show up to 256 paths within the 32 KiB list budget, count omissions and check scrolling back to the log. |
| 21 | Keyboard activation selects the focused row. |
| 22 | D-pad and Back must retain repository scope. |
| 23 | Select matching subjects by their distinct prefixes. |
| 24 | Use the current history row command and full ID. A stale row cannot select a different object. |
| 25 | Verify long hash wrapping and multiline text on the phone. |
| 26 | Keep commit messages and author names private. |
| 27 | TestWorkspaceGitActions checks an existing commit by full ID. |
| 28 | V20 Git owner. TestWorkspaceCommitPaths and TestWorkspaceGitSelection cover path limits and colliding prefixes. [Packaged 0.2.98](../../journal/2026-12-25.md#packaged-commit-detail-on-0298) showed the full ID and one added path. Phone wrapping remains open. |

## PR-14.branches · Local branches

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-14.branches r1. |
| 2 | Branches and local branch names |
| 3 | Projects / Changes / Branches |
| 4 | Open Branches. Back returns to Changes. |
| 5 | Choose the exact local branch for review before switching. |
| 6 | Local Git repository with no fetch on entry. |
| 7 | Require access to the selected checkout. |
| 8 | The adapter iterates local branch references and displays their short names. |
| 9 | Branches is a read. Only the separate switch action can change the current branch. |
| 10 | Reread after a branch operation. |
| 11 | One branch per selectable row in repository iteration order. |
| 12 | Selecting a name opens branch detail without switching. |
| 13 | Branch detail offers Switch branch and Back. |
| 14 | Reject an oversized listing with an explicit display limit error. |
| 15 | Keep navigation responsive while the owner reads refs. |
| 16 | Check empty repositories and distinguish no branches from a failed read. |
| 17 | Reopen after interrupted listing. Revalidate the selected ref on switch. |
| 18 | Do not apply an old branch selection to a different checkout. |
| 19 | Opening a branch does not alter the worktree or private drafts. |
| 20 | Check list scrolling with deeply nested branch names. |
| 21 | Traverse and activate one branch by keyboard. |
| 22 | Use D-pad and Back to leave detail without switching. |
| 23 | Scroll the list before selecting a name with a common prefix. |
| 24 | Review branch switch is available in detail. Navigation alone cannot change the branch. |
| 25 | Verify full names remain distinguishable on phones and wide displays. |
| 26 | Keep private branch names out of traces. |
| 27 | TestWorkspaceGitActions reads the branch list. TestWorkspaceConfirmationTarget checks switch review. |
| 28 | Projects owner. Measure list limit behavior and duplicate suffixes independently. |

## PR-11.older · Read more directory entries

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.older r1. |
| 2 | More files and Next directory page |
| 3 | Projects / Files / active directory |
| 4 | Scroll below the visible rows. Back follows the directory hierarchy. |
| 5 | Reveal the rest of the current batch, then ask the owner for another page. |
| 6 | Local and owner-backed listings with an available page cursor. |
| 7 | Require the original project and directory, active access and an idle request channel. |
| 8 | The client exposes 24 rows at a time. The owner supplies a separate continuation. |
| 9 | More files advances the local row limit. Next directory page reads list with the owner cursor. |
| 10 | Restart from the first page on a new directory or fresh listing. |
| 11 | Path first, then eligible entries and the applicable continuation control. |
| 12 | Offer More files for remaining buffered rows. Offer Next directory page when the batch is exhausted and a cursor exists. |
| 13 | Selection stays in the listing. A directory entry opens its child page. |
| 14 | Check a cursor invalidated by a concurrent filesystem change. |
| 15 | Prevent overlapping page fetches. |
| 16 | Hide the continuation after the last batch. An empty list and a failed read need distinct status. |
| 17 | Restart listing after an expired cursor or stale route. |
| 18 | Discard withdrawn owner data. Do not carry the old directory cursor across projects. |
| 19 | Paging cannot save or discard the current document draft. |
| 20 | Check 23, 24 and 25 visible entries and a directory spanning several owner pages. |
| 21 | Verify keyboard traversal from the final visible row to the continuation. |
| 22 | Use D-pad to reach appended rows and Back to the parent. |
| 23 | Check scrolling can reach the final page without selecting another file. |
| 24 | Files navigation opens the checkout. Check paging command availability separately. |
| 25 | Check the last row remains reachable beside the floating microphone. |
| 26 | Keep opaque cursors and directory contents out of diagnostics. |
| 27 | TestDirectoryPaging covers the owner cursor. TestDirectoryItemsIncludeDirectChangesAndMissingSubtrees covers projected rows. |
| 28 | Workspace owner. Boundary sizes and physical paging remain separate from the owner test. |

## PR-11.file · Select a file row

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.file r1. |
| 2 | File glyph and filename with optional change marker |
| 3 | Projects / Files / directory / file row |
| 4 | Choose an ordinary entry or a tracked missing file. |
| 5 | Read the selected existing file in view mode or open the change review for a missing one. |
| 6 | Shared directory display and owner read operation. |
| 7 | Require read access on the selected checkout with no pending project operation. |
| 8 | Resolve the relative path beneath the active directory and clear its old opening base. |
| 9 | Request read for existing files and review for missing tracked paths. |
| 10 | Update directory markers separately from the owner listing. |
| 11 | Use the filename and change marker. Keep files visually distinct from folders. |
| 12 | Select with a single activation on a full-width row. |
| 13 | An ordinary row opens the viewer. File options on a local checkout is a separate child. |
| 14 | Treat deletion after listing as an owner read error. Never apply an earlier document base to a replacement. |
| 15 | Display progress while opening the file. |
| 16 | Allow an empty document. A missing tracked leaf belongs in review. |
| 17 | Reopen the listing after disconnect before choosing a replacement. |
| 18 | Read-only membership permits viewing eligible files. Clear previously visible data on denial. |
| 19 | Viewing must not implicitly enable edits. |
| 20 | Return to the containing directory and verify markers after owner invalidation. |
| 21 | Select using keyboard focus and Enter outside a text field. |
| 22 | Check D-pad opens exactly the focused file and Back returns to Files. |
| 23 | Dragging the listing suppresses activation. |
| 24 | Use the checkout Files address. Check individual row command discovery independently. |
| 25 | Wrap long filenames beside the icon with a touch height of at least 44 layout units. |
| 26 | Use textual change markers in addition to color. Do not log paths. |
| 27 | TestMemberOpensRemoteFileReadOnly and TestDirectoryItemsIncludeDirectChangesAndMissingSubtrees exercise both entry types. |
| 28 | V20. [Packaged file review](../../journal/2026-12-25.md#packaged-workspace-confirmations-on-0297) used synthetic local content. |

## PR-11.folder · Navigate folders and local options

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.folder r1. |
| 2 | Folder glyph and name ending with /, ../ and Folder options |
| 3 | Projects / Files / active directory |
| 4 | Select a child folder or the parent row. Back ascends one level. |
| 5 | Keep browsing inside the chosen checkout. |
| 6 | Local and worker directories. Folder options belongs to local projects. |
| 7 | Resolve the active checkout and its read grant on every page request. |
| 8 | The directory path is relative to the project. Virtual directories can represent missing tracked subtrees. |
| 9 | List the selected directory or derive its missing tracked entries from repository status. |
| 10 | Stop obsolete folder status requests when navigating. Rebind the visible watcher. |
| 11 | Display the current path and an optional parent row before directory items. |
| 12 | At the root omit the parent row. Local options include New file, New folder and Repository details. |
| 13 | Folder options opens a child page. Back returns to the listing. |
| 14 | Reject unsafe project-relative paths and unsupported filesystem entries. |
| 15 | Display the active status check separately from directory data. |
| 16 | Show an empty directory without leaking the previous folder's rows. |
| 17 | Refresh the intended folder after route recovery. |
| 18 | Project withdrawal must cancel live reads and invalidate the listing. |
| 19 | Opening a folder cannot stage files or start a task. |
| 20 | Reset the visible row count on entry. Request later pages within that same directory. |
| 21 | Keyboard focus can reach the parent row or Back before the first entry. |
| 22 | Use D-pad to descend and return to the root. |
| 23 | Use distinct folder and file glyphs and allow list scrolling without activation. |
| 24 | Resolve Files by project. Verify folder-specific command support independently. |
| 25 | Preserve wrapped nested paths on a narrow display. |
| 26 | Keep private paths out of diagnostic events. |
| 27 | TestDirectoryItemsIncludeDirectChangesAndMissingSubtrees and TestFailedFolderReplacesPreviousListing cover virtual directories and failure. |
| 28 | V20. Check physical navigation through nested directories after a route change. |

## PR-11.move · Rename or move a local file

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.move r1. |
| 2 | Rename or move, Destination path and Apply |
| 3 | Projects / Files / File options / Rename or move |
| 4 | Open from the local file viewer. Back exits the destination form. |
| 5 | Move the selected file without replacing an existing destination. |
| 6 | Filesystem checkouts on Linux and Android use no-replace rename. Other filesystem targets can report safe move unavailable. |
| 7 | Require authorization to modify the current checkout and its original revision. |
| 8 | Use the original project-relative path, opening digest and proposed destination. |
| 9 | Apply sends move with the entered destination. Refresh the original parent on success. |
| 10 | Requery the directory before treating the new location as current. |
| 11 | One destination field and Apply. |
| 12 | Require explicit user input. Keep the source selection distinct from the destination. |
| 13 | Back must not submit the destination. |
| 14 | Validate the path against the project root and reject a stale source or collision. |
| 15 | Avoid a second mutation while the first move is pending. |
| 16 | An empty destination cannot be treated as a valid filename. |
| 17 | Inspect both paths before retrying an interrupted move. |
| 18 | Show permission failures and unsupported moves without reporting success. |
| 19 | Preserve unrelated working files. Check draft identity at the original path separately. |
| 20 | Update directory state only after the owner reply. |
| 21 | Move between destination and Apply with Tab and Shift+Tab. Arrows belong to the editor. |
| 22 | Use controller activation on Apply and verify Back cancellation. |
| 23 | Allow keyboard dismissal without submitting. |
| 24 | Dictate only into the focused destination field. No navigation command may apply the move. |
| 25 | Verify a long destination and a collision error at both layout widths. |
| 26 | Avoid logging either path. Use disposable directories to verify collisions. |
| 27 | TestWorkspaceFileAndArtifactProtection covers file boundaries. TestLocalWorkspaceOffline exercises the local workspace. |
| 28 | Git and workspace owners. Verify no-replace behavior, unsupported platforms and delayed form input separately. |

## PR-11.create · Create a local file or folder

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-11.create r1. |
| 2 | New file or New folder, Name and Apply |
| 3 | Projects / Files / Folder options / creation form |
| 4 | Choose the desired type from the current directory. Back leaves the form. |
| 5 | Create a new entry while preserving any existing entry at the selected path. |
| 6 | Local project storage. Check native provider behavior separately. |
| 7 | Require an available writable checkout and a valid current directory. |
| 8 | The workspace joins the proposed name to the directory and the owner validates the resulting path. |
| 9 | Apply sends create or mkdir. Filesystem files use exclusive creation. |
| 10 | New files open in the viewer. Folder creation requests the parent listing. |
| 11 | A single Name field precedes Apply. |
| 12 | Use the selected entry type. Never infer permission to overwrite. |
| 13 | Back cancels the page without creating anything. |
| 14 | Test blank input, a collision, separators, traversal attempts and links. |
| 15 | Prevent duplicate submission while pending. |
| 16 | An empty newly created document is valid. |
| 17 | Check the listing before retry after a lost response. |
| 18 | Show read-only and unsupported storage errors and keep existing files intact. |
| 19 | Create the entry before entering an edit. A new file begins empty. |
| 20 | Check visibility on a later page of a large directory. |
| 21 | Check keyboard focus on Name, Tab to Apply and reverse traversal. |
| 22 | Check D-pad between actions and Back from each form. |
| 23 | Verify tapping the field does not activate Apply. |
| 24 | Keep dictation in Name. Verify creation commands independently of Files navigation. |
| 25 | Check keyboard-height layout and wrapping of failure text. |
| 26 | Do not record private names. Test on temporary storage. |
| 27 | TestLocalWorkspaceOffline and TestWorkspaceFileAndArtifactProtection cover owner-side handling. |
| 28 | V20 owner. Verify the explicit form, collisions and recovery on the supported platform providers. |

## PR-18.picker · Choose a project model

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-18.picker r1. |
| 2 | Available models below Save for this chat, Set as project default and Cancel. |
| 3 | Projects, selected checkout, conversation, model picker. |
| 4 | Press the current model or Choose model… and return to that chat. |
| 5 | Identify an available text generator without submitting a turn. |
| 6 | Shared HUD modelCards in a project workspace with a modelStore. |
| 7 | An active conversation resolves to its project and session or General. |
| 8 | AvailableChatModels then ChatModelSettings read the choices and current assignments. |
| 9 | choose-model changes the tentative selection. No owner write. |
| 10 | pollChatModels replaces options after a successful read and resets on address change. |
| 11 | Sorted names with provider and node details for project rows. |
| 12 | Mark the selected row and project default. Disable unavailable models. |
| 13 | Save, default and Cancel are sibling actions. No system prompt. |
| 14 | Recheck availability before selection and again before writing. |
| 15 | Looking for models… precedes the first successful listing. |
| 16 | No text-generation models available leaves Cancel usable. |
| 17 | Show the read error and schedule a retry. Check stale inventory separately. |
| 18 | A withdrawn default grant must remove the default action. |
| 19 | Preserve the composer. A tentative row stays local until save. |
| 20 | Four-second read interval with a shorter error retry. Scroll within the detail. |
| 21 | Check tab order and Enter on differently named workers. |
| 22 | D-pad reaches choices. Back returns to the composer. |
| 23 | Wrap long labels and consume a tap only once. |
| 24 | Choose chat model opens the picker. Resolve choose-model by serialized model identity. |
| 25 | Exercise narrow full-width and split project detail with large fonts. |
| 26 | Read provider and worker context aloud only on explicit request. Keep private names out of logs. |
| 27 | TestPickerCatalogUsesStableTextModelIdentities and TestModelPickerTarget. |
| 28 | Workspace UI. Packaged 0.2.98 empty list passed. Check multiple live workers on mobile. |

## PR-18.save · Save the conversation model

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-18.save r1. |
| 2 | Save for this chat. |
| 3 | Project model picker, action above the available model rows. |
| 4 | Button or Chat / Model / Save returns on successful acknowledgement. |
| 5 | Change one chat while leaving its project default intact. |
| 6 | HUD with SaveChatModel and a loaded selection. |
| 7 | Current chat owner must permit the edit. Administrator rights are unnecessary for a session choice. |
| 8 | Read the displayed selection and previous session model at layout. |
| 9 | SaveChatModel sends the project, session, selected model and operation ID without Default. |
| 10 | A successful reply updates settings. A changed address abandons the old display state. |
| 11 | Single chat command. No sorting or units. |
| 12 | Disable Save during a write or without a usable choice. |
| 13 | No second dialog. Show Saving… in the picker. |
| 14 | Reject a delayed click after selection, stored model or address changes. |
| 15 | The first model read precedes enablement. |
| 16 | The empty list cannot issue a write. |
| 17 | Keep the picker on error. Retrying the same edit can reuse its operation. |
| 18 | A closed page or missing owner cannot redirect this write. |
| 19 | Keep the existing conversation and draft through the round trip. |
| 20 | Refresh the caption after acknowledgement. No paging. |
| 21 | Check Enter and reverse Tab from the default button. |
| 22 | A activates only the focused control. Block Back during submission. |
| 23 | Avoid a second write on a repeated tap during Saving…. |
| 24 | chat-model uses a save target derived from the displayed selection and session. |
| 25 | Check the full action label at 390 and 1280 pixels. |
| 26 | Do not expose operation data in the spoken label or diagnostics. |
| 27 | TestModelPickerTarget and TestPlanningModelPickerReturnsToDraft. |
| 28 | Workspace UI. Stale button and directory cases use a recorder. Physical interrupted writes remain open. |

## PR-18.default · Set a project model default

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-18.default r1. |
| 2 | Set as project default. |
| 3 | Project model picker beside the chat-only choice. |
| 4 | Use the scope action and return to the original conversation after acceptance. |
| 5 | Set this session and the initial selection for future project chats. |
| 6 | Project owner storage. Global uses the separate global default. |
| 7 | Require CanDefault and current administrator authority on the serving side. |
| 8 | The displayed ModelDefault carries the expected revision and operation. |
| 9 | SaveChatModel with Default sends the expected value and selected model. |
| 10 | Update on acknowledgement. A new default changes the action target. |
| 11 | One scope action and a role explanation for members. |
| 12 | Disabled without access, availability or while saving. |
| 13 | No escalation prompt. A member can still use the chat-only choice. |
| 14 | Refuse a delayed action after a revision change. Conflicts require a fresh attempt. |
| 15 | Wait for settings before enabling the action. |
| 16 | An empty inventory exposes no available write. |
| 17 | Show a refusal and retry after checking the current default. |
| 18 | Removing CanDefault removes the directory action. Verify independent owner refusal. |
| 19 | The edit carries its own operation ID. Changing scope starts another operation. |
| 20 | Re-read the project default when refreshing the model list. |
| 21 | Check disabled controls are skipped during Tab traversal. |
| 22 | Controller A uses the same authorization checks as the button. |
| 23 | Changing roles between render and tap must prevent the stale edit. |
| 24 | Set as default resolves a target bound to the selected model and observed default. |
| 25 | Keep project scope visible at phone and desktop widths. |
| 26 | No approval proof appears in action names or paths. |
| 27 | TestModelPickerTarget and TestPlanningModelPickerReturnsToDraft. |
| 28 | Workspace UI and model owner. Verify on-device admin withdrawal and concurrent writes before acceptance. |

## PR-18.cancel · Leave the model picker

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-18.cancel r1. |
| 2 | Cancel. |
| 3 | Project conversation model page, after the two save commands. |
| 4 | Use Cancel or workspace Back to return to conversation. |
| 5 | Leave the session and default unchanged. |
| 6 | HUD navigation works without an available model. |
| 7 | The originating project picker must still be open and idle. |
| 8 | Read picker address and saving state only. |
| 9 | closeModels returns to conversation and clears the tentative edit state. |
| 10 | Ignore callbacks for another address. A new open restores the stored selection. |
| 11 | One return command. No list. |
| 12 | Enabled during discovery and disabled during a save. |
| 13 | No prompt because the choice has never been submitted. |
| 14 | Back cannot undo an accepted owner change. |
| 15 | Wait only for a pending write. |
| 16 | Cancel remains reachable for zero models. |
| 17 | Leaving after a failed read needs no network. |
| 18 | Verify the chat stays closed after identity withdrawal. |
| 19 | Preserve the conversation draft and discard the tentative choice. |
| 20 | Restore conversation position. No model list cursor to persist. |
| 21 | Check reverse traversal and return focus to the chooser. |
| 22 | Back and B must take one navigation step. |
| 23 | Consume dismissal without sending the draft. |
| 24 | Cancel model selection uses chat-model and the current chat address. |
| 25 | Verify narrow and wide content remains stable on return. |
| 26 | Label the action Cancel. Keep unsent text private. |
| 27 | TestModelPickerTarget and TestPlanningModelPickerReturnsToDraft. |
| 28 | Workspace UI. Packaged Linux empty-list cancellation passed. Verify physical keyboard restoration. |

## PR-09.model · Current model below the composer

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-09.model r1. |
| 2 | Choose model… or the model name, with Unavailable when absent. |
| 3 | Projects → conversation → composer controls. |
| 4 | Press the caption or use Choose chat model. Return from PR-18.picker. |
| 5 | Report the saved model for the current conversation. |
| 6 | Project HUD uses the shared model picker. |
| 7 | Enable discovery only for the active workspace chat. |
| 8 | modelLabel checks the picker address and model reference. |
| 9 | Open chat-model for this project and session. No write. |
| 10 | Invalidate the caption after a settings change or a new workspace. |
| 11 | One label with space reserved for permissions and PTT. |
| 12 | Show the saved name even when its worker goes away. |
| 13 | PR-18.picker lists the alternatives. |
| 14 | Reject an old address before resolving the stored selection. |
| 15 | Show Choose model… during the initial read. |
| 16 | Keep the draft editable when there is no generator. |
| 17 | Opening the list can request an inventory refresh. |
| 18 | Do not imply administrator rights from a readable session. |
| 19 | The button reads the saved model. Picking a row alone does not change it. |
| 20 | Update with the picker cadence. No scrolling in the button. |
| 21 | Check Tab order from the composer and Enter to open. |
| 22 | D-pad moves among the controls. Back from the list restores chat. |
| 23 | Keep the touch target separate from permission and context controls. |
| 24 | chat-model choose resolves by checkout and thread. |
| 25 | Check caption truncation beside PTT and the permission icon. |
| 26 | Use the full choice in the list. Do not log project names. |
| 27 | TestPlanningModelPickerReturnsToDraft and TestModelPickerTarget. |
| 28 | V20. Packaged project placeholder passed. Verify saved caption after a physical reconnect. |

## PR-09.permissions · Review terminal authority

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-09.permissions r1. |
| 2 | Chat permissions with a lock, magnifier or eagle. |
| 3 | Project conversation → permissions modal. |
| 4 | Chat permissions opens the current mode list. Back to chat returns. |
| 5 | Choose how the agent may use the terminal in this conversation. |
| 6 | Requires an agent thread with a terminal pane. |
| 7 | Recheck terminal selection, host, environment and existing permission. Global also requires terminal ownership. |
| 8 | Read chat-terminal-permissions from the session owner. |
| 9 | chat-terminal-permission-set changes the mode. It does not approve a pending command. |
| 10 | Recheck the reviewed target when a pending read finishes. |
| 11 | Read-Only, Always Ask and Yolo each include a consequence. |
| 12 | Lock denotes read-only. Always Ask exposes separate command review. |
| 13 | The modal starts with Back to chat and a heading. |
| 14 | If a deferred change loses its target, review the new terminal again. |
| 15 | An outstanding read may delay a permission write. |
| 16 | Without a pane the permission icon is absent. |
| 17 | Check a changed host and a delayed read before retrying. |
| 18 | Disable Global choices on a display without terminal ownership. |
| 19 | A mode change is separate from exact command exceptions. |
| 20 | Scroll within the modal. No paged results. |
| 21 | Focus Back first and restore focus to the permission button. |
| 22 | Verify D-pad reaches all choices and Back leaves the mode unchanged. |
| 23 | A dismissed or replaced modal cannot issue a delayed write. |
| 24 | chat-terminal permissions opens review. The directory Back action exits it. |
| 25 | Compare 390 and 1280 layouts and check that consequence text wraps. |
| 26 | Preserve mode names alongside icons. Do not capture terminal content. |
| 27 | TestPermissionTarget and TestTerminalPermissionRefresh. |
| 28 | V20. Linux modal review passed. Test physical handoff and denial delivery separately. |

## PR-09.thinking · Conversation reasoning control

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-09.thinking r1. |
| 2 | Thinking. |
| 3 | Project conversation → composer control strip. |
| 4 | Open Thinking and return after choosing or dismissing. |
| 5 | Identify whether this model advertises reasoning options. |
| 6 | Shared HUD with worker capability reports. |
| 7 | Match the selected project model exactly and require fresh offerings. |
| 8 | thinkingLevels collects distinct valid values from current offerings. |
| 9 | thinking-picker opens the choice list without saving. |
| 10 | Refresh visibility after an inventory or model change. |
| 11 | One button beside context controls. |
| 12 | Hide for only false or no levels unless a prior override needs clearing. |
| 13 | PR-18.thinking describes the level menu. |
| 14 | Verify a delayed opener still targets the current model. |
| 15 | No separate request. Wait for the shared model listing. |
| 16 | Check unsupported and partially reported offerings. |
| 17 | Exclude stale worker choices. |
| 18 | Require the current chat and leave the model picker before opening. |
| 19 | No composer mutation on open. |
| 20 | Rebuild on capability changes. No pagination. |
| 21 | Tab to Thinking and open with Enter. |
| 22 | D-pad reaches the button. Back dismisses the menu. |
| 23 | Avoid overlap with the usage meter. |
| 24 | thinking-picker binds project, session and exact model. |
| 25 | Check bounds at compact and desktop widths. |
| 26 | Use a text label and explain the cost of higher levels. |
| 27 | TestThinkingButtonInRenderedChat and TestThinkingTarget. |
| 28 | V20. Synthetic worker capabilities checked. Mobile large type remains open. |

## PR-18.thinking · Choose a reasoning level

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-18.thinking r1. |
| 2 | Thinking with Use global default and advertised levels. |
| 3 | PR-09.thinking → selection menu. |
| 4 | Select a level or dismiss back to the invoking composer. |
| 5 | Apply a supported level to subsequent turns in this chat. |
| 6 | Agent chat with a selected model or an existing override. |
| 7 | Require a current address, model and advertised level for explicit selection. |
| 8 | Use the global preference when the session override is empty. |
| 9 | agent-thinking persists a saved project choice. An unsent chat changes locally. |
| 10 | A changed model digest invalidates the old action even with the same name. |
| 11 | List inherited preference first, then distinct worker values. |
| 12 | A check mark identifies the override or inheritance. |
| 13 | No extra dialog. Settings manages the global preference. |
| 14 | Keep boolean false distinct from a string named false. |
| 15 | Show the current level when opening the menu. |
| 16 | Allow restoration of inheritance if an override is no longer supported. |
| 17 | Remove expired explicit options on refresh. |
| 18 | Block a stale choice on chat switch or withdrawal of its offering. |
| 19 | Preserve text and existing turn snapshots. |
| 20 | Refresh the inherited caption when the global preference changes. |
| 21 | Check Enter on Off and reverse traversal to inheritance. |
| 22 | Back exits without changing the override. |
| 23 | Tap one row and verify one change. |
| 24 | chat-thinking uses a model-specific key and the typed level. |
| 25 | Contain the menu within chat at both widths. |
| 26 | Explain longer response times without recording prompt content. |
| 27 | TestThinkingTarget and TestThinkingButtonInRenderedChat. |
| 28 | V20. Fresh and expired offering tests passed. Verify synchronization on physical clients. |

## PR-09.context · Open the token window selector

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-09.context r1. |
| 2 | Context size · Model maximum, a numeric size or compact Max. |
| 3 | Project conversation → composer controls. |
| 4 | Use Context size to open PR-18.context and return to chat. |
| 5 | Show the effective token window for the next turn. |
| 6 | HUD context picker beside the usage meter. |
| 7 | An active agent thread supplies the model address. |
| 8 | Resolve chat override before the project default. |
| 9 | context-size-picker opens a local list. |
| 10 | Recalculate the caption when inheritance or selection changes. |
| 11 | Show K units in multiples of 1024. |
| 12 | Compact labels retain Context size metadata. |
| 13 | Window selection is separate from the usage breakdown. |
| 14 | Check that zero inherits and explicit maximum does not. |
| 15 | Build from the current model report without another query. |
| 16 | Model maximum remains meaningful without numeric limits. |
| 17 | Do not advertise a positive size beyond known capacity. |
| 18 | Validate a current session before accepting a choice. |
| 19 | Opening the picker leaves the draft untouched. |
| 20 | Refresh on model inventory or context change. One caption. |
| 21 | Check focus from neighboring model and permissions controls. |
| 22 | D-pad opens the same window list. Back dismisses. |
| 23 | Use a distinct target from the meter. |
| 24 | Open context-size-picker by project and session. |
| 25 | Check compact behavior below 600 available pixels. |
| 26 | Keep units and current value available in the menu. |
| 27 | TestRenderedContextSelection and TestContextTarget. |
| 28 | V20. Packaged Linux inherited maximum passed. Check compact Pixel with keyboard open. |

## PR-18.context · Save or inherit the context window

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-18.context r1. |
| 2 | Context size, Use project default, Model maximum and supported K sizes. |
| 3 | Project composer → Context size → save scope. |
| 4 | Choose inheritance directly or a window then its scope. |
| 5 | Apply the chosen window for subsequent turns. |
| 6 | Project or Global agent chat with context settings. |
| 7 | Only CanDefault or CanDefaultContext exposes a default write. |
| 8 | Use the observed model, current capacity and default revision. |
| 9 | agent-context stores an override. SaveChatModel writes a default and clears the saved override on success. |
| 10 | Re-read scope settings after acknowledgement. |
| 11 | List inheritance, maximum and eligible sizes from 8K through 1024K. |
| 12 | The current override carries a check. Offer Save for this chat independently. |
| 13 | Explicit choices open a second list of eligible scopes. |
| 14 | Recheck the selected model, default and capacity at invocation. |
| 15 | Read the current meter limits when building options. |
| 16 | Omit numeric choices when no limit is available. |
| 17 | A falling limit invalidates a previously visible oversized selection. |
| 18 | Recheck scope authority and reject a replaced chat. |
| 19 | A draft override stays local until submission. Preserve composer text. |
| 20 | Refresh the meter after a successful selection. No remote cursor. |
| 21 | Focus the initial choice and check Tab through both lists. |
| 22 | Verify Back from the scope decision does not save. |
| 23 | Consume the selecting tap without touching underlying controls. |
| 24 | chat-context-save and chat-context-default bind the model and observed default. |
| 25 | Keep the chooser within the chat bounds at phone and desktop widths. |
| 26 | Explain token units and scope without exposing the underlying prompt. |
| 27 | TestRenderedContextSelection and TestContextTarget. |
| 28 | V20. Simulated capacity drop and default changes passed. Verify a real two-display default race. |

## BO-02.welcome · Welcome

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-02.welcome r1. |
| 2 | Welcome · proposed L03 label, verify before adoption. |
| 3 | First run → installation → Welcome |
| 4 | Launch first run. Return to the installer on Cancel. |
| 5 | Explain persistent work, privacy, power and storage before setup. |
| 6 | Linux installer baseline. Shared graphical step pending. |
| 7 | Installation owner with private local paths. Check exclusive access before changing state. |
| 8 | node_first_run.configuration checks a versioned request before installation. |
| 9 | Configuration validation reads the profile without creating a root. |
| 10 | Recheck the installation and first-run receipt on re-entry. |
| 11 | Show detected roots and available routes by account. |
| 12 | Offer a non-writing inspection first. Require explicit choice to continue. |
| 13 | Return to the installation review after the step. No automatic elevation. |
| 14 | An unsafe or unrecognized profile cannot initialize a node. |
| 15 | Identify the current installation step before awaiting an owner response. |
| 16 | An absent receipt establishes no prior progress. |
| 17 | Support local preflight with no network. |
| 18 | Deny foreign ownership and leave unrelated data untouched. |
| 19 | Resume only the matching request. Keep committed records through cancellation. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Welcome. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Never disclose keys while listing installations. |
| 27 | TestTerminalIdentitySetup covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Compare first launch on a new host and one with multiple roots. |

## BO-02.adoption · Adopt existing installation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-02.adoption r1. |
| 2 | Adopt existing installation · proposed L03 label, verify before adoption. |
| 3 | First run → installation → Adopt existing installation |
| 4 | Choose an existing root from discovery. Back returns to the root list. |
| 5 | Reuse verified keys and data without merging roots. |
| 6 | Linux installer baseline. Shared graphical step pending. |
| 7 | Installation owner with private local paths. Check exclusive access before changing state. |
| 8 | node_lifecycle.inspect_root and the stopped installation inventory. |
| 9 | Fresh initialization refuses an existing root. Adoption requires independent continuity checks. |
| 10 | Recheck the installation and first-run receipt on re-entry. |
| 11 | Compare path, role, version and fingerprint for each candidate. |
| 12 | Offer a non-writing inspection first. Require explicit choice to continue. |
| 13 | Return to the installation review after the step. No automatic elevation. |
| 14 | Reject a missing key alongside existing state. Never select by newest timestamp. |
| 15 | Identify the current installation step before awaiting an owner response. |
| 16 | An absent receipt establishes no prior progress. |
| 17 | Require recovery if the chosen root changes before acceptance. |
| 18 | Deny foreign ownership and leave unrelated data untouched. |
| 19 | Resume only the matching request. Keep committed records through cancellation. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Adopt existing installation. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Redact user paths from diagnostics. |
| 27 | TestSetupContinuity covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Exercise two valid roots, one damaged root and cancellation. |

## BO-02.profile · Installation profile

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-02.profile r1. |
| 2 | Installation profile · proposed L03 label, verify before adoption. |
| 3 | First run → installation → Installation profile |
| 4 | Choose a role after preflight. Return to the profile summary. |
| 5 | Distinguish a worker from a desktop relay and disclose background work. |
| 6 | Linux installer baseline. Shared graphical step pending. |
| 7 | Installation owner with private local paths. Check exclusive access before changing state. |
| 8 | Format 1 accepts relay or a worker request with explicit interfaces, owner and protection. |
| 9 | initialize validates the request and staged generation. A dry run reports planned. |
| 10 | Recheck the installation and first-run receipt on re-entry. |
| 11 | Show intended role and required components. |
| 12 | Offer a non-writing inspection first. Require explicit choice to continue. |
| 13 | Return to the installation review after the step. No automatic elevation. |
| 14 | Relay requires a desktop generation. Unattended protection is specific to fresh worker setup. |
| 15 | Identify the current installation step before awaiting an owner response. |
| 16 | An absent receipt establishes no prior progress. |
| 17 | Keep setup private when a dependency is missing. |
| 18 | Deny foreign ownership and leave unrelated data untouched. |
| 19 | Resume only the matching request. Keep committed records through cancellation. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Installation profile. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Never display the raw setup request in error details. |
| 27 | TestFreshWorker covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Compare installer and GUI roles including a relay without compute. |

## BO-02.storage · Storage locations

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-02.storage r1. |
| 2 | Storage locations · proposed L03 label, verify before adoption. |
| 3 | First run → installation → Storage locations |
| 4 | Inspect release and data locations before staging. Return to preflight. |
| 5 | Keep program files, data, recovery and model capacity separate. |
| 6 | Linux installer baseline. Shared graphical step pending. |
| 7 | Installation owner with private local paths. Check exclusive access before changing state. |
| 8 | node_first_run.initialize validates destination relationships and parent directory. |
| 9 | Review paths and generation without creating data during dry run. |
| 10 | Recheck the installation and first-run receipt on re-entry. |
| 11 | Show each actual volume and required and available bytes. |
| 12 | Offer a non-writing inspection first. Require explicit choice to continue. |
| 13 | Return to the installation review after the step. No automatic elevation. |
| 14 | Reject nested release and data directories or a missing parent. |
| 15 | Identify the current installation step before awaiting an owner response. |
| 16 | An absent receipt establishes no prior progress. |
| 17 | Refresh free space before staging and after interruption. |
| 18 | Deny foreign ownership and leave unrelated data untouched. |
| 19 | Resume only the matching request. Keep committed records through cancellation. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Storage locations. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Keep private paths local to the owner. |
| 27 | TestDefaultRootAvoidsSourceDirectoryName covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Check volume pressure separately on program, backup and model stores. |

## BO-02.service · Local service

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-02.service r1. |
| 2 | Local service · proposed L03 label, verify before adoption. |
| 3 | First run → installation → Local service |
| 4 | After staging, connect to the private owner. Return on startup failure. |
| 5 | Prove the expected process owns the selected installation. |
| 6 | Linux installer baseline. Shared graphical step pending. |
| 7 | Installation owner with private local paths. Check exclusive access before changing state. |
| 8 | node_first_run.desktop compares desktop-status PID with the process it started. |
| 9 | Start the private service, attach the setup display and stop that temporary owner on exit. |
| 10 | Recheck the installation and first-run receipt on re-entry. |
| 11 | Separate temporary setup from ongoing supervision. |
| 12 | Offer a non-writing inspection first. Require explicit choice to continue. |
| 13 | Return to the installation review after the step. No automatic elevation. |
| 14 | Do not attach if the owner exits or the reported PID differs. |
| 15 | Identify the current installation step before awaiting an owner response. |
| 16 | An absent receipt establishes no prior progress. |
| 17 | Local setup can proceed without an available worker. |
| 18 | Deny foreign ownership and leave unrelated data untouched. |
| 19 | Resume only the matching request. Keep committed records through cancellation. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Local service. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Never include the local connection capability in a report. |
| 27 | TestDesktopServiceDiscovery covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Check supervisor restart and reconnect from the shared step. |

## BO-02.cancel · Cancel setup

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-02.cancel r1. |
| 2 | Cancel setup · proposed L03 label, verify before adoption. |
| 3 | First run → installation → Cancel setup |
| 4 | Leave before a write or close the interactive setup display. |
| 5 | Exit without silently discarding an existing installation. |
| 6 | Linux installer baseline. Shared graphical step pending. |
| 7 | Installation owner with private local paths. Check exclusive access before changing state. |
| 8 | The first-run receipt and stopped-root checks distinguish partial setup. |
| 9 | The desktop wrapper terminates its temporary owner on exit. It does not erase the root. |
| 10 | Recheck the installation and first-run receipt on re-entry. |
| 11 | Explain prior durable work and outstanding steps. |
| 12 | Offer a non-writing inspection first. Require explicit choice to continue. |
| 13 | Return to the installation review after the step. No automatic elevation. |
| 14 | Do not present cancellation as a rollback of recorded choices. |
| 15 | Identify the current installation step before awaiting an owner response. |
| 16 | An absent receipt establishes no prior progress. |
| 17 | Reopen the same setup after a lost client connection. |
| 18 | Deny foreign ownership and leave unrelated data untouched. |
| 19 | Resume only the matching request. Keep committed records through cancellation. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Cancel setup. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Do not show passwords in the interrupted-step summary. |
| 27 | TestInterruptedIdentitySave covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Try exit before and after each durable choice. |

## BO-02.resume · Resume setup

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-02.resume r1. |
| 2 | Resume setup · proposed L03 label, verify before adoption. |
| 3 | First run → installation → Resume setup |
| 4 | Reopen an interrupted request and return to its last verified state. |
| 5 | Avoid recreating keys or repeating completed setup. |
| 6 | Linux installer baseline. Shared graphical step pending. |
| 7 | Installation owner with private local paths. Check exclusive access before changing state. |
| 8 | first-run.json binds request digest, generation, installation and role. |
| 9 | Acquire the release lock, compare the catalog and verify any completed fingerprint. |
| 10 | Recheck the installation and first-run receipt on re-entry. |
| 11 | List recovered progress and the next unfinished operation. |
| 12 | Offer a non-writing inspection first. Require explicit choice to continue. |
| 13 | Return to the installation review after the step. No automatic elevation. |
| 14 | Reject a different request or a changed installation while waiting for the lock. |
| 15 | Identify the current installation step before awaiting an owner response. |
| 16 | An absent receipt establishes no prior progress. |
| 17 | Retries use matching inputs. Inspect mismatches before another attempt. |
| 18 | Deny foreign ownership and leave unrelated data untouched. |
| 19 | Resume only the matching request. Keep committed records through cancellation. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Resume setup. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Show continuity results without printing the receipt payload. |
| 27 | TestStartupUsesSavedProtection covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Compare GUI and CLI continuation after a second client intervenes. |

## BO-03.device · Apparat node keys

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.device r1. |
| 2 | Apparat node keys · verify native caption by platform. |
| 3 | First run → identity → Apparat node keys |
| 4 | Private display consent → Apparat node keys. Return to setup on denial. |
| 5 | Choose existing keys or initialize exactly one new device. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | Device manifest and key pointer under the installation root. |
| 9 | Create a new node identity only after the explicit setup choice. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | Separate recovery from Generate new keys. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | With previous state and a missing pointer enter recovery. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | An unreachable cluster does not imply the local key is missing. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Apparat node keys. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Show the public fingerprint separately from private key material. |
| 27 | TestMissingPointerOnlyOffersRecovery covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Check a damaged root on each supported OS. |

## BO-03.protection · Protect node key

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.protection r1. |
| 2 | Protect node key · verify native caption by platform. |
| 3 | First run → identity → Protect node key |
| 4 | Create a new node identity → Protect node key. Return to key setup. |
| 5 | Confirm the selected custody and subsequent unlock behavior. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | Device key store and the applicable OS credential backend. |
| 9 | Confirm protection, then persist the protected key. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | Show unlock requirements and repeat passphrase where required. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | Reject different confirmation values and unavailable protection. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | Retain the selected protection on reboot or backend failure. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Protect node key. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Mask both entries and prohibit logging the input. |
| 27 | TestStartupUsesSavedProtection covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Verify denial and backend loss on hardware. |

## BO-03.recovery · Recover node identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.recovery r1. |
| 2 | Recover node identity · verify native caption by platform. |
| 3 | First run → identity → Recover node identity |
| 4 | Open recovery from missing or unreadable key state. Cancel without replacing the key. |
| 5 | Recover only the expected device identity. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | Saved manifest, key pointer and independently supplied backup. |
| 9 | Check the recovered public identity before restoring the private store. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | Distinguish missing key, invalid backup and unavailable credential store. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | Reject a backup for another identity. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | Keep recovery available offline. Do not initialize a replacement on retry. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Recover node identity. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | No backup contents in screenshots or diagnostic bundles. |
| 27 | TestIdentityRejectsMalformedPrivateFiles covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Repeat backup rejection on mobile and desktop. |

## BO-03.hostname · Name this device

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.hostname r1. |
| 2 | Name this device · verify native caption by platform. |
| 3 | First run → identity → Name this device |
| 4 | Follow local identity setup or device rename and return to the same installation. |
| 5 | Choose a recognizable name while retaining the device ID. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | The installation hostname store owns the current label. |
| 9 | Save a label only after validation. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | Separate the display name from the immutable fingerprint. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | Reject invalid names and show the last accepted label. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | Rename does not require a worker round trip. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Name this device. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Avoid using a real hostname in published fixtures. |
| 27 | TestDeviceNameSetupPersists covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Verify keyboard dismissal and duplicate names after roaming. |

## BO-03.interfaces · Select network interfaces for Apparat to use

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.interfaces r1. |
| 2 | Select network interfaces for Apparat to use · verify native caption by platform. |
| 3 | First run → identity → Select network interfaces for Apparat to use |
| 4 | After identity setup open network selection. Revisit through Settings. |
| 5 | Enable only explicitly reviewed listener and transit scope. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | InterfaceSelection and current profile IDs determine the choice. |
| 9 | Save the checked profiles or save an empty selection for offline use. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | One row per profile with scope and current address. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | Refuse changed profiles and retain narrower existing grants on cancellation. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | Re-enumerate after address or link changes. Never substitute wildcard access. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Select network interfaces for Apparat to use. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Redact interface addresses in external evidence. |
| 27 | TestNetworkSetupAfterIdentity covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Compare the saved scope with active listeners after suspend. |

## BO-03.personal · Your Apparat identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.personal r1. |
| 2 | Your Apparat identity · verify native caption by platform. |
| 3 | First run → identity → Your Apparat identity |
| 4 | Proceed from the device flow to personal creation or unlock. Return with personal access locked on denial. |
| 5 | Keep device availability independent from personal authority. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | Personal profile and protected personal key are separate from the device store. |
| 9 | Create or unlock the intended profile and issue the display lease. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | Separate screen name, protection and confirmation. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | Deny a stale lease after the display closes. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | A local identity may unlock without a reachable worker. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Your Apparat identity. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | No private identity text in diagnostics. Use a generated profile for trials. |
| 27 | TestDesktopFirstUnlock covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Verify OS-specific enrollment and independent lock actions. |

## BO-03.enrollment · Join my existing cluster

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.enrollment r1. |
| 2 | Join my existing cluster · verify native caption by platform. |
| 3 | First run → identity → Join my existing cluster |
| 4 | Request enrollment and review the pending alert on Cluster. Return to device setup on expiry. |
| 5 | Allow joining or receiving an identity only with explicit authorization. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | Pending request and the current approving authority own admission. |
| 9 | Approve, deny or block the specific requesting device. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | Show the operation, device details and the five-minute validity period. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | Expire a stale request and reject a late decision. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | Reconcile an interrupted acknowledgement before trying again. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Join my existing cluster. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Do not require the operator to relay a secret through chat. |
| 27 | TestEnrollmentBoundary covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Verify simultaneous alert expiry and denial across physical displays. |

## BO-03.fingerprint · Device fingerprint

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-03.fingerprint r1. |
| 2 | Device fingerprint · verify native caption by platform. |
| 3 | First run → identity → Device fingerprint |
| 4 | Inspect the request details before deciding. Return to the current alert. |
| 5 | Distinguish devices that share a label. |
| 6 | Device or personal identity flow. Compare native and terminal paths. |
| 7 | Check local key custody and the requested identity before proceeding. |
| 8 | Use the public device identity of the current request. |
| 9 | Review only. The separate approval action must re-resolve the device. |
| 10 | Invalidate the view after identity or network scope changes. |
| 11 | Present the requesting device and intended cluster side by side. |
| 12 | Preserve any existing value until confirmation. |
| 13 | Keep any native prompt within the originating identity step. |
| 14 | Cancel on a mismatched device or a changed registration. |
| 15 | Keep the prompt pending until the identity owner returns. |
| 16 | Missing identity information must remain explicit. |
| 17 | Refresh the request if either endpoint loses contact. |
| 18 | On denial return without granting additional access. |
| 19 | Persist only confirmed choices. Clear transient secrets after use. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Device fingerprint. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | Preserve native editor ownership. No voice submission of secrets. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Never include private material beside the public fingerprint. |
| 27 | TestIndependentWorkerConfirmation covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Check narrow wrapping and a replaced device during review. |

## BO-04.hardware · Hardware inventory

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.hardware r1. |
| 2 | Hardware inventory · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Hardware inventory |
| 4 | After identity review open capabilities. Return to the compute summary. |
| 5 | Separate detected hardware from resources offered for work. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | Current node inventory, host observation age and worker authorization. |
| 9 | Read inventory without admitting the node to a pool. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Show CPU, RAM and disk by actual host and volume. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | Do not turn a stale capacity report into a readiness claim. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Retain the last observation with its age when contact fails. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Hardware inventory. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Use host labels and totals without unrelated filesystem paths. |
| 27 | TestInventoryDeviceView covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Compare a fresh report, offline host and a declined compute role. |

## BO-04.gpu · GPU readiness

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.gpu r1. |
| 2 | GPU readiness · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → GPU readiness |
| 4 | From capabilities inspect accelerators and return to the same host. |
| 5 | Distinguish enumerated GPU devices from actual model placement. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | Inventory adapter and the selected runtime probe. |
| 9 | Inspect VRAM and compatibility. A separate authorized test must identify the executing device. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Report accelerator, memory, driver and fallback state. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | A CPU response does not establish GPU allocation. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Explain missing drivers and keep an unprobed device pending. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm GPU readiness. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Do not copy raw hardware identifiers into telemetry. |
| 27 | TestKVMGPUInventory covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Verify actual allocation separately under the GPU host approval boundary. |

## BO-04.docker · Docker provider

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.docker r1. |
| 2 | Docker provider · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Docker provider |
| 4 | Review managed provisioning before creating anything. Back returns to provider choice. |
| 5 | Reuse only matching installation-owned containers and volumes. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | node_provider.prepare checks the local Docker socket and installation labels. |
| 9 | Explicit docker-nvidia setup checks CDI and the pinned image before local container creation. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Review volume, image digest, device access, restart policy and loopback port. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | Refuse unexpected mounts, privileges, broad bindings and unowned data. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Retain the installation for inspection after readiness failure. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Docker provider. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Do not display daemon environment variables or raw inspection records. |
| 27 | TestKVMGPUInventory checks inventory only. Use test_existing_cdi_checks_gpu_without_restart for the installer. covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Real provisioning and conflicting workload recovery require separate approval. |

## BO-04.ollama · Ollama endpoint

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.ollama r1. |
| 2 | Ollama endpoint · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Ollama endpoint |
| 4 | Choose reuse from provider review. Back returns without adopting a service. |
| 5 | Check metadata at the configured loopback endpoint. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | node_provider.inspect_api reads version and tags with bounded response sizes. |
| 9 | Existing mode queries metadata. It does not start a container. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Present port, model count and untested inference and external access. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | Reject redirects, malformed metadata and ports outside 1 through 65535. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Retry the identical request after the provider becomes reachable. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Ollama endpoint. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Report metadata counts without model prompts or credentials. |
| 27 | TestOllamaInventory and test_provider_first_run covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Repeat the synthetic 503 recovery with a real approved installation. |

## BO-04.models · Installed models

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.models r1. |
| 2 | Installed models · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Installed models |
| 4 | Follow provider review to the model list. Return to compute setup. |
| 5 | Explain what is installed and what still needs approval or storage. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | Provider tags and authorized model inventory by digest. |
| 9 | Existing first-run preparation does not pull models. Setup actions require their own selection. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Include type, context, download size and target disk headroom. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | An installed name alone cannot establish a supported workload. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Retain interrupted progress and offer a fresh retry where supported. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Installed models. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Use synthetic names in published examples. |
| 27 | TestMatrixSetupRetry covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Compare the first-run presentation with Models by Host under pressure. |

## BO-04.pools · Pool eligibility

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.pools r1. |
| 2 | Pool eligibility · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Pool eligibility |
| 4 | Review pool participation after capability selection. Return to the access summary. |
| 5 | Require independent authorization for scheduling and voting. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | Signed policy and the current admission state of the selected worker. |
| 9 | Inspect participation. Do not enroll a worker on the basis of provider detection. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Show membership, eligible roles, limits and pending approvals by pool. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | Refuse a stale approval after an authority change. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Explain pending policy or missing owner contact before retry. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Pool eligibility. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Do not expose private queue entries as evidence of eligibility. |
| 27 | TestInferencePoolEnrollment covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Check an offline voter, a disabled worker and a relay-only installation. |

## BO-04.verify · Verify setup

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.verify r1. |
| 2 | Verify setup · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Verify setup |
| 4 | Open readiness from the setup summary. Return to a failed step. |
| 5 | Separate local identity, provider metadata and reachable authenticated services. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | check_choices compares the stopped database with the approved request. |
| 9 | Check schema, saved profiles, owner reservation and selected port. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | List observed, skipped and untested checks individually. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | Mismatch leaves setup incomplete. Local installation alone does not prove routing. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Allow local completion with network status explicitly unprobed. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Verify setup. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Keep reports free of grant payloads and key references. |
| 27 | TestFreshWorker and test_config_and_dry_run covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Correlate the result with a fresh service process and client reconnect. |

## BO-04.finish · Finish setup

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.finish r1. |
| 2 | Finish setup · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Finish setup |
| 4 | From verification reconnect to the same installation. Headless users receive follow-up steps. |
| 5 | Confirm durable setup and service availability independently. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | The final first-run receipt records the verified fingerprint. |
| 9 | Finish initialization before separate activation and supervision. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Show version, effective host role, readiness and pending work. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | Reject a changed fingerprint when resuming completed setup. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Retry status after a process restart with the same installation. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Finish setup. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Only show a redacted summary outside the local owner session. |
| 27 | TestDesktopServiceDiscovery covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Close the setup client and check that authorized services survive. |

## BO-04.skip · Defer compute

| Field | Observation or acceptance check |
| --- | --- |
| 1 | BO-04.skip r1. |
| 2 | Defer compute · proposed L03 label, verify before adoption. |
| 3 | First run → optional compute → Defer compute |
| 4 | Skip optional provider work and return to verification. |
| 5 | Allow setup to complete without a provider installation or download. |
| 6 | Related Linux provider or Cluster control. Integrated wizard pending. |
| 7 | Use an authorized setup profile. Probe only the intended machine. |
| 8 | The validated worker request may omit provider. A relay has a separate profile. |
| 9 | Omit provisioning and leave independent existing installations alone. |
| 10 | Re-read current capability and policy before applying this choice. |
| 11 | Distinguish skipped checks from failed or passed probes. |
| 12 | Allow deferral. Never infer consent from detection. |
| 13 | Return to capability review with a separate readiness result. |
| 14 | A skipped step must not change device membership or start new work. |
| 15 | Show the probe in progress separately from any installation. |
| 16 | Keep unknown values distinct from zero and unavailable. |
| 17 | Preserve deferred status across restart until explicitly configured. |
| 18 | Check for permission loss before submitting a setup action. |
| 19 | Keep selected intent distinct from successfully configured state. |
| 20 | Revalidate on step return. Preserve an existing selection by identity. |
| 21 | Apply UI-02 initial focus and reverse traversal to the graphical step. |
| 22 | Use UI-01 and UI-02. Back must not confirm Defer compute. |
| 23 | Check tap isolation while the step changes or another prompt opens. |
| 24 | No wizard action assumed from a CLI operation. Verify any delivered address under UI-07. |
| 25 | Compare the step at narrow and desktop widths under UI-08. |
| 26 | Avoid recording a list of unrelated local providers. |
| 27 | TestFreshWorker and test_config_and_dry_run covers the related boundary. V19 requires a separate rendered comparison. |
| 28 | L03 · Verify re-entry from Settings without regenerating identity. |

## PR-02.device · Choose a device

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-02.device r1. |
| 2 | Choose a device |
| 3 | Projects → New Project. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Select which machine owns the checkout. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Allow discovery before choosing a host. |
| 8 | projectHosts combines local identity, personal devices and worker fingerprints. |
| 9 | chooseProject updates the host and increments the access revision. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | This device and named peers precede Repository source. |
| 12 | Show the selected owner even when filtering excludes its label. |
| 13 | Reveal only choices for the current step. |
| 14 | Reject a removed or relabelled owner. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | This device supplies a local choice without workers. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | After selection focus the source group. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-setup-host carries the host ID and visible device label. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestProjectSetupOwners and TestNewProjectFocusSequence. |
| 28 | V20. Repeat with a live host switch and an interrupted device connection. |

## PR-02.search · Search devices

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-02.search r1. |
| 2 | Search devices |
| 3 | Projects → New Project. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Limit the visible destination list without changing ownership. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Available before choosing a device. |
| 8 | Local search string and current projectHosts. |
| 9 | filterProjectHosts updates display state only. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Single-line query above matching hosts. |
| 12 | Use an empty value to restore the host list. |
| 13 | Native prompt when PromptValue is present, otherwise inline input. |
| 14 | Normalize pasted line breaks. Cancel the native prompt without selection. |
| 15 | Filter synchronously on the client. |
| 16 | No matching devices. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | The query persists only with the wizard. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | Initial focus goes to Search devices. |
| 22 | Keep arrows in the field during text entry. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | Focused input owns dictation. No separate search submission. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestNewProjectNativeSearchInitialFocus and TestNewProjectFocusSequence. |
| 28 | V20. Repeat with a live host switch and an interrupted device connection. |

## PR-02.public · Use no credentials

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-02.public r1. |
| 2 | Use no credentials |
| 3 | New Project → Bring in a repository → Clone from GitHub → Credentials. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Choose unauthenticated repository access. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | accountOptions reads the chosen host and current provider view. |
| 9 | Selecting public clears the account and invalidates a prior preview. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Show the current credential choice above provider options. |
| 12 | Use no credentials selects an empty account. |
| 13 | Reveal only choices for the current step. |
| 14 | Check the clone destination again after changing the account. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | Public access can remain selectable with no saved accounts. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-github-account public is scoped to the host. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestLockedKeyringCloneChooser and TestAccountLookupIsScopedToEachTransfer. |
| 28 | V20. Repeat with a live host switch and an interrupted device connection. |

## PR-02.private · Use GitHub as @account

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-02.private r1. |
| 2 | Use GitHub as @account |
| 3 | New Project → Clone from GitHub → Credentials. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Choose a saved account on the machine that will clone. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | GitProviders reports the accounts available on the selected device. |
| 9 | A selected account changes the form and clears the preview. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Show provider, account and enrollment limitations separately. |
| 12 | Refresh credential providers or select a listed account. |
| 13 | PR-03.enrollment covers adding access. |
| 14 | Recheck the worker access revision before accepting the account. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | No account must not imply a missing Git installation. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | Show keyring or enrollment restrictions without revealing a credential. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-github-account binds host, provider and account. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestLockedKeyringCloneChooser and TestLockedWorkerCloneAccess. |
| 28 | V20. The [PR-02 worker check](../../journal/2026-12-26.md#pr-02-private-checkout-prerequisite) passed the chooser but failed the clone assertion. Verify both clone paths with a valid worker login, then repeat with a host switch and interrupted connection. |

## PR-02.existing · Existing folder

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-02.existing r1. |
| 2 | Existing folder |
| 3 | New Project → Bring in a repository → Import method. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Register a working tree already on the selected device. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | The wizard owns importPath. The local checkout validates the selected root. |
| 9 | Select import to reveal the folder field. Import repo submits separately. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Existing repo folder and local folder controls. |
| 12 | Remote folder setup displays a preview. |
| 13 | PR-04.folder opens the platform picker. |
| 14 | Reject an invalid repository and preserve the source tree. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | An empty path is not a registered project. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-setup-mode import selects the local form. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestNewProjectFocusSequence and TestProjectRegistryLifecycle. |
| 28 | V20. Repeat with a live host switch and an interrupted device connection. |

## PR-03.enrollment · Add GitHub account

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-03.enrollment r1. |
| 2 | ➕ Add GitHub account on the selected host. |
| 3 | New Project → Clone from GitHub → Credentials. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Add a provider account to the intended host. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | GitProviders reports installation and enrollment capability. GitSession owns the operation. |
| 9 | Open provider enrollment on the selected host. Installation is a distinct action. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Show provider availability, enrollment reason and host-specific administrator warning. |
| 12 | Offer account addition only for an installed provider and eligible host. |
| 13 | Enrollment help may replace the remote enrollment command. |
| 14 | Reject an expired request. Verify the intended host before adding access. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | Expose installation help when no provider is installed. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | A locked keyring can prevent enrollment while existing accounts remain usable. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-github-account distinguishes enrollment, help and provider installation. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestStagedGitHubEnrollment and TestLockedKeyringCloneChooser. |
| 28 | V20. Verify a real provider refusal and interrupted callback without publishing codes. |

## PR-03.account · Credentials

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-03.account r1. |
| 2 | Credentials |
| 3 | Clone from GitHub → Credentials. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Identify the account that will supply access for this transfer. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | GitProviders reads saved account labels on the checkout host. |
| 9 | Refresh credential providers or select an account. Clear the previous preview. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | List unauthenticated access, provider accounts and installation help. |
| 12 | Show the selected account or Using public access without credentials. |
| 13 | Reveal only choices for the current step. |
| 14 | Check the selected provider is still present and belongs to this host. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | No saved accounts leaves the public path available. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | Display enrollment limitations separately from saved access. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-github-account addresses the provider and account on the chosen host. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestAccountLookupIsScopedToEachTransfer and TestLockedKeyringCloneChooser. |
| 28 | V20. Repeat with a live host switch and an interrupted device connection. |

## PR-03.repository · GitHub owner/repo or URL

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-03.repository r1. |
| 2 | GitHub owner/repo or URL |
| 3 | Bring in a repository → Clone from GitHub. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Supply the repository source for preview. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | Local form text is parsed by projectgit.RepoName during local preview. |
| 9 | Editing the source invalidates the matching clone preview. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | One repository entry above destination and credential options. |
| 12 | Enter the repository directly. Verify any separate repository browser before claiming it. |
| 13 | Preview clone reveals a proposed destination and account. |
| 14 | Report malformed input before starting clone. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | An empty source is not an executable request. |
| 17 | Refresh the host list after lost contact. Review the intended device again. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | Verify initial text focus when clone details appear. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | The focused repository field owns dictation. Activation reads the current source. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestRemoteCloneAcceptsRepositoryAtActivation and TestNewProjectFocusSequence. |
| 28 | V20. No verified repository browsing or paging in this form. |

## PR-03.checkout · Preview clone and Clone

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-03.checkout r1. |
| 2 | Preview clone and Clone |
| 3 | Clone from GitHub → review destination. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Publish one checkout on the selected machine. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | projectSetupRequest supplies local input. The worker owns its remote repository directory. |
| 9 | After local preview submit SetupLocalProject. A worker clone uses the host operation. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Display destination, account, progress and final result. |
| 12 | Show Clone only when the local inputs still match the preview. |
| 13 | Reveal only choices for the current step. |
| 14 | Cancel or reject destination collisions without replacing existing work. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | No preview means no local clone submission. |
| 17 | Reconcile the destination after an interrupted clone before retrying. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-host-clone is qualified by host and repository. Verify local action coverage separately. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestOnlyOneCloneCanPublish and TestFailedClonePreservesDestination. |
| 28 | V20. Repeat with a live host switch and an interrupted device connection. |

## PR-04.folder · Choose folder…

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-04.folder r1. |
| 2 | Choose folder… |
| 3 | Local project creation, import or registration edit. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Choose a parent or an existing working tree. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | ProjectPicker.ChooseFolder or the local directory chooser supplies the path. |
| 9 | Apply a nonempty picker result to the active field only. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Path field, optional default-location reset and Choose folder… |
| 12 | Desktop fallback invokes Zenity with portal support. |
| 13 | The platform folder dialog owns input until dismissed. |
| 14 | Preserve the previous path on cancellation. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | An empty optional parent can use the default location. |
| 17 | When the picker is unavailable permit manual entry where supported. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | Restore focus to the path control after native return. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | Native input owns navigation and dictation during folder selection. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestNewProjectFocusSequence covers the form and TestCreateLocalProject covers local creation. |
| 28 | V20. Verify picker cancellation and late completion after host replacement. |

## PR-04.tree · Android document tree

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-04.tree r1. |
| 2 | Choose folder… then the Android provider selection UI. |
| 3 | Local folder field → system picker. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Use only the document tree granted by Android. |
| 6 | Android-specific URI presentation. Verify grant persistence independently. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | The document provider owns the tree. Apparat retains its content URI. |
| 9 | A picker result supplies input for separate registration. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Display the provider and folder, preserving opaque document IDs. |
| 12 | Let the OS restrict selectable folders. |
| 13 | System UI controls the grant decision. |
| 14 | Do not treat an opaque URI as a local filesystem path. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | A missing selection must preserve the original folder. |
| 17 | Show inaccessible storage without redirecting to another root. |
| 18 | After grant loss require reauthorization. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | Check return focus after the Android document picker closes. |
| 22 | System Back cancels the picker before closing Apparat navigation. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | Native controls own input. No implicit voice approval. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestProjectRegistryLifecycle covers registration only. |
| 28 | V20. Grant revocation, provider removal and Android process restart require physical checks. |

## PR-04.register · Import repo

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-04.register r1. |
| 2 | Import repo |
| 3 | Local Import method → Existing folder. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Register a valid working tree once and retain its ID. |
| 6 | HUD project wizard. Check the host capability before showing execution. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | The local project registry stores the validated path and account. |
| 9 | SetupLocalProject handles import. Save registration updates an existing ID through StoreProject. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Existing repo folder or Registered repo folder with the submission control. |
| 12 | Enable an executable import on the local host only. |
| 13 | Reveal only choices for the current step. |
| 14 | Reject an invalid location and preserve any existing registration. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | An omitted required folder cannot use an arbitrary default. |
| 17 | Show an unavailable path without discarding the registration. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Keep the wizard temporary until an explicit operation succeeds. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | project-setup-mode import opens the form. Verify the submit route separately. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestProjectRegistryLifecycle and TestCreateLocalProject. |
| 28 | V20. Repeat with a live host switch and an interrupted device connection. |

## PR-04.default · Use as device default

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-04.default r1. |
| 2 | Use as device default |
| 3 | Local desktop project account controls. |
| 4 | Start from New Project. Back returns to Projects. |
| 5 | Set the preferred account for later local project operations. |
| 6 | Desktop control in projectAccount. Android has separate account selection. |
| 7 | Require an active host choice for dependent steps and no operation in progress. |
| 8 | ProjectDefault supplies the current device preference. |
| 9 | SetProjectDefault writes the chosen account on this installation. |
| 10 | A host change clears the previous provider, source, location and preview. |
| 11 | Account choices and a device default action. |
| 12 | Use default repo location resets a folder only and is independent. |
| 13 | Reveal only choices for the current step. |
| 14 | Check the selected account before persisting the preference. |
| 15 | Working… and Cancel replace controls during asynchronous project operations. |
| 16 | An empty account means no credentials. |
| 17 | Recheck saved access when the keyring becomes available. |
| 18 | Suppress worker execution when authority is absent. Local access remains separate. |
| 19 | Read back the saved default after restart. |
| 20 | Retain the selected host during filtering and scroll to the next enabled step. |
| 21 | UI-02. Verify progression and reverse traversal from the details. |
| 22 | D-pad follows the focus chain. Back must not start a checkout. |
| 23 | Consume one tap per choice and block duplicate submission while busy. |
| 24 | Verify an explicit default action before claiming directory parity. |
| 25 | Check 390 and 1280 layouts with long labels and the software keyboard. |
| 26 | Keep private repository, path and account values out of diagnostics. |
| 27 | TestAccountLookupIsScopedToEachTransfer covers account boundaries. |
| 28 | V20. Verify device default retention independently of folder defaults. |

## CL-11.hourly · Every Hour

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-11.hourly r1. |
| 2 | Every Hour |
| 3 | Cluster → Tasks. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Review the hourly maintenance example without scheduling a job. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Entry point hourly_maintenance. State is not scheduled. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Cluster section every-hour uses the visible task title. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestClusterSelectorHeadingsAreTextAndTasksOwnsTheContentPanel and TestMockSelectorGroupsUseHeadingsColorsAndContentKinds. |
| 28 | V21. 0.2.99 wide Linux detail passed. Verify compact return and focus. |

## CL-11.daily · Every Day

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-11.daily r1. |
| 2 | Every Day |
| 3 | Cluster → Tasks. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Review the daily briefing example without scheduling a job. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Entry point daily_brief. State is not scheduled. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Cluster section every-day uses the visible task title. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestClusterSelectorHeadingsAreTextAndTasksOwnsTheContentPanel and TestMockSelectorGroupsUseHeadingsColorsAndContentKinds. |
| 28 | V21. 0.2.99 wide Linux detail passed. Verify compact return and focus. |

## CL-11.weekly · Every Week

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-11.weekly r1. |
| 2 | Every Week |
| 3 | Cluster → Tasks. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Review the weekly review example without scheduling a job. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Entry point weekly_review. State is not scheduled. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Cluster section every-week uses the visible task title. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestClusterSelectorHeadingsAreTextAndTasksOwnsTheContentPanel and TestMockSelectorGroupsUseHeadingsColorsAndContentKinds. |
| 28 | V21. 0.2.99 wide Linux detail passed. Verify compact return and focus. |

## CL-11.monthly · Every Month

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-11.monthly r1. |
| 2 | Every Month |
| 3 | Cluster → Tasks. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Review the monthly archive example without scheduling a job. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Entry point monthly_archive. State is not scheduled. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Cluster section every-month uses the visible task title. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestClusterSelectorHeadingsAreTextAndTasksOwnsTheContentPanel and TestMockSelectorGroupsUseHeadingsColorsAndContentKinds. |
| 28 | V21. 0.2.99 wide Linux detail passed. Verify compact return and focus. |

## CL-11.webhooks · Webhooks

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-11.webhooks r1. |
| 2 | Webhooks |
| 3 | Cluster → Tasks. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Distinguish an example trigger from a configured listener. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Endpoint is not configured. State is disabled. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Cluster section webhooks only opens the example. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestClusterSelectorHeadingsAreTextAndTasksOwnsTheContentPanel and TestMockSelectorGroupsUseHeadingsColorsAndContentKinds. |
| 28 | V21. 0.2.99 wide Linux detail passed. Verify compact return and focus. |

## RE-01.yours · Your Research

| Field | Observation or acceptance check |
| --- | --- |
| 1 | RE-01.yours r1. |
| 2 | Your Research |
| 3 | Research → selector heading. |
| 4 | Opening Research reveals the heading. Select a child to open details. |
| 5 | Group the two mock contribution totals. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Heading only, with no activation. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Curing Cancer and Finding Aliens with different compute units. |
| 12 | No focusable heading command. |
| 13 | Child rows own their respective detail views. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Skip selector headings when registering section commands. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestMockSelectorGroupsUseHeadingsColorsAndContentKinds and TestEachTabHasMockContent. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## RE-01.opportunities · Other Research Opportunities

| Field | Observation or acceptance check |
| --- | --- |
| 1 | RE-01.opportunities r1. |
| 2 | Other Research Opportunities |
| 3 | Research → selector heading. |
| 4 | Opening Research reveals the heading. Select a child to open details. |
| 5 | Separate candidate opportunities from example contributions. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Heading only, with no activation. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Drug Research, Einstein@Home and NFS@Home. |
| 12 | No focusable heading command. |
| 13 | Child rows own their respective detail views. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Skip selector headings when registering section commands. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestMockSelectorGroupsUseHeadingsColorsAndContentKinds and TestEachTabHasMockContent. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## RE-01.cancer · Curing Cancer (2.4 pflops)

| Field | Observation or acceptance check |
| --- | --- |
| 1 | RE-01.cancer r1. |
| 2 | Curing Cancer (2.4 pflops) |
| 3 | Research → Your Research. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Inspect the mock medical research contribution. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select and sort local Friend Contributions (Mock). |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Personal total 2.4 pflops. Friends use gflops and sort by contribution descending with names breaking ties. |
| 12 | Friend and Contribution headers control sorting. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Sort the local view without changing fixture data. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Research section curing-cancer opens the example. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestResearchContributionSectionsKeepPersonalContributionSeparate and TestSortedFriendContributionsSupportsBothDirections. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## RE-01.aliens · Finding Aliens (6.2 gflops)

| Field | Observation or acceptance check |
| --- | --- |
| 1 | RE-01.aliens r1. |
| 2 | Finding Aliens (6.2 gflops) |
| 3 | Research → Your Research. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Inspect the mock signal analysis contribution. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select and sort local Friend Contributions (Mock). |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Personal total 6.2 gflops. Friends use gflops and sort by contribution descending with names breaking ties. |
| 12 | Friend and Contribution headers control sorting. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Sort the local view without changing fixture data. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Research section finding-aliens opens the example. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestResearchContributionSectionsKeepPersonalContributionSeparate and TestSortedFriendContributionsSupportsBothDirections. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## RE-01.drugs · Drug Research

| Field | Observation or acceptance check |
| --- | --- |
| 1 | RE-01.drugs r1. |
| 2 | Drug Research |
| 3 | Research → Other Research Opportunities. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Inspect the Drug Research opportunity without joining it. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Status is not enrolled. Budget is not assigned. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Research section drug-research opens the detail. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestMockSelectorGroupsUseHeadingsColorsAndContentKinds and TestEachTabHasMockContent. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## RE-01.einstein · Einstein@Home

| Field | Observation or acceptance check |
| --- | --- |
| 1 | RE-01.einstein r1. |
| 2 | Einstein@Home |
| 3 | Research → Other Research Opportunities. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Inspect the Einstein@Home opportunity without joining it. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Status is not enrolled. Evidence is mock review pending. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Research section einstein-home opens the detail. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestMockSelectorGroupsUseHeadingsColorsAndContentKinds and TestEachTabHasMockContent. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## RE-01.nfs · NFS@Home

| Field | Observation or acceptance check |
| --- | --- |
| 1 | RE-01.nfs r1. |
| 2 | NFS@Home |
| 3 | Research → Other Research Opportunities. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Inspect the NFS@Home opportunity without joining it. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Status is not enrolled. Evidence is mock review pending. |
| 12 | Selectable preview. No execution control. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Research section nfs-home opens the detail. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestMockSelectorGroupsUseHeadingsColorsAndContentKinds and TestEachTabHasMockContent. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## CO-01.self · Self

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CO-01.self r1. |
| 2 | Self |
| 3 | Comrades → preview selector. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Select the Self example without opening personal profile settings. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Static Self and You rows followed by the reply input. |
| 12 | Local text input. Send has an empty click handler. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | chat Self resolves within Comrades. Dictation belongs to the focused input. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestEachTabHasMockContent and TestMasterDetailTabsStartWithBlankContentPanels. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## CO-01.roster · NPCs and Comrades

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CO-01.roster r1. |
| 2 | NPCs and Comrades |
| 3 | Comrades → preview selector. |
| 4 | Select the named row. Back returns to its group. |
| 5 | Distinguish fictional guidance from mock trusted contacts. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Librarian under NPCs. Self, Zvyo, Iskra, Puck, Kilo, Glitchi, Pico, Neon, Sprout, Zephyr, Bina, Lumen, Eco, Mira, Veda and Aura under Comrades. |
| 12 | Skip both headings. Select each of the seventeen rows. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | chat uses the section ID. Headings have no destination. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestEachTabHasMockContent and TestMasterDetailTabsStartWithBlankContentPanels. |
| 28 | V22. Packaged Linux at 1280×900. Check narrow display return and controller focus. |

## CO-01.detail · Conversation preview

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CO-01.detail r1. |
| 2 | Selected name with Type a mock reply… and Send. |
| 3 | Comrades → preview selector. |
| 4 | Select the named row. Back returns to its group. |
| 5 | View the selected example while keeping any input local. |
| 6 | Static HUD preview in the packaged client. |
| 7 | Local display only. No worker credential or compute grant. |
| 8 | internal/hud/mockup_sections.go defines the visible fixture. |
| 9 | Select a section locally without dispatching work. |
| 10 | No subscription. Rebuild from the bundled definition. |
| 11 | Selected character, You and a final example reply. Librarian uses a distinct script. |
| 12 | Text entry does not submit on Enter. Send has no dispatch. |
| 13 | Read the detail in place or on a narrow child page. |
| 14 | Switching rows has no external effect. |
| 15 | Local content is available on selection. |
| 16 | No partial network result applies to a fixed preview. |
| 17 | Available offline without a retry command. |
| 18 | The fixture cannot grant access to a live resource. |
| 19 | Test switching between contacts with unsent input. No durable transcript expected. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | Resolve the chat by section ID. Preserve text focus during PTT. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Expose the preview status in text and exclude it from live metrics. |
| 27 | TestEachTabHasMockContent and TestMasterDetailTabsStartWithBlankContentPanels. |
| 28 | V22. Linux showed all seventeen matching titles. 0.2.99 clipped the placeholder. TestComradesPreviewBounds checks field and button bounds on every row at two widths. |

## PR-05.checkout · Checkout

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-05.checkout r1. |
| 2 | Checkout |
| 3 | Projects → selected registered checkout. |
| 4 | Open the project section. Verify the summary separately from workspace controls. |
| 5 | Identify the selected working tree and revision. |
| 6 | Project section metadata. Visibility depends on the current detail renderer. |
| 7 | The registration must be visible to the current user. |
| 8 | projectTab projects the current project registry row. |
| 9 | Read a label only. Do not dispatch a task. |
| 10 | Refresh from the project owner on catalog reload. |
| 11 | Branch, detached state or unavailable notice with revision where available. |
| 12 | Informational row. Check the actual actionable destination separately. |
| 13 | No child page implied by the row. |
| 14 | Switching rows has no external effect. |
| 15 | Wait for the project catalog. |
| 16 | A branch without a revision shows No commits yet. |
| 17 | Keep checkout availability distinct from a previously displayed value. |
| 18 | Remove the projection on access withdrawal. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | The project action opens the selected ID. No independent label action assumed. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Keep paths and configured labels private. |
| 27 | TestProjectSelectorShowsFullCheckoutLocation and TestProjectRegistryLifecycle. |
| 28 | V20. Confirm the rendered detail on both owner types and check unavailable external actions. |

## PR-05.manual · Manual Task

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-05.manual r1. |
| 2 | Manual Task |
| 3 | Projects → selected registered checkout. |
| 4 | Open the project section. Verify the summary separately from workspace controls. |
| 5 | Identify declared entry points separately from an authorized run. |
| 6 | Project section metadata. Visibility depends on the current detail renderer. |
| 7 | The registration must be visible to the current user. |
| 8 | projectTab projects the current project registry row. |
| 9 | Read a label only. Do not dispatch a task. |
| 10 | Refresh from the project owner on catalog reload. |
| 11 | One Manual Task label per Entrypoints item. |
| 12 | Informational row. Check the actual actionable destination separately. |
| 13 | No child page implied by the row. |
| 14 | Switching rows has no external effect. |
| 15 | Wait for the project catalog. |
| 16 | No entry points means no manual rows. |
| 17 | Keep checkout availability distinct from a previously displayed value. |
| 18 | Remove the projection on access withdrawal. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | The project action opens the selected ID. No independent label action assumed. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Keep paths and configured labels private. |
| 27 | TestProjectRegistryLifecycle and TestTaskOutputControls cover related registration and task controls. |
| 28 | V20. Confirm the rendered detail on both owner types and check unavailable external actions. |

## PR-05.vscode · VS Code task label

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-05.vscode r1. |
| 2 | VS Code task label |
| 3 | Projects → selected registered checkout. |
| 4 | Open the project section. Verify the summary separately from workspace controls. |
| 5 | Display discovered task labels without assuming a local editor is installed. |
| 6 | Project section metadata. Visibility depends on the current detail renderer. |
| 7 | The registration must be visible to the current user. |
| 8 | projectTab projects the current project registry row. |
| 9 | Read a label only. Do not dispatch a task. |
| 10 | Refresh from the project owner on catalog reload. |
| 11 | One row per discovered action label. |
| 12 | Informational row. Check the actual actionable destination separately. |
| 13 | No child page implied by the row. |
| 14 | Switching rows has no external effect. |
| 15 | Wait for the project catalog. |
| 16 | Removing the task list clears its projected labels. |
| 17 | Keep checkout availability distinct from a previously displayed value. |
| 18 | Remove the projection on access withdrawal. |
| 19 | Selection belongs to the display. No owner write. |
| 20 | Scroll the selector to the chosen row. No remote paging. |
| 21 | Use UI-01 to verify keyboard selection and visible focus. |
| 22 | Skip headings during D-pad traversal. Back restores the selector. |
| 23 | Differentiate scroll from row activation. |
| 24 | The project action opens the selected ID. No independent label action assumed. |
| 25 | Check long names in a narrow selector and the wide detail column. |
| 26 | Keep paths and configured labels private. |
| 27 | TestProjectRegistryLifecycle reads a synthetic tasks file and refreshes it. |
| 28 | V20. Confirm the rendered detail on both owner types and check unavailable external actions. |

## PR-13.discard · Discard a working tree change

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-13.discard r1. |
| 2 | No working tree Discard caption verified. |
| 3 | Projects → workspace Git review. |
| 4 | Required by the page hierarchy. No confirmed entry in the current checkout controls. |
| 5 | Distinguish reverting a working file from deleting an unsaved editor draft. |
| 6 | Unimplemented in the reviewed HUD. Requirements only. |
| 7 | Require authority for this checkout and operation. |
| 8 | The checkout owner would supply the current tree and index state. |
| 9 | No working-tree discard transaction established by PR-12 controls. |
| 10 | Requery the checkout before and after any operation. |
| 11 | Review would need the file, base revision and exact loss of changes. |
| 12 | No enabled control in the reviewed path. |
| 13 | A separate explicit review is required before mutation. |
| 14 | Reject a changed tree and return to the current file or branch. |
| 15 | Future operation must show owner progress. |
| 16 | Hide when the required target does not exist. |
| 17 | Resolve a lost acknowledgement before any retry. |
| 18 | Withdrawal must suppress every write. |
| 19 | Preserve unrelated work and pending editor drafts. |
| 20 | Refresh the relevant Git list and preserve selection. |
| 21 | UI-02 requires safe initial focus on confirmation. |
| 22 | Back must exit review without mutation. |
| 23 | Do not chain two taps into acceptance. |
| 24 | No verified action address. Never redirect to a similarly named draft operation. |
| 25 | Review at phone and desktop widths before enabling. |
| 26 | Keep paths, diffs and private Git metadata out of diagnostics. |
| 27 | TestWorkspaceConfirmationTarget covers adjacent confirmations only. |
| 28 | V20. Scope decision and owner implementation remain open. No destructive action tested. |

## PR-14.rebase · Rebase a Git branch

| Field | Observation or acceptance check |
| --- | --- |
| 1 | PR-14.rebase r1. |
| 2 | No Git branch Rebase caption verified. |
| 3 | Projects → workspace Git review. |
| 4 | Required by the page hierarchy. No confirmed entry in the current checkout controls. |
| 5 | Distinguish a history rewrite from rebasing an editor draft. |
| 6 | Unimplemented in the reviewed HUD. Requirements only. |
| 7 | Require authority for this checkout and operation. |
| 8 | The checkout owner would supply the current tree and index state. |
| 9 | No branch rewrite, resume or abort transaction verified. |
| 10 | Requery the checkout before and after any operation. |
| 11 | Review would need branch, upstream, revision and transaction state. |
| 12 | No enabled control in the reviewed path. |
| 13 | A separate explicit review is required before mutation. |
| 14 | Reject a changed tree and return to the current file or branch. |
| 15 | Future operation must show owner progress. |
| 16 | Hide when the required target does not exist. |
| 17 | Resolve a lost acknowledgement before any retry. |
| 18 | Withdrawal must suppress every write. |
| 19 | Preserve unrelated work and pending editor drafts. |
| 20 | Refresh the relevant Git list and preserve selection. |
| 21 | UI-02 requires safe initial focus on confirmation. |
| 22 | Back must exit review without mutation. |
| 23 | Do not chain two taps into acceptance. |
| 24 | No verified action address. Never redirect to a similarly named draft operation. |
| 25 | Review at phone and desktop widths before enabling. |
| 26 | Keep paths, diffs and private Git metadata out of diagnostics. |
| 27 | TestWorkspaceGitActions covers the supported history operations only. |
| 28 | V20. Scope decision and owner implementation remain open. No destructive action tested. |

## CL-08.remove · Remove from cluster

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-08.remove r1. |
| 2 | Remove from cluster |
| 3 | Cluster → Worker settings. |
| 4 | Select a saved worker and return to the current directory. |
| 5 | Enter a review for one worker without changing participation. |
| 6 | Permanent retirement path. Verify only with disposable identities. |
| 7 | Current cluster administrator and non-self target. |
| 8 | WorkerDirectory supplies the target cluster, fingerprint, display name and policy revision. |
| 9 | Open remove-worker for the selected fingerprint and cluster. |
| 10 | Refresh worker and policy projections. Remote peers reconcile on reconnect. |
| 11 | Worker label and affected pool names. |
| 12 | Expose removal only for an eligible worker. |
| 13 | The removal page owns its own Cancel command. |
| 14 | Reject a changed worker or authority. Require review again. |
| 15 | Wait for the current directory before presenting the action. |
| 16 | An absent target cannot be removed. |
| 17 | Read the signed participation state before retrying after a lost reply. |
| 18 | Recheck administrator access at execution. |
| 19 | Never clear files, completed work or usage history on dismissal. |
| 20 | Do not pull-to-refresh across removal review. |
| 21 | Check safe Cancel focus and deliberate traversal to confirmation. |
| 22 | Back cancels the review without a write. |
| 23 | A navigation click must not confirm the operation. |
| 24 | remove-worker resolves the device route again at activation. |
| 25 | Check fingerprint and consequences wrap without hiding Cancel. |
| 26 | Display the public fingerprint only in authorized review. |
| 27 | TestPermanentWorkerRetirement covers isolated direct and routed cases. |
| 28 | V21. No production action. Check rendered disposable review and outstanding obligations separately. |

## CL-08.confirmation · Confirm removal

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-08.confirmation r1. |
| 2 | Remove the named worker from cluster? Cancel and Confirm removal. |
| 3 | Cluster → Worker settings. |
| 4 | Select a saved worker and return to the current directory. |
| 5 | Explain permanent exclusion and the new-identity requirement. |
| 6 | Permanent retirement path. Verify only with disposable identities. |
| 7 | Current cluster administrator and non-self target. |
| 8 | WorkerDirectory supplies the target cluster, fingerprint, display name and policy revision. |
| 9 | retireWorker proposes the signed retired participation change via an eligible peer. |
| 10 | Refresh worker and policy projections. Remote peers reconcile on reconnect. |
| 11 | Fingerprint, affected pools, routing and voting consequences, pending work and retained files. |
| 12 | Expose removal only for an eligible worker. |
| 13 | The removal page owns its own Cancel command. |
| 14 | Reject a changed worker or authority. Require review again. |
| 15 | Wait for the current directory before presenting the action. |
| 16 | An absent target cannot be removed. |
| 17 | Read the signed participation state before retrying after a lost reply. |
| 18 | Recheck administrator access at execution. |
| 19 | Never clear files, completed work or usage history on dismissal. |
| 20 | Do not pull-to-refresh across removal review. |
| 21 | Check safe Cancel focus and deliberate traversal to confirmation. |
| 22 | Back cancels the review without a write. |
| 23 | A navigation click must not confirm the operation. |
| 24 | Directory navigation only opens review. Never infer destructive confirmation. |
| 25 | Check fingerprint and consequences wrap without hiding Cancel. |
| 26 | Display the public fingerprint only in authorized review. |
| 27 | TestPermanentWorkerRetirement covers isolated direct and routed cases. |
| 28 | V21. No production action. Check rendered disposable review and outstanding obligations separately. |

## CL-08.retired · Retired identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-08.retired r1. |
| 2 | Verify exclusion from active workers. No separate retired history page assumed. |
| 3 | Cluster → Worker settings. |
| 4 | Select a saved worker and return to the current directory. |
| 5 | Keep retired identities out of routing and voting after reconnect. |
| 6 | Permanent retirement path. Verify only with disposable identities. |
| 7 | Current cluster administrator and non-self target. |
| 8 | WorkerDirectory supplies the target cluster, fingerprint, display name and policy revision. |
| 9 | Read accepted participation and retain historical receipts. |
| 10 | Refresh worker and policy projections. Remote peers reconcile on reconnect. |
| 11 | Compare surviving workers and unchanged historical results. |
| 12 | No ordinary resume command for a retired identity. |
| 13 | Separate new identity setup is required for reuse. |
| 14 | Reject a changed worker or authority. Require review again. |
| 15 | Wait for the current directory before presenting the action. |
| 16 | An absent target cannot be removed. |
| 17 | Read the signed participation state before retrying after a lost reply. |
| 18 | Recheck administrator access at execution. |
| 19 | Never clear files, completed work or usage history on dismissal. |
| 20 | Do not pull-to-refresh across removal review. |
| 21 | Check focus returns to a surviving device or safe ancestor. |
| 22 | Back cancels the review without a write. |
| 23 | A navigation click must not confirm the operation. |
| 24 | Remove commands for the retired fingerprint must disappear. |
| 25 | Check fingerprint and consequences wrap without hiding Cancel. |
| 26 | Display the public fingerprint only in authorized review. |
| 27 | TestPermanentWorkerRetirement covers isolated direct and routed cases. |
| 28 | V21. No production action. Check rendered disposable review and outstanding obligations separately. |

## GA-01.gallery · STMPCK

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.gallery r1. |
| 2 | STMPCK |
| 3 | Top-level tab before Apparat Global Planning Agent. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Browse the current catalog without starting a session. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Open the gallery or navigate its display order. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | Use the pinned numeric ID and title list in desktop-inventory.md. |
| 12 | Selectable tiles, gallery navigation and settings. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Check local persistence in the isolated STMPCK games file. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Verify controller focus, D-pad and Back per title and after controller loss. |
| 23 | Do not reuse a gallery tap to start or resume play. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. All 18 setup fixtures passed. Check physical controllers, audio and suspension for each title. |

## GA-01.setup · Game setup

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.setup r1. |
| 2 | Exact catalog title at the top of each setup screen. |
| 3 | STMPCK → selected catalog ID. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Offer the correct setup for the chosen ID. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Open the indexed title with the play count unchanged. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | Per-game choices include Speed, Pace, Level or board size where supported. |
| 12 | Show start choices or Resume and New game. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Check local persistence in the isolated STMPCK games file. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Verify controller focus, D-pad and Back per title and after controller loss. |
| 23 | Do not reuse a gallery tap to start or resume play. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. All 18 setup fixtures passed. Check physical controllers, audio and suspension for each title. |

## GA-01.start · Start

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.start r1. |
| 2 | Start or a game-specific launch choice such as Merge 4 × 4. |
| 3 | STMPCK → selected catalog ID. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Enter gameplay exactly once on player input. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Activate the selected setup choice and increment Plays once. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | Check the selected configuration against the title. |
| 12 | Respect any additional start step after configuration. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Check local persistence in the isolated STMPCK games file. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Verify controller focus, D-pad and Back per title and after controller loss. |
| 23 | Do not reuse a gallery tap to start or resume play. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. All 18 setup fixtures passed. Check physical controllers, audio and suspension for each title. |

## GA-01.resume · Resume

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.resume r1. |
| 2 | Resume |
| 3 | STMPCK → selected catalog ID. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Recover the saved board without discarding progress. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Select Resume after revisiting the title. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | Resume and New game belong to the same saved title. |
| 12 | Require an existing save and explicit input. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Compare persisted settings before and after resume except for Plays. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Verify controller focus, D-pad and Back per title and after controller loss. |
| 23 | Do not reuse a gallery tap to start or resume play. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. All 18 setup fixtures passed. Check physical controllers, audio and suspension for each title. |

## GA-01.play · Gameplay

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.play r1. |
| 2 | Current title and game-specific controls. |
| 3 | STMPCK → selected catalog ID. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Keep active input within the selected game. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Dispatch gameplay through the embedded surface only. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | Use per-title score and board displays. Merge shows progress toward 2048. |
| 12 | Check applicable movement, undo and display controls. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Check local persistence in the isolated STMPCK games file. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Verify controller focus, D-pad and Back per title and after controller loss. |
| 23 | Verify gestures do not change HUD tabs or operate the terminal. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. All 18 setup fixtures passed. Check physical controllers, audio and suspension for each title. |

## GA-01.pause · Pause

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.pause r1. |
| 2 | Pause |
| 3 | STMPCK → selected catalog ID. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Suspend the running game where supported. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Explicit pause changes the local play state. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | In Merge the status says Paused and the control changes to Play. |
| 12 | Continue only after player input. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Check local persistence in the isolated STMPCK games file. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Verify controller focus, D-pad and Back per title and after controller loss. |
| 23 | Do not reuse a gallery tap to start or resume play. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. Packaged Linux Merge paused. Other titles and mobile background behavior remain separate. |

## GA-01.return · Back to gallery

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.return r1. |
| 2 | Back or the return arrow for the selected title. |
| 3 | STMPCK → selected catalog ID. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Return to the gallery with the save intact. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Surface Back leaves the game and restores navigation. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | Check selected tile and scroll position on return. |
| 12 | Back must be reachable without starting a new game. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Check local persistence in the isolated STMPCK games file. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Escape returned to the gallery in the packaged Linux Merge trial. |
| 23 | Do not reuse a gallery tap to start or resume play. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. All 18 setup fixtures passed. Check physical controllers, audio and suspension for each title. |

## GA-01.replay · New game

| Field | Observation or acceptance check |
| --- | --- |
| 1 | GA-01.replay r1. |
| 2 | New game or title-specific replay control. |
| 3 | STMPCK → selected catalog ID. |
| 4 | Select through gallery, directory or voice. Return through the game surface. |
| 5 | Offer a fresh setup without accidental loss of a saved game. |
| 6 | Embedded client. Instantiate for IDs 0 through 17 in the desktop inventory. |
| 7 | Require the embedded surface and an available title. No provider grant. |
| 8 | The local gallery session owns order, selected ID, play count and saved state. |
| 9 | Inspect new game choices before accepting a replacement. |
| 10 | Rebuild from local game state on return. Daemon reconnect must not consume game input. |
| 11 | Compare the available configuration with first launch. |
| 12 | Enable replay only where offered. |
| 13 | Setup and gameplay own their controls within STMPCK. |
| 14 | Preserve the previous saved game when backing out of setup. |
| 15 | Wait for local surface initialization. No worker progress. |
| 16 | A missing save must not show a working Resume. |
| 17 | Keep the local controls usable without workers. |
| 18 | No cluster privilege is required. Unavailable titles must not redirect to another game. |
| 19 | Check local persistence in the isolated STMPCK games file. |
| 20 | Resolve display order to stable ID. No remote pagination. |
| 21 | Keyboard input follows the active game until the player returns. |
| 22 | Verify controller focus, D-pad and Back per title and after controller loss. |
| 23 | Do not reuse a gallery tap to start or resume play. |
| 24 | The game action uses a numeric ID and exact title. A command may open setup only. |
| 25 | Compare portrait and wide displays, safe areas and PTT clearance. |
| 26 | Verify the visible catalog title and distinguish selection from active play without color alone. |
| 27 | TestGameSetupAndResume and TestGameAndTabSpokenNames. |
| 28 | V22. Tests inspect and back out of a new setup before resuming. Full end-of-game replay is separate. |

## SE-02.name · Personal identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-02.name r1. |
| 2 | Personal identity |
| 3 | Settings → Personal identity. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Show the signed-in screen name independently of the device label. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | The current service projection supplies ScreenName. |
| 9 | Read identity status. The pencil starts a separate edit. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Personal access state, name and edit affordance. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Use the corresponding settings child page where multiple choices are offered. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | A blank name must not enable editing. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Read-only display. No identity change on entry. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Section personal-identity. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestPersonalIdentityShowsNameAndPencil. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-02.edit · Edit screen name

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-02.edit r1. |
| 2 | Pencil icon and Edit screen name action. |
| 3 | Settings → Personal identity → edit. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Change the display label without rotating either key. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require EditName and a nonempty current screen name. |
| 8 | The personal profile owner validates and persists the change. |
| 9 | editName invokes the runtime editor. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Show the current name and the proposed replacement. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Platform editor owns confirmation and cancellation. |
| 14 | Invalid or cancelled input leaves the prior name. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | screen edit-name appears only for an eligible identity. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestPersonalIdentityShowsNameAndPencil and TestRenameLocalWithoutWorker. |
| 28 | V19. Compare both identity fingerprints after a permitted rename. |

## SE-02.unlock · Unlock personal identity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-02.unlock r1. |
| 2 | Unlock personal identity |
| 3 | Personal access → platform unlock. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Allow private access only after verifying the intended person. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require an active device and authorized display session. |
| 8 | Local protected identity store and active lease. |
| 9 | Request personal access. Device key unlock is separate. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Personal access state and platform-specific unlock prompt. |
| 12 | Cancel must leave personal access locked. |
| 13 | Native credential or biometric prompt. |
| 14 | Do not retry silently after denial. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | End the personal lease on display closure. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | No voice submission of credentials. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Mask secrets and omit prompt values from evidence. |
| 27 | TestDesktopFirstUnlock and TestDeferredDeviceUnlock. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-05.thinking · Default thinking level

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-05.thinking r1. |
| 2 | Default thinking level |
| 3 | Settings → Default thinking level. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Select the inherited reasoning preference without replacing explicit chat choices. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | defaultThinking reads preferences and the highest valid worker ThinkingRevision. |
| 9 | Use SaveSystemThinking where supported and local preferences for standalone operation. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Off, low, medium and high. Medium is the fallback. |
| 12 | Mark the effective level and explain binary on/off support. |
| 13 | Back to Settings appears above the heading and choices. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | thinking-default targets the typed level. Check display-only exclusions. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestThinkingButtonInRenderedChat and TestThinkingTarget. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-05.naming · Chat session names

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-05.naming r1. |
| 2 | Chat session names |
| 3 | Settings → Chat session names. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Configure titles for new conversations independently of their answer model. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | The preference owner supplies the saved value and current revision. |
| 9 | Save DownloadTitleModel only on explicit preference change. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Naming model and Automatically download on all inference nodes. |
| 12 | Unselected automatic download on the isolated Linux display. |
| 13 | The model caption opens SE-05.model. |
| 14 | Keep automatic downloads unchanged when browsing models. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | session-names and the separate title-download command. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestTitleModelDownload and TestAttachedDisplayCatalog. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-05.model · Chat session naming model

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-05.model r1. |
| 2 | Chat session naming model |
| 3 | Settings → Chat session names → Naming model. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Choose a title model by name. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | AvailableChatModels supplies names in addition to DefaultTitleModel and the saved choice. |
| 9 | chooseTitleModel saves TitleModel then returns to the card. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Default first, then any distinct saved value and valid inventory names. |
| 12 | Omit duplicate and invalid names. |
| 13 | Back to Settings precedes the title and options. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | With no workers the packaged client displayed qwen3.5:2b. |
| 17 | Expose a directory failure without removing the default. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | screen title-model opens the list. title-model targets a specific name. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestAttachedDisplayCatalog and TestTitleModelDownload. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-06.appearance · Appearance

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-06.appearance r1. |
| 2 | Appearance |
| 3 | Settings → local preferences. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Adjust local presentation and recover default display settings. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | The preference owner supplies the saved value and current revision. |
| 9 | Save the chosen display preference or explicitly reset display preferences. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Theme, UI scale in percent, font size and Reset display preferences. |
| 12 | The isolated desktop opened with Dark, 100% and size 14. |
| 13 | Use the corresponding settings child page where multiple choices are offered. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | hud-configuration targets the appearance section. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestSettingsContentIncludesAllSections and TestSettingsControlSavesAndAppliesAtRestart. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-06.navigation · Navigation and Window

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-06.navigation r1. |
| 2 | Navigation and Window |
| 3 | Settings → local preferences. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Choose tab placement and startup destination while preserving Settings last. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | The preference owner supplies the saved value and current revision. |
| 9 | Apply the selected tab layout and startup tab. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Tab placement and Startup tab above the window reset. |
| 12 | The isolated desktop showed Responsive and projects. |
| 13 | Use the corresponding settings child page where multiple choices are offered. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | navigation-layout reveals both navigation and window controls. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestResponsivePlacementAdaptsWithoutChangingSavedChoice and TestCanonicalTabOrder. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-06.window · Reset window placement

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-06.window r1. |
| 2 | Reset window placement |
| 3 | Settings → Navigation and Window. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Recover a usable desktop position. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | WindowState and the local window owner supply placement. |
| 9 | Reset only window placement. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Single reset command below Startup tab. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | No child selection required for a single reset. |
| 14 | Verify the restored bounds fit an available display. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | navigation-layout reveals the window controls. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestLocalWindowContract and TestLocalWindowRestart. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-06.speech · Speech Recognition

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-06.speech r1. |
| 2 | Speech Recognition |
| 3 | Settings → local preferences. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Choose the local dictation model. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | The selected SpeechModel and local recognizer supply load state. |
| 9 | Apply the chosen model for the next dictation. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Whisper Tiny, Base, Small and Medium with English Only and Multilingual options. |
| 12 | The isolated client showed Whisper Tiny (English Only). |
| 13 | The observed Linux card exposes the options inline. Check the hierarchy exception. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Reopen Settings after restart to check the persisted preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | speech-recognition reveals the selector. Focused speech input remains dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Do not log audio or transcript content. |
| 27 | TestSettingsContentIncludesAllSections and TestSettingsControlSavesAndAppliesAtRestart. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-06.bindings · Bindings

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-06.bindings r1. |
| 2 | Bindings |
| 3 | Settings → local preferences. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Explain the shared HUD input routes. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | HUD bindings supply the displayed shortcuts. |
| 9 | Read guidance only. No verified rebinding operation. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | L1 and R1, Ctrl+PageUp and Ctrl+PageDown, Alt+1 through Alt+7, L2 and right Ctrl. |
| 12 | Informational rows. |
| 13 | No child editor in the observed card. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Viewing the list does not change bindings. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | bindings opens the section. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestDefaultBindingsExposeFutureEditableInputs and TestDirectTabSelection. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-07.status · Local daemon

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-07.status r1. |
| 2 | Local daemon |
| 3 | Settings → Local daemon. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Distinguish active display access from daemon readiness. |
| 6 | Linux attached display. Integrated lifecycle controls require separate verification. |
| 7 | Require the local account and the applicable management capability. |
| 8 | desktopSettings renders serviceProjection.Desktop. node_service.status checks executable, PID, version and role. |
| 9 | Read the authenticated local status. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | The packaged summary showed daemon version, transit selection and personal access. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | The current status card alone establishes no service-management action. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Connecting to the local daemon… before the first summary. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Verify stale status after service loss and recovery. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Do not infer a durable service change from opening Settings. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | local-daemon addresses the card on attached clients. Do not assume CLI operations are directory actions. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestDesktopServiceDiscovery and TestAttachedDisplayCatalog. |
| 28 | V19. Compare against supervisor and local API results before accepting the full management view. |

## SE-07.startup · Startup policy

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-07.startup r1. |
| 2 | Required startup policy review. No equivalent full card observed. |
| 3 | Settings → Local daemon. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Explain how closing the GUI differs from stopping a supervised service. |
| 6 | Linux attached display. Integrated lifecycle controls require separate verification. |
| 7 | Require the local account and the applicable management capability. |
| 8 | node_service owns the managed unit and inspected service installation. |
| 9 | Review the configured role before any separately authorized supervisor action. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Compare enabled state, process owner and actual readiness. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | The current status card alone establishes no service-management action. |
| 14 | Refuse a foreign service or unexpected executable. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Do not infer a durable service change from opening Settings. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | local-daemon addresses the card on attached clients. Do not assume CLI operations are directory actions. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestDesktopServiceFlags and test_managed_service_boundaries. |
| 28 | V19. Compare against supervisor and local API results before accepting the full management view. |

## SE-07.activity · Service activity

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-07.activity r1. |
| 2 | Activity review pending beyond the current local summary. |
| 3 | Settings → Local daemon. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Identify useful work, last sync and active routes. |
| 6 | Linux attached display. Integrated lifecycle controls require separate verification. |
| 7 | Require the local account and the applicable management capability. |
| 8 | Use current authorized daemon observations and freshness limits. |
| 9 | Inspect without interrupting work. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Show age, route and activity separately from personal access. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | The current status card alone establishes no service-management action. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | No observation means unknown activity. |
| 17 | Preserve observation time across reconnect. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Do not infer a durable service change from opening Settings. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | local-daemon addresses the card on attached clients. Do not assume CLI operations are directory actions. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestInventoryRestoredAcrossDevices and TestDesktopRelayLockedPerson. |
| 28 | V19. Compare against supervisor and local API results before accepting the full management view. |

## SE-07.diagnostics · Review local API access

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-07.diagnostics r1. |
| 2 | Review local API access |
| 3 | Settings → Network interfaces. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Review the current local diagnostic authorization. |
| 6 | Linux with a diagnosticSource and a personal display. |
| 7 | Exclude display-only clients and overlapping reviews. |
| 8 | ReviewLocalDiagnostics is the local authority. |
| 9 | Open the local review through diagnosticReviewer. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Separate review outcome from listener state. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Verify native consent and cancellation before any expansion. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Do not infer a durable service change from opening Settings. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | screen review-diagnostics only when a reviewer is available. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Never display a credential in navigation or diagnostics. |
| 27 | TestDisplayOnlyCapabilities and TestAttachedDisplayCatalog. |
| 28 | V19. Compare against supervisor and local API results before accepting the full management view. |

## SE-07.repair · Repair review

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-07.repair r1. |
| 2 | Required repair route. Check the available offline installer separately. |
| 3 | Settings → Local daemon. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Recover verified components while preserving installation data. |
| 6 | Linux attached display. Integrated lifecycle controls require separate verification. |
| 7 | Require the local account and the applicable management capability. |
| 8 | The signed release set and stopped-root inspection establish the repair target. |
| 9 | Inspect and restage via the offline repair path. The status card cannot authorize replacement. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Show target installation and package health separately. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | The current status card alone establishes no service-management action. |
| 14 | Refuse unverified components or an unrelated root. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Preserve the last working installation when repair cannot finish. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Do not infer a durable service change from opening Settings. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | local-daemon addresses the card on attached clients. Do not assume CLI operations are directory actions. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestStartupFailureReleasesOwnership and test_failed_stage_preserves_previous_generation. |
| 28 | V19. Compare against supervisor and local API results before accepting the full management view. |

## SE-08.capabilities · Capability review

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-08.capabilities r1. |
| 2 | Capability review |
| 3 | Settings → required setup review. |
| 4 | Reopen the named L03 choice without enrolling again. Verify the integrated route separately. |
| 5 | Separate installed hardware from enabled execution roles. |
| 6 | Required setup review. Related controls exist outside this proposed card. |
| 7 | Review only within current local and cluster rights. |
| 8 | Inventory and current participation policy. |
| 9 | Read detection and scheduling eligibility separately. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Display CPU, memory, GPU and eligibility with observation time. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Keep a review separate from an explicit change or installation. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Review must leave the installation, identity and approved grants unchanged. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | No integrated setup-review command verified. Compare related owner actions separately. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestHardwareMembershipChanges and TestInventoryFreshnessTransition. |
| 28 | V19. Full setup review and physical power behavior remain open. |

## SE-08.providers · Provider review

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-08.providers r1. |
| 2 | Provider review |
| 3 | Settings → required setup review. |
| 4 | Reopen the named L03 choice without enrolling again. Verify the integrated route separately. |
| 5 | Distinguish a reachable service from successful inference. |
| 6 | Required setup review. Related controls exist outside this proposed card. |
| 7 | Review only within current local and cluster rights. |
| 8 | Provider metadata and authenticated worker inventory. |
| 9 | Inspect an approved endpoint without replacing it. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Show instance, exposure, version, discovery and probe status. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Keep a review separate from an explicit change or installation. |
| 14 | Do not replace a conflicting service or reuse unrelated storage. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Review must leave the installation, identity and approved grants unchanged. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | No integrated setup-review command verified. Compare related owner actions separately. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestOllamaInventory and TestPeerModelEndpoint. |
| 28 | V19. Full setup review and physical power behavior remain open. |

## SE-08.models · Model setup review

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-08.models r1. |
| 2 | Model setup review |
| 3 | Settings → required setup review. |
| 4 | Reopen the named L03 choice without enrolling again. Verify the integrated route separately. |
| 5 | Review current availability and outstanding downloads. |
| 6 | Required setup review. Related controls exist outside this proposed card. |
| 7 | Review only within current local and cluster rights. |
| 8 | Model inventory and transfer attempt on the target owner. |
| 9 | Read installation, capability and readiness. Require a separate transfer action. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Show source, target, progress and failure by attempt. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Keep a review separate from an explicit change or installation. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | A disconnected report cannot prove a successful download. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Review must leave the installation, identity and approved grants unchanged. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | No integrated setup-review command verified. Compare related owner actions separately. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestModelProgressRecovery and TestMatrixSetupRetry. |
| 28 | V19. Full setup review and physical power behavior remain open. |

## SE-08.limits · Resource limits

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-08.limits r1. |
| 2 | Resource limits |
| 3 | Settings → required setup review. |
| 4 | Reopen the named L03 choice without enrolling again. Verify the integrated route separately. |
| 5 | Distinguish machine capacity from approved operating ceilings. |
| 6 | Required setup review. Related controls exist outside this proposed card. |
| 7 | Review only within current local and cluster rights. |
| 8 | Authorized resource policy and measured node inventory. |
| 9 | Inspect concurrency and resource budgets before a separate edit. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Keep bytes, task counts, rate and idle constraints in distinct fields. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Keep a review separate from an explicit change or installation. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | An unknown resource limit must not imply unrestricted execution. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Review must leave the installation, identity and approved grants unchanged. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | No integrated setup-review command verified. Compare related owner actions separately. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestClusterHardwareTotals and TestInferencePoolEnrollment. |
| 28 | V19. Full setup review and physical power behavior remain open. |

## SE-08.background · Background policy

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-08.background r1. |
| 2 | Background policy |
| 3 | Settings → required setup review. |
| 4 | Reopen the named L03 choice without enrolling again. Verify the integrated route separately. |
| 5 | Explain power, service and queue effects before changing background participation. |
| 6 | Required setup review. Related controls exist outside this proposed card. |
| 7 | Review only within current local and cluster rights. |
| 8 | The platform lifecycle and effective role policy determine actual availability. |
| 9 | Review the permitted role and active work before requesting a change. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Separate disabled participation, draining work and sleeping devices. |
| 12 | Preserve the last accepted value until a choice is completed. |
| 13 | Keep a review separate from an explicit change or installation. |
| 14 | A hidden GUI must not imply a stopped worker. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck actual work and advertisements after resume. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Review must leave the installation, identity and approved grants unchanged. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | No integrated setup-review command verified. Compare related owner actions separately. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestDesktopRelayLockedPerson and TestIdleWorkerLock. |
| 28 | V19. Full setup review and physical power behavior remain open. |

## SE-09.doctor · Doctor

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-09.doctor r1. |
| 2 | Doctor |
| 3 | Settings → Diagnostics. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Identify the intended local troubleshooting step before using external tools. |
| 6 | Informational row in HUD content. |
| 7 | Reading guidance requires no service change. |
| 8 | internal/hud/content.go supplies the static guidance. |
| 9 | Read the command or path only. No command executes from this label. |
| 10 | No background request or subscription. |
| 11 | run --doctor. Verify the intended executable and runtime root. |
| 12 | Read-only guidance. |
| 13 | No confirmation or execution dialog. |
| 14 | Reading a label does not establish a successful diagnostic. |
| 15 | Static content is available immediately. |
| 16 | Explain absent tools separately from a failed check. |
| 17 | Keep guidance accessible without a backend connection. |
| 18 | No access to privileged output is implied. |
| 19 | No edit or saved preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | diagnostics reveals the card, with no per-row execution. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestSettingsContentIncludesAllSections covers the card. |
| 28 | V19. Packaged Linux label checked. Verify availability during owner loss. |

## SE-09.smoke · Smoke test

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-09.smoke r1. |
| 2 | Smoke test |
| 3 | Settings → Diagnostics. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Identify the intended local troubleshooting step before using external tools. |
| 6 | Informational row in HUD content. |
| 7 | Reading guidance requires no service change. |
| 8 | internal/hud/content.go supplies the static guidance. |
| 9 | Read the command or path only. No command executes from this label. |
| 10 | No background request or subscription. |
| 11 | run --smoke-test. Keep any actual smoke run in an isolated root. |
| 12 | Read-only guidance. |
| 13 | No confirmation or execution dialog. |
| 14 | Reading a label does not establish a successful diagnostic. |
| 15 | Static content is available immediately. |
| 16 | Explain absent tools separately from a failed check. |
| 17 | Keep guidance accessible without a backend connection. |
| 18 | No access to privileged output is implied. |
| 19 | No edit or saved preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | diagnostics reveals the card, with no per-row execution. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestSettingsContentIncludesAllSections covers the card. |
| 28 | V19. Packaged Linux label checked. Verify availability during owner loss. |

## SE-09.logs · Logs

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-09.logs r1. |
| 2 | Logs |
| 3 | Settings → Diagnostics. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Identify the intended local troubleshooting step before using external tools. |
| 6 | Informational row in HUD content. |
| 7 | Reading guidance requires no service change. |
| 8 | internal/hud/content.go supplies the static guidance. |
| 9 | Read the command or path only. No command executes from this label. |
| 10 | No background request or subscription. |
| 11 | last_run.log and logs/apparat.jsonl. |
| 12 | Read-only guidance. |
| 13 | No confirmation or execution dialog. |
| 14 | Reading a label does not establish a successful diagnostic. |
| 15 | Static content is available immediately. |
| 16 | Explain absent tools separately from a failed check. |
| 17 | Keep guidance accessible without a backend connection. |
| 18 | No access to privileged output is implied. |
| 19 | No edit or saved preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | diagnostics reveals the card, with no per-row execution. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Do not expose private payloads or credential material through shared diagnostics. |
| 27 | TestSettingsContentIncludesAllSections covers the card. |
| 28 | V19. Packaged Linux label checked. Verify availability during owner loss. |

## SE-09.verify · Verify

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-09.verify r1. |
| 2 | Verify |
| 3 | Settings → Diagnostics. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Identify the intended local troubleshooting step before using external tools. |
| 6 | Informational row in HUD content. |
| 7 | Reading guidance requires no service change. |
| 8 | internal/hud/content.go supplies the static guidance. |
| 9 | Read the command or path only. No command executes from this label. |
| 10 | No background request or subscription. |
| 11 | make verify && make check-docs. This requires the development checkout. |
| 12 | Read-only guidance. |
| 13 | No confirmation or execution dialog. |
| 14 | Reading a label does not establish a successful diagnostic. |
| 15 | Static content is available immediately. |
| 16 | Explain absent tools separately from a failed check. |
| 17 | Keep guidance accessible without a backend connection. |
| 18 | No access to privileged output is implied. |
| 19 | No edit or saved preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | diagnostics reveals the card, with no per-row execution. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestSettingsContentIncludesAllSections covers the card. |
| 28 | V19. 0.2.99 omitted the checkout qualifier. TestSettingsContentIncludesAllSections checks the corrected label. |

## SE-10.settings · Settings

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-10.settings r1. |
| 2 | Settings |
| 3 | Final top-level tab after Apparat Global Planning Agent. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Find the applicable settings by task. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | HUD section IDs and desktopSettings determine the effective list. |
| 9 | Open Settings locally. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | Use the eleven stable section IDs in the desktop inventory and the conditional local daemon summary. |
| 12 | Skip sections removed for display-only sessions. |
| 13 | Use the corresponding settings child page where multiple choices are offered. |
| 14 | On refusal show the reason and recover the prior value. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Navigation itself must not write a preference. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Open the Settings tab. api-configuration remains the Network Interfaces address. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestCanonicalTabOrder and TestSettingsContentIncludesAllSections. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SE-10.actions · Settings section actions

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SE-10.actions r1. |
| 2 | Settings / section title as presented in the command directory. |
| 3 | Settings → local preferences. |
| 4 | Open Settings from the final tab and return to the invoking control. |
| 5 | Navigate to a currently available settings section. |
| 6 | HUD settings. Compare owner, personal attachment and display-only capability. |
| 7 | Require the operation to be available to the current display. |
| 8 | registerSettingsActions consumes the effective tab. |
| 9 | Select Settings, dismiss stale pickers and reveal the requested section ID. |
| 10 | Refresh from the owner after a successful write or reconnect. |
| 11 | List paths by section title with task-specific children. |
| 12 | Only expose commands available to this display. |
| 13 | Use the corresponding settings child page where multiple choices are offered. |
| 14 | Reject a removed address and preserve the current destination. |
| 15 | Show current state while waiting for a pending operation. |
| 16 | Explain unavailable choices instead of substituting an unrelated value. |
| 17 | Recheck saved state after a disconnect before retrying. |
| 18 | Suppress unavailable controls in restricted display sessions. |
| 19 | Navigation never changes the setting. |
| 20 | Retain the section anchor when returning from a detail. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Resolve the current section and owner on activation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestAttachedDisplayCatalog and TestActionBrowserAndExclusiveDictation. |
| 28 | V19. Verify a second display, persistence and physical controller input. |

## SH-01.tabs · Tab rail

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-01.tabs r1. |
| 2 | Comrades, Projects, Cluster, Research, STMPCK, Apparat Global Planning Agent, Settings. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Move between enabled tabs without changing their stable order. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Select the requested tab by ID. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | The seven descriptors supply labels, glyphs and accessible names. |
| 12 | Settings always last. Reveal a clipped selection. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | Do not treat a drag as an activation. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Alt+1 through Alt+7 and Ctrl+PageUp or Ctrl+PageDown. |
| 22 | L1 and R1 cycle within the enabled tabs. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Each enabled tab contributes one tab action. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestCanonicalTabOrder and TestScrollablePhoneTabsKeepTouchTargetsAndNames. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## SH-01.stack · Detail navigation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-01.stack r1. |
| 2 | Selected section title and Back when a child is open. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Return one level without losing the selected entity. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Push a child or return to its parent locally. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | List, detail and nested choices follow the active tab hierarchy. |
| 12 | Skip selector headings and focus the first interactive child. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | A removed entity returns to the nearest valid ancestor. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestCollapsedMasterDetailStartsWithListAndCanBuildDetailBack and TestMasterDetailTabsStartWithBlankContentPanels. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## SH-01.context · Contextual choices

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-01.context r1. |
| 2 | Current target and applicable command names. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Expose only actions applicable to the selected entity. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Open the corresponding menu without performing the reviewed action. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | Show action path and enough owner context for duplicate labels. |
| 12 | Remove commands whose capability or owner disappeared. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | A delayed choice cannot follow a replacement entity. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestCatalogFollowsRegistrations and TestVoiceChoiceKeepsProjectContext. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## SH-01.overlay · Overlay input

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-01.overlay r1. |
| 2 | Active dialog title, applicable choices and dismissal control. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Keep modal focus and prevent activation underneath. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Open and dismiss the current overlay only. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | Keep the clarification dialog centered within the viewport. |
| 12 | Allow dismissal without dispatch. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | Require a current choice after owner changes. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Consume outside dismissal and avoid click-through. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestActionBrowserAndExclusiveDictation and TestPermissionTarget. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## SH-04.confirm · Confirmation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-04.confirm r1. |
| 2 | Operation, target, consequence and explicit confirmation or Cancel. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Keep the first review gesture separate from the decision. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Invoke the original handler only after current target validation. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | Display the selected owner, scope and irreversible effects. |
| 12 | Cancel remains the safe exit. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | A changed identity or revision invalidates the original review. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Repeated clicks must stop at confirmation. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestWorkspaceConfirmationTarget and TestTerminalPermissionRefresh. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## SH-04.error · Operation failure

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-04.error r1. |
| 2 | Owner-specific failure and recovery guidance. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Distinguish definite rejection from an uncertain outcome. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Query the existing operation before issuing any new attempt. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | State the last committed result and the next safe step. |
| 12 | Show retry only for a valid recoverable action. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | Do not resubmit an acknowledged write. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestDocumentReviewRetry and TestModelActionRetryReceipt. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## SH-04.reconnect · Reconnecting to an owner

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-04.reconnect r1. |
| 2 | Connecting to the local daemon… or the affected service status. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Return to current authorized data after losing contact. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Reconnect and reconcile the last known revision. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | Separate retained values from active service availability. |
| 12 | Keep writes unavailable until the owner and relevant authority are verified. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | Reject stale responses from a previous owner generation. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestLocalWindowDisconnect and TestDisplayReconciliation. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## SH-04.incompatible · Incompatible release

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-04.incompatible r1. |
| 2 | Explain which component or protocol cannot interoperate. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Fail closed when the local display or remote service is incompatible. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Read negotiated capabilities before enabling commands. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | Distinguish daemon compatibility from inference compatibility. |
| 12 | Offer the compatible recovery path without widening permissions. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | Never silently fall back to a second writer. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Refresh owner data on reconnect without replaying user input. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestDesktopServiceDiscovery and TestAttachedDisplayCatalog. |
| 28 | V19. See BO-01.mismatch for the local boundary. Check each platform’s wording. |

## SH-04.updating · Update in progress

| Field | Observation or acceptance check |
| --- | --- |
| 1 | SH-04.updating r1. |
| 2 | Updates and the platform-specific installation status. |
| 3 | HUD shell → active tab. |
| 4 | Enter through the current display and restore the prior selection on Back. |
| 5 | Keep running and staged versions distinct during replacement. |
| 6 | Shared HUD shell with platform-specific input and display adapters. |
| 7 | Apply the active session and capability checks of the destination. |
| 8 | The local shell owns navigation. Each addressed owner supplies current data. |
| 9 | Read update state and reconnect after independent readiness checks. |
| 10 | Re-resolve the current destination after layout or owner changes. |
| 11 | Display the affected component and activation status. |
| 12 | Prevent overlapping installation requests. |
| 13 | Keep editor, gameplay and modal input isolated. |
| 14 | Preserve the last usable release after failed staging. |
| 15 | Preserve the prior destination while waiting for owner data. |
| 16 | A missing target requires a safe return path. |
| 17 | Reconcile installation state before retrying on a lost connection. |
| 18 | Hide retained content after identity or access withdrawal. |
| 19 | Keep unsent drafts with the originating editor. |
| 20 | Preserve the current entity and scroll offset when feasible. |
| 21 | Check forward and reverse traversal and return focus under UI-02. |
| 22 | D-pad follows visible controls. Back leaves a child without a new selection. |
| 23 | Distinguish scrolling the card list from activating a control. |
| 24 | Re-resolve the active action address. Focused editors own dictation. |
| 25 | Check heading, selection and Back at narrow and desktop widths. |
| 26 | Avoid exposing private preference contents in diagnostic output. |
| 27 | TestSettingsUpdateButtonAppliesExternalStatus and TestReleaseDiscovery. |
| 28 | V19. Compare phone and desktop focus, accessibility and controller behavior. |

## CL-02.localname · Rename this installation

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-02.localname r1. |
| 2 | Rename the current device. Check the accessible name including the selected worker when present. |
| 3 | Cluster → Cluster Devices → this installation → Rename. |
| 4 | Use the device link or rename-device catalog entry. Return to the same installation. |
| 5 | Change the installation hostname. Publish to one worker only when the route names it. |
| 6 | Compare a direct console and an attached personal display with and without worker administration. |
| 7 | Match the selected target against the local device ID on entry and again on submission. |
| 8 | [Local rename](../../internal/app/cluster_pages.go) uses the [installation hostname store](../../internal/identity/device_name.go). The worker has a separate policy record. |
| 9 | Save name writes the local value atomically before attempting a cluster edit. Back before Save must leave both stores unchanged. |
| 10 | Observe the service notification and requested sync. Reopen independently of any worker reply. |
| 11 | Show Device hostname, Save name and the selected installation. Keep fingerprints stable. |
| 12 | Verify an empty draft cannot accidentally erase the saved name. |
| 13 | Use a synthetic name containing spaces. Check whitespace folding to hyphens and the 63-character limit. |
| 14 | Reject invalid names and a changed local ID without a write. |
| 15 | Compare pending, local success and worker publication separately. |
| 16 | With no administering worker, allow the current installation to change its local label. |
| 17 | If publication fails, report that the local name was saved. Recheck the roster before retrying. |
| 18 | A revoked worker role must not publish the change. Test the local result separately. |
| 19 | Check draft retention while refreshing. Reopen after success to verify the local label. |
| 20 | No paging in the form. Restore the device selection by ID after resorting. |
| 21 | Check initial field focus, Tab to Save and reverse traversal. Back must not submit. |
| 22 | Traverse using the D-pad and verify no navigation consumes editor input. |
| 23 | Tap Save once. Check keyboard dismissal and label visibility on a short screen. |
| 24 | Resolve rename-device against the current route and device. Focused speech edits the field. |
| 25 | Check narrow and wide labels with duplicate worker names and enlarged text. |
| 26 | Use synthetic labels. Exclude real device names and key material from captures. |
| 27 | TestRenameLocalWithoutWorker, TestDeviceNameSetupPersists and TestDeviceDirectoryPoolNavigation cover local persistence and route selection. |
| 28 | V21, identity and Cluster owners. TestRoutedDeviceRenameRecovery and TestAttachedDeviceRenameRecovery verify partial save and retry. TestDeviceNameReviewWithdrawal checks the draft, message, Save position and demotion at two widths. Physical input remains open. |

## CL-02.clustername · Rename a device in cluster policy

| Field | Observation or acceptance check |
| --- | --- |
| 1 | CL-02.clustername r1. |
| 2 | Rename followed by the device name and, for multiple workers, the selected worker. |
| 3 | Cluster → Cluster Devices → another device → Rename. |
| 4 | Select a roster entry through the device card or command directory. Return by device ID. |
| 5 | Change the cluster label without changing the other installation’s local hostname. |
| 6 | Exercise an administrative console and attached personal display against the same worker. |
| 7 | Require current worker administration, matching review revision and an eligible worker or approved device. |
| 8 | [Cluster page](../../internal/app/cluster_pages.go) captures the policy base. [Directory persistence](../../internal/adapters/persistence/device_directory.go) updates the cluster and device pair. |
| 9 | Save name submits rename_device. Verify a single policy receipt and unchanged membership. |
| 10 | Compare the refreshed roster on both displays. An older reply must not replace the current name. |
| 11 | Show the chosen worker, target name, Device hostname field and Save name. |
| 12 | Check Back before submission and a single explicit Save. |
| 13 | Enter a valid hyphenated hostname and an invalid value. Check worker validation independently from local normalization. |
| 14 | Reject an empty value, removed target or obsolete policy revision. |
| 15 | Wait for the worker result. A pending review is not evidence of a committed name. |
| 16 | With no eligible target, do not offer an editable replacement for a different device. |
| 17 | After a lost reply, refresh the policy and check its receipt before another edit. |
| 18 | Remove the administrator role during review. Require a new review before any later submission. |
| 19 | Preserve the draft during an unrelated refresh. Never apply it to another worker. |
| 20 | No paging inside the form. Verify selection after the roster resorts. |
| 21 | Verify initial focus and forward and reverse traversal. Enter from the field must respect editor ownership. |
| 22 | D-pad selection must stay within the form until Back or submission. |
| 23 | Tap the intended worker among duplicate labels. Check the keyboard leaves Save reachable. |
| 24 | Resolve rename-device by owner and route. Reject a stale command after the target leaves. |
| 25 | Test long labels on narrow and wide displays with the keyboard visible. |
| 26 | Expose worker context without relying on color. Use synthetic names and redact identifiers. |
| 27 | TestDeviceDirectoryPoolNavigation covers link selection. TestMeshPolicyRecovery exercises policy recovery separately. |
| 28 | V21, policy and Cluster owners. TestRoutedDeviceRenameRecovery and TestAttachedDeviceRenameRecovery check policy revisions and stale refusal. TestDeviceNameReviewWithdrawal checks demotion. TestPolicyReviewWithdrawal and TestAttachedPolicyWithdrawal reject old reviews after readmission. Physical return remains open. |
