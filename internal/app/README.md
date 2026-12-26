# Application Runtime

This package owns the shared Apparat application runtime boundary.

It coordinates configuration, identity, persistence, modules, queues, services, and command dispatch before a GUI or headless adapter starts.

Phase 8 startup migrates one unambiguous root, locks ownership, initializes logs/SQLite/identity, composes services and REST, and publishes readiness last. Failures unwind in reverse order. One sequential five-second supervision loop probes mock services with cooperative one-second deadlines; late results are revision-fenced. Queries are shared directly by GUI/headless/REST. No HUD is owned here.

Every initialized runtime must create or replace `last_run.log` at `config.LastRunPath`, include that path in doctor diagnostics, and emit enough component-level events to debug startup failures without needing the durable JSONL history first.

## Boundaries

- May depend on `internal/domain`, `internal/adapters`, and `internal/platform`.
- Must expose mode-neutral application services to GUI, CLI, API, scheduler, and transport adapters.
- Must not import from `cmd/` or any package under `third_party/salvagecore`.
- Must keep GUI and headless modes as adapters around one runtime model.

## Source inventory

- `runtime.go`: Initializes and coordinates shared local application runtime resources. Every five seconds the initialized Linux worker supervisor allows three seconds for one local hash recovery attempt outside maintenance. Check hash_recovery_failed if work stalls.
- `runtime_test.go`: Checks runtime setup and routed device renames. TestRoutedDeviceRenameRecovery interrupts the relay after form selection and checks the local result, policy revisions and a stale submission using disposable devices.

- `queries.go`: Exposes transport-neutral node and service inspection plus local commands.

- `services.go`: Coordinates service intent, bounded probes and coalesced change hints.

- `cleanup_test.go`: Verifies every initialized startup stage unwinds resources before returning.

- `lifecycle_test.go`: Injects startup failures and checks shared state through actual adapters.

- `services_unit_test.go`: Tests service orchestration without SQLite, networking, GUI or real clocks.

- `preferences.go`: Exposes typed local preference queries and save commands on the owning runtime.

- `projects.go`: registers and reopens local project checkouts, with per-repo account references and device-local defaults.
- `projects_test.go`: Exercises registry idempotency, reopening, external edits, reconnection and preservation on removal. Set APPARAT_TEST_PHASE9_GITHUB=1 only when authorized to test the two real example repositories.

workspace.go resolves every command by registered project ID and coordinates draft recovery. project_tasks.go executes version 1 snapshot-text tasks and publishes digest-verified artifacts.

- `workspace.go`: Runs project-scoped workspace commands against the registered checkout. Local and remote rebases require the exact reviewed revision. TestLocalWorkspaceOffline rejects missing and obsolete revisions.

- `project_tasks.go`: Executes versioned owner-local text snapshot tasks declared by a project.

- `workspace_test.go`: Verifies editable working trees, selection isolation and durable workspace records.

- `workspace_save.go`: Records file transaction identity, base, outcome and rejection before allowing a replay.
- `claim.go`: Probes the selected worker and requests an explicit fingerprint decision on its discovery page, signs with both unlocked identities and records the acknowledged worker.
- `personal_pair.go`: Advertise on a granted profile and verify the selected sender key before submitting a five-minute identity request. Recover the receiver-bound bundle locally.
- `reconcile.go`: Coalesces peer sync after local activity, refreshes on the worker-configured interval, retries unavailable workers, and invalidates denied reader views. Explicit denials clear worker observations and prevent late status updates until the next authorized sync. Session expiry and transport failures preserve the last known state. TestMeshPolicyRecovery checks both devices through demotion, blocking and readmission. Capture beginWorkerReads before starting network reads. Under the runtime lock, compare the captured revision against the latest denial or readmission of the same user and worker. Inventory, capacity, roster, transfer progress and offline transitions use this check. These revisions are process-local because no outstanding call survives process exit. Durable replica resets remain separate.

- `cluster_pages.go`: Projects current worker governance and revision-bound commands. Revalidate the initiating reader and saved worker before policy edits or assignment saves. The first authenticated administrator can act before replication if the registration remains current. A revoked review cannot be reused after readmission.
- `cluster_task_pages.go`: Reads pool queue history and submits or cancels tasks.

- `pool_overview.go`: reads the current user's verified worker replicas and latest task states for a routing pool. Administrator views expand direct, public and group grants for approved users. Adding a user rechecks live governance and signs a revision-bound grant for the selected worker. Offline browsing shows the last synchronized state. Also builds People and groups, person, group membership and service access reviews using public fingerprints for colliding names.

- `worker_trust.go`: Reviews worker identity changes before login and resolves host account directories through authenticated worker sessions. Replacement reviews track the original access generation through login and commit. Withdrawal invalidates the answer even after readmission. A non-owner administrator also needs a fresh access response from the same independent peer after accepting.
- `worker_trust_test.go`: Verifies explicit consent and default rejection for the fingerprint comparison dialog. TestWorkerReplacementReview uses disposable worker keys and the real review handler to exercise refusal, address changes, withdrawal, readmission and acceptance. It needs local sockets. A stale review must preserve the latest saved address and key.
- `worker_confirmation_test.go`: TestIndependentWorkerConfirmation gives a separate device a temporary role on three test workers. It checks that an offline, demoted or unprivileged witness cannot confirm a new key through the relay. No real cluster access is needed.

- `project_hosts.go`: Resolves provider requests on their owning worker and retrieves remote checkout metadata. Evict an interrupted catalog connection and permit a retry only when all failed reads were transient. TestMeshCatalogInterruption covers denial and pin changes.

- `owner_workspace.go`: Routes remote project operations to their registered owner and keeps drafts on the editing device.

- `performance.go`: Runs private workspace captures away from the UI and the SQLite write path. Each paired command checks the active worker, cluster and administrator flag again before connecting. The worker enforces its own current permissions. Recording controls check the session revision under the recorder lock.

- `runtime_identity.go`: Handles identity setup and locks for a running node.

- `workspace_catalog.go`: Reads bounded VS Code JSONC catalogs on the checkout owner without running their commands.

- `workspace_terminal.go`: Maps terminal viewing and control to separate explicit grants on the project owner.

- `workspace_cache.go`: Keeps a bounded client cache of recently verified owner reads. Reconciliation evicts credentials whose role changed for the same user, device and worker. TestWorkspaceLoginDuringDemotion in owner_workspace_test.go covers an older login finishing after demotion and a separate unaffected worker.

