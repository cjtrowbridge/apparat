# Apparat 0.2.1 architecture specification

**Approved target.** [Execution plan](../../plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md) · [Lifecycle](../lifecycle.md) · [UI contract](../ui/README.md) · [Acceptance](../verification/daemon-migration.md)

This is the authority for the 0.2.1 ownership change. The [architecture contract](../architecture.md) still governs package boundaries, project ownership and provider isolation. The [roadmap](../../ROADMAP.md) sets ordering. The baseline is 0.1.181, commit `c49a50f`. No part of this document announces a shipped upgrade. IDs identify durable requirements. Wire shapes below describe semantics to prove before freezing an encoding.

## A01 · One installation, one owner

A minimal install contains `apparatd`. On a desktop the optional `apparat` executable attaches to the running node. One or more authorized clients can attach, sleep, crash, upgrade or disappear without creating another identity, modifying service availability or taking over the database. On mobile the package contains the same runtime and a native lifecycle adapter. A device with no inference provider is a complete node. Desktop startup, login, screen unlock, app open and personal sign-in are five different events.

```text
GUI / CLI / approved local integration
        │ private authenticated command, query and subscription interface
        ▼
apparatd  ── installation lock, device keys, database, migrations, event log
        ├── sessions, policy, scoped access, revocation, audit
        ├── discovery, routes, health, replication, queues and scheduling
        ├── projects, Git, terminals, tasks, artifacts, agents and knowledge
        ├── hardware, service drivers, model lifecycle and execution
        └── approved listeners ── pinned end-to-end transport ── peer daemons
```

### Migration map

| Baseline owner or dependency | 0.2.1 responsibility and proof |
| --- | --- |
| [Desktop](../../cmd/apparat), [worker](../../cmd/apparatd) and [mobile](../../cmd/apparatmobile) each compose runtime behavior | Desktop depends on a typed client. Worker initializes the runtime independently of a window. Mobile creates it once under platform supervision. Prove a second launch only attaches. |
| [Runtime](../../internal/app/runtime.go) branches on GUI mode, personal identity, Linux and `WorkerEvents` | Replace process-mode authorization with explicit capabilities, principal, installation policy and platform support. No inference enrollment, queue ownership or extra listener follows from enabling the daemon alone. |
| [GUI](../../internal/adapters/gui) queries, runtime callbacks, direct OS operations | Inventory every query, mutation, subscription, native callback and cancellation. Move durable work behind the same command handlers. Retain native dialogs, document grants, rendering and user input in platform/client adapters. |
| [Persistence](../../internal/adapters/persistence), [identity](../../internal/identity), [domain](../../internal/domain) | Keep existing stores, keys, revision rules and immutable records. Only the runtime opens product SQLite. Offline migration and restore take exclusive ownership after stopping it. |
| [Discovery](../../internal/adapters/discovery), [HTTP](../../internal/adapters/httpapi), [mesh](../../internal/app/mesh.go) | Keep scoped listeners and authenticated worker operations. Replace any sidecar SQL policy writes or reads with daemon-owned snapshots and commands. Separate transport support from administrative authority. |
| [Platform](../../internal/platform), [updater](../../internal/adapters/selfupdate), [installer](../../scripts/install_worker.py) | Supervise service independently. A narrowly scoped installer/updater coordinates processes and activated versions. A running process cannot certify its own replacement. |

Use one canonical installation root per OS account by default. Normalize paths and detect alias paths, symlinks, competing owners and live sockets before starting. An explicit second root requires distinct identities, ports, service units and provider ownership. Keep release directories outside user data. Preserve private permissions, artifact history, owner paths, database files and local provider settings. A second client or GUI uninstall cannot initialize, wipe or migrate an owned root.

## A02 · Process lifecycle and failure semantics

