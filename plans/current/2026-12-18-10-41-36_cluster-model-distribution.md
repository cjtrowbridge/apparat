---
plan_id: 2026-12-18-10-41-36_cluster-model-distribution
title: Cluster model distribution and desktop access
summary: Restore Steam Machine client launch and qualify authenticated, resumable model installation from cluster peers with replicated progress and cancellation.
status: current
created_at: 2026-12-18-10-41-36
---

# Cluster model distribution and desktop access

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Approved by the operator on 2026-12-18. [Product](../../README.md) · [Roadmap Phase 12](../../ROADMAP.md#phase-12-multi-instance-local-inference-drivers-health-capabilities-and-advertisements) · [Cluster plan stages 3 and 4](2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md) · [Daemon lifecycle M2–5, M9–11](2026-12-17-21-39-47_universal-daemon-and-lifecycle.md). Also bind Phases 8–10 for ownership, identity and storage, 13–14 for queue and routing, and the HUD [controller map](../../docs/controller-map.md).

## Delivery checks

- [x] A. Reproduce GUI failure from the ordinary launch path and menu. Preserve the sole daemon, Tailscale transit, device key and personal unlock prompt. Exercise open, close, reopen and unavailable service. Never launch a second owner, bypass approval or reset identity.
- [x] B. Acquire the [exact Clef-2 file](https://huggingface.co/ggml-org/Clef-2-GGUF/blob/main/Clef-2-Q4_K_M.gguf) over the internet on trashcan0 only. Verify source manifest, installed digest, architecture, decision capability, native window, available memory and a synthetic System One result separately. Report runner limitations. No unapproved replacement, independent weight downloads or user payloads.
- [x] C. Publish canonical recommendations and authenticated per-worker source availability. Select among exact verified versions. Implement bounded peer transfer, verification, native import and destination-owned setup. Test missing, corrupt, unauthorized, changed and unavailable sources.
- [x] D. Persist and replicate transfer state. Expose source, bytes, percentage, cancellation, failure, retry and readiness on every authorized GUI. Confirm convergence after restart and verify that a cancelled attempt cannot be revived by delayed messages.
- [x] E. Qualify the controlled rollout, push the actual grid buttons, capture progress and cancellation, repeat to completion and verify usable inference on one named recipient. Leave another eligible host missing the test model for operator acceptance. Publish and verify through the ordinary build and document results, including gaps.

## Transfer contract

The GUI submits a confirmed operation for one worker and tag. The worker owns work across client disconnects. Resolve a trusted immutable manifest before choosing a source. Bind registry, repository, tag, manifest digest, architecture, config and all layers including size, media type, sha256, projector, template, parameters and licenses. Tags can move. Compare against upstream HTTPS metadata or independently pinned catalog data. A peer cannot choose a replacement digest. Distinguish upstream identity from local Ollama manifest changes made for full native context. Reject cloud tags, unknown paths, arbitrary URLs, mismatched kinds, retired peers, unauthorized private content and redistribution prohibited by license.

Prefer verified local blobs, then authenticated direct LAN peers with capacity, then explicitly permitted other interfaces and routed peers. Treat Tailscale, metered and costly connections separately. Never infer permission for bulk traffic from reachability. No silent upstream weight fallback on a peer job. Report source loss and allow retry or verified alternate. For simultaneous cold misses, coordinate a renewable per-digest acquisition lease with durable peer acknowledgement before an internet fetch. Reconcile stale leases and partitions without starting duplicate downloads. Internet acquisition remains explicitly scoped to trashcan0 for Clef-2.

Reuse the existing pinned, mutually authenticated worker protocol, roster authorization and interface grants. Never expose Ollama, raw filesystem paths, credentials or arbitrary services. Operations need inventory, trusted manifest resolution, blob availability, bounded range reads, install/status/cancel. Use the existing API where possible. Separate streaming deadlines, retries and concurrency from short RPC timeouts. Verify requestor membership and policy for each range, bound lengths, reject overflow, malformed digests, invalid offsets, redirects, path traversal, symlinks and unrelated files. Recheck on revocation and source deletion. Protect queues, chat and voice from starvation. Start with one download and at most two outbound transfers per node. Avoid loading weights into memory or SQLite.

Use readable Ollama content stores when safe. Docker storage often lacks user access. Prefer a private verified Apparat cache or a restricted read-only mount over privileges on a Docker socket. Support interrupted staging, disk reservations including transient copies, cleanup, verified partial resume, eviction and concurrent delete. Prevent publishing partial bytes as complete. Sources can serve only complete, authorized components. Receiving nodes verify length and SHA-256 independently, import through loopback Ollama blob operations, and confirm native manifest handling with the installed version. Prove no weight redownload. A normal registry pull may refetch missing content or follow a changed tag. Use a fail-closed import or explicitly pinned source where needed. Keep provider credentials local. Preserve context configuration and smoke-test before Ready. Inventory, stored bytes and execution readiness are different facts.

## Replication, UI and recovery

Keep model bytes local. Replicate only bounded metadata using destination authority and the existing authenticated database sync path. Include operation ID, target, source, tag, digest, increasing revision, phase, bytes completed and total, error class and timestamps. Persist progress periodically and terminal transitions immediately. Reconcile by owner revision, reject stale updates and retain terminal evidence through restart. Handle duplicate ordering, retry with a fresh ID, cancellation races, UI loss and reconnect, worker pause, revoked access and older binaries. Cancellation targets the exact operation and releases resources without deleting previously installed data.

Preserve three visible tables per inference type. List Qwen4 35B Q4, Qwen3.8 27B and Qwen3.5 4B for text, Laya, Clef, Nemotron 3.5 Decision and Clef-2 Q4 for decisions, followed by additional installed models. Identify recommended rows, show missing versus stale reports, progress percentage in the target cell and a live Cancel button until terminal. Peer Copy and Cancel run in the cell. Confirm internet downloads with target, tag, disk, network and context. Do not imply success from a tag alone. Preserve focus and scroll on updates. Route keyboard, D-pad, touch, mouse and discovery through the same activation and authorization checks. Test narrow and wide screens and physical Pixel 4a where available. No direct Pixel 10 installs.

## Acceptance and limits

Use fixtures for tampering, stale membership, forged or replayed progress, interrupted transfer, resume and fallback, concurrent installs, insufficient space, changed manifest, partial imports, cancellation during transfer and verification, unsupported Ollama versions and model types. Compare transferred bytes and source hashes with destination imports. Record internet bytes separately from LAN bytes. A successful install requires a validated answer from the specified host, with model digest and native context independently verified. Verify a second GUI and restart recovery. Do not clear outstanding inference receipts to force service updates. Maintain rollback copies. Run focused race tests, HUD navigation, docs checks, plan indexes and the canonical no-flag build with signed publication and read-back.

The intended five-host validation set is trashcan0, r720-v100-0, r720-p40-0, Xavier and OrangePi6Plus. Check actual enrollment, access, storage and RAM first. Preserve an untouched device for operator testing. No automatic enrollment, GPU reconfiguration, changes to provider exposure, physical logout or reboot. Stop on authorization failures, data loss risk or incompatible imports, continue independent checks and record evidence. Keep the roadmap, operator guide, embedded agent knowledge and local directory inventories synchronized.

Later extensions include multiple sources with verified chunk hashes and final whole-blob verification, optional relay caches, bandwidth controls, install on all compatible hosts, detailed speed and ETA, pause/resume and distribution for other authorized immutable speech, embedding, image and model assets. Keep the first implementation single-source and scoped to approved inference models.

## Implementation record, December 18

The ordinary GUI reproduced a duplicate root-owner failure. With the daemon locator present, Linux now attaches as a personal client. The daemon compares the kernel peer executable to its signed current GUI entry before deciding whether a separate process approval is necessary. The personal key and daemon remain separate. Live acceptance still requires the signed pair.

The initial implementation uses a replicated per-destination snapshot, stored in local_runtime with monotonic revisions. Worker replicas poll over authenticated inference and personal observers follow status invalidations. The public package manifest descriptors ship with the binary. Peer replies contain only aligned blocks. TestPeerModelEndpoint proved authenticated membership and source file removal. TestPeerTransfer exercised interruption, corruption, retry and local import. TestRegistryProgress and TestRecommendedMatrix cover registry reporting and the distinct Copy, Download and Cancel setup paths. See [operations](../../docs/model-distribution.md).

Only trashcan0 and both R720s are enrolled compute workers among the five candidates. Use trashcan0 as the sole Clef-2 internet recipient. Use Laya from its verified cache to r720-v100-0 for the controlled GUI test. Reserve r720-p40-0 for the operator. Do not enroll the other candidates or change Ollama exposure. The maintenance check now distinguishes receipts deferred solely for paused recipients from active work. Preserve the records during upgrades.

Outstanding scope includes the live evidence above, unattended cold-miss lease coordination, explicit bulk route policy beyond direct LAN, cache retention controls and broader provider coverage. The current grid requires explicit confirmation for each registry order. A peer order cannot switch to registry acquisition. Observe destination and observer databases separately from the visible cell.

### First signed rollout

Published 0.2.2 at a1d3ca979ebb171b71a4ce8692c3849967c41429 with all artifact downloads verified. The ordinary installed personal GUI opened and rendered the actual grid without the process prompt. Steam Machine retained active transit and all three workers verified the same daemon hash. The exact Clef-2 manifest, all components, capability metadata and 1,048,576 native default verified on trashcan0. The synthetic execution failed on unsupported architecture clef2 in Ollama 0.40.21. No substitution. The live grid initially offered internet acquisition during lengthy source hashing. Prioritize small packages and publish pending source checks to close this gap before acceptance.

### Full-block qualification

0.2.3 delivered the smaller package first. The V100 Copy confirmation named trashcan0, 0.79 GiB and no internet fallback. The first live transfer accepted 148 configuration bytes and all four databases converged to Copy failed at revision 1797621681825. The generic 1 MiB JSON cap rejected a 2 MiB weight block. Keep the default cap and qualify a separate bounded response for this authenticated worker operation. Exercise the full encoded size in addition to the small config test.

### 0.2.4 live acceptance

The full-size response regression passed and the authenticated endpoint allows the larger encoded envelope only for model blocks. make verify passed. Release 801ac6f64bef2cece6d6ac6c8a7eabcd8f376dc7 passed authenticated main read-back for five artifacts and the signed manifest. The installed Pixel 4a passed the launch and Projects check. Steam Machine retained its transit listener. Both R720s drained in sequence with the paused receipts intact.

Used pointer events on the installed Linux GUI in a private graphical session. Confirmed Laya from trashcan0 to r720-v100-0 in Decision Generation. Clicked Cancel setup and confirmed it. The grid showed Cancelled. All three workers recorded 182,452,372 bytes at cancellation, revision 1797622055275. Selected Copy again and confirmed the same source and destination. The next attempt resumed at 22%. A second signed GUI on Steam Machine attached during the transfer at 43%, then showed 59% after the initiating GUI closed. No model was ordered on the P40.

All four databases converged on Ready at revision 1797622203807 with 844,026,948 of 844,026,948 package bytes. Reopened the desktop client and observed ✓ Ready on r720-v100-0 and Copy on r720-p40-0. Independently verified all three received component SHA-256 values. The resulting local Ollama manifest 895449f07586fb40c4643b27be807934255abb99bd6719f17cee78f77ef9b4ad retained the exact weight and reported modern-bert, decision type laya and native serving context 8192. A direct synthetic System One question on that worker returned a noul of 0.71247, 35 input tokens and zero output tokens. Steam Machine also opened from the installed desktop menu with personal access and transit listening. No separate process dialog appeared.

Limit this acceptance to the demonstrated path. Two GUI sessions shared one Linux daemon. The Pixel 4a passed automated install, hash, launch and Projects checks. A separately unlocked Android grid, interrupted live worker restart during a copy, adversarial route changes, simultaneous independent cold downloads, and internet traffic metering were not verified on physical hardware. The code uses only LAN peer blocks and loopback import for Copy. No claim of working Clef-2 inference or of full five-host enrollment.

## Installed sources and in-cell operations, December 18

The operator reported that text generation still offered Download for models present on peers. Reopen Phase 12 acceptance for automatic model source detection, direct Copy and inline feedback. The first rollout proved only seeded Laya. The three workers use Docker and none initially had readable provider files in the daemon. Ollama rejects HTTP GET for blobs. The installed Qwen3.5 4B has a different weight from the current registry tag. Both R720s report the approved Qwen3.8 27B weight. Do not substitute a newer weight for an existing revision.

- [x] Provide scoped, read-only worker access to installed provider components without mounting keys, exposing Docker to the daemon or opening ports. Compare the installed public variant descriptors with independent package pins. Support all approved text variants. Avoid a second source copy and preserve existing cache and provider state. Track which workers actually have access.
- [x] Route Copy and Cancel setup directly through the shared controls. Preserve registry cost confirmation. Render request, busy, progress and actionable failures in the exact cell. Keep the operation bound to its displayed worker, model and source. Recheck stale actions and membership. Do not disrupt the operator's running Clef transfer.
- [x] Test source integrity, package selection, local request errors, keyboard and pointer operations, cancellation and rendered updates. Verify actual versions and report remaining gaps. Keep the operator's P40 Laya test available.

### Registry on the existing authenticated worker listener

Use read-only HTTPS /v2/apparat/<package digest>/manifests/latest and /blobs/<sha256:digest> for daemon-to-daemon transfers. Resolve the repository solely against the approved descriptors. Compare the exact registry representation with the destination's independently embedded manifest. Check transport identity, roster, pause and direct LAN eligibility on every bounded range. Retain legacy pinned blocks for older workers. Keep the local provider API on loopback. A general-purpose public registry, anonymous readers and insecure pulls are out of scope. Test unauthorized reads, removal, content bounds and corrupt ranges.

December 18 follow-up. Both R720s and trashcan0 report enabled, active, read-only nodev/noexec/nosuid blob views. Both R720 Qwen3.8 27B manifest digests match. Targeted race tests and make verify passed. Waited for the existing original Clef transfer to finish. V100 imported all bytes and retained its native context. The runner requested a 5.19 TB allocation on the synthetic check, confirmed directly through loopback. Keep this separate from Clef-2 architecture support.

### Native Qwen import correction after live acceptance

The P40 transfer exposed a configuration defect. Preserve renderer and parser names only from the verified pinned config. Keep full native context. Test inline recovery only for a failed text copy with the exact original source, manifest and still-installed digest, preserving the previous tag until the replacement is admitted. Reuse verified blobs. Never expose re-verification or replacement for a Ready or unrelated tag. Compare actual provider behavior and database convergence after recovery.

0.2.6 rendered the original failure and permitted the exact retry. The P40 reported Import failed immediately after all components were reused. Ollama HEAD confirms the weight already exists. Check provider presence before upload when the source is a locally verified provider blob. Preserve the failed attempt's bound identity through recovery and test the existing and absent cases with a private loopback fixture. Surface bounded stage errors.

### Verified 0.2.7 result

The signed delivery at 07c61dcee5ed83e2d5efbb693b716b18802a7edf passed make verify, automated Pixel 4a qualification and authenticated main read-back. Checked the running executable hashes on all three workers and the Steam Machine relay. The installed menu opened the signed GUI with transit listening. The worker blob views survived daemon restarts.

The rendered P40 Qwen3.5 4B cell displayed the previous import failure. Clicking Copy in that cell reused the 3,389,983,454 verified bytes, entered import and verification and reached Ready. The source and target template hashes, renderer, parser and thinking choices matched. The P40 ran the synthetic text request on CPU at 262,144 tokens. All four SQLite databases showed the same final revision 1797628673145. The earlier cancellation, restart of the GUI, narrow 425-pixel view and failure were also exercised. Decision Generation still offered Copy for Laya on the P40 from the V100. Leave that cell for the operator.

This qualifies the tested desktop path. Separate manual Android grid interaction, active daemon restart mid-transfer and deliberate delayed-message injection on production devices remain unverified. Do not infer GPU execution or Clef compatibility from successful Qwen setup.

### December 20 · Check D in isolation

On the 0.2.11 source baseline, TestMeshModelRetry observed partial download progress through a relay, removed the route, rejected an unconfirmed cancellation and interrupted the worker. A new listener and pool reloaded the same database and identity. The recovered attempt showed Interrupted. The old cancellation could not affect the retry. Cancelling the retry produced a newer Cancelled revision that survived delayed snapshots from both attempts in memory and SQLite. Recreating the pool preserved the final state without dispatch. The provider streamed synthetic progress only. TestPeerTransfer separately verified resuming synthetic bytes at the saved block. Physical multi-GUI convergence through a daemon restart and Android interaction remain open.

### December 21 · Phase 12 and mesh Stage 0.5

TestMeshModelRetry used two independent authenticated consoles and two separate relays. Both observed 32 of 100 synthetic bytes, interruption across listener and inference pool restart, the replacement attempt and its cancellation. The first run exposed changed-source ID reuse and replay of an earlier setup after cancellation. The destination now commits an admission digest with initial progress and rejects superseded operations across restarts. Three consecutive race runs passed. TestModelProgressRecovery separately exercised the two viewports with the same sequence. Physical concurrent displays and production daemon restart during real transfers remain distinct requirements.

### Check D · Cold client and delayed progress

Phase 12 model setup and cancellation and Stage 0.5 administration. Exercise a stale progress reply after the client loses its in-memory view. Compare durable and live owner revisions, including equal-revision conflicts, missing tags and a rejected cancellation write. Preserve exact-attempt cancellation, offline restrictions and separate users. Use the existing two-console synthetic transfer fixture. No production model changes.

Include an explicit signed worker pause during a stalled registry stream and a role downgrade from a second administrator. Require revoked authority to stop further setup activity even without another byte or console connection. Preserve already installed data, and never roll back a completed provider action on the user's behalf.

TestMeshModelRetry reproduced a cancelled job returning to Downloading after the client lost its memory cache and an equal-revision conflict. A signed pause left a stalled provider active past the five-second test deadline. After correction three shuffled race runs passed both TestMeshModelRetry and TestModelAccessWithdrawal. They use two isolated consoles, independent administrators, real worker authorization checks and a local registry stub. Physical cross-device installation remains separate.

### 0.2.27 · Worker restart and Linux inventory

[Release observations](../../journal/2026-12-21.md#0227--release-and-live-decision-generation-inventory) cover the installed Linux client attached across trashcan0 qualification. Refresh resolved all four unknown cells to Installed. The other two host columns retained distinct readiness and failure states. The Pixel passed offline qualification. Keep the simultaneous Android and Linux observation of a live transfer open.

### December 22 · Physical inventory comparison

On Azula the unlocked Pixel 4a (0.2.28) refreshed Cluster and Decision Generation. Two presses of the right Columns arrow exposed the three workers. Six established transit connections were visible on the Linux VPN interface. The attached Linux client (0.2.19) refreshed the same table. All twelve cells agreed. P40 offered Copy for Laya and Clef from V100 and for Nemotron and Clef 2 from trashcan0. V100 showed Ready for Laya, Runner check failed for Clef and the same two copies from trashcan0. All four on trashcan0 were Installed. This covers the narrow and wide inventory comparison. No production model was changed or worker interrupted mid-transfer.

### December 22 · Check D · Automatic observer recovery

Stage 0.5 and Phase 12. The previous fixture manually copied status into each console. TestMeshModelRetry now uses two independent watch loops and two relays. The isolated worker restarts from the original database while the mock registry is stalled at 32 of 100 bytes. Both consoles must agree with the destination in memory and in SQLite for Downloading, Interrupted, a new Downloading attempt and Cancelled. Three race runs observed Interrupted in 10.045–10.094 seconds. The consoles required no refresh. The physical grid comparison above and this isolated restart still leave a simultaneous physical transfer and restart open.

### December 22 · Phase 12, Stage 0.5 and V09 · Staging capacity

- [x] Reserve the unreceived extent of the current pinned component on Linux before fetching bytes. Preserve logical length across interruption, release unused space when possible, reject concurrent staging on the same destination and identify quota or capacity failures. Exercise synthetic exhaustion, cancellation, restart, native import interruption and retry. Keep actual provider volume use, large weight transfers and hardware acceptance separate.

Two race rounds of TestModelStagingPressure verified Linux allocation without logical growth. Injected quota and space errors stopped the operation before any fetch. A nested receiver was refused. A fresh store resumed one remaining block and verified the complete digest. Withdrawal after blob upload prevented provider creation, then another store reused the verified bytes and completed one synthetic create. The peer, registry and two-observer interruption tests passed twice. This reserves the current component only. Native provider storage, physical pressure and live transfer observation remain unverified.

### December 22 · D · Stamped recovery timing

On [0.2.36](../../journal/2026-12-22.md#0236-delivery-and-compatibility) both fixture readers observed Downloading in 102 ms, Interrupted in 10.04 s, retry Downloading in 77 ms and Cancelled in under 1 ms. The five packages contain the updated reservation troubleshooting instructions. The interrupted worker, provider and console observers were isolated. Physical Android and second GUI convergence remains open.

[0.2.41 stamped recovery](../../journal/2026-12-22.md#0241-delivery-and-listener-verification) repeated all four observations across two isolated clients. No second physical observer or live transfer restart was available.

### Phase 12 and V21 · Decision model evidence

Audit UI-CL-DG-001 through 020 against the released model matrix and the routed fixture. Extend the existing guide test at the request boundary with synthetic invalid inputs, inconsistent typed answers and unavailable model or digest. Verify a failed decision selection cannot dispatch to ordinary text generation. Separate contract checks from live cell navigation and provider availability.

[Decision Generation audit](../../docs/verification/migration-baseline.md#v21--decision-generation-checks-on-0245) and [test results](../../journal/2026-12-22.md#v21--decision-generation-coverage) record per-case evidence. Live inventory, provider behavior and cross-device observations remain separate.

### Phase 12 and Stage 0.5 · Worker process interruption

Exercise V09 with a disposable worker subprocess, a stalled loopback registry and two routed console watches. Require recovery from the original database after abrupt process death, explicit retry and cancellation, and a further restart without replay. Record physical acceptance separately.

[Subprocess observations](../../journal/2026-12-22.md#stage-05-and-06--process-loss-and-deep-directory-watches) passed with two independent console caches and an actual process kill. The provider was synthetic and the hardware restart check remains open.

### V09 · Staging under kernel capacity pressure

Use only a disposable 3 MiB private Linux tmpfs to check the real allocator before resuming the last range. Require an unchanged partial length, no network read, no offer and one remaining range after releasing test storage. Do not fill a host volume.

[Kernel capacity checks](../../journal/2026-12-22.md#v03-and-v09--attached-history-and-staging-boundaries) passed twice on an isolated tmpfs. Native provider volumes and live hardware checks remain separate.

The [0.2.56 race selection](../../journal/2026-12-22.md#0256-delivery-and-terminal-handoff) covered restart and cancellation in both worker pool and independent subprocess fixtures with two observers. D remains open for the authorized physical observation after Stage 0. Preserve the P40 comparison.

### Phase 12, V21 and Stage 0.5 · Pending cancellation during withdrawal

Use the two rendered Decision Generation layouts to interrupt a pending cancellation with disconnection, permission withdrawal and worker removal. Require last observed progress during disconnection and discard local pending state on withdrawal. Check readmission and command availability against the latest operation. Keep physical observer checks separate.

[Pending cancellation checks](../../journal/2026-12-22.md#v21--pending-cancellation) reproduced an incorrect Starting copy… indicator during disconnection. Both rendered sizes now show historical progress. Role and membership changes discard the pending order. [CL-12.decision](../../docs/ui/surface-register.md#cl-12decision--decision-generation-transfer-controls) records the control and observation requirements.

[Release checks on 0.2.58](../../journal/2026-12-22.md#0258-delivery-and-second-bridge) verified the pending action regression and two fixture observers. The phone reached the second bridge briefly. The physical transfer and restart comparison remains outstanding.

[0.2.60 observer checks](../../journal/2026-12-24.md#0260-release-checks) repeated process interruption, retry and cancellation against the stalled registry. The two displays in this fixture are independent runtime clients. The live Android and Linux comparison remains open.

[Two independent observers](../../journal/2026-12-24.md#stage-04-and-05-with-delayed-worker-controls) repeated process and pool restart, retry and cancellation on isolated stores. The installed Pixel and desktop comparison is pending.

Phase 12 model distribution, Stage 0.4, 0.5 and 0.7, M0 / V09 and V21 · CL-12. Compare same-name worker columns, sources and commands under matching fingerprint prefixes. Test cached setup, rates, source selection and delayed replies after access loss. Keep read-only progress through a transient disconnect. Check the four unsupported matrices without enabling new drivers. Compare isolated restart observations separately from the pending physical pair.

[CL-12 model matrices](../../journal/2026-12-25.md#cl-12-model-matrices) covers cached access loss and matching names. [V09 observer tests](../../journal/2026-12-25.md#v09-transfer-observers) passed in isolation. Physical paired recovery remains open.

[December 25 worker checks](../../journal/2026-12-25.md#worker-listener-and-model-inventory) confirmed the three listener scopes and 19 configured native contexts. No model was loaded. Provider scope and live capacity remain separate checks.

### Stage 0.4–0.5 · Attached policy and progress

Run the two-console withdrawal and readmission scenario through separate Linux display sessions. Each read must cross the private service boundary. Compare authorization, offline preservation, blocked state and late inventory and progress against the same pinned worker and the existing direct assertions. Keep all keys, stores, observations and services disposable. This extends Phase 10, Phase 12 and V09 without changing live policy.

[Two attached readers](../../journal/2026-12-25.md#two-attached-policy-readers) verified the Linux directory projection across access loss and readmission. Transfer progress was synthetic.

### Stage 0.5 and V09 · Simultaneous display observations

Extend the isolated Linux process-loss check through two independent private display sockets. Require both clients to return matching operation ID, progress, revision, phase and source from their directories after each observed checkpoint. Recheck the cancelled result after the second restart through fresh authenticated reads. Retain the existing SQLite and runtime assertions. This uses the synthetic registry with no production administration.

[Concurrent transfer observations](../../journal/2026-12-25.md#concurrent-display-transfer-reads) matched at four checkpoints and after a second worker restart in two isolated Linux runs. Android and physical display checks remain open.

### Stage 0.4, 0.5 and 0.7 · Current model reports

Check UI-CL-DG-012–014 and CL-02 in M0 and V21 with a cached retired model, a current tag containing digits and historical measurements. Compare rate cells across Cluster Status, the active matrices and text detail at both widths. Preserve recorded history and last seen transfer status. Reject failed, expired or retrying inventory as evidence for active model rows. Retain only registration and participation details after explicit denial, including when an older service supplies stale data. Exercise the private Linux display and direct projection. Keep installed tags, copy manifests and network policy unchanged.

[Current model reports](../../journal/2026-12-25.md#current-model-reports) passed at both widths and through the private directory protocol with synthetic stale data. Live sample comparison remains open.

### Stage 0.5 and 0.7 · Model setup after a lost reply

ROADMAP Phases 10 and 12, V03, V09 and CL-12. Check whether direct and Linux attached retries for an unchanged Copy or Download can share the durable admission after losing confirmation. Exercise concurrent reads, cancellation, stale confirmation, a new explicit attempt and process restart in isolation. Preserve independent permission checks, older client compatibility, the current confirmation path and the ban on automatic internet fallback.

[Model setup after a lost reply](../../journal/2026-12-25.md#model-setup-after-a-lost-reply) passed through direct and attached calls and two worker restarts. The registry and workers were disposable.

### Stage 0.4 and 0.5 · Cached transfer outcome after restart

Phase 10 and 12, V09 and CL-12. [Two packaged transfer displays](../../journal/2026-12-25.md#two-packaged-transfer-displays) temporarily lost the interrupted and cancelled labels on 0.2.80. Test the first inventory poll with an expired session after restart. Allow one fresh authenticated inventory read on explicit session expiry, with no mutation replay. Keep Interrupted and Cancelled visible as last seen while disconnected. Preserve denial, incompatible protocol and stale action guards.

[Reconnecting inventory and saved outcomes](../../journal/2026-12-25.md#reconnecting-inventory-and-saved-outcomes) passed three process restart runs under race detection. Keep packaged retest and independent physical observers separate.

[0.2.81 packaged recovery](../../journal/2026-12-25.md#packaged-recovery-on-0281) showed Interrupted by the 11-second sample and preserved Cancelled through the 43-second sample of a separate restart. Both displays used one isolated Linux daemon. The physical model transfer check is open.

[Focused service replay](../../journal/2026-12-25.md#focused-service-replay) measured simultaneous interrupted and resumed transfer views and cancellation. The production worker restarted without a model transfer. Keep the physical Android and second display observation open.

[Shuffled transfer replay](../../journal/2026-12-25.md#shuffled-withdrawal-and-transfer-replay) repeated cancellation across two process replacements, first-poll inventory renewal and persisted results on two displays. Physical concurrent observers remain outstanding.

Stage 0.2–0.8 · [Physical inventory outage](../../journal/2026-12-25.md#physical-inventory-outage-on-02102) matched all twelve cells on two devices. The phone suppressed copy offers during loss of both bridges and recovered automatically. A transfer in progress remains unverified on hardware.

Stage 0.5 · V09 and V21 · [Decision tables](../../journal/2026-12-25.md#decision-tables-on-pixel-and-desktop-02107) matched on both 0.2.107 displays including the pending source check. The source was still hashing the large layer. Keep physical cancellation and destination restart separate.

V21 and UI-CL-DG-013–014 · [Text rates](../../journal/2026-12-25.md#text-rate-comparison-on-02107) matched all twelve populated values against worker samples on both installed displays. No one-sided sample occurred.

V09 and UI-CL-DG-006 · [Source verification on hardware](../../journal/2026-12-25.md#simultaneous-source-verification-on-hardware) reached Copy on both displays automatically after a large package scan on trashcan0. The earlier process restart preceded the scan. A live destination restart during transfer remains separate.

Phase 12 · Stage 0.5 and 0.7 · V09 and V21 · [Physical transfer restart and cancellation](../../journal/2026-12-25.md#physical-transfer-restart-and-cancellation-on-02107) passed across Pixel and attached Steam Machine on 0.2.107. Both observed the V100 interruption, retry and cancellation without manual refresh. Four durable records agreed. Delayed replies were tested in isolation.

- [x] D · UI-CL-DG-009. Show the recorded source and valid byte counters as read-only text in the Cluster Models by Host table. Check narrow and wide layouts, access withdrawal, stale observations, cancellation and replacement attempts without changing controls.

[Rendered counters](../../journal/2026-12-25.md#model-cell-evidence-before-delivery) passed for two fixture layouts. [Signed Pixel counters](../../journal/2026-12-26.md#signed-pixel-transfer-counters) matched the retained cancellation after the destination restart and retry.

[0.2.108 delivery](../../journal/2026-12-25.md#02108-delivery) verified authenticated main and Pixel Projects. The trashcan0 restart preserved worker state and all four copies of the V100 cancellation.

### Phase 12 after delivery checks A–E

- [ ] After Stage 0.8, resolve the remaining transfer contract for simultaneous cold misses, cache retention, permitted routes beyond direct LAN and broader providers. The two checked roadmap rows cover direct peer distribution and installed Ollama packages. Keep the current restrictions on registry acquisition and bulk traffic until separately qualified.

Phase 12 · V09 · [Loaded model allocation](../../journal/2026-12-26.md#loaded-model-allocation-on-trashcan0) confirmed native context and 27 of 34 layers offloaded across both Vulkan devices on trashcan0. This observation covers qwen3.5:4b during a synthetic replay. Other models, hosts and provider volume pressure remain open.

Phase 12 · Stage 0.5 and V09 · Extend the existing Linux staging test to exercise a disposable native provider with insufficient capacity after staging succeeds. Require a private network and small tmpfs, fail before model creation, reopen the cache and retry without a source read. Preserve production provider settings and the existing import failure categories. Verify the real blob digest and absence of a published tag. Stop at the provider boundary without touching live volumes.

- [x] Phase 12 · V09 · [Native provider capacity after staging](../../journal/2026-12-26.md#native-provider-capacity-after-staging) passed with Ollama 0.40.21 and two independent disposable tmpfs volumes. The retry reused verified bytes and deliberately stopped before creating a model.

[Native tag publication under pressure](../../journal/2026-12-26.md#native-tag-publication-under-pressure) verified failure before publication, retained uploads, retry and duplicate creation across restarts with a metadata-only fixture. Hardware placement remains separate.

Phase 12 · V09 · [Android store tests](../../journal/2026-12-26.md#pixel-discovery-domain-and-model-store) passed all four cases three times on the Pixel shell using synthetic fixtures. The private Linux Ollama checks remain separate.

Phase 12 · [Native Android mesh checks](../../journal/2026-12-26.md#native-android-mesh-services-and-topology) verified the Android subscription migration and Linux transfer recovery with two displays. Android worker disk admission prevented the registry withdrawal and retry checks on the phone.

Phase 12 · V09 · [R720 hardware and provider check](../../journal/2026-12-27.md#r720-hardware-and-provider-check) measured the same installed qwen3.5:4b digest at 262144 and 16384 tokens on r720-p40-0. Both R720 hosts reported V100 hardware. The second R720 lacked that tag and did not run the replay. Other workloads and the separate resource refusal check remain open.

V09 · [Laya placement on r720-v100-0](../../journal/2026-12-27.md#laya-placement-on-the-second-r720) verified the installed digest, full GPU residency and natural expiry on four synthetic calls. Other model placements remain separate.

V09 and V21 · [Qwen placement on both R720 workers](../../journal/2026-12-27.md#qwen-placement-on-both-r720-workers) verified full GPU residency at 4096 tokens, natural expiry and unchanged digests. The architecture maximum and remaining model placements are separate checks.

Phase 12 · [Android model worker admission](../../journal/2026-12-27.md#android-model-worker-admission) identified the volume threshold that stops the extra Android worker fixture. Linux withdrawal passed on Chromebase and emulated ARM64.

M0, Phase 12, V09 and V21 · [Loaded windows and physical memory on both R720s](../../journal/2026-12-27.md#loaded-windows-and-physical-memory-on-both-r720s), [Six placement checks on trashcan0](../../journal/2026-12-27.md#six-placement-checks-on-trashcan0), [Remaining decision tags and larger text windows on trashcan0](../../journal/2026-12-27.md#remaining-decision-tags-and-larger-text-windows-on-trashcan0) and [Qwen4 at the architecture limit on both R720s](../../journal/2026-12-27.md#qwen4-at-the-architecture-limit-on-both-r720s) distinguish allocation from inference results. All tested text windows responded. Clef failed on two hosts. Clef-2 and Nemotron were incompatible with the tested runner. The 125B tag remains untested for placement on three hosts.

M0–M3 and V09 · [Native ARM64 daemon on Xavier](../../journal/2026-12-27.md#native-arm64-daemon-on-xavier) passed two private restarts. Xavier and OrangePi6Plus are reachable but neither has a verified Apparat enrollment. The ARM64 GUI requires a newer C library than Xavier provides. OrangePi6Plus remains reserved for operator tests.

### Phase 12 · Check D · Administrator readmission before the next progress check

Under Stage 0.4–0.5 and V09, use signed policy edits on an isolated worker with a stalled registry. Withdraw and restore the initiating administrator before dispatch and while waiting for bytes. Verify that reauthorization permits a fresh attempt while the original stays withdrawn. Keep unrelated approvals and retained progress intact. Do not change production policy.

Stage 0.4–0.5 · V04 and V09 · [Model setup after rapid administrator readmission](../../journal/2026-12-27.md#model-setup-after-rapid-administrator-readmission) verified queued and active withdrawal, preserved progress and a fresh order in isolation on Steam Machine and Chromebase.

Phase 12 · Check D · [Two observers after rapid permission changes](../../journal/2026-12-27.md#two-observers-after-rapid-permission-changes-on-02136) verified device withdrawal, administrator readmission, retry and retained cancellation in the published worker with a private registry. The R720s still run older versions.

Stage 0.4–0.5 · V09 · [Two physical observers after rapid readmission](../../journal/2026-12-27.md#two-physical-observers-after-rapid-readmission) agreed in both directions through private SSH with a simulated registry.

Stage 0.5, V09/V13/V15 · [Model progress without the staging cache](../../journal/2026-12-27.md#model-progress-without-the-staging-cache) verified that counters may survive without the partial file. Both R720 fixtures retained cancellation after reopening twice. Live caches were untouched.
