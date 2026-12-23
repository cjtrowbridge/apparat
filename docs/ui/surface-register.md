# Migration surface register

Use this with the [page requirements](page-hierarchy.md), [28 field definitions](README.md), [declared interfaces](../verification/desktop-inventory.md) and [verification matrix](../verification/daemon-migration.md). Each space-separated child key represents a distinct r1 record. Append it to its family with a dot. Each child inherits the exact family acceptance text and the field rules below. The family remains a separate parent record. Stable child keys are independent of display names. Nested keys include the return path. Instantiate per host fingerprint, project ID, session, provider or other durable entity in the fixture. Never publish real private identifiers.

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
| PR-05 | registration checkout manual vscode | Checkout owner, RemoveProject and platform opener. Separate unregister from file deletion. |
| PR-06 | chat files editor terminal tasks | Workspace by checkout ID. Verify labels, spacing and tab focus. |
| PR-07 | index older new general rename fork | Workspace and ForkChat. Preserve source session and pagination. |
| PR-08 | composer attachments send stop steer preview | ControlChat and WatchChatPreview. Verify pending job and final reply separately. |
| PR-09 | model thinking context permissions bubble playback | The Android host owns playback and reports its state. AvailableChatModels, ChatModelSettings and SaveChatModel. Compare session and project scope. |
| PR-10 | approve reject terminal remember repeat | DecideChatTerminal. Only the first accepted decision resumes work. |
| PR-11 | directory older file folder create move delete confirm | Workspace and WatchDirectory. Reconcile invalidations with open editors. |
| PR-12 | open edit save conflict diff discard | Workspace at file base revision. Reject stale replacement. |
| PR-13 | changes review stage commit discard | GitSession against the selected working tree and index. |
| PR-14 | history branches detail switch rebase conflict | GitSession. Preserve unstaged work and show conflict recovery. |
| PR-15 | isolated input resize history attach takeover stop | Terminal host and control lease. Never repeat input after disconnect. |
| PR-16 | definitions confirm runs result output attach delete | Task owner by run ID. Check [durable results and history](#pr-16runs--task-history-and-outputs) after reconnect. |
| CL-01 | hardware capacity totals | Inventory and peer observations. Count physical hosts once. |
| CL-02 | devices connection route availability usage | WorkerDirectory and GUIPeers. Check stale and current samples separately. |
| CL-03 | performance samples | Worker measurements. Assert the qualifying sample count and units. |
| CL-04 | settings people groups person group access | ClusterPage with current administrator access. Recheck effective roles. |
| CL-05 | add discovery manual pairing send receive trust replacement alert | ClaimWorker and PairDialog cover setup. [Inline device requests](#cl-05alert--cluster-device-requests) use the approving owner’s inbox. Discovery supplies no authority. |
| CL-06 | hardware providers models resources usage | Selected fingerprint and inventory. Check loaded versus configured model. |
| CL-07 | registration alternate update network pause rejoin | ClusterPage and NetworkInterfaces. Confirm the specific worker and check propagation. |
| CL-08 | remove confirmation cancel retired | Worker membership owner. Test tombstone, preserved history and scratch setup warning on a disposable identity. |
| CL-09 | chat project comrade research custom devices users policy | Pool policy revision, assignments and access controls. Exercise a stale save. |
| CL-10 | routing queues work filters order recent detail | Queue owner and executor receipts. Verify permission before showing payloads. |
| CL-11 | hourly daily weekly monthly webhooks | Keep preview state distinct from persisted task triggers. |
| CL-12 | text decision image tts stt video | For each type instantiate .models, .download, .progress, .cancel, .prefill and .eval. Apply all twenty DG checks, including unsupported measurements. ModelOperation needs worker authorization. |
| CL-13 | statusgear clustergear openai cerebras | Shell return path. Disabled provider cards cannot trigger work. |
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

The approving device shows both kinds of request inline. The sender’s setup and the separate worker claim flow have different permissions. These observations cover the approving view on 0.2.46.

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
| 10 | Poll every two seconds while idle. Drop the old pending read on decision, then refresh. Expire visible rows locally even during a read. |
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
| 24 | The open action uses kind device-request, owner cluster and target request ID. Voice can navigate to review. It cannot decide. |
| 25 | Rendered at 390 and 1280 pixels wide by 844 high. Verify maximum text scale and safe insets on hardware. |
| 26 | Purpose and expiry are textual. Keep addresses, fingerprints, passwords and identity material out of logs and public captures. |
| 27 | TestClusterDeviceAlerts, TestDeviceRequestInbox and TestDeviceRequestExchange passed on 0.2.46. |
| 28 | Cluster and identity owners. [Timed denial and block](../../journal/2026-12-22.md#timed-cluster-alert-and-device-block) and [recovery](../../journal/2026-12-22.md#0246-delivery-and-relay-recheck) used private Linux installations. Keep V19 and V21 hardware input and accessibility checks open. |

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
| 9 | Explicit Run creates an ID. Built-in execution reserves it once. Reopening output uses the existing ID. Request deletion separately on the local owner. |
| 10 | Requery history after a lost acknowledgment. Treat a missing route as a failed read. Only the owner can report the retained state. |
| 11 | Show task, state, failure reason when present and start time when available. Page newest IDs first, thirty per page. |
| 12 | Next task page and Older runs require a cursor. External definitions have no Run button. Completed runs offer Open output. |
| 13 | Result, output and Output details are child views. Attachment selection returns to the project conversation. |
| 14 | Run requires selection and explicit activation. Deletion changes to Confirm Delete output before dispatch. Recheck remote availability of this control during hardware review. |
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
| 28 | Workspace owner, V20. Physical keyboard, controller, touch, accessibility, remote control availability and end-to-end load checks remain open. |