- `workspace_live.go`: Subscribes while a directory or terminal is visible. A failed live watch discards its cached client before reconnecting, so worker restarts obtain a new device-bound session. Cancelling the view leaves the shared client intact. Up to 16 readers share one live connection per cached worker session. The session replaces its selection on membership changes. It retries a missing resource separately and signals withdrawal only to affected views on supporting peers. TestOwnerWatchCapacity checks that a deep selection cannot evict a healthy legacy view. TestMeshSharedDirectory checks a stalled reader, one owner notification and idle release. TestMeshWatchMissingDirectory and TestMeshTerminalRevocation check independent recovery.

- `owner_workspace_test.go`: Verifies scoped remote operations on an actual SQLite registration and working file.
- `mesh_workspace_linux_test.go`: TestMeshWatchWorkerRestart requires a fresh snapshot and a subsequent file event after the owner listener restarts with the same pin. TestMeshProjectTaskRecovery checks approval, a lost route and immutable snapshot retrieval with a stable run ID. TestMeshTerminalResume requires Linux Bubblewrap and a user systemd session. It follows a live isolated shell onto a backup device and checks the command counter without reissuing the original input. TestMeshTerminalRevocation withdraws control and view independently and waits for the owner to end the shell. Both shell tests skip when isolated namespaces are unavailable.

- `workspace_roles_acceptance_test.go`: Exercises signed role changes, paginated registrations, nested file access, disk-verified saves and revocation through two direct worker APIs and a third behind a relay. Blocking the member must close the directory stream on the next change. The review helper in owner_workspace_test.go warms the file cache before demotion and verifies that a read-only comparison cannot rebase a private draft. A fresh administrator read recovers the original base.

### Shared chat sessions

- `chat.go`: exposes trusted in-process create, inspect, submit and complete operations on an initialized GUI or headless Runtime. Pass a registered filesystem checkout ID, stable session/turn ULIDs and the project or global scope. The owner-local terminal interface accepts an explicit repository. Cluster planning uses a private user-scoped artifact store. Duplicate delivery returns the original turn. A changed payload or a second outstanding turn on the same session returns an error. Other sessions can independently await replies. A pending turn holds no execution slot.
- `chat_test.go`: exercises owner registration, concurrent retries, restart, reply correlation and preservation of externally changed transcripts. Run through the governed Go test entrypoint for this package. Remote grants, provider dispatch and presentation belong to later harness work.

- `chat_model.go`: claims a new inference job before dispatch, resumes the turn on a correlated result, and fences cancellation and conflicting redelivery. DriveChat performs no provider I/O while holding the workspace lock. If it returns a pending session, inspect the last step for its job ID. A queue adapter can return nil on acceptance and later call DeliverChatOutput and DriveChat for continuation. Use a stable route per endpoint/model/policy. Only trusted owner-local code should invoke these methods.
- `chat_prompt_test.go`: verifies stable instructions, file selection and the readiness exchange.
- `chat_prompt.go`: constructs the stable prompt, project-root instruction loading and fixed readiness exchange. The owner prefers AGENTS.md over agents.md. Missing instructions are optional. Read or size errors stop dispatch. Changed instructions invalidate the packet digest for reconstruction of a pending job. Reconcile by its original job ID.
- `chat_tools.go`: builds function declarations and ordered conversation history, including earlier tool results. The initial read-only projects tool reports registered IDs, names and owners, scoped to the current checkout or the owner-local terminal registry. Cluster global sessions query the member-visible catalogs on enrolled workers. Tool lookup, argument failures and output remain correlated to each call.
- `chat_model_test.go`: exercises duplicate dispatch, asynchronous recovery, tool visibility, multi-turn replay and cancellation against a temporary registered checkout.


A new interface uses CreateChat/Chats/Chat to manage transcripts and SubmitChatTurn to accept a message. A completed submission is ready to display (the exact phrase “list projects” is handled locally). Otherwise call DriveChat with the session address, a stable route ID and a ChatProvider. The built-in catalog declarations are projects and list_chats. Project chats see their own registration, and the global scope can page the owner-local registry. Both scopes list transcript descriptions only for their owning repository.

For a queued provider, Dispatch returns a nil output after acceptance. DeliverChatOutput records the eventual completed assistant response and tool receipts, then DriveChat resumes from the owner revision. OutstandingChatRequest reconstructs a pending packet and checks its digest before provider reconciliation. If its contents have changed, inspect the stored job ID. StopChatTurn fences late callbacks. Known provider rejections end the turn; transport ambiguity preserves it. The non-streaming packet builder budgets 128 KiB of normalized JSON and 4096 completion tokens, retains whole recent turns and reports an oversized active turn. Model-specific limits and tokenization remain provider configuration concerns.
- `inventory.go`: polls admitted workers independently of policy replication, reads local observations, and configures the selected worker's loopback port through an administrator session.
- `inventory_reconnect_test.go`: verifies worker database reopen, persisted loopback configuration, and automatic inventory reads by a second authenticated device.

- `model_choices.go`: Resolves chat choices at the project owner or from a user's cluster default replica.

- `model_watch.go`: Follows model invalidations on currently accessible workers. Reconcile both subscriptions every ten seconds and replace changed endpoints. TestModelWatchMigration in inference_recovery_test.go checks a live move with the same worker pin.

- `workspace_agent_chat.go`: creates and reads project-scoped repository transcripts and accepts model-bound turns through the local and authorized remote workspace command. Filesystem checkouts support these sessions. Legacy threads and document-provider checkouts retain their existing workspace records.
- `inference_pool.go`: handles authenticated inference commands, worker roster installation, RAM claim checks and durable ownership/result transitions.
- `inference_worker.go`: selects model-compatible work, confirms with every roster member, records applied ownership and dispatches through loopback Ollama. A lost provider result seals the original job as indeterminate. The chat owner can then schedule a new model attempt from its frozen packet.

- `chat_work.go`: Reconciles pending owner turns and delivers correlated results.

- `global_artifact.go`: Authenticates global session mutations and publishes transcript revisions.

- `planning_snapshot.go`: Loads private local session history, transcripts and outstanding changes for display during a worker refresh.
- `planning_client.go`: Reads replicated planning sessions, combines outstanding validator IDs from known workers for planning_checks.go and posts durable commands. For queued changes to existing sessions, consult the local writer record and then the replicated home before using roster selection. Retain the outbox entry when the home cannot be read or contacted.

- `inference_roster.go`: Derives claim participants from authenticated worker registrations and preserves remembered peers across disconnects.
- `inference_acceptance_test.go`: Exercises independent TLS workers, full-roster agreement, priority, restart, global replication and optional live Ollama execution. The synthetic direct and routed cases check executor-specific rates and exclude cached tokens and mismatched digests. TestMeshAgreement disconnects the client during peer dispatch and checks for one project reply after reconnect.

- `inference_views.go`: Shows user-scoped inference task inputs, outputs, status and IDs in each pool.

- `inference_observer.go`: Tracks slot occupancy, waiting eligible jobs and peer round observations and emits coalesced WebSocket hints.

