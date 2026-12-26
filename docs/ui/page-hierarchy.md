# Page hierarchy and acceptance catalog

[Shared fields and interaction rules](README.md) · [Test matrix](../verification/daemon-migration.md) · [Setup sequence](../lifecycle.md) · [Controller map](../controller-map.md)

Read each row as parent → child → operation. Slashes group siblings. Apply UI-01 through UI-09 at every level. These are minimum preservation and target requirements. **Preview** means a mock or placeholder with no implied backend. **New** identifies 0.2.1 work. Other rows describe behavior to carry forward and qualify, including known gaps. M0 must reconcile actual routes, conditional controls, menus and native prompts with these families and split out every child before conversion. An absent or broken baseline is recorded as a gap.

## Before the tabs and across tabs

| ID | Surface | Acceptance |
| --- | --- | --- |
| BO-01 | Launch → connect / unlock / retry | New daemon connection shows local status separately from cluster availability. Detect wrong installation, old service, locked keys, pending upgrade and repair. Never create a new identity on failure. Cancel private prompts safely. |
| BO-02 | Setup → welcome → adoption → profile → storage → service | New shared wizard follows L03. Show existing roots and expected changes, cancel before committing, resume by step and reject simultaneous setup. |
| BO-03 | Device key → network interfaces → personal key → enrollment | Preserve fingerprint review, passphrase and biometric choices, confirmation and recovery. Back and denial preserve previous grants. Support offline continuation and headless claim. |
| BO-04 | Hardware → providers → models → pools → verify → finish | New optional compute steps skip cleanly. Show per-component readiness, pending work, effective permissions and repair. Finish reconnects to the same installation. |
| SH-01 | Tab rail / navigation stack / contextual menu / overlay | Preserve title, icon, accessible name, selected state, shortcuts, scrolling, detail hierarchy and safe insets. An open editor, game or modal owns input. Restore selection on Back. |
| SH-02 | Global and contextual PTT / dictation / clarification / command browser | Apply UI-07 to each control, including off-button drag, locked release, second press, controller loss, ambiguous duplicate project names and stale actions. Browse and voice use identical availability. |
| SH-03 | Password, biometric, system keyboard, document chooser, runtime permission and installer prompts | Bind result to requesting session, origin and operation. Ignore duplicate callbacks, handle denial and app backgrounding, clear secrets, restore draft and focus. |
| SH-04 | Confirmation / error / reconnect / incompatible release / update in progress | Identify operation and target, show last committed state and safe next step. Cancel never commits. Retry cannot repeat a previously accepted command. Recheck access before showing retained content. |

## 1 · Comrades

**CO-01** Preview. Preserve Self, Librarian, Zvyo, Iskra, Puck, Kilo, Glitchi, Pico, Neon, Sprout, Zephyr, Bina, Lumen, Eco, Mira, Veda and Aura as represented in the [preview data](../../internal/hud/mockup_sections.go). Test each selector, profile, conversation preview, disabled affordance, scroll and return. No implied delivery, live friendship or compute grant. Keep [future Comrades behavior](../comrades.md) separately gated.

## 2 · Projects

The selected host owns its working tree. Include owner identity for duplicate names. Follow the [workspace contract](../workspaces.md). Exercise each operation locally and through an authorized remote owner when supported.

