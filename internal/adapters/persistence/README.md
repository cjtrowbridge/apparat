# Persistence Adapter

This package owns SQLite repositories, migrations, backup/restore and read-only inspection. One connection, per-connection foreign keys and bounded busy timeout protect small local transactions. See [database operations](../../../docs/database.md) for operations and recovery.

SQLite is the durable store for identities, metadata, chats, transactions, events, queue state, indexes, and workflow state. It does not replace filesystem project directories or Git repositories.

Persistence code must expose application-level repositories and must not leak raw SQL rows into GUI packages.

## Source inventory

- `dependencies.go`: Records the package dependency boundary.

- `backup.go`: Produces consistent SQLite snapshots and validates disposable restores. Both operations require an unused database path without existing SQLite recovery files.
- `backup_test.go`: TestBackupDestinationRecoveryFiles verifies refusal and preservation of WAL, shared memory and rollback journals for both operations in disposable directories. TestRestoreWithCommittedWAL leaves conflicting pages intact and verifies the original value in a clean restore.

- `cluster.go`: Persists cluster device profiles, change records and cursors in SQLite.

- `cluster_test.go`: Verifies persists cluster device profiles, change records and cursors in SQLite. TestRouteWorkers checks isolation across devices, owners and clusters, participation changes and malformed route versus inventory data.

- `database.go`: Opens and initializes SQLite storage. Closing a handle interrupts all remaining local route watchers after the SQLite close. ApplyMigrations requires the complete ordered catalog and checks its existing prefix before running SQL. TestRestoreMigrationHistory checks replay refusal and restore cleanup. TestSupportedSnapshotVersions migrates each accepted historical snapshot twice.

- `database_test.go`: Verifies opens and initializes SQLite storage.

- `messaging.go`: Persists message envelopes and replay state.

- `messaging_test.go`: Verifies persists message envelopes and replay state.

- `schema.go`: Owns ordered forward migrations including transitional development tables.

- `services.go`: Persists service intent and replaces observations transactionally.

- `services_test.go`: Verifies transactional services, stale-probe fencing and backup recovery. TestRunnableQueueChanges verifies cancellation, arrivals and the boundary between locally owned and queued jobs.

- `retry.go`: Classifies SQLite contention without treating cancellation or corruption as retries.

- `contention_test.go`: Exercises real SQLite lock contention and cancelled transaction admission.

- `preferences.go`: Owns migration 4 and independent atomic SQLite records for display preferences and window placement.

- `projects.go`: owns the schema-v6 registry and account preferences. Removing a registration only deletes its SQLite row.

workspace.go owns migration 7 and stores project-scoped drafts, local pending messages and run outcomes. Unregistering a project cascades to its workspace records. MarkOutputRemoved commits a conditional completed-run transition and local_runtime cleanup marker together. PendingOutputs reads 64 markers at a time independent of registration. FinishOutputRemoval clears one after the owner has checked all completed references. TestOutputRemovalBoundaries in internal/app exercises both transaction failures.

- `workspace.go`: Stores owner-local drafts, pending chat messages and manual run outcomes.