1. Supervisor starts the daemon with a defined account, root and private runtime directory. Acquire the OS lock, inspect version and recovery journal, check ownership, then initialize logging without truncating another process's diagnostics.
2. Resolve device key state. Missing data on a known node enters recovery. A fresh unconfigured daemon exposes only local setup and diagnostics. A locked or inconsistent device cannot advertise authenticated capabilities. No silent replacement keys.
3. Check migration compatibility and open the database under the lock. Reconcile accepted operations, interrupted runs, membership, withdrawals and receipt backlogs before voting or leasing. Establish the local API and expose readiness by subsystem, including degraded state.
4. Watch permitted interfaces, connectivity, power and storage changes. Start only authorized drivers. Retry transient failures with bounded backoff and jitter. Preserve local reads while peers are unavailable. Rebuild observations after resume or address changes.
5. Client connection negotiates version, installation and roles, reads an initial snapshot and follows revisions. Client disconnect cancels client-owned reads and input streams. Accepted jobs, replication, model pulls, durable task runs and delegated agent activity retain daemon-owned contexts. Interactive shells follow their explicit detach/stop policy.
6. Service stop or upgrade publishes draining, stops new claims, resolves or checkpoints work, records uncertain outcomes, closes subscriptions, flushes stores, withdraws listeners and releases the lock last. A process crash can occur between any two steps. Reconciliation must also work without an orderly stop.

| Event | Required observable behavior |
| --- | --- |
| Desktop boot before user login | Device-level work starts where authorized and keys/storage are available. If home or key storage needs unlock, publish the actual limitation through local diagnostics. |
| Close last window, lock screen or log out | Device transit, permitted sync and accepted work continue. Revoke or expire user sessions according to lock policy. Cancel microphone capture, unconfirmed prompts and UI input. |
| Service unavailable | Show status, retry, diagnostics, start/repair where authorized and quit. Do not spawn a private replacement runtime. Offline games and safe local controls can remain available. |
| Restart with clients attached | Clients detect epoch change, reauthorize, refresh subscriptions, retain safe drafts and selection and reconcile operation IDs. Do not resend an ambiguous mutation. |
| Disk full, permission failure, unsafe clock, database damage | Report the failing subsystem. Refuse unsafe writes, signatures or voting. Preserve evidence and provide a recovery path. Never infer a fresh installation from a failed read. |
| Network loss or suspension | Retain committed state, mark stale data and stop advertising unavailable capacity. Rejoin through identity and revision checks. No clock-based invention of a new job owner. |

## A03 · Device, personal and client authority

**Boot decision, 2026-12-17.** Preserve existing device key protection. While OS key storage is locked, show waiting for OS key and retry noninteractively. Start authorized transit only after successful device unlock. Never create a parallel startup key, persist a passphrase or unlock the personal profile for this purpose. See the [development evidence](../verification/migration-baseline.md).

| Principal | Proof and storage | Permitted scope |
| --- | --- | --- |
| Installation | Existing device signing key under platform protection and a cluster-authorized binding | Mutual authentication, its own health and service advertisements, scoped routing, permitted replication and execution. |
| Person | Protected personal key, local unlock or approved pairing, current membership and role | Personal records, explicit approvals, administrative changes and delegated operations within grants. |
| Local client | OS peer credentials or app-private binding plus short-lived session tied to install, daemon epoch and principal | Only explicitly granted methods, resource IDs and subscriptions. Local OS access alone confers no cluster administrator role. |
| Background job | Durable, bounded authority linking original actor, operation, owner, scope, policy revision and expiry/revocation rules | Continue only accepted work within that scope. Require renewed user presence for new consequential steps. |