- `inference_recovery_test.go`: TestInferenceAgreement and TestMeshAgreement replay an older accepted turn after the same user queues a new turn and require the new entry to remain unsent. TestClientClaimRestart checks a cold executor with two disconnected validators, a missing packet, conflicting reservations and matching receipts. Also tests a missing validator, indeterminate provider recovery and a replicated transcript larger than one HTTP envelope.

- `global_projects.go`: Federates visible project metadata across the validator roster and reports unavailable workers in tool results.

- `inference_intake.go`: Accepts global turns durably before writer availability or inference dispatch. Background reconciliation forwards each receipt to the session home and retries interrupted deliveries.
- `inference_maintenance.go`: Coordinates updater withdrawal with the current peers. A returning worker reconciles durable job receipts before voting again. Missing acknowledgements keep the transition pending.
- `inference_upgrade_test.go`: Exercises automatic singleton discovery, an existing GUI outbox entry, duplicate submissions, a subsequent worker join and execution during a planned update. TestWithdrawnSnapshotRecovery checks a fenced SQLite restore, interrupted catch-up and changed survivor endpoint. Reusing an already released generation must leave the stale copy unable to vote.

- `inference_preview.go`: Keeps transient output and generation phase on the executing node until dispatch completes.

- `preview_client.go`: Resolves a pending job through its authenticated replica and connects viewers directly to the pinned executor.

- `chat_terminal_wait.go`: Validates chat terminal callbacks and limits their owner-side waiting time.
- `chat_terminal_callback.go`: Reconciles outstanding terminal command receipts into their originating chat after the view closes or the app restarts. A dedicated poller limits concurrency to four, records the first result before delivery and never relaunches a command. TestTerminalCallbackRestart checks a lost acknowledgement and expiry.
- `chat_terminal_wait_test.go`: Checks that a command can be approved days later, caps its execution wait, rejects malformed requests and stale or duplicate callbacks, and expires unanswered screen observations. The agreement fixtures also reopen a reader with a cached transcript, retry a pending terminal completion and rename after the home reconnects, and check that a repeated reply creates no extra revision.
- `chat_terminal_cluster_test.go`: Exercises both chat scopes through the authenticated worker API and verifies suspension, correlated tool results and resumed inference.

- `global_pool_priority_test.go`: holds two matching providers busy and verifies that the first released slot serves global chat ahead of older project work while a worker matching neither tag nor digest stays idle. TestMeshPoolBacklog switches twice between pinned relays and measures dispatch across a full page of incompatible jobs. Custom pools can carry enrolled hash tasks. Inference admission accepts the four default pools.

- `planning_hosts.go`: Resolves authenticated planning replicas and reports failed host reads alongside usable results.

- `inference_delivery.go`: Rebuilds the claim table for inference_pool.go, flags queued client jobs for inspection and records unanswered votes. Selects claim participants and delivers completed inference receipts to returning replicas independently of the executor slot.

- `session_titles.go`: queues tool-free naming inference against fresh worker inventory. The owner applies a short single-line result only while the fallback title matches.
- `title_model_download.go`: asks authenticated administrators’ worker connections to ensure the chosen model through each node’s configured loopback Ollama. Failed downloads retry on a later inventory refresh.

- `title_model_download_test.go`: verifies administrator-only title model downloads with a loopback Ollama fixture.

- `planning_checks.go`: records failed session reads, outstanding worker claims and progress waits. Confirmed reads and correlated job transitions update the original child item.

- `chat_fork.go`: Copies the authoritative transcript through a selected assistant reply to a new project or private global session. Owner-side title allocation and stored source identifiers support numbered names and idempotent retries.

- `chat_bindings.go`: Supplies the shipped chat role map and bounded session facts. The owner snapshots terminal placement and observed shell mode on turn or result intake. Only the worker serving a model call supplies its executor ID. Unknown values remain explicit.

`TestGlobalShellPlacement` replays a synthetic global chat containing a project registration, a successful isolated-shell open and an empty checkout survey. To review an installed model's answer, set `APPARAT_ROLE_TEST_ENDPOINT` to its loopback Ollama `/api/chat` endpoint and `APPARAT_ROLE_TEST_MODEL` to its tag, then run `python3 scripts/build_gate.py -- go test -v -count=1 ./internal/app -run '^TestGlobalShellPlacement$'`. Review whether the answer distinguishes the shell from the named host and identifies the missing host-level evidence. The fixture sends synthetic data only and executes no model-requested tools.

- `chat_takeaway.go`: completes legacy batch review jobs already in flight when a session upgrades. New tool results use the per-result workflow below.

- `chat_knowledge.go`: read-only list/read dispatcher for bundled articles and session-scoped sources.
- `knowledge.md`: release handbook. Each second-level heading is a stable tool path, followed by its reusable summary and procedure. Test graph links and provider routing with TestKnowledge.
- `chat_knowledge_test.go`: checks article discovery from the root, scoped and unavailable observations, approval boundaries, prompt citations and seven recovery scenarios. Set APPARAT_KNOWLEDGE_TEST_ENDPOINT to the full local chat completions URL and APPARAT_KNOWLEDGE_TEST_MODEL to an installed chat tag for TestKnowledgeOnboardingModel. Its three optional synthetic replays check onboarding, mesh troubleshooting and typed decision selection. Only knowledge calls execute. TestKnowledgeRecoveryModel uses the same environment to require the relevant article and a structured choice for each of seven synthetic cases. TestKnowledgeProjectRecoveryModel repeats the seven cases with a synthetic project session and valid checkout ID. The model chooses the article using the ordinary tools. After the required read, the test removes tools, repeats the original question with no answer key and supplies both choices as a JSON string enum. This is a separate comprehension check after retrieval. Ordinary chats do not add that second question. A pass establishes the bounded choice only. Keep free-form results separate. Allow three minutes per case. An unexpected tool aborts that case. No generated text is printed. A skipped replay gives no model evidence. TestKnowledgeProjectScope checks separate registrations and a missing project ID with a disposable database. TestDecisionGuide compares all four embedded example triples against the provider schema and the guide.
- `tool_fork.go`: per-result child excerpt dispatch, answer and parent assessment. Private receipts retain attempts, model output, metrics, source ranges, timestamps, validation failures and packet/output digests; operational telemetry uses stage and job metadata. The child sees complete numbered lines within a 24,000-byte display budget. A truncation marker scopes any absence claim to those lines.
- `tool_fork_test.go`: excerpt integrity cases and a local onboarding-page regression and optional live short procedure, absent-evidence, false-answer and denial evaluations. Set APPARAT_FORK_TEST_MODEL and APPARAT_FORK_TEST_ENDPOINT for TestLiveToolFork.