- `user_devices.go`: Migration 9 records signed public profiles by user fingerprint and device authorizations by user and device fingerprint. Profile revisions never regress; equal conflicting revisions fail. SQLite receives public records only.
- `claim.go`: Preserves migration 10 for existing databases. First authentication now creates ownership in the login transaction.
- `authority_recovery_test.go`: Runs TestLostOrderingDeviceRecovery on a disposable database with separate installation keys. It checks signed handoff, revocation and restart. Rejected edits must preserve both setup watches. Revocation cancels only the retired device’s watch. A fresh login by the retired installation must fail while the replacement retains admin access and the same policy head. The personal key remains intact. TestRouteWithdrawalScope checks stale or invalid state, release, other clusters, reactivation and shutdown cleanup. TestCachedHardwareScope checks raw storage after rollback, device withdrawal without a role change, delayed writes, older stores and explicit denial.
- `claim_test.go`: Verifies target substitution fails and competing first claims produce one approved admin.
- `policy.go`: Migration 11 and signed administrative policy transactions. Replicas verify the authority, actor, revision and previous hash before applying changes. The last administrator cannot be removed. After commit, notify pending model setups for a downgraded user or revoked device. Rejected changes preserve existing attempts.
- `policy_sync.go`: Rebuilds committed policy heads from SQLite on startup, checks admin visibility on every request and pages at most 64 events. An up-to-date authorized caller avoids reading the event table. A backlog must progress through contiguous stored revisions, receipt hashes and the advertised head. TestOnlyOneOwner hides and restores the disposable event table and simulates a missing receipt.
- `claimed_workers.go`: Preserves migration 12 and stores the authenticated worker fingerprint and address for reconnection. WorkerSummaries joins the reader’s reset marker with its signed replica to distinguish denied access from first contact. TestQueueSnapshotWithdrawalDuringCatchup in pool_tasks_test.go checks the worker and device boundaries and a replacement snapshot. RouteWorkers projects active pins, endpoints and the local reader’s roster for one cluster. It shares the retirement filter with WorkerSummaries and never loads presentation counters.
- `admission.go`: Login keeps explicit denial and missing registration distinct from SQLite failure. TestWorkspaceSessionBoundary exercises the HTTP boundary. Migration 13 and dual-key user registration. Unknown users start pending on open nodes. Blocked users and revoked device keys cannot obtain service access.
- `pool_tasks.go`: Migration 14 creates one task table across pools, an attempt history, artifact references and ordered per-pool revisions. Hash-text admission checks membership, dispatch rechecks current grants, and stale or cancelled leases cannot commit results.
- `pool_task_views.go`: QueueAfter reports ErrQueueAhead only after verifying pool access. The sync handler returns a conflict so the console retains its signed history. Checks current admission and device authorization before returning a creator's task revisions or artifact reference. PendingHashCluster checks for queued or expired local jobs without opening an idle write transaction. LeaseHash checks current authority again under the queue lock.
- `pool_tasks_test.go`: Covers denied pool access, duplicate submissions, expired leases, stale completion, result integrity and cross-user visibility. TestWithdrawalAcrossWindow checks a batch spanning revisions 64 and 65 for two creators. TestSignedCompletionAfterRestart reopens SQLite, retries a signed completion after lease expiry and checks both current and stale cursors after device revocation. TestQueueSnapshotWithdrawalDuringCatchup interleaves a newly cached page with withdrawal and checks a subsequent grant starts fresh.
- `queue_heads.go`: Preserve read errors separately from an explicit refusal before consulting the per-user cursor. Hydrates per-user pool cursors on startup and publishes new heads after commit. A synchronized reader checks its current grant and cached cursor without reading the event journal.
- `governance_view.go`: Reads the current cluster authority, admission switch, signed user profiles and pool memberships for a currently approved administrator in a single read transaction.
- `replica.go`: ReadReplica maps absent membership to denial and propagates failed reads separately. Builds reader-specific governance snapshots, checks device signatures, hydrates the in-memory view revision, and reads per-pool local cursors.
- `replica_apply.go`: Applies signed snapshots and reader-specific queue pages in SQLite transactions. Cursors and data advance together. A changed role replaces the cached view and removes inaccessible pools. Pool removal uses the signed pool list against all committed rows for this worker, user and device, including rows added after the request began. ForgetReplica clears per-reader transfer projections along with policy, queue and inventory. TestTransferReplicaAndMaintenance in database_test.go checks literal fingerprint matching and independent scopes. A local reset marker in SyncCursor is omitted from JSON. TestQueueSnapshotWithdrawalDuringCatchup in pool_tasks_test.go and checkDelayedInitialView in database_test.go exercise requests crossing withdrawal while the reader is empty and after reapproval at the same revision.
- `replica_policy.go`: Verifies proposal signatures, authority signatures, owner handoff, revision ordering, and chain hashes before committing a page of admin receipts locally.
- `groups.go`: Applies signed group creation and membership changes. Pool access queries use the same expanded grants for individual and group principals.
- `result_receipt.go`: Signs each completed hash result for its specific creator, pool, task and worker lease. Consumers can verify the receipt and artifact bytes independently.
- `device_directory.go`: adds platform metadata and revision triggers, stores signed GUI pool assignments and constructs the admission-filtered roster. Worker membership reflects its hash-text service policy. The pinned worker test checks assignment and removal through sync.