| ID | Surface | Acceptance |
| --- | --- | --- |
| PR-01 | Projects → New Project / Refresh / Project Repos | Show local and remote rows, host, checkout and partial failures. A timeout cannot turn the entire list into “no projects.” Pull after another host adds or removes a project. Preserve selection by durable ID. |
| PR-02 | New Project → device search → public source / private account / existing folder | Filter hosts, show eligibility, retain destination and distinguish missing tools from offline. Confirm tool installation on the intended host. Cancel leaves registrations intact. |
| PR-03 | GitHub enrollment → account / repository picker → checkout | Support authentication, expiry, denied scopes, filter and paging. Preview source, destination and owner. Detect conflicts, show clone progress, reconcile interrupted checkout and avoid duplicate registration. |
| PR-04 | Folder selection / Android document tree / default registration | Respect OS grant lifetime and selected directory. Show revoked permission, invalid root and unavailable storage. Reauthorize without silently redirecting writes. |
| PR-05 | Project detail → Edit registration / Checkout / Manual Task / VS Code | Show actual host and path, validate edits, confirm consequences and explain unavailable external integrations. Preserve repository on registration failure. |
| PR-06 | Project navigation → Chat / Files / Editor / Terminal / Tasks | Display text before each icon with space between buttons, visible selected state and distinct hit targets. Test narrow scroll and switching without losing drafts. |
| PR-07 | Chat → conversation index → older / new / general / rename / fork | Preserve ordering, paging, title, active conversation, fork origin and history. Resolve duplicate titles by ID. Protect unsent text across navigation. Resume unposted drafts by ID from the same open workspace. Omit message text from the row label and command. Drop selected run details on denial and discard drafts on personal lock. Pull only on the index. |
| PR-08 | Conversation → composer / attachments / Send / Stop / Steer | Follow streaming output without stealing scroll from earlier messages. Test cancellation before dispatch, queued cancellation, guidance during inference, interrupted streams and duplicate acknowledgments. Show selected owner and attachment errors. |
| PR-09 | Chat → model / Thinking / Context / permissions / bubble information | Restrict models by type, pool and availability. Show default versus effective settings, usage breakdown and provenance. Preserve unsupported states and Back. No implicit permission expansion. |
| PR-10 | Tool request → approval / rejection / terminal choice / remembered choice / repeat command | Identify requested operation, authority and scope. Recheck stale approvals. Distinguish one-time from remembered choices, preserve denial, handle timeout and prohibit automatic repetition after disconnect. |
| PR-11 | Files → directory pages → file / folder options → create / move / delete | Keep breadcrumbs, pagination and selected path. Validate names, boundaries, collisions and stale paths. Confirm destructive changes. Update listings only on acknowledged results. |
| PR-12 | Editor → open / edit / save / conflict / diff / discard | Preserve dirty buffer, selection and IME. Use expected revisions. Show changed-on-disk conflict, allow comparison and cancel, warn before losing edits and handle deleted or read-only files. |
| PR-13 | Git → changes → review / stage per file / commit / discard | Display branch, staged and unstaged state, diff and exact scope. Reject stale revisions, validate commit message and confirm discard. Refresh after transaction, preserve errors. |
| PR-14 | History / branches → detail / switch / rebase / conflict resolution | Preserve selected commit, changed paths and transaction status. Guard dirty trees, explain blocked steps and resume or abort only the identified operation. |
| PR-15 | Terminal → isolated session / input / resize / history / attach / takeover / stop | Preserve session ID, cursor and retained output. Keep chat, editor and shell drafts separate. Send text without Enter preserves the typed bytes. Require control before writing. Confirm takeover and termination, show lost process and prevent replayed input. No pull refresh. |
| PR-16 | Tasks → definitions / run confirmation / runs / result / output / attach / delete | Show actual owner, inputs, schedule when supported, status and run identity. Confirm execution and deletion separately. Recover from owner loss. Pull on indexes only. Preserve retained output and enforce attachment permissions. |

### Shared conversation and terminal controls

- **PR-17** Back opens session history. Plus creates a conversation. Pencil edits a saved title. Enter or keypad Enter sends and Shift+Enter adds a line. Keep the next draft editable while a turn is pending. Hover or activate a bubble to show Copy and Message information. Restore the same bubble on return. With Android playback available, verify Play changes to Stop on the speaking bubble. Switching bubbles must stop the previous reading. Completion and Stop must restore Play without cancelling generation.
- **PR-18** Model name opens a picker. Distinguish Save for this chat from an administrator’s scope default. Thinking and Context stay in the conversation column. Test default restoration, cancellation and permission loss during selection.
- **PR-19** Select terminal text by pointer or touch hold, copy selection or output and test Ctrl+Shift+C. Paste and Ctrl+Shift+V send input in a live chat terminal. Projects terminal paste remains a draft until Send. Test Ctrl+C interrupt, Ctrl+] navigation and independent history scrolling.