- `inference_cancel.go`: propagates owner-scoped cancellation and interrupts the matching provider context. Reconciliation retains outstanding cancellation work across disconnection.
- `pool_enrollment.go`: Applies administrator execution choices and refreshes the acknowledged policy replica.
- `device_participation.go`: Reconciles signed device participation changes and handles offline pause and pinned resume.
- `inference_participation.go`: Computes the active voting revision from signed choices and restores completed calls without a provider dispatch.
- `pool_enrollment_test.go`: Exercises signed pool changes at the initial GUI authority and verifies independent execution and submission eligibility. TestPolicyPeopleTargets and TestPolicyReviewWithdrawal cover duplicate names, readmission, ordering and paused worker edits. Check TestAttachedPolicyWithdrawal alongside the direct adapter. A worker rename opened before denial must leave the policy head unchanged after readmission.

- `global_host_grant_test.go`: Verifies worker-side denial, explicit grant, real terminal startup and revocation for global chat through the authenticated workspace role matrix.

- `chat_approval.go`: Routes chat decisions to the transcript writer and reconciles execution on the terminal host.

- `chat_approval_test.go`: Checks authenticated device handoff, competing decisions and one real shell execution on a separate worker.
- `retirement.go`: Confirm an exact saved worker, require signed acceptance on a survivor and test stale replay, membership and self-protection. An unavailable survivor leaves the operation unconfirmed. Run TestPermanentWorkerRetirement.
- `retirement_test.go`: Verify irreversible voter withdrawal directly and through a relay. The routed case recovers a signed pause after disconnection and rejects a stale resume after removal. checkOfflineMarker restores two database copies in private directories. It applies the signed withdrawal to the older copy before checking the filtered roster and registration refusal across reopen. No restored listener starts. TestPermanentWorkerRetirement uses generated local identities.
- `worker_paths.go`: Verify an alternate address per saved worker. TestOverlayFallback exercises a failed primary path and identity mismatch.
- `decision_tool.go`: Freeze a deterministic System One child job on the chat owner and verify typed results before handing them to the agent. TestDecision covers durable execution.
- `model_setup.go`: Serializes administrator model orders, checks, status and cancellation. A restart interrupts active transfers and retains completed receipts. The destination checks an immutable admission digest before acknowledging a retry. TestMeshModelRetry checks two independently routed clients across listener and pool restart. Checks active setup authority once a second even when no bytes arrive. A cancelled persistence call leaves the queued command and its original ID intact.
- `model_native.go`: Stages and compares text manifests before applying a native default to a new download. Verify source digest, readback and temporary tag cleanup with a loopback fixture.
- `decision_tool_test.go`: Runs synthetic System One jobs over the authenticated worker API. Check single dispatch and setup deduplication with TestDecisionAgreement. TestDecisionGuide rejects inconsistent answers for all four guide examples. TestDecisionBounds checks request size, question counts, malformed input and model availability without a provider.
- `mesh_test.go`: Exercises pinned authentication through an intermediate GUI after the saved port is lost. The routed role fixture verifies the mesh path and device before exercising member permissions. TestMeshWorkerPortRecovery restarts the same worker listener on a new port and checks that an impostor cannot replace the saved address. Run TestMeshReconnect and TestMeshAgreement with loopback available. The latter exercises four pools, contention, restart, global and project recovery through an isolated GUI. TestDecisionAgreement uses the same route for synthetic decisions and setup orders. TestMeshHashRecovery uses a disposable worker, signed pool enrollment and an owner-seeded pending task to check cancellation, queue cursors and verified result retrieval after a relay outage. TestMeshHashRecovery also checks that the reader installs both task states through signed sync after relay recovery.
- `mesh.go`: Accepts scoped transit streams, rechecks caller and target access after the downstream dial, verifies neighbor keys and limits stream lifetime, request size, duplicate IDs and concurrency. Watch the immediate peer, local device and target for a committed exclusion during each routed connection. Discard stale candidates before ranking and close active sockets on withdrawal. Reinstatement requires a new connection.
- `mesh_routes.go`: Derives transient paths from local membership and signed device bindings. Keep the last failed search position for five minutes and successful paths for 30 seconds. TestMeshSilentNeighbor checks that a stalled TLS handshake leaves time for a second relay to authenticate the same worker during one read. TestMeshSearchRecovery checks the four-neighbor limit and retry order. Run TestMeshReconnect with isolated endpoints to check final worker authorization after a saved address fails. Interactive lookups read only the selected cluster and owner, exclude peers from denied worker replicas and keep the pin for reauthentication. After TCP failure a personal desktop checks private candidates for its own saved name and rechecks the registration after dialing. Keep dedicated grants and worker relays out of this fallback.

Model setup stores terminal phases in local_runtime. TestDecisionAgreement checks durable readiness and rejects unsafe sources. The delivery loop handles roster skew by replaying only authenticated terminal records. Exercise TestMeshAgreement and compare receipt IDs before and after reconnection.

- `local_window.go`: Wakes local display subscribers only after committed changes.
- `local_window_linux_test.go`: Tests direct and socket clients, delayed display retries, read-only reconciliation, replay after restart and cancellation with temporary SQLite databases.
- `local_process_linux_test.go`: Kills a disposable second process after commit and verifies root locking, recovery and duplicate suppression through a fresh endpoint. TestPersonalSessionBoundary checks that attached wide clients receive remote history with an active selection and reject a different user.
- `desktop_service.go`: Supervises OS-protected device unlock and existing transit grants for an explicitly selected non-worker desktop service. Retries without prompting. TestDesktopFirstUnlock verifies that personal setup wakes the supervisor before its retry timer without changing the network grants. Driver registration moved from runtime.go to services.go to keep lifecycle code within the size limit.
- `desktop_service_test.go`: Proves an OS key wait preserves the installation, locked personal sessions permit scoped transit through explicit pairs or worker sync, and removed or paused peers lose access. TestDesktopRelayLockedPerson interrupts active inference, checks backup routing and total loss, then verifies one execution after both paths recover. Its cancelViaBackup case retries a failed stop on the backup, repeats it and requires a cancelled result on the primary with one provider call. Also rejects invalid service flags.
- `desktop_transit_linux.go`: Owns Linux desktop transit reconciliation. Intersects active profiles with retained inbound and transit permissions, closes revoked streams and retries unavailable interfaces. No automatic grants or worker listeners. TestTransitListenerFailureAtCapacity checks listener replacement with 16 occupied slots. TestTransitMixedWriters checks CLI withdrawal and desktop restoration. TestLocalDiagnosticReview covers a loopback change during approval and after token issuance.
- `desktop_transit_other.go`: Keeps desktop forwarding unavailable on unsupported hosts.
- `desktop_transit_linux_test.go`: Exercises real ephemeral loopback listener ownership, withdrawal and refusal of wildcard and unassigned addresses.
- `packaged.go`: Owns one app-private runtime across mobile Activity recreation. A failed start is retryable. Refuses another root and keeps process shutdown independent from view pause.
- `packaged_test.go`: Exercises lock contention, eight concurrent attachments, profile isolation, process shutdown and restart with a temporary database.
- `desktop_personal.go`: Verifies signed Linux GUIs or asks for explicit local consent before unlocking identities. Last-client release drops the personal key while retaining existing device protection and relay eligibility.