- `remote_workspace.go`: Stores per-project host permissions, client drafts and save receipts keyed by registration, user and operation. Receipts have no time or count limit. Registration removal cascades to receipts.

- `catalog_page.go`: Pages registered checkouts by insertion order without inspecting their trees.

- `chat_models.go`: Persists revisioned scope defaults and session choices together.

- `inference_jobs.go`: stores the agreed inference roster, immutable job inputs, exclusive ownership receipts, dispatch intent and terminal output. A conflicting roster or attempt is rejected. An interrupted dispatch requires reconciliation. RunnableInference uses the last ownership class, pool priority and job ID to read the next page. Concurrent changes before that position cannot shift the page. New earlier arrivals are considered on the next pass.

- `chat_work.go`: Durable owner outbox and immutable model packets. Migration 37 restores owner work for previously interrupted inference receipts so current turns can resume.

- `global_artifact.go`: Revisioned private global transcript replicas and publication receipts.

- `planning_outbox.go`: Pending Global posts use the signed-in user, session and turn ID inside one transaction. Preserve the original knowledge and automatic title model across retries. Reject changed inputs, settings and shell bindings. TestPlanningOutboxStablePost in messaging_test.go checks concurrent sends, conflicts and separate users on a disposable database. Stores signed-in planning commands until acknowledged. The greatest removed sequence stays in local_runtime so a late replica cannot acknowledge a new message after the queue empties. TestPlanningOutboxDelayedReceipt in messaging_test.go checks legacy entries, duplicate sends, user isolation, transaction rollback, restart and offline backup restoration. PlanningHome reads the pinned writer or the Home field of the same user’s session in one query. TestPlanningHome covers absent, legacy, replicated and conflicting records and malformed JSON. BenchmarkPlanningHome compares reading the writer with decoding a synthetic one MiB transcript.

- `inference_intake.go`: Stores authenticated global turn receipts on the receiving worker and tracks delivery to the session home. Repeated identical sends reuse the receipt; conflicting bodies fail.
- `inference_maintenance.go`: Persists update generations and recovery phases, and restores missed jobs and completion receipts before the worker resumes.

- `model_speed_test.go`: checks personal samples, executor-wide usage across users, model isolation and weighted prefill and evaluation rates from stored inference results.

- `hardware.go`: Records device-bound capacity in the approved GUI directory and saves each authenticated worker’s capacity snapshot on its client. Directory membership governs aggregation. A new signed directory prunes cached GUI reports inside the replica transaction. SaveHardware uses the installed roster for delayed replies and skips a reset reader before reauthorization. WorkerSummaries filters older caches on read. First authenticated contact can precede synchronization.
- `terminal_callbacks.go`: Migration 33 records immutable command callbacks for the signed-in user. Polling saves the first bounded completion in the request row before delivery. Retries compare the original row and remove only the acknowledged result. TestTerminalCallbackRestart verifies recovery.

Schema revision 34 records the local Ollama model when a worker starts inference. Historical speed samples use the original exact-match packet when no local model was recorded.

- `session_titles.go`: migrates local naming preferences and persists owner title work with its frozen packet in one transaction.

- `planning_checks.go`: persists observed host checklist items by user, session, turn, inference job and operation. Refresh updates each row in place.

