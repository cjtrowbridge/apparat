# HTTPS REST API Contract

Worker calls use pinned HTTPS on an approved network or inside an authenticated Apparat transit stream. Authentication and authorization are mandatory on every non-public endpoint.

Phase 8 implements six read-only loopback resources. OpenAPI operations marked `x-phase: 8` have executable loopback response-conformance coverage. The scoped worker listener serves signed login, synchronization, administration and the Git provider operations documented below. The worker also serves the scoped workspace protocol. The general catalog and resource-specific project URLs remain future contracts.

All cross-device project access, Task invocation, queue submission, worker leasing, progress/heartbeat, and result delivery use this API. No device accesses another device's project filesystem or SQLite database directly.

REST is an external adapter, not the GUI-to-core boundary. In 0.1.x the GUI invokes internal commands and queries in-process. For 0.2.1 use the [private local client contract](architecture/daemon-client.md#a04--local-client-api). REST handlers invoke selected operations from that same internal API; neither adapter accesses SQLite directly or implements parallel product rules.

The first implementation step is a loopback-only, read-only REST subset for health, readiness, safe local device state, services, and capabilities. Before cluster identity, authentication, authorization, signing, replay protection, and audit are active, the server rejects non-loopback binding and exposes no command or setter. The secure REST phase preserves those query semantics, admits configured LAN/WireGuard access, and maps authenticated mutations onto the same internal commands already used by the GUI.

OpenAPI source: [`openapi/apparat-v1.yaml`](./openapi/apparat-v1.yaml).

## Worker workspace transport

`GET /v1/workspace/catalog?before=REGISTRATION_ID` returns up to 32 worker registrations. Use the last row’s NextCursor for the next page. Every approved member sees the registered repositories on that host. Responses omit account names.

`POST /v1/workspace` accepts a single JSON command with a registered ProjectID, Action and checkout-relative Path. Authentication uses the existing pinned TLS listener and device-bound worker session. A write includes Text, the last-read Base digest and a stable operation ID. Success returns a WorkspaceView, including entries, choices, a revision or a continuation cursor as appropriate. A stale base returns 412. Approved cluster admins inherit all checkout scopes. Approved members inherit read access. File writes require the current administrator role. Missing permissions return 403 with workspace_grant_required and the required scope. The worker checks current roles during live subscriptions and terminal supervision. Detailed failure text and project contents stay out of transport telemetry.

For workspace calls, the local Linux display protocol maps an owner denial to Failed with Notice `workspace_denied` and an empty workspace result. The client drops protected rows on denial. Older services may only report unavailability. This does not change the worker HTTP contract or authorize automatic retries.

For Action `tasks`, supporting owners return the SHA-256 digest of the Apparat task configuration in Base. For `run`, send that value in Known, the chosen entry in Argument, Approved set to true and a unique run ID in ID. Reuse the ID on an uncertain reply. After checking permissions, the owner resolves an existing run before reading the current definition. For a new run a changed digest returns 412 with `task_changed` before reservation. Reopen the catalog to review the change. This checks the definition only. A caller without Known or a peer without revision support retains the earlier behavior.

`GET /v1/workspace/live` upgrades the same authenticated TLS connection to WebSocket. Its first frame selects up to sixteen authorized project directory or terminal watches. The encoded JSON selection must fit 8192 bytes unless the worker login challenge advertises `watch64K` as `1`, raising the limit to 65536 bytes. Clients reserve space for a 43-character base64url cursor per distinct selection. The server returns a reset on subscription, then sequenced invalidations or screens. A client reconnects by requesting a fresh snapshot. With `Apparat-Watch-Replay: 1`, a selection can include an opaque `After` from the last received `Cursor`. Each reset coalesces any retained later invalidations in ordered `Replay` cursor IDs with a current listing signal or screen. The client refreshes once. A missing, expired or unknown cursor still receives the reset. The worker retains 32 IDs per worker, cluster, user, device and resource combination for up to 128 combinations in memory. No old terminal frames, writes or inputs are replayed. With this extension a final `Unavailable` or `Denied` notice can identify the affected `Resource`. Other selections reconnect independently. An unscoped denial applies to all selections. With the optional `Apparat-Watch-Denial: 1` request header, an explicit denial during subscription or periodic access checks sends a final `Denied: true` notice without protected content and closes the socket. Older clients receive only the close. Expiry, worker lock, pause and transport errors use ordinary reconnect handling. The worker checks session validity, device access, worker identity and participation before updates and every two seconds while idle. [Workspace operation and diagnostics guide](workspaces.md)

## Worker hash queue on 0.2.11

Send JSON POST requests to the pinned worker over the direct or transit connection with the same client certificate and device-bound bearer session. The pool needs an enrolled hash service and the caller needs current permission. Use a synthetic prompt for verification. Queue reads can advance eligible work.

| Path | Request | Success |
| --- | --- | --- |
| `/v1/tasks/submit` | Pool, stable ID and Prompt of up to 4096 bytes | Accepted. The worker attempts local dispatch before returning. An identical retry preserves the job. Changing its input fails. |
| `/v1/tasks/changes` | Pool and After, initially zero | Up to 64 of the caller’s transitions in revision order. Use the last Revision as the next cursor for that pool and user. |
| `/v1/tasks/cancel` | Pool and ID | Accepted for a pending or running task owned by the caller. Check changes for the cancelled state. |
| `/v1/tasks/result` | Pool and ID | The submitting user receives text, sha256 and receipt. Verify the artifact digest and signed receipt against the pinned worker, cluster, user, pool and task. |

Local hash submission accepts up to 4,096 UTF-8 bytes in Prompt after decoding. The encoded JSON body can occupy up to 32 KiB on this route and both direct job submission routes. Owners through 0.2.112 enforce 16 KiB even on these submissions. If escaping pushes valid input over that limit, update the owner and retry the same ID and input.

TestOfflineHashAssignment verifies that the Linux worker can resume one eligible local hash task per five-second supervision tick after restart without a client poll. Running tasks become candidates when their one-minute leases expire. The worker rechecks authorization, service enrollment, pause, cancellation and update state before assigning work.

After an interruption, reconnect to the same owner and check changes and result with the original ID. A missing response leaves completion unknown. HTTP 400 indicates an invalid request envelope or missing artifact configuration, 401 requires renewed authentication, 403 covers denied or unavailable tasks including conflicting IDs, and 423 indicates paused or unavailable participation. TestMeshHashRecovery exercises these routes against an isolated worker.

## Queue history retention

The default is unlimited transition history. To limit it, an authorized administrator can sign a policy proposal for the authoritative worker through `POST /v1/admin/propose`. Use `Kind` equal to `pool_history`, the owner fingerprint in `Target`, an existing `Pool`, an empty `Service` and the decimal string specifying the window in `Value`. Use a unique proposal ID, current policy base and the normal device and personal signatures. Update participating workers before using this policy. Packaged [0.2.7 and 0.2.19 workers](../journal/2026-12-26.md#mixed-versions-with-a-partial-queue-read) rejected the edit with HTTP 409. Versions 0.2.107 and 0.2.112 accepted it.

Values 1 through 65536 retain that many recent pool revisions plus the last transition of every task for each creator. The owner compacts immediately in the policy transaction and when a queue transaction crosses a multiple of 64 revisions. This includes a signed executor withdrawal that expires leases. Removing the assignment again before a new claim adds no transition for an already cleared lease. **Superseded transitions outside that window are permanently removed.** Zero disables future compaction. It cannot restore discarded events. No policy is changed on upgrade. Task records, inputs, attempts, results, policy receipts and requester outboxes have separate lifetimes.

A reader can see revision gaps from either filtering or compaction. Refresh its signed policy snapshot and continue from the last applied cursor. Apply each signed queue page atomically, up to 64 entries, keeping the latest observation per task. Never derive a task count from the revision difference. TestPinnedWorkerClaim covers a disconnected reader and restart between pages. TestQueueHistoryWindow covers a second, idle reader.

## Direct device jobs

These worker HTTPS endpoints support one version 1 workload, `direct-hash-text`. Use synthetic text for verification. Input travels to both the queue owner and executor and persists in the requester outbox and owner database. The requester pins the owner even on a transit connection. A relay cannot read the inner request. See [wire schemas](openapi/apparat-v1.yaml).

The direct job routes first shipped in 0.2.23. With a valid session, [0.2.7 and 0.2.19](../journal/2026-12-26.md#active-lease-compatibility) returned 401 on the missing route. Check the installed version before retrying authentication.

Enroll the owner for `hash-text` and the distinct executor for `direct-hash-text` in the same named pool through signed pool service policy. Both workers need those assignments. The automatic executor checks its active roster and local assignments every ten seconds. It rechecks before execution. Default membership alone enables no remote execution. The requester needs an approved personal device, a current worker bearer session and administrative authority or permission for both services. The originating device reads and cancels through the hash queue permission. Other devices for that user can see queue transition metadata. Executor calls use the enrolled mTLS device identity.

| Method and path | Body and Idempotency-Key | Success |
| --- | --- | --- |
| POST `/v1/jobs` or `/v1/queues/{queue_id}/jobs` | DeviceJob with Version 1, ID, Cluster, Owner, Pool, Executor, Service and Input. Use the job ULID as key. | 202 with ID and Location after persistence |
| GET `/v1/jobs/{id}` | No body or key | 200 with state and fence, plus signed result on success |
| POST `/v1/jobs/{id}/cancel` | Empty body and job ULID as key | 202 with cancelled status |
| POST `/v1/queues/{queue_id}/claims` | Version 1, Service direct-hash-text, Slots 1. Use a new poll ULID and retain it for retries. | 204 if idle or 200 with Job, Lease, Fence and Until |
| POST `/v1/queues/{queue_id}/leases/{lease_id}/heartbeat` | Fence and absolute Until in Unix milliseconds. Join lease ULID and Until with a hyphen for the key. | 202 with Lease |
| POST `/v1/queues/{queue_id}/leases/{lease_id}/complete` | Fence, Until zero and Result. Use lease ULID as key. | 202 with Lease after owner validation |

Encode the UTF-8 pool name (1–128 bytes) as unpadded base64url for queue_id. Use the original name in JSON. Input is limited to 4,096 UTF-8 bytes after decoding. Both job submission routes accept at most 32 KiB of encoded JSON. An executor may hold one live direct lease per owner. A lease lasts 60 seconds. A renewal can extend it to at most 90 seconds from the owner's current clock and five minutes from issuance. Removing the executor’s direct-hash-text assignment expires its leases in this pool. Removing the owner’s hash-text assignment expires all direct leases in this pool, including when editing the owner’s selected pools. Retained pools and other owners are unaffected. Re-enrollment requires a new claim. On 0.2.129 the owner could accept its previous lease after its own assignment returned. Upgrade the owner before relying on this check. Expiry applies at withdrawal and cannot retroactively invalidate a previously accepted result. A new attempt increments the fence. The executor signs the job digest, lease, fence, hash and public key. The owner verifies the signature, executor pin and SHA-256 of the input. The requester verifies the returned receipt against its saved submission.

After a lost reply retry an identical submission, successful poll, heartbeat or completion with its original key. An empty poll reserves nothing. Reconnect to the same owner and query the original ID. A cached status is the last confirmed observation only. HTTP 400 indicates malformed input, 401 needs a renewed login, 403 indicates denied or unavailable work, 409 indicates a conflict such as a stale lease or exhausted capacity, and 423 indicates paused user operations. Do not resubmit under a new ID on transport failure.

For direct hash jobs, pausing either the owner or executor makes the executor’s claim, heartbeat and completion unavailable (403). A paused owner also returns 423 on ordinary user requests. If only the executor pauses, an authorized requester can still read the job from the owner. The clock keeps running while paused. After signed rejoin, check the original lease before continuing. An expired attempt can return 409 while its fence is current. After reassignment the old fence no longer identifies the current attempt and an update can return 403. Stop sending the old result in either case. Poll with a new poll ID for the next lease and keep the original job ID.

TestMeshDeviceJobs exercises a disposable relay and executor. TestDeviceJobFencing controls the owner clock across a database restart. TestDirectJobContract checks the JSON shapes. The [broader queue design](#planned-queue-owner-and-worker-pull-semantics) still includes other workload classes, deadlines and long polling. This API adds no shell, model installation or GUI submission control.

## Endpoint roadmap

The six Phase 8 loopback reads are implemented. The general project, service and artifact routes below are design targets. For current worker operations use the scoped protocols above and the OpenAPI entries marked `x-phase: worker`.

- `GET /v1/health`: health, version, readiness, and clock state.
- `GET /v1/device`: authenticated device identity, roles, and trust state.
- `GET /v1/capabilities`: typed device/service capability descriptors.
- `GET /v1/services`: list authorization-filtered logical services owned by this device.
- `GET /v1/services/{service_id}`: read safe service identity, policy projection, health, revision, and expiry without provider-local connection data.
- `GET /v1/services/{service_id}/capabilities`: list safe capabilities currently observed for one logical service.
- `GET /v1/projects`: list projects authoritatively owned by this API device.
- `GET /v1/projects/{id}`: read an owned project's authorized summary and current availability.
- `GET /v1/projects/{id}/tasks`: list the owned project's Apparat Task entrypoints and trigger summaries.
- `POST /v1/projects/{id}/tasks/{task_id}/runs`: manually request a Task run; a Task does not require a trigger.
- `GET /v1/events?after={cursor}&wait={duration}`: cursor-based event long-polling.
- `POST /v1/project-transactions`: submit owner-authoritative project mutations.
- `POST /v1/artifacts`: begin a bounded authenticated artifact upload and receive an upload resource.
- `GET /v1/artifacts/{artifact_id}`: read authorized metadata or download verified bytes with range support.

Mutating requests require `Idempotency-Key`. Asynchronous success returns `202 Accepted`, a durable resource ID, and a `Location` header.

Requests enforce schema version, content type, body size, deadlines, bounded concurrency, authentication, authorization, replay protection, and redaction-safe errors.

The API exposes no generic remote shell, arbitrary process execution, or unrestricted tool endpoint.

## Service And Capability Semantics

A workload class is not a provider or instance identity. `service_id` identifies one owner-local configured provider endpoint, and `capability_id` identifies one observed model/modality/feature set under that service. A device may expose arbitrary services, including multiple instances of the same driver and workload class.

Remote resources expose logical IDs, driver kind, display name, safe health/availability, capability metadata, policy, revision, observation time, and expiration. They never expose localhost URLs, credential references, tokens, raw provider responses, prompts, or results. The owner rejects expired, disabled, unavailable, incompatible, or unauthorized service targeting before execution.

Service advertisement revisions are monotonic per owner. The default lifetime is 120 seconds with refresh by 60 seconds; expired inventory becomes non-routable immediately and may remain visible as stale diagnostics for up to 24 hours.

## Project Catalog And Task Semantics

A Project is a Git repository owned by the device where its working tree lives and runs. `GET /v1/projects` returns only projects owned by the responding device; it does not relabel cached remote projects as local. Each Apparat instance builds its cluster-wide Projects list by combining local results with signed/cached summaries and authorized REST results from every project owner. Offline owners remain visible from cached summaries with explicit stale/unavailable state.

A Pipeline is a Project with one or more Task entrypoints. It has no separate API authority or ownership record. `GET /v1/projects/{id}/tasks` returns those entrypoints. Trigger bindings are separate Task metadata: a Task may have no binding and be run manually, or may be bound to intervals, authenticated webhooks, internal application events, or cluster events.

Project detail, file/Git operations, Task discovery/execution, and mutations are served by the Project owner through constrained project resources. Remote writes use idempotent project transactions; the API never exposes raw filesystem access or an unrestricted shell.

## Planned queue owner and worker-pull semantics

The device identified as a queue's owner is the only authority that may admit, order, lease, cancel, or complete that queue's jobs.

1. A requester sends `POST /v1/queues/{queue_id}/jobs` to the owner with stable job/correlation identity and an idempotency key.
2. Before admission, the owner validates requester authorization, body/schema, workload class, capability requirements, policy, limits, quota, retention, deadline, and current queue state. Acceptance is persisted before `202 Accepted`; rejection is explicit and safe to retry only according to its error class.
3. An authorized queue member sends `POST /v1/queues/{queue_id}/claims`, including worker identity, current service/capability IDs, accepted workload classes, available concurrency, and a bounded long-poll duration.
4. The owner either returns `204 No Content` or one lease containing queue/job/attempt/lease IDs, a fencing token, deadline, workload request, and bounded artifact references.
5. The worker may heartbeat while executing and then posts a signed terminal success or failure. Completion is idempotent and is accepted only from the leased worker with the active fencing token.
6. The owner validates the result and artifacts, then records authoritative completion. Lease expiry allows reassignment; late, stale, or duplicated completion cannot complete the logical job twice.

Workers never pull directly from requesters, accept work by reading replicated queue rows, or make their local result authoritative. The queue owner never pushes unleased work directly into a worker process.

## Artifact Semantics

Artifact metadata binds artifact ID, owner, SHA-256 digest, size, MIME type, provenance, authorization, retention, and relevant Project/job/result identity. Uploads and downloads enforce limits, deadlines, content ranges or chunk identity, and authorization. Partial bytes remain non-authoritative until the receiver verifies length and digest and atomically finalizes the artifact.

Workers may return bounded inline results or artifact references. A queue owner validates the active lease/fencing token, artifact owner and authorization, metadata, size, and digest before accepting authoritative completion. Expired or deleted artifacts return an explicit durable state rather than an apparently successful empty download.

## Current loopback operations

On Linux the desktop service and managed worker support a separate, read-only diagnostic listener. Terminal chat, including `chat --list`, starts without inbound hosting. No command-line address enables hosting.

1. Explicitly select loopback in the service’s Network interfaces settings. This is a separate permission from LAN, tunnel and mesh transit.
2. In an unlocked personal Linux display, choose **Review local API access** under Settings → Network interfaces. The daemon asks before opening the listener and rotating the token. Cancel leaves the previous token in place. After approval, the native window shows the address and selectable secret once. Selection or copying can expose it to desktop clipboard tools. Closing the window leaves the token active. Closing the last personal session or locking either identity revokes it even on an unencrypted installation. Display-only and enrollment sessions cannot request this review.
3. For headless access, run `apparatd api-address` under the service account. Add `--runtime-dir ABSOLUTE_PATH` for a nondefault root. The private Unix control channel returns JSON with an `address` field. The service binds an ephemeral IPv4 port to 127.0.0.1 on lo. Use HTTP only on this endpoint. The public key and anonymous response are available while locked.
4. Have a trusted client capture `apparatd api-token` on a private pipe. Its output has `address` and a secret `token`. Send the token only in a single Authorization header using the Bearer scheme. Never include it in a URL, command argument, log, chat or worker request. Issuance requires an unlocked device. Encrypted installations also require an unlocked local personal session. This command cannot unlock the owner. Each issuance invalidates the previous credential. Only the verifier and authorization state remain in memory.
5. A token lasts five minutes at most. A device lock, restart or closing the required personal session invalidates it. Remove the loopback grant to stop the listener and its connections. On Linux 0.2.106 and later, restoring that grant requires a new listener and token even if both edits happen during one monitor interval. Reopen any interrupted approval. The service checks permissions at request time, immediately after local settings changes and once a second while serving. For an unavailable endpoint, check the service account, selected root, explicit permission and unlock state. Reopen after restart. Other platforms and standalone legacy workers lack this local control path.


GET `/v1/health` returns version, lifecycle state and readiness; `/v1/device` returns OS, architecture and **local bootstrap-file** identity status. `/v1/services` and `/v1/services/{service_id}` return ID, name, mock driver, desired enablement/revision, health, observation time, safe error and capabilities. `/v1/capabilities` and `/v1/services/{service_id}/capabilities` expose service-scoped capability IDs and workload classes. Canonical ULIDs are required in paths. No provider address, filesystem path, credential reference, raw error, fail-injection switch or key is serialized.

Responses are JSON with `Cache-Control: no-store` and a server-generated `X-Request-ID`. Accept negotiation supports JSON and media wildcards with positive quality. Bodies are rejected (400), non-GET methods return 405/Allow, unsupported Accept returns 406, unknown paths/IDs return 404, unavailable/busy returns 503 and cancelled queries return 504. Unexpected failures return safe codes, never raw errors. Admission is eight in-flight handlers; query deadline two seconds; read/write limits three seconds; headers 8 KiB; encoded responses at most 1 MiB; graceful shutdown three seconds. Query implementations must honor context cancellation. No CORS opt-in, command or setter is exposed.

OpenAPI uses JSON-compatible YAML so Go's standard JSON decoder can parse the same contract without another dependency. Handler tests validate all eight route schemas and required fields. Future schemas and mTLS declarations remain separately labeled in that file.

## First discovery milestone

The initial anonymous milestone used a dedicated bootstrap handler serving the anonymous GET /v1 response from the contract below (401 with JSON explaining that authentication is required). It cannot dispatch protected or diagnostic handlers. Unknown paths receive JSON 404 and unsupported methods JSON 405. The installed worker’s current public-key, login and protected routes are described under First-owner enrollment and Pinned worker API below. Start the discovery listener only through the [hosting policy](node-identity.md#api-hosting-policy).

## Phase 10 local authentication contract

The following responses apply only on an enabled network/interface pair. A disabled server or unapproved ingress has no API listener, including for public-key lookup and the anonymous 401. Phase 10 replaces Phase 8's automatic loopback listener with scoped grants. Outbound API clients operate independently of hosting. See [API hosting policy](node-identity.md#api-hosting-policy).

The public-key URL works before and after authentication, including while the signing key is locked. See [node identity and credential issuance](node-identity.md).

| Request | Application response |
| --- | --- |
| GET /v1 without valid credentials, or anonymous access to a protected resource | 401, Bearer challenge and `{"error":{"code":"authentication_required","message":"Authentication is needed to use the API."}}` |
| GET /v1 with a valid local token | 200 and `{"api_version":"v1","authenticated":true}` |
| GET /v1/identity/public-key with or without credentials | 200 with algorithm (Ed25519), encoding (standard base64), public_key, and fingerprint (SHA-256 of raw public bytes in unpadded base64url). Return only the device signing identity. |
| Public key requested with absent, inconsistent or revoked identity | 503 with error code identity_unavailable. Return no partial key material. |
| Existing health, device, service and capability GET routes | Preserve successful projections for authorized callers. Require the same authentication middleware and return 403 for insufficient scope. |

All application responses, including 400, 401, 403, 404, 405, 406, busy and internal failures, use application/json and one error object with stable code and safe message. Preserve request IDs, no-store, timeouts, concurrency bounds and Allow on 405. Invalid and expired tokens follow the missing-credential response. Authenticate before protected resource lookup. A failed TLS handshake precedes the HTTP response.

### First-owner enrollment on a granted Linux worker

On an explicitly enabled interface the selected worker issues a short-lived challenge at `GET /v1/auth/challenge`. The app posts the signed user profile, device binding and both signatures to `POST /v1/auth` over device-authenticated TLS. The first verified login by the locally confirmed owner atomically creates the approved administrator. The response identifies current admission and role. The client saves the worker fingerprint for repeat connections. First contact probes TLS without presenting client credentials. The operator verifies the device fingerprint against the host console before login. `GET /v1/public-key` exposes its public identity. A pending user receives no service token.

### Pinned worker API

For ordinary worker HTTP calls open a fresh pinned TLS connection per request. The [worker listener](../internal/adapters/httpapi/claim_server.go) and [client](../internal/adapters/httpapi/worker_client.go) disable HTTP keep-alive. Session credentials can still be reused within their lifetime on the same device. [Public reads over LAN](../journal/2026-12-25.md#public-worker-rest-over-physical-lan) verified both the device key and anonymous denial on the three workers.

The pinned worker and loopback API have different error bodies. For worker calls, check the HTTP status first. A locked worker key returns 503 with `{"error":"worker_locked"}` if the request reaches the handler. TLS can fail earlier. Other service failures also use 503.

| Worker session response | Meaning and recovery |
| --- | --- |
| 401 | A missing, expired or certificate-mismatched session returns `{"error":"authentication_required"}`. Renew the session with the enrolled device before retrying a read. |
| 403 | A revoked device can receive `{"error":"membership_required"}`. Other denials depend on the operation. Check current authority before proceeding. |
| 423 | The JSON string `"worker participation paused"` means participation is paused or the worker could not check it. Check **Cluster → Devices**. Session renewal cannot resolve this. The participation routes remain available to authorized clients. |

TestPinnedWorkerClaim checks the locked handler for all 44 worker operations and the pinned session for 33 bearer operations. It verifies missing and mismatched credentials, revoked membership and the pause gate on the 31 operations outside participation. These checks cover status, the denial bodies above and cache policy. Operation-specific response examples and successful reads have separate coverage.

Use the worker server in [OpenAPI](openapi/apparat-v1.yaml) for worker operations. The single-use login challenge expires after one minute. A response advertising `directory`, `participation` or `queuePages` with the string value `1` signals support for that extension. The client sends its platform when the directory feature is available. Approved sessions last up to five minutes and require the same device certificate on each call. `GET /v1/me` returns current access. HTTP 401 requires a fresh sign-in. On 403 check membership and operation scope. On 423 check worker participation. A locked worker can return 503.

`GET /v1/participation` refreshes signed changes even on a paused worker. Administrators can POST a signed proposal there. A 409 can indicate replica catch-up or a rejected change. Read current participation before deciding whether to retry. Console-side edits compare the signed-in user and installation, administrator grant, previous command and generation at commit. For Pause, wait for the destination to return the signed change for that target and generation. A local save or an acknowledgement from a different worker cannot confirm service has stopped. The console retries the current proposal with backoff and reconciles a newer signed result. An older Pause cannot cancel a newer resume through a retained page action. For policy history POST a cursor such as `{"Revision":0,"Hash":""}` to `/v1/admin/policy`. A valid page contains Head and Events. After a conflict reload the authoritative view. The inference-pool, thinking-default and order-on-worker administration routes accept signed events of the corresponding kind. For pool eligibility, recheck the executor and current participation before sending. If a response is lost, reread the policy head before attempting a new edit.

`POST /v1/chat/models` reads, binds, saves or merges model settings. Read access to a project is required for its model settings. A stale default returns 412. Refresh before editing again. The authenticated WebSockets at `/v1/chat/models/live` and `/v1/inference/live` send JSON true to request a fresh read. Clients send no application frames. Each stream checks the active worker key, session expiry, membership, device authorization and worker participation before sending and every two seconds while idle. Idle checks send no hints. A failed check closes the stream. Reconnect through normal authentication and read the current state. A close alone gives no reason for the interruption. The separate `/v1/inference/preview?job=JOB_ID` socket emits Stage, Text and Done for a visible job. An unavailable preview returns 404. The same stream access checks apply to preview frames. An interrupted preview does not cancel the provider call. Use the durable job result to establish completion.

Run TestPinnedWorkerClaim with the HTTP adapter tests for representative pinned request and response checks. TestContractRoutes covers eight loopback reads. TestLocalDiagnosticService exercises Linux owner access, revocation and restart. TestLocalCredentials and TestLocalDiagnosticOwner check scope, timeout and lock behavior. These checks exercise selected exchanges and leave other operation variants and failure bodies for separate verification.

On a granted interface, the headless worker also accepts a TLS 1.3 session authenticated by a device certificate and signed user login. Worker sessions use the granted TLS endpoint. JSON `GET /v1/admin/view` returns the currently authorized administrator view. Signed writes use `POST /v1/admin/propose`. The current ordering device signs an ordinary initial handoff through `POST /v1/admin/order-on-worker`.

For a [lost ordering device](node-identity.md), the same personal owner can submit a signed `recover_order` proposal through `POST /v1/admin/propose` from another authorized installation. Copy Cluster, Worker, Authority, Owner, Head.Revision and Epoch from the current administrator view into Edit.Cluster, Target, Service, Value, Base and Epoch respectively. Leave Pool empty. Use a new command ID for this recovery and keep it for exact retries. A 409 requires checking the latest view and signed receipts. If the response was interrupted, reconcile that ID before proposing anything else. Verify that Authority equals Worker, Epoch advanced once and the receipt cursor matches Head. Recovery transfers ordering only. Separately revoke a lost device and check that both an existing session and a new login are denied. TestMeshOrderingRecovery exercises this sequence on a disposable worker.

`POST /v1/sync` accepts a worker view revision and up to 32 pool cursors for the current reader. A changed view returns its signed snapshot first. Otherwise, each requested visible queue returns at most 64 transitions. The request must fit 16 KiB and the response must fit 1 MiB after JSON encoding. Current readers group at most 16 pools per call so escaped 128-byte names and task IDs fit even with older workers. One reconciliation round visits every group. For wider requests the worker measures large queue payloads before signing. When needed it keeps up to 32 transitions per pool, preserving one full 64-row page if present so older readers can request immediate catch-up. Advance each cursor only to its own last verified revision and poll again until no more rows arrive. An unchanged batch returns `{}`. The app verifies the snapshot’s worker signature, cluster, user and device, and verifies ordered administrator receipts against the original owner device through the handoff. Access changes invalidate hidden views. The hash-text task endpoints submit, cancel, read task history and retrieve a result by task ID. New results carry a worker-signed receipt binding the artifact digest to its creator, task, pool and fenced execution attempt.

A negative queue cursor makes the sync request invalid (400). When the view is unchanged, the worker checks access before comparing each queue position. A position beyond that reader’s latest transition returns 409 with `queue_cursor_ahead`. No partial page or current head is included. Preserve the last verified cursor, check the active owner database and retry the same read after recovery. A denied pool still returns 403. Workers through 0.2.113 also returned 403 for an ahead cursor, so an older owner can still trigger local removal of cached data.

Login and protected requests return 503 with `membership_unavailable` if membership storage cannot be read. The sync handler returns 503 with `sync_unavailable` on a storage failure while assembling its authorized view or queue page. Neither grants access or establishes a membership change. Existing 401 responses require fresh authentication. Explicit denial still invalidates the affected reader’s cache.

A worker advertising `queuePages: "1"` at login accepts `Apparat-Queue-Pages: 1` on sync. For a nonempty Queues map the response then includes QueueSignature, a base64 Ed25519 signature by the same pinned worker as the authorization snapshot. Sign the compact Go JSON encoding of Domain, Cluster, User, Device, Cursor and Queues in that order. Domain is `apparat/queue-page/v1`. Cursor contains the requested Revision and Queues map. Map keys sort in Go JSON order. UsageHead travels separately and is excluded. See [queuePageBody](../internal/adapters/httpapi/replication.go). Older peers use the original TLS-only queue page format. Empty responses and signed policy snapshots retain their original format.

The client verifies the signature and requested pools before writing. SQLite checks the current policy revision and each starting cursor before committing rows and advancing cursors together. A full page requests immediate catch-up. A changed policy removes all cached rows outside its signed pool list for that worker, user and device. The administrator policy stream requires consecutive receipts. A missing receipt before the advertised head fails catch-up. Keep the last verified cursor and check the worker database before retrying. Revision gaps are normal when other users share a queue. Recovery can reconstruct current states when every task retains its newest event and revision. No automatic event deletion is enabled. This does not recover arbitrarily deleted tasks or replace the policy receipt chain.

### Host GitHub account directory

`GET /v1/admin/git/accounts` returns a JSON object with a `usernames` array for github.com. Requests require TLS 1.3, the enrolled device certificate, a live bearer session bound to that device, current SQLite administrator approval, and a host-local confirmation of the owner. The response uses no-store. Tokens, Git credential helpers and other providers are outside this endpoint. The provider operation below can enroll accounts on eligible workers. Local CLI login is also available. Existing workers keep their cluster access and must run `apparatd trust-host OWNER_FINGERPRINT` before sharing this directory.

Apparat pins the long-lived worker signing key. Reissued leaves must verify against that key. Invalid certificate chains abort the handshake. A valid change displays the old and presented fingerprints and defaults to keeping the host disconnected. Approval applies to this installation. The replacement must subsequently confirm administrator access for the same user and cluster before the saved registration moves. Restoring the original worker key preserves historical signing continuity.

### Worker provider operations and project registration

The confirmed worker’s TLS admin route `GET /v1/admin/git/providers` reports the compiled provider IDs, saved usernames, install and enrollment availability, and a reason for unavailable features. The optional EnrollmentReason field explains why the worker cannot enroll another account. Reason describes provider discovery or installation problems. The UI always offers anonymous Git. Discovery announcements and cluster policy feeds omit this directory.

`POST /v1/admin/git/operation` accepts a provider ID, a client-generated ULID, and install, enroll, clone, status, or cancel. A clone also takes a GitHub owner/repo and optional account. The worker selects executable, arguments, source hostname and destination. Status is bound to the initiating admin user and device. Active work periodically rechecks authorization. One worker operation runs at a time. Completed status expires after fifteen minutes. Repeating a clone uses its checkout receipt and registration to recover across worker restarts. Enrollment codes are ephemeral and only the initiating device sees them. Linux enrollment stages CLI files in a private tmpfs directory and requires an unlocked default Secret Service collection. Confirm on the GitHub verification page; the host saves its account through the system CLI. An interrupted machine can leave temporary files in its private tmpfs directory until reboot.

`GET /v1/admin/git/projects` lists remote-created checkout summaries from this worker. The app presents the worker hostname and revision in Projects. This compatibility route returns read-only metadata. The GUI uses the paged workspace catalog and the scoped workspace routes for project operations. Additional destination roots remain future work.

#### Client operation sequence

Use the pinned worker listener on an enabled interface. All four Git routes require the same TLS 1.3 device certificate, live device-bound bearer, current SQLite admin grant and host-local owner confirmation. The GitHub account authorizes a transfer at GitHub. It cannot authenticate the caller to Apparat.

| Step | JSON contract |
| --- | --- |
| Discover | `GET /v1/admin/git/providers` returns an array with `ID`, `Name`, `Tool`, `Installed`, `Accounts`, `CanInstall`, `CanEnroll`, `Reason` and optional `EnrollmentReason`. A locked keyring can prevent enrollment while a saved account remains usable. Interpret capability flags independently. |
| Start | POST to `/v1/admin/git/operation` with `{"Provider":"github","Operation":"clone","ID":"01ARZ3NDEKTSV4RRFFQ69G5FAV","Repo":"example/project","Account":""}`. Omit or empty the account for anonymous GitHub access. Use `install` or `enroll` with their own new IDs. |
| Follow | POST the same provider and ID with `Operation` set to `status` or `cancel`. The GUI polls pending jobs every two seconds. HTTP 200 carries a `State` of `pending`, `completed` or `failed`. Read `Message` for progress or failure, `Code` during device approval, `Username` after enrollment and `Project` after a clone. |
| Recover | A different initiating device cannot poll or cancel the job. Reuse the original ID and identical inputs to retry a clone. An unrelated request for an occupied checkout fails. After restart or status expiry, refresh the worker listing to find a completed registration. |

Jobs have a 16-minute deadline. The worker rechecks active authorization every second. It retains up to 128 jobs, including terminal results until expiry. Invalid inputs or provider return 400 at request validation, missing status returns 404, and a busy worker or conflicting reuse of an ID returns 409. Some input and transfer failures arrive in a terminal job status. Missing or device-mismatched bearer credentials receive 401 and insufficient current access or absent owner confirmation receives 403. TLS verification can end the connection before HTTP.

#### Host prerequisites

The installer uses fixed local package commands. Linux supports apt, dnf and zypper under root or an authorized noninteractive sudo rule. Platform adapters also recognize Homebrew on macOS, WinGet on Windows and pkg inside Termux. A standalone mobile app can act as a client. Release 0.1.72 qualified the Linux worker and Linux/Android GUI clients. An installer adapter alone does not qualify another OS as a network worker.

Remote enrollment currently requires a Linux worker with multi-account GitHub CLI, tmpfs at `/dev/shm` and an unlocked default Secret Service collection accessible through Python GI in the service account’s session. The client directs approval to `https://github.com/login/device`. Only the worker handles the token. It verifies the enrolled username, checks protected storage and preserves the previous active CLI account when publishing the configuration. If the chooser reports enrollment unavailable, use the worker account’s local CLI login and refresh. If provider discovery itself fails, verify the API network grant, saved worker fingerprint, owner confirmation and current admin access before retrying.

## Worker capability inventory

With an admitted device-bound worker session, `GET /v1/inventory` reads the latest observation without triggering a probe. `Observed` is Unix time in seconds. The worker-owned `Configured` flag remains true across restarts and failed health checks after a verified port is saved. Capacity counters and model sizes use bytes. Missing measurements are null. `Models` lists installed names, whether each is loaded, and whether it supports text completion. Only administrators receive the configured port and detailed probe diagnostics. Clients expire capabilities after 120 seconds.

Administrators can call `POST /v1/admin/inventory/ollama` with `{"Port":11434}`. The worker checks its own IPv4 loopback and saves a successful change in local SQLite. An executed trial returns HTTP 200 with `Inventory` and an `Error` string (empty on success). Invalid ports return 400, unauthorized requests are denied, and a missing monitor returns 503. Neither endpoint accepts prompts.

## Cluster inference

Use the granted worker TLS listener. The device-bound bearer on `POST /v1/inference` authenticates a current member. Send JSON with an `Operation` field. Protocol 2 reports its version in `status`. Ordinary authenticated cluster sync carries saved worker registrations on administrator connections. A missing peer remains a participant. `global-intake` accepts a user-scoped turn into Chat Pool and returns `received` after durable storage. Reuse the same home, session, turn and contents after a lost acknowledgement. `session-home` returns the existing writer for an accessible session. `job-state` reads a job state without its output. Members use `status` for live counts, timing and validator observations, `tasks` for a pool's next 64 metadata rows, and `task` or `result` for one of their own jobs. `submit` binds the immutable input to the authenticated user and device. Task and conversation contents are private data.

Global reads include `global-list`, `global-get`, `global-version` and `global-chunk`. Use `global-post`, `global-rename`, `global-control`, `global-fork`, `global-context` and `global-thinking` for session changes. The terminal workflow uses `global-terminal-decide`, `global-terminal-started` and `global-terminal-result` with the original turn. Stable session and turn IDs permit retry after a lost response. Send edits to the deterministic transcript writer and read committed revisions from any replica. History pages contain up to 32 headers. For long transcripts, keep the same user, session, revision and byte count throughout a read. Each page must start at the next byte offset. Restart at offset zero after an inconsistent reply. Project session operations use the owner's existing workspace route and its read and write checks.

`POST /v1/inference/peer` authenticates a pinned worker certificate against synchronized authenticated worker membership. Replication admits a job with its immutable digest. A confirmation binds roster revision, job, digest, executor and attempt. Ownership and terminal receipts use the same identifiers. A validator may withhold a grant or report its current holder. Missing validators keep work pending. `GET /v1/inference/live` upgrades an authorized device connection to a WebSocket and emits a boolean change hint. Refresh with ordinary authenticated reads after a hint or reconnect.

Both inference POST routes decode one InferenceCommand JSON object with a 512 KiB request limit. Unknown fields, extra JSON values or a wrong content type return 400 when the decoder runs. The [OpenAPI descriptions](openapi/apparat-v1.yaml) list the shared envelope and the separate operation sets. Only fields relevant to an operation carry meaning. A successful response uses InferenceReply. A denied peer receives 403. A rejected operation or invalid model block returns 409. An unavailable inference service returns 503.

The worker reads one queue record at a time during maintenance or rejoin. Each ledger page must report the original job ID and total byte count. A missing first record indicates the end of the scan. A missing continuation or changed page interrupts recovery. Retry from the last committed record. Both ledger and transcript pages carry at most 128 KiB of decoded bytes. The reader still assembles one full record in memory.

Peer recovery has two specific exceptions to the normal active roster check. `participation-state` lets an active or inactive roster peer read signed participation records and the roster revision. `rejoin-ledger` requires the caller's matching joining proposal ID. Neither response authorizes new work. For active members, `sealed-receipt` checks the executor and exact stored claim. `restore-result` requires the executor, matching job and output, subject to the destination's stored state. `cancel-generation` checks the requested identity and job. `decision-check` tests the named user's pool access and model compatibility. `approved-terminal` requires the session home and an outstanding approved job at the bound host. See [participation](../internal/app/inference_participation.go) and [terminal approval](../internal/app/chat_approval.go).

Run the two-worker acceptance with `python3 scripts/build_gate.py -- go test -count=1 -run TestInferenceAgreement ./internal/app`. To exercise an actual Ollama installation, set `APPARAT_QUALIFY_OLLAMA_PORT` to an authorized loopback port and `APPARAT_QUALIFY_OLLAMA_MODEL` to an installed completion model. This mode uses disposable worker databases and sends one inference request to the selected model.

Worker inventory resources optionally include `PhysicalCores`, `CPUFP32PerSecond` (scalar CPU operations per second) and `HostBootDigest` (a Linux boot-scoped identifier for deduplicating local hardware reports). Older workers can still contribute their existing capacity fields.

For an initial project workspace `agent-post`, use the same new ID for the thread and the first turn. The owner creates the Markdown session with the opening sentence as its title. Retry with the same IDs and input after a lost response. Subsequent turns use new turn IDs.

Authenticated inference operation `model-speed` takes a ModelRef and returns the responding executor’s aggregate prefill and eval tokens per second across completed jobs for that model. Only completed stop, tool-call or length results with over 100 uncached input tokens, over 100 output tokens and positive durations qualify. The exact model reference determines the aggregate. The separate status benchmark lists up to five recent qualifying executions per model name for this caller and executor. Each missing rate is null. The response contains no job inputs or outputs.

`POST /v1/inventory/hardware` exchanges installed capacity on the existing authenticated worker connection. A GUI can update only the device bound to its session. The worker returns reports for visible approved GUI devices, excluding revoked devices. After synchronization a console limits cached reports to its signed directory, the reporting worker and the reader itself. It applies the same restriction to a late hardware response. Connection loss alone leaves visible capacity intact. Live utilization and model availability still use timestamped inventory.

For a queued job, `job-state` can return more than one worker ID in `Status.Awaiting`. The responding worker lists required peers that did not answer or reported the job missing in its last confirmation or ownership round. A reachable peer can still need the job before it can confirm. An empty list supplies no evidence of ownership or completion. The planning client merges known IDs across responding replicas. Its claim checks resolve on the corresponding claim or result. The checklist can retain prior waits while the job is still queued.

<a id="provider-traffic"></a>
Native inference executors record each HTTP request write (`provider_request_written` or `provider_write_failed`) and first response byte (`provider_response_started`) under component `inference` in local rotating logs. Match `job_id` and `correlation_id` to the job and ownership attempt across executors. Callbacks can arrive out of order. A response can be an error, a failed write can be partial and log records can be lost. Compare with independent provider counts and durable results. Never use these events to decide whether to retry. The events omit payloads, addresses and error details and add no API fields.

<a id="recovered-owner-claims"></a>

For worker-owned jobs that were queued or owned at startup, the owner uses the existing peer operation `inspect` before confirming a proposal. It also checks before resuming its own sealed grant across a roster change. A reply from each other active roster member is required. A peer can explicitly report no job or no reservation. A transport failure leaves recovery pending. A reservation or grant must match the proposed remote claim exactly. A terminal observation blocks execution. The original remote executor can repeat delivery when it reports the exact finished claim and all other holders agree. The owner still requires the normal authenticated delivery sequence. Inspection carries no output and grants no authority. After a roster change, an active peer can report a finished holder outside the current roster. Its identity identifies the original execution only. That former member cannot inspect, confirm or deliver through the active peer endpoint. New jobs retain their existing voting rules.

After rebuilding its claim table, a candidate executor uses the existing peer operation `inspect` for a queued client-owned job. It waits for all required replies. A prior reserved or owned attempt must match the same executor, job, digest and revision, and the reported attempt IDs for that executor must agree. The executor repeats `confirm` and `own` before provider start. A missing packet can be replicated with its original identity. An interrupted provider start still follows the indeterminate-result path. Reordered withdrawals preserve the highest withdrawn attempt for each executor in the live claim table.

Use JSON POST bodies of at most 512 KiB on the inference route. Unknown command fields fail decoding. For a client-owned job, `cancel-generation` uses the original job ID and the authenticated device and user. A `cancelled` reply acknowledges that the worker recorded the request for that combination. It can arrive before submission. A sibling device signed in as the same user cannot cancel the original device’s job, and a late Stop preserves an already completed answer. A disconnected request may have no effect. Read `job-state` and `result` by ID. If Stop arrives while queued, the task list, individual task, job-state and result reads show `cancelled` without an output. This state survives a scheduler restart. A finished job whose output has `finish` equal to `cancelled` is distinct from a completed answer. The worker-owned chat controller propagates its own stop to roster members. A client may never assume a missing receipt means it should start another job.

For a worker-owned cluster chat, track the turn separately from the inference job. After an indeterminate provider outcome the owner can resume the saved model request under a new job ID. The previous receipt remains indeterminate. Global chat exposes the retry count on the step. Project chat includes a recovery row before the answer. Reconcile by session and turn before deciding whether to send any further input.

To stop a pending turn, use `global-control` with the session and target turn or workspace `agent-control` with the thread and target turn in `Base`. Leave the replacement ID and guidance empty. A recorded Stop fences late answers from the transcript. Cancellation propagates separately, so a completed inference receipt can coexist with a stopped turn. Check the transcript for the user-visible outcome and the task for the execution outcome. Connection closure alone cannot confirm that the provider has stopped computing.

## Apparat transit v1

Transit is a connection layer below the existing HTTPS and WebSocket APIs. It has no URL. A Linux peer accepts mutually authenticated TLS 1.3 on an explicitly granted interface at TCP 44572. Each neighbor verifies the node certificate chain and checks the peer key against its own directory. Discovery uses already authenticated device names or roster IPs. DNS answers supply candidates only.

The client sends one JSON object of at most 4096 bytes. The following schematic uses placeholders for keys, time and signatures. Empty key and signature fields do not authenticate a user. The admission test substitutes a fresh deadline and separately checks replay. See the production encoder in [mesh.go](../internal/app/mesh.go) and [round trips](../internal/app/mesh_test.go).

```json
{"Version":1,"Cluster":"cluster-id","Target":"worker-pin","Nonce":"0123456789abcdef0123456789abcdef","Expires":1893456000,"Path":["caller-pin"],"Binding":{"Binding":{"Domain":"apparat/personal-device/v1","User":"","Device":""},"Signature":""}}
```

Use a random 128-bit hex nonce and Unix expiry nine seconds ahead. Reject malformed hex, empty path members and expiry at or before the current second. Hexadecimal letter case does not change nonce identity. Each forwarder appends its own pin and supplies its own signed GUI binding or uses worker membership. The last entry must match the TLS peer. Each receiver checks local scope, active target and caller. Unknown fields, expired or over-15-second requests, repeated IDs, duplicate paths, loops, unknown targets and unsupported versions close the stream. Addresses, URLs and ports are never request parameters. A relay uses the locally registered unicast worker address on TCP 44571 or tries another authorized peer. Ordinary direct connections can still use explicit ports.

After a failed TCP connection, a personal desktop service may resolve its own saved name for the active worker. It considers the first four results within two seconds and the existing route deadline. Only private IPs on 44571 qualify. The relay checks the worker TLS identity before opening the forwarding socket and rechecks the registration. The origin still authenticates the worker over the forwarded stream. This lookup neither signs in nor updates a registration. Dedicated relay grants retain their exact addresses.

Without an extension, success byte 0x01 acknowledges connection setup. Current peers negotiate the [route report](#neighbor-route-reports). A negotiated [route hint](#device-requests-and-route-hints) may use 0x02 with a bounded announcement instead. The client then negotiates a separate worker TLS session with the expected pin and sends its ordinary signed challenge response. Only the destination processes application credentials and checks operations. A rejected inner request retains its usual HTTP status. A dropped connection after POST /v1/inference with Operation submit can leave an unknown outcome. Reconnect and read job-state for the original ID, then fetch result. An acknowledged connection says nothing about admission, claim, provider start or completion. Use the owner's existing cancellation action and read its result before treating a job as cancelled.

Each peer tries up to four candidates with a four-entry path limit. The initiating route budget is seven seconds. Before each neighbor attempt the relay divides the remaining deadline by the number of distinct eligible candidates still to try, including that neighbor. The share covers TCP, TLS and the hop acknowledgement. An early failure leaves the unused time for subsequent attempts. The setup deadline is cleared on success. The established stream then has its own lifetime. Recent successes are hints for 30 seconds. On failure the next search continues after the last peer tried for up to five minutes. Both share a volatile cache of at most 256 local device, user, cluster and destination combinations. Concurrent failed searches cannot displace a newly learned success. Up to 2048 unexpired nonces and 16 concurrent forwarding streams are accepted. Streams close after five minutes or 32 MiB in either direction. A relay closes both directions after two minutes without a successful write in either direction. Each direction allows a 256 KiB burst and sustains at most 8 MiB/s. A blocked destination stalls its reader. These are local forwarding limits. Closing a connection leaves the job with its owner. Resume a subscription or reconcile the original job ID. Local authority is checked again every two seconds. The desktop daemon reconciles Linux listeners on its two-second polling loop. The Linux worker helper checks the original profile grant on each forwarded chunk. Its outer connection has a separate five-minute and 64 MiB combined limit including TLS framing, so it may close first. A new subscription uses the original authenticated API. Route hints are volatile and cannot change durable membership. Reports travel only on demand. There is no periodic broadcast.

Inference status includes Host for reconciling authorized peers and Setups by tag. Install requests require an exact catalog tag and destination worker. A worker returns the last terminal phase and digest after restart. When finish is invalid due to a peer changing membership, the executor checks participation-state before using restore-result with the original job, claim and output. Never re-dispatch a sealed receipt or replace conflicting ownership.

### Synthetic discovery and recovery

The Go saved-name resolver accepts a unicast reply only when the operating system identifies the selected receive interface and the source belongs to its subnet on port 5353. A matching source address on another adapter is insufficient. In [TestDocumentedDiscovery](../internal/adapters/discovery/browse_test.go) a DNS-SD response from 192.0.2.6 on the selected 192.0.2.0/24 network supplies this SRV answer. A zero TTL withdraws the candidate. Verify the expected pin before login.

```text
alpha._apparat._tcp.local. 30 IN SRV 0 0 44571 alpha.local.
```

For the schematic request above, a negotiated route report starts with byte 0x03 and a two-byte big-endian length. This example shows the payload alone. Observation and expiry use milliseconds. [TestMeshDocumentedFrames](../internal/app/mesh_reports_test.go) checks the report at its observation time and rejects it at expiry.

```json
{"Version":1,"Origin":"bridge-pin","Cluster":"cluster-id","Target":"worker-pin","Nonce":"0123456789abcdef0123456789abcdef","Role":"console","Path":["caller-pin","bridge-pin"],"Hops":1,"Sequence":1,"Observed":1893455991000,"Expires":1893456021000}
```

An acknowledgement opens transport only. The console then authenticates the pinned destination over the inner connection. After losing an admission reply, sign in again and send the first request below. Use one JSON object per POST to `/v1/inference`. The second reads the saved result. Send the third only for an authorized Stop, then check the original ID again. The final example is deliberately invalid. A caller cannot supply a new transport destination in this request.

```jsonl
{"Operation":"job-state","ID":"01ARZ3NDEKTSV4RRFFQ69G5FAV"}
{"Operation":"result","ID":"01ARZ3NDEKTSV4RRFFQ69G5FAV"}
{"Operation":"cancel-generation","ID":"01ARZ3NDEKTSV4RRFFQ69G5FAV"}
{"Operation":"result","ID":"01ARZ3NDEKTSV4RRFFQ69G5FAV","Destination":"example.invalid"}
```

[TestDocumentedRecovery](../internal/adapters/httpapi/worker_contract_test.go) exercises the decoder. The owner’s queued receipt confirms durable admission. Ownership identifies the agreed executor and attempt. Dispatch records the start boundary. A finished receipt carries the outcome. A lost response at any step calls for reconciliation of that same ID. [Receipt recovery tests](../internal/app/inference_receipt_test.go) verify these boundaries on independent stores.

## Experimental Linux local API v1

The development Linux endpoint is private to one installation. See the [protocol implementation](../internal/adapters/localclient/README.md), [authorization design](architecture/daemon-client.md) and [tests](verification/desktop-rehearsal.md). A client obtains the installation-bound locator from the private node root and authenticates the Unix socket owner. An ephemeral capability, directional message proofs, fresh challenges and a server epoch protect the exchange. Reject a mismatched version or owner before forwarding personal data. Do not expose the locator over HTTP or include its contents in diagnostic output.

| Grant | Wire operations | Owner and verification |
| --- | --- | --- |
| Local diagnostics | `api-address`, `api-token` | Checked local account, private endpoint capability and explicit loopback permission. Issuance also requires an unlocked device and, for encrypted installations, an unlocked owner session. |
| Display | `status`, `services`, `read`, `watch`, `change`, `display`, `display-save`, `display-check` | The daemon reports PID, role, version, local device key state, transit and personal lock separately. Placement uses a durable revision. Display edits require their original base. Reload on conflict. |
| Local consent | `authorize` | The Linux daemon verifies the kernel peer executable against the pinned signed GUI catalog or asks for explicit process approval. The daemon reserves one of four personal display slots before asking for consent. An excess connection closes without a prompt. The reservation lasts through approval, the live lease and cleanup of active requests. A rejected or cancelled request releases its reservation. Further requests require the same PID and token. Close, identity change or expiry withdraws the grant. |
| Enrollment only | `receive-identity` | A user who chose Join can receive one identity through the daemon prompt. Reconnect and authorize before using personal commands. |
| Identity and settings | `review-diagnostics`, `rename`, `check-worker`, `pair`, `claim`, `speech`, `save-speech`, `save-personal-display`, `network` | Personal commands use daemon services. Native prompts handle secrets. Diagnostic review returns only success or failure to the display. A network edit checks the prior selection and current profiles. The client retains speech capture. |
| Personal device requests | `device-requests`, `device-decision` | Only the unlocked personal lease can inspect or decide a pending request. Match owner, device session, request ID and expiry at decision time. |
| Cluster and project catalog | `cluster`, `page-action`, `directory`, `refresh`, `catalog`, `projects`, `default`, `set-default`, `register`, `remove`, `setup`, `providers` | Rebuild projections from the current owner. Page references are single-use, session-bound and time-limited. A failed rename-local page action with notice local_name_saved confirms the local write only. Reopen the directory and check the worker label before retrying. A missing notice leaves the outcome unknown. Resolve changed membership and permissions again at the owner. |
| Checkout and streams | `git`, `workspace`, `terminal`, `watch-directory`, `watch-preview` | Route requests to the checkout or session owner. Enforce its path, project and control checks. Reject out-of-sequence updates. Fetch a new snapshot after interruption. |
| Inference and planning | `models`, `model-settings`, `model-save`, `thinking`, `install-model`, `cancel-model`, `control`, `fork`, `decision`, `planning`, `saved-planning`, `save-planning` | A local grant alone cannot authorize a remote change. The destination enforces model, queue and user access. Reconcile a missing answer before repeating a mutation. |
| Local maintenance | `prepare-upgrade` | Only a peer running the same daemon executable can request a voluntary exit. Admission must be idle and the runtime must successfully fence work. The lifecycle coordinator checks for a clean process exit. A dropped acknowledgement requires inspecting the owner. |

For a personal Linux `claim` the daemon owns the native worker trust prompt. A failed reply can identify `declined` or `review-changed` in its ID. Both remain failures. Only the first indicates a decision to keep the worker disconnected. The second requires a fresh comparison. Older daemons can omit the ID and older clients show a generic failure. Ignore Notice on any failed claim. Neither an unknown ID nor a lost connection confirms enrollment. The personal-device request inbox remains separate.

Failed private Linux `terminal` replies clear Workspace. Only a temporary transport interruption carries Notice `terminal_unavailable`. The attached display may refresh the same live screen after a lost screen read, input or resize. It never replays a write. Unknown or absent notices, including failures from older services, stop automatic recovery. Older displays ignore the notice.

For global chat input and resize, the display sets the private terminal request Base to `terminal/` followed by the displayed worker checkout ID, or just `terminal/` for the local clone directory. The runtime rejects a different current binding before forwarding and clears the precondition on a match. This does not grant access. Legacy callers omit Base and legacy services cannot enforce the check. Update both ends for protection during a new binding.

An authorized directory read can request [private worker sign-in measurements](architecture/daemon-client.md#private-worker-sign-in-measurements). For the private contact fields, also set Source to `inventory-contact-v1` with Variant `worker-status-v1`. Each visible worker inventory can then include a sibling Contact object with LastContact in Unix seconds and Retrying as a boolean. Older peers can omit the measurements. They are local observations and do not appear in public worker JSON.

Linux displays can set ID to `peer-status-v1` on the private directory request. If the paired-device query fails after a successful worker read, the daemon returns the worker rows, omits partial peer data and sets PeersUnavailable to true for those displays. The next successful read clears the condition. Older displays receive an empty peer list on failure. Older daemons can still fail the entire request.

For a missing display-save acknowledgment, send display-check with the exact original DisplayEdit, including its 32-hex-character ID, base and proposed state. This read requires the same private display capability as a local presentation edit. It cannot change model settings, retrieve history by enumeration or authorize a personal operation. An ok reply proves past acceptance. Read display again to check the current value. Conflict means the same ID was used with different content. Unknown means no receipt is available. An older daemon can reject this method. None of these failures permits automatic resubmission. The display client checks once on an ambiguous failure while its context remains active and reports a conflict if the accepted value has since changed. See [receipt retention](database.md#local-display-edit-receipts).

File saves use the personal workspace operation. When a Linux display receives no usable reply to a save, the local client returns ErrSaveUnconfirmed. A response that reports failure follows the existing workspace error mapping. The display retains the ID, document address, opening revision and text digest for an explicit retry. There is no automatic retry or new wire method. The daemon still checks the current access and may recover a pending worker operation from the draft.

The Linux daemon handles at most 16 simultaneous local connections, including active control sockets and watches. Excess connections close immediately. The outer frame limit is 16 KiB. Personal messages use authenticated segments with a 4 MiB aggregate limit per direction. Ordinary socket exchanges have an eight-second limit. The server bounds ordinary window work to five seconds, ordinary personal operations to 90 seconds and personal approval to three minutes. Pair and receive calls allow eight minutes including local setup. The incoming request itself expires after five minutes. A lease lasts up to 30 minutes. The first implementation closes the GUI upon lease loss. Preserve drafts before expiry. Automatic reconnection with pending edits, larger transfers and historical operation lookup for every mutation remain open.

## Model transfers

An administrator sends `install-model` with the destination in `Model.worker`, the catalog tag in `Model.name`, provider in `Model.provider`, workload in `Pool`, attempt in `ID` and an optional `Source` fingerprint. An empty Source requests registry access. Peer requests require PeerInstall and an exact approved package. Current displays supply a stable ID through the runtime. For install-model, setup-v1- precedes the lowercase hexadecimal SHA-256 of the compact Go JSON array [cluster, previous attempt ID or empty string, Operation, Pool, Model, Source, Variant, Registry]. Use [SetupOrderID](../internal/domain/model_setup.go) for exact field order and omission rules. The worker compares that ID against its current predecessor under the setup lock for a new admission. A mismatch returns HTTP 409. Legacy opaque IDs remain accepted. An older caller that omits the ID gets a new random ID from the runtime and cannot rely on replay across submissions. The destination persists the attempt ID and a digest of the caller and effective request atomically with initial progress. An identical retry of the current admission succeeds without restarting. Changing the source, caller or model under the same ID, or replaying an older admission after replacement, returns HTTP 409. Refresh status before retrying. Older displays without a recorded digest require a fresh status read and an explicit new attempt if needed. The destination owns the setup revision. cancel-model must match that attempt and tag. Inference status includes InstallerTags, Offers (tag to bytes) and Setups (ID, Source, Manifest, Revision, Phase, Completed, Total, Digest, Port and Version). Only fresh inventory can confirm current readiness. An active transfer can end with Access withdrawn if the destination can no longer verify participation or the initiating administrator’s access. A failed queued cancellation write leaves the original attempt pending. Reconcile the operation ID before retrying.

Active worker peers use POST /v1/inference/peer with model-progress for setup snapshots, model-manifest to check an offered catalog variant or model-block for a catalog Model.Name, Pool, Blob digest and aligned Offset. Each response carries at most 2 MiB of binary data as base64 Block. Membership, participation and file availability are rechecked. Reject broken transfers. See [source policy](model-distribution.md).

CheckingPackages lists tags with candidate files under inspection. Suppress a redundant Download while a matching source checks its files. An existing verified Offers entry from another eligible source can still be used.

### Authenticated peer model registry

Workers advertising VersionedCopies can read from another capable worker on the same pinned HTTPS listener. OfferVersions maps catalog tags to approved installed manifest digests. A missing version selects the original catalog package. The install command binds Registry, Variant, Source, Pool and Model to a single destination attempt. Unknown versions fail. Copy never invokes an external pull. Earlier nodes can use the original model-block path for original pins only.

* GET or HEAD `/v2/apparat/<package digest>/manifests/latest` returns the compact local catalog representation with a trailing newline. The repository identifier is the 64-character package pin. Docker-Content-Digest describes the transmitted representation, whose formatting may differ from the upstream bytes. The client compares all bytes to its independent copy.
* GET or HEAD `/v2/apparat/<package digest>/blobs/<sha256:digest>` selects a component within that package. GET requires one aligned Range of 2 MiB or the final shorter remainder. Validate status 206, Content-Range, length and digest header. Hash the complete assembled file before import. HEAD reports full length.
* This is a read-only Apparat subset. There are no anonymous requests, arbitrary uploads, registry credentials or redirects. Both endpoints enforce node certificates, active roster, participation and LAN policy. Invalid ranges return 416. Authorization or unavailable content can return 403. Setup conflicts return 409 with a bounded reason. Only recognized reasons cross the personal session boundary.

RepairTextCopy signals that a worker can recover a failed text import using the previous source, package manifest and the currently installed digest. A nonempty Model.Digest on an install command is rejected unless those identities match a failed text runner receipt. Refresh provider identity again before local creation.

### Replica catch-up

Sync processes all requested pool batches and one authorized policy receipt page before retrying full queue pages. A verified demotion replaces the administrator view and clears its receipt cursor before requesting reconnection. A promotion requires fresh authorization.

## Device requests and route hints

The Linux desktop's existing granted TCP 44572 listener negotiates TLS 1.3 with device certificates. ALPN `apparat-relay-join/1` accepts one purpose byte (1 for relay, 2 for identity) after the client verifies the server device pin. The server binds the pending entry to the peer key, owner and live connection for at most 300 seconds. Only a personal lease can list or resolve entries by ID. A positive decision returns one JSON object containing either Grant or Identity. Failure closes the stream. Never log transfer bodies. See [approval semantics](node-identity.md#personal-device-pairing).

For transit with older peers, `apparat-mesh-hints/1` permits success byte 2 followed by a big-endian uint16 length and at most 1024 bytes of owner-signed JSON for one alternate. Verify owner, cluster, target and expiry before caching. Since each v1 announcement lasts 24 hours, only a strictly later signed Unix expiry replaces the stored alternate for the same owner, cluster and target. Equal-second conflicts retain the first candidate. Run TestRelayHintFreshness and TestMeshSearchRecovery. Other successes use byte 1. Every next hop must prove the pinned device key. Run TestDeviceRequestInbox and TestDeviceRequestExchange with isolated roots.

### Reconnecting to a saved name

Name recovery uses the existing TLS probe and authenticated session endpoints. DNS supplies candidate addresses only. The console checks the saved pin before sending a personal login and requires approved access before recording a move. Worker and loopback HTTP listeners report a fixed transport error without peer addresses or raw handshake diagnostics. Verify with `TestTransportLogPrivacy` and `TestMeshWorkerNameRecovery`.

### Neighbor route reports

For transit, TLS ALPN prefers `apparat-mesh-routes/1` to `apparat-mesh-hints/1`. Enrollment has its own protocol. After connecting downstream, the authenticated neighbor returns byte 3, a big-endian uint16 length and up to 2048 bytes of UTF-8 JSON. The new protocol requires this frame. Peers without a common extension must use their existing compatible negotiation or reject the connection.

| Field | Check |
| --- | --- |
| Version, Origin, Role | Version 1, immediate TLS peer fingerprint and one of `worker`, `console` or `relay`. A role conveys no permissions. |
| Cluster, Target, Nonce | Exact values from this connection’s request. A report cannot be reused for another destination or fresh nonce. |
| Path, Hops | Request path plus the responding neighbor. Hops counts relays from that neighbor onward, including itself. Zero means unknown distance through a legacy hop. A known count plus earlier relays cannot exceed four. Downstream device names and addresses are omitted. |
| Sequence, Observed, Expires | Increasing positive sequence at the sender. Unix milliseconds for observation and expiry, 30 seconds apart. Reject expired observations and clocks over 15 seconds ahead. |
| Hint | Optional owner-signed alternate, at most 1024 bytes. Apply the [separate validation rules](#device-requests-and-route-hints) before storing it. |

Each receiving peer measures setup locally. A volatile cache holds up to 256 observations or failure records across device, user, cluster, target and immediate peer. Old or equal sequences and delayed successes from before a withdrawal cannot update a live entry. The stream still needs pinned worker authentication. Expiry or eviction changes only routing preference. Invalid framing, mismatched request fields or an invalid path close that attempt. See [route reports](../internal/app/mesh_reports.go) and [negative cases](../internal/app/mesh_reports_test.go). An updated hop filters local exclusions before dialing or advertising an alternate. It retains the authenticated next-hop identity locally to recheck participation before acknowledgement and every two seconds while forwarding. This adds no wire fields. [Withdrawal tests](../internal/app/mesh_read_load_test.go) exercise pending and live streams. A committed local exclusion also closes the matching sockets on that runtime. Reinstatement permits a new dial. It cannot resume a prior stream. A pending participation command can originate through an eligible neighbor while the final worker is paused locally. Forwarding peers apply their own current authorization.
