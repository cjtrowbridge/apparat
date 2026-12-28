# httpapi

Loopback-only read-only JSON mappings over the application query boundary. Numeric loopback addresses, bounded requests/responses/concurrency and safe errors enforce the Phase 8 boundary. No authentication or mutation is implied; Phase 9 owns those. Verify with httptest and listener/lifecycle tests.

## Source inventory

- `server.go`: Serves bounded loopback-only read queries without persistence access.

- `server_test.go`: Tests the loopback wire contract, bounded admission and safe failure mapping. The shared schema checker handles nullable lists and device maps.
- TestPinnedWorkerClaim ends by pausing its disposable worker. The denial checks in `worker_contract_test.go` compare handler and pinned TLS status codes with every applicable OpenAPI operation, including templated jobs. Update operation counts and path examples when extending the contract. A 423 in the JSON client preserves the distinction between unavailable participation, revoked access and interrupted contact.
- `worker_contract_test.go`: TestQueueWireBounds checks maximally escaped cursor keys and response fields, and verifies that compact 32-pool pages stay intact. TestPinnedWorkerClaim calls checkWorkerContract for a pinned TLS session. Compare public metadata, membership, participation, governance, policy, model settings, hardware and task exchanges with OpenAPI without recording sensitive values. TestWorkerSchemaFields also checks the nested signed PolicyProposal.Edit fields against identity.PolicyEdit and the Claim, Answer and Holder references and field sets for both inference routes.
- `claim_tls.go`: Creates an ephemeral TLS leaf certified by the unlocked node identity. The claim client verifies TLS 1.3, the pinned root and the leaf name.
- `claim_server.go`: Serves JSON public-key lookup and first-owner claims behind the existing Linux interface-granted listener. Limits request size and lifetime.
- `claim_test.go`: Exercises a real TLS 1.3 handshake, rejects a wrong pin and retries an acknowledged claim without creating another admin.
- `queue_limits_test.go`: checkSyncCursorErrors in TestPinnedWorkerClaim verifies negative, ahead and unauthorized cursors and the exact reply bodies. TestHashSubmissionEnvelope checks exact encoded limits, one extra byte, strict fields, trailing JSON and mismatched decoder types. It does not need a listener.
- `worker_auth.go`: membershipError distinguishes unavailable SQLite state from denied registration on login and token recheck. TestWorkspaceSessionBoundary closes a disposable owner database and checks all three refusals. The hash submission routes allow 32 KiB of encoded JSON. Other boundedJSON callers retain the 16 KiB cap. The worker limits and expires login challenges and bearer credentials in memory. Current SQLite admission and device status gate each protected request. The four worker WebSocket routes share streamAccess to recheck credentials, key continuity, membership and participation before updates and while idle.
- `worker_client.go`: Sync conflicts report the saved queue position is ahead. Login, sync and inventory map HTTP 503 to unavailability so storage loss does not purge a console. Authenticates with the worker pin, a client TLS certificate and a fresh proof from both identities. Credentials stay in the client session. The protected identity and policy-page helpers use the same connection policy.
- `worker_admin.go`: Checks a signed proposal against the logged-in admin. A handoff to the worker requires the owner signature and the current authority's signed receipt. Later proposals can come from any approved admin.
- `worker_tasks.go`: Accepts and leases a local hash-text job, writes and verifies its result in the private pool artifact store, and serves the result by authorized job ID. Polling can resume interrupted work. ResumeLocalHash shares the request path’s lease, artifact check and signed commit. A locked key or a competing claim leaves no work for that tick.
- `personal_pair.go`: Provides device TLS and protocol negotiation for requests and mesh hints. The older confirmation helper remains for compatibility tests only. Both devices contribute a four-digit code. RFC 9807 OPAQUE authenticates both ends with its context bound to the TLS 1.3 exporter. The sender opens the protected transfer only after confirming the receiver. Expiry, cancellation, an invalid message or a mismatched code closes the connection.
- `personal_pair_test.go`: Verifies successful mutual authentication and rejects mistyped codes before releasing any payload.
- `replication.go`: syncReadError distinguishes blocked readers, queue disagreement and unavailable storage. TestWorkerBehindReader in internal/app verifies recovery through normal reconciliation. Sync groups at most 16 pools per request to fit 16 KiB cursors and 1 MiB replies. For larger legacy batches, boundQueueReply shortens oversized pages before signing and retains an ordered prefix in every changed queue. Serves the protected batch sync route and catches a reader up using snapshots and per-pool queue cursors. Compatible peers sign changed queue batches with the worker key and verify request scope before applying them. See [the wire contract](../../../docs/api.md#pinned-worker-api).
- `queue_client.go`: Submits, cancels and reads the user’s hash tasks. Result retrieval checks the artifact digest.

Worker clients probe TLS without client credentials and require an approved device fingerprint for login. The authenticated GitHub username directory also requires current admin access and host-local owner confirmation. Exercise the positive and denial paths with TestPinnedWorkerClaim.

- `git_jobs.go`: Executes and tracks device-bound administrator provider and clone operations.
- `git_jobs_test.go`: Runs private HTTP Git clones against a local fixture through the real worker admin API, including anonymous and wrong-account failures.

- `owner_workspace.go`: ErrWorkspaceConflict aliases the shared revision error and retains the existing HTTP 412 base_changed response. Adapts the scoped owner workspace command to a bounded authenticated JSON route.

- `live_workspace.go`: Multiplexes project invalidations on one pinned authenticated WebSocket per active owner.

- `live_workspace_test.go`: Exercises real notifications over the pinned TLS worker with two subscriptions.

- `traffic.go`: Counts application-layer HTTP traffic on both ends with a monotonic timer.

- `workspace_denial.go`: Translates recognized authorization codes and scope names into local recovery instructions. Legacy workers receive general investigation guidance.

- `workspace_denial_test.go`: Checks permission guidance through the worker client.

- `workspace_session_acceptance_test.go`: Checks workspace, inventory, model, task, inference and synchronization routes for uniform JSON denial and verifies file integrity with anonymous, expired and incorrectly bound sessions.
- `inventory.go`: authenticated worker inventory GET and administrator-only metadata probe POST, with typed responses and failure guidance.
- `inventory_test.go`: checks administrator-only port trials, member redaction and actionable probe errors. Device-bound session tests cover both inventory routes.

- `chat_models.go`: Exchanges scoped model choices over the worker's authenticated, device-bound API.

- `model_live.go`: Emits model and inference invalidation hints without project IDs, model names or message contents. The receive loop detects disconnects and rejects client data. Recheck the session, worker key, membership and worker participation every two seconds and before each hint. Failed checks close the socket. See TestMeshPolicyRecovery, TestMeshIdlePause and TestIdleWorkerLock in the app package.

- `inference.go`: transports user-scoped inference submissions and worker claim transitions. User operations use the existing bound login. Peer operations require a verified device certificate and membership in the agreed roster.

- `global_chunks.go`: Checks consecutive offsets, stable user, revision and total bytes, then validates the global session ID and scope. TestRecoveryPageIdentity in internal/app covers changed and missing pages.

- `preview.go`: Streams private per-job text deltas with live authorization and reconnect snapshots.
- `participation_test.go`: TestPinnedWorkerClaim/WideQueue uses 32 authorized pools with 64 tasks each. It checks two signed responses, unchanged reads and one full client round on a fresh reader. Replays a signed same-revision directory from an older GUI and checks automatic recovery of pool eligibility. TestPinnedWorkerClaim also runs checkQueueCatchup with a temporary compacted journal, a reader restart between pages, signature checks and a legacy request. Its ConcurrentQueueCatchup subtest pairs a current reader with a second device requesting signed backlog pages. Run with -v for elapsed times and HTTP body bytes. For event-query counts compare atomic coverage of the persistence package with and without the subtest. checkArtifactRecovery uses a temporary result directory to verify same-user recovery, explicit denial for a second administrator, and unchanged receipts after missing or corrupt output.

The worker leaves live WebSocket routes, including the inference preview, outside the HTTP byte counter so they can upgrade the connection. The production-metrics fixture in the inference integration tests checks delivery before completion and replay on reconnect.

OpenRoutedWorker and NewInferenceClient accept a raw stream dialer. Worker TLS, pin validation, account authorization and redirect checks remain in the HTTP client. Live workspace, model and inference upgrades share the dialer. Check TestMeshReconnect in internal/app with the worker fixture and rerun the HTTP suite for direct clients.

TestModelBlockResponseLimit checks the dedicated worker model-block envelope with a full 2 MiB block. Ordinary responses remain capped at 1 MiB. Only the authenticated model-block response uses a 3 MiB encoded ceiling.

- `model_registry.go`: Pull-only HTTPS manifest and bounded range reads on the existing worker listener. Requires the pinned device chain and active roster at every read. TestPeerModelEndpoint checks both transports.

`live_workspace.go` rechecks idle watches every two seconds and negotiates explicit denial with the client. `TestPinnedWorkerClaim` exercises revocation without triggering a file event and resumes a second socket from a directory cursor. With replay negotiated the worker returns scoped errors and keeps a bounded window of opaque invalidation IDs per authorized resource. TestPinnedWorkerClaim uses sixteen deep directories over the negotiated 64 KiB connection. TestWatchByteBudget checks JSON escaping, cursor reservation and both sides of the old and new limits. TestWatchCompaction checks key isolation and both retention bounds. A reset always refreshes current state, including after restart or cursor loss.

`replication.go` implements replica catch-up. TestPinnedWorkerClaim uses a signed pool_history proposal to compact the disposable owner, then restores a reader from a cursor older than retained events. Sync processes all requested pool batches and one authorized policy receipt page before retrying full queue pages. A verified demotion replaces the administrator view and clears its receipt cursor before requesting reconnection. A promotion requires fresh authorization. Verify with TestMeshPolicyRecovery in internal/app.

- `device_jobs.go`: serves authenticated user submissions, status and cancellation and certificate-bound executor claims, renewal and signed completion on the seven [device job routes](../../../docs/api.md#direct-device-jobs). Invalid workload, grant or fence fails at the owner.
- `device_job_client.go`: records the immutable outbound job before submission, verifies result bindings and uses the same pinned client transport for worker pulls. TestMeshDeviceJobs uses isolated endpoints and no production grants.

Both HTTP servers use a fixed transport error event because standard handshake diagnostics can include the peer address. `TestTransportLogPrivacy` checks suppression of private input.

`TestWorkerSchemaFields` compares the exported JSON names of 22 worker types and both inference requests and replies to OpenAPI, including omitted optional values. Update the corresponding schema with wire changes. Pinned session and direct job tests check actual sample payloads separately.

`MeshTLS` negotiates route reports before legacy hints for transit. Enrollment still offers only its own protocol. Verify both generations with the mesh negotiation tests.

- `local_access.go`: Restricts diagnostic queries to a saved loopback permission and one rotating five-minute owner read credential. Invalid credentials get a Bearer challenge. The device manifest stays readable while locked. Display-issued credentials also expire on personal lock for plain device keys.
- `local_access_test.go`: TestLocalCredentials checks anonymous, malformed, expired, locked, re-unlocked and insufficient-scope requests with a synthetic identity. TestContractRoutes runs the diagnostic projections through authenticated requests.

TestDocumentedRecovery decodes each line of the API guide’s lost-reply example through decodeInference. The job ID stays fixed and the command with an unsupported destination is rejected.

For Android and other systems with generic hostnames, namedTestDevice in personal_pair_test.go assigns an explicit name after installing each disposable test identity. The worker claim, identity transfer, mesh negotiation and workspace session tests use that shared setup. Run the package from its usual directory hierarchy with docs/api.md and docs/openapi/apparat-v1.yaml available for the contract checks. Missing device names prevent authentication before the target behavior can be tested.

The worker-clone subtest in TestPinnedWorkerClaim requires desktop Git, git-http-backend and the test credential helper. It reports a skip on Android. The parent still tests all five Git operation denials for a pending user, the workspace subscription, worker authorization and later claim recovery. Run the host clone subtest on Linux before accepting worker coverage.