- `recent_benchmarks.go`: Timestamps completed jobs once and summarizes the five most recent successful tasks per user and executor. Older rows retain measurements without a completion time.
- `participation.go`: Persists worker execution preferences and validates signed settings. WatchModelSetup registers before checking the initiating administrator and destination. A committed withdrawal cancels that watch even when another edit restores permission immediately. Release it when the order ends. Test with TestLostOrderingDeviceRecovery, TestRouteWithdrawalScope and TestModelAccessWithdrawal. InferenceDelivered changes deferred recipients only with an exact finished claim. TestTransferReplicaAndMaintenance checks rollback and repeated confirmation. InactiveRoutePeers reads only inactive device IDs in the requested cluster. A query failure leaves no usable route directory. WatchRoute registers a release callback per open hop and checks the local, adjacent and target identities in the same cluster. Only committed exclusions that changed a row interrupt watchers. Existing control requests may omit the destination only on the originating connection.

The model_setups local_runtime entry holds the latest completed operation per tag. A failed write must surface in setup status. Check persistence with TestDecisionAgreement.

Keep the cancellation marker and immutable job separate. Exclude cancelled queued rows from dispatch and queue totals and display their cancelled state in history. TestCancelledUnservedRequest covers this even without an eligible worker. TestDesktopPlacement checks all six window values.

- `local_window.go`: Commits placement and its latest receipt atomically. Preserves accepted preference edit IDs across direct saves and exposes read-only confirmation. TestLegacyDisplayReceipt covers the older single receipt.
- `transit.go`: Reads the local binding and active transit directory. TransitCaller verifies the selected worker’s signed replica, audience, revision and participation state for an incoming GUI caller. Missing or invalid records deny directory admission. TransitWorkerName reads the saved label only for the matching owner, cluster, worker and address. TestMeshPrivateLinks checks a rename during resolution.
- `interfaces.go`: The desktop daemon reads and replaces legacy interface grants in one transaction. Reject changed revisions, newly unavailable networks and transit without inbound permission. ListenerGrants returns the current per-profile IDs from the same read as the selections. TestInterfaceSelection covers reinstatement between reads. See [local storage](../../../docs/database.md) for the shared Linux format.
- `interfaces_test.go`: Exercises narrow legacy selections, stale edits, lost interfaces, unauthorized transit and revocation in a disposable database.

- `managed_update.go`: Atomically check jobs, fence dispatch and recover a managed installation. ResumeLegacyUpdate restores a pending manual drain and clears the legacy installation flag together on the existing connection before the worker accepts claims. TestLegacyUpdateRecovery in pool_update_test.go checks repeated recovery and refusal on managed connections.
- `pool_update_test.go`: TestOwnerPoolWithdrawal verifies failed multi-pool expiry, retry and publication of reader heads after commit. TestPriorityClaimsAcrossPools and TestUpdateAcrossPools share an isolated four-pool backlog. Verify priority, worker-wide update exclusion, idempotent retry, lease resumption and deferral while any pool has work in flight. These tests do not install software. TestHashRecoveryEligibility checks the owner pin and withdrawal of user and service access between lookup and lease.

preferences.go commits a caller-bound admission digest with initial setup progress. Superseded IDs cannot become new transfers. TestMeshModelRetry exercises lost replies and conflicting retries. It also keeps the latest destination transfer revision per scope and tag. TestTransferReplicaAndMaintenance covers stale writes and safe maintenance with paused recipients.

`projects.go` removes a trial registration only when its ID and location still match. A mismatch requires operator inspection. Run the WorkspaceTrial tests in internal/app to check isolation.
- `relay_join.go`: stores device request blocks, isolated routing grants and alternate candidates under scoped local runtime keys. Enrollment cannot replace existing worker or personal state. The v1 alternate is updated atomically only for a later expiry. TestRelayHintFreshness in claim_test.go checks delayed and conflicting updates after reopening the database.