## 3 · Cluster

| ID | Surface | Acceptance |
| --- | --- | --- |
| CL-01 | Status → aggregate hardware | Retain CPU cores and threads, RAM, VRAM, disk capacity and estimated INT8 compute with units. Mark stale and partial totals. Deduplicate peers across paths. |
| CL-02 | Status → Devices | Separate columns for device, connection, route, via, latency, last contact, inference availability, each hardware measure and each lifetime usage total. Distinguish this device, direct, routed, retrying, offline, unknown and denied. Show disabled service independently of reachability. Distinguish a local hostname save from publication of the cluster name. Check both results when publication fails. |
| CL-03 | Status → Worker performance | Preserve sample definition and per-host, GPU, model, prefill and evaluation results. Use up to five recent successful executions exceeding 100 uncached input and 100 generated tokens for that text measure. Display missing samples honestly. |
| CL-04 | Cluster Settings → People and groups → person / group / access | Review members, roles and effective permissions. Confirm changes, handle denial and concurrent edits. Preserve quotas, sync interval in seconds and explicitly confirmed authority transfer with failure recovery. |
| CL-05 | Cluster → [incoming request](surface-register.md#cl-05alert--cluster-device-requests) or Devices → Add New Device → discovery / manual endpoint / pairing | Separate discovery from authorization. Review endpoint, claimed name and fingerprint. Show expiry, wrong key, rejection, retry and pending approval. Avoid duplicate identities across networks. |
| CL-06 | Device → hardware / providers / typed models / resources / usage | Render per-device tables with separate values and units. Show configured, loaded and native context, actual capability, activity, evidence time and provider errors. Keep device identity through refresh. |
| CL-07 | Worker settings → registration / alternate endpoint / update / network / pause / rejoin | Show exact target and authorization. Preserve grants during updates. Distinguish temporary pause, reachability, rejoin and retirement. Show pending or unsupported remote administration. |
| CL-08 | Worker settings → remove node → confirmation | Name and fingerprint, consequences for work and data, and explicit warning that using this node again requires setup from scratch. Cancel is harmless. Recheck authority, roster and outstanding work. Preserve history, propagate retirement and reject stale resurrection. Test a disposable identity through rendered clicks. |
| CL-09 | Pools → Chat / Project / Comrade / Research / custom → Devices / Authorized Users / policy | Show membership, assignment, capability and access independently. Exercise add user, pool selection, rename and edits where supported. Reconcile stale roster, empty pool and incompatible model. |
| CL-10 | Routing / queues / work → filters / order / recent tasks / task detail | Display visible queues, owner, executor, progress, blocked reason, receipts and cancellation. Preserve ordering and filters. Transit conveys no extra access. A disconnected owner cannot be replaced by arbitrary selection. |
| CL-11 | Tasks → Every Hour / Day / Week / Month / Webhooks | Preview where unimplemented. Preserve grouping, navigation and explicit unavailable states. Distinguish from project task execution. |
| CL-12 | Inference → Text Generation / ✓ Decision Generation / Image Generation / Text-to-Speech / Speech-to-Text / Video Generation | Apply the following shared matrix to every page. Never hide the sole table behind another action. Use a clear unsupported state for measurement or provisioning a provider cannot supply. |
| CL-14 | Cluster Devices → this device → Performance | Inspect local hash queue health. Save recent telemetry, capture with an authorized worker, start or stop a diagnostic session, page through saved records and export on supported platforms. Preserve local results after peer failure. |

### Decision Generation and shared inference acceptance

Use [Decision Generation](../decision-generation.md) as the API authority. Apply presentation, installation and recovery rules to all six types. Exercise each applicable rule independently.

| ID | Required observable result |
| --- | --- |
| UI-CL-DG-001 | Checkmark and accessible Decision Generation label on Cluster. Voice and directory open the same destination. |
| UI-CL-DG-002 | Opening the page exposes Models by Host, Prefill TPS and Eval TPS directly in that order. Vertical scrolling is sufficient. |
| UI-CL-DG-003 | Models form rows and authorized hosts form columns with stable identities, including eligible hosts missing every model. |
| UI-CL-DG-004 | Clef, Clef-2, Nemotron 3.5 Decision and Laya variants appear in their own catalog and stay out of Text Generation and ordinary chat selection. |
| UI-CL-DG-005 | A verified ready installation shows a checkmark and accessible status. No repeat Verify operation or verification download. |
| UI-CL-DG-006 | A missing approved model offers immediate Copy for a verified peer, Checking source during hashing or Source unavailable for an installed but unverified peer. Download requires cost confirmation. Cancel setup acts in the same cell. Unknown inventory never implies missing. |
| UI-CL-DG-007 | Denied, unreachable, paused, incompatible, unsupported and full hosts explain the blocking reason without offering a misleading action. |
| UI-CL-DG-008 | Activation identifies model, tag, host, provider, storage and context implications. Revalidate entitlement and capacity at dispatch. |
| UI-CL-DG-009 | Deduplicate repeated orders. Show queued, copying or downloading with percent when known, Cancel setup, import, verification, ready, failure and retry on the correct cell, including after reconnect. |
| UI-CL-DG-010 | Verify first installation automatically before promotion. Preserve evidence for unchanged installations. Distinguish a pulled artifact from runner compatibility. |
| UI-CL-DG-011 | Use full native context by default where supported. Show explicit overrides and resource failures. Never inject unsupported generation options. |
| UI-CL-DG-012 | Retired context aliases cannot reappear as distinct catalog rows through stale cache or replication. Preserve historical references. |
| UI-CL-DG-013 | Prefill TPS uses measured compatible input tokens and duration for the indicated model and host. |
| UI-CL-DG-014 | Eval TPS uses measured compatible generated tokens and duration independently of prefill. |
| UI-CL-DG-015 | Unsupported or absent rates show an explanation. Decision usage, latency, calls and questions cannot substitute for measured generation speeds. |
| UI-CL-DG-016 | One cell per value with synchronized headings and recoverable row labels. Exercise both ends of each grid on phone and desktop. |
| UI-CL-DG-017 | Pull and explicit refresh update all three tables consistently. Partial errors preserve other hosts and display freshness. |
| UI-CL-DG-018 | Keyboard, controller, pointer and touch select the intended cell. Voice navigation never orders a download automatically. |
| UI-CL-DG-019 | A routed installation or structured request has the same authorization and result semantics as direct access. Loss of route cannot duplicate work. |
| UI-CL-DG-020 | Validate Noul, Choice, Score and combined requests, malformed or oversized input, unavailable models and typed answer errors against the documented contract. No fallback to free-form text. |

**CL-13** Both Cluster gears reach the same settings page and restore the selected status view. Preserve disabled OpenAI and Cerebras placeholders. Keep the device pause or resume control and serving state above resources. Separate each pool eligibility toggle from the device detail action. Test filter changes and the input and output detail for each permitted task.

## 4 · Research

**RE-01** Preview. Your Research → Curing Cancer / Finding Aliens. Other opportunities → Drug Research / Einstein@Home / NFS@Home. Check each selector, own and friend contribution displays, units, navigation and explicit mock labeling. No implied BOINC work or automatic enrollment. See [Research](../research.md).

## 5 · STMPCK

**GA-01** Gallery → each catalog ID → setup → start or resume → gameplay → pause / return / replay where supported. Enumerate the pinned catalog per build, record ID, exact title, setup controls, supported input and resume policy for every game. Require unique normalized voice titles against other games and tabs. Gallery, directory and voice always land on setup with the exact title at the top. Player input starts play. Check saved state, focus, controller loss, audio, pause, backgrounding and return. Keep gameplay input isolated from shell gestures and daemon reconnection.

## 6 · Apparat Global Planning Agent

**AG-01** Check Android bubble playback as in PR-17. Preserve existing prompt and conversation surfaces, model and permission controls where available, cancellation and streaming rules from PR-07 through PR-10. An unsent planning prompt has a display-local history row after leaving the composer. Select by ID, keep it distinct from a saved header, and remove it on submission or personal lock. Verify global versus project scope, knowledge lookup, tool approval, budgets, history, interrupted session recovery and denial of unauthorized cross-project data. Opening a prompt cannot schedule work.

**AG-02** On wide desktop keep the session directory, conversation and terminal together. Selecting a session changes both associated panes. Activate each divider, resize by arrows or drag and exit with Back or activation. Preserve layout preferences. Narrow views use the history page. Test Page Up/Down and right stick outside the editor.

**AG-03** Drag left from resting PTT to open the planning agent with listening locked. Show text in Prompt. Slide right to finish and stage the utterance. Keep the result editable until an explicit Send or Steer. Distinguish this from upward lock and downward finish. Check cancellation, no accidental dispatch and Android native keyboard return.

## 7 · Settings

| ID | Surface | Acceptance |
| --- | --- | --- |
| SE-01 | Updates → check / available version / confirmation / install / restart | Distinguish installed, running and published versions. Verify integrity and compatibility before cutover. Handle cancelled native confirmation, offline check, failed activation and safe recovery. |
| SE-02 | Personal Identity → screen name / edit / unlock | Validate and persist display changes without altering keys. Respect locking and biometric cancellation. Separate personal and device identity. |
| SE-03 | Network Interfaces → Select network interfaces for Apparat to use | In-app child page shared with setup. One selection per interface, readable addresses, effective incoming and transit behavior, apply and cancel. Show outgoing-only capability and route diagnostics on limited platforms. Never imply a public fallback. |
| SE-04 | Voice Commands → Browse available commands / spoken choices | Dedicated card, description and full-screen browser with search, contextual paths, exact and suggested results, no-match recovery and accessible clarification. Verify both PTT controls and remembered preference. |
| SE-05 | Default Thinking Level / session naming | Explain applicability and defaults. Preserve per-chat choices and validate persistence after restart. |
| SE-06 | Appearance / Navigation and Window / Speech Recognition / Bindings | Exercise each theme, layout, navigation, speech and binding control present on the platform. Test unsupported options, conflicts, cancellation, persistence and recovery from missing input devices. |
| SE-07 | New local daemon → status / startup / activity / diagnostics / repair | Show daemon, client, API and schema versions, ownership, uptime, readiness, last sync, routes, errors, effective grants and redacted export. Explain close GUI versus stop service. Confirm service interruption and reconnect. |
| SE-08 | New setup review → capabilities / providers / models / limits / background policy | Reopen L03 choices without re-enrollment. Present platform restrictions and power implications. Verify disabled roles cease advertising and work drains safely. |

**SE-09** Existing Diagnostics includes Doctor, Smoke test, Logs and Verify guidance. Preserve local troubleshooting when the daemon is down. Label commands requiring a development checkout. Separate diagnostics from changes to service configuration.

**SE-10** Preserve the stable settings IDs in [HUD content](../../internal/hud/content.go), including the legacy internal network action ID. Chat session names selects a naming model for new sessions. Speech Recognition selects an offline model. Exercise missing models, persistence, restore defaults and restart-required indications. Bindings explains previous, next and direct tabs and PTT.

Every unlisted dynamically generated control found during M0 needs a child record, including edition-specific settings, game menus, native dialogs and denied states. A changed route requires its test, action provider, help and knowledge update in the same change.