The standalone daemon selects worker authority explicitly before initialization. The update event writer conveys notifications only. Display, desktop relay, mobile and maintenance modes do not enroll workers. Backup and restore suppress live background operations. Test worker eligibility in internal/config and run the local process tests with the race detector. The Linux personal attachment experiment runs the original key dialogs on the daemon desktop. A user service without graphical access can relay but cannot approve personal clients.
- `background.go`: Starts authorized inventory, chat, inference, discovery and mesh loops. A managed worker uses its existing explicit grants, the shared transit supervisor and coordinated updates only.
- `enrollment_linux_test.go`: Exercises pairing-only client admission and forced reauthorization over a private socket using a synthetic receiver and disposable credentials.

- `managed_update.go`: Coordinate maintenance across durable work, model setup, shells and peer claims.
- `model_transfer.go`: Serves bounded verified component ranges to active pinned peers, follows transfer replicas and imports from a selected local source. Check authorization, network changes, session loss and integrity failures.
- `model_progress.go`: Persists and publishes versioned setup states. Interrupted transfers retain partial files for explicit retry. Exercise cancellation, reconnect and out-of-order status delivery. A cold console compares the worker revision with its user-scoped SQLite replica before accepting a watch event. Equal revisions preserve the first observation.
- `model_transfer_test.go`: Tests pinned worker transport, missing membership, removed files and streamed registry progress. TestMeshModelRetry interrupts a synthetic download, restarts the worker pool and listener, cancels the retry and injects stale snapshots. It uses a local mock registry and skips if the worker disk threshold is unmet. The two consoles must see each transition in memory and in SQLite through their own subscriptions. The driver reads the destination independently. TestMeshModelRetry also checks signed pause and delayed snapshots after a cold client restart.

`workspace_live.go` forwards explicit worker denial to the visible client and retries ordinary interruptions. Check `TestPersonalSessionBoundary` for local delivery and `TestMeshTerminalRevocation` and `TestMeshWorkspaceSaveRecovery` for routed denial and durable drafts on Linux.

- `mesh_load_linux_test.go`: Uses disposable Linux owners and loopback bridges. Run `TestMeshWorkspaceLoad` for paginated catalog and Git timings and `TestMeshTerminalFanout` for eight concurrent readers recovering an owner update across a relay interruption. The latter requires isolated terminal namespaces. Measurements describe this fixture only.

`mesh.go` cancels accepted streams on listener failure before joining their handlers. `TestTransitListenerFailureAtCapacity` in `desktop_transit_linux_test.go` fills the sixteen slots, checks overflow closure and verifies supervisor recovery without editing grants.

The knowledge declaration comes first in `chat_tools.go` and points to setup, mesh troubleshooting and queue recovery. The prompt separates procedure retrieval from the final answer format. The deterministic replay provider lives with the prompt tests. Installed-model failures distinguish a missing provider response from missing calls. Verify all three paths in each scope with `TestKnowledge`. `TestSharedChatPrefixFingerprint` in `chat_prompt_test.go` covers the serialized declaration and `TestChatPrimingPrefix` checks shared prefix reuse. The optional installed-model test verifies article selection and decision arguments without issuing a decision.

- `mesh_policy_test.go`: TestMeshPolicyRecovery checks independent administrators, full queue and receipt pages, disconnection, local restart and removal of stale administrative state. It also checks blocked membership on both idle streams. TestMeshIdlePause and TestIdleWorkerLock check the same streams on pause and key lock. TestMeshPrivateStreamPause requires idle workspace and preview connections to close without a permission denial. TestModelAccessWithdrawal checks a second administrator losing access mid-stream and a failed cancellation write. Uses disposable SQLite databases and loopback relay sockets. Run through the build gate with race detection.

- `workspace_trial.go`: Owns a time-limited, disposable checkout for operator-led workspace acceptance on an initialized worker. Cleanup is scoped to its generated directory and registration. TestWorkspaceTrial covers cancellation, registration replacement and cleanup.
- `workspace_trial_test.go`: Exercises the temporary project against an isolated SQLite owner and preserves a preexisting registration.

- `device_requests.go`: holds the five-minute Cluster inbox. Admission, listing and decisions prune expired and disconnected entries. The response also checks the displayed wall deadline after suspend. TestDeviceRequestInbox and TestDeviceRequestExchange cover both request purposes.
- `device_exchange.go`: binds a decision to its TLS session.
- `device_setup.go`: receives the approved grant or password-protected identity on a stopped installation.
- `relay_grant.go`: restricts a device-only relay to approved callers and pinned final workers.
- `mesh_hints.go`: carries a signed, expiring alternate hop on compatible connections. A hint cannot authorize service access.
- `device_requests_linux_test.go`: verifies single-use Cluster decisions, exact expiry, restart-safe blocks and real TLS enrollment with isolated accounts. TestDeviceRequestExchange cuts each approved response, rejects partial data and requires a new decision. TestMeshSearchRecovery checks the four-attempt cap and authentication through a fifth candidate on retry. TestMeshRouteCache checks expiry-ordered eviction at 256 entries and delayed failure handling.
- `mesh_device_jobs_test.go`: TestMeshDeviceJobs checks 4,096-byte escaped local and delegated inputs, matching results, exact retries and one extra byte over transit. It runs the owner job and lease protocol over authenticated transit, checking withdrawal, wrong executor, retry, signature, cancellation and read recovery with isolated stores. TestOfflineHashAssignment reopens the worker database with a disconnected requester, checks locked keys, observes two supervisor ticks without HTTP and retrieves both results over transit.
- `device_jobs.go`: polls explicitly enrolled hash owners on the active roster. Stops on shutdown, skips withdrawn peers and retries a lost response with the original identity. TestMeshDeviceJobs checks route and permission failures.

Inventory and model watches pass successful status replies through observeWorkerStatus. Protocol 2 is required to use the report. A different version replaces the display with an incompatibility marker and leaves the last durable progress untouched. Roster hints require a compatible response before promotion. TestMeshModelRetry covers a higher incompatible revision then a delayed compatible report.