- `device_jobs.go`: stores a scoped requester outbox and owner-authoritative direct jobs. Uses the existing task schema and a distinct service. Current user, device, worker and pool permissions apply before admission. Status and cancellation require the originating device.
- `device_leases.go`: serializes bounded claims, expiry and result validation with the queue journal. Successful polls and owner-generated leases have durable references in local_runtime. TestDeviceJobFencing covers interruption, expired attempts, cancellation and loss of permission.
- `device_leases_test.go`: reopens an isolated database and tests exact expiry, reassignment, cancellation, permission loss, concurrent claims, per-reader retention and corrupt receipts.
- `queue_retention.go`: applies a signed pool_history policy at the named owner. Zero or absent retains all events. Positive values retain the recent window and each task’s latest revision. Ordinary writes and signed owner or executor withdrawals share the 64-revision boundary check. Each nonzero lease cleared by withdrawal generates one event. Repeated removal without a fresh lease generates none. TestPinnedWorkerClaim verifies signed offline catch-up and restart. TestMeshDeviceJobs checks retention on withdrawal through a relay.

In `claimed_workers.go`, `WorkerEndpointCurrent` checks a saved active endpoint before name resolution. `MoveWorkerAddress` compares that registration again after pinned login, rejects collisions and allows an identical concurrent move. Exercise stale and conflicting updates via the app’s `TestMeshWorkerNameRecovery`.

VisibleInferenceRecord uses the task list’s cancellation projection for individual user reads. RestoreInferenceRecord validates a terminal receipt before one conditional insert or update. An invalid digest cannot leave runnable work behind, and a different result cannot replace a sealed one. Verify with TestCancelledUnservedRequest and the application’s TestInferenceStopWithoutExecutor and TestInferenceExpandedReceipt.

TestSignedCompletionAfterRestart uses verifyCompactedLease in device_leases_test.go to recheck signed artifact references and active attempts after queue history compaction. The test advances the owner clock across lease expiry, rejects a stale completion and checks cancellation and retained outcomes on disposable SQLite data. After ordinary reopen, switch the stopped fixture to a verified backup and a separate directory. Repeat after reader revocation and require denial on the restored owner.

user_devices.go reserves pending-identity/v1 in local_runtime for an incomplete stopped-device identity save. The public sender, receiver and user fingerprints only identify a retry. FinishIdentitySave verifies the signed binding and commits the worker directory and pending record deletion together. An absent or changed record rolls back the transaction. TestInterruptedIdentitySave in internal/app exercises conflict, restart and retry.

WorkerReviewCurrent and ReplaceWorkerPin in `claimed_workers.go` use the same saved host, address, alternate, cluster, user, device-scoped administrator view and participation checks. The update repeats them atomically, rejects an address collision and clears the old hardware, inventory and usage observations. A stale review needs another comparison. TestApprovedWorkerReplacementPersists changes the alternate after the initial check and verifies a fresh approval across reopen.

SaveAlternate compares the reviewed registration, prior alternate and current administrator replica for this user and device within the write. SaveParticipationChoice also checks the previous participation generation and command ID for a new local choice. Keep replicated changes on SaveParticipation so signed ordering and retirement precedence survive delayed delivery. TestWorkerControlReview in internal/app checks local conflicts and offline saves. TestApprovedWorkerReplacementPersists checks competing registration edits.

WorkerSummaries counts the target and other active registrations when checking participation acknowledgements. PendingPause selects only an unacknowledged signed pause for that target. TestPauseOnlyWorker in internal/app checks the single-registration case and a stale retry.

- `remote_workspace_test.go`: Checks draft privacy, pending operation recovery, interrupted and completed save receipts, conflicting retry rejection and late acknowledgement after another edit, including a return to identical text under a new operation ID. TestSaveReceiptRestore checks separate backups, registration removal and the independent pending client draft. TestPendingSaveAfterRestart uses separate disposable client and owner databases on Linux and Android. It covers SQLite recovery independently of transport or display state.
- TestOnlyOneOwner and TestLostOrderingDeviceRecovery assign synthetic installation names explicitly so a generic OS hostname does not prevent login before the authorization checks.
