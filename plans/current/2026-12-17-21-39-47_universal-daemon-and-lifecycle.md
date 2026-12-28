---
plan_id: 2026-12-17-21-39-47_universal-daemon-and-lifecycle
title: Apparat 0.2.1 universal daemon, clients and installation lifecycle
summary: Move node ownership to apparatd and qualify compatible desktop, headless and packaged mobile clients through recoverable installation, migration and regression gates.
status: current
created_at: 2026-12-17-21-39-47
---

# Apparat 0.2.1 universal daemon, clients and installation lifecycle

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

## Outcome and scope

This is the canonical approved 0.2.1 implementation sequence. Execution is active. [Product](../../README.md) · [Roadmap](../../ROADMAP.md#apparat-021) · [Architecture A01–08](../../docs/architecture/daemon-client.md) · [Lifecycle L01–06](../../docs/lifecycle.md) · [UI](../../docs/ui/README.md) · [Page hierarchy](../../docs/ui/page-hierarchy.md) · [Verification V01–23](../../docs/verification/daemon-migration.md). These linked requirements are part of every applicable milestone. The original journal checkpoint records the former future-plan location.

An authorized desktop node can participate in the cluster before any GUI opens and after every GUI closes. A phone on a separate network can read a changed remote project, submit work to an eligible LAN worker and recover the result through any permitted path. The relay can perform zero inference. An upgrade preserves the installation, authority, data and user workflow. A mobile app hosts one equivalent runtime within OS limits. Prove every existing screen and interaction survives.

Preserve the shared Go domain, internal application commands, SQLite stores, provider adapters, overlay, enrollment, data ownership, controller-first HUD and single canonical build. Move responsibility incrementally through existing owners. No parallel product core, central gateway, generic proxy, automatic granting of roles, replacement database, unrelated feature expansion or mandatory inference stack. A mobile package does not promise desktop uptime. Future iOS integration contracts are in scope. Shipping iOS requires separate platform qualification.

[Cluster work](../current/2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md) supplies regression fixtures and outstanding operations. Preserve its Stage 0 precedence over dependent operations. Carry its authorized mesh, receipt, UI, PTT, context and model requirements into M0, M5 and M9. Preserve incomplete live checks as incomplete. This plan supplies no new permission to retire real identities, change grants, deploy, download models or erase data. Keep other phase plans as feature-specific sources of behavior. This plan governs cross-cutting ownership, installation and release order.

## Execution checkpoint

See [measured baseline, ownership register and test evidence](../../docs/verification/migration-baseline.md) and [reviewed static inventory](../../docs/verification/desktop-inventory.md). M0 is still open. Work below includes isolated contract experiments for subsequent gates. No cutover, deployment or release is authorized by a passing experiment.

- [x] Activate the approved plan, record 0.1.181 artifact consistency and block accidental delivery.
- [x] Capture static desktop surface declarations and add a regression check for changes.
- [x] Record the operator decision to wait for existing OS device-key access without weakening personal protection.
- [x] Exercise the display read, conditional edit and resumable watch over a private Linux socket, including process death after commit.
- [x] Test the isolated non-worker relay with a locked personal identity.
- [x] Establish the separate pinned Linux release trust anchor and test synthetic catalog rejection.
- [x] Record the [physical Pixel baseline](../../docs/ui/pixel-baseline.md) and observed loss of worker connectivity with Steam Machine offline.
- [x] Test isolated CLI dispatch, missing identity, service discovery, SIGTERM, repeated clients, restart, private endpoint rotation and disconnected watches.
- [x] Exercise signed Linux staging and read-only database inspection on synthetic or disposable installations.
- [x] Exercise explicit desktop attachment with two clients, stale display writes and owner loss. See the [rehearsal](../../docs/verification/desktop-rehearsal.md).
- [x] Exercise Linux listener withdrawal on disposable loopback, including profile loss and missing grants.
- [x] Rehearse stopped-node checkpoint, offline restore, matched generation selection and interruption recovery on synthetic schema 43 data.
- [x] Validate generated systemd unit syntax and test the managed service boundary with a simulated manager.
- [x] Test packaged runtime ownership, contention and reattachment under the race detector.
- [x] Exercise approved personal leases, concurrent clients, ordered workspace and preview messages, one-use page references and scoped revocation in isolation.
- [x] Preserve existing inbound-only grants when changing unrelated interfaces. Verify stale snapshots and withdrawal using disposable data.
- [x] Test catalog expiry after offline acceptance and reject fresh staging of expired releases.
- [x] Record 53 interface families and 278 child keys in the [surface register](../../docs/ui/surface-register.md). Render the seven main tabs at two desktop sizes and inspect the seven published phone destinations.
- [x] Exercise isolated worker setup, fresh desktop setup, empty grants, repeated installation, GUI addition, voluntary shutdown and restart. Keep simulated service-manager evidence distinct from live credentials, grants and hardware.
- [x] Restrict first pairing to receive-only before authorization. Test denial of access to unrelated operations.
- [x] Specify iOS scene lifecycle, storage, authorization, distribution and device requirements. Identify unsupported background modes and desktop platforms.
- [x] Exercise a transient systemd worker with disposable state. Verify crash restart, stable identity, disabled transit and clean maintenance shutdown.
- [x] Adopt an isolated published worker and restore a separate offline copy. Compare all original identity files and verify the post-restart database.
- [x] Verify repeated admission and result retrieval across relay device lock with a locked personal identity and one simulated provider execution.
- [x] Persist a selected first-run provider port, exercise real loopback metadata and simulate dedicated NVIDIA CDI creation, replay and binding rejection.
- [x] Inspect timed Pixel 4a tab selection and offline Decision Generation grids. Reproduce and correct last-row PTT overlap in the rendered harness. Physical candidate validation remains open.
- [x] Record the [API authority register](../../docs/api.md#experimental-linux-local-api-v1) and [storage recovery rules](../../docs/database.md#daemon-migration-ownership-and-recovery). Assert coverage of static local requests and handlers.
- [x] Verify all five current [held candidate digests](../../docs/verification/migration-baseline.md#held-qualification-after-the-clearance-and-handbook-corrections) and the corresponding source fingerprint. Preserve the published binaries.
- [ ] Resolve [existing provider listener scope](../../docs/verification/migration-baseline.md#read-only-worker-inspection-on-2026-12-18) before live migration. Preserve the external service configuration pending review. Use the [open V01–23 cases](../../docs/verification/migration-baseline.md#remaining-qualification-by-acceptance-case) to resume qualification.
- [ ] Run Steam Machine physical logout and reboot only in the operator maintenance window. Continue the independent checks now.
- [ ] Complete rendered surface and method coverage, platform budgets and remaining M0 gates. Track outstanding checks independently of the subsequent explicit publication instruction.

## Work and acceptance

### M0 · Freeze the baseline before replacing ownership

- [x] Record published 0.1.181 hashes, version codes, checkout state, current verification failures and platform availability. Capture 0.1.180 regression evidence separately. Inventory `cmd` entry points, `internal/app` mode flags and contexts, GUI callbacks, SQLite access, background workers, network ownership, scripts, service units, key custody, roots, current updater and all platform hooks.
- [ ] Trace each operation from user input, action provider or background trigger through caller, authority, storage, side effects, cancellation and result. Give every page, menu, modal, native prompt, setting and game its 28-field record. Generate route and action coverage checks. Resolve missing coverage against baseline renders before porting.
- [ ] Seed disposable legacy fixtures, measure V01–23 baselines, freeze budgets and reproduce the GUI-dependent relay failure. Define independent dev/test isolation and a fail-closed release gate for intermediate commits on designated main before executable changes can reach delivery. Preserve the single no-flag build path.
- [ ] Exit with reviewable inventory, current failures, measurement protocol, affected versions, recovery rehearsal plan and traceability. No unexplained live path or missing ownership decision.

### M1 · Freeze the contracts

- [x] Record approved architecture, lifecycle, UI and verification specifications and roadmap bindings.
- [ ] Resolve device key custody at boot, encrypted storage, multi-account isolation, supported interface scope, schema compatibility floor, minimum interoperable versions, manifest trust bootstrap and client transport bounds. Document alternatives and evidence in the relevant specification.
- [ ] Assign each data family a reader, writer, migration, conflict test, retention and restore policy. Freeze method catalog, authorization matrix, errors, protocol fixtures and fallback limits. Exit when no proposed daemon action implicitly requires a signed-in GUI user.

### M2 · Typed local boundary

- [ ] Extend `internal/app` with transport-neutral queries, commands, subscriptions and operation status. Add direct test and private platform adapters under `internal/adapters` and `internal/platform`. Prove negotiated version, installation binding, peer authentication, revocation, bounded framing, deadlines, backpressure and replay protection.
- [ ] Deliver a read, accepted mutation and reconnectable stream end to end. Require V02–03 across both adapters before wider conversion. Reject unauthorized and incompatible clients without creating a fallback owner.

### M3 · Standalone node

- [ ] Make `cmd/apparatd` own startup, local API, runtime lock, identity, database, migration, inventory, replication, health, listeners, scheduler, projects, agent and execution lifetimes. Replace GUI-mode branching with explicit capabilities. Separate personal sessions from installation authority.
- [ ] Implement draining, crash recovery, boot and logout supervision, disabled compute, restricted local setup, degraded state and private diagnostics. Pass V01–04 with no GUI, two clients, lock and restart. Prove no duplicate writers or provider advertisements.

### M4 · Thin desktop client

- [ ] Convert `cmd/apparat`, `internal/adapters/gui` and `internal/hud` family by family. Start with status, setup and settings. Follow with cluster and inference, projects and Git, tasks and terminals, conversations, agents, knowledge and voice. Preserve games, previews, prompt ownership and platform integrations.
- [ ] Exercise each converted path immediately against M0 records and both adapters. Remove direct durable access, daemon callbacks tied to window lifetime and implicit worker startup. Check reconnect, drafts, in-flight mutations, slow clients, lock and mismatch recovery. Exit on V03, V10 and applicable V19–23.

### M5 · Mesh, replication and execution continuity

- [ ] Move listener lifetime, route advertisement, discovery and authorized relay policy to device scope. Migrate narrow legacy grants without expanding them. Bound cold routing and handoff. Ensure peer visibility never grants queue or project access.
- [ ] Qualify logical replication, tombstones, membership changes, work admission, eligibility, receipts, agent and provider recovery. Require V04–10 in isolation including alternate paths and denied traffic. Prove the relay scenario with GUI closed before dependent fleet actions.

### M6 · Installer, first run and verification

- [ ] Implement L01–03 and L05 through shared lifecycle logic, existing worker and Ollama tools and the new script front ends. Add `--help`, examples, dry run, versioned configuration, dependency checks, supervised service, preserve-data uninstall and repair. Update `scripts/README.md` and local guides.
- [ ] Connect rendered and headless first run to the same state. Exercise every profile, skip, permission denial, interruption and recovery. Exit on V11–12, V16 and BO/SE records, including GUI added later without new identity.

### M7 · Recoverable upgrade and release integrity

- [ ] Implement signed release sets, old updater transition, compatibility checks, locked staging, drain, backup, exclusive migration, atomic activation, probation, commit and recovery. Test every transaction boundary. Make new release selection explicit in existing delivery orchestration.
- [ ] Verify before/after preservation, restore drill, refusal of unsafe rollback and rolling mixed versions. Require V13–16 before any real conversion. Document recovery when only the local administration interface is available.

### M8 · Mobile packaging and platform contracts

- [ ] Adapt `cmd/apparatmobile` to one service-owned runtime with platform-private API semantics. Keep activity, input, permission and signing lifecycles distinct. Finish Android in-place migration, background restrictions, VPN and package qualification under L06 and V17.
- [x] Document the iOS adapter, lifecycle, signing, storage, capability and V18 hardware gates. Record unsupported desktop platforms and mobile background modes explicitly. No unrelated mobile build engine.

### M9 · Whole-product parity

- [ ] Run V01–23 across applicable platforms, old/new pairs and fault states. Compare inventory and measurements with M0. Investigate every missing action, table, route, label, prompt or recovery state. Revalidate original cluster incidents and known lint baseline against the actual checkout.
- [ ] Update root, roadmap, API, security, storage, platform, operator, controller, setup and troubleshooting guides throughout each slice. Publish the verification document's complete knowledge map in `internal/app/knowledge.md` as functionality lands. Exercise project and global agent reads, live state and safe failures.
- [ ] Exit with traceable evidence per applicable record, no unclassified deltas, no security or data-loss exceptions and a documented remaining platform support boundary.

### M10 · Controlled migration rehearsal and live qualification

- [x] Apply the operator’s subsequent instruction to update the accessible nodes with the newest binaries. Record [private rollout evidence and recovery](../../docs/verification/migration-baseline.md#private-rollout-on-2026-12-18). The public release gate stays closed. Pixel 10 follows GitHub.

- [ ] Rehearse on disposable copies and isolated signed candidates. Check authorization, backup, trust, old version compatibility, recovery access, service health, quorum and alternate path before each approved live step. Choose the least disruptive canary. Never remove the last working route accidentally.
- [ ] Qualify Linux daemon-only and desktop roles, Steam Machine without GUI, authorized Pixel 4a off-LAN, trashcan0 and R720 interactions where available. Verify changed project data, one actual accepted job and result, route loss, recovery, reboot and user lock. Preserve original grants. Record pending hardware and stop on failed reachable qualification.
- [ ] Follow build-owned deployment boundaries. If a check needs a published artifact, stage the fixture proof first and explicitly track the post-publication check. No direct Pixel 10 installation.

### M11 · Release and close

On 2026-12-18 the operator explicitly requested publication of all changes and binaries following private installation. Resume ordinary signed delivery for 0.2.1 with the canonical target and device checks. Keep the legacy path, remaining acceptance cases, physical reboot and post-upgrade verification open. This publication does not certify a complete migration.

- [ ] Confirm 0.2.1 selection, compatible bundle and recovery documentation, prior evidence and release authorization. Run the canonical no-flag `python3 scripts/build.py` for qualified delivery including the repository's worker and Android checks. Verify installed digests and authenticated origin/main read-back for every artifact and manifest.
- [ ] Check old-client update discovery, in-place activation, preserved data, post-upgrade peer convergence and recovery channel. Record actual rollout, residual risks and deferred platforms. Retire the legacy ownership path only after compatible migration and recovery pass. Refresh roadmap, indexes and append-only journal.

## Evidence and stopping condition

Bind M0–M4 to Phases 1, 3, 4, 8 and 9–9B, M5 to 10–16, M6–M8 to 3, 5, 8, 10, 12 and 17, and M9–M11 across those phases. Preserve Phase 6–7 evidence discipline and Phase 2 interaction behavior. Later roadmap features remain independently gated.

Before edits run `python3 scripts/checkout_identity.py`. Use `python3 scripts/bootstrap.py --check` for prerequisites. Run targeted tests through `python3 scripts/build_gate.py -- go test ./internal/app -run TestKnowledge` and equivalent affected-package, GUI and race checks under the host gate. Run `make check-code-size`, `make check-docs`, `make verify` and plan-index validation. Package tests alone cannot certify an application. Keep delivery separate from documentation validation.

At each milestone record baseline, change, fixture, result, measured cost, gap and retain or revert decision. Stop advancement on an unsafe migration, unresolved exposure, lost data, duplicated work, broken access, unaccounted UI change or failed release gate. Preserve evidence and recover the last safe generation under L04. Close only after supported installations, upgrades, ordinary usage and recovery meet the linked gates. Never convert a pending physical check into a pass.

### December 19 · M4 and M5

[Stage 0 recovery evidence](2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md#recovery-and-coverage--december-19) covers the shared V06–08 checks. An attached wide GUI requested the selected transcript without the remote history headers. TestPersonalSessionBoundary reproduced the missing desktop method and now verifies owner isolation and header delivery on the same private connection. The Projects catalog carries a separate retry indication for temporary failures. Keep M4 and M5 open for rendered recovery, additional surfaces and topology checks.

M4 rendered follow-up on 8bb4335 passed at 1280×1000 using the installed 0.2.11 client and daemon. The sidebar populated remote sessions absent from the earlier wide view. Selecting the Pixel test session displayed the replicated reply alongside history. Personal access returned to locked on exit and the relay continued listening.

M5 and V07 on 8bb4335 passed for a single relay outage and return to LAN. The Pixel retried Projects without user input within 36 seconds of restoring transit and used direct connections to all three workers on the LAN. Restored the original separate Wi-Fi and verified relay traffic again. See the cluster plan for scope and remaining V07 cases.

### December 20 · M0 evidence reconciliation for M4 and M5

Updated [V03–V10](../../docs/verification/migration-baseline.md#remaining-qualification-by-acceptance-case) with the latest physical and fixture evidence. V06 still needs a same-release cold-start comparison. V07 still needs a second physical relay, VPN cycling, cellular roaming and suspend. No change to the M0 platform gates or M1 custody decisions.

### December 20 · M0 client surface

The host inventory test caught two missing composition fields. PlayMessage and MessagePlaying are Android host callbacks for PR-09 and AG-01. They do not add daemon API methods. Updated the inventory, page hierarchy and register. All 110 host tests and the full GUI and HUD race suites passed. The original listening check and cross-platform M0 measurements remain open.

### December 22 · M4–M5 verification

The attached directory negotiates status flags using the existing request variant. Older callers receive the previous response shape. TestDirectoryStatusNegotiation passed with absent, unknown and supported variants. Desktop session selection, resize, history during reads, terminal clipboard, refresh and action catalog passed two shuffled runs on Xvfb. The [migration evidence](../../docs/verification/migration-baseline.md) now separates the two-bridge Files recovery from the outstanding queue test. No logout, reboot or production migration was performed.

On 0.2.33 the [stamped checks](../../journal/2026-12-22.md#0233--release-verification-and-current-limits) include TestPersonalSessionBoundary, TestManagedWorkerAttachment, TestLocalProcessCrash, TestDesktopServiceDiscovery, TestDesktopRelayLockedPerson, TestTransitWithdrawal and TestTransitListenerFailureAtCapacity. Keep the independent OS lifecycle checks open.

### December 22 · V05 and V08

For M3 and M5, verify explicit diagnostic opt-in and local access through the daemon channel. For V08 check Stop with no compatible executor across individual and list projections, retries and reconstruction. Restore a sealed two-member result to a third worker through the peer protocol after membership expands. Reject inconsistent late replies without changing the existing result or dispatching new work.

TestInferenceStopWithoutExecutor reproduced a queued single-job response after Stop. The corrected live and reconstructed projections passed twice under race detection. TestInferenceExpandedReceipt also exposed a rejected receipt leaving a runnable job. Atomic restoration passed twice. The original two-worker claim, revision and output survived expansion and duplicate delivery. A different sender and conflicting output were refused. TestInferenceReceiptPartition separately dropped the worker owner and a client-job voter during execution. No machine was rebooted.

### December 22 · M1, M4–M5 · Reopen outstanding work

Follow the cluster plan's V08 subprocess check. For V10 repeat routed file recovery through a personal desktop connection across service replacement. Exercise approval requests in both chat scopes through a reconnected local client, enforcing current consent and keeping the same operation identifiers. These checks use synthetic work and do not replace the physical route-change scenarios.

V02. The [0.2.35 and 0.2.36 packaged pair](../../journal/2026-12-22.md#0236-delivery-and-compatibility) passed desktop-status in both upgrade directions. New methods failed closed on the old service. Both releases stayed under 7 ms p95 for each of two independent Linux CLI readers. Graphical mixed versions, other accounts and key-store failures remain separate checks.

The [V08 executor process](../../journal/2026-12-22.md#v08--executor-process-loss) and [V10 display clients](../../journal/2026-12-22.md#policy-and-attached-recovery-after-0236) passed the isolated recovery checks. V10 exercised the attached protocol, selected history, pending edits and both terminal scopes. Interactive hardware, host migration and independent operating system lifecycle cases remain open.

### December 22 · M8 and V17 · Android foreground observers

ROADMAP Android lifecycle and Phase 10 foreground catch-up. Cancel periodic remote inventory reads, policy sync and model watches on Activity pause. Resume from current authority and endpoints with fresh reads. Drain an old set before replacement, ignore stale Activity bindings and leave the process owner, credentials, queue work and explicit user operations under their existing lifetimes. Verify cancellation, repeated transitions, current status after resume, shutdown while paused, the canonical Pixel install and a Home/return observation.

[M8 fixture results](../../journal/2026-12-22.md#m8-and-stage-05--foreground-observer-checks) passed with pinned worker observations, no overlapping groups and a cancelled inventory handshake. App-wide background execution, Android process eviction and protected UI continuity still require distinct evidence.

### M8 · Same-task launcher reentry

The Pixel 4a on 0.2.36 created a second Activity on a launcher intent after Home, then exited and reopened at a biometric prompt. Reuse the existing top Activity in that task. Leave completion, process eviction, cold start, identity protection and unrelated tasks unchanged. Check the packaged manifest, existing task, process identity and display state across the same launch intent.

M0. [Authenticated historical manifest comparison](../../docs/verification/migration-baseline.md#historical-release-comparison--december-22) separated the 0.1.180 live regression evidence from 0.1.181, recorded all ten package digests and both Android codes, and compared fresh-root smoke measurements. This does not complete the native prompt and per-surface tracing requirements.

[Display and latency rehearsal](../../journal/2026-12-22.md#m0-and-v02--repeat-comparisons) passed for both published Linux versions. M0 loopback medians stayed within threshold. V02 remains open for personal graphical mixed-version operation and independent accounts.

- [x] Verify [M8 same-task launcher return on 0.2.37](../../journal/2026-12-22.md#0237-delivery-and-activity-recovery). The Pixel kept the same Activity and process after a minute at Home. Keep authenticated background traffic, eviction and permission withdrawal separate.
- [x] Verify [native Linux personal attachment](../../journal/2026-12-22.md#v02-and-v11--native-personal-session) with both adjacent versions, password-only first run, denial, wrong credentials, release of the lease and restart. System keyring and independent account tests remain open.

### December 22 · V02, V11 and V14

[Packaged Linux rehearsal](../../journal/2026-12-22.md#linux-display-interruption-and-offline-recovery) passed simultaneous display consent, eleven interrupted password setup prompts, original-daemon WAL recovery and separate offline restore after a later write. Keep external credential stores, import, pairing and in-place rollback boundaries open.

### December 22 · M4 first-run status

The packaged Linux display reported identity setup required alongside a newly unlocked owner until the next daemon retry. Wake the relay on completed setup and personal transfer. Verify the transition on an unconfigured disposable service without granting any network.

[Packaged recovery checks](../../journal/2026-12-22.md#native-recovery-supervisor-refresh-and-update-interruption) passed interrupted local imports, wrong password, denied file access and cancelled enrollment before transfer. Two targeted race runs passed the first-unlock status regression. V13 covered five interrupted publication points and four simulated clock and capacity refusals. Keep real OS credential providers, in-flight pairing interruption and managed upgrade health checks separate.

### December 22 · M8 · Startup render cost

On the existing Android Activity binding, pause HUD rendering and recurring display work while prolonged native key setup covers the view. Keep native dialogs, foreground completion, cancellation, Home, replacement and destruction independent from the node lifetime. Test callback orders and compare one-minute CPU and traffic observations on the authorized Pixel. Recheck the ordinary launch, Projects and same-task return path.

### December 22 · M8 · Return after root Back

A normal Back from Projects followed by launching the packaged 0.2.38 Activity caused Ebitengine to exit after graphics context loss. Use the embedded renderer’s asynchronous resource save before root Back finishes the Activity. Keep the wait bounded and preserve existing workspace, gameplay, identity lock and Home handling. Compare repeated same-process launches with the failed sequence on the Pixel.

### December 22 · M6 and V16 · Linux component removal

- [x] [Retained service reinstall](../../journal/2026-12-22.md#v16--retained-service-reinstall) with the signed desktop generation and simulated user manager.
- [x] Implement [explicit GUI removal](../../journal/2026-12-22.md#v16--explicit-linux-gui-removal-and-reinstall) through a matching signed headless generation and a verified stopped checkpoint. Preserve daemon identity, service integration and the normal update prohibition on implicit removal. Exercise interrupted selection, reinstall and foreign files on disposable state.
- [x] Test [removal of owned binaries](../../journal/2026-12-22.md#v16--signed-0246-worker-recovery) with retention and separately previewed scoped purge on disposable stopped installations. Require exact path and backup checks. Preserve external checkouts, other accounts, provider storage, cluster history and unrelated units. No live removal.

- [x] [0.2.39 Pixel startup](../../journal/2026-12-22.md#pixel-4a-startup-on-0239) verified the same process across root Back and one relaunch. Verified the biometric title, cancellation and Projects recovery. CPU behind the prompt fell to 0.51 s per minute. This does not establish the visible or connected budget.

### V16 · Separate package and scoped state removal

Bind the preview to the accepted installation, signed package contents, exact paths, stopped owner and current state. Require absent user services before package removal. Purge only the listed local credentials and node database with a separate verified offline backup. Exclude workspaces, user files, caches, logs, providers, archived credentials and backups. Refuse stale plans, substituted paths, missing proof or active services. Use only disposable fixtures for all removal commands.

### M8 and V17 · Idle foreground HUD

The 0.2.39 visible Projects view consumed 39.2 CPU seconds in one minute. Pace the idle Android HUD through the existing surface. Restore continuous rendering on input, resume, editing, game use and GPU save. Keep timers and remote refreshes advancing while visible. Recheck key navigation, biometric cancellation, Home, root Back, CPU and traffic on the Pixel. Preserve desktop and runtime ownership.

- [x] V16 offline package reinstall and scoped purge passed with the real 0.2.39 daemon, synthetic installation, simulated manager and independent backup. See [removal rehearsal](../../journal/2026-12-22.md#v16--package-removal-and-protected-recovery).

### V17 · Android upgrade refusal

Verify the package, signer and monotonic version checks used at download and installer handoff. Include missing, empty, changed and additional signers, old and equal codes and a valid upgrade. Keep system install approval separate. Compare real published APK metadata off device. Do not install any older or differently signed package.

- [x] [V17 background eviction and update policy](../../journal/2026-12-22.md#v17--android-background-eviction-and-update-eligibility) passed for the locked Pixel task and offline metadata respectively. System installer denial, reboot and authenticated handoff remain open.
- [x] [V16 interrupted removal](../../journal/2026-12-22.md#v16--interrupted-disposable-removal) restored the exact disposable inventory in an independent software and data root.

### V22 · Physical game setup

- [x] [0.2.39 Pixel setup and return](../../journal/2026-12-22.md#v22--pixel-gallery-and-voice-fixtures-on-0239) passed all 18 gallery titles. The isolated voice dispatcher covered all 18 setup and resume transitions. Check physical voice input and gameplay separately.

- [x] [0.2.40 visible cost and keyboard and touch recovery](../../journal/2026-12-22.md#pixel-frame-and-listener-controls) and [protected return](../../journal/2026-12-22.md#0240-protected-recovery) passed on Pixel 4a. The gallery kept its original frame interval. Two clients on each signed Linux owner stayed within the local read budget and a symlink could not start a second writer.

### V19 · SE-03 network selection

Exercise the Linux network page with synthetic profile snapshots and delayed owner responses. Check cancellation, stale revision recovery, legacy inbound-only preservation and an explicit client-only save through the action provider and shared input at both widths. Keep settings on the operating installation unchanged.

- [x] Exercise the [network form](../../journal/2026-12-22.md#v19--network-form-recovery) on both Xvfb layouts and [Linux system unlock](../../journal/2026-12-22.md#v01-and-v11--recovery-after-native-linux-unlock) on a temporary graphical session. Actual login, logout and reboot qualification remains separate.

[0.2.42](../../journal/2026-12-22.md#v01-and-v11--signed-linux-recovery-on-0242) covered a read-only unavailable home, live OS unlock retry and fallback after losing a personal credential in disposable sessions. [Interrupted device replies](../../journal/2026-12-22.md#phase-10--interrupted-enrollment-replies-after-0242) cover the receiver before persistence. Login-manager, other account and hardware tests remain separate.

### M0 and M3 · V01 missing Linux home

ROADMAP Phases 1 and 8 require a shared installation root for Linux. The signed desktop service created a separate temporary database when HOME was missing. Reject an empty directory argument or an implicit relative or unavailable default before installation access. Preserve explicit runtime selection and absolute XDG paths. Verify both roles in private mounts, concurrent readers and a competing owner through an alias. Keep physical logout and reboot separate.

The [unavailable directory rehearsal](../../journal/2026-12-22.md#v01--unavailable-home) preserved the original managed worker fingerprint. Repeat the missing-home checks with the fixed Linux packages.

- [x] Verify [Linux startup with no HOME and unavailable explicit storage](../../journal/2026-12-22.md#0244-delivery-and-linux-storage-recovery) in private mounts with signed 0.2.44. Physical encrypted-home startup, logout and reboot remain open.

V03 verified the [30-minute display deadline during editing](../../journal/2026-12-22.md#v03--real-personal-display-expiry) in isolation. General pending mutation lookup and other payload classes remain open.

### M2 and M6 · Linux account and manager isolation

- [x] Verify [independent Linux UIDs](../../journal/2026-12-22.md#v02--two-linux-accounts-on-0246) in both directions on the published daemon, including stale endpoints and service replacement in a disposable guest.
- [x] Verify [unavailable user manager](../../journal/2026-12-22.md#v12--missing-linux-user-manager) at install for both Linux roles with no unit or state changes. Physical login, keyring and encrypted home evidence remains separate.
- [x] Exercise [real user service installation, automatic restart, manager replacement, supervised upgrade, capacity refusal and removal](../../journal/2026-12-22.md#v01-v12-v13-and-v16--managed-guest-service) inside a disposable Linux guest. Preserve the distinction between this test and physical migration.
- [x] Verify [updater process loss at five publication boundaries and real ENOSPC during two copies](../../journal/2026-12-22.md#v13--interrupted-managed-upgrades) with the signed adjacent workers and a guest user manager.
- [x] Test [version floor, later SQLite write and revoked manifest](../../journal/2026-12-22.md#v14--refusing-stale-recovery-on-both-signed-component-sets) with headless and matched desktop packages. Keep first conversion, safe rollback and remote revocation open.
- [x] Record [CL-05.alert](../../docs/ui/surface-register.md#cl-05alert--cluster-device-requests) in M0 with all 28 fields and the exact boundary between review navigation and approval.

### M2 and V03 · Reconcile a delayed display preference edit

ROADMAP Phases 1 and 8, local owner and attached Settings state. Exercise both adapters when one display loses its acknowledgment and another restores the previous preference. Prevent a delayed retry from changing that newer decision, including across restart and a direct preference save. Support a read-only check of an exact local display edit without repeating the write or granting personal operations. Keep the last receipt for older clients, test legacy conversion and document retention and unknown results. No new GUI action or network operation.

- [x] Verify [superseded preferences and uncertain confirmation](../../journal/2026-12-22.md#v03--superseded-display-edits) on direct and attached clients, with [durable receipt retention](../../docs/database.md#local-display-edit-receipts).

- [x] Verify [0.2.47 signed packages and adjacent Linux displays](../../journal/2026-12-22.md#0247-delivery-and-display-recovery) with unchanged identity and personal session isolation.

### V03 · Terminate an attached watch on explicit withdrawal

[Attached withdrawal](../../journal/2026-12-22.md#v03--attached-withdrawal-after-a-large-screen) now ends a personal directory or terminal watch independently of GUI scheduling. TestPersonalSessionBoundary covers a segmented screen and remote history. General pending mutation reconciliation and other payloads remain open.

- [x] Record [PR-11.directory and PR-15.isolated](../../journal/2026-12-22.md#m0-and-v20--files-and-isolated-terminal) with 28 fields each and distinguish implemented behavior from outstanding physical interaction checks.

### M3 and V04 · Stale reader restore

Take a verified backup of the isolated routed reader after its policy head and first queue page commit. Downgrade the fixture user while the backup is offline. Restore into a separate disposable database, reconcile against the original owner and reject the old signed view. Check that policy and queue data are pruned without starting a second installation or modifying any live account.

- [x] Verify [stale reader restoration](../../journal/2026-12-22.md#v04--restored-reader-after-demotion) and a second restart after the signed downgrade. The original [0.2.49 release](../../journal/2026-12-22.md#0249-delivery-and-owner-watches) predates this test extension.

### V04, V08 and V14 · Current owner snapshot

Exercise a current owner backup with an open lease, signed result, compacted history and separate revoked reader. Close the source before restoring to a new directory. Recheck the receipt, expiry boundary, attempt history and withdrawal in the new database. Use only disposable data and preserve the separate restriction against replacing a live owner with an obsolete copy.

- [x] Verify [current owner backup recovery](../../journal/2026-12-22.md#v04-and-v14--owner-restore-with-an-active-lease) with exact lease expiry and durable reader revocation. Keep stale owner reconciliation and retirement markers open.

- [x] Record [PR-10.approve and AG-02.terminal](../../journal/2026-12-22.md#v20--stale-terminal-target-during-approval) in M0 and verify V20 activation after a shell or checkout change in the isolated GUI.

### V03 · Attached history transport limit

Check a synthetic planning session at the 4 MiB encoded personal response limit. Drop the last segment, confirm no partial history replaces the prior response, read a complete retry, and confirm a message one byte larger publishes no frames. Keep live display timing separate.

[Transport checks](../../journal/2026-12-22.md#v03-and-v09--attached-history-and-staging-boundaries) passed at the encoded limit and on incomplete and oversized replies. Live history and other mutation checks remain open.

### M0 · GUI action declarations

Compare the desktop inventory with every GUI function accepting registerAction, including the task output control and terminal approval. List direct catalog construction sites separately. Exclude unrelated helpers named add. Treat declarations as coverage of source only. Exercise InventoryTest and the rendered catalog independently.

[The inventory comparison](../../journal/2026-12-22.md#m0--desktop-action-registration-coverage) retained all previous registrations. [Desktop compatibility](../../journal/2026-12-22.md#0252-delivery-and-task-controls) covers the released 0.2.19 and 0.2.52 pair in an isolated display. The wider hardware and operation inventory remains open.

### V14 · Storage failure during offline recovery

[Separate filesystems](../../journal/2026-12-22.md#v14--separate-checkpoint-and-recovery-filesystems) passed checkpoint preflight refusal, real restore ENOSPC, clean retry and nested mount rejection in isolation. External provider and checkout data still need independent preservation and verification. Keep distributed revocation and legacy conversion rollback open.

### M4–M5 · Packaged history across local pages

[Two packaged displays](../../journal/2026-12-22.md#m4-v14-and-v15--packaged-history-over-two-pages) reached the oldest synthetic session beyond the first 32 headers. Verify the initial selection separately. Local paging and clean offline recovery leave live worker history, interrupted handoff and connected load open.

The [calibrated first click](../../journal/2026-12-22.md#m4--first-history-selection-correction) passed on 0.2.19 and 0.2.53. Both newest and oldest synthetic transcripts matched across the two displays.

### M0 · Detailed page record checks

Extend the registration inventory check to the detailed surface register. Reject unregistered or duplicate keys, missing or unordered fields, mismatched record versions and missing named test declarations. Capture the [packaged history and directory checks](../../journal/2026-12-22.md#0254-delivery-and-locked-directory) separately from unresolved hardware coverage.

The [detailed surface checks](../../journal/2026-12-22.md#m0--detailed-surface-evidence) now cover eleven explicit records and reject six deliberately broken inputs. They do not certify visual parity for inherited records.

### M1–M2 · V02 concurrent personal displays

Exercise the documented four-client limit on the private Linux socket. Require the fifth request to stop before prompting for credentials or taking personal authority, including while an earlier consent is pending. Verify that releasing a connection admits another client, rejection and cancellation return capacity, and permitted readers retain service. Use only disposable client roots and synthetic consent. Keep the same transport, authorization policy and wire version.

The [V02 capacity comparison](../../journal/2026-12-22.md#v02--pending-consent-and-display-capacity) covers independent socket callers and four real packaged displays. [0.2.55 qualification](../../journal/2026-12-22.md#0255-delivery-and-four-personal-displays) verified fifth-client refusal before consent, a replacement client and final disconnect. Keep native handheld and independent account checks separate.

### M0 · Action ownership

Map each reviewed catalog declaration and direct construction site to the child records in the surface register. Verify the mappings alongside the declaration snapshot. Require an explicit review for a new site or a removed surface. Dynamic operations may use multiple records. Keep the rendered path, invocation and authorization checks separate.

The [catalog audit](../../journal/2026-12-22.md#m0--catalog-to-surface-audit) exposed three missing requirement families. The inventory now checks all captured registration and construction sites against the amended register. Dynamic and physical checks remain open.

[Mixed-version terminal checks](../../journal/2026-12-22.md#0256--model-replay-and-mixed-linux-clients) covered an actively used global shell and clipboard in both 0.2.19 and 0.2.56 client and service combinations. A previous service cannot enforce a newer display's checkout precondition.

### V14 · External data after checkpoint

[Stopped desktop restore](../../journal/2026-12-22.md#v14--external-files-across-offline-restore) preserved both registrations and excluded both revisions of disposable external project and provider files. Continue to require independent evidence for distributed revocation and a safe live rollback.

### M0 and V02 · Desktop idle footprint

Compare the existing 0.2.19 bridge release and current 0.2.58 package on Steam Machine with one private X11 display and equivalent disposable homes. Record proportional resident memory and CPU while attached and after disconnect. Repeat in reverse order. Keep native compositor, connected worker and battery measurements separate.

[Three runs per pair](../../journal/2026-12-22.md#m0-and-v02--desktop-idle-footprint) isolated the cost of the software renderer from the private service. Memory stayed below the earlier pair in these samples. Native compositor and physical connected costs remain open.

### December 24 · M4, V07 and V08

[Physical alternate-path delivery](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) and [partial LAN recovery](../../journal/2026-12-24.md#partial-availability-and-return-to-lan) passed with both personal desktop sessions locked during each outage. The reattached display showed both committed replies. Keep reboot, provider accounting and endpoint movement separate.

[Attached history after the R720s returned](../../journal/2026-12-24.md#recovery-of-attached-history-after-worker-return) showed both completed replies and the cancelled turn at desktop width. The completed receipts survived physical worker restarts. Keep restart with outstanding obligations and changed-endpoint acceptance separate.

### V03, V10 and V20 · Editor recovery

[Physical concurrent edits](../../journal/2026-12-24.md#physical-concurrent-edits-and-withdrawal) and [0.2.60 service and display](../../journal/2026-12-24.md#0260-delivery-and-packaged-conflict-recovery) cover the corresponding [PR-12 conflict](../../docs/ui/surface-register.md#pr-12conflict--repeated-changes-during-draft-review) observations. Keep changed permissions during edit and hardware input comparisons open.

[0.2.61 desktop smoke and local status](../../journal/2026-12-24.md#stage-01-and-m0-observations-on-0261) met the local thresholds. Routed first contact was 22.3 percent above the historical median. Treat it separately from local IPC and retain the hardware checks.

### M0 and V21 · Device observations

Under the existing Phase 10 M5 regression scope and M0 inventory, finish the connection, inference and usage records for CL-02. Exercise their independence from the retained route at both reference widths. Compare a current contact with a stale report, unavailable service, paired capabilities, partial synchronization and independently observed lifetime counters. Leave later Cluster Status expansion behind the Stage 0 gate.

[Device table evidence](../../journal/2026-12-24.md#m0-and-v21--device-table) covers all five CL-02 records and rendered travel to both final columns. Keep physical input and provider accounting separate. [Matched local route samples](../../journal/2026-12-24.md#stage-01--interactive-route-cost) returned both medians inside the investigation budget.

### V11 · Linux standalone setup

[Terminal completion and recovery](../../journal/2026-12-24.md#phase-10-and-v11--linux-client-only-selection) verified offline selection with no profile tools. The managed installer and native credentials have separate entry points. Keep remote transfer interruption and physical first-run qualification open.

V11 and V13, existing Linux worker installer. Run the actual remote shell body locally with a disposable home, a synthetic worker and isolated service commands. Interrupt the byte stream at several offsets, compare the prior selection and service events, then retry the complete payload and a duplicate. Separate the receiver behavior from SSH transport and live activation.

[Five invalid streams and two successful selections](../../journal/2026-12-24.md#v11-and-v13--worker-installer-stream-interruption) passed with the actual shell receiver and a private service fixture. Keep the live transport and process-loss cases distinct.

Extend the receiver rehearsal to loss of the isolated shell during a partial write. Confirm the existing worker stays selected, the abandoned partial remains private and inert, and retry uses independent staging. Restrict the fault to the child created by the test.

V11 transfer check on the authorized trashcan0 test host. Repeat the SSH stream loss against a uniquely named private temporary home with a synthetic payload, inert service commands and no live node paths. Interrupt only the test SSH client. Verify the existing fixture selection, retry, remove the disposable home and confirm the installed worker process stayed unchanged.

[SSH interruption on trashcan0 and local receiver loss](../../journal/2026-12-24.md#v11--ssh-loss-and-receiver-process-loss) preserved the earlier selection. Hard receiver loss left a private partial. Both complete retries used new staging. Keep real service activation and migration rollback as separate observations.

[0.2.64 standalone recovery](../../journal/2026-12-24.md#0264-terminal-recovery-copy) preserved fingerprint and selection through two refusals. For M0 and V21, check CL-01 hardware freshness, capacity and totals against CL-02 contact at both widths. Include unknown, stale, retry, paused, missing, saved-only, deduplicated and current reports.

M0 and V21 inventory correction. The existing CL-03 links point from telemetry commands to read-only inference measurements. Trace the separate local Performance page, its recording, paired capture, pagination and export controls to the actual catalog declarations. Verify the named tests for worker measurements and local captures. Preserve command availability and behavior.

[Hardware, worker rates and capture inventory](../../journal/2026-12-24.md#m0--worker-performance-and-diagnostic-capture) correct the operation ownership and require individual tables for CL-01–03 and the diagnostic page. The [freshness fixture](../../journal/2026-12-24.md#stage-07-and-v21--hardware-freshness) covered two sizes. Check actual devices separately.

### December 24 · V04, V08 and V21

- [x] Verify the [withdrawn voter snapshot](../../journal/2026-12-24.md#v04-and-stage-06--restoring-a-withdrawn-voter) before and after releasing the generation. Arbitrary owner rollback and newer policy remain open.
- [x] Check [packaged hardware guidance](../../journal/2026-12-24.md#0265-delivery-and-packaged-cluster-status) against real saved reports and [sample isolation and diagnostic target changes](../../journal/2026-12-24.md#stage-05-and-v21--diagnostic-targets-and-personal-sample-scope) in fixtures. Retain physical and assistive input gates.

### V06, V07 and V21 · Independent network stacks and private session ownership

The [three-process topology](../../journal/2026-12-24.md#stage-01-and-03--three-private-network-stacks) retained identity and repaired the saved endpoint when the client gained a direct path. A [packaged recording](../../journal/2026-12-24.md#0266-delivery-and-capture-across-display-replacement) outlived display lock. [CL-14 records](../../journal/2026-12-24.md#v21--capture-records-at-phone-width) include all five actions and views under the overview. Remaining M0 records and physical migration evidence are open.

### M0 and V21 · Discovery, enrollment and trust

Resolve the eight remaining CL-05 children against the action directory, inline questions, private client boundary and authorizing runtime. Use the existing 28 fields and link the corresponding UI and worker checks. Keep controller, assistive input and platform acceptance distinct from declarations.

[CL-05 review](../../journal/2026-12-24.md#stage-02-and-v21--lifetime-of-worker-trust) includes all nine children. The seven static checks passed. See [packaged paging](../../journal/2026-12-24.md#0267-delivery-and-packaged-record-paging) for the CL-14 narrow recovery. Neither closes the remaining M0 inventory or physical requirements.

### M4 and V21 · Attached trust outcome

The [0.2.68 private session](../../journal/2026-12-24.md#0268-delivery-and-worker-replacement) showed the daemon owns the native prompt on Linux. Carry a bounded result for a declined or superseded claim. Confirm that a transport error, old daemon or unrecognized failure still fails closed. Keep device enrollment decisions on the Cluster tab.

Stage 0.5 and 0.7, M0 and V21 · CL-06. Check that provider configuration in device details, command search and an already open form follows pause, access loss and recovery. Verify the narrow and wide inventory layouts without changing a live provider.

[Independent confirmation and attached claim results](../../journal/2026-12-24.md#independent-confirmation-and-attached-worker-review) cover changing administrator authority on isolated workers. No live replacement.

[Provider visibility](../../journal/2026-12-24.md#provider-visibility-and-usage) covers CL-06 cards and command withdrawal on two layouts. Physical port setup remains open.

Stage 0.5 and 0.7, M0 and V21 · Duplicate names. Under the Phase 10 directory acceptance row and CL-02 and CL-06, check a local console and a worker with matching hostnames and different pins. Require both usage reports, readable distinct device paths and safe re-resolution after removal. Preserve command ambiguity and the underlying identifiers.

[0.2.69 packaged comparison](../../journal/2026-12-24.md#0269-delivery-and-attached-comparison) verified refusal, retry and replacement with isolated Linux workers. The Pixel required biometric unlock after qualification.

[Duplicate-name fixtures](../../journal/2026-12-24.md#same-name-devices-and-usage) cover the directory, reports and command choices at both widths. Keep physical evidence separate.

Phase 10, Stage 0.5 and 0.7, V21 · CL-07 pause and rejoin. A navigation address currently calls the participation mutation and is reused for opposite operations. Verify stale choices, command search and explicit activation of the on-device toggle with a recording fixture. No physical participation changes.

Stage 0.5, M0 and V21 · CL-07 registration and update. Exercise policy ordering, stale confirmation, registration reversal and drain requests through the authenticated GUI relay on isolated legacy and managed worker databases. Do not run an updater or edit live admission.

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

Phase 12 model distribution, Stage 0.4, 0.5 and 0.7, M0 / V09 and V21 · CL-12. Compare same-name worker columns, sources and commands under matching fingerprint prefixes. Test cached setup, rates, source selection and delayed replies after access loss. Keep read-only progress through a transient disconnect. Check the four unsupported matrices without enabling new drivers. Compare isolated restart observations separately from the pending physical pair.

[Packaged ordering and hash queue](../../journal/2026-12-25.md#packaged-ordering-and-hash-queue) verified narrow details and exposed two return and list defects in the isolated 0.2.74 display. Require a packaged repeat.

[CL-12 model matrices](../../journal/2026-12-25.md#cl-12-model-matrices) covers cached access loss and matching names. [V09 observer tests](../../journal/2026-12-25.md#v09-transfer-observers) passed in isolation. Physical paired recovery remains open.

Phase 11C, Stage 0.4–0.7, M0 / V10 and V20 · PR-10. Compare a remembered command against the requesting controller and terminal in global and project chat. Check a pending decision after switching shell or device and entering the denial editor. Preserve the host’s independent rule check. Keep physical clipboard and approval across route changes pending.

[0.2.75 policy return](../../journal/2026-12-25.md#0275-delivery-and-policy-return) verified immediate revision refresh and complete task labels on the packaged Linux fixture.

[Terminal approval scope](../../journal/2026-12-25.md#pr-10-terminal-approval-scope) covers shell and controller changes and a second job on both replacement displays. Physical two-bridge chat controls remain pending.

[December 25 worker checks](../../journal/2026-12-25.md#worker-listener-and-model-inventory) confirmed the three listener scopes and 19 configured native contexts. No model was loaded. Provider scope and live capacity remain separate checks.

### M11 · Canonical download verification

The no-flag delivery path from scripts/build_evidence.py to scripts/build_delivery.py repeatedly stopped after a successful push when raw GitHub downloads were unavailable. An independent check observed HTTP 503 and Retry-After zero. Limit repeat attempts to the failing artifact for transient server or connection errors using fresh authenticated URLs. Preserve the main commit, artifact allowlist, host, digest and final remote checks. Bound attempts and stop immediately for explicit refusal, positive retry delays or inconsistent content. Cover recovery, exhaustion and redaction in tests/build_delivery_test.py and update scripts/README.md and tests/README.md. No CLI, grants or promotion change.

Phase 11C and Stage 0.4–0.7 · M0 / V20 PR-19. Check the live chat terminal control buttons and deferred requests while a terminal screen is pending. Bind input, resize, history, takeover and end to the displayed shell in both chat scopes. Reject stale controls after handoff and ensure navigation cannot send keys. Exercise retained output and clipboard boundaries separately from physical testing.

[Terminal handoffs](../../journal/2026-12-25.md#pr-19-terminal-handoffs) passed with inert recorders in both chat scopes and the Projects terminal. Physical handoffs remain open.

[Entry point recovery](../../journal/2026-12-25.md#0276-delivery-and-entry-point-recovery) passed in both directions using disposable Linux identities. [Concurrent idle samples](../../journal/2026-12-25.md#concurrent-idle-controls) cover the locked Pixel and two idle bridges.

[Bounded download tests](../../journal/2026-12-25.md#m11-artifact-read-back) exercise transient errors, rejection and integrity checks.

### Stages 0.4–0.6 and Phase 13 · Multi-page recovery

Follow shared client reads in global_chunks.go and the two paths through maintenanceRecord in inference_maintenance.go. Check whether an interrupted read can join pages with different declared lengths or a different job. Require stable identifiers, revision where present, offsets and total through final decode. Exercise short, missing and changed pages in memory and rerun multi-worker restart, long transcript and upgrade tests. Preserve compatible framing, grant decisions, outstanding work and full valid history. Record the bounds of the checks in the local inventories, API reference and verification review.

[0.2.77 delivery](../../journal/2026-12-25.md#0277-delivery) and [packaged global shell](../../journal/2026-12-25.md#packaged-linux-terminal-on-0277) passed. Both bridges reached all workers. The Pixel reached both relay ports while locked.

### Stage 0.4–0.5 · Attached policy and progress

Run the two-console withdrawal and readmission scenario through separate Linux display sessions. Each read must cross the private service boundary. Compare authorization, offline preservation, blocked state and late inventory and progress against the same pinned worker and the existing direct assertions. Keep all keys, stores, observations and services disposable. This extends Phase 10, Phase 12 and V09 without changing live policy.

[Multi-page recovery](../../journal/2026-12-25.md#multi-page-recovery) passed after enforcing stable totals and ledger job IDs. The full-record memory requirement remains.

[Two attached readers](../../journal/2026-12-25.md#two-attached-policy-readers) verified the Linux directory projection across access loss and readmission. Transfer progress was synthetic.

### Stage 0.5 and V09 · Simultaneous display observations

Extend the isolated Linux process-loss check through two independent private display sockets. Require both clients to return matching operation ID, progress, revision, phase and source from their directories after each observed checkpoint. Recheck the cancelled result after the second restart through fresh authenticated reads. Retain the existing SQLite and runtime assertions. This uses the synthetic registry with no production administration.

[Concurrent transfer observations](../../journal/2026-12-25.md#concurrent-display-transfer-reads) matched at four checkpoints and after a second worker restart in two isolated Linux runs. Android and physical display checks remain open.

### Stage 0.4, 0.5 and 0.7 · Current model reports

Check UI-CL-DG-012–014 and CL-02 in M0 and V21 with a cached retired model, a current tag containing digits and historical measurements. Compare rate cells across Cluster Status, the active matrices and text detail at both widths. Preserve recorded history and last seen transfer status. Reject failed, expired or retrying inventory as evidence for active model rows. Retain only registration and participation details after explicit denial, including when an older service supplies stale data. Exercise the private Linux display and direct projection. Keep installed tags, copy manifests and network policy unchanged.

[Current model reports](../../journal/2026-12-25.md#current-model-reports) passed at both widths and through the private directory protocol with synthetic stale data. Live sample comparison remains open.

### Stage 0.5 and 0.7 · Model setup after a lost reply

ROADMAP Phases 10 and 12, V03, V09 and CL-12. Check whether direct and Linux attached retries for an unchanged Copy or Download can share the durable admission after losing confirmation. Exercise concurrent reads, cancellation, stale confirmation, a new explicit attempt and process restart in isolation. Preserve independent permission checks, older client compatibility, the current confirmation path and the ban on automatic internet fallback.

### Stage 0.5 and Phase 11C · Concurrent project owners

For V20 and the Projects catalog, compare two disposable owners whose saved names share a first label and whose registrations have identical names and IDs. Recheck display names in direct and attached paging, partial failure and recovery. Verify that commands and conditional saves still address the exact owner. Keep the physical two-owner check separate.

[Matching project owner labels](../../journal/2026-12-25.md#two-project-owners-with-the-same-display-name) passed on two isolated owner services, including recovery and a stale Files command. Keep physical two-owner coverage open.

[Model setup after a lost reply](../../journal/2026-12-25.md#model-setup-after-a-lost-reply) passed through direct and attached calls and two worker restarts. The registry and workers were disposable.

### Stage 0.4 and 0.5 · Cached transfer outcome after restart

Phase 10 and 12, V09 and CL-12. [Two packaged transfer displays](../../journal/2026-12-25.md#two-packaged-transfer-displays) temporarily lost the interrupted and cancelled labels on 0.2.80. Test the first inventory poll with an expired session after restart. Allow one fresh authenticated inventory read on explicit session expiry, with no mutation replay. Keep Interrupted and Cancelled visible as last seen while disconnected. Preserve denial, incompatible protocol and stale action guards.

[Reconnecting inventory and saved outcomes](../../journal/2026-12-25.md#reconnecting-inventory-and-saved-outcomes) passed three process restart runs under race detection. Keep packaged retest and independent physical observers separate.

[0.2.81 packaged recovery](../../journal/2026-12-25.md#packaged-recovery-on-0281) showed Interrupted by the 11-second sample and preserved Cancelled through the 43-second sample of a separate restart. Both displays used one isolated Linux daemon. The physical model transfer check is open.

### Stage 0.5 and Phase 11C · New Project owner selection

For M0 / V20 and PR-01 through PR-03, check duplicate device labels across personal and worker destinations. Verify host search, account options and clone commands at narrow and wide widths, including a change of destination or withdrawal of administrator access while setup is open. Preserve local setup and remote preview. Record device testing separately.

[New Project owner selection](../../journal/2026-12-25.md#new-project-owner-selection) passed on rendered fixtures. PR-01 now has separate list, refresh and entry records. Keep physical authorization changes, simultaneous owners and native input open.

### Stage 0.4–0.7 · Policy review targets

For Phase 10 and M0 / V21, compare CL-04 people, groups, individual roles, membership, access and pool assignment. Check that personal identities with matching display names stay distinguishable in the chooser and review. Use a disposable routed worker to verify a paused worker or a withdrawn and restored grant cannot accept a delayed edit. Exercise the rendered command paths at two widths. Keep production policy unchanged.

[Policy review targets](../../journal/2026-12-25.md#policy-review-targets) records a reproduced local withdrawal failure and separate rendered checks. [CL-04.people](../../docs/ui/surface-register.md#cl-04people--people-and-groups) through CL-04.access document the verification requirements and remaining physical permissions work.

[0.2.82 Android delivery](../../journal/2026-12-25.md#0282-delivery) verified local chooser focus and return. The [packaged Linux chooser](../../journal/2026-12-25.md#packaged-new-project-on-linux) reached the worker credential list in isolation. The Android remote case remains open.

### Stage 0.7 · Policy typography and settings return

For M0 / V19–21 and Phase 10, trace both gear routes and the voice command directory on the Pixel. Correct ordinary word splitting observed on the 0.2.83 Cluster settings page. Preserve full public identifiers and the original confirmation target. Compare with rendered tests on narrow and wide layouts.

[0.2.83 delivery](../../journal/2026-12-25.md#0283-delivery) and [Pixel gear and search checks](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) passed the local routes. The split-word regression reproduced at two widths. Three race runs passed after the correction. CL-13 and SE-04 now have individual page records. Keep authenticated hardware checks separate.

For Stage 0.5, 0.7 and M0 / V21 also test delayed Cluster page option clicks after returning from a review and reusing its stack slot. Use inert callbacks only for the CL-08 warning and cancellation. Do not resume later stages or retire any installed identity.

[Cancelled Cluster controls](../../journal/2026-12-25.md#cancelled-cluster-controls) reproduced reuse of the prior review slot and passed three rendered race runs after binding the exact option. This covers local dismissal and replacement only.

[0.2.84 delivery](../../journal/2026-12-25.md#0284-delivery) verified the settings text, navigation and locked resume on the Pixel. Personal unlock and authenticated route checks remain separate.

[Superseded fixed port](../../journal/2026-12-25.md#superseded-fixed-port) reproduced a login escaping a rejected registration update. Three private network runs now rejected the stale result and recovered through the relay and LAN. The [unlock checks](../../journal/2026-12-25.md#node-and-display-unlock) distinguish display lifecycle from physical authentication. Keep live endpoint migration open.

M0, M2 and L05 · [Packaged display recovery](../../journal/2026-12-25.md#packaged-display-recovery) passed after orderly and abrupt exits. [Offline repair](../../journal/2026-12-25.md#offline-repair-rehearsal) checked refusal and restaging with unchanged node files. All five BO-01 children now have individual records. A dedicated mismatch message and graphical recovery controls remain open.

For Phase 10 and M0 / V17–19, verify SH-03.documents and SH-03.password during Android identity setup. Bind recovery picker results to the original setup operation and Activity. Exercise cancellation, repeated delivery, interrupted setup and Activity recreation with disposable inputs. Do not use a production recovery file. Keep installed-device validation separate from callback fixtures.

[Android recovery results](../../journal/2026-12-25.md#android-recovery-results) passed one-shot ownership and cancellation with synthetic data. Added SH-03.documents and SH-03.password records. Keep real file-provider writes separate from the normal upgrade check.

[0.2.85 delivery](../../journal/2026-12-25.md#0285-delivery) qualified the installed Pixel and restored the native unlock prompt. No personal credentials or recovery documents were used. Both bridges remained available during the [worker replacement](../../journal/2026-12-25.md#physical-receipt-continuity).

### Phase 11C, Stage 0.1 and 0.5 · Project task review and retry

Trace Tasks through the owner reservation and artifact receipt. Exercise an uncertain run response and reopening the same task after cancellation. Keep a stable ID during retry, reject dismissed Run controls and changed definitions before admission, and preserve existing receipt lookup. Keep task review distinct from submission in the action catalog. Verify the rendered route at narrow and wide widths and use a private owner for the changed-file and interrupted response checks. Record compatibility with older peers.

[Task review and uncertain responses](../../journal/2026-12-25.md#task-review-and-uncertain-responses) covered owner admission and attached error propagation across a relay. Rendered retry, stale control and command tests passed three times. Keep legacy-owner and physical checks distinct.

Phase 11C and V20 · [PR-16.attach](../../journal/2026-12-25.md#pr-16-attachment-selection-and-withdrawal) distinguishes workspace denial from a lost reply across the Linux service boundary. The same release pair is needed for the fixed denial notice. Keep the physical picker check open.

[Packaged attached history](../../journal/2026-12-25.md#packaged-history-across-widths) on 0.2.86 covered personal lease release, newest and oldest synthetic transcripts and a width change. No live worker participated.

[0.2.87 delivery](../../journal/2026-12-25.md#0287-delivery) and [packaged picker](../../journal/2026-12-25.md#packaged-picker-after-clearance-adjustment) verified PR-16.attach on an isolated Linux service at keyboard height. Live Android attachment and route-change evidence remain separate.

### V19 and V20 · AG-03 stage and submit

Stage 0.7 and Phase 11C. The [voice interaction register](../../docs/ui/surface-register.md) requires that staging cannot submit. Check released agent-mode dictation with a ready synthetic model and a pending turn. Preserve the editable draft, ordinary command routing and the existing explicit Send and Steer controls. Compare the packaged drag gesture and native handoff separately. Do not change exact caret insertion or speech recognition.

Stage 0.7, M0 V19–20 · [Packaged lock and command gestures](../../journal/2026-12-25.md#packaged-drag-and-voice-input) used a private Linux monitor. [Explicit Send and Steer](../../journal/2026-12-25.md#ag-03-staging-with-a-ready-model) and [Separate shell and chat drafts](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts) used synthetic stores at both widths. Android native editor handoff and live multi-console terminal behavior remain open.

M0 V20 · [Workspace navigation and draft cases](../../journal/2026-12-25.md#chat-return-from-terminal). The surface register now has 138 individual records out of 309. Record coverage does not certify rendered parity.

Phase 11C, V20 · [Native withdrawal and pane measurements](../../journal/2026-12-25.md#native-field-withdrawal-and-chat-bounds) reproduced the late input and clipping regressions and tested the fixes on a private display. [Packaged shells](../../journal/2026-12-25.md#packaged-project-shells-on-0288) verified the previous draft fix. Real Android terminal withdrawal is still open.

M0 V20 · The [global planning records](../../docs/ui/surface-register.md#ag-01prompt--open-a-planning-draft) now distinguish staging, posting, the selected model and terminal permissions, turn cancellation, live preview and message playback. This brings the individual record count to 145 of 309. Qualification remains separate.

M0 / M8 and V17 · [0.2.90 Android callback review](../../journal/2026-12-25.md#0290-delivery-and-android-callbacks). Bind the APK handoff to one explicit foreground request through the last UI callback. Prevent concurrent writers across Activity replacement. Test pause, retry, replacement, stale responses and single delivery using synthetic metadata. Keep system installation approval and real denial as separate physical observations.

[One foreground APK request](../../journal/2026-12-25.md#one-foreground-apk-request) passed the offline transfer and handoff checks. SH-03 now has all six records. Physical permission and in-app installer cases remain open.

[0.2.91 delivery and update surfaces](../../journal/2026-12-25.md#0291-delivery-and-update-surfaces) separates the five SE-01 records from actual platform installation. Ten race tests passed. The inventory now has 157 of 309 individual records.

M0, PR-09 and PR-17. Verify the existing display-owned message actions in project and global chat with injected clipboard and player callbacks. Check narrow and wide controls, pending generation, stale selection and return from information. Keep device audio and physical clipboard evidence separate.

PR-17 requires Back from Message information to restore the selected bubble. The current global check asserts only the draft and session. Verify both scopes with the original identity, scroll and controller selection, including duplicate turn IDs across different threads. Separate information state across the tabs and clear stale return targets.

[Message information return](../../journal/2026-12-25.md#message-information-return) adds the PR-09 bubble and playback requirements and PR-17 copy, information and playback records. This brings the detailed inventory to 162 of 309. Both scope checks used injected display callbacks. Keep the hardware, active generation and cross-device acceptance checks distinct.

[Packaged 0.2.93](../../journal/2026-12-25.md#0293-delivery-and-packaged-message-controls) exposed two PR-17 gaps. Keep a selected message across further rebuilds of that conversation only and wrap details within the actual panel. Repeat the paired history check on the delivered binaries.

PR-17 send and draft under the existing V20 and Stage 0.5 workspace recovery checks. Verify the owner acknowledgement clears only submitted composer state. Cover a changed draft before the reply, retained retry after interruption and revocation of protected run details for both supported project posting routes.

[Delayed project acknowledgement](../../journal/2026-12-25.md#delayed-project-acknowledgement) and [second redraw](../../journal/2026-12-25.md#second-redraw-after-message-details) cover PR-17 draft, send, newline and information checks. The individual inventory now covers 165 of 309 surfaces. Keep physical acceptance separate.

M0 V20, PR-07 and PR-17. [Packaged 0.2.94](../../journal/2026-12-25.md#packaged-display-with-overlapping-session-ids) confirms the details fixes but reproduced unsent text loss after navigating through the project index. Bind unsent content to the open project and thread. Preserve an unposted conversation through history and protect attachments on denial. Exercise history, commands, removal, lock and stale selection. Keep drafts display-local without durable writes or automatic submission.

[Draft navigation](../../journal/2026-12-25.md#project-draft-navigation) covers the display checks for PR-07 index, paging and creation. General, rename and fork now have separate acceptance criteria. The inventory has 171 of 309 individual records. Paired packaged replay remains separate.

M0 V20 and Stage 0.5, PR-07 and PR-17. Verify that delayed history row, creation, rename and paging selections cannot transfer to another project or session. Check a replaced cursor and a failed or denied read against the displayed history and the command directory. Keep existing workspace routes, ownership and authentication unchanged.

M0 V20 AG-01 and AG-02, shared PR-17 draft and new session controls, Stage 0.5. The 0.2.95 packaged display lost an unsubmitted global prompt when New session opened a different draft. Preserve unsent global text across session navigation within the active display. Keep draft rows out of persisted headers, guard delayed input, discard on personal identity changes and test explicit submission and history refresh.

[Packaged project history](../../journal/2026-12-25.md#packaged-project-history-on-0295) exercised both pages, draft return, rename and fork. [Delayed selections](../../journal/2026-12-25.md#delayed-project-history-selection) and [unsent planning history](../../journal/2026-12-25.md#unsent-planning-history) cover the new fixture results. PR-17 now includes history, new and rename. The inventory has 174 of 309 individual records. Keep M0, M1 and physical work open.

M0 V04, V14 and A05 in Phase 10. Exercise restore of a private database before and after a synthetic membership withdrawal. Keep it offline, apply the signed change to the older copy, then retry stale proposals and registration after reopen. Verify the pin, receipt and filtered roster. Use only disposable fixture members. The Stage 0.8 gate and all production boundaries stay in place.

[V04 offline membership markers](../../journal/2026-12-25.md#v04-offline-membership-markers) passed with an explicit signed update after restoring an older copy. Automatic recovery before serving still needs verification.

M0 V20 PR-11–14, A05 and Stage 0.5. Exercise delayed confirmation after the selected file, revision, branch or checkout changes. Require separate rendered confirmation after the first click for deletion, draft discard, branch switch, saved-file conflict resolution and cancellation of dirty edits. Use inert recorders only. Preserve existing operation names and owner checks.

V19–20 action parity for those confirmations. Reuse the active page controls for review by command, focus only and never dispatch a file or branch operation from a navigation result. Check removal from the catalog on a changed target.

[Packaged planning recovery](../../journal/2026-12-25.md#packaged-planning-drafts-on-0296) and [confirmation checks](../../journal/2026-12-25.md#workspace-confirmation-before-redraw) cover desktop draft return and five focused review actions. PR-12 and the relevant file and Git confirmations bring individual coverage to 183 of 309 records.

[V20 packaged workspace confirmations](../../journal/2026-12-25.md#packaged-workspace-confirmations-on-0297) verified review and cancellation, staging, a local commit and branch selection. The inventory reaches 190 of 309 records. PR-14 detail omitted changed paths. Preserve the selected commit, surface a bounded per-path summary against the first parent and handle the initial commit, unavailable history and cancellation. Use only the owner's repository objects and keep file bytes out of the report. This is M0 V20 and Stage 0.5 workspace parity under the existing History operation.

Check PR-14 history and branch row parity through V19 action discovery. Resolve full commit IDs and branch names against the current local page before opening detail. Leave checkout changes behind the existing explicit review and confirmation.

[Git history recovery](../../journal/2026-12-25.md#git-history-and-selected-commit-recovery) passed runtime and in-memory checks for PR-14 detail. [Packaged commit detail](../../journal/2026-12-25.md#packaged-commit-detail-on-0298) verified the full commit ID, author, message and one added path with two other files left unstaged. A successful path summary does not qualify other Git operations.

PR-11 directory and file controls now have individual records. Total 195 of 309. Check platform-specific storage and physical controls separately.

M0, V20 and Stage 0.5 · [Delayed chat settings](../../journal/2026-12-25.md#delayed-chat-settings) covers PR-09 and PR-18 at two widths. Keep physical permission changes and terminal handoff open.

V02, V14 and V15 · [Offline snapshot and display recovery](../../journal/2026-12-25.md#paired-linux-upgrade-across-80-releases) retained synthetic session data and identities in both display directions. Test rendered history against the older service separately.

M4–M5 and V20 · [Mixed rendered history](../../journal/2026-12-25.md#rendered-0299-client-with-0219-service) recovered separate drafts in Global and Project against the older daemon. Verify interactive hardware separately.

M0, M6, V11–12 · BO-02 through BO-04 trace the current installer and identity boundaries and separate pending shared wizard screens. [Provider interruption](../../journal/2026-12-25.md#first-run-provider-interruption-on-0299) verified a matching retry after a metadata error and voluntary drain of a synthetic Linux worker.

### M0 · V19 and V22 display and register checks

Require a unique 28-field record for every declared child in the migration inventory. Keep unimplemented and untested paths visibly open. The packaged Comrades preview on Linux clipped the mock reply placeholder at 1280 pixels. Reproduce at compact and desktop widths, check each roster entry, and use the available card width without changing input routes or introducing message delivery. Check the development-only qualifier for the existing Diagnostics verification guidance. Preserve the Settings and Comrades destinations in the README and ROADMAP M0 baseline.

[Inventory and packaged controls](../../journal/2026-12-25.md#m0-register-and-packaged-controls) cover all 309 declarations. The [preview sizing correction](../../journal/2026-12-25.md#reply-field-and-diagnostics) checks each conversation at two widths. The M0 measurement and hardware criteria remain open.

M0, V02, V19 and V22 · [Six fresh service runs](../../journal/2026-12-25.md#m0-and-v02--empty-service-on-02100) met the local read budget. [Packaged preview and diagnostics](../../journal/2026-12-25.md#packaged-preview-on-02100) passed on isolated Linux. Connected measurements and platform coverage remain open.

V04 and V14 · [Published database restore across versions](../../journal/2026-12-25.md#v14--published-database-restore-across-versions) recovered committed WAL records from both Linux versions, rejected stale replacement after newer writes and protected an active service. A restored owner still needs current membership evidence before serving.

M0, V01, V02 and V06 · [Connected idle](../../journal/2026-12-25.md#physical-project-pool-handoffs-on-02100) and [post-display lock](../../journal/2026-12-25.md#locked-service-after-a-personal-queue-review) show separate service and mobile costs. [Two GUI receipts](../../journal/2026-12-25.md#relay-renewal-and-second-console-on-02100) covered completed and cancelled project requests. Repeat from an empty cache and verify power and recovery with stale physical endpoints.

V02/V03 and V20, Phase 11C and Stage 0.4–0.5 · Follow the terminal plan to preserve typed temporary errors across the attached Linux client. Test through the private socket with separate authorization and route failures in both scopes.

[Attached screen recovery](../../journal/2026-12-25.md#attached-terminal-screen-recovery) passed both race cases with disposable shells. The administrator lost Project access on registration removal and Global access on host-account withdrawal. Physical recovery remains open.

[0.2.102](../../journal/2026-12-25.md#02102-delivery) passed the mixed 0.2.19 display and service checks.

Stage 0.4–0.8 · [Pixel Project recovery](../../journal/2026-12-25.md#physical-project-shell-and-approval-on-02102) passed on the current Android package through two 0.2.19 bridges. The private Linux transport checks use isolated daemons.

Stage 0.4–0.8 · [Six-minute idle check](../../journal/2026-12-25.md#six-minute-foreground-sample-on-02102) measured foreground Android and both bridges over six minutes. Keep rendering, energy and transport attribution separate.

Stage 0.4–0.8 · [Six-minute Files watch](../../journal/2026-12-25.md#six-minute-files-watch-on-02102) covered 180 owner changes, a second directory page and automatic removal. Process totals include rendering. Concurrent client load and model transfer remain separate.

Stage 0.2–0.8 · [Two physical Files observers](../../journal/2026-12-25.md#two-physical-files-observers-and-withdrawal-on-02102) verified recovery in a fresh display on the existing desktop service. [Physical inventory outage](../../journal/2026-12-25.md#physical-inventory-outage-on-02102) covered loss and return of both transit services.

Phase 13 and Stage 0.5–0.8 · [Four physical hash pools](../../journal/2026-12-25.md#four-physical-hash-pools-and-replica-recovery-on-02102) verified eight tasks on two independent consoles, alternate retrieval in both directions and 24 matching transitions after a new desktop session. [Live enrollment](../../journal/2026-12-26.md#physical-executor-assignment-scope) showed no assigned direct executor on any of the three workers. Physical role changes and independent inference counts remain open.

M0, V06 and V17 · [Locked 0.2.104 Pixel](../../journal/2026-12-25.md#locked-pixel-and-project-pool-evidence-limits) averaged 0.80% of one core over 598 seconds. [Physical discovery](../../journal/2026-12-25.md#physical-discovery-on-overlapping-interfaces) distinguished same-subnet ambiguity from wrong-interface replies. No battery discharge or endpoint movement was measured.

M4–M5, V14 · [Global outbox recovery](../../journal/2026-12-25.md#reconnected-global-terminal-results-and-renames) exercised a restored transcript without the originating send record. Replaying the queued operations after reconnect preserved the revision. The test uses the runtime and worker API. Display and physical access evidence remain separate.

M7 · V13–15 · [Cross-version terminal recovery](../../journal/2026-12-25.md#v1315--cross-version-terminal-callback-recovery) proved both mixed display pairings for 0.2.19 and 0.2.24 with 0.2.104, including a persistent outbox and offline backup rehearsals. The signed downgrade was refused. Starting 0.2.19 manually on a newer completed callback changed success to timeout in isolation. Keep forward repair and check record compatibility separately from schema.

[0.2.105 delivery](../../journal/2026-12-25.md#02105-delivery) · M4 and M7 · Verified pending Global outbox continuity through both mixed display pairings, five offline restore rehearsals and two history widths.

M7 · V13–14 · [Four interruption points](../../journal/2026-12-25.md#interrupted-linux-selection-with-a-newer-acknowledgement) passed with unchanged state, a later acknowledgement and a committed WAL. Offline selection remains separate from live health and power loss.

M1 and M7 · V13 · [Release history and staging recovery](../../journal/2026-12-25.md#signed-linux-release-history-and-lost-staging) verified 105 signed catalogs and 420 Linux files. Four missing-generation recoveries required the original transaction ID. Keep legacy trust distribution, independent review and physical power loss open.

V05 and V15 · [Mixed Linux upgrade and recovery](../../journal/2026-12-25.md#packaged-loopback-withdrawal-and-recovery) proved managed loopback continuity and credential expiry across the 0.2.105 to 0.2.106 change. [Physical qualification](../../journal/2026-12-25.md#02106-delivery) restarted only trashcan0.

M5 and V06 · Exercise fresh Projects, inventory and queue status over a cold locked personal relay after a worker IP move in isolated namespaces. Retain the approved physical migration and locked hardware checks as distinct gates.

[Cold locked relay](../../journal/2026-12-25.md#cold-locked-relay-after-a-worker-ip-change) · V06 passed with a fresh console, synthetic resolution and an isolated locked desktop. Physical migration remains open.

M0, M4 and V02 · Audit GUI service assertions through local variables in addition to RuntimeInfo. Compare the named and inline dependencies to the attached personal and display-only clients, including optional directory, catalog and planning readers. Keep this declaration check separate from rendering.

[Attached GUI method coverage](../../journal/2026-12-25.md#attached-gui-method-coverage) · Nine previously missed client reads are now checked. Display and enrollment expose only their listed methods. Retain M0 platform and M4 live recovery gates.

M5 and V06 · [0.2.107 delivery](../../journal/2026-12-25.md#02107-delivery) verified five packaged handbooks and the Pixel locked route. The installed Steam Machine service still predates the change.

M5, M7, V06 and V15 · The owner approved a checkpoint and a brief Steam Machine interruption for the signed 0.2.107 GUI and daemon. The existing user service points to regular files in ~/.local/bin. Preserve the unit, original selection layout, system credential, node, permissions and network grants. Check backup connectivity, idle state, both catalogs and space. Require an independently verified offline checkpoint before replacing the pair and adjacent catalog. Compare service readiness and identity on return. Keep data recovery separate from software rollback.

M5, M7 and V15 · [Steam Machine relay upgrade](../../journal/2026-12-25.md#steam-machine-relay-upgrade-to-02107) verified offline recovery and the signed 0.2.19 to 0.2.107 pair in the installed standalone layout. Keep the managed updater, power failure and external credential recovery cases distinct.

M0, V02 and V06 · [Populated installation](../../journal/2026-12-25.md#locked-relay-measurements-on-02107) answered 300 authenticated status reads after upgrade. This baseline includes process startup on each call and excludes live work.

V06 and V21 · [Physical Pixel relay reads](../../journal/2026-12-25.md#pixel-authenticated-reads-through-steam-machine-on-02107) showed Via 1 for every worker. [Both decision displays](../../journal/2026-12-25.md#decision-tables-on-pixel-and-desktop-02107) agreed after upgrading the Steam Machine service.

M0, V17 and V21 · [Pixel frame pacing](../../journal/2026-12-25.md#pixel-frame-pacing-on-02107) measured connected idle, touch activity and quiet recovery on the installed release. Keep charging and battery-only observations separate.

Phase 12 · Stage 0.5 and 0.7 · V09 and V21 · [Physical transfer restart and cancellation](../../journal/2026-12-25.md#physical-transfer-restart-and-cancellation-on-02107) passed across Pixel and attached Steam Machine on 0.2.107. Both observed the V100 interruption, retry and cancellation without manual refresh. Four durable records agreed. Delayed replies were tested in isolation.

M0 · [Baseline process and storage inventory](../../docs/verification/migration-baseline.md#baseline-process-and-storage-inventory) records the published tree, entry points, helper writes, credentials and platform boundaries. This closes the first inventory item only. Complete runtime traces, V01–23 budgets and M1 decisions separately.

M1 · [Linux contract in use](../../docs/architecture/daemon-client.md#linux-contract-in-use) reconciles local framing and lease bounds, the schema and release floor, device-only transit and the existing family matrix. Preserve the separate legacy trust, encrypted-home and platform qualification gates.

Stage 0.4–0.7 · Phase 11C and V20 · [Global shell handoff](../../journal/2026-12-25.md#global-shell-handoff-on-02107) complements [Project approval](../../journal/2026-12-25.md#physical-project-shell-and-approval-on-02102). On the Pixel one pending approval crossed to Chromebase and produced one matching command receipt in each scope. Temporary Global access was revoked, denial observed, and the disposable project removed. Global clipboard on a live Pixel shell remains unverified.

[0.2.108 delivery](../../journal/2026-12-25.md#02108-delivery) verified authenticated main and Pixel Projects. The trashcan0 restart preserved worker state and all four copies of the V100 cancellation.

M0 and V20–21 · [Current surface evidence](../../journal/2026-12-25.md#current-surface-evidence-on-02108) updates PR-10.approve, AG-02.terminal, CL-12.decision and CL-14.recording. Field 28 distinguishes installed, simulated and pending checks.

M0 and V21 · Trace the two Rename destinations exposed by the device action provider. Check a local hostname save with failed cluster publication, retry against the selected policy owner, stale review refusal and durable receipt counts in a private routed fixture. Map Settings and Cluster route declarations to the surface register. Keep rendered comparisons separate.

[M0 rename recovery and route coverage](../../journal/2026-12-25.md#m0-rename-recovery-and-route-coverage) · V21. The 311 records include separate local and policy rename paths. A distinct partial result survives a worker outage through both the direct runtime and Linux display in isolated tests. Compare rendered recovery, denial during review and physical input separately.

M4–M5, V03 and V20 · Verify attached Global history across a 32-header page boundary, loss of the sole relay, an owner change while disconnected and a replacement display lease through a second relay. Check cached and live reads separately and reject reuse of the old display.

[Attached history in both relay directions](../../journal/2026-12-25.md#attached-history-in-both-relay-directions) passed three times under race detection with 33 to 35 owner sessions. The selected draft and physical history still need comparison on hardware.

M0, V21 and Stage 0.4–0.7 · Exercise both rename pages through the rendered Cluster navigation stack. Check the partial local result, draft retention, role withdrawal during review and refusal of a delayed Save button at phone and desktop widths. Keep all actions on inert controls.

[Rendered rename and readmission](../../journal/2026-12-25.md#rendered-rename-and-readmission) · V21 and Stage 0.4–0.7. Both widths dropped the two worker-scoped forms on demotion. Direct and attached clients rejected previously opened worker rename commands after a new sync. Physical input and administration remain open.

M4–M5 and V09 · [Linux inventory contact after withdrawal](../../journal/2026-12-26.md#linux-inventory-contact-after-withdrawal) checks negotiation, stored progress, denial and readmission on direct and attached displays. Verify the released pair separately.

[0.2.110 delivery](../../journal/2026-12-26.md#02110-delivery) verified the contact fix on authenticated main and preserved worker records. [Released Linux attachment](../../journal/2026-12-26.md#released-linux-attachment) passed two setup-only cycles. Personal contact reporting passed in fixtures. Physical role withdrawal remains open.

V04, V14 and Stage 0.6 · [Partial history across three worker versions](../../journal/2026-12-26.md#mixed-versions-with-a-partial-queue-read) retained denial across process replacement and recovered each signed result check after regrant. Apply the history policy only after updating older workers. These were disposable upgrades.

V07, V17 and Stage 0.2 · [Repeated Pixel discovery](../../journal/2026-12-26.md#pixel-discovery-across-repeated-background-transitions) withdrew the listener on Home and reopened it on six returns with the same process. The foreground and background controls used a locked personal identity.

V07, V17 and Stage 0.2 · [Pixel screen sleep and locked wake](../../journal/2026-12-26.md#pixel-screen-sleep-and-locked-wake) removed discovery at both Dozing samples and kept it closed behind Android’s lock screen. Verify foreground recovery separately.

M0, V07 and V17–21 · [Pixel baseline follow-up](../../docs/ui/pixel-baseline.md#follow-up-on-the-upgraded-pixel-4a) maps the original Projects, Cluster and Settings observations to subsequent physical checks. It separates registration changes from role changes and retains the fresh-install and post-unlock cases.

### V04 and V14 · SQLite recovery destination

- [x] ROADMAP Phase 8 backup and restore, daemon M7 and Stage 0.6 receipt recovery. A previously absent database can still have a prior transaction journal beside it. The released restore applied an unrelated committed WAL over a verified snapshot. Both backup and restore removed pre-existing rollback journals. Refuse destinations with a WAL, shared-memory file or rollback journal before SQLite opens them. Preserve every existing file, source digest and exclusive destination creation. Exercise released binaries, a real committed WAL, clean recovery, collisions and database checks. Update the database procedure and operator instructions. No changes to deployed data, schema or trust.

### V04 and Stage 0.4–0.6 · Return from an older membership snapshot

- [x] Restore one offline queue owner from before a peer withdrawal. Retain its original keys and shut down the original copy first. Check whether the production participation watcher learns the signed removal from the surviving worker without a client or manual replay, filters the old roster and retains the marker after reopening. Limit this check to private fixtures. Distinguish watcher recovery from a startup barrier.

- [x] V04 and Stage 0.6. Exercise a queued local job before the watcher runs. Check isolation, a signed disagreement, one execution after convergence and no second execution on reopen.

V04, V14 and Stage 0.4–0.6 · [Restored queue owner](../../journal/2026-12-26.md#stale-queue-owner-before-its-first-dispatch) learned a signed removal automatically and delayed queued local work until agreement. Other requests before reconciliation remain open. [SQLite recovery destinations](../../journal/2026-12-26.md#sqlite-recovery-files-at-an-otherwise-empty-destination) refused orphan recovery files in fixtures. [Both Linux candidates](../../journal/2026-12-26.md#02114-candidate-and-locked-projects-screen) passed all collision and cross-version checks. The later [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed Projects and publication.

- [x] Phase 10, V04 and Stage 0.6. Restore a queued replica from before a pause after the owner has finished locally. Verify the signed rejoin requires a reachable ledger, survives interruption and recovers the original receipt before activation without another provider start. Use isolated stores only.

V04 and Stage 0.6 · [Signed rejoin after restore](../../journal/2026-12-26.md#restored-replica-with-an-interrupted-signed-rejoin) refused early activation across restart and recovered the original completion before readmission in isolation.

M2–M3 and V01–03 · [Mixed Linux owner replacement](../../journal/2026-12-26.md#mixed-versions-during-desktop-owner-replacement) passed 36 concurrent status, exclusion and setup checks across two abrupt exits in isolation. The [complete candidate handbook](../../journal/2026-12-26.md#complete-candidate-handbook) matched all five binaries.

### M2 and M4 · V03 placement after a second display writes

- [x] ROADMAP universal daemon M2/M4, A04 and V03. Two attached Linux candidate windows twice left the second unable to save a later deliberate resize, even after closing the first. In internal/adapters/gui/window_state.go, settle a conflicting geometry write by rereading the current revision and dropping the superseded placement. Leave the owner's winning state untouched. Save only a subsequent change. Exercise delayed saves, reread failure, shutdown and two actual attached displays. Keep the daemon, public wire, action catalog and controls unchanged. Document in the GUI guide, private attachment procedure and journal.

[Attached placement recovery](../../journal/2026-12-26.md#placement-rebuild-and-second-pixel-check) preserved the winning edit, accepted a later resize and restored it after restart on native amd64 and emulated ARM64. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed on the Pixel and trashcan0.

V03 · [Pending resize across mixed-version owner loss](../../journal/2026-12-26.md#pending-resize-across-mixed-version-owner-loss) recovered on the still-open client after replacing a disposable 0.2.113 daemon with the candidate.

V04 · [Denied readers after restart](../../journal/2026-12-26.md#denied-readers-after-restart) passed on two isolated consoles through both APIs. A fresh signed view restored access on a reopened reader. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed.

V04, V14 and Stage 0.6 · [Restored local grant](../../journal/2026-12-26.md#restored-local-grant-before-provider-start) waited for membership agreement and ran once. A removed owner made zero provider calls across two starts. Both checks used disposable workers. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed.

Stage 0.4–0.6, V04 and V14 · [Reader ahead of the owner](../../journal/2026-12-26.md#a-console-ahead-of-its-restored-queue-owner) reproduced a false denial and loss of cancellation history after an isolated rollback. Conflict, unavailable storage and genuine denial now have separate checks. [Packaged Linux checks](../../journal/2026-12-26.md#packaged-queue-recovery-and-membership-failures) passed on native amd64 and emulated ARM64, including two devices and three independent storage faults. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed on the Pixel and trashcan0.

M0 and V01–02 · [Two relay states and local owner recovery](../../journal/2026-12-26.md#two-installed-relay-states-and-local-owner-recovery) checked installed Linux status with and without the device key available. Both stayed below the 50 ms p95 budget. Both amd64 clients met the budget against both owners in isolation. Three-client stale locator recovery passed across three abrupt exits in a disposable installation. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed. Physical key recovery and installation on the two desktop relays remain open.

M0 and V01–02 · [Two status readers on each unlocked relay](../../journal/2026-12-26.md#two-status-readers-on-each-unlocked-relay) met the local p95 budget. [Surface test execution on 0.2.116](../../journal/2026-12-26.md#surface-test-execution-on-02116) covers the named tests for V19–22. Keep PR-02.private, method traces and physical interactions open.

Stage 0.2 and 0.4 · V05–07 · [Chromebase LAN listener recovery](../../journal/2026-12-26.md#chromebase-lan-listener-recovery) retained the overlay listener through two physical carrier losses. The LAN listener returned on the original address. A worker endpoint change and in-flight recovery require separate evidence.

M0, M3 and V01–04 · Verify legacy worker startup against immediate signed policy and queue requests. Keep managed and legacy update ownership separate. Test the discovery helper with configured networks and check the published package with fresh disposable stores.

V02, V03 and V10 · [Attached history and terminal checks](../../journal/2026-12-26.md#terminal-watch-correction-and-live-shell-proof) passed two shuffled race rounds. [Natural expiry with a running Project shell](../../journal/2026-12-26.md#natural-expiry-with-a-running-project-shell) covered worker credential expiry separately from display timeout.

M0, M3 and V01–04 · [0.2.118 startup recovery](../../journal/2026-12-26.md#02118-delivery) passed all 64 fast admissions in fresh roots and refused startup when the update flag write failed. The post-recovery login used the same identity.

M0 · V08–V09 · [Interrupted chat turns](../../journal/2026-12-26.md#interrupted-chat-turns-on-02118) recovered through two successive owner crashes in both scopes. [Native provider capacity](../../journal/2026-12-26.md#native-provider-capacity-after-staging) passed in isolation on trashcan0. Physical worker reboot with pending obligations and placement on additional hosts remain open.

Phase 11C, Stage 0.5 and V03 · [Overlapping saves](../../journal/2026-12-26.md#overlapping-save-replies-with-identical-text) preserved the newer operation in runtime and attached Linux tests. Android verified the database predicate separately. Physical phone reply loss remains open.

V04, V06 and V17 · [Native Android mesh checks](../../journal/2026-12-26.md#native-android-mesh-services-and-topology) covered routed reads, endpoint refresh, two-console Global history and original voter recovery with loopback roles on the Pixel. This leaves the live physical endpoint and Android activity checks open.

M1, V03 and V14 · [Restored editor and owner stores](../../journal/2026-12-27.md#save-receipt-lifetime-after-restore) verified the documented [receipt boundary](../../docs/database.md#remote-save-recovery) in isolation. [Android callback restart](../../journal/2026-12-27.md#android-callback-and-binding-recovery) passed twice.

M0 · V09 and V10 · [R720 hardware and provider check](../../journal/2026-12-27.md#r720-hardware-and-provider-check) confirmed GPU placement on a second host. [Scheduled task recovery](../../journal/2026-12-27.md#scheduled-task-acceptance-dependency) depends on the separate Phase 15 trigger workflow. Manual run recovery does not close that row.

V04, V08 and V14 · [0.2.123 delivery](../../journal/2026-12-27.md#02123-delivery-and-worker-continuity) preserved the three worker histories after trashcan0 restarted. Both R720s passed isolated smoke checks only. [Owner rollback](../../journal/2026-12-27.md#owner-rollback-after-delivery) passed on temporary stores.

V03, V04 and V20 · [Display controls and consent](../../journal/2026-12-27.md#attached-controls-and-display-lifetime) passed seven cases on both Linux hosts and natural 30-minute expiry on Steam Machine. Both used isolated display owners.

V04, V08 and V14 · [0.2.124 worker continuity](../../journal/2026-12-27.md#02124-delivery-and-android-status-controls) preserved the existing receipts and grants. The older R720s passed both isolated executor cases and candidate startup only.

V01 and V04 · Verified mixed desktop versions, ARM64 terminal interoperability under QEMU and unchanged production worker aggregates. [0.2.125 qualification](../../journal/2026-12-27.md#02125-delivery-and-desktop-continuity)

V03 and V07 · [Lost workspace replies](../../journal/2026-12-27.md#lost-workspace-replies-on-three-devices) passed in the routed Android runtime and on three physical devices over private USB and SSH sockets. Keep the installed editor and automatic physical relay checks separate.

M0 · V20 · PR-01 through PR-03. Separate anonymous and saved-account results for the designated worker fixture. Verify public cloning with the keyring locked and retain the login prerequisite for authenticated access.

[Public clone with a locked worker keyring](../../journal/2026-12-27.md#public-clone-with-a-locked-worker-keyring) passed on trashcan0. Saved-account verification still needs an authenticated worker login.

M5 and M7 · [0.2.127 restart and version changes](../../journal/2026-12-27.md#02127-delivery-and-counted-package-restarts) preserved single dispatch through completed and interrupted submissions on disposable stores. Old workers cannot supply retrospective transport events.

### M1 and M7 · V14 · Migration order at startup and restore

ROADMAP M1 storage and compatibility, M7 recoverable upgrades and README offline backup recovery. The 0.2.127 packaged worker started against a synthetic schema 44 and replayed a missing migration 19 beneath version 43. A renamed entry left a rejected restore occupying the destination. Verify the complete ordered migration history before applying any pending SQL and when restoring a disposable copy. Exercise all supported backup versions, unchanged valid histories, failures without replay, recovery cleanup and installed database compatibility. Preserve existing migration SQL and backup formats.

[Migration history tests](../../journal/2026-12-27.md#refusing-an-incomplete-migration-history) reproduced silent replay on 0.2.127 and passed with all 41 supported synthetic snapshots under Linux race detection and twice in Android shell. Read-only catalog comparison passed on all five Linux installations. Recheck the packaged daemon against the five signed releases.

M1, M7, V14 · [Published migration replay](../../journal/2026-12-27.md#02128-delivery-and-historical-snapshot-replay) passed the invalid history controls on Linux amd64 and emulated arm64. All 128 signed Linux amd64 releases round-tripped their synthetic stores through 0.2.128. Distributed rollback still requires independent verification.

V08, V14 and V15 · [R720 recovery with four queue states](../../journal/2026-12-27.md#r720-recovery-with-four-queue-states) passed on both actual hosts using private workers and synthetic jobs, including a stopped job across replacement. Continue to require the coordinated production upgrade and quorum checks.

M5 and M7, V15 · [Active transit deferral](../../journal/2026-12-27.md#voluntary-shutdown-with-a-live-relay-stream) covers managed and legacy preparation. A failed voter agreement restored forwarding. This addresses active traffic, with idle alternate-path checks and live coordinated deployment still required.

V15 · [0.2.129 delivery](../../journal/2026-12-27.md#02129-delivery-and-isolated-worker-recovery) passed with queue continuity and both isolated R720 rehearsals. The Pixel reached Steam Machine while Chromebase was unavailable. The live relay pair and R720s remain on earlier versions. Keep the physical gate open.

V08, V14 and V15 · [Relay binary compatibility and executor readmission](../../journal/2026-12-27.md#relay-binary-compatibility-and-executor-readmission) covered both installed desktop predecessors, two-way status, clean shutdown and a synthetic store across replacement and reversal. Distributed recovery remains open.

M0 V04 and V06 · [Cached capacity after directory withdrawal](../../journal/2026-12-27.md#cached-capacity-after-directory-withdrawal) verified attached policy changes on Chromebase and filtering a broader hardware response from an older daemon. Tests used disposable state.

V03, V10 and V20 · [Chromebase display history and terminal sandbox](../../journal/2026-12-27.md#chromebase-display-history-and-terminal-sandbox) passed seven isolated checks with the systemd user bus, including paged selection, draft recovery and both terminal scopes. Keep the live editor and Pixel keyboard checks separate.

M0 V19–V22 · [Surface test execution on 0.2.132](../../journal/2026-12-27.md#surface-test-execution-on-02132) verified 310 of 311 records by named tests. Only PR-02.private still lacks its worker login. Run inventory captures in separate processes.

M1, M7 and V14 · [Schema 43 cross-architecture recovery](../../journal/2026-12-27.md#schema-43-cross-architecture-recovery) reconciled the [70-table recovery inventory](../../docs/database.md#schema-43-recovery-inventory) with the released GUI and daemon stores. All 24 private restores matched across architectures, including eight with placeholders in every table. Keep semantic recovery and method checks open.

### M0 and M1 · Linux method coverage after 0.2.132

ROADMAP daemon transition, V02–V03, Stage 0.4–0.5. Match the Linux local API catalog to dispatcher entries. Measure which handlers execute, then check missing methods with two scopes on the real private socket. Use disposable settings and synthetic service responses where real requests would require a native dialog, provider, personal account, network change or remote side effect. Verify approval, field forwarding, wrong-user refusal and stale leases. Keep handler coverage distinct from platform and production qualification.

- [x] [Linux private method coverage](../../journal/2026-12-27.md#linux-private-method-coverage-on-02132) matched the 53-operation catalog and exercised all 52 dispatch sites with private fixtures. All 119 adapter functions ran. Native effects and complete failure parity remain open.

Stage 0.4–0.8 · M1 and M5 · [0.2.133 delivery and relay controls](../../journal/2026-12-27.md#02133-delivery-and-relay-controls) verified the published artifacts, Pixel installation and preserved worker state. Production Linux displays remain on earlier versions.

Phase 11C, M2 and V03 · [Local save recovery after two database reopens](../../journal/2026-12-27.md#local-save-recovery-after-two-database-reopens) verified interruption, conflict and later edits on Linux and Android with disposable data. Installed editor recovery remains open.

Phase 11C, M2 and V03 · [Lost response between the daemon and editor](../../journal/2026-12-27.md#lost-response-between-the-daemon-and-editor) reproduced a new operation ID on retry. Repeated display and socket tests passed after preserving the ID for an explicit retry of an unchanged edit. Check the installed editor separately.

Stage 0.5–0.8 · V03 and V20 · [0.2.134 delivery and worker continuity](../../journal/2026-12-27.md#02134-delivery-and-worker-continuity) verified the release, Pixel local Projects, both relay listeners and three worker histories. Installed authenticated displays remain a separate check.

M2–M4, V03 and V15 · [Display placement across three published versions](../../journal/2026-12-27.md#display-placement-across-three-published-versions) verified five successful current-display combinations and four older-display failures. Include the client in any approved bridge upgrade.

M0, Phase 12, V09 and V21 · [Loaded windows and physical memory on both R720s](../../journal/2026-12-27.md#loaded-windows-and-physical-memory-on-both-r720s), [Six placement checks on trashcan0](../../journal/2026-12-27.md#six-placement-checks-on-trashcan0), [Remaining decision tags and larger text windows on trashcan0](../../journal/2026-12-27.md#remaining-decision-tags-and-larger-text-windows-on-trashcan0) and [Qwen4 at the architecture limit on both R720s](../../journal/2026-12-27.md#qwen4-at-the-architecture-limit-on-both-r720s) distinguish allocation from inference results. All tested text windows responded. Clef failed on two hosts. Clef-2 and Nemotron were incompatible with the tested runner. The 125B tag remains untested for placement on three hosts.

M0–M3 and V09 · [Native ARM64 daemon on Xavier](../../journal/2026-12-27.md#native-arm64-daemon-on-xavier) passed two private restarts. Xavier and OrangePi6Plus are reachable but neither has a verified Apparat enrollment. The ARM64 GUI requires a newer C library than Xavier provides. OrangePi6Plus remains reserved for operator tests.

Stage 0.2–0.4, V05–07 · [Intermittent Chromebase gateway and VPN reachability](../../journal/2026-12-27.md#intermittent-chromebase-gateway-and-vpn-reachability) affected LAN and VPN while the daemon remained active. Reconfirm listener and path health independently before the next physical test.

M0 V02 · [Missing and incorrect Linux keyring entries](../../journal/2026-12-27.md#missing-and-incorrect-linux-keyring-entries) exercised the actual Linux Secret Service with a disposable desktop. V05–07 · [Worker sign-in lost after relay acknowledgement](../../journal/2026-12-27.md#worker-sign-in-lost-after-relay-acknowledgement) verified recovery on the next login in isolation.

M0 V02 · [Linux device recovery after losing the system credential](../../journal/2026-12-27.md#linux-device-recovery-after-losing-the-system-credential) verified GTK backup, rejection, restore and device-only restart. V05–07 · [0.2.135 delivery and relay controls](../../journal/2026-12-27.md#02135-delivery-and-relay-controls) confirmed the signed packages and retained worker data.

Phase 10 · V02 · [Personal backup between Steam Machine and Chromebase](../../journal/2026-12-27.md#personal-backup-between-steam-machine-and-chromebase) and [Lost Linux personal unlock entry](../../journal/2026-12-27.md#lost-linux-personal-unlock-entry) verified approved attachment and relock on 0.2.135. Keep Android Keystore and live user recovery separate.

Stage 0.4–0.5 · V04 and V09 · [Model setup after rapid administrator readmission](../../journal/2026-12-27.md#model-setup-after-rapid-administrator-readmission) verified device-specific cancellation and Linux attached admission. Keep live administrator testing separate.

M0 V04, V09 and V15 · [0.2.136 delivery and preserved worker state](../../journal/2026-12-27.md#02136-delivery-and-preserved-worker-state) and [Two observers after rapid permission changes](../../journal/2026-12-27.md#two-observers-after-rapid-permission-changes-on-02136) verified restart and observer agreement with the installed destination executable in an isolated root.

[Two physical project owners](../../journal/2026-12-27.md#two-physical-project-owners-on-02136) on 0.2.136. V20 covered attached Linux Projects and Files with alternating availability. Android and the other child surfaces remain open.

[0.2.137 delivery and two-owner recovery](../../journal/2026-12-27.md#02137-delivery-and-two-owner-recovery). V20 verified display release and reattachment, two owner pins and save recovery on the attached Linux client.

[0.2.138 delivery and retained terminal output](../../journal/2026-12-27.md#02138-delivery-and-retained-terminal-output). V20 verified attached Linux Project terminal reads and recovery with two worker restarts.

V04 and V14 · [Client submissions before voter reconciliation](../../journal/2026-12-27.md#client-submissions-before-voter-reconciliation) passed on the Pixel 4a, Chromebase and Steam Machine. Each used generated workers. The active voter completed once after agreement and the withdrawn voter never started. Live provider counts remain separate.

Stage 0.4 and 0.6, V04/V14 · [Restored voter over pinned HTTPS](../../journal/2026-12-27.md#restored-voter-over-pinned-https) passed on the same three devices. Direct submit, relay retry and direct result used independent test networks and fresh listeners. Locked relay and wrong device checks failed closed.

Stage 0.6 and V08 · [Installed model under controlled relay interruption](../../journal/2026-12-27.md#installed-model-under-controlled-relay-interruption) verified one native request each for Global and Project completion and Stop on the P40. Relay loss and worker address changes used isolated fixtures. Production counts remain open.

V04 and V08 · [Five separate queue hosts in both directions](../../journal/2026-12-27.md#five-separate-queue-hosts-in-both-directions). All three workers agreed after loss of fixture transit, duplicate admission and repeated Stop. Physical reboot with outstanding work remains open.

Stage 0.4–0.8, V07/V08/V15/V23 · [Sustained reads after recovery on both relays](../../journal/2026-12-27.md#sustained-reads-after-recovery-on-both-relays) verified 940 additional protected reads after controlled lock. [Five-host verification and installed service inventory](../../journal/2026-12-27.md#five-host-verification-and-installed-service-inventory) confirmed each running release. [Handbook replay on 0.2.138](../../journal/2026-12-27.md#handbook-replay-on-02138) passed 18/19 on the installed 27B model. Global lease advice varied even after correct retrieval. Current owner fencing passed three race rounds. Keep physical endpoint migration, installed counts and fleet qualification open.

V09, V13–15 and Stage 0.5 · Check the signed updater preview on installed Linux layouts. Compare the offline recovery inventory against model transfer storage. On a disposable worker check active and cancelled receipts through checkpoint, offline rehearsal and restart with the cache absent. Keep stopped-state proof separate from the live inventory estimate.

Stage 0.5, V09/V13/V15 · [Signed update previews on four installations](../../journal/2026-12-27.md#signed-update-previews-on-four-installations) verified the managed path on Chromebase and refusal on the three standalone layouts. [Model progress without the staging cache](../../journal/2026-12-27.md#model-progress-without-the-staging-cache) verified the stopped snapshots and two private restarts per host.

Phase 11C, Stage 0.5–0.7 and V20 · [Two attached Global terminal displays](../../journal/2026-12-27.md#two-attached-global-terminal-displays-on-02138) verified two-way local shell input, interruption and one display exiting. [Split chat control checks](../../journal/2026-12-27.md#split-chat-control-checks) cover session and worker choices in both layouts. Authenticated Android and the physical gate remain open.

Phase 11C, V20 and Stage 0.5–0.7 · [0.2.139 delivery and two attached shells](../../journal/2026-12-27.md#02139-delivery-and-two-attached-shells) verified both Running labels in the released narrow Split view and preserved an unfinished shell command and an unsent chat draft across display exit. Physical cross-device recovery remains open.

Phase 11C and Phases 10–12, V03/V04, Stage 0.5–0.6 · Interrupt the private display reply after a routed Project agent post commits. Require a replacement display to find the pending turn by ID. An identical replay must leave one owner work item, a changed body must fail and a retry after completion must preserve the answer without requeueing.

V03/V04 and Stage 0.5–0.6 · Exercise the corresponding Global outbox commit with the reply withheld. Verify one unacknowledged local turn after reconnect and retry, one acknowledged answer after worker sync and no second owner turn on replay.

Phase 11C, Stage 0.5–0.7 and V03/V04. The attached Global retry failed after the saved worker was renamed. Preserve the original queued turn and frozen context across inventory refresh, reject conflicting reuse of a pending ID and derive receipt status from the replica or a recorded receipt. Retain the original ID when retrying the same failed Global prompt. Check late replies, changed prompts, existing duplicate rows, concurrent retry and the full release gate. No change to worker grants or protocol.

Stage 0.5–0.7, V03 and V04 · [Global receipt status and interrupted display retries](../../journal/2026-12-27.md#global-receipt-status-and-interrupted-display-retries) verified Project owner replay and Global outbox recovery across a registration rename. Both Linux windows on 0.2.139 displayed a false worker receipt for older duplicates. [0.2.140 delivery and offline receipt replay](../../journal/2026-12-27.md#02140-delivery-and-offline-receipt-replay) confirmed that both released displays wait for a worker receipt. The Pixel install and network checks passed. Authenticated phone recovery remains open.

Phase 11C, Stage 0.5, V03 and V20 · [Confirmed revision conflicts](../../journal/2026-12-27.md#confirmed-revision-conflicts-in-attached-editors) verified repeated stale saves and a superseded review on both attached owner paths. The Pixel passed storage and routed fixtures in an Android shell. [0.2.141 delivery and competing editors](../../journal/2026-12-27.md#02141-delivery-and-competing-editors) verified two signed Linux clients, a superseded review and an explicit save against the newer revision. Mobile UI checks remain open.

M0 and V02 · [Three-device reconnect and refresh measurements](../../journal/2026-12-27.md#three-device-reconnect-and-refresh-measurements) on 0.2.141 passed 96 reconnect and bounds pairs and 18 subscription checks. One Steam Machine direct batch exceeded the investigation threshold. Both pooled medians stayed within it. Physical LAN comparison and signed-in Pixel checks remain open.