TestMeshStreamLimits uses virtual time and paired sockets to check one-way activity, two-minute idle expiry, the five-minute deadline, cancellation under backpressure and the 32 MiB boundary at 8 MiB/s after a 256 KiB burst per direction. TestMeshReplayCapacity fills 2048 entries and verifies slot reuse only after expiry. Run with TestTransitListenerFailureAtCapacity on Linux. These checks measure enforcement independently of actual network throughput.

TestMeshRosterCompatibility uses a second authenticated listener with a selectable protocol. A successful login alone cannot authorize roster propagation. Only the supported status and matching membership followed by a saved registration promote a candidate. Existing workers remain in durable membership on a temporary failure.

The role map in chat_bindings.go directs questions about Cluster Status to knowledge/apparat/networking/troubleshooting. TestSharedChatPrefixFingerprint measures the common JSON prefix including tools and the ready reply. TestKnowledge checks the compatibility article in each scope. The optional TestKnowledgeRecoveryModel case compatibility requires the model to read the article before answering and refuses other tools.

In `worker_paths.go`, active saved names get a two-second resolution and login budget before transit. Test the address filter, probe, stale update and fallback with `TestWorkerNameCandidates`, `TestMeshWorkerNameRecovery` and `TestMeshNameFallback`. `TestMeshRefreshCost` counts inner connection bytes for direct and relayed inventory, status and a quiet subscription. It excludes outer relay overhead and route search.

- `mesh_reports.go`: Binds each negotiated route report to the existing TLS neighbor and request nonce. It ranks eligible peers by observed distance and locally measured setup cost. A failure withdraws the sample. A newer concurrent success wins. Test with the route report, relay move, full refresh and cache cases. `TestMeshBridgeMove` maps disposable loopback ports by pin and registered address. Its injected DNS results do not change real interfaces or authorize arbitrary forwarding.
- `mesh_reports_test.go`: Exercises origin and nonce validation, expiry, delayed outcomes, isolation, path bounds and deterministic report ranking. TestMeshReadPhases alternates direct and saved-address login in both orders. Check the same authenticated identity and three transport events. Use non-race runs for latency comparisons.

The inventory loop and TestMeshFullRefresh call the same refreshInventoryCycle. Compare cold and cached HTTP attempts with the terminal worker-inventory event. TestMeshPoolGrants in pool_enrollment_test.go uses two independently routed identities, all four inference pools and an isolated provider. It verifies private task reads and selection after withdrawal and restoration.

TestInferenceAgreement and TestMeshAgreement use verifySlotDuringWait in inference_acceptance_test.go to execute a second synthetic job on the owner before resolving each terminal callback. The optional live-provider path omits the extra jobs. Fail if either replica cannot verify the executor or the expected completion.

- `inference_receipt_test.go`: TestInferenceReceiptPartition drops an owner or voter after provider start. The subprocess-only TestReceiptExecutorChild exits without cleanup after sealing the output. The during-provider case kills only the test child before an answer, requiring an indeterminate restart receipt. Two fresh SQLite and key sessions check redelivery at the changed endpoint and durable acknowledgement. Run on disposable databases and ephemeral pinned listeners. A lost pending result, changed claim, repeated invocation or missing replica fails the test.
- `diagnostics_linux.go`: Opens an ephemeral listener bound to lo only on local request with an active explicit loopback grant. Recheck the grant per request and close accepted connections after withdrawal. ReviewDiagnosticToken rechecks both unlock sessions after native confirmation.
- `diagnostics_linux_test.go`: TestLocalDiagnosticService exercises the real local owner channel, credential issuance, shutdown, restart and grant withdrawal using a disposable Linux runtime. No live installation is required. TestLocalDiagnosticReview checks the personal lease, cancelled rotation, interrupted consent and actual bearer reads.

TestInferenceStopWithoutExecutor checks live and reopened reads for a stopped, incompatible job. TestInferenceExpandedReceipt adds a third worker after the original two peers finish. The executor can retry the same receipt while altered receipts and other senders are refused.

TestMeshDocumentedFrames checks the guide request against the meshRequest encoder, then checks nonce replay, the synthetic acknowledgement payload and expiry with the production admission and report logic. Its empty binding cannot authenticate anyone.

- `attached_recovery_linux_test.go`: Run TestAttachedMeshSaveRecovery and TestMeshWorkspaceSaveRecovery on Linux. TestAttachedClaimOutcome checks refusal, changed authority, generic failure and success over the personal socket. TestAttachedDraftLock verifies draft recovery after a personal lock and fresh consent on the same daemon. For the real 30-minute deadline use `APPARAT_TEST_DISPLAY_EXPIRY=1 python3 scripts/build_gate.py -- go test -race -timeout 35m -count=1 -run "^TestAttachedDraftExpiry$" ./internal/app` on Linux. Keep the host awake and allow local sockets. An early disconnect, retained authority or missing edit fails the run. A disposable client loses its route with a 64 KiB pending edit containing JSON escapes and a final four-byte character. Reject an extra byte without replacing the pending draft. Compare the direct runtime with a consented personal display after database and socket replacement. Fail on inherited permission, lost draft, stale write or changed checkout after replay. TestAttachedPolicyWithdrawal repeats the ordering and device assignment checks over a personal display lease.

- `attached_approval_linux_test.go`: TestAttachedTerminalReconnect checks two distinct jobs after a remembered command, including duplicate decision delivery and one execution per job. It interrupts the only relay while a synthetic project or global terminal question awaits review. A replacement display on a backup route must show the same question and accept exactly one answer. The global case also checks the selected history. The reply case launches no shell. The approval case starts a disposable Linux shell, submits approval twice and checks one marker and one result. The project case needs bubblewrap and the global case uses the host account in the disposable checkout. The withdrawal case revokes the device between approval and execution. The callback case drops the route before result collection and repeats delivery on reconnect. Run TestAttachedTerminalReconnect with the race detector and check for skips.

- `mesh_queue_pages_test.go`: TestMeshPolicyRecovery leaves one of two disposable clients behind while the owner cancels 65 tasks and compacts history. Verify denial on demotion, rejection of a delayed snapshot after blocking, identical final observations on fresh authorization and removal on the next downgrade. For the longer test set `APPARAT_TEST_QUEUE_CYCLES=1` to submit and cancel 577 tasks. Each client must resume from a partial cursor after its bounded reconciliation cycle. Run TestMeshPolicyRecovery and TestAttachedPolicyRecovery with race detection against synthetic identities.

- `mesh_queue_recovery_test.go`: Compare a separately restored reader against the owner after demotion. Confirm the original queued rows before sync and their durable removal after reopening the restored database. TestWorkerReadIsolation checks unrelated user and worker scopes, stale sync completion and a delayed denial. TestMeshRosterCompatibility rejects a stale directory hint after reauthorization. TestMeshPolicyRecovery checks delayed progress and inventory in memory and in SQLite on both consoles. TestMeshOrderingRecovery checks confirmed recovery over a paired route, stale ordering attempts, explicit revocation and receipt verification after reader restart. TestMeshOrderingRecovery also verifies that denial hides the signed device roster without removing the login pin.

