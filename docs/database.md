# Database Contract

The [0.2.1 storage and replication contract](architecture/daemon-client.md#a05--storage-replication-and-offline-behavior) assigns sole runtime ownership to the daemon. Apply [upgrade and restore gates](lifecycle.md) before changing an existing store.

SQLite stores durable application metadata and workflow state; ordinary project files remain filesystem and Git data.

Phase 8 implements SQLite lifecycle, migrated transitional cluster/messaging tables, service intent/observations/capabilities and verified backup/restore. Project, Task, queue, artifact and remote-projection records below remain target contracts.

## Layers

- Identity, certificates, trust, enrollment, and directory records.
- Device and typed capability records.
- Project metadata, owner-local Git repository locations, remote project summaries, chats, artifacts, transactions, drafts, and cursors.
- Typed services, queues, jobs, leases, attempts, results, and artifacts.
- Events, outbox, inbox, idempotency keys, replay records, and audit logs.
- Project Task entrypoints, trigger bindings, schedules, webhooks, run history, and approval state.
- Research project catalog, validation state, budgets, work-unit references, and provenance.

## Ownership

Each MVP project and queue has exactly one authoritative owner device. A Task belongs to one Project, so its authoritative definition, trigger bindings, and run records are owned by that Project's device during the MVP. Remote changes are idempotent REST-submitted transactions or queue protocol requests.

## Projects, Pipelines, Tasks, And Cluster Projection

- An owner-local Project record identifies a Git repository and its validated working-tree root on the owning device. Repository contents remain in Git/the filesystem rather than SQLite.
- A remote Project-summary record is a cached, signed, authorization-filtered projection containing stable `project_id`, `owner_device_id`, display metadata, capabilities, revision, observation/expiry time, and online/stale/unavailable state. It never contains a path that another device should treat as locally accessible.
- Every Apparat device queries local owner records plus authorized remote summaries to build the cluster-wide Projects list. A remote summary cannot change `owner_device_id` or become authoritative because it was cached.
- A Pipeline is derived from `Project has one or more enabled Apparat Task entrypoints`; it does not require a separate ownership table or second project identity.
- A Task record includes stable `task_id`, `project_id`, owner device, entrypoint/schema version, typed inputs/outputs, execution policy, permissions, enabled state, and revision.
- Trigger bindings are separate records keyed to a Task. A Task may have zero bindings and remain manually runnable. Bindings may represent interval/cron schedules, authenticated webhooks, internal application events, or cluster events.
- Task-run records preserve run/correlation/idempotency IDs, initiating actor/trigger, input references, current step, queued jobs, approvals, result/artifact references, retry state, and terminal outcome.

## Queue Owner And Pull-Lease State

- The queue owner stores the only authoritative queue definition, admission order, jobs, attempts, leases, cancellation state, results, retention state, and audit trail.
- A requester stores its durable outbound submission and authorized cached status/result, not a mirrored authoritative queue row.
- Submission records preserve requester, stable job/message/correlation/idempotency IDs, schema/workload requirements, policy decision, and durable acceptance or rejection.
- Workers poll or long-poll the owner through REST. A successful claim creates an attempt and lease containing `lease_id`, worker device/service identity, fencing token, issue/expiry time, heartbeat policy, and attempt number.
- Heartbeat/progress updates and terminal completions are accepted only for the active worker and fencing token. Completion is idempotent; expired, stale, duplicated, or superseded lease results cannot overwrite authoritative state.
- Lease expiry may make work eligible for another attempt. Attempt history is retained so reassignment never erases the earlier execution record.
- Result/artifact records become authoritative only after the owner validates worker authorization, lease state, schema, integrity, and policy.

## Local Inference Service State

The service model must preserve zero-to-many cardinality for every driver and workload class. `driver_kind` and `workload_class` are never primary instance identity.

- `inference_service_instances` stores owner-local desired configuration keyed by stable `service_id`: local device, driver kind, display name, local endpoint, enabled/advertise flags, schema-versioned provider configuration, opaque credential reference, admission/concurrency policy, revision, and timestamps.
- `inference_service_observations` stores last-known observed lifecycle and health independently from desired state: service ID, observation time, reachability, safe failure code/message, inventory hash, availability, load, and probe revision.
- `inference_service_capabilities` stores observed capabilities keyed by service and stable `capability_id`: workload class, schema version, model ID, modalities, formats, features, limits, capability data, and observation time.
- `service_advertisement_state` stores the last derived owner-scoped revision, observation time, expiration, publication status, and safe advertisement digest. Advertisements do not store or expose local endpoints, credential references, tokens, raw provider failures, prompts, or results.
- Cached remote service advertisements preserve signer/owner, revision, observation and expiration times, safe health/capability fields, and stale state. Expiry immediately removes routing eligibility; the default stale diagnostic retention is 24 hours.

The default advertisement lifetime is 120 seconds and an eligible owner refreshes by 60 seconds. A newer owner-scoped revision supersedes older revisions. Re-advertisement after expiry requires a fresh observation and revision.

SQLite stores only opaque credential references. A secret adapter resolves them from an OS credential store when available or an Apparat-managed encrypted secret file under the node runtime root. Secret values never appear in general provider JSON, replicated records, advertisements, logs, backups lacking the corresponding secret policy, or GUI read models.

## Artifacts

Artifact content is stored as files beneath the authoritative node's runtime artifact root; SQLite stores metadata and lifecycle state rather than large blobs.

An artifact record includes stable artifact ID, owner device, SHA-256 digest, byte length, MIME type, provenance, Project/job/result links, authorization policy, creation/expiry times, retention state, and local content location. Transfer records preserve source/recipient, expected digest and size, completed ranges/chunks, retry state, deadlines, and terminal validation outcome.

Authenticated transfers are bounded and resumable. Received bytes remain temporary until size and digest validation succeeds, then become atomically visible. A queue owner accepts a worker result only after validating the active lease/fencing token and every referenced artifact. Retention cleanup records deletion explicitly so that a successful authoritative result never silently claims that missing content is available.

For a local Project Task, the owner changes a completed run to deleted or expired and records `pending_output/<digest>` in local_runtime in one transaction. A failed transaction preserves the completed run. A later error leaves the run retired and cleanup pending. Normal owner startup retries in key order, 64 markers per page. Diagnostic, inspect, smoke, backup and restore commands skip this cleanup. A completed reference in any project protects shared bytes. Otherwise the owner accepts an already absent file or removes a regular file after verifying its size limit and SHA-256. An unexpected file stays in place. Check `output_cleanup_pending`, correct storage problems and restart. Older owners ignore the marker. Historical deletions without a marker do not trigger a file scan. See TestInterruptedOutputRemoval and TestOutputRecoveryPages.

## Migrations And Data Types

Migrations are forward-only and checksumed. IDs are ULID-compatible sortable strings. Timestamps are UTC integer milliseconds; human schedule timezone data is stored explicitly when needed.

Phase 3 implements the first SQLite lifecycle:

- Open, close, and ping via the cgo-free `modernc.org/sqlite` driver.
- Enable foreign keys at connection startup.
- Keep WAL opt-in until platform behavior is validated; Phase 3 does not claim universal WAL support.
- Apply forward-only migrations with stored SHA-256 checksums.
- Detect migration checksum mismatches.
- Provide read-only diagnostics for user version, foreign-key status, and migration count.
- Provide sortable local IDs and UTC millisecond helpers.

The node runtime permits exactly one authoritative SQLite writer process. `apparat` and `apparatd` now use one logical default node root and an exclusive runtime lock. Multiple independent nodes on one host require explicit roots and identities rather than concurrent writers to one database.

## Backup, Repair, Restore, And Encryption

The MVP defines backup, repair, restore, and integrity checks before broad replication. Optional at-rest encryption remains a Phase 8 decision gate, not a default until key storage, backup interaction, and recovery are designed and validated.

## Implemented local schema and recovery

`internal/adapters/persistence` privately owns one writable `database/sql` connection. Foreign keys are enabled in the connection URI (including replacement connections); busy timeout is 1,500 ms. WAL is disabled. Only typed SQLite BUSY/LOCKED errors are retryable; cancellation, corruption and foreign-key errors are not replay hits. Callers own any bounded retry decision; no automatic retry subsystem exists.

Forward migrations preserve the original Phase 3 migration bytes/checksum, adopt transitional cluster/messaging tables as version 2 and add `services`, `service_observations`, `service_capabilities` at version 3. Versions must increase and names must be unique; checksum/name mismatches fail visibly. Each migration is transactional. Older development IDs in transitional tables remain opaque and unchanged. New service/capability IDs use canonical 26-character Crockford ULIDs; no legacy identifier is silently reinterpreted.

Back up through the owning runtime with `--backup /new/backup.db`: integrity check, SQLite `VACUUM INTO`, file sync and a SHA-256/schema/app metadata sidecar. Existing snapshot or metadata files cause refusal. Restore with `--restore-backup /backup.db --runtime-dir /new/disposable-root`: verify metadata/digest, create only a new destination, integrity-check it, confirm schema and close cleanly. A checksum proves file integrity, not origin/authenticity. Test the restored root with `--doctor` and `--services` before choosing it as authoritative.

Use a private, offline destination. Stop any writers before recovery. Both commands refuse a destination with an existing database or a sibling named with the database filename plus `-wal`, `-shm` or `-journal`. This includes an empty file or a dangling link. SQLite can apply earlier transactions to a newly restored database or discard recovery files when it opens the destination. Preserve the previous files together and retry in a fresh directory. On 0.2.113 and earlier always use a new, empty directory. [Recovery tests](../internal/adapters/persistence/backup_test.go) check both operations and restore a verified value separately from conflicting committed pages.

For a full-node backup, stop every GUI/headless/older process and preserve the complete runtime root including encrypted identity files, manifests and application state. A database snapshot alone does not back up keys. Keep the original root and backup untouched during repair. On migration failure do not edit stored checksums or delete rows; retain failure diagnostics and restore a verified compatible snapshot into a new root. Downgrading code against a newer schema is unsupported; rollback means selecting the preserved old root with a matching old binary after all other owners stop. Cross-device/filesystem moves are manual offline recovery when atomic rename is unavailable. Optional database encryption and WAL remain gated on key recovery/platform evidence.

Migration 4 adds singleton preferences and desktop_window records. Updating geometry preserves display settings.

Migration 5 adds tab placement to the existing preference record. Earlier rows receive the top layout and keep their display, startup and overlay choices.

Migration 6 adds the local project registry and account references. Checkout files remain at their registered locations and require separate backup.

Migration 7 adds project-scoped drafts and durable entries for pending messages and manual Task runs. Migration 8 adds the node-local spoken action choices preference, initially off for existing and new installations. Artifact bytes reside in the runtime artifact directory; a database snapshot contains their metadata.


### Migration history at startup and restore

The release catalog contains migrations 1 through 43. Startup checks every stored version, name and SQL checksum against the beginning of that catalog before running the remaining steps. A newer release may already have written data an older reader cannot use. A missing entry beneath a later version can also make a repeated operation unsafe. Both conditions stop startup. Preserve the database and its recovery files. Use a compatible release or a verified offline snapshot. Never fill a gap by editing the history.

Restore accepts a consistent snapshot from versions 3 through 43 inclusive. It checks the full history on the disposable copy and compares its last entry with the metadata. A failed history check removes that copy. The restore helper preserves the snapshot version. The daemon then runs its normal startup migrations in the new root before reporting success. The offline Linux release selector separately requires an existing complete schema 43. The history check cannot prove that every application record or external artifact is intact.

### Owner workspace storage

Schema 20 adds per-project and per-user workspace grants, client-side remote drafts and owner-side save receipts. A save receipt binds the operation ID, path, base and result digest. Run-history traversal uses the project, kind and sortable entry ID. Physical terminal history and diagnostic captures live in separate private directories under the node root. Telemetry never opens a database transaction.

### Chat inference recovery

The local planning outbox keeps a sequence for each pending command. Acknowledgment records the largest removed sequence in `local_runtime` under `planning_outbox_seq` and deletes the matching user's entry in one transaction. Each new entry sorts above both this value and any pending rows, including legacy rows. A duplicate pending request from the same user keeps its existing sequence. An empty outbox retains only the counter for this purpose. Restore the counter and outbox together using the same database backup. Older builds can reuse sequence numbers, so avoid reverting while sends are pending.

Migration 22 retires the Personal pool from active views. Migrations 23–27 add the pinned inference roster, immutable job packets, per-attempt ownership and terminal receipts, owner outboxes, user-scoped global sessions, client send and rename outboxes, and publication cursors. Schema checksums remain part of startup validation. The worker reconstructs its hot vote table before confirming any claim. An interrupted local dispatch becomes an indeterminate result. Offline clients replay stable turn IDs. Include the worker artifact root and each project checkout alongside SQLite in backups.

Migration 28 preserves the previous participant identities in `inference_membership`. Session homes, worker intake receipts, originating-device acknowledgements and update generations survive restarts. Older unsent entries retain their turn IDs. The home commits a pending global transcript and its work in one transaction. Ownership receipts continue to fence provider execution during recovery.

Migration 29 indexes cached transcripts with an unanswered turn. Background sync checks their revision numbers and downloads changed transcripts even after the originating device has acknowledged delivery.

The local_runtime key cpu_fp32_per_second retains the first successful CPU benchmark for the node. Both application entrypoints reuse it when opening the same database.

Linux stores a local JSON object under `listener_ids_v1` alongside `bootstrap_enabled`, `bootstrap_grants_v1` and `mesh_transit`. Each active profile has an `in:` entry and, when forwarding is approved, a `mesh:` entry. Only the enabled grant lists authorize listeners. The IDs let a listener detect a withdrawal and reapproval between checks. A save keeps IDs for continuing permissions, drops withdrawn ones and assigns a fresh value to new permissions in the same transaction. Previously selected rules without IDs use the stable value `legacy` until withdrawn. The IDs stay local and provide no authentication. See [Linux listener recovery](cluster-overlay.md#changing-one-linux-listener).

A snapshot taken after a planned inference withdrawal retains its generation and voting restriction. On restart, the worker must contact the remaining roster, reconcile missing results and receive release acknowledgements before voting. TestWithdrawnSnapshotRecovery verifies this with an interrupted restart and changed peer address. A copy of the same withdrawal cannot repeat recovery once peers have released that generation. A backup that predates withdrawal, newer grants or revocations needs independent reconciliation before activation.

### What current queue cleanup retains

These rules describe the implemented SQLite stores. They do not authorize a general purge. Back up the owner and account for external artifact storage before attempting recovery.

| Record | When it changes or disappears | Recovery check |
| --- | --- | --- |
| [Owner task transitions](../internal/adapters/persistence/queue_retention.go) | The named owner applies signed `pool_history` per cluster and pool. Zero or absent keeps all events. A positive window retains that many recent revisions plus the latest revision per creator and task. The owner compacts on the policy change and at ordinary [64-revision boundaries](../internal/adapters/persistence/queue_heads.go). Superseded transitions can remain between passes. It does not remove attempts, leases, policy receipts or artifacts. | TestOwnerPoolWithdrawal checks atomic expiry of direct leases, signed policy and reader cursors when the owner drops multiple pools. TestQueueHistoryWindow and TestPinnedWorkerClaim exercise compaction and catch-up. See [two creators across history compaction](../journal/2026-12-26.md#two-creators-across-history-compaction) for page and receipt checks. |
| [Reader snapshots](../internal/adapters/persistence/replica_apply.go) | A reader keeps the highest revision per task in its own worker, user, device and pool scope. When upgrading an older reader, its display shows the latest state immediately. Superseded rows can stay on disk until the next nonempty page commits in that pool. An unchanged response leaves the cache untouched. Lost access invalidates that projection. A reset marker prevents earlier replies from recreating it. | TestQueueSnapshotWithdrawalDuringCatchup verifies stale page rejection. A new grant needs a new authorized read. |
| [Originating chat commands](../internal/adapters/persistence/planning_outbox.go) | Receipt by intake marks the turn received. The client waits for the matching replicated turn before removing its pending entry. For queued renames, settings and terminal updates, prefer the local session home, then the replicated Home field for that user and session. A read error defers delivery. Without either record, legacy sessions use the roster choice. Keep the command until the updated transcript is stored. | TestPlanningOutboxDelayedReceipt covers empty queues, late replies, rollback and restore. TestMeshAgreement checks a later turn on a routed client. |
| [Terminal callbacks](../internal/app/chat_terminal_callback.go) | The client forgets a completed callback after handing it to the local global outbox or receiving success from the project workspace. Global handoff alone cannot establish delivery to the session home. | TestTerminalCallbackRestart checks recovery. Keep the global outbox with the callback store. |
| [Deferred inference results](../internal/adapters/persistence/participation.go) | A finished claim can still owe a result to an inactive replica. Updating recipients and confirming the exact finished claim share one transaction. A mismatched claim cannot clear the backlog. | TestTransferReplicaAndMaintenance checks a stale claim and repeated confirmation. TestInferenceExpandedReceipt checks late delivery without rerunning the provider. |

**Terminal recovery across versions.** Keep the newer service and its complete node root together. The [mixed-version checks](../journal/2026-12-25.md#v1315--cross-version-terminal-callback-recovery) showed that 0.2.19 can replace a saved success with a timeout when run manually on newer callback data. The saved outcome was introduced in 0.2.24. Schema 43 alone cannot establish compatibility. Use the signed upgrade path and preserve the original result for reconciliation. Do not repeat a shell command to reconstruct its outcome.

The owner history window does not set an age or disk limit on the number of distinct jobs, saved transcripts, signed policy history, usage, receipts or referenced artifacts. Those records can continue to grow. An inactive replica can retain a delivery obligation indefinitely. Check the owner and current grants before drawing conclusions from an offline copy.

## Daemon migration ownership and recovery

Apply [A05](architecture/daemon-client.md#a05--storage-replication-and-offline-behavior) to both embedded and supervised owners. Only the exclusive runtime writes local application state. Each projection inherits the originating record's access policy. A relay transports opaque requests and cannot convert another owner's permission into a local grant. In this rehearsal the migration floor and ceiling are schema 43. The offline tools require all migration numbers through 43 and a clean database. Normal startup additionally validates application migrations. An unknown or incomplete history requires recovery through its original owner. Retain the original schema and every unknown value during adoption.

On an explicit worker access denial, ForgetReplica removes that worker’s policy, queue and signed view for the local user and device in one transaction. It clears the user’s cached worker hardware, roster metrics, usage and inventory and removes model progress for the exact user and worker prefix. A fingerprint may contain an underscore, so matching uses a literal prefix. This does not delete the registration, authoritative jobs, another worker’s records or another scope’s progress. A transient outage or expired session alone does not invoke this purge. The same transaction rotates a local reset marker for the worker, user and device. LocalReplica reads the marker with the current view, including an empty view. ApplyReplica checks both marker and revision before installing changes. A delayed response from before the reset cannot repopulate a newly empty reader or overwrite a reauthorized view at the same revision. This marker never leaves the client and has no effect on the owner’s revision sequence. WorkerSummaries reports denial only when this exact worker, user and device have a reset marker and no signed replica. A registration awaiting its first sync has neither. Readmission installs a replica and keeps the marker for delayed response checks. A sync conflict from an owner behind this reader leaves the marker, task states, policy receipts and last authorized observations intact. The reader cannot repair an older owner from its cached rows. Use the authoritative recovery process.

The table is the acceptance policy for this transition. A cursor names the last durable source position the receiver can prove. Where it is unavailable, re-read the authorized snapshot. Never substitute a wall-clock timestamp for a policy revision or an acknowledgement.

| Family | Producer and allowed readers | Cursor and conflict exercise | Retention, compaction and restore |
| --- | --- | --- | --- |
| Membership and revocations | Signing authority and permitted cluster participants | Epoch, policy revision and previous event hash. Reorder removal and stale rejoin. Require continuous signed history. | Retain the withdrawal and original fingerprint through retirement. A restored replica cannot vote or reconnect under an older epoch before reconciliation. |
| Peer directory and routes | Bound device and authorized owner directory | Device fingerprint and signed binding. Test duplicate display names and stale IPs with a wrong pin. | Preserve approved membership, expire observed paths and rediscover endpoints after recovery. Never restore an active socket or cached proof of liveness. |
| Pools, quotas and service grants | Policy authority and principals within scope | Ordered policy revision. Concurrent edits from one base must conflict. Check stale job admission after withdrawal. | Keep authority history and removal markers through all affected replica acknowledgements. Rebuild active eligibility from current policy. |
| Jobs and results | Queue owner, authorized client, executor and validators | Job ID, immutable packet, attempt fence, roster revision and receipt. Repeat admission, lose route and interrupt dispatch. | Preserve unfinished work, indeterminate outcomes, proofs and undelivered results. Reconstruct the claim table before accepting work. Reconcile receipts before reusing any executor. |
| Projects and grants | Project owner and authorized participants | Owner fingerprint, project ID and source revision. Test partial host reads and a simultaneous rename. | Preserve registrations until an authoritative removal. Revalidate grants after restore and keep inaccessible rows separate from confirmed deletion. |
| Checkout data, drafts, artifacts | Checkout owner with explicit readers and replicas | File base revision, Git object, transfer cursor and content digest. Test concurrent saves, truncated transfers and changed checkout roots. | Preserve original and conflict copies. Protect uncommitted local drafts. Retain referenced artifacts until all owners release them. Restore external checkout volumes separately and compare hashes. |
| Remote editor drafts and save receipts | Editing runtime stores one private draft per user, qualified project and path. The checkout owner checks current access before processing saves. | Match base, body and operation for acknowledgement. The owner checks path, base and result digest on retry. Exercise delayed replies after another save of the same text. | The owner keeps each preparation and completion until registration removal. There is no age or count cutoff. A client draft survives owner removal. After restore compare the current file and registration before retrying an uncertain save. |
| Chats and tool decisions | Session home, permitted replicas and authorizing person | Session revision, stable turn, fork parent, operation ID and delivery cursor. Duplicate delivery cannot repeat a tool or provider side effect. | Keep outbox records until acknowledged. Preserve approvals and terminal receipts. Clear private UI state at lock. Revalidate pending requests against the current user. |
| Model and hardware inventory | Reporting device and authorized consumers | Source identity, local snapshot generation, tag digest and observation freshness. Test a pull replacing an existing digest. | Re-probe loaded state, placements and free space after restart. Preserve model setup history by digest. Never infer readiness from an old display row. |
| Performance, usage and audit | Executing device and permitted administrators | Source and attempt ID. Duplicate a receipt and rename or retire the executor. | Preserve attributable totals and incident history. Compact only after durable deduplication and rollup. Verify totals before and after recovery. |
| Knowledge and preferences | Release handbook, profile owner and device owner within their scopes | Handbook version and path, preference revision, operation ID. Test two stale editors and delayed replies. | Preserve personal defaults separately from local window state. Restore the compatible handbook with its release and reload settings from the current revision. |
| Keys, credentials, models and capture | Host account and individually authorized local facilities | No ordinary peer cursor. Verify public fingerprint, protected key reference and model digest. Test a missing key store. | Keep private keys in their original protection mode. Exclude raw audio from synchronization. External credentials and model volumes require separate recovery. Never regenerate identity to repair an inaccessible secret. |

A backup can show queued work or a sealed grant even though a newer database has the completion. Preserve the newer copy. [Owner recovery](api.md#recovered-owner-claims) checks for contradictory claims on active peers before allowing execution. A peer holding a result from the restored owner can stop a duplicate start. Its copy cannot replace the owner's record. While rebuilding the claim table, a worker retains completed attempts even when their executor has left the active roster. The table uses the current revision for inspection and leaves the stored claim untouched. A mismatched job, digest or malformed claim prevents the table from opening. Workers through 0.2.123 can omit a completed attempt when its executor is inactive. Check the versions on every surviving peer before restoring stale work. If the original executor also lost its receipt, reconcile the original database and external provider history offline. An isolated worker or a rollback of every copy can leave no surviving evidence. Do not assume the backup proves that a provider never ran. Exercise both snapshots and a remote delivery retry with [the rollback tests](../internal/app/inference_rollback_test.go).

A restore drill uses a **different offline destination**. Do not launch a clone alongside the original. Resolve key protection, authorization changes, accepted commands and any external state before considering a switch. Keep all tombstones when proof of compaction safety is unavailable. The current helper copies ordinary files beneath the root and skips cache, logs, sockets and temporary runtime locators. It rejects links and volume crossings. It cannot certify a working keyring, external model volume, unsupported filesystem layout or live SQLite backup. See the [maintenance procedure](verification/desktop-rehearsal.md#linux-maintenance).

The managed shutdown marker and `worker_update_installing` are written together only after checking work in the same transaction. A managed restart removes the installation fence associated with its own marker. A legacy fence without that marker remains a separate recovery problem. On a legacy worker restart, the runtime clears the installation flag and restores a pending manual drain in a single statement before opening the worker claim socket. An error prevents the listener from starting. Running the same write in the discovery process after startup can block a queue transaction between its first read and write. `managed_update_requested` stores the latest ordered legacy request ID on its target. It is a local notification. It does not order a binary replacement.

### Schema 43 recovery inventory

Use the family rules above with this [migration list](../internal/adapters/persistence/schema.go). The numbers identify creation of the tables on each line. The migration ledger itself precedes version 1. Only the installation runtime migrates its local database. Worker and display are roles on that installation. A display receives a projection and never takes over the writer lock. The regression tests exercise related operations. They do not cover every listed table or every restore scenario. They do not authorize replay of an operation just because its record survived.

| Migration | Tables | Authority and restore check | Regression test |
| --- | --- | --- | --- |
| Ledger | `schema_migrations` | Verify the entire ordered prefix and checksums before migration or restore. Reject gaps and newer schemas. | TestRestoreMigrationHistory |
| 1 | `local_runtime` | Installation owner. Keep isolation markers, high-water marks and pending cleanup. Recheck saved interfaces and current grants before binding. | TestInterfaceSelection, TestPlanningOutboxDelayedReceipt |
| 2 | `cluster_devices`, `cluster_changes`, `cluster_cursors` | Transitional directory. Restore changes with their cursors. A saved profile cannot admit a peer. | TestProfileAndChangeRollbackTogether |
| 2 | `messages`, `replay_seen`, `event_cursors` | Transitional messaging. Preserve pending delivery and replay state together for the original installation. | TestMessagingPersistenceReplayAndRetry |
| 3 | `services`, `service_observations`, `service_capabilities` | Local service owner. Consumers need the corresponding service revision. Recheck health after restore. | TestServiceTransactionsFenceStaleResults |
| 4 | `preferences`, `desktop_window` | Local profile and window owner. Migrate existing choices and validate placement against available displays. | TestDesktopPlacement, TestSpokenChoicesUpgrade |
| 6 | `project_registry` | Registered owner. Check the original root and project ID before offering workspace operations. | TestOwnerWorkspaceLifecycle |
| 7 | `project_drafts`, `project_entries` | Local editor and checkout owner. Compare pending edits with checkout bytes and operation receipts. | TestLocalWorkspaceOffline |
| 9 | `personal_profiles`, `personal_device_bindings` | Personal identity owner. Verify the binding against the recovered device and current policy before exposing personal state. | TestIdentitySaveReceipt, TestInterruptedIdentitySave |
| 10 | `worker_claim_invitation`, `worker_cluster`, `cluster_users`, `cluster_devices_authorized` | Worker claim and membership authority. Recheck the owner, epoch and current device admission on recovery. | TestAttachedClaimOutcome, TestMeshPolicyRecovery |
| 11 | `cluster_pools`, `pool_services`, `pool_grants`, `policy_events` | Policy authority. Preserve the signed chain and require current assignments before dispatch. | TestOwnerPoolWithdrawal |
| 12 | `claimed_workers`, `claim_receipts` | Claiming installation. Match the worker pin and receipt. Limit cached reports to the current directory. | TestCachedHardwareScope, TestAttachedClaimOutcome |
| 13 | `revoked_devices` | Worker authority. Reconcile withdrawals before accepting a returning device. | TestLostOrderingDeviceRecovery |
| 14 | `pool_tasks`, `pool_task_attempts`, `pool_task_artifacts`, `pool_queue_events` | Hash queue owner. Apply the pool history window only to superseded events. Verify the active fence and receipt before retry. | TestQueueHistoryWindow, TestDeviceJobFencing |
| 16 | `cluster_groups`, `cluster_group_members`, `pool_limits`, `view_revision` | Worker policy and scoped projections. Recompute effective grants against the current revision. | TestMeshPolicyRecovery, TestPriorityClaimsAcrossPools |
| 16 | `replica_policy`, `worker_replicas`, `replica_queue` | Authorized reader. Reconcile policy and queue cursors per worker and device. Explicit denial invalidates the private projection. | TestQueueSnapshotWithdrawalDuringCatchup |
| 17, 18 | `paired_gui_devices`, `gui_pool_devices`, `cluster_device_names` | Personal pairing and device directory. Preserve identities across renames. Verify current eligibility before routing. | TestAttachedDeviceRenameRecovery |
| 20 | `workspace_grants`, `remote_drafts`, `remote_saves` | Owner grants and receipts, private editor drafts. Follow [remote save recovery](#remote-save-recovery). | TestPendingSaveAfterRestart, TestSaveReceiptRestore |
| 21 | `chat_model_defaults`, `chat_session_models`, `project_chat_turn_models` | Authorized session and checkout. Keep model choices scoped to the original session and turn. Recheck provider availability. | TestModelScopeAndSessionIsolation |
| 23, 28 | `inference_membership`, `inference_jobs` | Inference owner and validators. Migration 28 renamed inference_roster to inference_membership. Reconcile the historical roster and attempt before serving work. | TestClientClaimRestart, TestMeshRosterCompatibility |
| 24 | `chat_work`, `chat_packets` | Chat origin. Retain the immutable packet and admission status through interruption. | TestInterruptedWorkUpgrade |
| 25, 26 | `global_chats`, `planning_outbox` | Session home and originating client. Preserve pending submissions and acknowledged sequence across restore. | TestPlanningOutboxDelayedReceipt |
| 28 | `inference_withdrawals`, `session_homes`, `inference_intake` | Worker and session home. Reconcile intake with known owners and withdrawals before forwarding. | TestPlanningHome, TestGlobalChatSkipsUnreachableReplica |
| 32 | `inference_usage` | Executing device. Check rebuilt successful completion counters independently of contact freshness. | TestClusterStatusCards, TestModelSpeed |
| 33 | `terminal_callbacks`, `chat_terminal_hosts` | Initiating device. Recheck the original terminal host and approved request before accepting completion. | TestTerminalCallbackRestart |
| 35, 36 | `session_titles`, `planning_checks` | Session home and local planning checks. Compare title revisions and reread the current reachable home. | TestAttachedPagedHistoryHandoff |
| 38 | `generation_cancel` | Requesting runtime. Reconcile cancellation with the original owner and job before accepting a delayed result. | TestCancelledUnservedRequest, TestClientClaimRestart |
| 42 | `inference_pool_settings`, `roster_history`, `deferred_results` | Inference owner. Preserve the applicable roster and outstanding deliveries through a change of executor. | TestInferenceExpandedReceipt, TestRestoredReplicaRejoin |
| 42 | `rejoin_ready`, `participation_ack`, `device_participation` | Participation authority and acknowledging workers. Confirm current generation before readmission. | TestRestoredReplicaRejoin, TestStaleOwnerParticipation |

Migrations 5, 8, 15, 19, 22, 27, 29–31, 34, 37, 39–41 and 43 change existing records, columns, indexes or triggers. They still require ledger entries. Compare the effective_pool_grants view, six explicit indexes and eleven triggers with the expected catalog. SQLite internal tables and automatic indexes are outside the count. The [cross-architecture check](../journal/2026-12-27.md#schema-43-cross-architecture-recovery) compares database state only. It cannot restore external files or prove that a recovered identity still has authority.

### Remote save recovery

[The two databases](../internal/adapters/persistence/remote_workspace.go) can reflect different points in a save. A completed receipt confirms the earlier operation. A later edit on the owner may already have changed the file. A prepared receipt alone cannot prove that the file was written. On retry [the owner](../internal/app/owner_workspace.go) checks the current file digest against the original base and the prepared result before completing an interrupted save. Treat a missing receipt after registration removal or a stale restore as an unknown outcome. Never recreate an old registration to force a retry. Reopen the authorized checkout and compare against the private draft.

Run TestSaveReceiptRestore and TestPendingSaveAfterRestart in the persistence package for the [separate snapshot checks](../journal/2026-12-27.md#save-receipt-lifetime-after-restore). TestWorkspaceReplyAfterCommit in the Linux app package exercises routed reply loss and delayed delivery.

### Interrupted stopped-device identity saves

The receiving installation uses one local_runtime key, pending-identity/v1. Its value contains only public sender, receiver and user fingerprints. A verified first transfer records this state before writing the encrypted user file. If the file is absent, another fully verified first transfer can replace that record. If the file exists, the [recovery procedure](node-identity.md#recovering-an-interrupted-identity-save) requires a matching record, new sender approval and the local password. The binding, directory and deletion of that exact record commit together. Rollback leaves the retry available. This record provides no permission to join, use a worker or retrieve personal data by itself. TestInterruptedIdentitySave verifies rollback and restart in a temporary database.

## Local display edit receipts

The installation owner writes preferences, display_receipt and an entry under display_accepted/v1/ followed by the edit ID in the same SQLite transaction. The last receipt retains the previous full edit format for compatibility. Each index value is the hexadecimal SHA-256 digest of the Go JSON encoding of the complete DisplayEdit. Keep this encoding stable within v1. Receipts belong to this installation only, with no worker replication or new network permission. A local presentation client can check an exact proposed edit. Personal fields cannot be changed through that check.

An immediate duplicate of the last matching edit can succeed without writing. Reusing a superseded ID conflicts even after a second display restores the original settings. Before replacing or clearing the previous full receipt the owner retains its digest, including the one surviving receipt from older releases. An older release cannot reconstruct discarded receipts or enforce this history. A missing entry leaves acceptance unknown.

Retain one index entry per accepted explicit display edit for the lifetime of this database. The index grows with those edits. Window movement, polling and receipt checks add no entries. Removing an entry could admit a late replay. Preserve this index with the rest of the database during backup and recovery. TestDisplayReplay, TestDisplayReconciliation and TestLegacyDisplayReceipt cover conflicting writers, restart, ambiguous outcomes and direct saves after upgrade.
