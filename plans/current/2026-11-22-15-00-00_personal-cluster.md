---
plan_id: 2026-11-22-15-00-00_personal-cluster
title: Personal identities, replicated policy and first pool queue
summary: Administer the installed worker from either personal device and recover missing policy and job revisions.
status: current
created_at: 2026-11-22-15-00-00
---

# Personal cluster implementation

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Bound to the [Phase 10 cluster milestone](../../ROADMAP.md#personal-cluster-governance-and-queue-sync) and the Phase 13 queue protocol. Existing device identities, SQLite roots, grants and APK signer survive upgrade. Route compilation, qualification and delivery through the normal host pipeline. Use the real personal identity, primary Pixel profile, and installed trashcan0 for hardware acceptance. Preserve their credentials and ownership. Destructive cases belong in automated tests. The owner authorized a subsequent real claim of the installed trashcan0 service. Credentials and recovery files belong in local protected input only.

1. [ ] **Personal identity.** Create or restore a password-encrypted portable user identity distinct from the installation key. An OS credential may unlock a local copy. Bind an editable screen name and authorized device public key with user signatures. Prompt only for missing state; provide explicit cancellation and recovery. Never create a user on a headless service. Test legacy roots, duplicate names, wrong passwords, lost-device removal and owner-key compromise/rotation.
2. [ ] **Personal pairing.** Discover an explicitly opened session on an allowed interface. Show the requesting device and requested action in the approving owner’s Cluster tab. Allow Approve, Deny or Block for five minutes. Bind the decision to that request and both installations. Do not require code exchange. Transfer only the password-encrypted user bundle, signed profile, device authorization and verified initial cluster snapshot. Preserve independent device keys. Verify expiry, denial, blocking, replay, cancellation, no plaintext secret in storage or logs and remote-host substitution.
3. [ ] **Claim and authentication.** Learn the selected worker fingerprint on first contact and retain it for reconnections. Authenticate the saved personal and device keys through the worker challenge. Use scoped HTTPS and signed proof binding the claimant user, device, target, cluster, operation and challenge. Atomically admit the owner confirmed on the worker console as the first approved admin. Compare the worker fingerprint at first contact and require manual review on signing-key change. Subsequent verified users start pending. Implement short-lived credentials, public key lookup, protected JSON handlers and current authorization on every call. Retain the owner-only administration route and scoped hosting guarantees.
4. [ ] **Policy.** Store cluster owners, policy authority, users, device authorizations, node-local and cluster-wide roles, admission state, groups, pool grants, and pool/service membership in SQLite. Keep private keys outside SQLite. Any current cluster admin may sign commands; one designated device orders them. Validate scope at commit, reject stale/conflicting edits and duplicate commands with changed contents, protect the last admin, and record immutable receipts. Define owner-authorized handoff with a monotonic authority epoch, a single successor and an explicit lost-authority recovery procedure. No writable key-directory authorization path.
5. [ ] **Replication.** Commit mutation, event and stream head atomically. Hydrate heads at startup. Authorize each requested stream and view before comparing in-memory heads. Return bounded pages or a verified snapshot when the cursor predates retention. Verify chain continuity, cluster/epoch and signer; persist changes and cursor together. Expanding privileges requires a fresh authorized snapshot; narrowing privileges invalidates cached views. Notify peers after commits. Batch by peer, coalesce duplicate triggers, jitter and back off. Default reconciliation to 300 seconds in editable policy. Trigger initial sync on pairing, reconnect, foreground and Cluster entry. Track committed, applied and enforced revisions separately.
6. [x] **Queue slice.** Implement one harmless capability. Use one pool_tasks table, attempts and per-slot artifact references. Commands carry stable IDs; owner timestamps admission and assigns ordered queue revisions. Keep prompt/inputs immutable. Check permission, limits and service eligibility at admission and dispatch. Atomically claim work with a fenced lease. Retry after expiry; validate the active lease, signed result and artifact bytes before publishing success. Support cancellation, bounded worker wait, late/duplicate completion, restart, per-user result reads and privacy-filtered cursors. Protect artifact reads independently of hashes. Test automatic updater admission and drain across all of a worker's pools.
7. [ ] **GUI and hardware.** Populate Cluster Devices from persistent authenticated worker records, with discovery first and stable device identifiers. Retain the Routing, Tasks and Inference Types mock sections. Expose signed profile editing, personal pairing, host claim, user approval/block/admin, registration switch, pool membership/grants, polling interval, queue and enforcement status with the same keyboard, touch, controller and action-catalog routes. Verify on wide Linux and narrow Pixel. Claim installed trashcan0 using the owner's locally entered credentials. Pair Pixel, disconnect Steam Machine from the test path, perform a protected operation and admin edit, then verify incremental catch-up. Repeat with a separately authorized second admin, expired claim, revoked permission, duplicated event, offline completion and inaccessible artifacts. Measure unchanged response bytes, latency and zero event-table reads concurrently with backlog sync.

Later phases add inference, routing optimization, remote project browsing, leaderboard/chat publication, additional setup interfaces for host-local owner confirmation and optional messaging gateways. These do not gate the harmless job.

## Implementation evidence at 0.1.48

- **Verified on installed hardware.** On Steam Machine the user completed personal identity setup. The Cluster claim control authenticated with the saved personal and device keys. Read-back from both SQLite databases confirmed the same user as the approved owner of trashcan0. Linux GUI, Linux worker and Android artifacts passed the canonical delivery pipeline.
- **Verified by automated tests.** Password restore and signed profiles, concurrent first logins admitting exactly one admin, a second device acting for the same user, a separate user starting pending, promotion, second-admin policy edits and cross-device bearer-token rejection. The second-device test gives the fixture access to the user key directly. It does not exercise OTP pairing.
- **Implemented in the backend.** The worker stores signed policy receipts, serves bounded admin policy pages and can apply verified edits. The hash-text service has task submission, fenced leases, cancellation, per-user queue history and content-addressed result retrieval. A stored polling interval and page endpoints alone do not synchronize peers.
- **Next end-to-end milestone.** Pair the Pixel 4a with the Steam Machine through the two-way local OTP flow, retain the Pixel's own device key, deliver its encrypted personal identity and verified cluster state, and perform a protected request against the already claimed trashcan0 with the desktop offline.
- **Remaining acceptance.** Automatic policy and queue reconciliation, snapshots and permission changes, admin and pool controls, full queue lifecycle on hardware, authority recovery, and the overhead measurement remain open. Preserve the real worker ownership through each validation.

The Linux-to-personal-app path now exchanges both codes over TLS-bound OPAQUE, verifies the intended receiving device and copies the password-encrypted identity plus the signed worker directory. A saved worker offers a protected access check. Physical pairing and automatic policy and queue replication remain separate acceptance checks.

Queue heads now hydrate at startup and update under the writer lock after commit. Checking an unchanged authorized reader cursor skips the event table. The physical pairing test reached the Pixel’s missing device-key prerequisite. The pairing action now invokes normal key setup there and resumes on success.

Physical pairing verified on the Pixel 4a using a separate Android user. The same portable user and distinct device authorizations were verified in SQLite. With the desktop sender closed, the phone claimed a disposable worker, opened its saved row, and passed a protected admin check. The installed trashcan0 retained its real owner throughout this fixture test.

The primary Pixel enrolled its permanent Android-protected device key. The real one-time-code exchange with the Steam Machine reached the local personal recovery unlock prompt. App-side reconciliation now installs worker-signed governance views and incremental task history. Administration and pool task controls use pinned worker sessions. Hardware deployment and validation of these changes are pending the real receiver finishing its open pairing dialog.

## Installed worker handoff

The primary Pixel 4a completed pairing with the real Steam Machine identity and received an administrator response from the installed trashcan0. The worker recorded one administrator and two distinct device bindings. The owner then signed the policy-ordering handoff on the Steam Machine. The worker applied it and the desktop verified the receipt before going offline. A second real administrator was explicitly declined. The independent-admin regression covers that case. With the Steam Machine app closed, the primary Pixel created the Personal pool on trashcan0, enabled hash-text and submitted a task. The Pixel retrieved the signed result and its digest matched an independent calculation. After reopening the Steam Machine, its SQLite replica held all three worker policy receipts and three queue transitions. The installed worker retained exactly one administrator and two authorized device bindings.

## Cluster settings and initial pools

Extend item 7 with a heading gear and right-pane child pages for people, groups, pools and synchronization. Keep registration and update actions with the worker, and provide a direct pool task path. Verify Back, catalog, permissions and narrow/wide layouts. Seed Chat, Project, Comrade and Research pools on first claim in mock priority order. Apply missing defaults to the installed cluster through signed admin operations and preserve Personal, its grants and history.

Release 0.1.55 (2c13049) passed canonical Linux GUI, Linux worker and Android delivery with GitHub artifact read-back. On both the primary Pixel 4a and the wide Linux GUI, the heading gear opened the real settings, Pools showed the four defaults plus Personal, and Personal → My tasks opened the existing verified result. Back returned to the task list. Worker read-back confirmed the four default pools have no services, and Personal retained its hash-text service and successful task. Physical controller testing was not performed.

Items 1 and 2 use the first-device/join setup choice, explicit system unlock consent and a four-digit code from each device for a single, time-limited pairing attempt.

Android launch sessions retain unlocked identities across background/resume. Share the device’s Keystore-gated unlock with an opted-in local personal identity, migrate independent references, and verify a cold restart and warm return. Show the active signed screen name with an adjacent pencil in Settings.

### Device directory and pool selection
Extend Phase 10 personal cluster governance with a signed, cached directory of approved GUI devices, platform badges, pool member lists and administrator-only pool checkboxes. Preserve legacy logins and replica signatures during rolling updates. Show configured membership independently of future GUI execution and remote project access. Verify worker policy, responsive HUD controls, updater label sizing and canonical target delivery.

### Meaningful device names
Extend the Phase 10 cluster directory. Prompt for a missing or generic local hostname during setup, reuse it for login, pairing and announcements, and keep network lookup independent of the display name. Allow administrators on paired apps to rename a known device by fingerprint through signed policy. Verify legacy records, persistence across login, synchronization, and delivery.
Mark the local fingerprint with a leading bullseye while retaining its trailing platform badge.

### Stage and publish pool assignments
Keep per-device checkbox edits in a right-column draft. Save all selected memberships as one revision-checked policy transaction on the ordering worker and verify them in another client's SQLite replica. Cancel and Back discard the draft. Exercise empty selections, failures and visible checkbox indicators.

### Correct device targeting and Android update feedback
Phase 10 directory follow-up. Resolve the selected fingerprint for renames, permit naming this installation after cancelling setup, and restrict new pool assignments to workers. Preserve historical policy receipts. Verify generic names, GUI and worker controls, and Android update phases including known and unknown download lengths before canonical delivery.

### Pool browsing and discovery
Phase 10 pool details open on completed tasks, newest first. Provide status and sort controls, worker drill-down and Back, and an effective access list with explicit signed administrator grants. Use authenticated local replicas and preserve queue visibility. Remove known hosts from discovery and clear persistent pressed styling on Cluster selectors. Verify navigation, filtering and grants before canonical delivery.

### Worker trust and host account selection (Phases 9 and 10)
Probe the worker without identifying the client, compare its identity fingerprint during setup, and pin it before login. Require explicit local review for a changed key. Keep replica history scoped to its signing identity. Limit host GitHub account discovery to authenticated administrators over pinned TLS and list only validated usernames. Verify first contact, changed pins, and the authorization boundary using isolated identities.

### Inference-pool handoff

The hash queue remains a worker-local proof. Inference proposals require independent authenticated validators, a roster revision shared across the cluster, and an explicit recovery barrier. The owner-agent-harness plan tracks the implementation and live qualification. Device inventory freshness and availability must never implicitly remove a validator.

Cluster Status now replaces Local Services on the cluster selector. The local device retains its service card. An administrator pins the full set of validator identities before first use. All votes are served from the recovered in-memory table, and a second all-member durable ownership acknowledgement gates the sole provider start.

- [x] Phase 10 Chat Pool Devices shows measured prefill/eval throughput for the effective global chat default. Preserve device navigation, order numerically and exercise narrow and wide layouts and historical metrics.

- [x] Phase 10 Cluster Status recomputes installed hardware from member identities and their last reported capacity. Publish inventory changes independently of inference status, include reporting GUI members and verify join, withdrawal, stale reports and host deduplication.

- [x] Phase 10 worker presence: retain authenticated service listings during transport loss, show elapsed contact time and retry failed detail reads while open. Verify reconnection, catalog stability and distinct access failures.

- [x] Phase 10 cluster overview and chat history. List submitted conversations, compare the global and unconfigured-project model rates, retain known hardware offline, present one user-visible task overview, synchronize executor odometers and expose cloud settings placeholders. Verify replica replay and responsive HUD paths before the canonical build.

Phase 12 cluster reporting and navigation: implement the nine November 29 inbox changes across Cluster Status, text-generation benchmarks and chat presentation. Measure each worker’s last five successful completions for this user, retain live-view scroll positions, and verify table rendering, tool call formatting, divider spacing and publication.

### Cluster presence and inference defaults, December 17

- [x] Phase 10 trusted membership and Phase 12 health. Show contact and inference availability in Cluster Status from existing authenticated observations, preserving cached totals, membership and pause policy. Presence state tests and narrow and wide rendering passed. Use the canonical delivery report for publication status.
- [x] Document decision contracts and remote list refresh acceptance. Verify embedded knowledge traversal and docs. Leave decision routing, model installation controls and overlay failover for design discussion.
- [x] Verify native model defaults and remove confirmed context aliases on saved inference workers. Preserve base weights and other parameters. Record inaccessible hosts and distinguish configuration from loaded capacity.

All twelve base tags on three reachable workers reported native windows after configuration. Fifteen context aliases removed on trashcan0. Inventory reads numeric serving_context_length for scientific-notation parameters, with loaded windows taking precedence. The owner confirmed that big-ai no longer exists. Do not retry model maintenance on it. The [cluster retirement plan](../current/2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md) tracks its permanent removal and full-window qualification on surviving hosts.

### December 20 · Phase 10 replication and Phase 13 queue slice

TestSignedCompletionAfterRestart committed a worker-signed hash result, closed SQLite, migrated the reopened database and retried completion after the lease expired. The exact retry preserved the receipt and three events. A different digest failed. Device revocation denied both an unchanged cursor and a history read and denied result lookup. TestHashTaskFencing separately covers expired leases, quota and the unchanged-cursor fast path. TestMeshHashRecovery verifies routed owner operations. These checks cover one authoritative queue. The current policy and pool readers page retained events. A recovery path for a client behind a compacted stream still needs implementation evidence and retention policy before any history is removed.

### December 20 · Phase 10 replication, outcomes 5–6 and mesh Stage 0.6

An outstanding permission snapshot can race the first queue page for a pool absent from the original cursor. TestQueueSnapshotWithdrawalDuringCatchup reproduced the retained rows. Prune the committed cache by signed visibility in the same transaction as the policy view. Verify retained pools, delayed responses and subsequent expansion.

Use existing reader-specific pages and worker signing for compatible peers. Bind the page to the worker, authenticated identities, policy revision, requested pools and starting cursors. Test recovery over a relay and from a fixture with superseded events compacted while preserving each task’s latest revision. Keep the transition endpoint and all production history unchanged. Do not infer compaction from gaps between one user’s revisions.

- [x] TestQueueSnapshotWithdrawalDuringCatchup failed before the correction and passed three times afterward. The new snapshot removes rows written after the original request cursor. A delayed page cannot restore them. Re-grant starts with no cached rows for that pool.
- [x] TestPinnedWorkerClaim recovered 66 latest task states in two signed pages from an offline cursor of 1 after a temporary owner dropped 67 superseded events. The reader closed and reopened SQLite at revision 129 and caught up to 133. Invalid signatures, a different reader and a different cursor failed. A legacy request returned its existing format. TestMeshHashRecovery also synchronized two tasks through the relay. Five targeted tests passed twice under race detection.
- [x] Verify policy receipt recovery separately, including changes by independent administrators. General retention remains open.

### December 20 · Phase 10 policy receipt recovery

Verify bounded receipt progress alongside a full queue page, restart the reader between receipt pages and reconcile competing edits by independent administrators. Require an authenticated downgrade to remove the admin projection and received policy pages even when the login predates demotion. Reject a delayed page and require fresh authorization for a subsequent promotion. Use only disposable identities and databases.

TestMeshPolicyRecovery reproduced receipt starvation and stale administrative data. The fixed relay fixture advanced both pages to 64, resumed after reader restart, rejected a stale edit and delayed receipts after demotion, and rebuilt the chain after fresh login. Independent administrators used isolated stores. Production history was unchanged.

### December 21 · Phase 10 and 13 queue retention

TestPinnedWorkerClaim now drives compaction through the signed administrator policy against an isolated owner. TestQueueHistoryWindow verifies quiet reader state, rollback of invalid settings, periodic compaction, restart and continued monotonic revisions. TestDeviceJobContention covers overlapping submissions, competing claims, separate user permissions and one terminal outcome. This narrows the remaining retention work to other stores and record classes. The owner retains the complete transition history unless explicitly configured.

### December 21 · Phase 10 device approval lifetime

The current Cluster inbox supersedes the historical code exchange at 0.1.48. Preserve the explicit Approve, Deny and Block actions. Enforce the displayed five-minute wall deadline as well as elapsed time during suspend and clock changes. A disconnected or expired request must release capacity before a new request from the same key is considered, even if its old transport has not exited yet. Verify both request kinds, restart-safe blocking and the review-only action provider.

TestDeviceRequestInbox failed when the old connection retained an expired slot. Three race runs of the inbox and TLS exchange now pass. The owner checks the displayed expiry and elapsed time before releasing either response. A withdrawn discovery result also cancels its pending fingerprint question. These tests used disposable identities.

### December 22 · Phase 10 and Stage 0.6 · Delayed initial policy view

Exercise a signed response requested before the first replica exists but received after membership withdrawal and local cleanup. An empty cursor must not suffice to restore the withdrawn reader's view. Verify a fresh sync still installs after reapproval, including when the worker's revision is unchanged. Keep local invalidation state out of the wire protocol.

TestQueueSnapshotWithdrawalDuringCatchup reproduced a delayed initial response restoring the removed reader. A reset marker now changes inside the same SQLite transaction as removal. Local reads include it even when no replica exists. Two shuffled race runs rejected the original empty cursor and the old full cursor, installed a fresh response at the same revision and retained independent readers. Pinned worker and two-console policy tests passed in both runs. No protocol or schema change was required.

### December 22 · Phase 10 and 13 · Divergent queue views

Use the routed policy fixture with two disposable administrators' consoles and a separate owner. Compare a disconnected replica with a caught-up one after signed history compaction. Demote and block the reader, check local removal and reject delayed snapshots before and after a new grant. Reconcile the same set of final task revisions. Retain the independent restart, unchanged cursor and duplicate completion checks.

- [x] Verify the [first hash-queue recovery exercise](../../journal/2026-12-22.md#policy-and-attached-recovery-after-0236). Both disposable readers converged after signed compaction and readmission. Old authority, revoked cursors and duplicate completions could not change the outcome. The broader seven outcomes above include other identity, lifecycle and hardware requirements.

### December 22 · Phase 10 · Unchanged policy and missing receipts

Verify a reloaded admin head with the event table unavailable in a disposable owner database. Require current authorization before returning a quiet response. An older cursor must fail explicitly if a receipt is missing. Keep the audit history intact in production and check normal catch-up after restoring the test table.

- [x] Verify [policy receipt continuity](../../journal/2026-12-22.md#policy-receipt-continuity) after reloading committed heads. The missing revision failed explicitly and the restored chain resumed. Broader retention and physical administration remain open.

### Phase 10 and 13 · Queue retention across live leases

Apply a one-transition history window in a temporary worker database with a signed completion and an active lease. Restart, verify stable artifact and signature, prevent early replacement, expire the lease and require a new fence. Check that cancellation retains all attempt outcomes and that revoked users lose access independently of record retention.

- [x] Verify [active lease and signed result retention](../../journal/2026-12-22.md#stage-06--retention-with-an-active-lease) through compaction and restart. The owner keeps attempt history, referenced digests and signed receipts. This does not implement an expiry policy for unrelated record families.

### Phase 10 · Interrupted approved responses

Exercise both request kinds after owner approval over loopback. Interrupt the receiver during the response, reject incomplete results and reuse of the old approval, then require a fresh inbox decision for successful retry. Use only generated test identities and retain the separate physical transfer gate.

- [x] Verify [interrupted replies after approval](../../journal/2026-12-22.md#phase-10--interrupted-enrollment-replies-after-0242) for both request types on isolated connections. Retain the hardware and local persistence gates.

### Phase 10 · Recovery after a local identity transfer interruption

Reproduce a directory conflict after a receiver has stored a new encrypted identity. Preserve the original encrypted file and all existing worker pins. For a stopped installation record a pending receipt using public sender, user and device identifiers only. Require the same identities, another explicit owner approval and local password verification before retry. Clear the pending state in the same transaction as the completed binding and worker list. Reject unrelated identities, wrong passwords, changed pins and retries after completion. Never treat a pending entry as authorization. Exercise only temporary roots and synthetic users.

The [0.2.42 interruption and receiver tests](../../journal/2026-12-22.md#phase-10--local-enrollment-save-interruption) verified the prior failure, scoped retry and rollback. Keep the packaged retry, physical enrollment and wider identity outcomes separate.

The [timed packaged check](../../journal/2026-12-22.md#timed-cluster-alert-and-device-block) verified expiry and subsequent identity and relay refusals on private Linux loopback.

The [packaged retry](../../journal/2026-12-22.md#0243-delivery-and-enrollment-retry) passed with both 0.2.42 and 0.2.43 approving consoles and a 0.2.43 receiver. No physical device identity was changed.

### Phase 10 and 13 · Recovery records outside the transition window

The [retention review](../../docs/database.md#what-current-queue-cleanup-retains) separates owner history, reader snapshots, pending commands, terminal callbacks and deferred results. The queue window leaves other durable families outside its limit. Keep any future cleanup dependent on explicit retention and recovery rules.

[Signed 0.2.45](../../journal/2026-12-22.md#0245-delivery-and-delayed-receipt-recovery) verified the relay-request deadline and refusal of both request types after a block. Both timed tests used isolated Linux displays.

### Phase 12 · Native model defaults rechecked

The [December 22 read-only audit](../../journal/2026-12-22.md#phase-12--native-model-defaults-on-the-three-surviving-workers) confirmed 19 installed entries on the three active hosts and no context aliases after subsequent pulls. All were unloaded. Full-window execution and physical readiness remain separate.

### Phase 10 and 13 · Seven outcomes on 0.2.56

Reconcile the original scope above with the current Cluster approval flow. The [release tests](../../journal/2026-12-22.md#phase-10--identity-and-policy-on-0256) use isolated identities. Do not restore the older code exchange to satisfy its historical test description.

| Outcome | Accepted evidence | Still required |
| --- | --- | --- |
| 1. Personal identity | Portable profile, setup continuity, device naming, interrupted save and native Linux restart | [Revocation through restart](../../journal/2026-12-25.md#device-revocation-through-restart) passed on disposable installations. [Personal backup between Steam Machine and Chromebase](../../journal/2026-12-27.md#personal-backup-between-steam-machine-and-chromebase) and [password fallback](../../journal/2026-12-27.md#lost-linux-personal-unlock-entry) passed on disposable Linux installations. Live identity recovery and compromised personal key rotation remain open |
| 2. Pairing | Five-minute inbox, both request kinds, [timed block](../../journal/2026-12-22.md#timed-cluster-alert-and-device-block), independent device keys and fresh approval after interrupted save | Backup recovery passed on two physical Linux hosts. Verify live pairing separately |
| 3. Claim | Pinned claim, authenticated scope, claim restart, replacement persistence and independent administrator recheck | Complete identity and listener matrix in the node plan |
| 4. Policy | Signed admin changes and [receipt continuity](../../journal/2026-12-22.md#policy-receipt-continuity) | [Ordering recovery](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) passed in isolation. Physical administration remains open |
| 5. Replication | Stale snapshots rejected on withdrawal, [two-reader recovery](../../journal/2026-12-22.md#stage-04-and-05--readmission-on-two-consoles) and restart | [Policy and queue continuity](../../journal/2026-12-25.md#policy-and-queue-continuity-on-the-active-bridges) matched the complete retained histories on Steam Machine. [Paired catch-up](../../journal/2026-12-27.md#signed-changes-after-two-device-approval) passed on two physical devices with temporary accounts. Installed personal sessions remain separate |
| 6. Queue | [Active leases through compaction](../../journal/2026-12-22.md#stage-06--retention-with-an-active-lease), signed results and reader withdrawal. [Eight physical hash tasks](../../journal/2026-12-25.md#four-physical-hash-pools-and-replica-recovery-on-02102) completed. [Two reconciliation cycles](../../journal/2026-12-25.md#two-reconciliation-cycles) passed outside the retention window in fixtures. [Four-pool update checks](../../journal/2026-12-25.md#managed-updates-across-four-hash-pools) passed in isolation. [Legacy scheduling](../../journal/2026-12-25.md#linux-scheduler-and-hash-pools) passed separately in memory. [First hash queue acceptance](../../journal/2026-12-26.md#first-hash-queue-acceptance) includes damaged output and concurrent reader checks. | Complete for this workload. Wider Phase 13 criteria remain open. |
| 7. GUI and hardware | [Verified Pixel installation and Linux terminals](../../journal/2026-12-22.md#0256-delivery-and-terminal-handoff) | Both bridges carried Global and [Project chat](../../journal/2026-12-25.md#physical-project-pool-handoffs-on-02100). Remaining input and second-admin checks stay open |

### December 24 · Physical Chat Pool recovery

[One recorded attempt per test job](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) agreed across three replicas on both relay handoffs. Confirmed cancellation on all three before the second bridge returned. The records do not independently count provider calls. No roster, policy or retention change.

[Reopened physical history](../../journal/2026-12-24.md#recovery-of-attached-history-after-worker-return) confirmed the cancelled turn and both completed replies after both R720s restarted. All three workers agreed on 156 finished jobs and one queued.

### Phase 10 and Stage 0.5 · Recovery from another installation

Extend the single-database lost ordering device check through the synchronization page, pinned worker and routed reader. Use a temporary personal owner with separate device keys. Test exact retry after an unobserved result, competing stale confirmation, recovery through a second authorized device, rejection of the original ordering action, explicit device revocation and durable signed receipt catch-up. Never change production ownership to qualify this case.

### Phase 10 · Synchronization confirmation lifetime

Verify Back, reopening the same action, loss of authority and double activation during the rendered recovery confirmation. An obsolete control must not confirm a later review. Cover both layout widths using an isolated command counter and retain current server authority checks.

[Routed recovery](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) passed through two isolated installations sharing the restored personal identity. Verified receipt catch-up, explicit revocation and cancellation of a stale review. Keep actual user-key compromise and physical acceptance separate. See [the synchronization record](../../docs/ui/surface-register.md#cl-04settings--ordering-authority).

[Independent confirmation and attached claim results](../../journal/2026-12-24.md#independent-confirmation-and-attached-worker-review) cover changing administrator authority on isolated workers. No live replacement.

Phase 10 and Stage 0.5 · CL-07. In a disposable routed console, delay local participation and alternate-address writes past an access withdrawal or another edit. Verify current authority, unchanged request context and persisted outcome, including the ability to pause while offline.

[Worker controls and delayed choices](../../journal/2026-12-24.md#worker-controls-and-delayed-choices) cover participation, alternate address, registration and update requests on disposable workers. Preserve live authorization and release checks separately.

Phase 10, Stage 0.4–0.7 and V21 · [0.2.70 packaged reproduction](../../journal/2026-12-24.md#0270-delivery-and-device-controls). The console skips a paused worker before delivering the explicit signed pause. For CL-07, deliver only the pending participation control to the pinned destination with bounded retry, keep reporting pending until acknowledged, and preserve routine traffic suspension. Check a single worker over a relay, active work denial and resume, and repeat the private packaged test. Do not change deployed participation.

[Pending pause delivery](../../journal/2026-12-24.md#pending-pause-delivery) passed the single-registration relay test. Check both stores and the attached display after packaging. No deployed worker was paused.

Phase 10, Stage 0.4–0.7, M0 and V21 · [Packaged participation recovery](../../journal/2026-12-25.md#packaged-participation-recovery) confirmed delivery and exposed delayed attached controls. Signal an immediate directory read after a display action and a bounded follow-up for remote acknowledgement. Keep the idle interval, daemon protocol and write count unchanged. Test stale responses and repeat the measured private session.

For the same Stage 0 permission boundary, block two disposable administrators’ consoles between a saved pause and confirmation. Check that an explicit denial clears old observations, including transfer progress, and does not deliver the rejected control.

Phase 10, Stage 0.4–0.7, M0 and V21 · CL-09. Trace pool views and reviewed eligibility changes across pause, denial and policy revision. Reject delayed changes for stale readers and paused pins. Use disposable stores for direct and attached tests and retain the separate hardware gate.

[Participation and pool permissions](../../journal/2026-12-25.md#stage-04-to-07--participation-and-pool-permissions) covers the two-reader denial, attached refresh and delayed pool actions. The [0.2.71 delivery](../../journal/2026-12-25.md#0271-delivery) verified worker and Pixel packages. The next packaged timing check and physical acceptance remain separate.

Phase 10, Stage 0.5 and 0.7, M0 and V21 · [Packaged pool and control timing](../../journal/2026-12-25.md#packaged-pool-and-control-timing) verified 0.2.72. For CL-09, keep both model descriptions separate during wrapping and explain the ordering prerequisite on an authorized policy read. Point to the existing Synchronization review without changing authority. Verify attached and direct reads, command expiry, narrow and wide layouts.

[Ordering prerequisite on both clients](../../journal/2026-12-25.md#ordering-prerequisite-on-both-clients) passed with disposable stores. Verify the packaged navigation and model captions separately. No production policy change.

Phase 10, Stage 0.4–0.7 and M0 / V21 · CL-09 and CL-10. Exercise a combined pool overview while roles, membership and grant visibility change, including a delayed first page and stale commands. Discard private controls and data on withdrawal. Preserve unrelated views. Verify at phone and desktop widths.

Phase 10, V21, CL-09 and CL-10 · [0.2.73 policy review](../../journal/2026-12-25.md#0273-delivery-and-policy-review) clipped the ordering fingerprint. Preserve complete identifiers and line boundaries in the narrow policy and queue details, check wide rendering, and keep the route and payload intact. [Combined pool withdrawal](../../journal/2026-12-25.md#combined-pool-withdrawal) passed isolated checks.

Stage 0.5–0.7 and M0 / CL-10 · Verify task navigation by worker, pool, task kind and ID when the hash and inference queues report the same ID. Preserve user filters, sort and narrow layout. Ensure an expired task choice cannot open another record.

[Task identity and narrow records](../../journal/2026-12-25.md#stage-05-and-v21--task-identity-and-narrow-records) documents isolated checks for duplicate task routes, filtering and identifier layout. Keep the live lifecycle and package verification distinct.

Phase 10 Stage 0.5–0.7 and CL-09 · Packaged 0.2.74 returned from worker ordering to a cached revision zero prerequisite. Refresh loaded revision one. Revalidate pool policy on Back from Synchronization, preserving the selected worker and pool. Verify in both widths and the disposable packaged queue.

[Packaged ordering and hash queue](../../journal/2026-12-25.md#packaged-ordering-and-hash-queue) verified narrow details and exposed two return and list defects in the isolated 0.2.74 display. Require a packaged repeat.

[0.2.75 policy return](../../journal/2026-12-25.md#0275-delivery-and-policy-return) verified immediate revision refresh and complete task labels on the packaged Linux fixture.

### Stages 0.4–0.6 and Phase 13 · Multi-page recovery

Follow shared client reads in global_chunks.go and the two paths through maintenanceRecord in inference_maintenance.go. Check whether an interrupted read can join pages with different declared lengths or a different job. Require stable identifiers, revision where present, offsets and total through final decode. Exercise short, missing and changed pages in memory and rerun multi-worker restart, long transcript and upgrade tests. Preserve compatible framing, grant decisions, outstanding work and full valid history. Record the bounds of the checks in the local inventories, API reference and verification review.

### Stage 0.4–0.5 · Attached policy and progress

Run the two-console withdrawal and readmission scenario through separate Linux display sessions. Each read must cross the private service boundary. Compare authorization, offline preservation, blocked state and late inventory and progress against the same pinned worker and the existing direct assertions. Keep all keys, stores, observations and services disposable. This extends Phase 10, Phase 12 and V09 without changing live policy.

[Multi-page recovery](../../journal/2026-12-25.md#multi-page-recovery) passed after enforcing stable totals and ledger job IDs. The full-record memory requirement remains.

[Two attached readers](../../journal/2026-12-25.md#two-attached-policy-readers) verified the Linux directory projection across access loss and readmission. Transfer progress was synthetic.

### Phase 10 · Owner identity after ordering recovery

Test the limits of lost-device recovery with disposable identities. After worker handoff and device revocation, close registration and compare a different personal key with the same name and a restored owner on a fresh installation. Check the signed policy head and original owner. Do not substitute another owner or change the trust rules.

[Closed registration after recovery](../../journal/2026-12-25.md#device-revocation-and-the-owner-key) distinguished a new key from another installation with the same owner key across three race runs. Personal key rotation and recovery from actual compromise remain open.

### Stage 0.4–0.7 · Policy review targets

For Phase 10 and M0 / V21, compare CL-04 people, groups, individual roles, membership, access and pool assignment. Check that personal identities with matching display names stay distinguishable in the chooser and review. Use a disposable routed worker to verify a paused worker or a withdrawn and restored grant cannot accept a delayed edit. Exercise the rendered command paths at two widths. Keep production policy unchanged.

[Policy review targets](../../journal/2026-12-25.md#policy-review-targets) records a reproduced local withdrawal failure and separate rendered checks. [CL-04.people](../../docs/ui/surface-register.md#cl-04people--people-and-groups) through CL-04.access document the verification requirements and remaining physical permissions work.

### Stage 0.7 · Policy typography and settings return

For M0 / V19–21 and Phase 10, trace both gear routes and the voice command directory on the Pixel. Correct ordinary word splitting observed on the 0.2.83 Cluster settings page. Preserve full public identifiers and the original confirmation target. Compare with rendered tests on narrow and wide layouts.

[0.2.83 delivery](../../journal/2026-12-25.md#0283-delivery) and [Pixel gear and search checks](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) passed the local routes. The split-word regression reproduced at two widths. Three race runs passed after the correction. CL-13 and SE-04 now have individual page records. Keep authenticated hardware checks separate.

[0.2.84 delivery](../../journal/2026-12-25.md#0284-delivery) verified the settings text, navigation and locked resume on the Pixel. Personal unlock and authenticated route checks remain separate.

[Superseded fixed port](../../journal/2026-12-25.md#superseded-fixed-port) reproduced a login escaping a rejected registration update. Three private network runs now rejected the stale result and recovered through the relay and LAN. The [unlock checks](../../journal/2026-12-25.md#node-and-display-unlock) distinguish display lifecycle from physical authentication. Keep live endpoint migration open.

[Physical receipt continuity](../../journal/2026-12-25.md#physical-receipt-continuity) on 0.2.85 distinguished the previous two-member revision, the single stopped queued record and nine finished current-revision jobs. No historical record was removed. Keep provider counting and retention outside the transition window open.

Phase 13 · [Queued jobs during route expiry](../../journal/2026-12-25.md#route-expiry-with-queued-jobs) retained the same owner and membership on two isolated workers through preference loss and an authenticated replacement report.

Phase 13 · [Natural expiry with eight queued jobs](../../journal/2026-12-25.md#natural-expiry-with-eight-queued-jobs) retained membership and owners across two actual observation lifetimes. This used two synthetic workers and the fixture provider.

### Phase 10 and 13 · Multi-cycle queue retention

Stage 0.4–0.6. Expand the synthetic signed queue fixture past the eight-call reconciliation limit. Require both direct and attached display readers to resume from a partial page sequence, catch up after one-transition retention, reject stale authority and converge after reauthorization. Keep physical role and harmless workload tests separate.

[Two reconciliation cycles](../../journal/2026-12-25.md#two-reconciliation-cycles) passed both the 65-task default and the opt-in 577-task check on direct and attached projections. This closes the multi-cycle synthetic queue exercise. The production permissions and end-user task checks remain open.

[Missing admission](../../journal/2026-12-25.md#missing-admission-during-an-active-route) covers Stage 0.6 progress for an absent client voter packet and an absent owner packet. Both checks withheld dispatch until admission. The client case also recovered Stop through the alternate and checked the same cancelled attempt on three workers. Physical acceptance remains separate.

Phase 13 and Stage 0.5–0.8 · [Four physical hash pools](../../journal/2026-12-25.md#four-physical-hash-pools-and-replica-recovery-on-02102) verified eight tasks on two independent consoles, alternate retrieval in both directions and 24 matching transitions after a new desktop session. [Live enrollment](../../journal/2026-12-26.md#physical-executor-assignment-scope) showed no assigned direct executor on any of the three workers. Physical role changes and independent inference counts remain open.

Phase 10 and 13, Stage 0.2–0.8 · [Research receipt and socket checks](../../journal/2026-12-25.md#same-research-result-across-physical-networks) recovered the same result on LAN and after return to Azula. The upgraded Pixel had no sampled inbound listener. This did not move the worker.

Phase 13 · [Global outbox home selection](../../journal/2026-12-25.md#reconnected-global-terminal-results-and-renames) now preserves the original writer across partial membership and reader restart. The storage test isolates users and keeps an unreadable session from falling back to a new writer.

### Phase 10 · Revocation after worker restart

- [x] Outcomes 1 and 4, Stage 0.4. Reopen the migrated disposable worker after recovery and revocation. Check current access and a fresh signed login for both device keys. Verify the successor, original device, epoch and policy head. This exercises device loss with an intact personal key.

### Phase 13 · Update admission across the starter pools

- [x] Outcome 6, V15 and Stage 0.6. In an isolated queue with all four starter pools, fence the worker, retry accepted IDs, reject new work and lease acquisition, restore admission and verify each pool can independently hold off installation. Distinguish the managed update transaction from legacy drain requests and live rollout.

- [x] Check the separate Linux scheduler for each pool. Defer automatic checks on queued work, recheck before installation, and distinguish a manual request from explicit drain. Preserve live leases and clear the marker after a failed update. Use only in-memory state.

Stage 0.4 and 0.6 · [Two queue cycles with live stream withdrawal](../../journal/2026-12-25.md#route-cost-and-recovery-with-stream-watches) passed on both kinds of isolated clients with 577 tasks. Production administration remains separate.

### Outcome 7 · Concurrent quiet and backlogged readers

- [x] Phase 10 queue synchronization and Phase 13 signed owner pages, Stage 0.5–0.6. Measure actual unchanged HTTP body bytes and latency while a different authenticated device retrieves a compacted queue from its old cursor. Check every signed page, both reader identities and the empty response. Keep the independent event-table absence check distinct from TLS timing.

- [x] Outcomes 6–7. On the temporary HTTPS owner, check two devices of the original submitter and a second approved administrator. Deny cross-user result reads. Simulate missing and damaged output, repeat the exact submission and recover the original bytes. Require unchanged queue revisions, one signed result and no accidental rerun.

[Unchanged reads during signed queue catch-up](../../journal/2026-12-26.md#unchanged-reads-during-signed-queue-catch-up) returned two bytes with no additional event queries for the current cursor. [Hash result recovery](../../journal/2026-12-26.md#hash-result-recovery-on-two-devices) kept one signed result across four storage failures. Both used disposable owners.

### Phase 10 and Phase 13 · Assignment without a connected requester

- [x] Stage 0.5–0.6. A local hash task can miss the synchronous HTTP assignment if the worker exits after admission. Its lease may also expire with no requester online. Reproduce both cases. Reuse the existing worker supervision tick and the same fenced dispatch path for bounded recovery. Keep maintenance, disabled service, user withdrawal, pause, cancellation and update drain in force. Verify the original result through an authenticated route after reconnection. Exclude other workloads, admission changes and new network permissions.

[Offline local hash assignment](../../journal/2026-12-26.md#offline-local-hash-assignment) passed with an isolated worker restart and two signed results received after reconnection.

[0.2.111 delivery](../../journal/2026-12-26.md#02111-delivery) preserved all nine local results. The [published worker without a requester](../../journal/2026-12-26.md#published-worker-without-a-requester) completed queued and expired work in isolation. The physical R720s still run 0.2.7.

[Published worker eligibility controls](../../journal/2026-12-26.md#published-worker-eligibility-controls) and [natural lease expiry](../../journal/2026-12-26.md#natural-expiry-after-artifact-failure) passed in temporary stores. The [queue handbook replay](../../journal/2026-12-26.md#queue-handbook-replay-on-02111) passed all four selected Global and Project cases.

[Physical receipt verification on 0.2.111](../../journal/2026-12-26.md#physical-receipt-verification-on-02111) matched nine worker signatures and 24 retained transitions across the older Linux display and upgraded owner.

### Phase 10 and 13 · Bounded queue responses across pools

- [x] Stage 0.4–0.6. Verify that a reader can catch up every authorized pool with maximum-size escaped task IDs within the 1 MiB response bound. Test current and legacy request widths, signed page integrity, continued progress in the last pool and unchanged replies. Keep existing service grants, queue history, cursor and policy checks, limit each queue to 64 transitions per call and leave other workloads untouched.

[Wide queue responses](../../journal/2026-12-26.md#wide-queue-responses) verified all 2,048 task IDs across 32 disposable pools in one reader round and bounded signed replies for older request widths.

[0.2.112 delivery](../../journal/2026-12-26.md#02112-delivery) preserved all nine physical worker receipts. [Packaged multi-device queue withdrawal](../../journal/2026-12-26.md#packaged-multi-device-queue-withdrawal) denied the removed reader between pages and after restart while its sibling retrieved all 2,048 tasks. The two devices used isolated credentials.

[Executor withdrawal and owner restart](../../journal/2026-12-26.md#packaged-executor-withdrawal-and-owner-restart) exercised live lease expiry and readmission in an isolated worker. [Escaped hash submissions](../../journal/2026-12-26.md#escaped-hash-submissions) passed routed tests at the 4,096-byte input limit.

[Two packaged sessions](../../journal/2026-12-26.md#signed-role-withdrawal-on-two-packaged-sessions) lost administrative detail and queue access on signed policy changes. [Two creators across history compaction](../../journal/2026-12-26.md#two-creators-across-history-compaction) recovered distinct pages, cursors and the original receipt after restart. Both tests used synthetic identities.

[0.2.113 delivery](../../journal/2026-12-26.md#02113-delivery) verified both maximum inputs and denial of one extra byte on all three packaged submission routes. All nine physical receipts matched after qualification.

### Phase 10 and 13 · Hash task submission envelopes

- [x] Stage 0.4–0.6. The released worker rejected valid 4,096-byte hash inputs on all three submission routes when the standard JSON encoding exceeded 16 KiB. Allow the escaped envelope on those authenticated submissions only. Retain the decoded limit, strict parsing, scope checks, other request limits, duplicate detection, result verification and lease fencing. Verify both services over transit and the packaged worker in isolated storage.

V04, V14 and Stage 0.6 · [Partial history across three worker versions](../../journal/2026-12-26.md#mixed-versions-with-a-partial-queue-read) retained denial across process replacement and recovered each signed result check after regrant. Apply the history policy only after updating older workers. These were disposable upgrades.

Stage 0.5–0.6 · [Quota, device scope and five-pool exclusion](../../journal/2026-12-26.md#capacity-visibility-and-delegated-work-on-02113) passed on a disposable packaged worker. [Physical Project cancellation timing](../../journal/2026-12-26.md#provider-timing-for-the-physical-project-cancellation) matched one provider completion. Independent start counts remain open.

### Phase 10 · Approved identity through first worker login

- [x] Outcomes 1–3 and Stage 0.2. Carry the actual approved identity response from TestDeviceRequestExchange into the stopped receiver. Check password and destination restrictions, reopen the receiver, read the transferred directory and authenticate to the pinned worker with the new installation key. Use only disposable keys and databases. Leave physical transfer separate.

Phase 10 · [Approval through first login](../../journal/2026-12-26.md#approved-transfer-through-first-login) passed with a restored personal identity, distinct installation and transferred worker pin in fixtures. [Concurrent first startup](../../journal/2026-12-26.md#concurrent-first-startup-across-worker-packages) installed one identity per root and refused partial or incorrectly permissioned state. Physical enrollment remains separate.

Phase 10 · Reader recovery · [Denied readers after restart](../../journal/2026-12-26.md#denied-readers-after-restart) passed on two isolated consoles through both APIs. A fresh signed view restored access on a reopened reader. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed.

### Phase 10 and 13 · Reader ahead of a restored queue

- [x] Stage 0.4–0.6 and V04/V14. Test an older owner backup with an unchanged signed authorization view after a task has moved forward. Reopen under the same pin with the original process stopped, exercise normal reconciliation and return to the current owner. Distinguish an authorized reader ahead of the worker from actual withdrawal. Keep the existing denial cleanup, never reset a cursor to hide rollback, disclose no unauthorized history, and document status and recovery in API, OpenAPI and operator guidance.

Include the shared worker login and per-request membership check. An unavailable SQLite store cannot establish withdrawal. Fail closed without issuing a new credential, returning data or discarding a reader's local history. Check genuine revocation, expired sessions, malformed cursors and pool access independently. Keep login and sync response contracts consistent.

Stage 0.4–0.6, V04 and V14 · [Reader ahead of the owner](../../journal/2026-12-26.md#a-console-ahead-of-its-restored-queue-owner) reproduced a false denial and loss of cancellation history after an isolated rollback. Conflict, unavailable storage and genuine denial now have separate checks. [Packaged Linux checks](../../journal/2026-12-26.md#packaged-queue-recovery-and-membership-failures) passed on native amd64 and emulated ARM64, including two devices and three independent storage faults. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed on the Pixel and trashcan0.

Phase 10 · Outcomes 1, 4 and 5 · [Reverified physical policy signatures](../../journal/2026-12-26.md#reverified-physical-policy-signatures) covered all twelve authority receipts, the original administrator bindings and the current worker snapshots on Steam Machine. Retain the two-reader policy change check.

Phase 10 and 13 · [Two physical readers and a disposable owner](../../journal/2026-12-26.md#two-physical-readers-and-a-disposable-owner) verified role changes and task visibility on existing sessions. [Direct executor on Chromebase](../../journal/2026-12-26.md#direct-executor-on-chromebase) verified signed completion and late-result rejection across two owner restarts. Both used disposable identities over SSH.

Phase 13 · [Direct hash lease across Pause and restart](../../journal/2026-12-26.md#direct-hash-lease-across-pause-and-restart) verified the current and expired attempt on the 0.2.117 package. Signed participation and executor requests used disposable identities.

Phase 10 and Phase 13 · [Pixel persistence and identity](../../journal/2026-12-26.md#native-android-persistence-and-identity-on-02118-sources) verified restored ordering and queue records with disposable identities. [Worker sessions](../../journal/2026-12-26.md#android-worker-api-and-session-boundaries) exercised authorization and quiet reads during catch-up on the same phone. No live role or ordering device changed.

### Phase 10 and 13 · History during signed executor withdrawal

Stage 0.4–0.6, V04 and V14. Check a signed direct executor removal at the 64th transition with a one-revision window. Regrant and remove again before a new claim. Require a single expiration, no extra transition for unchanged lease state, preservation of the latest task and a new fence on reassignment. Exercise the public paths over a disposable relay. Keep the default unlimited, preserve policy replay, and leave production grants unchanged.

[Signed withdrawal at the retention boundary](../../journal/2026-12-26.md#signed-withdrawal-at-the-retention-boundary) reproduced both errors and passed the local and Android regression cases after correction. Keep the package replay open through delivery.

- [x] Phase 10 and 13 · [0.2.119 delivery and signed lease withdrawal](../../journal/2026-12-26.md#02119-delivery-and-signed-lease-withdrawal) verified enabled and disabled retention on the released worker with two Linux clients. A storage failure rolled back the grant, lease and history together. Retrying after recovery produced one receipt. The physical administrative matrix remains separate.

### Phase 10 · Two-device request lifetime and first login

Outcome 2 and Stage 0.2–0.4. Use the production join protocol on two Linux hosts with temporary keys and stores. Verify one real five-minute expiry, stale approval rejection, denial, approved encrypted transfer to a distinct device, recovery after reopen, pinned first login and blocking. Reuse existing transfer and worker checks. Use private forwarded test sockets and separate these results from discovery, approved LAN ingress, live cluster enrollment and rendered UI evidence.

- [x] [Real five-minute join](../../journal/2026-12-26.md#real-five-minute-join-between-steam-machine-and-chromebase) verified timed expiry, refusal of a late approval, denial, blocking and an approved transfer through first login on two physical Linux devices. The temporary worker and private SSH sockets keep the live pairing and rendered checks separate.

Phase 10, V04 · [Permission and progress recovery](../../journal/2026-12-26.md#android-runtime-permission-withdrawal-and-cached-progress) confirmed denial, retained login pins and fresh readmission with isolated Android runtime stores.

Phase 10 and Stage 0.2 · Extend the two-host identity exchange to the Pixel using ephemeral Android abstract socket names for synthetic fixtures. Verify authenticated receipt, the full expiry and block decisions, and USB mapping cleanup. No live enrollment or production socket changes.

Phase 10 and Stage 0.2 · [Pixel and Steam Machine in both roles](../../journal/2026-12-27.md#five-minute-requests-between-the-pixel-and-steam-machine) verified real five-minute expiry, denial, block and approval through first login over USB with disposable identities. The graphical and live discovery paths remain separate.

### Phase 10, Stage 0.2 and 0.7 · Cluster review lifetime

- [x] Render simultaneous requests with the same device name and matching short fingerprint in compact and desktop layouts. Verify disambiguation, request expiry, directory lock and reader replacement while a command choice is visible. Drop stale choices and any old poll when visibility ends. Preserve stable addresses and explicit decisions. Verify the shared action directory, keyboard and controller paths, then use the canonical delivery for any app correction.

Phase 10 and Stage 0.2 and 0.7 · [Cluster review choices](../../journal/2026-12-27.md#cluster-review-choices-across-expiry-and-lock) passed two race rounds and four rendered inspections. Reader replacement, expired choices and matching short keys used synthetic requests.

Stage 0.2–0.7 · [Chromebase desktop and recovery checks](../../journal/2026-12-27.md#chromebase-desktop-and-recovery-checks) passed attached policy withdrawal, signed ordering recovery and device exchange on the second Linux console.

### Phase 10 · Outcomes 2, 4 and 5 · Signed catch-up after joining

- [x] In the [paired Linux and Android test](../../journal/2026-12-27.md#signed-changes-after-two-device-approval), use the restored identity and its independent device key to sign a disposable worker policy edit. Check sender catch-up, a stale write, a page boundary and a receiver database restart before a final acknowledgement. Verify both stores against the same signed receipt and effective interval. Separate the USB fixture and physical hosts from live policy or LAN discovery.

### Phase 10 · Outcome 5 · Activity during reconciliation

- [x] Verify a [signed policy change just after the previous reconciliation](../../journal/2026-12-27.md#refresh-after-a-recent-poll). Cluster entry and pull to refresh request sync through the same channel. Coalesce a burst within five seconds into one pending read, preserve earlier deadlines, paused controls and failure backoff. Check a routed worker with a long polling interval and verify the signed cursor without another request.

Phase 10 · [Extended Android queue reconciliation](../../journal/2026-12-27.md#extended-reconciliation-and-natural-route-expiry-on-the-pixel) exercised 577 synthetic tasks, 1154 revisions, withdrawal and readmission with two isolated readers. [Chromebase review checks](../../journal/2026-12-27.md#attached-controls-and-display-lifetime) covered policy recovery and stale controls on the Linux display protocol.

V08, V14 and V15 · [Relay binary compatibility and executor readmission](../../journal/2026-12-27.md#relay-binary-compatibility-and-executor-readmission) verified the active, withdrawn and readmitted lease on 0.2.23, 0.2.107 and 0.2.128 with a 0.2.129 issuer. Older missing routes were excluded.

- [x] Phase 10 and Phase 13 · [Owner assignment withdrawal](../../journal/2026-12-27.md#owner-assignment-withdrawal-during-direct-execution) corrected direct lease expiry for both owner policy paths. TestMeshDeviceJobs and TestOwnerPoolWithdrawal cover retained pools, stale results and atomic reader updates. [0.2.130 delivery and signed owner withdrawal](../../journal/2026-12-27.md#02130-delivery-and-signed-owner-withdrawal) passed on both Linux packages and two physical Linux clients using disposable identities over SSH. Keep live mesh acceptance separate.

Phase 10 · [Cached capacity after directory withdrawal](../../journal/2026-12-27.md#cached-capacity-after-directory-withdrawal) verified that the raw hardware map follows a narrowed directory even when the role stays the same. Both readers removed hidden reports after demotion.

Stage 0.4–0.8 · [0.2.131 delivery and directory verification](../../journal/2026-12-27.md#02131-delivery-and-directory-verification) verified all five artifacts, Pixel Projects and worker continuity. Only Steam Machine answered the post-release relay checks. Authenticated Pixel and live membership changes remain unverified.

Phase 10 and 13 · [Queue and history recovery on Xavier](../../journal/2026-12-27.md#queue-and-history-recovery-on-xavier) verified reader isolation, readmission, queue and ordering recovery on native ARM64 with disposable identities.

Phase 10 · [Personal backup between Steam Machine and Chromebase](../../journal/2026-12-27.md#personal-backup-between-steam-machine-and-chromebase) verified the same encrypted user with independent device keys and credential references. [Lost Linux personal unlock entry](../../journal/2026-12-27.md#lost-linux-personal-unlock-entry) verified denial, password fallback and disconnect on the published pair.

Stage 0.4–0.5 · V04 and V09 · [Model setup after rapid administrator readmission](../../journal/2026-12-27.md#model-setup-after-rapid-administrator-readmission) verified distinct same-user device grants after a rejected edit and a committed revocation.

Phase 10 · [Two observers after rapid permission changes](../../journal/2026-12-27.md#two-observers-after-rapid-permission-changes-on-02136) verified that the revoked installation lost its session and could not log back in. A different device could not reuse its transfer ID. All identities were disposable.

Phase 10 queue membership · [Client submissions before voter reconciliation](../../journal/2026-12-27.md#client-submissions-before-voter-reconciliation) passed on the Pixel 4a, Chromebase and Steam Machine. Each used generated workers. The active voter completed once after agreement and the withdrawn voter never started. Live provider counts remain separate.

Stage 0.4 and 0.6, V04/V14 · [Restored voter over pinned HTTPS](../../journal/2026-12-27.md#restored-voter-over-pinned-https) passed on the same three devices. Direct submit, relay retry and direct result used independent test networks and fresh listeners. Locked relay and wrong device checks failed closed.

Stage 0.6 and V08 · [Installed model under controlled relay interruption](../../journal/2026-12-27.md#installed-model-under-controlled-relay-interruption) verified one native request each for Global and Project completion and Stop on the P40. Relay loss and worker address changes used isolated fixtures. Production counts remain open.

Phase 13 · [Five separate queue hosts in both directions](../../journal/2026-12-27.md#five-separate-queue-hosts-in-both-directions). Both submitters identified the missing third voter before admission. All three workers retained one claim and matching output after resubmission. These isolated roles used a single synthetic owner.