TestPackagedForeground in packaged_test.go runs the personal peer observer group against a disposable pinned worker. Pausing cancels policy reconciliation, remote inventory polling and model watches without changing the service or installation key. A rapid pause/resume drains all previous observers before starting another group. Check that current status returns, subsequent invalidations arrive, repeated visibility does not create another group and shutdown during pause completes. Explicit jobs and listener lifetimes are independent.

TestPackagedPausedInventory stalls a disposable TLS connection, cancels the inventory cycle and checks that the last observed inventory and busy state survive. Explicit access denials remain authoritative. A pause must not turn into a retry warning or a lost worker.

- `workspace_capture_linux_test.go`: TestMeshConcurrentWorkspace measures competing client reads and verifies conditional edits with two device keys. TestMeshWorkspaceCapture matches a synthetic owner read on both sides of the relay, checks local fallback, recording, reopening and a cancelled export callback. Run with the race detector. The callback substitutes for the Android picker.

device_setup.go handles retries of an interrupted identity receipt for a stopped installation. Before contacting the sender it checks an existing user against the pending save. Require new approval, the original pin and local password verification. TestInterruptedIdentitySave in enrollment_linux_test.go uses conflicting worker names to check rollback, restart, wrong principals, preserved encrypted bytes and completion.

The project task owner measures admission once after ReserveEntry succeeds and completion after attempting the final run write. TestMeshProjectTaskRecovery checks that a replay after losing the relay returns the original artifact without a second timing pair. TestMeshTaskHistory covers the Apparat, VS Code and launch groups, unsupported definitions, a removed task, run paging, failures and redacted capture output on a disposable checkout.

- `model_process_linux_test.go`: Runs TestMeshModelProcessRecovery with a loopback registry, ephemeral keys and two relay clients. TestTransferWorkerChild is the isolated worker. The test kills only this child after both caches persist progress, then verifies interruption, retry and durable cancellation across two restarts. Two private Linux display clients read their worker directories concurrently after each watch checkpoint. After the second restart compare direct and fresh routed responses with both displays. It skips when worker disk admission fails. No live model or service is modified.

- `task_process_linux_test.go`: TestOwnerTaskProcessRecovery interrupts the completion write on a disposable owner using an SQLite trigger, exits the test subprocess without shutdown and checks startup recovery. The old ID must remain interrupted and unavailable for artifact access. Only a new approved ID may return the updated text.

worker_paths.go keeps one sign-in sample per user and worker in memory. Capture the final dial's reported relay count and elapsed time only after approved login. TestOverlayFallback checks a direct alternate. TestMeshReconnect checks one and two relays. TestWorkerReadIsolation covers delayed and unapproved replies.

TestTerminalInputHandoff in chat_terminal_wait_test.go binds a disposable global session after preparing local input and resize. workspace_terminal.go checks the private display's expected checkout before selecting a terminal owner. A stale request must fail without a worker call or shell. See the private terminal request in docs/api.md for older peers.

- `performance_linux_test.go`: Exercises paired diagnostic capture withdrawal through a private attached display, stale recording controls and duplicate worker names. Run TestAttachedCaptureWithdrawal and TestCaptureNames under the Linux race suite. The checks use disposable telemetry and a test relay. A stale command must fail without writing a capture or changing a later session. TestRecordingLimits advances a controlled clock while writing real session segments into private temporary roots. Check timeout, total size, directory failure and reopening.

- `mesh_links_linux_test.go`: TestMeshPrivateLinks separates a client, GUI relay and worker on virtual Ethernet, reopens the worker identity on the stable port, and checks route loss and LAN return with authenticated reads. Use `APPARAT_TEST_PRIVATE_LINKS=1 python3 scripts/build_gate.py -- go test -race -count=1 -v -run '^TestMeshPrivateLinks$' ./internal/app` on Linux with unprivileged user and network namespaces, iproute2, unshare and veth. The default suite skips this opt-in topology. The bridge address is seeded for the client. Fixture credentials and stores are temporary. The isolated client reads TCP active opens and segment totals from procfs before and after login, refresh and idle. Missing kernel counters, a failed subscription, unexpected refresh opens or excess idle traffic fail the check. An unavailable namespace, interface or loopback prevents acceptance.

TestWorkerControlReview and TestAttachedWorkerControlReview compare local and Linux display actions before and after access loss, conflicting commands and relay outage. The console checks the session before saving an alternate address or signing a participation change. The persistence layer checks the reviewed state during the write. TestRoutedMachineControls uses workerWithUpdateMode to select managed or legacy behavior before serving a disposable database. It verifies registration reversal, stale rejection, drain markers and replay through a relay without starting an updater.

TestPauseOnlyWorker exercises reconcile and confirmPause over one paired relay. The console retries the signed pause with backoff while the administrator is available. After acknowledgement even a stale scheduler entry skips the dial. The control route never makes the paused pin eligible for inbound transit.

TestMeshPolicyRecovery checks that an explicit denial during Pause or Resume removes cached roles, inventory and inference observations. TestPoolReviewLifetime and TestAttachedPoolReviewLifetime verify the same eligibility action through the runtime and the personal display. Recheck the reader, device and saved worker before and after sign-in. After a lost reply, reopen the pool and reconcile its signed policy before another change.

When an administrator opens an existing pool whose worker does not order policy changes, poolOrderingReview returns a navigation-only page. Direct and attached pool review tests verify that visiting Synchronization preserves authority and still requires confirmation to transfer it.

TestRecoveryPageIdentity in inference_upgrade_test.go reads two synthetic pages through the transcript and worker ledger readers. A mismatch in job, user, revision, total size or offset must interrupt recovery before persistence. Rerun TestMeshAgreement and TestWithdrawnSnapshotRecovery for multi-worker behavior. The per-page bound leaves total memory dependent on the size of an individual transcript or queue record.

TestMeshPolicyRecovery in mesh_policy_test.go reads each worker projection directly. TestAttachedPolicyRecovery in attached_recovery_linux_test.go runs the same checks with a separate approved Linux display for each of the two runtimes. The helper for waiting on idle model and inference streams now lives in model_transfer_test.go. Run both paths under race detection. The directory assertions cover inventory and synthetic progress, including delayed replies after access returns. checkColdDirectory in mesh_queue_recovery_test.go restores each disposable database independently before local denial, after denial and after readmission. It checks saved progress, contact state and removal of denied reports without starting a second worker. The fixture controls approval locally and does not measure physical relay latency.

