# Review of Apparat’s 17 current plans · December 19, 2026

Reviewed against [the roadmap](../../ROADMAP.md), [the product contract](../../README.md) and [the current index](../../plans/current/index.md) at `de9336f` (0.2.9), including the local speech verification notes. Plan links below identify the files at review time. The numbered sections are recommendations, with no change to execution authority or plan status.

## Execution checklist

As of December 20, seven plans contribute to the active daemon and cluster checks. Six unfinished plans moved to future pending a separate work period or an external prerequisite. Three Phase 4 plans and canonical build recovery passed acceptance and moved to past. The numbered review below preserves the original recommendations.

The review covered 17 plans. Each row tracks the next verifiable result. Completing one result does not close the entire plan. Update the linked plan and journal with evidence before changing its status.

| ID | Plan | Status | Next result |
| --- | --- | --- | --- |
| 1 | [Universal daemon and lifecycle](../../plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md) | Active | [SSH receiver recovery](../../journal/2026-12-24.md#v11--ssh-loss-and-receiver-process-loss), offline recovery, [alias exclusion](../../journal/2026-12-22.md#0243-delivery-and-enrollment-retry) and locked Pixel eviction passed. [Linux startup without HOME](../../journal/2026-12-22.md#0244-delivery-and-linux-storage-recovery) passed in private mounts. [Managed upgrade and recovery](../../journal/2026-12-22.md#v01-v12-v13-and-v16--managed-guest-service) passed in a Linux guest. [Two-page local history](../../journal/2026-12-22.md#m4-v14-and-v15--packaged-history-over-two-pages) passed on both displays. Check M4–M5 live history and relay continuity. Reconcile M0 ownership and M1 recovery decisions. |
| 2 | [Cluster retirement, connectivity and inference](../../plans/current/2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md) | Active | Stage 0.1–0.8. Direct-device and [duplicate name](../../journal/2026-12-24.md#same-name-devices-and-usage) fixtures passed. [Worker controls](../../journal/2026-12-24.md#worker-controls-and-delayed-choices) rejected delayed writes. Check live endpoint discovery, overlapping physical networks, connected mobile idle costs, remaining model operations and physical endpoint changes. |
| 3 | [Node identity and REST](../../plans/current/2026-11-22-12-00-00_node-identity-and-rest.md) | Active | Packaged Linux diagnostic access, rotation, restart and withdrawal passed. [Terminal setup](../../journal/2026-12-24.md#phase-10-and-v11--linux-client-only-selection) covered failed unlock and recovery before the first network selection. [Packaged Linux review](../../journal/2026-12-22.md#0238-delivery-and-personal-display) verified consent and rotation. [Two guest networks](../../journal/2026-12-22.md#phase-10--bootstrap-and-dns-on-two-linux-networks) verified scoped bootstrap and publication. [Worker trust](../../journal/2026-12-24.md#stage-02-and-v21--lifetime-of-worker-trust) rejected stale choices and concurrent registration changes in fixtures. [Independent review](../../journal/2026-12-24.md#independent-confirmation-and-attached-worker-review) rejected demotion during comparison. Check physical roaming and other platform listeners. |
| 4 | [Personal identities, policy and first pool queue](../../plans/current/2026-11-22-15-00-00_personal-cluster.md) | Active | [Native defaults](../../journal/2026-12-22.md#phase-12--native-model-defaults-on-the-three-surviving-workers) matched for all 19 installed entries. Two readers recovered after signed queue compaction, demotion and readmission. Missing admin receipts now fail catch-up. [Interrupted enrollment](../../journal/2026-12-22.md#0243-delivery-and-enrollment-retry) recovered on private Linux displays. The [retention audit](../database.md#what-current-queue-cleanup-retains) records which families have no general limit. [Paired ordering recovery](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) passed in isolation. Physical administration and compromised personal key recovery remain open. |
| 5 | [Owner-hosted workspaces](../../plans/current/2026-11-23-14-00-00_owner-workspaces.md) | Active | Direct and attached clients preserved a losing draft under concurrent load, recovered a [64 KiB edit](../../journal/2026-12-22.md#v03--bounded-edits-and-personal-lock) and correlated paired captures in fixtures. [Task history and timing](../../journal/2026-12-22.md#phase-11c--owner-task-timing-history-and-lost-replies) passed in fixtures. [Shared watches](../../journal/2026-12-22.md#phase-11c-and-stage-05--shared-workspace-watches) passed scoped denial and replay in isolation. [Packaged local removal](../../journal/2026-12-22.md#0257-delivery-and-registration-recovery) passed. [Android export and live withdrawal](../../journal/2026-12-24.md#live-withdrawal-and-android-export) passed. [Concurrent Linux and Pixel edits](../../journal/2026-12-24.md#physical-concurrent-edits-and-withdrawal) and live withdrawal passed. [Packaged second review](../../journal/2026-12-24.md#0260-delivery-and-packaged-conflict-recovery) passed on Linux. Verify sustained load and repeated conflict on the updated Pixel. |
| 6 | [Cluster model distribution](../../plans/current/2026-12-18-10-41-36_cluster-model-distribution.md) | Active | [Pending cancellation and restart](../../journal/2026-12-22.md#0258-delivery-and-second-bridge) passed in fixtures. Verify Android and a second GUI converge during a real worker restart. |
| 7 | [Serial Ollama GPU hosts](../../plans/future/2026-11-30-10-10-00_serial-ollama-hosts.md) | Future | Qualify one R720 at a time. The V100 host answered on CPU during the relay test. |
| 8 | [Chat terminals](../../plans/current/2026-11-25-13-35-07_chat-terminals.md) | Active | Isolated Vim takeover, Unicode history and [changed approval targets](../../journal/2026-12-22.md#v20--stale-terminal-target-during-approval) passed. [Both packaged Linux clipboard paths](../../journal/2026-12-22.md#0256-delivery-and-terminal-handoff) passed. [Packaged short split](../../journal/2026-12-24.md#0259-delivery-and-packaged-terminal) passed. [Pixel compact Terminal and Split](../../journal/2026-12-24.md#physical-compact-terminal) passed with the keyboard open. Check physical clipboard and approval recovery across a route change in both chat scopes. Both scopes passed [approval, withdrawal and completion replay](../../journal/2026-12-24.md#v10-and-v20--terminal-approval-and-receipt-handoff) through a second fixture relay and a new desktop session. Both scopes passed isolation of composer and terminal input at two widths. A real Linux command crossed its deadline and retained the stop receipt. Both chat owners executed a second job during a pending command in direct and routed fixtures. |
| 9 | [Owner agent harness](../../plans/future/2026-11-23-21-00-00_owner-agent-harness.md) | Future | Migrate one fixture conversation, rebuild its index and recover a lost acknowledgement. |
| 10 | [Local project repositories](../../plans/future/2026-11-17-20-34-03_local-project-repos.md) | Future | Verify device-code enrollment and private clones for two separate Linux users. |
| 11 | [Offline local workspaces](../../plans/future/2026-11-18-10-27-42_local-project-workspaces.md) | Future | Run the offline Deck edit and the first-time Pixel editing check. |
| 12 | [Android chat speech](../../plans/future/2026-12-19-20-13-25_chat-speech.md) | Future | Replay a representative multi-sentence chat with the owner and verify Stop and switching. |
| 13 | [Canonical build recovery](../../plans/past/2026-11-17-12-43-19_recover-canonical-builds.md) | Past | All 30 deltas accounted for. Clean dependency resolution, delivery safeguards and full verification passed. |
| 14 | [STMPCK embedding](../../plans/future/2026-11-17-11-08-46_embed-stmpck.md) | Future | Setup and resume tests passed. Check standalone parity, voice launch, save isolation and update behavior for all 18 titles. |
| 15 | [Settings last](../../plans/past/2026-11-17-14-00-00_settings-last.md) | Past | Seven-tab order and appended-game regression passed. |
| 16 | [Desktop divider drag](../../plans/past/2026-11-17-15-00-00_desktop-divider-drag.md) | Past | Both Linux drag checks and width limits passed. |
| 17 | [Selector label wrapping](../../plans/past/2026-11-17-15-20-00_wrap-selector-labels.md) | Past | Narrow Cluster and Projects renders passed. |

### Recovery checks shared across plans

- [x] On 0.2.10 the Pixel on separate Wi-Fi reached three workers, refreshed Projects and Tasks and completed a real global chat with the desktop GUI closed. A second GUI and three replicas agreed on the executor and result.
- [x] In isolation, interrupt a running job, read the claim through a second device, make all routes unavailable, restore the backup and then the primary, and require a single provider call.
- [x] In isolation, restart the worker listener on a new port, reject another key and persist the verified endpoint. The resolver supplied the candidate address.
- [x] With injected name results, reject a different key before HTTP, authenticate a moved worker, prevent stale and conflicting updates, and recover over a GUI relay when lookup is empty.
- [x] With synthetic interfaces and DNS-SD packets, select a matching secondary IPv4 address, reject overlapping active interfaces, expired and malformed records and off-subnet responses. Physical roaming with a changed address remains open.
- [x] Interrupt the only physical bridge during a Projects read. The Pixel showed three unavailable workers. On 0.2.10 recovery required manual Refresh.
- [x] On 0.2.11 the attached 1280-pixel desktop showed remote history alongside the active conversation and opened the same test reply.
- [x] On 0.2.11 the Pixel showed worker errors and restored Projects automatically within 36 seconds of relay restart after a 15-second outage.
- [x] On the LAN each worker saw two direct phone connections, Projects refreshed and transit was idle. Back on separate Wi-Fi all three direct probes timed out and six relay connections returned.
- [x] Bound the lifetime of the six prior LAN sockets after roaming. All were still listed after a minute and gone by the five-minute check. The exact expiry time is unknown.
- [x] Prove physical failover through a second approved bridge. On 0.2.19 the Pixel recovered the live Files view in both directions and showed a new owner file after each interruption. See [physical evidence](#two-bridge-recovery-on-0219).
- [x] On the Pixel, reopen a changed owner file and observe its removal in Files through the relay. Cleanup restored the prior Git status.
- [x] In isolated routed tests, recover a draft, save and restore an edit, reject a stale save, demote an editor and close a blocked reader’s watch.
- [x] Verify idle access withdrawal, rendered clearing at 390 and 1280 pixels, late reply suppression and draft recovery after reopening the client database.
- [x] In isolation, recover one project reply after relay loss, resume a running shell on a backup relay without repeating input and verify separate control and view revocation.
- [x] In isolation, cancel a pending owner-side hash task through the relay. Recover a separate signed result after reconnection and verify the queue cursor and duplicate handling.
- [x] In isolation, lose both routes during inference, retry Stop twice on the backup, then read the cancelled result on the primary with one provider call.
- [x] Recover from a cursor older than the retained history using signed reader pages. Restart the local replica after 64 rows. Confirm withdrawal removes a first page committed while a policy snapshot was in flight.
- [x] Reopen the queue database, repeat a signed completion after lease expiry and deny a revoked device access to current and stale cursors.
- [x] Interrupt a synthetic download, restart the worker pool and listener, cancel a retry and reject delayed progress from both attempts.
- [x] Walk the handbook from its root in both chat scopes and check unavailable observations, seven guidance scenarios and a scripted decision replay.
- [x] With qwen3.5:4b, read the setup, mesh troubleshooting and decision articles and validate a typed decision without dispatch. The mesh case passed after adding its reference to the knowledge tool. Answer quality remains a separate check.
- [x] In isolation, verify project task approval and immutable artifact recovery, per-executor rates, a signed pause and permanent withdrawal of a disposable peer.
- [x] On 0.2.12, an isolated directory watch regained a fresh snapshot and later file updates after worker restart. Leaving the view preserved the shared client. The release passed on Pixel 4a and trashcan0.
- [x] Fail a relay listener with all sixteen slots occupied. Verify overflow closure, prompt release and replacement with existing grants. Check catalog and Git reads under load and recover terminal updates on eight simultaneous readers through an alternate relay in isolation.
- [x] Reconcile all 32 fixed v1 worker paths and the two registry templates with OpenAPI. Check 13 pinned TLS exchanges and six loopback reads.
- [x] Verify concurrent policy and queue progress, interrupted receipt recovery and role withdrawal with independent administrators in a routed fixture.
- [x] Compare all four Decision Generation rows on each of three workers from the Pixel and Linux. See [live observations](../../journal/2026-12-22.md#live-model-inventory).
- [x] Recover a single authenticated read when the preferred relay accepts TCP but stalls before TLS completes. [TestMeshSilentNeighbor](../../internal/app/device_requests_linux_test.go) checks the alternate, caller and worker identity.
- [x] Restart a client job executor while two validators are offline. Reconnect them separately. [TestClientClaimRestart](../../internal/app/inference_recovery_test.go) checks the remaining wait, preserves the original attempt and blocks conflicting votes.
- [x] Change one user's role on a disposable worker with two independently routed consoles. Both drop cached administrator access and clear denied projections. Reconnect with ordinary member rights. Verify that a timeout or expired session preserves the last observation.
- [x] Render connection and inference separately across nine transitions at 390 and 1280 pixels. Verify denial and unsupported status through the negotiated directory view. See [GUI checks](../../internal/adapters/gui/cluster_pages_test.go) and [local frames](../../internal/adapters/localclient/wire_linux_test.go).
- [x] Exercise bounded relay forwarding with paired sockets and virtual time. A blocked downstream writer halted upstream progress. Silence and lifetime expired independently. The [fixture](../../internal/app/mesh_load_linux_test.go) also covers the full replay cache and incompatible roster participants.
- [x] Measure full direct and GUI-routed inventory refreshes with and without a cached login. Restart a disposable worker on a different port with multicast disabled. The relay authenticated an injected name result. The caller kept its original endpoint and identity.
- [x] Verify one and two reported hops, negotiated legacy, current and enrollment TLS, withdrawn observations, delayed outcomes, bounded ranking, nonce, scope and expiry checks in isolation.
- [x] Exercise an approved member and an administrator over separate relay connections across all four default pools. Verify text grant removal, independent decision permissions, priority and receipt isolation.
- [x] In isolated three-worker runs, interrupt a worker owner or client-job voter after provider start. Reopen the executor and reconnect the absent peer on another port. All replicas retained the same result with one provider call.
- [x] Stop a queued job without an executor, retry and check cancelled job, task and result projections after scheduler reconstruction.
- [x] Exercise the Linux diagnostic owner socket and eight HTTP reads. Reject stale tokens after lock and restart. Close the explicitly granted listener on withdrawal. Verify terminal chat opens no listening socket in the process during creation and listing.
- [x] Restore a two-worker result after expansion. Reject a damaged receipt before admission and preserve the first result on a conflict.
- [x] Render withdrawal with a pre-existing catalog reply at 390 and 1280 pixels. Require immediate command withdrawal and one registration recheck.
- [x] Reserve the incomplete component on a disposable Linux volume. Simulate allocation failure before fetch, reject concurrent staging and resume after cancellation and interrupted local import.
- [x] After readmission, reject delayed inventory, progress, role and denial responses on [two fixture consoles](../../journal/2026-12-22.md#stage-04-and-05--readmission-on-two-consoles).
- [x] Verify reported direct, one and two relay sign-ins and [render both measurements](../../journal/2026-12-22.md#stage-07--worker-sign-in-observations) at both widths in isolation.
- [ ] Complete the remaining service matrix and documentation checks in the cluster plan. Pixel save, project chat and isolated shell passed on the disposable checkout. Single-bridge interrupted result recovery passed. [Global in-flight delivery and Stop](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) passed on alternate bridges. Check the project request and pending approvals on hardware.

<a id="stage-0-audit-through-0252"></a>

### Stage 0 audit through 0.2.67

The [0.2.53 Pixel check](../../journal/2026-12-22.md#0253-delivery-and-pixel-table-navigation) reached both route columns with injected gestures while locked. The [0.2.54 follow-up](../../journal/2026-12-22.md#0254-delivery-and-locked-directory) verified both unlock notices and 53 GUI checks. Version 0.2.53 passed [174 race checks](../../journal/2026-12-22.md#0253-release-stamp) and 51 GUI tests. The examples below identify the isolated checks to repeat. Each row remains open while the listed evidence is missing.

| Stage | Isolated coverage | Remaining acceptance |
| --- | --- | --- |
| 0.1 | [Connection paths](../cluster-overlay.md#which-connection-a-request-uses), TestMeshReconnect, TestMeshRefreshCost and [three private network stacks](../../journal/2026-12-24.md#stage-01-and-03--three-private-network-stacks) with [kernel counters](../../journal/2026-12-24.md#stage-01-and-04--tcp-activity-on-private-links) | Compare authenticated direct and routed reads during a real endpoint change. [Narrower directory reads](../../journal/2026-12-24.md#stage-01--interactive-route-cost) reduced local median routed first contact from 19.46 to 16.01 ms. Repeat on hardware. |
| 0.2 | TestMeshWorkerNameRecovery, TestMeshWorkerPortRecovery, TestDiscoveryIngress, [overlapping links](../../journal/2026-12-24.md#stage-02-and-03--live-sockets-on-overlapping-virtual-links) and [two guest networks](../../journal/2026-12-22.md#phase-10--bootstrap-and-dns-on-two-linux-networks) | Discover a moved physical peer without manual address replacement and check conflicting networks. |
| 0.3 | TestMeshReportRanking, TestMeshReportValidation and TestMeshReplayCapacity | Both physical routes carried live traffic. [All three workers returned to LAN and mesh](../../journal/2026-12-24.md#three-worker-lan-return). Check the selected path and expiry independently of queue membership. |
| 0.4 | TestRouteWorkers, TestMeshPendingWithdrawal, TestMeshStreamLimits, TestTransitWithdrawal, TestMeshPolicyRecovery and [paired authority recovery](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) | [Disconnected bridge controls](../../journal/2026-12-24.md#0261-delivery-and-bridge-baseline) passed. Observe permission withdrawal and connected idle costs on the actual client and bridges. |
| 0.5 | [Worker process interruption and deep directory checks](../../journal/2026-12-22.md#stage-05-and-06--process-loss-and-deep-directory-watches), TestAttachedMeshSaveRecovery, TestAttachedTerminalReconnect, [capture withdrawal](../../journal/2026-12-24.md#stage-05-and-v21--diagnostic-targets-and-personal-sample-scope) and TestMeshWatchWorkerRestart, plus [terminal input handoff](../../journal/2026-12-22.md#v20--terminal-input-handoff) | Compare live model progress, cancellation and shell recovery on both consoles. See the [service matrix](#stage-0-service-coverage-on-0217). |
| 0.6 | TestInferenceReceiptPartition, TestMeshPoolBacklog, TestMeshDeviceJobs and [withdrawn voter restart](../../journal/2026-12-24.md#v04-and-stage-06--restoring-a-withdrawn-voter) | [Physical job and cancellation](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) matched on three workers. Verify provider count independently. |
| 0.7 | TestKnowledge, TestKnowledgeProjectScope, [packaged record paging](../../journal/2026-12-24.md#0267-delivery-and-packaged-record-paging), [packaged Linux status](../../journal/2026-12-24.md#0265-delivery-and-packaged-cluster-status) and [rendered hardware freshness](../../journal/2026-12-24.md#stage-07-and-v21--hardware-freshness) | [All 17 bounded cases passed](../../journal/2026-12-22.md#stage-07d--complete-handbook-replay-on-0246). The [0.2.55 follow-up](../../journal/2026-12-22.md#0255--release-tests-and-handbook-follow-up) missed a compatibility choice. The [candidate replay](../../journal/2026-12-22.md#stage-07d--compatibility-choice-repeated) still missed one global answer. The [0.2.61 replay](../../journal/2026-12-24.md#stage-07d-full-installed-replay-on-0261) passed 13 of 17. [Five of six repeats](../../journal/2026-12-24.md#repeated-optional-cases-on-0261) passed with a different compatibility miss. Verify connected mobile cost and remaining hardware interaction checks. |
| 0.8 | [Earlier Files failover](#two-bridge-recovery-on-0219) was observed on hardware. [Build 240 probes](../../journal/2026-12-22.md#0258-delivery-and-second-bridge) reached both relay ports separately. The second bridge then went offline. [December 24 handoffs](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) passed after hint renewal. [LAN return](../../journal/2026-12-24.md#three-worker-lan-return) passed for all three workers. | Require the complete live topology and service checks before resuming later stages. |

### Stage 0.8 evidence on 0.2.42

The [published device checks](../../journal/2026-12-22.md#0242-delivery-and-physical-controls) confirm the off-LAN control, phone discovery lifetime and primary bridge connectivity. They leave the second bridge, authenticated live operations and endpoint changes open. [Resource observations](../../journal/2026-12-22.md#stage-01-and-04--resource-comparison) isolate the additional cost of routed reads in the fixture. The direct median was close to the investigation threshold. [Recovery checks](../../journal/2026-12-22.md#v01-and-v11--signed-linux-recovery-on-0242) cover the two service roles and a private GNOME session. The [approved-response interruption](../../journal/2026-12-22.md#phase-10--interrupted-enrollment-replies-after-0242) is a subsequent receiver test.

### Stage 0.7a reference review through 0.2.41

| Reference | Evidence and limit |
| --- | --- |
| [README](../../README.md) and [ROADMAP](../../ROADMAP.md) | The path diagram distinguishes direct, routed, local and disconnected work, then separates session home, queue, validator, executor and receipt. The Phase 10 physical gate remains open. The current second bridge was offline during verification. |
| [Overlay](../cluster-overlay.md) and [identity](../node-identity.md) | Checked fixed port, fresh managed and legacy policy, explicit grant changes, expiry, two-bridge diagnosis and direct recovery. [Packaged checks](../../journal/2026-12-22.md#stage-07a--cli-and-linux-system-credentials) exercised grant changes and disabled startup. The next discovery revision adds receive-interface checks. Physical port migration remains open. |
| [API](../api.md) and [OpenAPI](../openapi/apparat-v1.yaml) | TestContractRoutes and TestWorkerSchemaFields checked worker operations and fields. TestDocumentedDiscovery, TestMeshDocumentedFrames and TestDocumentedRecovery checked synthetic SRV, mesh and recovery examples. Discovery, transport acknowledgement, admission, claim, provider start and final receipt remain distinct. |
| [Controls](../controller-map.md), local guides, installer and help | Matched discovery and network labels, confirmation and Back behavior to rendered narrow and wide views. Checked 18 packaged help commands and seven scripts. The installer and removal rehearsals used disposable roots. Native Windows, macOS and Steam Deck sessions remain unverified. |
| [Decision guide](../decision-generation.md) and [model management](../../README.md) | Checked typed examples, exact model identity, capacity, context, readiness and routed setup against the guide and embedded procedures. The [installed replay](../../journal/2026-12-22.md#stage-07d--installed-replay-on-0241) generated a valid typed request. It did not run the decision provider. The missing-route case failed its required article read. |

### Bounded route search and alternate announcements

On the 0.2.21 source, TestMeshSearchRecovery removes the warm path in an isolated client. Four unavailable candidates share the reachable relay’s display name. The original selector exhausted four attempts on every call. The corrected selector respects the same limit and authenticates to the worker through the fifth candidate on retry. TestRelayHintFreshness reopens SQLite before replaying older and equal-expiry hints. The newer entry and a separate target are preserved. TestMeshPoolBacklog switches paths mid-dispatch and again after ten results. All twenty eligible jobs finish in order. All seventeen incompatible jobs remain queued. This exercises the transport and dispatcher without relying on a second powered-on host.

### Project Pool recovery with one active bridge

On 0.2.19 a fresh trial chat completed one control turn on the original bridge. The second bridge had been switched off. During the next turn the owner reported dispatching before the active relay stopped. The owner finished about 3.5 seconds after the interruption. The service was restarted after 42 seconds. All three workers recorded the same job, packet digest, attempt and executor for that turn. Only the owner marked delivery. The Pixel reconnected and displayed the expected answer without another submission. There was one recorded attempt per turn. No provider invocation count was measured. The trial registration and checkout were removed. This case leaves live alternate-path result delivery open.

### Stage 0 service coverage on 0.2.17

The original 0.2.17 matrix below includes follow-up through 0.2.62. The [attached Linux check](../../journal/2026-12-24.md#mixed-linux-display-and-route-qualification) distinguished retained usage from current contact. The table separates isolated tests from physical observations. A relay accepting TCP connections cannot establish that a particular UI operation used that relay.

| Service | Demonstrated behavior | Remaining proof |
| --- | --- | --- |
| Directory, policy and inventory | [Route tests](../../internal/app/mesh_test.go) reject wrong pins, unsupported versions, loops and cross-cluster requests. [Policy recovery](../../internal/app/mesh_policy_test.go) clears a revoked admin projection during a stale login. Idle settings and inference watches close after withdrawal, pause or worker lock. The routed workspace and preview watches close on pause without reporting a membership denial. | Duplicate names with distinct pins passed in the route fixture. Two isolated consoles reconciled demotion, blocking and readmission. At 390 and 1280 pixels, simulated demotion closed policy and network settings and pending download confirmations. [Two isolated installations](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) verified signed recovery and revocation with disposable stores. Physical multi-device role changes remain untested. |
| Projects and workspaces | [Owner tests](../../internal/app/mesh_workspace_linux_test.go) cover edits, terminal control and watch recovery. The phone observed an owner marker. The new worker trial increased the registration count from one to two. Closing it restored one and removed the generated tree. | The Pixel saved and restored a synthetic marker with matching owner digests and resumed a shell with a single output. [Concurrent edits and withdrawal](../../journal/2026-12-24.md#physical-concurrent-edits-and-withdrawal) reached the live owner. Verify an active shell and pending approval survive route change. |
| Global and project chats | [Agreement](../../internal/app/inference_acceptance_test.go) verifies global transcript replication and one project turn after retry and route loss. A physical global reply was recovered on the desktop. | Pixel history reopened one completed Project Pool turn with the expected answer. Single-bridge interruption passed on 0.2.19. [Physical cancellation and live alternate delivery](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) passed for Global. Repeat for Project Pool with approvals in both scopes. |
| Authorized pools | Agreement submits eight synthetic jobs across the four default pools. [Enrollment](../../internal/app/pool_enrollment_test.go) distinguishes disabled admission from draining owned work. | The [backlog fixture](../../internal/app/global_pool_priority_test.go) drained 20 eligible jobs past 17 incompatible entries. Custom hash pools require enrollment. Inference accepts only default pools. Two routed users passed the four-pool grant, privacy and priority cases in [TestMeshPoolGrants](../../internal/app/pool_enrollment_test.go). Continuous high-priority demand may delay lower pools. Physical multi-console delivery remains open. |
| Inference ownership | Two fixture executors take turns. Concurrent dispatch yields one provider start and restart preserves completion. | [Three worker replicas](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) agreed on the executor and attempt after a live handoff. Verify provider count independently and compare a client-owned claim during failover. |
| Device, hash and project tasks | Routed hash recovery and project approval tests preserve owner results. | The [direct hash routes](../api.md#direct-device-jobs) passed [isolated relay checks](../../internal/app/mesh_device_jobs_test.go) and [restart tests](../../internal/adapters/persistence/device_leases_test.go). [Signed transition retention](../api.md#queue-history-retention) now covers the hash queues. Physical alternate delivery, broader workload support and retention of other record types remain open. |
| Models and administration | [Model retry](../../internal/app/model_transfer_test.go) fences late progress and cancellation after restart. Policy checks use disposable users. | Two isolated clients recovered through their own subscriptions. Both saw the interruption in about ten seconds and retained matching progress after retry and cancellation. The separately rendered 390 and 1500 pixel grids rejected stale selections. The unlocked Pixel and Linux GUI agreed on all twelve live decision cells on December 22. Observation during a physical transfer and restart remains open. Verify remaining admin operations only in disposable stores. |

**Physical prerequisites.** On separate Wi-Fi the Pixel reached both Linux bridge names. Direct TCP checks to all three active workers failed from the phone and succeeded from the second host. After Linux sign-in, the second host generated a system-protected device key and discovered the first host over LAN. On 0.2.18 the second bridge requested a relay grant over Tailscale. The first attempt ended when the personal display closed. Approval through the inline Cluster controls saved a dedicated grant covering the three active workers. The signed managed relay started with its own device key and no personal identity. The Pixel opened both transit ports. The [second bridge procedure](../cluster-overlay.md#adding-and-testing-a-second-linux-bridge) was exercised on 0.2.19.

### Two-bridge recovery on 0.2.19

On December 20 the authorized Pixel 4a ran build 201 from fa3c346. Both relays ran 0.2.19 with personal sessions locked. The phone could not connect directly to any of the three LAN workers. The second bridge reached all three. The checkout owner ran 0.2.19 and the other two workers ran 0.2.7.

With Files open on a disposable worker project, stop the active relay, then create a uniquely named file at the owner. Keep the phone untouched. Restore that relay before interrupting the other. Sample only Apparat connection metadata and compare the new file listing with the owner. Times below measure the first observed phone and owner socket pair on the surviving bridge relative to the stop command, rounded to a tenth of a second. They include sampling and inter-host clock uncertainty.

| Interrupted path | Surviving path | First observed socket pair | Pixel result |
| --- | --- | --- | --- |
| Original | Second | ~2.8 s | First new file appeared automatically |
| Second | Original | ~2.4 s | Both files visible within eight seconds |

All three workers showed the surviving bridge as the source in each direction. No route selection, manual refresh or app restart was needed for either recovery. Both services returned to their original listeners. The worker removed the trial registration and checkout. Files immediately cleared and showed withdrawal. The Projects list retained its cached row until Refresh. This test covered live reads. It did not exercise an in-flight queue mutation.

## Original review and recommended sequence

**First prove that the Pixel can complete a real request through Steam Machine with its GUI closed.** This is the missing link between the daemon migration and the cluster mesh. The December 17 evidence covers a routed phone request. The [December 18 pilot](migration-baseline.md#private-rollout-on-2026-12-18) covers a listening relay with the GUI closed. The [subsequent model transfer](../../plans/current/2026-12-18-10-41-36_cluster-model-distribution.md) used two desktop clients sharing a daemon. Combining those results on paper would overstate what has been tested.

1. **Before the exercise**, record running versions, grants, identity lock state and routes. Compare them with the signed release. Check the intended clients of the previously observed wildcard provider listener on trashcan0 and LAN listener on the V100. The [baseline](migration-baseline.md) records binds, without establishing Internet exposure. Resolve unexpected exposure before expanding deployment. Preserve grants and a recovery path.
2. **Use the existing authorized pilot.** Keep the relay service running and close its GUI. On separate Wi-Fi, establish that the authorized Pixel 4a has no direct path to each worker. With the phone user signed in, fetch a newly changed project marker from its owner. Submit one harmless pooled request for an eligible model. Compare the job ID, executing worker, completion and result digest on a second authorized client. Record route and elapsed times without message contents.
3. **If the read fails**, isolate service lifetime, route discovery and authorization in that order. **If the job stalls**, compare the owner receipt, pool eligibility, executor and replication cursors before retrying. Reuse the request ID. An old screen or a successful port connection cannot establish freshness.
4. **Then test recovery.** In isolation, remove the route during a request, test an alternate bridge and no bridge, change a worker endpoint and restore connectivity. Require one execution, visible pending state where appropriate and eventual agreement. Repeat approved physical cases with a second bridge and return to direct LAN. Reserve logout and reboot for a maintenance window. Keep live retirement and unrelated cluster changes behind Stage 0.8.

One evidence record should serve plans 1–4. Keep separate results for GUI close, user lock, logout, reboot and interrupted upgrade. Each exercises a different failure.

## Highest priority · ownership, access and recovery

### 1. [Universal daemon and lifecycle](../../plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md) · Keep as the migration owner

[Roadmap M0–M11](../../ROADMAP.md#apparat-021), particularly M0–M5 and M10–M11. The opening roadmap still lists every milestone open. The plan has substantial isolated evidence and an authorized rollout exception at M11. Its earlier publication hold and “confirm 0.2.1” instruction are historical. The README describes both a private client and a retained legacy path. Release 0.2.9 proves delivery of the binaries. The [pilot](migration-baseline.md) recorded user lingering off, and the [rehearsal](desktop-rehearsal.md) covers a subset of operations.

**Next step** — Reconcile M0 by mapping each unmeasured operation and surface to its owner, budget, failure case and [verification row](daemon-migration.md). Resolve the remaining M1 custody, compatibility and recovery decisions. Use the exercise above to identify missing M2–M5 behavior. Record signed delivery separately from conversion in both the plan and roadmap. Retire the legacy launch path only after a single writer survives client loss, old-client upgrades preserve state, and a stopped-node restore and mixed-version rehearsal pass.

### 2. [Cluster retirement, connectivity and inference](../../plans/current/2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md) · Keep Stage 0 active

Roadmap Phase 10 lines 1788–1802, Phases 11–14 and M5. The plan still names reproducing stale ports as its next step. Later checkpoints and [regression evidence](../cluster-regression-review.md) already show routed inference and cancellation. The daemon handoff explicitly requires renewed proof. Later model releases also overtook the original pause on stages 3–4.

**Next step** — Replace that stale starting point with a row-by-row comparison of Stage 0’s service, queue, handbook and physical requirements against the tests above. Credit the later releases only for the operations demonstrated. Close 0.8 after both chat scopes, owner operations, fresh reads, recovery and documentation checks pass. Then reconcile the saved retired worker’s exact identity, authority, outstanding claims and any prior receipt before proposing a live removal. No model maintenance on the absent host. Keep retirement, alternate paths, decision execution, installation and refresh as distinct later acceptance rows.

### 3. [Node identity and REST](../../plans/current/2026-11-22-12-00-00_node-identity-and-rest.md) · Narrow to remaining identity and listener checks

Phase 10 lines 1772–1786 still makes this a prerequisite to enrollment, yet installer reservation, claim withdrawal and paired clients already exist. Discovery placement and all five selector routes passed at both widths in [rendered tests](../../journal/2026-12-22.md#phase-10--discovery-selector). Its original local API language also predates the [private daemon API](../api.md) and managed listener lifetime.

**Next step** — Separate anonymous discovery, authenticated network access and private local client access in the checklist. For fresh, locked, restored and damaged identities, verify stable fingerprints, denied reads, opt-in binds, credential expiry and active-stream withdrawal after a grant change. Exercise Linux and Pixel cancellation and recovery, and list other OS unlock options by actual support. Close the original discovery and startup work against that matrix. Assign listener lifetime to M3/M5 and user policy to plan 4.

### 4. [Personal identities, policy and first pool queue](../../plans/current/2026-11-22-15-00-00_personal-cluster.md) · Reconcile the first slice

Phase 10 lines 1840–1851 and Phase 13. Seven numbered outcomes are unchecked, despite the primary Pixel pairing, distinct device bindings, signed authority handoff, hash result and desktop catch-up to revision 3 recorded in both documents. That proof covers one owner. The wider replicated inference queue has different acceptance criteria.

TestMeshPolicyRecovery reproduced receipt starvation and stale administrative data. The fixed relay fixture advanced both pages to 64, resumed after reader restart, rejected a stale edit and delayed receipts after demotion, and rebuilt the chain after fresh login. Independent administrators used isolated stores. Production history was unchanged.

[December 22 verification](../../journal/2026-12-22.md#policy-and-attached-recovery-after-0236) completed the first hash-queue recovery exercise, including restart, conflicting completion, an unavailable event table, a stale policy snapshot after membership changes and convergence on all 64 final observations. Separate wider Phase 13 queue retention and Phase 12 model defaults from the Phase 10 outcome.

### 5. [Owner-hosted workspaces](../../plans/current/2026-11-23-14-00-00_owner-workspaces.md) · Verify revocation first

Phase 11C lines 1973–1999 and M4/M9. The 0.1.75 phone test saved and read back a marker but reported stale visible rows after revocation. The newer [role rules](../../README.md#using-the-local-project-workspace) allow approved members to read and reserve remote saves for administrators. The two-owner API tests passed. Snapshot refresh is checked in the roadmap while the plan also asks for replay across connections.

[Signed demotion during review](../../journal/2026-12-24.md#permission-changes-during-draft-review) denied Save while preserving reads and the draft in isolated direct and routed checks. Repeat under an approved hardware role change. Then block access during a live watch and terminal session. Check immediate clearing of protected rows, stopped streams and no stale replay after reconnect. Preserve private drafts. Record narrow-screen evidence and measure large catalog, Git status and terminal fan-out. Clarify which streams require cursor replay and which accept a fresh snapshot. Track resumable artifact transfer and its conflict/retry checks separately.

## Targeted validation · avoid repeating successful rollouts

### 6. [Cluster model distribution](../../plans/current/2026-12-18-10-41-36_cluster-model-distribution.md) · Finish item D

Phase 12 lines 2031–2036 checks desktop peer distribution and installed packages. Laya resumed at 22% and converged on four stores. Qwen on the P40 recovered through a verified import and ran on CPU. [Clef import and inference](../model-distribution.md) have different outcomes. The remaining question is recovery across independent devices.

**Next step** — In an isolated transfer, restart the destination mid-copy, cancel a retry and deliver an older progress event. Require monotonic revisions, verified resumed bytes, no revived cancellation and type-specific readiness. After Stage 0 clearance, observe the same operation on an independently authenticated Pixel grid. Preserve the designated missing-model comparison. Close D with those records and keep GPU placement and Clef runner compatibility separate.

### 7. [Serial Ollama GPU hosts](../../plans/future/2026-11-30-10-10-00_serial-ollama-hosts.md) · Wait for host authorization

Phases 12 and 14, M6/V12. The roadmap distinguishes metadata discovery from driver qualification but lacks an explicit two-host serial GPU acceptance row. Ten mocked setup tests passed. A successful CPU response cannot demonstrate either R720’s GPU deployment.

**Next step** — Add that qualification row. With Docker administration authorized and listener scope resolved, inventory both hosts, then qualify one at a time. Preserve image, models, ports and rollback container. Check CDI access, one loaded model, one active slot under concurrent requests, Q8 target and draft settings, and full GPU placement through the published API. Require a no-op rerun and rollback on failure before proceeding to host two.

### 8. [Chat terminals](../../plans/current/2026-11-25-13-35-07_chat-terminals.md) · Close the physical and restart gaps

Phase 11C line 1989 checks terminal binding, permissions and command waits. The plan still has open layout, wait, execution and clipboard rows. Its later shell test supersedes the earlier isolated-process description. Pixel clipboard proof used an ended screen.

**Next step** — Use a disposable live shell from the Pixel in project and global chat. Paste, explicitly send, select, copy and interrupt. Leave an approval pending, dispatch once, disconnect and reconnect. Verify a free inference slot during the wait, a bounded execution deadline starting at dispatch, one receipt, and rejection of changed arguments or stale grants. Distinguish permission to remember exact commands from one-time approval. Link the results to the checked roadmap row.

### 9. [Owner agent harness](../../plans/future/2026-11-23-21-00-00_owner-agent-harness.md) · Separate durable history from prompt research

Phases 9A, 11C lines 1991–2016 and 13–16. The six numbered delivery gates mix transcript ownership, deterministic commands, providers, automation and performance. Later UI checkpoints cover only parts. The [prompt review](../global-chat-prompt/README.md) records a 254,589-token candidate against a 130,000-token configuration. Context display and compression studies do not establish restored cache behavior.

**Next step** — First migrate one legacy conversation in a disposable fixture, rebuild the tracked index, find an earlier decision from a fresh clone and demonstrate a lost acknowledgement without duplicating the turn. Confirm the deterministic lookup makes zero model calls. Then score the other five gates independently, including provider-specific fixtures and restart after approval. Keep disk prefill experimental until a fitting candidate passes behavioral comparisons, cold/warm measurements and process-restart reuse.

### 10. [Local project repositories](../../plans/future/2026-11-17-20-34-03_local-project-repos.md) · Schedule two credential tests

Phase 9 lines 1630–1643 explicitly leaves two checks open despite the account feature being checked. A saved-account worker clone and simulated disjoint users do not cover first-time enrollment.

**Next step** — On an eligible worker with an unlocked Secret Service, complete device-code approval, verify the chooser and clone privately. Separately exercise two real Linux accounts with disjoint access in parallel, wrong-account denial and unchanged terminal account. Verify cancellation and reopening. Record the initiating device. Leave Android-local private credentials and renewal under Phase 11B.

### 11. [Offline local workspaces](../../plans/future/2026-11-18-10-27-42_local-project-workspaces.md) · Keep two human checks

Phase 9A lines 1713–1728 agrees with the plan. The [platform matrix](../platform-matrix.md) establishes offline Linux and Pixel work and separate Deck installation evidence. A Deck launch cannot establish controller-only editing.

**Next step** — On the Deck, navigate offline, edit, review a diff, commit only the selected file and find it after restart. Separately observe a first-time Pixel user doing the typo correction without coaching. Record missteps and recovery. Close after both observations. Keep the identical local/remote checkout test in Phase 11A.

### 12. [Android chat speech](../../plans/future/2026-12-19-20-13-25_chat-speech.md) · One listening check

Phase 16 lines 2395–2400. The 0.2.9 player finished the multi-line test. Its underrun appeared at the final sample. The original garbling was reported in a real chat and did not reproduce reliably in synthetic text.

**Next step** — With the owner present, use a non-sensitive equivalent of the problematic message in an unlocked chat. Listen through the second sentence, a list and the final line. Stop midway, switch bubbles, replay and interrupt with PTT. Verify the visible toggle returns to Play in both chat scopes. Close the Android playback row on that evidence, leaving other Phase 16 routes and lifecycle work open.

## Reduce the backlog · reconcile old plans before further implementation

### 13. [Canonical build recovery](../../plans/past/2026-11-17-12-43-19_recover-canonical-builds.md) · Finish the recovery audit

Phases 0, 4, 5 and 17. The local inventory and two quarantined directories exist. The old sibling dependency has been replaced by the tracked STMPCK pin. The plan’s three-target example predates the current five eligible binaries and signed Linux catalog.

**Next step** — Reconcile all 30 recorded path dispositions against the canonical owners. Map remaining wrong-checkout, stale-output, partial-failure and retry cases to [build tests](../../tests/build_delivery_test.py). Preserve the single build entry point. Close when each delta has a disposition and missing safeguards have tests. Keep quarantined data intact unless deletion is separately authorized.

### 14. [STMPCK embedding](../../plans/future/2026-11-17-11-08-46_embed-stmpck.md) · Replace the prototype checklist with a parity check

The [gallery section](../../ROADMAP.md#stmpck-gallery) and plan still describe a proposed private sixth tab. The [current HUD](../../README.md#hud) ships seven tabs. STMPCK is fifth. The pinned submodule is `22a67db4`. All 18 setup/resume subtests passed. Canonical Linux evidence includes gallery and Merge.

**Next step** — Credit the integrated surface and correct the historical ordering in both documents. Compare gallery and voice entry across all 18 titles, stable saves, explicit start/resume, controller ownership, interruption and return. Check standalone save isolation and updater independence against the pin. Explicitly record unsupported platform or distribution cases before retiring the prototype plan.

### 15. [Settings last](../../plans/past/2026-11-17-14-00-00_settings-last.md) · Archive candidate

All three checks are complete. Phase 4 line 987 and the canonical seven-tab tests agree. The plan’s immediate predecessor is obsolete. Record **STMPCK → Apparat Global Planning Agent → Settings** and supersede the quarantined-edition caveat. Keep both tab-order tests and archive the plan.

### 16. [Desktop divider drag](../../plans/past/2026-11-17-15-00-00_desktop-divider-drag.md) · Archive candidate

Phase 4’s broad layout coverage has no separate drag exit row. The plan has only a prose objective. The [canonical acceptance procedure](../../scripts/artifact_acceptance.py) checks a real held drag and release, and both Linux architectures passed. The directional divider test passed independently. Link the before/held/released captures from run `tmpbv0dqsqn`, record the width-bound result and archive. Keep this separate from the later three-column chat layout.

### 17. [Selector label wrapping](../../plans/past/2026-11-17-15-20-00_wrap-selector-labels.md) · Archive after a rendered check

Phase 4 line 1032 covers wrapping preferences broadly. The plan specifically requires narrow Cluster geometry and reserved Projects icon space. The width and heading tests passed. Attach a current narrow Cluster and Projects render showing long labels, no clipping or overlap, and a reachable icon. Record the result and archive if it passes. Treat broader typography as separate work.

## Evidence and limits

- Compared the current plan inventory, later narrative checkpoints, [release report](../../releases/verified.json), [December 18 journal](../../journal/2026-12-18.md), [December 19 journal](../../journal/2026-12-19.md), roadmap and README. All five local 0.2.9 binary hashes matched the release report. The Android headless target is outside the supported matrix.
- Re-ran eight top-level HUD/GUI tests through the build gate with Xvfb and an uncached run, including all 18 game subtests. Re-ran 16 isolated app tests covering mesh, relay, grants, workspace roles, terminal waits, model endpoints, decision dispatch, retirement and knowledge. All passed. Ten mocked Ollama setup tests passed.
- No new device, provider, live network topology, migration or destructive tests were run for this review. Historical results are scoped to the versions and surfaces cited. The original review made no lifecycle changes. The December 20 checklist records subsequent moves.