**Locked-state rule.** Device forwarding must work without decrypting personal material. On Linux the [personal desktop relay](../cluster-overlay.md#which-connection-a-request-uses) can use the device key, existing signed binding and approved worker directory with the GUI closed and personal identity locked. A dedicated grant limits forwarding to its explicit endpoints. Neither path grants the relay personal access. The [Pixel read through the locked service](../../journal/2026-12-25.md#pixel-authenticated-reads-through-steam-machine-on-02107) exercised all three workers. Authenticate the initiating device and validate its current grant at each hop. The destination still authenticates the original caller and authorizes the inner operation. Do not issue a standing personal bearer token to make unattended operation work.

Device-only authority may route opaque streams, reconcile authorized records and continue expressly delegated work. It cannot read personal chats, retrieve a personal Git token, approve enrollment, change user or pool policy, export secrets or sign as a person. Data unavailable while locked remains sealed. Pause work requiring those secrets with a recoverable reason. Gate credential use through the platform key store or a narrow signing operation. Preserve biometric presence requirements and document the unattended key choice separately. Never weaken protection during upgrade.

Bind local sessions to the selected installation, client instance and user. Check authorization again at execution and on subscription delivery. On lock, account switch, membership change or revocation, stop inappropriate streams, clear the relevant in-memory projections and release secret handles. Keep accepted historical receipts. A stale or disconnected principal cannot use an old session to regain authority. Define offline delegation lifetime and the maximum acceptable policy age per operation before enabling unattended actions. Deny unverifiable privileged operations.

Threat tests include another OS user, an untrusted process of the same account, forged socket, swapped installation, replay, changed key, wrong cluster, compromised transit peer, stale grants, retired node, leaked session and malformed or oversized payload. Same-account malware can compromise ordinary files. Document that residual risk and require stronger user presence for privileged operations. Log safe event codes, epochs and correlation IDs, never private content, tokens, raw audio, credentials, private paths or secret material.

## A04 · Local client API

Preserve typed commands and queries under `internal/app`. Agree the client interface and build a direct test adapter before transporting it. On Linux use a permission-restricted Unix domain socket under a private directory with peer checks in both directions. Authenticate the expected installation and guard stale socket cleanup. Use an app-private bound service or equivalent on mobile with the same semantic tests. No extra externally reachable TCP API. Existing [REST](../api.md) is a separate compatibility surface.

| Interaction | Required fields and semantics |
| --- | --- |
| Hello | Supported local API range, client build, expected installation ID, requested mode. Reply with negotiated version, daemon build, installation, epoch, setup/lock state, supported methods, required upgrade and session challenge. No private payload until authorized. |
| Query | Session, request ID, operation, resource identity, optional cursor and time budget. Reply with snapshot revision, owner, source, completeness, observed time and per-source errors. Bound page sizes and support cancellation. |
| Command | Session, stable operation ID, command kind, scope, target, precondition revision, typed arguments and required confirmation proof. Record acceptance and deduplication before acknowledging. Same ID plus different payload is a conflict. |
| Operation status | Pending, accepted, running, awaiting approval, cancelling, cancelled, succeeded, failed or indeterminate. Return authoritative result or recovery action by ID across reconnects. A socket timeout alone proves none of these outcomes. |
| Subscription | Authorize topic and filter, start from a snapshot revision or cursor. Order within scope. Detect gaps, epoch changes and slow readers. Coalesce replaceable progress. Resume from durable events or demand a fresh snapshot. Never silently drop approval or terminal results. |
| Stream | Bounded chunks, sequence, resource identity, integrity, backpressure, cancellation and detach rules for artifacts, terminal I/O, previews and long output. Prevent terminal input replay on reconnect. |
| Failure | Stable category, operation ID, safe user message, retryability and next step. Distinguish setup, locked, incompatible, denied, stale revision, no route, unreachable owner, provider failure, overload, cancelled and uncertain acceptance. |

Choose framing, maximum sizes, concurrency, pagination, timeouts and retention using measurements before freezing version 1. Keep command handlers transport-neutral, validate payloads at the boundary and reject unknown consequential methods. No renderer waits on synchronous network, disk, model or package work. No unbounded queues. A slow client cannot stall execution or another client.

### Linux contract in use

The table above describes the target. For the implemented methods and grant boundaries use the [local API catalog](../api.md#experimental-linux-local-api-v1). The [v1 socket](../../internal/adapters/localclient/wire_linux.go) accepts exactly protocol 1. There is no common-version search. Reject a mismatched greeting and unsupported operations. Reopen the locator after replacement. An absent reply requires reconciliation with the owner.

| Boundary | Current limit and recovery |
| --- | --- |
| [Local listener](../../internal/adapters/localclient/server_linux.go) | Sixteen connections, including up to four personal displays. Refuse excess connections. Initial exchange deadline eight seconds. Ordinary display operations have a five-second context. Upgrade preparation has a separate 30-second context. |
| [Personal lease](../../internal/adapters/localclient/session_linux.go) | At most 30 minutes with the original control connection. Prompt budget three minutes. Personal operations get 90 seconds except pair and receive-identity, which get up to eight minutes. An individual device request still expires after five minutes. Disconnect cancels the operation context. Check durable acceptance before retry. |
| [Message limits](../../internal/adapters/localclient/personal_frames_linux.go) | At most 16,384 bytes in each length-prefixed frame and 4 MiB per segmented personal message. A truncated or oversized response cannot establish command failure. TestFrameLimits, TestPersonalFrames and TestPersonalHistoryLimit cover the boundaries. |
| [Signed Linux selection](../../scripts/linux_manifest.py) | Require schema 43, API 1, the higher of 0.2.1 and the specified minimum, and the independently pinned Linux release key. Keep the trust anchor separate from the bundle. The manifest floor does not imply every older client supports every method. Use [offline recovery](../verification/desktop-rehearsal.md) if the installed pair cannot communicate. |

The [storage family matrix](../database.md#daemon-migration-ownership-and-recovery) defines allowed readers, cursors, conflict handling and restore limits. The Linux rehearsal keeps schema 43. A database snapshot alone lacks the keyring and external files. [Steam Machine recovery](../../journal/2026-12-25.md#steam-machine-relay-upgrade-to-02107) checked the encrypted checkpoint and original desktop layout. Multi-account isolation tests do not qualify startup before an encrypted home is available. Keep unattended startup, historical trust bootstrap and platforms without a qualified transport open.

### Contract coverage

[Linux private method coverage](../../journal/2026-12-27.md#linux-private-method-coverage-on-02132) matches 53 documented operations to 52 Linux dispatch sites. Diagnostics and model setup each share a handler between two operations. Planning has two read paths. [TestAttachedMethodScope](../../internal/app/attached_methods_linux_test.go) verifies a temporary display and authorized personal session, including both shared pairs, wrong-owner refusal and stale session calls. Its synthetic handlers verify forwarding. Confirm real platform effects separately. To repeat the coverage check, run the localclient, app and apparatd package tests under the build gate with `-covermode=atomic -coverpkg=./internal/adapters/localclient` and a private coverage output path. Review handler branches as well as the total.

- System and setup cover readiness, installation, identity, preferences, diagnostics, versions, recovery and background policy.
- Cluster covers directory, peers, admission, devices, route observations, policy, pools, access, retire/rejoin, administration and updates.
- Execution covers inventory, provider configuration, model setup, claims, queue history, metrics, Tasks, approvals, artifacts and cancellation.
- Workspace covers owners, registration, clone, credentials via handles, files, drafts, transactions, Git, terminals, sessions, forks and results.
- Agent covers model choice, context, thinking, permissions, knowledge, tools, plans, previews, steering and final receipts. Voice remains client-local until explicit submission.
- Test every method through direct and IPC adapters with identical authorization and failure expectations. Inventory CLI, native and automation callers alongside HUD actions. Use protocol fixtures for old clients with new daemons and the reverse.

Example sequence. A GUI submits a Task with operation ID K and workspace revision R. The daemon durably admits K and the GUI crashes before receiving the reply. A second client signs in and queries K. It observes the original run or an explicit unknown outcome. Only a confirmed absence plus valid authority allows deliberate resubmission under the documented deduplication rules. A second execution of K fails acceptance.

## A05 · Storage, replication and offline behavior

SQLite is local to each installation. Replicate authorized logical records through owner protocols. Do not distribute a database file or replay another device's entire SQL log. A view can contain records from several authoritative owners. Keep identity, provenance, schema version, revision or sequence, deletion state and observation freshness distinct.

| Record family | Authority and recipients | Reconciliation and deletion |
| --- | --- | --- |
| Membership, public keys, signed policy, revocation | Current cluster authority to permitted participants | Validate signatures, epoch and ordered revision. Persist tombstones before exposing withdrawal. A name or address never replaces a key. |
| Device directory and route hints | Approved directory plus local observations | Verify candidate pin and cluster independently. Expire routes without deleting members. Never promote hearsay to a grant. |
| Pools, quotas and service grants | Policy owner to authorized members | Reject stale edits. Apply withdrawal before new scheduling. Keep revoked workers out of active projections. |
| Jobs, attempts, queue events and results | Fixed owner, required validators, executor and authorized readers | Retain stable IDs and immutable claims, deduplicate, verify output and restore receipts across revision changes. Never replay a provider call to repair replication. |
| Project registrations and access | Project owner to authorized users and devices | Merge by owner and project ID. Report partial catalogs. An unreachable host is not deletion. |
| Files, branches, working changes, drafts and artifacts | Checkout owner and explicitly selected replicas | Preserve original bytes and revisions. Use conflict recovery, hashes and access checks. Keep unsent drafts protected. File replication requires explicit policy. |
| Conversations, session homes and tool receipts | Authorized session writer and scoped replicas | Preserve turn ordering, fork ancestry, cursor and approvals. Missing writer leaves pending work visible. Clear private projections on lock. |
| Model and hardware inventory | Reporting node to permitted readers | Separate installed, configured, loaded, fresh and executable. Discard stale active aliases. Historical measurements retain model and executor identity. |
| Performance, usage and audit | Measuring executor or authoritative service | Deduplicate by attempt and source. Preserve historical totals on rename, retirement and restart. Redact before storage or export. |
| Knowledge and preferences | Versioned release handbook plus authorized user scope | Preserve existing handbook paths. Separate local layout from personal settings and cluster defaults. Never overwrite a newer default with an offline form. |
| Model weights, private keys, credentials and raw audio | Host-local by default | Explicit model installation only. Keys and credentials never travel in ordinary sync. No background replication of microphone data. |

For each family record the producer, reader policy, merge rule, durable cursor, retention, schema transition, restore and compaction boundary in [database documentation](../database.md) before migration. Commit state and its cursor together. On a missing range request a bounded backfill or signed snapshot. Recover after duplicate, reordered or truncated pages. Compact tombstones only after lagging replicas can never reintroduce removed authority. Treat backups predating revocation as untrusted until reconciled. Default to showing the local snapshot with age and explicit sync status. Distinguish empty, partial, cached, retrying, denied, disabled and retired.

## A06 · Connectivity and authenticated transit

```text
Pixel on cellular ── Tailscale ── Steam Machine daemon ── LAN ── worker
                                alternate daemon ─────── LAN ── worker
Desktop client ── private IPC ── same local daemon ── local job or remote owner
Offline client ── private IPC ── authorized cache and pending operations
```

[Current overlay](../cluster-overlay.md) uses Linux interface-scoped listeners, worker TCP 44571, transit TCP 44572, bounded routes and pinned inner TLS. Preserve compatible endpoints while negotiating replacements. Every permitted daemon can be a relay without receiving job ownership. No manual gateway, OS subnet forwarding, public relay or per-worker VPN is required. One dual-connected host is still a physical single point of failure.

1. Separate outbound access, local IPC and hosted network entry points. Select one checkbox per external interface for incoming Apparat traffic and permitted transit. Client only means no external listeners. Preserve legacy narrower grants until explicit save. Never auto-expand on DHCP, interface discovery, restored backup or upgrade.
2. Validate profile, network, address and interface at bind and on change. Close withdrawn paths, including established streams according to revocation policy. Treat lookup ambiguity, bind conflict, unexpected public addresses and unavailable platform restrictions as explicit failures. Test IPv4 and IPv6, multiple interfaces, VPNs and overlapping private subnets.
3. Discover permitted neighbors, authenticate proofs and keep bounded, expiring route candidates scoped to device, cluster, target and network generation. Use healthy direct routes first. Distinguish stale address, DNS failure, unreachable next hop, denied proof and wrong key. Authentication failure cannot trigger weaker trust. A changed port may be repaired only for the same verified identity.
4. Check hop authorization, destination allowlist, path, nonce, expiry and depth. Apply concurrency, byte, idle and lifetime bounds. Never accept arbitrary host/port forwarding. Negotiate pinned end-to-end sessions for the original caller. Preserve service grants at the destination even across several hops.
5. Re-evaluate on route loss, wake, VPN changes and Wi-Fi/cellular handoff. Try eligible alternatives for reads with a shared deadline. Resume a mutation by operation ID. Show route, via, last contact, latency, failure stage and next retry. A saved peer, successful ping and authenticated service read are distinct observations.
6. Apply the same resolver to catalogs, files, terminals, queues, policy, chat, inventory, inference, subscriptions, model management and worker replication. Tests must exercise both directions and loss of the final hop.

Local inference drivers use loopback or a private socket. Check Docker published ports, reverse proxies and IPv6 as well as application configuration. Report legacy LAN and wildcard exposure independently of Internet reachability. No automatic firewall opening, port forwarding, Funnel, provider publication or remote credential forwarding.

## A07 · Work, agents and capabilities

Discovery advertises supported operations with version, driver instance, permission, hardware, power state, capacity, health and expiry. Participation also requires enrollment, pool assignment, model capability and exact compatible version. Desktop, headless, mobile and dedicated presets cannot override these checks. An installation can route, replicate or host a checkout with zero inference capacity.

Preserve [queue agreement](../../README.md#queues-and-jobs). Device membership, replica readership, relay status, queue authority, voting membership and execution eligibility are independent. Adding a desktop daemon must not silently add a validator. Preserve owner plus executor receipts for worker-owned jobs and the agreed voter rules for client-owned work. A single-node pool must still function. Fence competing claims, interrupted dispatch and membership revisions. Allow terminal delivery to a newly expanded roster only after checking authority, digest and conflicting claims. A missing owner stays unavailable. Never elect by timeout.

Persist admission before success, dispatch intent before irreversible work, and receipts before publication. Drain without claiming more. Check cancellations even when no worker can serve a queued model. Resolve late receipts and expose indeterminate outcomes for external effects without idempotency guarantees. Immutable job identity prevents duplicate acceptance. Do not promise exactly-once execution by arbitrary external tools.

- Model setup serializes with execution as required by the driver. Deduplicate orders by host, provider, tag and operation. Check permissions and space on the real provider volume, report unknown capacity and memory risk, stage native defaults and validate promotion. Keep successful evidence across restart. Preserve explicit chat limits and loaded window reporting. Follow [decision generation](../decision-generation.md) for request validation, provider constraints and typed results.
- Project hosts own filesystem operations, Git transactions, Tasks and terminals. Use expected revisions, explicit approvals and recovery records. Distinguish attached interactive terminals from independently supervised jobs. Client disconnect must never authorize more input. Reconnect by ID, owner and cursor. Expose lost processes truthfully.
- Agents and knowledge run under scoped user or delegated authority. Preserve tool declarations and budgets, permission checks, confirmation, cancellation, streaming and replay protection. Opening a destination via voice is distinct from invoking a consequential operation.
- Keep microphone capture, speech interaction, display, navigation, games and OS prompts client-side. Broker OS file handles and key operations with explicit lifetimes. Retain authorized local drafts before detaching and clear private display state on lock.

## A08 · Platform and release boundaries

Linux uses a supervised service, initially per account with boot and logout support. Prove availability before login on each supported storage/key arrangement. A privileged setup helper may install prerequisites but cannot turn the normal runtime into a root process. Evaluate a dedicated account separately for multi-user hosts. Preserve user project ownership and per-account isolation.

Android packages one core with a service lifecycle independent of Activity recreation. Use the same API semantics even when both live in one process. Bind privately, persist work before suspension and avoid duplicate Go initialization. Offer on-demand, connected and dedicated modes only as supported. iOS uses the same durable contracts under suspension and bounded execution. Future Windows and macOS adapters use their native supervision and credential facilities. Never advertise persistent reachability on an unqualified platform.

The [lifecycle specification](../lifecycle.md) governs activation, mixed versions, signed manifests, schema evolution, evidence and recovery. Measure idle resources, startup, local API latency, scrolling/input, bounded subscriptions, sync volume, recovery time and battery cost against 0.1.181. Record workload, device, revision and acceptable limits before selecting tradeoffs. Do not remove the last compatible path until the [verification gates](../verification/daemon-migration.md) pass.

### Private worker sign-in measurements

On Linux a personal directory read can request Variant `worker-status-v1` with Name `login-metrics-v1`. Each worker view may include LoginMicros and LoginRelays. Ignore a missing duration and treat a missing mesh count as unknown. Direct paths have zero relays. Suppress both measurements when paused or denied. Older clients requesting only status retain their original response. These observations grant no access and have no public REST fields.

On a worker-status-v1 directory read the independent Source selector inventory-contact-v1 requests the daemon's contact state. A fresh worker report can still be cached after disconnection. Preserve Observed from the worker and use the daemon's LastContact and Retrying fields for the connection state. Omit Contact on denial or without inventory. A new display treats missing Contact as retrying with unknown time. Keep the original response shape for earlier clients.