WorkerDirectory in claim.go applies the same denied registration projection as the Linux display and GUI. TestMeshPolicyRecovery and TestAttachedPolicyRecovery check two device identities, including revocation with pending participation and stale readmission responses.

ModelOperation authenticates each explicit action and passes a supplied setup ID through both adapters. The worker checks the receipt for the current attempt before validating the predecessor of a new order. TestAttachedModelAdmission covers display reconnection, cancellation, stale requests and explicit retry. TestMeshModelProcessRecovery replays a versioned order after worker process death.

- `mesh_catalog_linux_test.go`: Exercises two independent project owners through a relay and an attached display. TestMeshCatalogOwners uses temporary empty Git fixtures, duplicate labels and the same project ID. It checks catalog and page identity, file routing, loss of one listener and recovery without touching registered user checkouts.

projectOwnerNames in project_hosts.go uses all active saved workers and the local device when naming remote catalogs, pages and connection failures. Temporary loss of an owner preserves its label. Continue to resolve the full owner fingerprint and registration ID for each request.

TestMeshOrderingRecovery uses checkOwnerKeyBoundary in mesh_policy_test.go to compare a restored personal key and a different key with the same screen name after revocation and closed registration. This records the scope of device recovery. Owner key rotation is separate.

inventory.go renews a worker inventory read once on explicit session expiry, only for the same active user, device, cluster and worker. TestWorkerReadIsolation covers superseded readers. TestMeshModelProcessRecovery checks the first poll after worker death and both attached views after clearing volatile status. model_progress.go keeps last-seen cancellation and interruption available from the saved revision.

When the saved worker address stops responding, worker_paths.go and claim.go publish a recovered fixed port, hostname result or LAN address through saveRecoveredPath. The signed admission, reader revision and conditional database write must still succeed. A caller with an obsolete registration must reread the directory. Pause and rejoin deliveries do not migrate the saved endpoint. TestMeshPrivateLinks checks the superseded port on three private network stacks. TestMeshWorkerNameRecovery checks a delayed reader across withdrawal and reapproval.

project_tasks.go checks existing owner receipts before applying the catalog digest to a new approved Task. A definition mismatch cannot reserve an ID. TestMeshProjectTaskRecovery and its checkTaskRevision helper in mesh_catalog_linux_test.go exercise both direct runtime and attached Linux reviews through an isolated relay. Include TestMeshTaskHistory and TestOwnerTaskProcessRecovery for older callers, paging and interrupted writes.

TestInferenceAgreement and TestMeshAgreement seed a task run in another checkout before submitting a project turn. The owner must reject it until the selected checkout also has that run ID. Both a first submission and its retry must show the reference once and produce one unit of chat work. This isolates project scoping from real task execution in TestMeshProjectTaskRecovery.

TestMeshAttachmentWithdrawal loads a seeded task run through a relay and removes the disposable project registration. Recheck the original turn, chat and history with embedded and attached clients. Require a denial on each operation and no queued project work.

TestMeshAgreement checks the real one-hop route observations after both workers admit the same synthetic jobs. By default checkQueuedRouteExpiry in mesh_reports_test.go moves the observation expiry to the current instant for each destination. Use `APPARAT_TEST_ROUTE_EXPIRY=1 python3 scripts/build_gate.py -- go test -race -count=1 -v -run '^TestMeshAgreement$' ./internal/app` to leave both records untouched and wait 30 seconds. Require preference loss, the agreed roster, all eight jobs still queued with their original owners on both workers and a newer authenticated status report before dispatch. The opt-in run needs loopback and temporary storage. It uses the fixture provider and leaves production listeners and membership alone. It cannot establish physical interface movement.

- `mesh_chat_handoff_test.go`: Runs TestMeshChatHandoff against temporary global and project sessions. The two GUI bridges and three worker identities use isolated listeners with a gated HTTP provider. For each chat scope exercise Stop with the third worker offline. Reopen its listener at a new loopback address and require delivery to resume, reject a late answer and verify the stopped transcript from both bridges. Also check a client-owned job missing one voter before cancelling through an alternate bridge. Check the owner and executor, loss of both GUI routes, recovery through each bridge, single transcript reply and provider count. TestMissingOwnerConfirmation verifies the corresponding missing packet and retry for a worker-owned job. No external provider or installed cluster is needed.

- `attached_screen_linux_test.go`: TestAttachedPagedHistoryHandoff follows the oldest of 33 equal-title Global sessions through relay loss, a replacement display and a return to the first route. It checks saved and current history separately and rejects a closed lease and a different owner. TestAttachedDeviceRenameRecovery checks the same two rename outcomes over a private display session. TestAttachedTerminalScreenRecovery opens real disposable Project and Global shells through the personal socket. It checks an unavailable relay, an alternate read, checkout removal and host-account withdrawal. Run on Linux with Bubblewrap and a user service manager. Inspect skips separately.

- `mesh_discovery_linux_test.go`: Verifies exact-name Linux discovery and the worker TLS identity on an approved physical LAN. Select one worker with APPARAT_TEST_WORKER_NAME (saved label), APPARAT_TEST_WORKER_ADDRESS (approved private IPv4:port) and APPARAT_TEST_WORKER_PIN (public fingerprint from trust-host over trusted SSH). Optionally set APPARAT_TEST_PREVIOUS_ADDRESS to the actual earlier endpoint for subnet selection. To exercise explicit interface selection instead, omit the previous address and set APPARAT_TEST_WORKER_LOOKUP to the approved LAN device. Set it to `hostname` to check the system resolver candidates and pin within two seconds. Run `python3 scripts/build_gate.py -- go test -race -count=1 -v -run '^TestMeshPhysicalDiscovery$' ./internal/app`. Without a name it skips. The test uses a scoped SRV query or the requested hostname lookup, refuses unexpected destinations before connecting and checks the presented chain and independent pin without HTTP or login. Ambiguous saved networks, unavailable multicast, changed names, addresses and pins can fail the check. An unchanged endpoint tests resolution only. No registration or grant is updated. Also supplies isolated TestMeshPrivateLinks helpers for a subnet change, a cold locked relay, a wrong pin, a changed label and a fresh project read. The isolated resolver supplies synthetic answers and needs no physical worker.

- `mesh_read_load_test.go`: TestMeshConcurrentReadPaths observes the first socket peer separately for each challenge, login and protected read from four concurrent clients. Temporary relay key locks must redirect fresh connections or stop them when both keys are locked. The worker and caller must remain unchanged. These are isolated listeners. TestMeshInactiveRelay checks paired and signed alternate hops after local exclusions. A cancelled directory read must clear the owner and prevent a hint lookup without a participation check. TestMeshPendingWithdrawal checks lock, a changed downstream permission before acknowledgment, live stream shutdown and reinstatement.
