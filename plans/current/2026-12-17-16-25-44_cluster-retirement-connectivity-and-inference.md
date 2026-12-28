---
plan_id: 2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference
title: Authenticated cluster mesh, worker retirement and inference management
summary: Prove automatic routing and authorized queue access through the cluster mesh before resuming retirement, inference, model setup and list refresh.
status: current
created_at: 2026-12-17-16-25-44
---

# Authenticated cluster mesh, worker retirement and inference management

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

## 0.2.1 handoff

The [daemon migration plan](../../plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md) governs future process ownership and lifecycle. Preserve this plan’s Stage 0 checks and outstanding operations. Repeat routed access with the GUI closed under [V06–08](../../docs/verification/daemon-migration.md) before declaring daemon continuity.

## Outcome and execution boundary

**Current priority — Stage 0 only.** Every authorized GUI must be able to discover and use every queue and resource allowed to that user and device through any available chain of authorized Apparat peers. A node connected to two networks can carry Apparat traffic between them. A compatible, eligible pool member can execute a job regardless of the submitter’s physical network. The user selects a pool or resource without selecting a gateway, executor or intermediate hops.

The December 17 direction supersedes the previous order after planning commit 06d9fb0 and delivery 5a28e47. Keep stages 1–6 on hold until 0.8 passes. Their existing test and delivery procedures also apply to Stage 0. Reuse their components where required to prove the mesh, including reconnect, interface permissions, retirement fencing and model eligibility. Do not resume the live retirement, model changes, remaining feature work or unrelated rollout while any mesh acceptance check is open. If live testing is blocked, continue independent mesh tests and document the blocker. This revision is planning only.

**Current Stage 0 checkpoint.** [Stage 0.3 route selection](../../journal/2026-12-26.md#stage-03-route-selection-on-02113) passed its protocol and controlled topology checks. Follow the [row audit](../../docs/verification/current-plans-2026-12-19.md#stage-0-audit-through-02113). The [physical Chat Pool job and cancellation](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) reached both bridges, and three workers returned to LAN. [Live Project Pool completion and cancellation](../../journal/2026-12-25.md#physical-project-pool-handoffs-on-02100) also passed across both bridges. [Global approval](../../journal/2026-12-25.md#global-shell-handoff-on-02107) and [physical transfer restart](../../journal/2026-12-25.md#physical-transfer-restart-and-cancellation-on-02107) passed. Check independent provider execution count, changed physical endpoints, concurrent transfer costs and remaining platform and permission cases. The dated matrices below describe their original checkpoints.

## Baseline and contracts

- Original baseline [0.1.178](https://github.com/cjtrowbridge/apparat/commit/5a28e47729bbaed0c85c27e31fc8be34a54fa31f) passed the five supported artifact checks, Pixel 4a and trashcan0 qualification and authenticated download verification. Both R720s received matching worker binaries. Worker grants were unchanged. The release includes direct alternate endpoints, worker settings, the sixth inference category, model setup and list refresh. It has no general mesh transport.
- The Pixel resolved Steam Machine by MagicDNS on separate Wi-Fi. Steam Machine reached each LAN worker. The phone had no VPN route to that LAN. None of the three workers had Tailscale. After restart all three LAN listeners changed ports and the console retained older endpoints. Worker settings → Remove from cluster → Cancel worked. The subsequent on-screen confirmation could not reach a surviving administrator-accessible worker. **big-ai remains registered and paused.** Do not treat the failed confirmation as a successful removal or as permission to bypass the UI.
- Historical baseline [0.1.177](https://github.com/cjtrowbridge/apparat/commit/7c8a66e0ed9d90a0c7c40e863ca6520f5ac8a817) shipped the Cluster Status connection and inference display, numeric serving-window detection, the decision handbook and refresh requirements. Revalidate them during integration. The release did not include worker retirement, overlay failover, decision execution, remote installation or pull gestures.
- The owner confirmed that **big-ai no longer exists**. This supersedes the retry note in the [December 17 journal](../../journal/2026-12-17.md). See the [personal cluster plan](../current/2026-11-22-15-00-00_personal-cluster.md) for the previous inventory work. Treat it as a permanent retirement case. Never seek a replacement by hostname, reconnect to its former LAN address, or schedule model maintenance for it. Verify its saved identity locally before any live removal.
- Preserve trashcan0, r720-v100-0 and r720-p40-0. Prior inspection removed 15 context-only tags from trashcan0 and found none on either R720. Twelve installed tags reported the architecture maximum, 1,048,576 for Qwen 4 and 262,144 for the others. These are configuration observations. Loaded capacity and memory fit need separate evidence. Do not repeat destructive cleanup from historical counts.
- Follow the [README](../../README.md) contracts for Cluster, Worker resources and Ollama discovery, Input And Controls, Queues And Jobs, Compute Workload Classes and Connection Layer. Preserve automatic worker participation, explicit pause, pinned trust, user isolation, durable sessions, priority order, local-only speech and explicit per-chat context overrides.
- Coordinate with the [identity](../current/2026-11-22-12-00-00_node-identity-and-rest.md), [owner agent](../future/2026-11-23-21-00-00_owner-agent-harness.md) and [Ollama host](../future/2026-11-30-10-10-00_serial-ollama-hosts.md) plans. Reuse their policy, claim and single-slot scheduling paths. Do not reopen unrelated installation or workspace work.

### Roadmap binding and order

| Stage | [ROADMAP](../../ROADMAP.md) item | Dependency and exit |
| --- | --- | --- |
| 0 | Phase 10 authenticated application mesh, directory, identity and network lifecycle. Phases 11–11C project owners, 12–14 capabilities, claims and queues, 16 controls | Complete 0.1–0.8 before all remaining work. A direct connection or a single successful relay alone cannot close this stage |
| 1 | Phase 10 trusted directory, admission and revocation, personal cluster policy. Phase 13 membership transitions and uncertain calls | Prove offline removal on isolated replicas. Defer 1.6 until compatible deployment in stage 6 |
| 2 | Phase 10 network configuration, authorized ingress, multi-address fallback. Phases 11 and 11C remote catalog and owner operations | Apply retirement checks to every route. Demonstrate real off-LAN authenticated reads and surviving-worker communication |
| 3 | Phase 12 workload registry, typed drivers, discovery and advertisements. Phases 13–14 dispatch and routing | Capture provider fixtures early. Qualify real decisions through the surviving cluster before enabling agent use |
| 4 | Phase 12 per-type matrix, model metadata and admission. Phase 14 telemetry and eligibility | Use stages 2–3 for identity, availability and type-specific verification |
| 5 | Phase 10 pull-to-refresh item spanning Phases 10–13, owner workspaces and queue views | Start with Projects. Exercise the final cluster and model views after stage 4 |
| 6 | Phase 10 device and network qualification, Phase 11A workspace regression, Phases 12–14 integration and Phase 16 input protection | Reconcile all evidence and run canonical delivery |

## 0. Automatic authenticated Apparat mesh

### Required behavior and boundaries

The acceptance topology is Pixel 4a on separate Wi-Fi → Tailscale → Steam Machine running the GUI → home LAN → trashcan0 and both R720 workers. Steam Machine is one example of a peer with access to both networks. No node has a permanent routing role. The same mechanism must work through a different GUI, a headless worker, more than one intermediate peer and a changing route in either direction.

Use approved interfaces and existing external network connectivity. Preserve client-only defaults and explicit disabled or empty grants. A client-only device can initiate a connection and receive replies. Describe participation and forwarding clearly in interface setup and respect existing grant scope. Enabling ingress or transit requires the relevant owner permission. Never silently turn a pairing-only grant into a transit grant. Once eligible, nodes participate automatically without per-worker forwarding rules, a gateway setting, a hardcoded peer, manual routes, operating-system IP forwarding, a VPN installation on each worker or a separate proxy process. The mesh carries Apparat operations only.

### Implementation order

- [x] **0.1 Record the failing paths.** Trace UI → runtime → connection → owner → queue → executor → receipt → UI for global and project sessions and one owner-hosted task. Inventory every direct dial, DNS lookup, address cache, reconnect loop and WebSocket upgrade in internal/app/{claim,worker_paths,workspace_cache,planning_hosts,project_hosts,inventory,inference_observer,inference_delivery}.go, internal/adapters/{discovery,httpapi} and mobile callbacks. Record which paths already forward specific operations through inference_intake.go. Test an A–B–C graph where A cannot dial C, then restart C on another port without multicast. Include a GUI as B. Measure connection attempts, first authenticated read, requests per refresh, idle traffic and recovery time against a working direct LAN control. Demonstrate the direct-only failures without altering production registrations.
- [ ] **0.2 Establish trusted adjacency and discover peers.** Specify protocol version, roles and initiation/acceptance rules for GUI↔GUI, GUI↔worker and worker↔worker. Reuse device keys, verified user bindings, current cluster membership, signed policy and revocations. Reconcile the deployed pin checks with the identity roadmap before relying on a certificate chain. Derive candidates from saved identities, interface-scoped discovery, known hostnames including MagicDNS and authenticated directory hints. Resolve a known device on a new network without multicast or a manually supplied port. Establish a discoverable, restart-safe listener on approved interfaces and migrate old dynamic endpoints only after authenticating the expected peer. Report collisions and missing prerequisites. Keep explicit addresses and legacy direct connections usable. Never trust a device based on hostname, IP, VPN membership or another peer’s assertion alone.
- [x] **0.3 Exchange reachability and select routes.** Give the runtime one bounded route table per cluster and local identity, separate from durable membership and job ownership. Define a versioned, authenticated advertisement with origin, destination identity, supported role, freshness, sequence, path and expiry. Share only permitted reachability with authorized neighbors. Validate provenance, reject stale or replayed updates, withdraw lost paths and stop loops with path checks, duplicate suppression and hop limits. Specify size, fan-out, retry, cache and lifetime bounds in the protocol tests. Prefer healthy direct paths, then deterministic viable alternatives using recent authenticated success, hop count and cost. Prevent oscillation, retry storms and unbounded graph growth. Test cycles, partitions, two bridges, repeated addresses on different networks, changed keys and conflicting advertisements. An expired route changes availability only.
- [ ] **0.4 Carry authenticated operations across hops.** First prove one protected inventory read through a GUI. Reuse the pinned HTTPS client and worker service over a routed connection. Bind each hop to its authenticated neighbor, cluster, permitted destination and short-lived connection ID. Keep the original caller and final destination authenticated end to end. Intermediate nodes must never substitute their own administrator rights, terminate the inner protected session, receive application credentials or inspect private payloads. Accept only permitted Apparat destinations by verified identity. Reject arbitrary host, port, URL, loopback, Ollama, cross-cluster and unauthorized forwarding requests. Enforce concurrency, bandwidth, request, stream and idle limits with backpressure. Close streams and invalidate cached routes on grant withdrawal, revocation, identity lock or change, retirement, interface loss and shutdown. Exercise denial and forged routes on each hop.
- [ ] **0.5 Use the same path across the product.** Route by stable destination through the shared runtime connector. Remove independent direct-only fallback paths after parity tests. Cover the service matrix below, including live subscriptions, peer voting and return traffic. Keep connection deadlines separate from indefinite inference waits. On loss, reconnect with bounded backoff, reauthenticate and resume by cursor, job ID or durable receipt. Never resubmit an uncertain mutation merely because another path works. Verify restart, VPN loss, mobile sleep/resume, network roaming and transition back to direct service. One unavailable destination must leave other authorized resources usable.
- [ ] **0.6 Prove queue semantics and recovery.** Reconcile the queue matrix below with domain membership, persistence, inference_pool.go, inference_worker.go, inference_delivery.go, chat_work.go and policy sync. Exercise a submitter, relay, queue owner, validator and executor on different nodes. Test multiple authorized users and denied, revoked and read-only devices. Race simultaneous claims, duplicate submissions, dropped acknowledgements, cancellation, crash after provider start, stale roster, pause, retirement and delayed results. Require at most one provider start per protected attempt and one authoritative completion. Surface unresolved starts and missing required voters. A route change cannot change the voting set, alter an admission grant or promote a cache to owner.
- [ ] **0.7 Expose and qualify the mesh.** In Cluster Status show direct or routed connectivity, freshness, last authenticated success and actionable reasons for pending, stale, denied, incompatible and unreachable states. Limit hop detail to authorized views. Keep connection, provider, model, pool eligibility and queue health distinct. Show the consequence of interface choices in first setup and Settings. No routine gateway picker. Verify desktop and narrow layouts, accessible actions, keyboard, controller, touch, Back and stale selections. Update the API, identity, overlay, controller, local directory and embedded knowledge guides. Include protocol negotiation, limits, mixed-version behavior, troubleshooting and rollback. Keep topology, addresses, credentials, prompts, answers and private names out of logs and tracked evidence.
- [ ] **0.8 Release and prove the physical topology.** Complete the documentation and agent checks in 0.7a–0.7d and the physical gate below. Record evidence for every row. Leave the stage open for any unverified requirement.

### Service and queue acceptance matrix

| Surface | Required proof through the mesh |
| --- | --- |
| Directory, policy and inventory | Each GUI learns authorized destinations and capabilities, preserves distinct pins for duplicate names, receives revocation and refreshes stale data. No unauthorized queue or topology disclosure |
| Projects and workspaces | List across owners, open an authorized test checkout, read files, observe live changes and verify a reversible isolated edit. Owner enforces Git, workspace and terminal permissions. Reconnect a stream without repeating a command |
| Global and project chat | Reach the correct session home, enqueue on Chat Pool and Project Pool, follow progress, cancel a test job, retrieve the same committed transcript and result after reconnect. Preserve global intake and project ownership |
| All authorized pools | Discover, inspect, submit, monitor and retrieve permitted work from each GUI. Exercise Chat, Project, Comrade, Research and configured pools with supported synthetic workloads. Verify priority, model compatibility, disabled workers, service grants, fairness and single-slot execution. Show unsupported workloads explicitly |
| Worker-owned and client-owned inference | Preserve the owner and executor grant for worker-owned jobs and the agreed roster confirmations for client-owned jobs. Let different compatible workers win separate jobs. Return receipts through an alternate path and catch up offline replicas |
| Direct-device, hash and project task queues | Reach the authoritative owner to submit, inspect and receive results. Preserve leases, fencing, approvals, ordering and privacy. A GUI may cache authorized status. It cannot complete another owner’s job |
| Model and administrative operations | Read Models by Host, benchmarks, configuration and queue state. Use disposable stores and a synthetic provider for routed install, cancellation, policy, pause and removal checks. Verify stale authority and lost replies without changing production models or trust |

### Repository and embedded model knowledge requirements

Treat documentation as part of each delivered behavior. During Stage 0 document the mesh, existing features and their actual limits. After the mesh gate, apply the same checks to each resumed change in stages 1–6. Keep future operations clearly labeled in design documents and out of executable agent instructions. Each procedure needs prerequisites, permissions, steps, observable success, failure recovery, verification and a link to the authoritative contract.

- [x] **0.7a Update the human and developer references.** Review the following files against the shipped code, UI and test results. Resolve contradictions in the same change. Record the applicable release and any platform gaps.

| Source | Required content and acceptance |
| --- | --- |
| [README](../../README.md) and [ROADMAP](../../ROADMAP.md) | Diagram the working paths for local, direct, routed and disconnected use. Separate GUI, intermediate peer, session home, queue owner, validator and executor roles. Explain what users configure, what is automatic, what survives a restart and what happens when the only bridge goes offline. Match milestones to measured results |
| [Overlay guide](../../docs/cluster-overlay.md) and [identity policy](../../docs/node-identity.md) | Walk through first setup, upgrades, existing grants, interface changes, route expiry and withdrawal. Include the separate-Wi-Fi phone example and a second bridge. Give a symptom-by-symptom checklist for DNS, stale ports, missing neighbors, incompatible versions, changed pins, denial, paused nodes, unavailable owners and missing validators. Include safe rollback and recovery without broadening permissions |
| [API reference](../../docs/api.md) and [OpenAPI](../../docs/openapi/apparat-v1.yaml) | Document implemented endpoints, protocol negotiation, request and response fields, scope and error mapping. Specify non-HTTP frames separately where applicable. Include synthetic discovery, routed request, acknowledgement, lost reply, resume, cancellation and rejection examples. Check examples against the production encoders and decoders. Distinguish transport acknowledgement, durable admission, claim, provider start and completion |
| [Controller map](../../docs/controller-map.md), local READMEs, installer and CLI help | Match actual labels, paths, status indicators, narrow and wide interactions, accessibility, destructive confirmations and refresh exclusions. Explain which host runs each command, prerequisites, side effects, outputs and recovery. Inventory changed source and test directories. Keep contributor operating rules in AGENTS.md |
| [Decision guide](../../docs/decision-generation.md) and model management instructions | Compare text and decision requests and validated answers. Document exact tag, digest, capabilities, configured and loaded context, memory and disk checks, routed model setup, readiness invalidation and troubleshooting. Separate real model observations from fixtures and published limits. Avoid implying that a reachable relay can execute the model |

- [x] **0.7b Maintain the embedded handbook used by both chat agents.** Edit [internal/app/knowledge.md](../../internal/app/knowledge.md), which [chat_knowledge.go](../../internal/app/chat_knowledge.go) embeds. Preserve existing paths, use one second-level heading per article, put a concise discoverable summary first and link parents, children and related procedures. The following are proposed additions and revisions. Keep the exact paths synchronized with tests and production tool descriptions.

| Handbook path under `knowledge/apparat` | What the agent must be able to explain or do |
| --- | --- |
| `nodes`, `nodes/how-to-add-a-node`, `nodes/claim-and-verify` | Identify the local console, target, owner and executor. Explain key setup, interface selection, fingerprint comparison, existing grants and post-upgrade verification. Explain pause, rejoin, permanent retirement, preserved history and fresh identity requirements |
| `nodes/mesh` and `nodes/troubleshooting` | Explain automatic path selection and end-to-end trust. Diagnose a phone reaching a desktop while workers remain unavailable. Check freshness, permissions, both hops, service health and queue state in order. Explain why a successful ping alone proves little. Avoid recommending per-worker VPNs, manual gateways or system forwarding as routine setup |
| `queues` and `queues/recovery` | Discover permitted queues, select an eligible pool, submit and monitor one job, distinguish owner and executor, retrieve results and request cancellation. Explain pending votes, stale replicas, lost acknowledgements, uncertain starts and when to reconcile by ID or ask for help |
| `inference`, `inference/model-selection`, `inference/test-worker-readiness` and the Ollama installation guide | Select the workload before choosing a model. Read Models by Host, identify the actual target, check permissions and capacity, verify installation and distinguish installed, unloaded, failed and verified. Preserve explicit overrides. Never recreate context aliases |
| `inference/decision-generation` | Give complete synthetic tool arguments and corresponding provider JSON and answers for noul, choice and score individually and together. Explain Laya, Clef and Nemotron capabilities, unsupported modalities, exact keys, fractional scores, confidence, malformed results, limits, cancellation and escalation. A prediction cannot approve an operation |

- [x] **0.7c Keep instructions and live evidence separate.** Audit `knowledge/nodes`, `knowledge/projects`, `knowledge/actions` and `knowledge/requests` against the actual authorized projections. Label source, scope, observation age, missing coverage and stale data where available. If a fact is unavailable, teach the agent how to verify it and require it to say what remains unknown. Keep project sessions isolated from global inventories. Keep the knowledge tool read-only with list and read operations. Route changes through existing authorized tools and confirmations. Do not embed credentials, live topology, personal identifiers or real conversation data. Review production prompt and tool declarations in internal/app, including chat_tools.go. Link to procedures instead of inserting the whole handbook into each prompt. Distinguish experimental drafts under docs/global-chat-prompt from shipped instructions. Recheck prompt size, stable prefix and cache behavior if declarations change.

- [x] **0.7d Prove documentation usability.** Extend TestKnowledge in [chat_knowledge_test.go](../../internal/app/chat_knowledge_test.go) for duplicate or orphaned headings, unresolved links, empty summaries and discovery from the root in global and project chats. Exercise the real list/read tool, denied writes, unavailable observations, stale actions, scope isolation and unchanged approval boundaries. Include deterministic scenarios for a missing route, an offline owner, a lost job reply, a failed runner, an unauthorized install and a proposed retirement. Verify the agent selects the right article, distinguishes evidence from advice and never reports an unobserved success. Extend the optional installed-model onboarding replay to cover mesh diagnosis and typed decisions using synthetic data. Record model, build, tool selection and pass, failure or skip separately. A skipped replay supplies no live evidence. Check repository links, examples and OpenAPI parity, run gated knowledge and prompt tests, make check-docs and plan index validation. Verify the packaged handbook through the canonical build. Record each document or article changed, scenario, observed result and remaining limitation in the journal.

### Gate before resuming the interrupted work

1. Run deterministic topology and negative tests with direct, one-hop and multi-hop paths, competing routes, unreachable owners, mixed protocol versions, hostile advertisements, locked identities and overlapping subnets. Include direct-path regression and race coverage. Compare measurements with 0.1 under the same workload. Record limits, failures and retain/revert decisions. Verify bounded memory, idle discovery traffic, battery-sensitive mobile lifecycle and shutdown.
2. Use the verification and canonical publication process in 6.3–6.4 for the mesh changes. Verify compatible installed versions, preserved grants and recovery of changed LAN ports on all three survivors. Preserve existing trust, queued work and historical receipts during upgrade. Legacy peers must remain direct-only when they cannot negotiate transit. On failure withdraw affected routes, retain durable state and restore a compatible direct path without weakening policy or restoring stale membership.
3. Confirm the authorized Pixel 4a and separate Wi-Fi. Prove it has no direct worker path and can reach Steam Machine over Tailscale. With only normal approved Apparat interfaces and identities, demonstrate automatic discovery and authenticated access to **each** LAN-only worker. Record sanitized path evidence distinguishing routed success from a cached screen or direct fallback. Verify live Projects refresh, queue listing and authorized submission, a real pooled inference on a compatible worker and its returned result. Confirm the same job and executor receipt on another GUI. No manual gateway, subnet router, temporary relay, worker VPN or exposed provider port may satisfy this test.
4. Interrupt the bridge during a controlled request. With another path present, prove automatic recovery. With no path, show pending or unavailable status and recover on return. Restart a worker on a changed endpoint, reconnect the Pixel, return to LAN and verify direct routing again. Use isolated fixtures for destructive faults. Repeat the alternate-bridge case with a different node and prove discovery works without special treatment of Steam Machine.
5. Record the release revision, topology, direct-path control, results, timing and recovery evidence in this plan and the journal. Mark 0.8 complete only when the service matrix, Stage 0 documentation checks and physical proof pass. Record optional replay gaps separately. If a prerequisite is missing, name it and keep stages 1–6 paused.

### Resume after the gate

Recheck the saved big-ai fingerprint, current authority, outstanding work and any receipt from the failed attempt. Resume at 1.1–1.6 with the existing approval for that exact identity, using the rendered Worker settings flow only. Reuse mesh evidence in stage 2 and fill remaining gaps. Continue stages 3–6 without repeating completed downloads or alias removal. Laya and Clef passed individual and combined synthetic requests on trashcan0. Clef occupied about 19 GiB, above the initial 12 GiB admission threshold. Correct the estimate before another Clef order. Nemotron remains installed but unverified after runner startup failed. Preserve the existing accelerator and cache settings while diagnosing it.

## 1. Permanent node retirement

- [?] **1.1 Trace identity and authority before editing.** Follow a GUI device and a worker separately through internal/app/device_participation.go, inference_roster.go, internal/adapters/persistence/{policy,policy_sync,device_directory,claimed_workers,admission}.go and internal/identity. Existing revoke_device targets authorized device records. Pause retains trust. Identify which authority can commit a worker retirement when the target is absent. Verify who orders policy and owns outstanding jobs. Capture sanitized pre-change counts and membership revisions.
- [?] **1.2 Commit a durable removal.** Reuse signed, versioned policy commands with a unique operation ID, cluster, exact target fingerprint and expected revision. Check current administrator rights on commit. Record a durable removal marker and receipt, invalidate active grants, sessions, cached clients and route candidates, and remove active pool, service, selector, polling and scheduler references. Propagate through authenticated replicas and full snapshot recovery. Repeated commands return the same outcome. Reject stale edits, replayed joins, old backups and discovery attempts that could restore trust. A future enrollment requires explicit identity review. Preserve unrelated identities, historical usage, completed tasks, transcripts, files and model data.
- [?] **1.3 Reconcile membership and work.** Stop new assignments to the target. Fence obsolete roster revisions before activating the next one. Reconcile reservations, grants, provider-start and terminal receipts with surviving authorities. Unstarted work may move only when provably safe. Preserve unreachable-owner work as pending and uncertain starts as unresolved. Do not infer failure from silence or duplicate an external action. Permit unrelated new work once safe. Never require the retired worker to acknowledge its own removal. If the ordering authority is lost, use verified authority recovery before committing. Guard self-removal, the final administrator and last authority against lockout. Report blocked recovery explicitly.
- [?] **1.4 Add the UI.** Put **Remove from cluster** inside Worker settings with an explicit warning that the node must be set up from scratch, separate from Pause and Resume. Include offline devices. Show name, fingerprint, affected pools, outstanding work and retained history in a confirmation with Cancel initially focused. Re-resolve target and authority on submit. Show pending propagation, stale revision, denial and retry states. After success return to a stable neighboring selection or Cluster Status. Remove the stale action and exclude the device from active hardware totals. Keep historical records legible.
- [?] **1.5 Prove retirement.** Use isolated stores with multiple workers and two clients. Test online, offline, paused, joining, duplicate display names, denied and revoked admins, competing changes, interrupted sync, restart, stale replicas, reused hostnames and a returning retired key. Race removal against a claim, a running call, a completed result and a model pull. Assert one provider start at most per protected attempt and convergence without resurrecting membership. Test GUI-device revocation without revoking its user or sibling devices.
- [ ] **1.6 Retire big-ai through the verified flow.** After deployment of compatible removal logic and explicit live confirmation for the locally verified fingerprint, submit once. Verify surviving directories, pool memberships, active routing, validators, Projects, historical totals and a successful new claim on the remaining cluster after restart. If already removed, record the verified absence. Do not edit live SQLite rows or uninstall anything. Leave this item pending if confirmation or identity evidence is missing.

## 2. Tailscale and connection status

- [?] **2.1 Reproduce by layer.** Follow the [overlay investigation](../../docs/cluster-overlay.md). Compare same-LAN and off-LAN runs for route availability, approved listener, address and port, TLS identity, authenticated inventory, catalog and worker-to-worker calls. Record separate failure categories. The previous Linux listeners used dynamic ports, skipped Avahi on tailscale0 and attempted multicast reconnect on the old network. The three surviving workers lacked a direct overlay interface at inspection. Check for a functioning subnet route before assuming direct membership is required.
- [?] **2.2 Verify additional direct paths.** Reuse Stage 0 routing. Treat externally managed direct overlay or routed LAN access as optional paths. For direct listening, persist an explicit grant and stable port per permitted interface, handle collisions visibly, and withdraw listeners and active streams on revoke or network loss. Preserve existing grants and client-only defaults. Provide manual endpoint entry for bootstrap, including hostnames, IPv4 and bracketed IPv6. Do not silently install Tailscale, change ACLs, expose Ollama, use wildcard ingress or require inbound hosting on the phone.
- [?] **2.3 Extend the trusted directory.** Migrate the current saved endpoint into a bounded candidate set keyed by fingerprint with scope, host, port, transport, source, priority, expiry and success/failure times. Preserve explicit entries and compatibility with older peers. Authenticate updates. Prefer a recent successful path, bound connection time per candidate and retry transport failures with backoff. Verify the expected pinned identity, cluster and user on each path. Stop on denial, revocation or changed identity. No credential disclosure to unverified peers. Keep connect budgets separate from indefinite session waits.
- [?] **2.4 Use one resolver.** Trace discovery/linux.py, discovery/reconnect.go, app/claim.go, workspace_cache.go, project_hosts.go, inventory.go and worker peer clients. Invalidate failed clients and stale credentials on route change. Cover pairing, sync, inventory, Projects, workspace reads, terminals, chat, pool claims, results and model operations. Resume via durable IDs and status queries after disconnect. Never replay a write on another path simply because a reply was lost.
- [?] **2.5 Extend Cluster Status.** Retain current narrow and wide views. Distinguish local, roster-only, never contacted, attempting, authenticated, stale, retrying, denied, changed key, paused and catching up. Show active path and last authenticated contact independently of provider health, type availability, model readiness and pool eligibility. Refresh elapsed time while visible. Keep cached hardware and lifetime totals for temporary loss. Avoid leaking addresses or topology outside authorized detail. Unknown reports cannot convey readiness.
- [?] **2.6 Verify.** Exercise LAN-only, overlay-only, both routes, subnet routing, overlapping private ranges, DNS failure, port changes, roaming, restart, VPN loss and recovery, invalid certificate, denied peer and grant withdrawal. Test a client off Wi-Fi, desktop and worker-to-worker paths. Compare time to first authenticated read, failover and request count under the same conditions. Confirm no unwanted listener, duplicate mutation, leaked credentials or validator removal. A ping or simulated route alone cannot close live acceptance.

- [?] **2.7 Interface selection.** Replace the Linux GTK configuration popup with a native Apparat modal in Settings and first-run identity setup. Include the equivalent headless installation step. Retain existing grants on upgrades and cancellation, test empty selection, stale updates, denied access and Tailscale availability. Verify live big-ai removal by clicking the rendered controls only.

## 3. ✓ Decision Generation

- [?] **3.1 Freeze the wire contract from evidence.** Recheck the [research guide](../../docs/decision-generation.md) and [System One API](https://docs.ollama.com/api/systemone). Obtain sanitized synthetic /api/show, request, success and failure fixtures for clef, nemotron-3.5-decision and laya on supported Ollama versions. Record exact tags, runner, capability marker, input modalities, option counts, limits and model-specific differences. Use authorized local installations, including a controlled pull through stage 4 if needed. Keep untested variants pending.
- [?] **3.2 Classify and display.** Extend domain inventory, adapters/inventory/ollama.go, authenticated reports and GUI inferenceKinds. Add **✓ Decision Generation** immediately after Text Generation. Prefer verified decision capability over completion on mixed reports. Keep unrecognized capabilities unclassified. Filter decision models from text inventory rows, counts, badges, chat and title pickers, benchmarks, default resolution, fallback and final executor matching. Explain incompatible saved defaults without silently selecting a substitute. Test legacy and mixed-version advertisements, digest refresh and stale caches.
- [?] **3.3 Execute a typed decision.** Reuse the worker's loopback Ollama port, durable queue, permissions, cancellation and scheduling. Send one POST /v1/systemone with model, shared state and independent named questions. Allow approved top-level images only with verified support. Enforce local text/schema, total byte, context and per-model limits before scheduling. No chat messages, streaming, tools, generation options, automatic cloud fallback or silent truncation. Bind the immutable request, workload and chosen model to the job. Reject unsupported peers before dispatch.
- [?] **3.4 Validate and expose answers.** Match the response model and exact question names and types. Check noul as a finite probability, choice against offered keys, and score against zero-based ordered criteria and legend. Preserve fractional scores, distributions, confidence and usage. Check bounds, coverage and sums within documented tolerance. Handle malformed data, partial results, oversized requests, missing models, provider errors and cancellation explicitly. Record latency, calls and question counts separately from text throughput.
- [?] **3.5 Enable agent use.** Give global and project agents a bounded typed operation using the same authorization and result validation. Document available models, selection, synthetic examples for all types, uncertainty handling, failures and escalation in internal/app/knowledge.md and docs/decision-generation.md. Keep the knowledge reader read-only. Preserve approval for every consequential action. A probability cannot authorize a tool or policy change. Verify tool discovery, isolated sessions, private-input handling and handbook links. No unrelated autonomous workflows.
- [?] **3.6 Qualify.** Run each model with individual and combined questions, JSON state, supported images and negative fixtures. Include unsupported vision, extra keys, invalid scores, unknown labels, duplicate request delivery and lost replies. Verify separate capability counts, no text dispatch, single-slot scheduling, owner receipt, cancellation, queue fairness and ordinary text chat regression. Record actual provider evidence separately from mock tests.

## 4. Models by Host and native context

- [?] **4.1 Build one reusable view.** Within each inference type retain device detail and benchmarks and add **Models by Host**. Show compatible catalog entries plus installed variants, including approved models absent everywhere. Use stable provider, tag, variant, digest and host identities. Keep differing digests visible. Wide layouts retain model labels across host columns. Narrow layouts select a model and show hosts on a child page with Back first. Explain unsupported providers without fake download controls.
- [?] **4.2 Derive cell actions.** ✓ Ready requires current authorized reachability, enabled compatible service, verified installation and a successful type-specific check. Distinguish installed but unverified, unloaded, paused, insufficient capacity, unknown, unsupported, missing, downloading, verifying and failed. Show Download only for confirmed absence with a supported installer and current administrator permission. Explain pool restrictions separately. Refresh readiness when the digest, runtime or configuration changes.
- [?] **4.3 Order the selected worker.** Confirm host, exact tag, size, disk and memory implications. Recheck rights, membership, approved provider reference, available space and compatibility on the worker. Use the local Ollama pull API with bounded progress, per-host deduplication and operation IDs. Handle interrupted clients by querying status. Include cancellation, partial downloads, retry and safe cleanup. Prevent arbitrary URLs, shell input or cross-host substitution. Verify downloaded digest before customization. Preserve existing tags on failure and report any unresolved recovery. No bulk installation or deletion by default.
- [?] **4.4 Set and verify defaults.** For generative models read the architecture-specific maximum from /api/show. Preserve weights, template, runner, other parameters and provenance. Stage reversible changes, validate the resulting manifest and numeric serving_context_length including million-token values, then read back after restart. Keep loaded /api/ps capacity distinct. Preserve explicit chat overrides and bounded special-purpose calls. Do not generate context aliases or apply generation knobs to System One. Recheck after updates. Unknown maximum or memory failure must be visible. Never silently lower the requested maximum or claim full-window capacity from metadata alone.
- [?] **4.5 Prove the lifecycle.** Test an authorized missing model through download, verification, native default, type-specific smoke call and refreshed checkmark on two clients. Test insufficient disk, incompatible version, wrong digest, stale authorization, competing orders, route loss, service restart, out-of-memory, re-pull and rollback. Verify no lost working model, duplicate transfer or misleading readiness. Reaudit all three surviving workers without disturbing active calls. Record each configured window, loaded window and actual qualification result. Protect single-query scheduling and existing accelerator/cache settings.

## 5. Pull to refresh

- [?] **5.1 Inventory surfaces.** Use [controller-map coverage](../../docs/controller-map.md#pull-to-refresh) and the [HUD playbook](../../playbooks/how_to_add_or_modify_hud_tab_contents.md). Record each applicable view, read handler, owner, current polling/watch behavior, gesture conflicts and acceptance result. Include Projects, directories, branches and working status, tasks, global/project history lists, Cluster Status, saved devices, discovery, pools, queues, results, performance, inference types, model matrix and remote pickers. Exclude transcripts, terminals, streaming logs, editors, static lists, games and competing drag surfaces.
- [?] **5.2 Implement the shared interaction.** Start in the owning pane at offset zero, including empty and short lists. Show pull, armed release, refreshing and result feedback. Support touch and primary pointer. Cancel below threshold, on reversal, second pointer, navigation, modal capture or lost focus. Respect nested scrolling, horizontal gestures, selection, splitters and editing. Consume release after dragging. Provide a focusable Refresh action on the same read path for keyboard, controller and discovery.
- [?] **5.3 Wire actual reads.** Start with readProjectCatalog and its partial-host notice. Coalesce with workspace_live.go invalidations, existing clusterLoad and inventory reads. Allow one in-flight read per scope. Ignore late results after user, route, owner, filter or revision changes. Preserve rows on error with stale feedback, distinguish empty success, and retain selection, focus, scroll anchor, pagination, drafts and sorting by stable identity. Never refresh by resubmitting an edit, executing Git fetch, pairing, pulling, running inference or starting a capture.
- [?] **5.4 Verify each surface.** Exercise empty, short, long, filtered, partial, disconnected and reconnecting states on narrow and wide layouts. Count one read per release and zero mutations. Verify focus fallback when a row disappears, cancellation while switching users and no accidental activation. Confirm chat history pagination, transcript bottom following, terminal scrolling and text composition are unchanged.

## 6. Integrated qualification and delivery

- [?] **6.1 Check every UI change as it lands.** Follow shared focus, form typography, touch targets, validation and recovery, Tab and Shift+Tab, arrows, D-pad, controller B, Escape and platform Back. Preserve focus after refresh and confirmation. Exercise narrow and wide layouts with duplicate names and long labels. Keep Settings last. Register stable action providers for every new destination and operation. Test exact, ambiguous, near, absent, renamed and retired targets, stale selection, text-field dictation, final transcripts only and cancellation. Navigation must never execute removal, installation or another mutation.
- [?] **6.2 Verify boundaries.** Test migration and restart with isolated databases and identities, mixed versions and stale snapshots. Run an end-to-end scenario with a retired worker, LAN loss, surviving overlay path, remote Projects refresh, missing model, installation, decision, text chat and reconnection. Confirm no duplicate jobs, credential leaks, stale authority or unintended model changes. Keep raw state, prompts, answers, private names, secrets and topology out of logs and tracked fixtures.
- [?] **6.3 Review and document.** Repeat 0.7a–0.7d for each resumed feature, including the actual UI, agent guidance and recovery examples. Reconcile README, ROADMAP, controller map, overlay and decision guides, local directory inventories and embedded knowledge with actual functionality. Update scripts documentation and help if scripts change. Keep code within 400 physical lines. Record before/after timings, network requests, memory evidence and keep/revert choices. Run focused gated tests, race tests, make test-hud-navigation, make check-docs and make verify. Use python3 scripts/build_gate.py for direct compiler/tool commands. Review status and staged diff for unrelated work.
- [ ] **6.4 Deliver through python3 scripts/build.py without flags.** Use the same entry point for each required delivery and retry. Qualify Linux amd64 and arm64 GUI and workers, the Android arm64 APK, version, ABI and signer using OpenJDK 21. Check authorized Pixel 4a presence through system adb. If present verify install, digest, launch and Projects. Otherwise record physical checks pending. Never substitute the Pixel 10. Verify trashcan0 digest, isolated smoke, atomic install, service restart if active and installed digest with existing grants preserved. Follow the canonical pending/unreachable and failure rules. Verify authenticated GitHub main and every published download.
- [ ] **6.5 Close the loop.** Verify live worker versions before relying on new operations. Use the supported rollout path for authorized upgrades. Complete 1.6 when safe and rerun the surviving-cluster checks. Record any gap between a published build and an installed worker. Do not mark live behavior proven by a package test or artifact alone.

## Evidence, recovery and stopping condition

For each stage record the revision, environment, test or command, observed result, evidence location, outstanding risk and next action here or in the linked journal. Use sanitized evidence. Keep fixtures separate from production. Mark pending physical or infrastructure checks with the exact missing prerequisite. Reproduce failures against the baseline before broadening scope.

On failure retain the last verified application and model configuration, preserve operation receipts and stop only the affected mutation. Never restore an old trust database over a retirement, weaken authentication, force an uncertain provider retry or automatically re-enroll a retired node. Reconcile interrupted work before retry. If a rollout needs an earlier binary, first prove it respects the new revocation and membership rules.

Finish when Stage 0 and all six subsequent outcomes have recorded acceptance, big-ai is confirmed absent or explicitly deferred by the owner, surviving devices retain their data and authority, and the release has authenticated read-back. Report pending live evidence separately even when publication is permitted. Keep the plan active while follow-up remains. On completion archive it, repair links, regenerate and validate the three plan indexes and append the final journal entry.

## Implementation checkpoint on December 17

- Based on 06d9fb0. Four saved registrations, three reachable. Signed participation retirement excludes the exact worker from voter and directory projections. TestPermanentWorkerRetirement passed against isolated pinned workers including duplicate delivery, stale resume and self protection. Live removal must use the displayed Worker settings confirmation after upgrading the survivors. GUI-device revocation and the full interrupted-work race matrix remain open.
- Linux network selection is in-app. First-run desktop and terminal setup, explicit installer options, remote admin selection and manual host entry use existing identity checks. Discovery unit tests passed on loopback and simulated profiles. TestOverlayFallback passed with a failed primary and verified alternate, including pin mismatch. The separate-Wi-Fi Pixel has no route to the worker subnet via Tailscale. No direct worker tunnels. Peer-to-peer fallback, endpoint expiry, port collision reporting and full off-LAN acceptance remain open.
- TestDecisionAgreement passed with an authenticated synthetic provider, mixed capabilities, duplicate admission, one start, typed result, setup verification and rejection of unknown pull sources. Laya passed live single and combined System One probes. See the decision guide for limits and runner failures. Vision, token-fit checks, a live agent turn and per-question metrics remain open.
- Models by Host uses a small approved registry catalog, explicit worker confirmation, serialized verification and volatile phase status. The 12 existing text tags still reported their native defaults on all three workers. No loaded tags at the recheck. Disk estimate, restart recovery, cleanup after interrupted promotion, per-volume capacity and live cross-client downloads need further testing.
- TestRefreshGesture and TestClusterModelMatrix passed. The controller map identifies implemented read paths and open acceptance. Full HUD navigation passed twice under Xvfb with the race detector. Focused race tests, changed-line lint and make check-docs passed. Repository-wide make verify reached lint and stopped on findings outside the changed lines. No lint rule changes. Keep physical and full workflow evidence separate from test results.

### Stage 0 implementation checkpoint

- **0.1–0.4 in progress.** The failing stale-port test now authenticates through one and two intermediate GUIs. See the [journal](../../journal/2026-12-17.md) for direct and routed timings. Linux workers bind 44571. Transit on 44572 requires a separate grant. The implementation uses demand-driven requests with authenticated immediate neighbors and volatile next-hop hints. Sequenced advertisements, partition convergence, collisions and complete revocation coverage remain open.
- **0.5–0.7 in progress.** The shared worker transport covers saved connections, roster peers, previews, planning, peer calls and live subscriptions. Fixture checks cover identity, inventory, project listing and inference status. Reconnect and queue fault matrices, physical mobile and alternate path tests, handbook model replay and full documentation scenarios are pending.
- **0.8 open.** Owner approved enabling transit through rendered Settings on the dual-network desktop while retaining other grants. Keep the paused stages untouched until the physical gate passes.

### Release 0.1.179 physical gate progress

Delivery a756b5b was verified on main. All three workers retained grants and regained authenticated direct desktop inventory on the stable port. The rendered interface form persisted transit solely on the approved VPN and kept prior LAN access. The phone could reach that listener by name and timed out at each worker directly. The phone needs local biometric unlock after qualification. A successful TCP connection alone does not close 0.8.

The post-release isolated suite exercises alternate GUI and headless paths, lock-triggered stream closure, an unregistered device, four-pool job ordering, single-start contention, crash handling, chat replication and decision setup. Live phone inventory, projects, owner and executor receipts, mobile recovery, broader protocol convergence and remaining matrix checks stay open. All later stages remain paused.

### Approved regression correction before continuing physical acceptance

The owner requested all corrections in the [regression review](../../docs/cluster-regression-review.md) and completion of the interrupted plan. Execute these corrections as part of 0.2, 0.5, 0.7 and 0.8, bringing forward the corresponding UI and setup work from stages 3–5. Preserve the explicit on-screen retirement gate.

- [x] Reconcile a second GUI's authenticated worker directory and distinguish transient outages. Verify direct and routed reads on the authorized test phone. Its initial view showed one freshly authenticated routed worker and two unnamed hardware entries. [Three direct and routed sign-ins](../../journal/2026-12-24.md#three-worker-lan-return), [the same Research result](../../journal/2026-12-25.md#same-research-result-across-physical-networks) and [two displays and an outage](../../journal/2026-12-25.md#physical-inventory-outage-on-02102) verified this correction. The workers retained their addresses.
- [x] Restore performance, one value per cell, and equal desktop and mobile tables. Each inference page shows installation, prefill and eval directly. Restore device detail tables. Keep stale aliases out of active inventory and permit supported missing downloads. Persist setup outcomes without a manual Verify action. See [0.2.141 regression checks](../../journal/2026-12-27.md#cluster-regression-review-on-02141) and the [physical table checks](../../docs/cluster-regression-review.md#01180-live-regression-evidence).
- [ ] Use one navigable interface page with a single choice per network, preserve prior grants on upgrade, label and space Project navigation and verify PTT drag lock with real gesture inputs. The interface, prior grants, Project controls and desktop pointer have evidence in the [0.2.141 regression checks](../../journal/2026-12-27.md#cluster-regression-review-on-02141) and the earlier physical checks. Android canvas and native editor gestures remain open.
- [ ] Verify the native defaults and recovery paths, update human and embedded guidance, run focused and broad checks, and qualify and publish through the canonical pipeline.

## Regression correction and live qualification

Updated network selection, cluster and inference tables, project controls, PTT gesture geometry, authenticated directory reconciliation, model installation and receipt recovery. See [regression review](../../docs/cluster-regression-review.md) for acceptance. The Pixel 4a reached three workers. Two recorded the same synthetic queued turn while one worker retained an older voting roster. Await live result recovery before retirement. All three decision serving defaults were migrated and checked on trashcan0. Nemotron runner qualification remains outstanding.

## 0.1.180 live regression evidence

Publication 623a6a1 passed authenticated read-back for five artifacts. All three Linux services ran the same binary with their original grants. The V100 delivered the missing result and all three workers converged. The Pixel 4a on separate Wi-Fi timed out on each LAN worker port and reached Steam Machine over Tailscale. Android showed three named workers, three fresh Apparat mesh routes, aligned cells and working horizontal drag and arrow controls. Steam Machine showed separate resource and context cells, worker performance, three direct decision tables and inline Download. Opening Download displayed the chosen host and model. Back returned without installing. Settings displayed a full page with one checkbox per interface. Worker settings showed the exact paused identity, consequences and setup-from-scratch warning. Opening that confirmation does not remove a device.

A synthetic request for a model offered only outside Chat Pool remained queued. Stop on Steam Machine applied cancellation on all three replicas. A separate request for the enabled V100 model completed with the same job hash prefix 3deca76617 and executor on every replica. Both GUIs displayed the expected synthetic answer. Stopping the bridge caused explicit phone read failures and preserved the result. Reads recovered after restart. Alternate bridge and changed-endpoint cases used isolated tests. Physical LAN handoff, a second live transit host and Pixel 10 remain unverified. Projects displayed remote data and accepted a downward swipe. Independent freshness after that gesture was not measured.

Follow-up tests cover a stationary pointer at the lock boundary, a model offered only outside Chat Pool, persisted placement and cancelled jobs without a compatible worker. Preserve the known fixed listener when a routed console advertises an obsolete dynamic port for the same worker address. Full verification reached the existing 64 lint findings. Changed-line lint passed.

### Recommended model rows · 2026-12-18

Phase 12, stage 4. The operator requested canonical recommendations and the exact ggml-org Clef-2 Q4_K_M file. Show Qwen4, Qwen3.8 and the installed Qwen3.5 4B family first in text, and preserve all three decision choices alongside Clef-2. Keep extra installed tags visible and preserve previously authorized downloads. Use the same ordered rows for both rate tables and discovery. Check mixed worker versions, missing versus unknown inventory, duplicate tags, capability mismatches, native context, exact registry source, narrow and wide rendering and the normal delivery gates. Do not start a model download as a side effect of viewing the list.

### Stage 0.8 · GUI closed · 2026-12-19

Pixel 4a and trashcan0 ran de9336f (0.2.9). Steam Machine and both R720 workers ran 07c61dc (0.2.7). On The Lodge the phone reached all three worker ports directly. On Azula all three direct probes timed out and the Tailscale transit listener answered. With the desktop GUI closed, the phone cold-started in 969 ms and the owner unlocked it. All three Projects reads failed and Cluster kept retrying. The daemon had zero direct GUI pairings despite both Pixels appearing in each active worker directory. No job submitted. The 21 focused race tests passed including a directly paired fixture (47 ms direct, 144 ms one hop in the route comparison). This does not prove live forwarding. Keep stages 1–6 paused pending routed reads, job receipts, recovery and remaining Stage 0 checks.

Regression against 623a6a1 isolated to the desktop directory path added in c93aea8. TestDesktopRelayLockedPerson failed only the workerDirectory case before the change. Accept an authenticated same-user caller from the pinned destination’s signed view for this relay. Preserve explicit pairings and reject a missing replica or paused caller. Exercise both cases through real fixture sync, Projects, submission, interruption and result retrieval. Repeat with the released daemon on Steam Machine.

Published 0.2.10 at 04d7653. All 21 focused race tests passed (44 ms direct and 120 ms routed in isolation), including directory removal, resync, mismatched caller, different destination and pause. Authenticated read-back passed for five artifacts and the Linux manifest. Steam Machine retained its 0.2.7 pair for rollback. Verified the signed replacement, live daemon bytes, locked personal state, zero restarts and unchanged LAN and Tailscale listeners. The updated Pixel launched in 861 ms on Azula. Direct probes to all three LAN workers timed out and the Tailscale relay answered. These probes alone do not prove application transit.

**Stage 0.8 gate 3 passed on 04d7653.** After owner unlock on Azula, the Pixel 4a refreshed Projects, listed Chat Pool tasks and showed all three workers connected. Steam Machine had six established connections from the phone over Tailscale and two LAN connections per worker with no desktop GUI and the personal identity locked. A new Global Planning Agent session used qwen3.8:27b for this chat only. The phone showed acknowledgements from all three workers and a claim by r720-v100-0. Its runtime used CPU with no reported GPU memory. The phone received the expected two-word answer after roughly six minutes, before any desktop attachment. Each worker recorded one new finished job with identical SHA-256 prefixes for job ID (94958dfe94fb), claim (f82790f1c7fd) and output (6826695521d2). Transcript revision 3 had no outstanding replication on any worker.

The installed desktop client attached afterward on a private display. Chat Pool task detail matched the exact job ID and executor on all three workers. The 1280-wide history sidebar omitted the new session even after Refresh. Reopening at 660 wide and visiting dedicated history retrieved the session and the same reply. Track the wide history discrepancy separately. Closing the client returned the daemon to personal lock with transit listening and zero automatic restarts. Keep the fix. This run did not test physical failover, alternate bridges, endpoint changes or return to LAN. Stage 0 and stages 1–6 remain gated by the other outstanding checks.

### Recovery and coverage · December 19

On 04d7653 a 15-second interruption of Steam Machine during Projects reads showed errors for all three workers. The service returned personally locked. The phone still showed failures after 30 seconds and recovered on Refresh. The attached desktop also omitted remote session headers while a chat was selected. TestPersonalSessionBoundary reproduced the missing wide read. Pass History through the same authenticated request. Retry only a transient catalog read on the visible list with 10–60 second delays, evict failed connections and leave actions untouched.

| Stage | Verified here or previously | Remaining evidence |
| --- | --- | --- |
| 0.1 | Direct and routed read timings, inner byte and dial counts, complete fixture refresh, changed listener behind GUI, physical failure and recovery baseline | Physical LAN cost comparison and real endpoint move |
| 0.2 | Same-user signed directory admission, paired path, grant withdrawal | Overlapping networks, revocation across offline replicas |
| 0.3 | Negotiated role, request path, sequence, hop count, expiry and bounded ranking, alternate and two-hop tests, changed-port listener, injected DNS recovery, subnet and SRV fixtures, two physical bridges | Real endpoint discovery and network changes |
| 0.4 | Pinned reads, wrong pin rejected, subscription ends on lock. Paired sockets checked rate, lifetime, idle close and blocked writes. Full listener shutdown passed | Sustained physical traffic and overlapping network changes |
| 0.5 | Physical inventory, Projects, file change on reopen, directory refresh, Chat Pool and global chat. Isolated routed edit, permission withdrawal, project reply and shell failover. Routed hash recovery, approved project snapshot, inference cancellation, executor measurements, interrupted mock installation and signed voter removal and two-user default pool grants | Live mid-job alternate delivery and remaining administrative coverage |
| 0.6 | Isolated four-pool agreement and one active dispatch across two locked-person relays. The running claim survived primary loss. Both locked denied reads. Backup returned the result and primary confirmed the original executor with one provider call. | Owner and voter outages passed separately in TestInferenceReceiptPartition. Live alternate delivery and offline replica catch-up remain open |
| 0.7 | Cluster status, root discovery, scoped observations, task schemas and scripted replay | Complete reference review, physical status checks and installed model reliability |
| 0.8 | Physical gate 3 on 0.2.10, sole-path recovery and LAN return on 0.2.11, bidirectional Files recovery on 0.2.19 | Remaining service and documentation evidence |

The 24 selected race tests and four GUI tests passed. The port test restarts the listener with the original key and database. No production worker address or participation policy changed.

Release 0.2.11 (8bb4335) passed canonical qualification, publication and authenticated read-back of all five supported artifacts and the signed manifest. The complete app, localclient and GUI package suites passed. Replaced the signed pair on Steam Machine while idle and preserved 0.2.10 for rollback. Both existing listeners returned. A private 1280×1000 attached display listed previously missing remote sessions and opened the Pixel test conversation with the expected result in the wide view. The personal lease closed when the GUI exited. No second physical bridge was available. The directory has one Linux desktop and two Android devices. None of the three workers has a transit listener or Tailscale interface.

**Physical recovery passed on 8bb4335.** With only the authorized Pixel using transit, interrupted Steam Machine during a Projects read for 15 seconds. The list reported temporary failures for all three hosts and announced a retry. Without a tap after restart, remote rows returned between the 14- and 36-second checks. The desktop remained personally locked with the GUI closed. On The Lodge each worker showed two direct phone connections, no established transit remained and Projects refreshed. Restored Azula. A fresh read succeeded, direct probes timed out for each worker and six transit connections returned, two per LAN destination. Each worker still reported two established sockets for the previous phone address more than a minute later. Measure expiry separately. No config or trust changes. Gate 4 remains partial pending a live alternate bridge. No worker port changed outside the fixture.

### Routed workspace and project recovery · December 19

By the five-minute check all three workers had dropped the former LAN sockets. With the desktop GUI closed and personal identity locked, the Pixel on Azula read the approved temporary marker on trashcan0 through Steam Machine. The open editor showed the original value for the three seconds observed. Reopening showed the owner change. After checking identity and contents, removed only the marker. Files dropped the row within three seconds without manual refresh. The original Git status was unchanged.

In isolated fixtures TestMeshAgreement lost client access during peer execution and recovered exactly one project reply. TestMeshWorkspaceSaveRecovery retained the draft through lost connectivity, replayed the receipt without overwriting a later edit, rejected a new stale operation and restored the original. TestClusterWorkspaceRoleMatrix exercised two direct endpoints and one routed endpoint. TestMeshTerminalResume moved a shell subscription to a backup bridge with one execution. TestMeshTerminalRevocation checked control and view withdrawal separately. These tests leave physical alternate routing open. Stages 1–6 remain paused.

TestMeshHashRecovery rejected submission before service enrollment. After signed enrollment it cancelled an owner-seeded pending job over the relay and submitted a second job through the client. During relay loss the result was unavailable. After reconnect the signed result verified, an identical retry added no transitions, a conflicting retry failed and the saved cursor returned only the final transition. The cancelled task had no readable result. TestHashTaskFencing separately passed at the persistence layer. This does not cover inference cancellation or a generic direct-device queue.

Stage 0.7a and 0.7d partial verification on 0.2.11. Updated docs/api.md and docs/openapi/apparat-v1.yaml for the four shipped hash task routes. TestPinnedWorkerClaim compares actual client request fields and successful TLS response shapes with those schemas. TestContractRoutes still covers six loopback resources. The complete HTTP API, app and terminal race suites passed. The app run skipped three optional model checks, a subprocess-only helper and the authorized GitHub fixture. The new hash test passed separately with TestHashTaskFencing and TestPeerTransfer. Other worker routes, error schemas, prompt scenarios and installed-model replay remain open.

### December 20 · Routed cancellation and handbook coverage

At 8bb4335 with local test changes, TestDesktopRelayLockedPerson/cancelViaBackup confirmed that an unreachable cancellation left the running job unchanged. The backup carried the retry and duplicate. The provider released its slot and the primary returned the cancelled result. One provider call. TestMeshModelRetry covered a separate interrupted model download and delayed progress in [distribution check D](2026-12-18-10-41-36_cluster-model-distribution.md). Both used disposable workers.

TestKnowledge walked every article from the root in global and project chats through the read dispatcher. It checked partial and absent observations, request failure projection, private node scope, rejected writes, command approval and guidance for missing routes, offline owners, lost replies, runner failure, unapproved installation and retirement. TestKnowledgeReplayHarness exercised synthetic onboarding, mesh and typed decision calls. The installed-model replay skipped because no endpoint and tag were configured. No local Ollama inventory responded on the default port. Article checks establish what a reader can find. Live agent choice, answer quality and physical alternate routing remain unverified. Keep 0.7 and 0.8 open.

### December 20 · Additional Stage 0.1, 0.5 and 0.7 verification

[Connection paths](../../docs/cluster-overlay.md#which-connection-a-request-uses) trace endpoint selection, cache scope, foreground subscriptions, inventory, intake, worker delivery and direct model transfer. The OpenAPI user inference operation list now matches all 29 cases in InferenceUser. The routed snapshot task rejected missing approval, preserved one owner run and returned the original bytes after a route interruption and source change. Direct and routed agreement tests measured four qualifying jobs per executor and excluded cached input and other model digests. The participation fixture recovered a signed pause, removed a disposable peer, and prevented a stale resume. No production membership changed. The shipped owner-scoped hash and project task APIs do not implement the full general queue design. Physical gate 4 remains partial.

### December 20 · Stage 0.4 and 0.5 worker restart

Under Roadmap Phase 10 active stream recovery and Phase 11C owner workspaces, restore a visible directory after a worker restart while preserving normal navigation cancellation. At ac87c8d the new TestMeshWatchWorkerRestart fixture received the initial subscription, then timed out after six seconds waiting for a new snapshot from the same pinned worker. The listener had discarded its session table. WatchDirectory retried with the four-minute cached credential. Evict only that failed client before the existing backoff, then verify a fresh snapshot and a new filesystem event. Keep mutations outside the watch retry path.

The watcher now invalidates only the failed cached client while the view remains active. Two race runs passed for restart, interrupted saves, shell failover, task recovery, transit withdrawal and the permission matrix. Three further runs confirmed a fresh reset, a later file event and shared-client reuse after closing the view. The build status message and contributor guide now report all three worker fixtures. This covers the isolated listener restart case only.

### Stage 0.4–0.8 · December 20 release evidence

Release 0.2.12 (d287755) passed Pixel 4a and trashcan0 qualification and authenticated read-back of five artifacts and the Linux manifest. The six-package race run passed 145 top-level tests with five skips. The owner watch recovery case passed in isolation. See the [execution checklist](../../docs/verification/current-plans-2026-12-19.md#execution-checklist) for outstanding work. The physical alternate bridge, changed endpoint, service matrix and handbook gates remain open. Stages 1–6 stay paused.

### Stage 0.6 · Signed queue recovery

The [personal cluster queue checks](../current/2026-11-22-15-00-00_personal-cluster.md) now cover a compacted fixture, client restart, access withdrawal and re-grant. The routed hash test also verified two synchronized tasks after relay recovery. This covers the hash service only. Direct-device queues and physical alternate transit remain open.

### Stage 0.5 · Idle workspace withdrawal

The routed terminal test distinguishes loss of control from loss of viewing permission. The personal session carried both a 64 KiB screen and explicit withdrawal. See the [workspace results](2026-11-23-14-00-00_owner-workspaces.md) for rendered and restart coverage. These isolated checks leave the physical service matrix open.

### Stage 0.4 and 0.7d · Listener failure and installed model

Under Roadmap Phase 10, exercise listener failure at the sixteen-stream limit with the parent service still running. Require prompt cancellation, return of the supervisor slot and recovery on the next reconciliation without changing grants. Run the optional synthetic handbook scenarios against a worker model through a private test connection. Count only actual article reads and validated calls.

TestTransitListenerFailureAtCapacity reproduced the supervisor retaining a dead listener beyond one second when all sixteen slots were busy. Cancelling its streams before joining them passed twice under race detection, including rejection of a seventeenth connection and replacement under unchanged grants. The mesh and workspace recovery tests passed twice. The saved directories still show only this Linux console and Android clients. No surviving worker had a transit listener or Tailscale interface. Alternate physical transit remains open.

The 0.2.14 qwen3.5:4b replay read the setup and decision articles and prepared a valid decision, but exhausted six calls without reading the mesh troubleshooting procedure. The revised knowledge tool description names both setup and troubleshooting in the same 223 bytes. All three scenarios then passed with the same model on the working tree before the version bump. Both chat scopes, shared prefix, priming and permission checks passed twice. The optional qwen3.8:27b baseline ran on CPU and produced no accepted setup call within five minutes. These tests establish article selection and typed arguments only. The private test connection does not count toward physical routing.

### Stage 0.7a · Worker API coverage

Under the Phase 10 API and mesh contract, reconcile missing worker routes in OpenAPI, check responses and request fields through the pinned test session and retain the existing loopback and task checks. Cover model registry range semantics separately from HTTP login. No change to runtime authorization or protocol.

The handler inventory found 15 missing v1 entries and two missing registry templates. All 32 fixed worker v1 paths now have entries. TestPinnedWorkerClaim checked 13 successful exchanges, including device login and all four hash operations. TestContractRoutes checked six local reads. Existing path and schema definitions compared equal after JSON parsing and all local references resolved. Status codes and WebSocket semantics are documented separately from the sampled success checks. Full error and service coverage remain open.

### Stage 0.5–0.6 · Routed policy recovery

Exercise the Phase 10 policy checks from the personal cluster plan through an authorized relay with interrupted access and an independently authenticated administrator. Keep all policy and task writes in isolated fixtures.

### Stage 0.8 · Additional approved Linux bridge

The owner approved cj-chromebase as a second Linux transit device and an isolated temporary project on trashcan0. Use the normal signed Linux package, independent node identity, personal pairing and explicit network selections. Check real route use separately from network reachability. Retain existing grants elsewhere.

The second host joined Tailscale. Its signed Linux package was staged. Device enrollment and observed failover remain pending.

### Stage 0.5–0.8 · 0.2.17 qualification

Commit 972b694 passed installation checks and authenticated read-back. The complete verification suite passed. Thirty-one application and persistence tests plus two HTTP contract tests each passed twice under race detection with no skips. See [service coverage](../../docs/verification/current-plans-2026-12-19.md#stage-0-service-coverage-on-0217). The application tests used isolated identities and synthetic workloads.

Both bridge names responded from the phone. The second host opened TCP to all three active LAN workers. The phone could not open those direct connections. System unlock failed during new-device setup with the destination at Linux sign-in. No key was installed. Keep the bridge gate open pending authenticated enrollment, interrupted reads in both directions and owner verification. The Pixel needs a fresh biometric unlock after installation.

### Stage 0.5 and 0.8 · Physical workspace checks

The [Pixel workspace checks](2026-11-23-14-00-00_owner-workspaces.md#pixel-4a-workspace-checks-on-0217) passed for a reversible save, shell reopening, interrupt and project reply. The second Linux bridge generated its own key with system unlock and discovered the enrolled desktop on the LAN. Device discovery alone does not satisfy the physical failover gate.

### Stage 0.2 and 0.8 · Approve a relay join

The owner requested an inline Cluster alert on the enrolled administrator device when a new installation requests to join or receive the encrypted identity. No approval popup. Expire requests after five minutes and allow Approve, Deny or persistent device Block. Under Phase 10 and daemon A06, add a device-only Linux relay enrollment path through the existing granted transit listener. Provision the approver pin through trusted deployment. Show the requesting installation name and key and explicitly limit the grant to relaying. Keep private personal pairing separate. Require an unlocked administrator, current worker authorization, matching endpoint keys and an explicit choice. Reject cancellation, stale sessions, mismatched pins and unauthorized scope. Advertise approved relay candidates to eligible same-owner clients without turning hints into worker grants. Test with disposable nodes, then run the canonical build and physical checks. Keep the remaining mesh gates open.

The Linux desktop now handles relay and identity requests on its granted transit listener. Personal discovery uses a verified sender pin and the receiving installation's local recovery password. The Cluster list owns the decision. TestDeviceRequestExchange passed twice under race detection with a real TLS sender, disconnected and mismatched requests, both approved purposes, signed route learning and a second authenticated client reaching its worker after the first listener closed. TestDeviceRequestInbox covers expiration, denial and persistent blocking. TestClusterDeviceAlerts exercises both layouts. The physical two-bridge gate remains open.

### Stage 0.8 · Physical enrollment on 0.2.18

The Linux owner saw the expected requester key, address, hostname, OS, purpose, expiration and three actions inline on Cluster. Closing the personal display ended the first connection without installing a grant. The second request succeeded through the approved Tailscale listener. Verified the signed managed relay, three worker scopes, three issuer hints, two active listeners, no transferred personal identity and no worker membership. The Pixel opened both named transit endpoints. This is reachability evidence only. Authenticated physical recovery remains open. Updated the desktop verification inventory and the display-only capability test to account for the new personal operations.

### Stage 0.8 · Verify installed relay scope on 0.2.19

On December 20, 0.2.19 (fa3c346, Android build 201) passed publication read-back. Both Linux relay services reported listening with device keys available and personal sessions locked. The managed bridge retained its dedicated grant through the update. Compared each target against the issuer's worker replica. All registered Android callers were included. All three signed alternate hints matched the intended receiver, hostname, cluster and worker and were within their 24-hour lifetime. The running and installed worker hashes matched 0.2.19 on trashcan0 and 0.2.7 on both R720s. Each served its LAN address on TCP 44571.

Three shuffled race runs passed TestDeviceRequestInbox, TestDeviceRequestExchange, TestDesktopRelayLockedPerson, TestMeshWorkerPortRecovery and TestMeshCatalogInterruption. The phone remained at Android biometric authentication during the preflight. Keep the two-way physical test open until fresh authenticated owner reads are observed across both outages.

### Stage 0.8 · Bidirectional physical recovery on 0.2.19

The [physical Files test](../../docs/verification/current-plans-2026-12-19.md#two-bridge-recovery-on-0219) passed after phone unlock on fa3c346. The second bridge uses a dedicated device grant. Both personal displays stayed closed. A new file created after each outage appeared without intervention. The first observed replacement connections to the checkout owner took approximately 2.8 and 2.4 seconds respectively. All three workers confirmed both source changes. Restored both services and verified trial cleanup. Keep the broader gate open for the remaining matrix and documentation checks.

### Stage 0.5 and 0.6 · Project Pool outage

The [single-bridge outage test](../../docs/verification/current-plans-2026-12-19.md#project-pool-recovery-with-one-active-bridge) passed on 0.2.19. A second physical relay was unavailable by owner choice. Keep alternate-path queue delivery open. The live check exposed a narrow chat viewport problem tracked under Phase 11C.

### Stage 0.3, 0.6 and 0.7d · Route freshness and recovery checks

Under the existing Phase 10 mesh gate, exercise more neighbors than the four attempts allowed per search, delayed alternate announcements, a full scheduler page of incompatible work and recovery advice from the installed model. Keep existing pins, admission, packet format, hop and attempt limits. Check that a stale alternate cannot replace a newer one and a reachable fifth candidate can be tried on retry. Preserve successful route preference. Use isolated stores for changes and the approved synthetic replay for answers.


**Verified in isolated stores.** A cold search previously repeated four offline peers indefinitely. TestMeshSearchRecovery now reaches a fifth peer with the same display name on retry and authenticates the original device to the pinned worker. TestRelayHintFreshness reproduced rollback after a restart and passed with atomic expiry ordering. TestMeshPoolBacklog queued 17 incompatible requests and completed 20 supported requests in priority and ID order across both routes. All three passed twice under shuffled race detection. The worker refuses inference outside the four supported pools. The test establishes finite backlog progress and does not guarantee a lower pool service during continuous higher-priority work.

**0.7c audit.** The production chat prompt uses article references. The experimental docs/global-chat-prompt drafts are separate. Global node and HUD snapshots describe sending-time coverage. Project chat cannot read private node rows. Request history gives the latest tool name and error flag without the tool payload. Catalog reads run against the current owner. A missing project key had selected the entire local registry in a disposable store. TestKnowledgeProjectScope requires unavailability instead. Project and global scopes retain their own valid reads. The read-only tool declaration still occupies 223 bytes and now links queue recovery. The reviewed prefix fingerprint, shared priming, tool permissions and article discovery checks passed.

**0.7b handbook coverage.** The identity article describes Cluster approval and expiry. Model selection and readiness now distinguish installation, loaded context and actual executor proof. A linked examples article includes tool arguments, provider requests and possible responses for each of three question types and the combined case. TestDecisionGuide checks their equivalence with the validated guide. The installation and route procedures, queue recovery and live source boundaries are available to both scopes. The 0.7d model evidence remains distinct from this content check. The optional replay produced inconsistent free-form answers and one incorrect structured response before the last-confirmed queue example was added. See the [journal](../../journal/2026-12-20.md#stage-0-mesh-retries-pool-backlog-and-handbook-coverage).

### Stage 0.7d · Installed-model recovery and permission boundaries

Delivery 2f1dd49 (0.2.21) passed physical package checks on the Pixel 4a and trashcan0. All published packages and the signed manifest passed read-back. The final queue article passed both synthetic recovery choices. The first structured replay failed setup authorization and retirement. A stronger warning improved retirement on the second replay. Installation still failed. The runtime independently rejected stale approvals and enforced terminal permission checks. The handbook now puts authorization at the beginning of step one so that a verbatim excerpt retains the prerequisite. The optional follow-up separates finding the article and comprehension by restating the same question after retrieval. A constrained answer cannot establish reliable free-form guidance. Keep that limitation and the outstanding physical matrix visible.

**0.2.22 outcome.** [Release evidence](../../journal/2026-12-20.md#final-0222-read-back) records the six successful constrained answers, prior unaided limitations, full verification and authenticated delivery at 46e8de4. The two-relay backlog case used isolated nodes. It cannot replace physical alternate queue delivery. Keep 0.8 and the service matrix open, including changed worker endpoint discovery and direct-device operations. Stages 1–6 remain paused.

### December 21 · Stage 0.5–0.6 direct-device queue

Implement the seven job and lease routes in the Phase 10 service matrix and Phase 13 owner-hosted queue contract. Use the existing authenticated worker transport, SQLite task, attempt, result and event records. Keep unchanged hash clients operational. Require explicit executor enrollment, current requester permission and an owner pin. Use bounded hash-text as the first supported workload. Reject unsupported work before admission. Prove retries, expiry, cancellation, lost responses, owner-only state and device fencing on disposable stores and through a relay. Do not enroll live workers for a new service or change production grants. Qualify through the normal release path.

Include the Phase 10 reader projection in this checkpoint. Retain one latest state per task on each synchronized reader while keeping the owner event journal and audit intact. Verify page rollback, cursor preservation and withdrawal for a disconnected reader.

**Isolated verification.** TestMeshDeviceJobs passed over separate primary and backup relay listeners with active grant removal, re-enrollment, owner status reconciliation and automatic executor polling. TestDeviceJobFencing passed exact expiry, restart, stale attempts and damaged receipts. TestMeshHashRecovery still passed. The reader projection now retains the latest row per task when a new page arrives. Owner history, requester outbox retention and policy history remain separate. See the [December 21 evidence](../../journal/2026-12-21.md). Keep 0.5, 0.6 and 0.8 open for the remaining workload, service and physical checks.

### December 21 · Stage 0.6–0.7d recovery follow-up

The published 0.2.23 replay skipped route evidence and mishandled a lost response. Make the read-first recovery procedure explicit in the shared chat instructions, preserve the existing scenarios and tool permissions, and requalify both scopes and the installed model. Exercise concurrent claims, permission changes and interrupted delivery for targeted work. Bound superseded queue transitions and verify offline catch-up without discarding current task state, receipts or attempts. These changes implement the Phase 10 replication and Phase 13 owner queue checks.

For the Stage 0.5 model administration row, use two independently authenticated consoles over separate disposable relays. Check interrupted download, old admission after a retry, changed parameters under the same ID, restart and cancellation. Keep immutable admission evidence on the destination so reconnects cannot requeue a superseded operation. No real model or grant changes.

TestModelProgressRecovery reproduced stale Cancel setup dispatch in a narrow grid with a shared status pointer. Bind controls, action addresses and pending confirmations to immutable destination, source, model and attempt details. Verify expiry on both layouts and retain the current keyboard, touch and controller paths.

Stage 0.5 terminal recovery and Phase 11C. Separate callback polling from the inference and transcript loop. Persist the first bounded terminal result before delivery and replay that same receipt after restart. Verify timeouts, lost delivery, identity isolation, and stale acknowledgement handling with temporary stores. Leave process termination and command permissions unchanged.

**December 21 results.** Signed history policy now drives the pinned offline reader test. Twelve competing admissions produced a single job. Twelve simultaneous polls produced one lease. Cancellation and completion produced one terminal transition. The owner retains all history unless explicitly configured. TestMeshModelRetry reproduced two stale admissions, then passed three times with two separate clients. TestModelProgressRecovery caught a Cancel selection surviving an attempt change and passed after binding the command to the displayed attempt. The [journal](../../journal/2026-12-21.md) distinguishes the six successful constrained recovery answers from the separate decision retry. Keep the physical alternate delivery requirement and remaining acceptance checks open.

### Stage 0.8 · Linux ARM64 release qualification

The first 0.2.24 attempt stopped before promotion. Under QEMU the saved gallery frame showed the second row selected. For the roadmap build governance and Stage 0.8 delivery check, observe the toolbar before sending a single Down press and observe the first tile before launching. Preserve the required Merge move and saved-state checks on both Linux architectures. This changes only the isolated artifact driver.

### Stage 0.5–0.6 · Dispatch during queue changes

Phase 13 ordering and recovery. Exercise a cancellation and an arrival between two bounded reads of the same runnable queue. Preserve existing ownership, pool order, stable job IDs and single-slot dispatch. No live job changes. Verify the SQLite boundary and the multi-pool routed fixture with race detection, then the normal build.

TestRunnableQueueChanges reproduced a skipped row after cancellation and a repeated row after two arrivals. Paging now resumes after the observed ownership class, pool priority and job ID. The same test confirms the transition from local ownership to queued work. Three shuffled race runs passed, including the two-relay backlog fixture, cancellation, role changes and model recovery. Each backlog run completed 20 eligible jobs in order with 17 incompatible jobs left queued. The next pass starts from the highest priority again.

### Stage 0.8 · Rendered input during ARM64 qualification

The first 0.2.27 qualification captured toolbar focus after the single fixed-duration Down press, with 672 matching toolbar pixels and no first-tile outline. Preserve one key press and the Merge save requirement. Release the key on observed focus or timeout, then verify focus again after release. Keep the driver on the canonical build path.

### Stage 0.7–0.8 · Published 0.2.27

[Delivery and reference checks](../../journal/2026-12-21.md#0227--release-and-live-decision-generation-inventory) passed at 3ae1812, including the ARM64 retry, Pixel package, trashcan0 and five authenticated package downloads. The 31 isolated release tests passed under race detection. The attached Linux GUI refreshed all four decision rows after the worker upgrade. The Pixel required biometric unlock for live data. cj-chromebase was offline, so the earlier two-bridge Files result remains separate from outstanding physical in-flight queue failover. Keep stages 1–6 paused.

### Stage 0.7a and 0.7d · Worker denial contract

Roadmap Phase 10 API and authorization. Compare every worker operation with the locked-key handler and each device-bound session operation with missing credentials, a revoked device and signed pause on the isolated pinned worker. Verify that participation remains available for recovery. Preserve production authorization and wire behavior. Correct the reference and add executable coverage to the existing fixture.

The paused worker returned 423 on every ordinary authenticated route. For Stage 0.7 diagnostic clarity, distinguish this from a malformed reply in the shared JSON client. The worker also uses 423 when it cannot verify participation. Preserve that uncertainty, avoid login or transport retry and keep the distinction from revoked authority. Verify with a real Inventory call during the fixture pause and the normal release pipeline.

[Worker contract results](../../journal/2026-12-21.md#stage-07a-and-07d--pinned-worker-errors) cover 44 operations with locked keys and 33 with a device-bound session. The client test reproduced an ambiguous pause and now verifies recovery guidance without revocation or transport retry. The common denial cases passed twice under race detection. Operation-specific failures beyond these four responses and live alternate queue recovery remain outside this result.

### Stage 0.1 and 0.7–0.8 · 0.2.28

[Published evidence and Pixel CPU samples](../../journal/2026-12-21.md#0228--release-and-pixel-idle-observations) verify the worker error guidance in five artifacts at f896c41. Background CPU fell below one percent of one core during the short Home sample. Foreground cost remained material on both observed screens. Keep energy and discovery traffic attribution separate from process CPU. Authenticated phone inventory and the real alternate queue path remain open.

### December 22 · Stage 0.3–0.5 · Unresponsive first relay

Roadmap Phase 10 authenticated mesh. Exercise an approved next hop that accepts TCP and never finishes TLS while another eligible relay can reach the worker. Require the same search to reach the original pinned destination within the caller budget. Preserve the four-peer ceiling, caller cancellation, full single-route time and immutable operation identity. Test the protocol fixture under race detection and verify normal delivery.

[December 22 results](../../journal/2026-12-22.md) include live Pixel relay traffic during refresh, Linux and Android model agreement and isolated fallback with a silent preferred peer. TestMeshSilentNeighbor timed out before the correction and recovered twice in under 3.55 seconds afterward. Verification of a live queue operation changing bridges remains open. No change to later stage eligibility.

[0.2.29 delivery](../../journal/2026-12-22.md#0229-delivery) verified the published silent-peer fix on main at 126a179. The isolated same-read test passed again on the stamped source. Physical queue handoff and simultaneous model transfer recovery remain open.

### December 22 · Stage 0.6 · Interrupted client-owned confirmation

Roadmap Phase 13 arbitration and restart. With three disposable workers interrupt an executor between a client's reservations and durable ownership. Isolate one validator, restart the executor, restore the validator and require one provider call for the agreed attempt. Verify matching terminal receipts, replay fencing and no permission inferred from absence. Keep worker ownership and the existing wire contract unchanged. Run focused and race checks followed by normal qualification.

### December 22 · Stage 0.1 and 0.5 · Saved address changes

The Phase 10 caller audit found that model and inference subscriptions retain the first worker address under a user and fingerprint key. Exercise an authenticated address change for the same worker while the previous listener is still available. Require a fresh pinned read from the new address on reconciliation, keep unchanged subscriptions and stop both watches on shutdown. Include in the current recovery qualification.

### December 22 · Recovery results

Two shuffled race rounds passed for each of the [restart and address checks](../../internal/app/inference_recovery_test.go). A missing validator prevented execution. Once reachable, matching reservations and ownership receipts yielded a single invocation under the original attempt, including when a peer needed the packet. Conflicting attempts yielded none. Delayed withdrawal replay passed two race rounds. With the old listener still answering and the worker key unchanged, the replacement supplied busy and idle updates in both runs. This checks the inference stream. Both streams share cancellation, but the test did not measure a separate model inventory update.

### December 22 · Stage 0.6–0.8 · 0.2.30

[Delivery evidence](../../journal/2026-12-22.md#0230-delivery) covers main at 70a5e38, five packages, the manifest, trashcan0, Pixel 4a and 20 stamped race checks. The updated queue article passed both installed-model choices before stamping. Preserve the distinction between simulated interruption and physical failover. cj-chromebase was offline. The live alternate queue path, model transfer restart with two observers and remaining service matrix checks keep 0.8 open.

### Stage 0.4–0.5 · Idle model streams and restart

Phase 10 revocation and Phase 12 progress. On disposable workers verify that both pinned subscriptions detach on membership withdrawal and worker pause without a status change. Check that idle authorization polling emits no hints. Exercise independent console watches across a stalled registry transfer, worker restart and retry without manual status injection. Retain current wire formats and direct LAN restrictions for model bytes.

Apply the same pause and worker identity checks to existing workspace and generation preview connections. Verify closure while idle, keep explicit workspace denial distinct from temporary worker unavailability and retain normal preview delivery and workspace reconnect behavior.

### December 22 · Stage 0.4, 0.5 and 0.7a · Stream withdrawal

Blocking the member and pausing the worker both left the original model and inference watches open after four seconds of silence. An independent routed workspace watch also timed out during a pause. With shared checks, TestMeshPolicyRecovery, TestMeshIdlePause, TestIdleWorkerLock and TestMeshPrivateStreamPause passed. Normal preview, workspace restart and terminal grant withdrawal passed under race detection. The [model plan](2026-12-18-10-41-36_cluster-model-distribution.md#december-22--check-d--automatic-observer-recovery) records the two automatic observers. The OpenAPI operation lists now match 29 user and 27 peer cases. Top-level request and reply field names match the Go envelope. Nested payload semantics require separate checks.

### December 22 · Stage 0.4–0.8 · Published 0.2.31

[Qualification](../../journal/2026-12-22.md#0231-qualification) records 38 stamped race checks, automatic two-console recovery, eight-reader terminal delivery after primary lock, physical Pixel installation, worker qualification and authenticated package read-back at 67041c7. The phone's previous Projects observation was local-only and cj-chromebase remained offline. Retain the live queue handoff, worker endpoint change, per-GUI permissions and concurrent physical model restart checks.

### Stage 0.5 · Per-console permission changes

Phase 10 directory and Phase 13 replicated worker policy. Exercise two independently routed installations for one user. Check that demotion removes cached administrative controls, an explicit worker denial removes cached inventory, transfer progress and policy even after a cold read, and a later approved session can refresh. Exercise stale observations and distinguish actual denial from an unavailable route or expired login. Keep the worker pin and unrelated readers intact. Use disposable identities and databases.

Verify the same Phase 10 role change at the GUI boundary. Close obsolete worker settings, confirmation forms and worker interface selections when authority is withdrawn. Discard late replies, remove stale command addresses and preserve unrelated devices and ordinary refreshes. Exercise narrow and wide rendered projections and normal navigation.

### Stage 0.5 and 0.7 · Role refresh results

TestMeshPolicyRecovery first reproduced the old administrator credential and restored inventory and progress on both consoles after denial. Two shuffled race rounds then passed the expanded checks including delayed login, interruption, expiry, separate scopes and authorized readmission. TestClusterRoleWithdrawal exposed a policy page left open after demotion at 390 pixels. Rendering the updated projection at 390 and 1280 pixels now closes the stale policy, network editor and cost confirmation. The old action address no longer resolves and the delayed response cannot reopen the page. Test data and device identities were disposable. No production grant changed. These checks cover runtime and rendered layers separately.

### Stage 0.5 and 0.7 · Directory status and mixed versions

Phase 10 directory and Phase 13 inference. Verify that both embedded and attached Cluster Status distinguish explicit denial from missing observations and distinguish incompatible inference from worker connectivity. Keep the authenticated route and last contact separate from model availability. Reject unsupported status data before caching transfer progress or promoting peers. Preserve the previous local directory response for clients without the display capability. Verify denial, reapproval, incompatible and compatible reports, stale contact, retry and advisory text on narrow and desktop layouts. No new command or permission.

### Stage 0.4 · Bounded transit

Phase 10 and Phase 13 authenticated routing. Bound sustained forwarding per direction and reclaim quiet connections while retaining the five-minute absolute deadline, byte ceiling, concurrency limit and permission checks. Keep readers and writers coupled under backpressure. Test one-way progress, idle shutdown, cancellation of blocked writes, byte and pacing boundaries, replay cache saturation and recovery. Rerun subscriptions, model restart, routed pool and project recovery tests. Record limits as local relay behavior, separate from inference job timeouts.

### 0.2.32 · Permission and replica qualification

Full make verify passed. On the stamped source 43 race-tested cases passed across application, HTTP, domain and storage, plus eight GUI cases. Direct and routed fixture reads took 35 and 127 ms. The silent preferred relay case took 3.54 s. Two automated consoles observed transfer interruption in 10.05 s and cancellation in 28 ms. These are individual fixture observations.

Canonical build 214 qualified trashcan0 and the authorized Pixel 4a, including Projects. Authenticated main matched 031e55ee38e069df633f75f4319d8c3032eb5f90. All five downloads and packaged recovery guidance verified. The installed APK SHA-256 matched e9dc0ab43b9ac61fe81b16f37ff57486ae0698d2461c38f2f8bf54a4f06b4588. Steam Machine service active, second physical relay offline. No new physical queue, endpoint change, LAN return or model restart credit.

### Stage 0.4–0.7 · December 22 follow-up

TestMeshStreamLimits and TestMeshReplayCapacity verified independent idle and lifetime expiry, backpressure, rate, cancellation, malformed inputs, case-insensitive nonce identity and capacity. TestMeshRosterCompatibility reproduced an update to an unsupported peer, then observed zero updates until a compatible response and saved registration. Rendered Cluster Status separates direct, rediscovered LAN, alternate and relay paths from the worker's status version. Personal directory negotiation leaves legacy responses unchanged. TestTerminalPermissionRefresh covered changed permissions and commands in global and project views.

Deterministic handbook checks pass in both scopes. The installed model sometimes skips an article or misreads compatibility despite successful individual replays. Keep 0.7d open. See the December 22 journal and the migration baseline for the evidence limits. Physical and overlapping-network gates remain open.

Stage 0.1 and 0.7. On 0.2.32 the Pixel used 19.59 foreground and 0.37 background CPU seconds over separate intervals of about 30 seconds. App UID byte counters did not increase. See the [sample scope and accounting limits](../../journal/2026-12-22.md#0232--pixel-foreground-and-home). Authenticated idle and battery checks remain open.

### Stage 0.1–0.3 · Hostname recovery and measured refresh

Phase 10 and Phase 13. Count client dials, authenticated inventory and status traffic, and quiet watch bytes for identical direct and GUI-relayed fixture reads. Keep transport overhead and physical power observations separate. Reproduce a saved worker moving subnets when multicast cannot supply a new port. After the explicit endpoints and stable port fail, try the saved host label through configured DNS, including MagicDNS where enabled, on worker port 44571. Bound candidate count and time. A DNS answer must never trigger enrollment, a replacement-key dialog, or a login to a different pin. Preserve direct explicit credentials, existing membership and ordinary mesh fallback. Bind a saved address change to the original registration, current active worker, authenticated user, cluster and pin. Check conflicting endpoints, old replies, mismatched pins, unavailable resolvers, successful migration and direct reuse with no second lookup. Record limitations and rollback.

Stage 0.7 logging follow-up. A deliberate wrong-key test exposed a peer address in the standard HTTP server's handshake diagnostic. Replace raw transport output with a fixed structured event for both listeners, test a synthetic sensitive diagnostic and rerun the handshake case.

### 0.2.33 qualification

Full verification, worker, Pixel build 215, five downloads, paired manifest and authenticated main passed on canonical retry at 94823c2. [Release details](../../journal/2026-12-22.md#0233--release-verification-and-current-limits) include fixture timings, the first virtual display failure, physical scope and separate installed-model retry. Retain the physical and agent reliability gates.

### December 22 · Stage 0.1–0.3 recovery and traffic checks

TestMeshRefreshCost sampled direct and GUI-routed pinned sessions twice. Login and first inventory took 36.02–36.37 ms direct and 117.23–117.79 ms routed, with three inner dials each. Warm inventory plus status used two more dials and 12,361–12,364 inner bytes. One subscription dial carried no further inner bytes over 2.5 seconds after its initial signal. These figures exclude outer transport, search and failed direct paths. Longer physical measurements remain open.

TestMeshWorkerNameRecovery and TestMeshNameFallback exercised a wrong key followed by the correct key, a missed lookup and a successful GUI path. The database rejected old, conflicting and unapproved moves. TestSavedNetwork and TestWorkerAnswer checked overlapping synthetic interfaces and SRV replies. See [the verification record](../../journal/2026-12-22.md#saved-address-recovery-and-discovery). No live endpoint migration or two-bridge queue result is claimed.

The [caller inventory](../../docs/cluster-overlay.md#which-connection-a-request-uses) covers configured endpoints, trust probes and enrollment exceptions, saved-name and platform discovery, workspace and peer caches, inventory and planning, WebSocket upgrades, delivery and direct model sources. Android saved lookup uses foreground Wi-Fi generation checks. The global receipt path forwards to a session writer. Project chat and hash changes use their respective owners. The two-request cost sample excludes the full polling cycle.

Stage 0.7a and 0.7d now have [automated component and inference field checks](../../journal/2026-12-22.md#stage-07a-and-07d--api-field-coverage). Provider enrollment and Git project fields were missing in OpenAPI. These are field-name checks, with separate pinned sample tests and operation comparisons.

[0.2.34 delivery](../../journal/2026-12-22.md#0234--delivery-and-recovery-evidence) verified main, the worker, Pixel installation and 97 stamped tests. Direct phone connections failed on Azula while the transit listener was reachable. The stamped model skipped the article. Physical recovery and reliable model selection remain open.

### December 22 · Stages 0.1–0.4, GUI recovery and route observations

Phase 10 identity and Phase 13 discovery and routing. Measure complete cold and warm inventory cycles, then move a listener behind an authorized GUI with multicast unavailable. Preserve the local endpoint rule and the original caller. Use negotiated, nonce-bound neighbor acknowledgements to report current route role, path, sequence, expiry and cost. Reject stale, inconsistent and looping reports before they influence the bounded local cache. Never expand membership or change grants based on reports. Preserve legacy framing. Verify mixed peers, partitions, expiry, contention and alternate selection with isolated fixtures.

Stage 0.5–0.6 service checks under Phase 13. Exercise two routed clients, one an administrator and one an approved member. For each of the four inference pools, distinguish a decision grant from a text grant, admit one permitted job, verify caller and receipt visibility, withdraw the grant and retry. Check priority during continued arrivals under the documented strict ordering. Use a synthetic provider and disposable policy only.

### December 22 · Refresh, relay and queue evidence

Two final targeted race rounds covered cold and warm full inventory cycles, one-hop and two-hop reports, silent preferred neighbor, bounded search, conflicting sequences, expiry and withdrawal. A stopped worker failed contact, restarted on a different loopback port and was found by its authorized GUI using the injected name answer. Only the GUI changed its saved endpoint. See [the measurements](../../journal/2026-12-22.md#relay-reports-and-queue-grants). Real subnet changes and client failover with two physical relays remain pending.

The four default pools permitted one user's text submissions only under the corresponding service grants. An independent administrator could not read the member's task. A disabled grant prevented selection while another user's lower-priority work proceeded. Restoring access resumed the same job. The finite test verifies priority and same-pool ordering. It gives no guarantee of bounded delay under a continuous higher-priority workload.

### December 22 · Stage 0.6 independent owner and voter interruption

Exercise a synthetic provider on a third worker. Disconnect the remote worker owner or a required client-job voter after the provider receives the request. Require the undelivered result to survive scheduler reconstruction, reconnect the lost identity on a changed port and compare all receipts and the provider count. Keep physical alternate-path delivery separate.

Both TestInferenceReceiptPartition cases passed twice under race detection. The worker owner and the required voter each held the original grant when disconnected. The isolated executor retained one sealed reply across scheduler reconstruction. Reconnecting the same peer on another loopback port let all three workers converge with one provider start and one delivery acknowledgement per job. The test supplies the new endpoint directly. Physical discovery and handoff are still open.

0.2.35 (ce76946) passed make verify before stamping, 88 stamped race cases and 29 rendered cases. The canonical build verified five downloads and the manifest. Pixel 4a code 217 and trashcan0 qualification passed. The installed qwen3.5:4b read nodes/troubleshooting and selected the expected route recovery in 67.56 seconds. Retain the previous misses when assessing reliability. The second bridge remained offline.

### December 22 · Stage 0.6 and 0.7 · Cancellation and late results

TestInferenceStopWithoutExecutor and TestInferenceExpandedReceipt passed twice with race detection after correcting the read projection and terminal receipt import. A queued Stop applies consistently across task, job-state and result. An expanded roster accepts the original sealed result once and acknowledges an identical replay. A rejected receipt leaves no runnable row. A physical executor reboot and alternate-bridge completion remain open.

Stage 0.7d. An additional installed-model run read all six requested articles. Compatibility, lost reply, failed runner, unauthorized install and retirement passed. Offline owner failed. After revising queues/recovery, the same model passed offline owner and lost reply twice each. This is limited evidence using synthetic questions. Verify packaging on the next build.

### Stage 0.7a and 0.7d · Wire examples

Check the guide’s synthetic discovery record, request, route acknowledgement, lost response, resume, cancellation and rejected input against the production packet parser, admission and replay checks, route report reader and bounded HTTP decoder. Distinguish placeholder identities from authenticated runtime examples. Keep test data out of live services.

TestDocumentedDiscovery, TestMeshDocumentedFrames and TestDocumentedRecovery passed twice with race detection. The guide’s sample SRV packet resolved on the selected fixture network. The placeholder binding supplied no authentication. The request round-tripped, duplicate admission failed, the acknowledgement expired as specified and the bounded command decoder rejected a destination override. Login and real neighbor exchange remain separate checks. README now diagrams each path and explains the two voting rules. ROADMAP links the examples and distinguishes physical work.

### December 22 · Stage 0.6 · Outstanding receipts after process loss

ROADMAP Phase 13 and daemon verification V08. Extend the three-worker partition fixture to run the executor in its own process with its saved installation key and queue. Exit after the durable result without cleanup while the owner or a voter is absent. Reopen the same store, restore the roster without a fresh enrollment and deliver to the changed endpoint. Require one provider invocation, identical receipts and an empty delivery queue after a second restart. Use disposable workers only.

### Stage 0.7–0.8 · 0.2.36 delivery

[Delivery, installation, topology controls and package checks](../../journal/2026-12-22.md#0236-delivery-and-compatibility) passed. [Eight of nine optional replay scenarios](../../journal/2026-12-22.md#stage-07-handbook-replay-on-0236) passed, including the previously intermittent offline-owner case. The separate missing-route recovery sample skipped the article. Keep that limitation visible. The Chromebase was offline. No two-bridge queue test or production retirement occurred.

Extend the subprocess check to abrupt loss while the provider is blocked before its answer. Recovery must return an indeterminate restart receipt, never a successful answer or automatic replacement attempt.

- [x] [V08 fixture](../../journal/2026-12-22.md#v08--executor-process-loss) recovered a sealed result across owner or voter loss and an indeterminate receipt after a process died during dispatch. All replicas matched and the provider started once. Physical alternate delivery and the retirement boundary remain open.

### Stage 0.5 and 0.7 · Mobile pause and resume

Follow the daemon M8 foreground observer check. Separate a paused display from an offline or denied worker. Stop periodic personal peer reads and subscriptions, preserve the last confirmed observation and recheck current policy and paths on resume. Do not change worker or Linux relay lifetimes. Test a real pinned watch with a disposable peer, rapid Activity changes and shutdown, then record physical coverage separately.

[Foreground verification](../../journal/2026-12-22.md#m8-and-stage-05--foreground-observer-checks) passed cancellation and fresh status checks in the packaged runtime fixture. A suspended screen is separate from policy denial. The Android article now explains how to confirm a receipt after returning.

Stage 0.1. [Three same-probe comparisons](../../journal/2026-12-22.md#m0-and-v02--repeat-comparisons) stayed inside the 0.1.181 investigation threshold. Retain direct and relayed code. The route tests cover local fixtures. The outstanding LAN cost and live endpoint comparison still require hardware.

[0.2.37](../../journal/2026-12-22.md#0237-delivery-and-activity-recovery) passed publication, Pixel installation and recovery of the same Activity after Home. Foreground CPU remains high on the protected screen. This exercise did not include live authorized subscriptions. Keep the 0.8 gate open and stages 1–6 paused.

### December 22 · Stage 0.7d repeated missing-route question

[Three 0.2.37 attempts](../../journal/2026-12-22.md#stage-07d-missing-route-replay-on-0237) selected nodes/troubleshooting and answered UNKNOWN. Check the full set after stamping and verify the updated networking/interfaces text in every qualified build. Keep prior misses visible.

[Preflight after 0.2.37](../../journal/2026-12-22.md#stage-08-preflight-after-0237) confirmed mixed versions on the four running Linux services. Steam Machine accepted transit with the owner locked. Only that bridge answered the Pixel’s direct controls. Keep the authenticated and alternate-route gates open.

### December 22 · Stage 0.7 and 0.8 · Pixel startup cost

Measure display CPU with a native identity prompt pending and on Home. Check the M8 lifecycle change against the same phone and task. Keep these measurements separate from unlocked traffic and physical failover.

### December 22 · Stage 0.7d · Procedure retrieval

After the 0.2.38 model missed two route lookups and chose installation without authority, make handbook retrieval explicit in the shared tool declarations and separate prerequisites from installation steps in the setup article. Preserve priming, the production tool set, legacy behavior and all access checks. Measure the same ten questions without adding paths to the questions or forcing a tool. Distinguish missing responses from missing tool calls without logging outputs.

[Working-tree model trials](../../journal/2026-12-22.md#stage-07d--handbook-retrieval-and-typed-questions) retrieved both route articles. The final pass exercised all ten questions. Nine passed, including typed choice preparation and refusal of unauthorized installation. The compatibility question failed after reading the correct article. Record packaged evidence separately.

[0.2.39 delivery](../../journal/2026-12-22.md#0239-delivery-and-linux-gui-reattachment) and [installed model results](../../journal/2026-12-22.md#stamped-0239-handbook-replay) verified the packaged handbook and all seven recovery choices. The typed schema rejected an invalid decision. The optional replay remains inconsistent. Physical queue recovery through the alternate bridge, changed endpoint and simultaneous transfer observation remain open.

### Stage 0.7 and 0.8 · Foreground energy

Recheck visible idle cost and display responsiveness after the Android pacing change in M8. Keep network measurements distinct from CPU. A locked Projects screen cannot establish connected multi-worker cost.

### Stage 0.2, 0.4 and 0.7a · Single-rule changes and worker help

Phase 10 and V05. Exercise the real Linux command dispatch in a disposable policy database. A grant must keep existing active transit, exclude disabled grants and never grant transit implicitly. Revocation must remove only the specified rule and its forwarding permission. Disable must stop both listeners. Reject stale GUI saves after CLI changes. Verify administration help before config or database access. Check status and recovery documentation against the canonical candidate.

[0.2.40 baseline](../../journal/2026-12-22.md#stage-07a--linux-listener-and-command-review) reproduced transit loss and unintended reactivation in an isolated stopped database. No permissions on a live installation were changed. [Pixel timing](../../journal/2026-12-22.md#pixel-frame-and-listener-controls) covers locked Projects and the gallery only. The authenticated idle case remains open.

### Stage 0.2 and 0.3 · Receive interface on overlapping networks

Phase 10 and the README's selected network rule require the Go DNS-SD browser and saved-name resolver to check incoming interface evidence before accepting candidates. Exercise equal source prefixes on different adapters, missing metadata, real loopback packet information, expiry, cancellation and saved network ambiguity. Preserve the separate pinned authentication requirement. Distinguish cross-compilation from native tests.

### Stage 0.7a and 0.7d · Reference and installed-model audit

The [five reference rows](../../docs/verification/current-plans-2026-12-19.md#stage-07a-reference-review-through-0241) record the 0.2.41 baseline and outstanding physical limits. The [installed replay](../../journal/2026-12-22.md#stage-07d--installed-replay-on-0241) failed one missing-route lookup despite passing the separate mesh onboarding question. Retain the failure and leave the wider usability and physical gates open.

### Stage 0.1–0.8 · 0.2.42 checkpoint

[Published results and device controls](../../journal/2026-12-22.md#0242-delivery-and-physical-controls) cover the 137 race and 47 rendered cases. [Repeated refresh and heap measurements](../../journal/2026-12-22.md#stage-01-and-04--resource-comparison) retained direct timing as an investigation item. [Packaged withdrawal and OS credential checks](../../journal/2026-12-22.md#v01-and-v11--signed-linux-recovery-on-0242) passed in isolation. The physical phone exercised foreground search and shutdown with no direct worker path. The second desktop was offline and the personal session locked. Remaining physical gate rows and later-stage dependencies are unchanged.

### Stage 0.7d · Project handbook replay

Exercise the same seven synthetic recovery questions with a valid disposable project address and project session facts. Keep global results distinct. Verify article selection before offering the unchanged two choices. Only the handbook tool may run. No real project, chat data or action is required. Record installed-model misses separately from deterministic verification.

The [stage audit](../../docs/verification/current-plans-2026-12-19.md#stage-0-audit-through-0252) separates the 0.2.52 regression selection from physical acceptance.

The [two-scope replay](../../journal/2026-12-22.md#stage-07d--two-scope-installed-model-replay) passed 15 of 17 cases. Missing route failed in both scopes. Keep 0.7d open.

### Stage 0.7d · Article-first route diagnosis

The same missing-route question ended without the required article in both scopes. The common prompt contains the requested conclusion alongside an example tool call. Keep evidence rules in the article, name the relevant operation in the prompt and require retrieval before interpreting a reachability check. Preserve ordinary tools, scope, permissions and the original test questions. Check the installed model across both scopes and compare against the 15 of 17 baseline. Do not infer production reliability from a single successful run.

### Stage 0.5–0.6 · Delayed planning receipts

ROADMAP Phases 10 and 13. A second replica can return a matching global transcript after the first acknowledgment removed the local entry. Reproduce a delayed received marker and completion against a newer outbox row. Preserve command ordering, user isolation, outstanding legacy rows and duplicate request deduplication through empty queues and restart. Reconcile against the current owner and retain newer pending turns.

- [x] Verify [delayed acknowledgments](../../journal/2026-12-22.md#stage-06--delayed-global-receipts) on direct and routed replicas, including an initially empty outbox and a legacy first acknowledgment. Keep the physical in-flight check open.

### Stage 0.6 · Deferred result confirmation

Test a late acknowledgment carrying a mismatched claim while an inactive replica becomes eligible for catch-up. A rejected update must leave the deferred result and ownership check intact. Verify valid completed claims and duplicate completion after restart in isolated stores. Do not change a production roster.

- [x] Verify [stale claim rollback, duplicate confirmation and offline restoration](../../journal/2026-12-22.md#stage-06--deferred-delivery-and-offline-restore) using temporary databases.

[The wording experiment](../../journal/2026-12-22.md#stage-07d--rejected-article-first-wording) scored 11 of 17. The proposed wording was reverted. The earlier 15 of 17 result remains the comparison for the unchanged instructions.

[0.2.45 delivery](../../journal/2026-12-22.md#0245-delivery-and-delayed-receipt-recovery) passed with 148 stamped race checks and 48 GUI checks. The physical alternate-route and connected phone gates remain open.

### Stage 0.4 · Pending relay acknowledgment

Use a private two-hop loopback connection to suspend the second acknowledgment while the first GUI loses its personal session. Require the first relay to recheck its current key and access before returning any acknowledgment, route metadata or data stream. Preserve normal supervised transit during personal lock when the device has an independent grant. Verify the unchanged direct path and an approved retry.

- [x] Verify [pending withdrawal and approved retry](../../journal/2026-12-22.md#stage-04--withdrawal-before-acknowledgment) on private loopback. The 12-trial timing comparison used the same direct and routed workload as the earlier check.
- [x] Repeat pending withdrawal and two-console transfer checks on the [0.2.46 release stamp](../../journal/2026-12-22.md#0246-delivery-and-relay-recheck). Physical in-flight failover remains open under Stage 0.8.

### Stage 0.2 · Scoped discovery on Linux

- [x] Verify [route withdrawal, automatic return and separate PTR and SRV publication](../../journal/2026-12-22.md#phase-10--bootstrap-and-dns-on-two-linux-networks) in two guest networks. Keep physical endpoint changes and mobile network transitions pending.

### Stage 0.7d · Release replay

- [x] [0.2.46 passed all 17 cases](../../journal/2026-12-22.md#stage-07d--complete-handbook-replay-on-0246) including both formerly missed route reads. This closes the bounded handbook exercise. Preserve the earlier failures when assessing reliability. Stage 0.7 and 0.8 remain open for rendered and physical evidence.

### Stage 0.8 · 0.2.47 qualification

[Verified delivery, gateway reachability and release regression results](../../journal/2026-12-22.md#0247-delivery-and-display-recovery). Only Steam Machine was reachable as a bridge. No two-bridge service, live cancellation or model restart claim.

### Stage 0.5 · Workspace subscriptions

[Two shuffled runs](../../journal/2026-12-22.md#phase-11c-and-stage-05--shared-workspace-watches) exercised alternate relay recovery with eight readers, a blocked consumer, terminal withdrawal alongside authorized Files, worker restart and release of the final subscription. See [the negotiated watch fields](../../docs/api.md) for the reset and denial behavior. The [0.2.48 phone checks](../../journal/2026-12-22.md#0248-delivery-and-worker-task-evidence) cover the earlier task timing delivery. Live failover remains open.

### Stage 0.1 and M0 · Direct read timing investigation

A quiet twelve-trial loopback comparison crossed the direct-read investigation threshold. Expand the sample. Alternate a direct pinned worker client and the saved address resolver on the same listener. Require a matching identity, one challenge, one authentication and one identity read. Report aggregate timings only. Preserve the historical numbers and keep real LAN comparisons separate.

[Observed timing](../../journal/2026-12-22.md#stage-01--direct-read-investigation-on-0249) remained above threshold for the original direct test. Both starting orders over 48 three-worker fixtures showed a slower first read. The paired median differed by six microseconds. Retain the existing paths and keep first-read variability and physical comparisons open.

[0.2.50 qualification](../../journal/2026-12-22.md#0250-delivery-and-changed-terminal-targets) verified release delivery, updated approval controls, reader and owner backup checks, active lease fencing and the direct read comparison fixture. Physical checks still require the separate approved bridge and an unlocked phone. The Stage 0.8 gate remains open.

### Stage 0.5 and 0.6 · Workspace subscription size

Check the 16-reader limit with deep directories and reconnect cursors in Phase 11c. Reproduce the existing 8 KiB boundary on a pinned connection. Keep a finite selection size, negotiate any increase with the worker and preserve healthy subscriptions when another view exceeds the legacy or current limit. Verify legacy behavior, byte accounting and normal withdrawal.

[Isolated verification](../../journal/2026-12-22.md#stage-05-and-06--process-loss-and-deep-directory-watches) covers concurrent progress across abrupt worker process termination and the deep selection regression on a pinned worker. Physical recovery and Stage 0.8 remain open.

[0.2.51 delivery](../../journal/2026-12-22.md#0251-delivery-and-watch-limits) and the [release stamp](../../journal/2026-12-22.md#0251-release-stamp) verified the negotiated watch limit and independent console recovery. The authorized second bridge was offline and the phone was at the biometric prompt. Keep all physical acceptance gates open.

[0.2.52 delivery](../../journal/2026-12-22.md#0252-delivery-and-task-controls) and [post-release checks](../../journal/2026-12-22.md#0252-release-stamp) include 172 race tests and 50 GUI checks. Only Steam Machine was reachable as a physical bridge. Keep the Stage 0.8 gate open.

### Stage 0.4–0.5 · Delayed observations after readmission

Extend TestMeshPolicyRecovery to both independent readers after withdrawal and a new approved sync. Deliver old inventory, progress and transport errors after the new read, including an older authorization with a higher transfer revision. Keep observations isolated by user and worker. Require fresh memory and durable projections, preserve unrelated worker traffic and avoid treating transient contact loss as withdrawal.

### Stage 0.7 · CL-02 route and sign-in latency

Show the count of reported relays on the authenticated sign-in and elapsed sign-in milliseconds for its successful path. Keep the last inventory contact age distinct. Omit names, addresses and private topology. Hide metrics after denial or pause. Negotiate private attached-client fields independently of worker-status-v1. Verify direct, one and two relays, unavailable reports, mixed clients and rendered layouts.

The [two-console readmission regression](../../journal/2026-12-22.md#stage-04-and-05--readmission-on-two-consoles) and [direct, routed and rendered checks](../../journal/2026-12-22.md#stage-07--worker-sign-in-observations) passed in fixtures. Repeat on hardware with the same job and worker during handoff. No change to the Stage 0.8 dependency.

### Stage 0.7 · Empty, locked and unavailable directories

[0.2.53 qualification](../../journal/2026-12-22.md#0253-delivery-and-pixel-table-navigation) reproduced the locked directory message on the authorized phone. Distinguish an empty authorized directory from missing identity, read failure and retained observations. Reject a directory read spanning an identity change. Verify the header and Cluster Devices guidance at both widths and repeat the locked Pixel check. These read-only states introduce no new action.

The [directory state tests](../../journal/2026-12-22.md#stage-07--directory-states-after-0253) cover an identity change during the query and a display with no personal access. Physical signed-out rendering and authenticated recovery are separate checks.

[0.2.54 delivery](../../journal/2026-12-22.md#0254-delivery-and-locked-directory) confirmed both locked messages on Pixel and 53 GUI checks. Only the primary physical bridge answered. Keep Stage 0.8 and the service matrix open.

[0.2.55 physical checks](../../journal/2026-12-22.md#0255-delivery-and-four-personal-displays) verified installation and the separate network control. The Pixel had no direct TCP path to any worker. Steam Machine was reachable and cj-chromebase remained offline. Do not count this as an authenticated request or alternate delivery.

### Stage 0.7d · Incompatible inference after the route column update

Repeat the failed compatibility case in each scope with the same model, article path, question, tool, schema and expected choice. Clarify the distinction between inventory contact and inference readiness in the article and measure the revised guidance with the same replay. Preserve failed attempts in the journal.

[Controlled compatibility replays](../../journal/2026-12-22.md#stage-07d--compatibility-choice-repeated) passed three of six on the release and five of six on the candidate. All twelve looked up the expected article. A correct lookup still permits an incorrect conclusion. Keep this limitation distinct from live service readiness.

The [0.2.56 delivery](../../journal/2026-12-22.md#0256-delivery-and-terminal-handoff) verified both Linux clipboard paths, the Pixel installation and the worker reachability control. Keep Stage 0.8 open for a live in-flight job and the remaining hardware rows.

[0.2.56 installed model](../../journal/2026-12-22.md#0256--model-replay-and-mixed-linux-clients) passed mesh onboarding and the global compatibility choice. The project compatibility choice failed despite a correct read. Keep the optional replay limitation visible.

[0.2.57 qualification](../../journal/2026-12-22.md#0257-delivery-and-registration-recovery) passed 91 targeted checks. Both process observers saw interruption, resumed progress and cancellation. Physical Stage 0.8 remains open with one reachable bridge and the Pixel awaiting biometric approval.

### Stage 0.5 and 0.8 · Second bridge on build 240

[0.2.58 delivery and second bridge](../../journal/2026-12-22.md#0258-delivery-and-second-bridge) verified both relay listeners from the Pixel in separate TCP probes and direct failure to all three workers. cj-chromebase went offline before numeric worker reachability was established. Require a sustained second route and an unlocked phone for the in-flight receipt, return to LAN, endpoint movement and cancellation checks. Do not advance the gate on the TCP probes.

### December 24 · Stage 0.3–0.8 on build 240

[Physical Chat Pool handoff](../../journal/2026-12-24.md#physical-chat-handoff-and-cancellation) passed after renewing expired route hints with unchanged scope. Observed the new reply through cj-chromebase and Stop through Steam Machine, each during the opposite outage. Three replicas agreed. Independent provider count, changed worker endpoint and the remaining service and topology checks are open. [Return to LAN](../../journal/2026-12-24.md#partial-availability-and-return-to-lan) verified direct login to trashcan0 while both R720s were unreachable. Keep Stage 0.8 open.

[Partial Projects timings](../../journal/2026-12-24.md#partial-projects-timing-on-the-pixel) compared three settled LAN and three routed refreshes with the same two unreachable workers. Keep the full healthy topology comparison separate.

[0.2.59 delivery](../../journal/2026-12-24.md#0259-delivery-and-packaged-terminal) verified both returning R720s, all three final receipt types and all published artifacts. Each bridge reached all three workers again. This does not establish changed-endpoint recovery.

[Three-worker LAN return](../../journal/2026-12-24.md#three-worker-lan-return) passed with both R720s online. The Pixel showed three direct workers and zero relays, then three mesh routes after returning to Azula. A changed worker endpoint remains unobserved.

### Stage 0.1–0.8 · December 24 verification

[0.2.60 release checks](../../journal/2026-12-24.md#0260-release-checks) cover isolated direct and mesh costs, endpoint changes, permission withdrawal, eight terminal observers, transfer restart, queue receipts, contract tests and both handbook scopes. [Role changes during review](../../journal/2026-12-24.md#permission-changes-during-draft-review) extend Stage 0.5 to an unchanged cached file on existing sessions. Require the remaining hardware observations before closing 0.8.

[0.2.61 and bridge idle controls](../../journal/2026-12-24.md#0261-delivery-and-bridge-baseline) establish disconnected costs only. [Routed recovery and receipt checks](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) extend the Stage 0.5 administration and Stage 0.7 API rows with a disposable restored owner. No live policy changed.

[Full optional 0.2.61 replay](../../journal/2026-12-24.md#stage-07d-full-installed-replay-on-0261) recorded 13 passes and four failures. The deterministic handbook tools and access checks passed. The model missed a mesh lookup, typed questions and two recovery choices. Retain these limitations independently of the physical gate.

[Repeated optional cases](../../journal/2026-12-24.md#repeated-optional-cases-on-0261) passed five of six. The compatibility miss changed scope. The [24-run cost comparison](../../journal/2026-12-24.md#stage-01-and-m0-observations-on-0261) left routed first contact above the investigation threshold. Trace it independently of the direct authenticated read and the local display budget.

[0.2.62 delivery and first-contact profile](../../journal/2026-12-24.md#0262-delivery-and-first-contact-profile) directs the Phase 10 Stage 0.1 and 0.4 investigation. Limit interactive route reads to active pins and device-specific peer addresses. Verify withdrawal, retirement and identity isolation and repeat first-contact measurements before accepting the change. Keep both connection checks and the Stage 0.8 dependency.

[Interactive route cost](../../journal/2026-12-24.md#stage-01--interactive-route-cost) fell by 17.7 percent for routed first contact. Retain the narrower directory and repeat under real endpoint movement. [Rendered checks](../../journal/2026-12-24.md#m0-and-v21--device-table) cover the connection and capability distinction at two widths. The physical gate remains open.

[0.2.63 delivery](../../journal/2026-12-24.md#0263-delivery) qualified the route change. Continue Stage 0.4 with the [Linux terminal setup correction](../../journal/2026-12-24.md#phase-10--fresh-terminal-setup-failure). Use an isolated root and explicitly choose no ingress.

[0.2.64 delivery](../../journal/2026-12-24.md#0264-delivery-and-locked-linux-startup) checked locked, client-only startup. Stage 0.7 and ROADMAP Phase 10 require freshness throughout Cluster Status. The [mixed display](../../journal/2026-12-24.md#mixed-linux-display-and-route-qualification) showed aggregate hardware with Unknown contact. Mark saved contributions to CL-01 while preserving offline capacity and partial coverage. Keep later routing UI changes behind Stage 0.8.

[Hardware freshness checks](../../journal/2026-12-24.md#stage-07-and-v21--hardware-freshness) distinguish saved observations from current inventory without dropping offline capacity. [Capture checks](../../journal/2026-12-24.md#m0--worker-performance-and-diagnostic-capture) verified relay fallback. Physical services and endpoint recovery remain open.

### Stage 0.5 and 0.7 · Diagnostic targets and per-user measurements

Phase 11C and Cluster Status V21 require an authorized paired capture and stale-selection recovery. Test duplicate worker names, access changes after opening Performance, recording replacement, export file selection and mixed daemon versions. Keep the owner check and local fallback for a disconnected worker. Verify the per-user benchmark sample scope separately from lifetime usage.

For Stage 0.6 and daemon V04/V08, restore a deliberately withdrawn fixture worker from before the remaining executor commits a result. Interrupt return, move the survivor listener, reconcile by the original identities and reopen both the updated and superseded snapshots sequentially. Require a single provider call, no vote before recovery and rejection of a released generation. This checks maintenance recovery only, without restoring production or authorizing an arbitrary old owner database.

Stage 0.2–0.3 and Phase 10 discovery. Exercise the actual Linux IPv4 resolver over overlapping virtual links in private namespaces, with conflicting worker ports. Require an ambiguous saved address to fail before selection, independent selected-interface results, and automatic saved discovery after a link goes down. No host network changes. This qualifies transport candidates separately from authenticated admission.

- [x] Isolated [overlapping virtual networks](../../journal/2026-12-24.md#stage-02-and-03--live-sockets-on-overlapping-virtual-links), [withdrawn worker restart](../../journal/2026-12-24.md#v04-and-stage-06--restoring-a-withdrawn-voter) and [diagnostic authority and sample scope](../../journal/2026-12-24.md#stage-05-and-v21--diagnostic-targets-and-personal-sample-scope). [Packaged Linux](../../journal/2026-12-24.md#0265-delivery-and-packaged-cluster-status) showed the saved capacity warning. These checks do not close the physical gate.

Stage 0.7, V21 and CL-14.records. The 0.2.66 private display clipped the selected capture title and long NDJSON records at 390 pixels. Bound filenames and literal record lines to the available pane while preserving content, offsets, export identity, Back and keyboard focus. Verify narrow and wide rendered frames and an entry above the text widget scanner limit.

For Stage 0.1, 0.3 and 0.8 isolate three Linux network namespaces. Measure a pinned legacy direct read, interrupt the worker, reopen its actual database and identity on the stable port, then compare authenticated one-hop and direct reads before and after a client link change. Require a failed direct control, no route while the owner is down and the original user and device on both paths. Use synthetic membership and no real network interfaces.

- [x] Compare [authenticated direct and relay reads](../../journal/2026-12-24.md#stage-01-and-03--three-private-network-stacks) in separate Linux network namespaces across a changed worker port, loss during a subscription, restart and direct LAN return. The client had a seeded bridge address. Keep the physical gate open.
- [x] Check [record wrapping and cursor preservation](../../journal/2026-12-24.md#v21--capture-records-at-phone-width) at two widths. The [packaged capture and reattachment](../../journal/2026-12-24.md#0266-delivery-and-capture-across-display-replacement) exercised an isolated desktop, without a production worker.

For Stage 0.5 and 0.6 exercise the [terminal handoff](2026-11-25-13-35-07_chat-terminals.md) after both personal display replacement and relay loss with real shells in disposable fixtures. Compare approval, replay and conflicting decisions without executing any command on installed workers.

### Stage 0.1 and 0.4 · Connection costs on separate Linux stacks

Compare kernel TCP active opens and incoming and outgoing segments around authenticated sign-in, the same pair of inventory and inference reads, and an idle watch on routed and direct paths. Use only counters inside the private client network namespace. Include time to detect worker interruption and keep the client-only measurement distinct from on-device resource use.

Stage 0.2 and 0.7 include the [worker identity review](2026-11-22-12-00-00_node-identity-and-rest.md). Test manual address changes and repeated probes for the same fingerprint alongside the discovered candidate lifetime checks.

[Measured TCP opens, segments, quiet watches and interruption](../../journal/2026-12-24.md#stage-01-and-04--tcp-activity-on-private-links) in the isolated client. The physical client and bridge measurements remain separate.

[Stage 0.2 and V21](../../journal/2026-12-24.md#stage-02-and-v21--lifetime-of-worker-trust) now reject an outdated claim action and a delayed replacement after access changes. [V10 and V20](../../journal/2026-12-24.md#v10-and-v20--terminal-approval-and-receipt-handoff) exercised real commands and replay on temporary workers. These cases do not replace Stage 0.8 hardware checks.

For Stage 0.2 and 0.5 check [independent worker confirmation](2026-11-22-12-00-00_node-identity-and-rest.md) through a GUI relay. Limit all authority changes to the synthetic cluster.

Stage 0.5 and 0.7, M0 and V21 · CL-06. Check that provider configuration in device details, command search and an already open form follows pause, access loss and recovery. Verify the narrow and wide inventory layouts without changing a live provider.

[Independent confirmation and attached claim results](../../journal/2026-12-24.md#independent-confirmation-and-attached-worker-review) cover changing administrator authority on isolated workers. No live replacement.

[Provider visibility](../../journal/2026-12-24.md#provider-visibility-and-usage) covers CL-06 cards and command withdrawal on two layouts. Physical port setup remains open.

Stage 0.5 and 0.7, M0 and V21 · Duplicate names. Under the Phase 10 directory acceptance row and CL-02 and CL-06, check a local console and a worker with matching hostnames and different pins. Require both usage reports, readable distinct device paths and safe re-resolution after removal. Preserve command ambiguity and the underlying identifiers.

[0.2.69 packaged comparison](../../journal/2026-12-24.md#0269-delivery-and-attached-comparison) verified refusal, retry and replacement with isolated Linux workers. The Pixel required biometric unlock after qualification.

[Duplicate-name fixtures](../../journal/2026-12-24.md#same-name-devices-and-usage) cover the directory, reports and command choices at both widths. Keep physical evidence separate.

Phase 10, Stage 0.5 and 0.7, V21 · CL-07 pause and rejoin. A navigation address currently calls the participation mutation and is reused for opposite operations. Verify stale choices, command search and explicit activation of the on-device toggle with a recording fixture. No physical participation changes.

Phase 10 and Stage 0.5 · CL-07. In a disposable routed console, delay local participation and alternate-address writes past an access withdrawal or another edit. Verify current authority, unchanged request context and persisted outcome, including the ability to pause while offline.

Stage 0.5, M0 and V21 · CL-07 registration and update. Exercise policy ordering, stale confirmation, registration reversal and drain requests through the authenticated GUI relay on isolated legacy and managed worker databases. Do not run an updater or edit live admission.

[Worker controls and delayed choices](../../journal/2026-12-24.md#worker-controls-and-delayed-choices) cover participation, alternate address, registration and update requests on disposable workers. Preserve live authorization and release checks separately.

[Bridge TCP timings](../../journal/2026-12-24.md#physical-bridge-tcp-timing) establish current worker reachability for both bridges. Occasional high latency on the Chromebase warrants a separate authenticated comparison.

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

Phase 10 Stage 0.5–0.7 and CL-09 · Packaged 0.2.74 returned from worker ordering to a cached revision zero prerequisite. Refresh loaded revision one. Revalidate pool policy on Back from Synchronization, preserving the selected worker and pool. Verify in both widths and the disposable packaged queue.

[Packaged ordering and hash queue](../../journal/2026-12-25.md#packaged-ordering-and-hash-queue) verified narrow details and exposed two return and list defects in the isolated 0.2.74 display. Require a packaged repeat.

[CL-12 model matrices](../../journal/2026-12-25.md#cl-12-model-matrices) covers cached access loss and matching names. [V09 observer tests](../../journal/2026-12-25.md#v09-transfer-observers) passed in isolation. Physical paired recovery remains open.

Phase 11C, Stage 0.4–0.7, M0 / V10 and V20 · PR-10. Compare a remembered command against the requesting controller and terminal in global and project chat. Check a pending decision after switching shell or device and entering the denial editor. Preserve the host’s independent rule check. Keep physical clipboard and approval across route changes pending.

[0.2.75 policy return](../../journal/2026-12-25.md#0275-delivery-and-policy-return) verified immediate revision refresh and complete task labels on the packaged Linux fixture.

[Terminal approval scope](../../journal/2026-12-25.md#pr-10-terminal-approval-scope) covers shell and controller changes and a second job on both replacement displays. Physical two-bridge chat controls remain pending.

Phase 11C and Stage 0.4–0.7 · M0 / V20 PR-19. Check the live chat terminal control buttons and deferred requests while a terminal screen is pending. Bind input, resize, history, takeover and end to the displayed shell in both chat scopes. Reject stale controls after handoff and ensure navigation cannot send keys. Exercise retained output and clipboard boundaries separately from physical testing.

[Terminal handoffs](../../journal/2026-12-25.md#pr-19-terminal-handoffs) passed with inert recorders in both chat scopes and the Projects terminal. Physical handoffs remain open.

### Stages 0.4–0.6 and Phase 13 · Multi-page recovery

Follow shared client reads in global_chunks.go and the two paths through maintenanceRecord in inference_maintenance.go. Check whether an interrupted read can join pages with different declared lengths or a different job. Require stable identifiers, revision where present, offsets and total through final decode. Exercise short, missing and changed pages in memory and rerun multi-worker restart, long transcript and upgrade tests. Preserve compatible framing, grant decisions, outstanding work and full valid history. Record the bounds of the checks in the local inventories, API reference and verification review.

### Stage 0.7b–d · Connected and incompatible

The 0.2.77 installed-model replay selected the wrong recovery choice in both scopes after reading the right article. Move the compatibility check next to the article summary. Explain what each label proves and the next operator action using the exact pair of visible labels. Preserve the replay questions, response schema, choices and acceptance checks. Repeat the two scopes and the route question with the same installed model. Record misses.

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

### Stage 0.7 · Policy typography and settings return

For M0 / V19–21 and Phase 10, trace both gear routes and the voice command directory on the Pixel. Correct ordinary word splitting observed on the 0.2.83 Cluster settings page. Preserve full public identifiers and the original confirmation target. Compare with rendered tests on narrow and wide layouts.

[0.2.83 delivery](../../journal/2026-12-25.md#0283-delivery) and [Pixel gear and search checks](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) passed the local routes. The split-word regression reproduced at two widths. Three race runs passed after the correction. CL-13 and SE-04 now have individual page records. Keep authenticated hardware checks separate.

For Stage 0.5, 0.7 and M0 / V21 also test delayed Cluster page option clicks after returning from a review and reusing its stack slot. Use inert callbacks only for the CL-08 warning and cancellation. Do not resume later stages or retire any installed identity.

[Cancelled Cluster controls](../../journal/2026-12-25.md#cancelled-cluster-controls) reproduced reuse of the prior review slot and passed three rendered race runs after binding the exact option. This covers local dismissal and replacement only.

[0.2.84 delivery](../../journal/2026-12-25.md#0284-delivery) verified the settings text, navigation and locked resume on the Pixel. Personal unlock and authenticated route checks remain separate.

For Stage 0.1–0.5 and Phase 10, follow the [dynamic port upgrade](../../journal/2026-12-25.md#dynamic-port-upgrade) with a delayed fixed-port login after the registration changes. Confirm that a rejected endpoint update cannot yield a usable client or a misleading saved path. Preserve explicit pause delivery, rejoin and transient roster lookups. Use the isolated three-network fixture before checking live hardware.

[Superseded fixed port](../../journal/2026-12-25.md#superseded-fixed-port) reproduced a login escaping a rejected registration update. Three private network runs now rejected the stale result and recovered through the relay and LAN. The [unlock checks](../../journal/2026-12-25.md#node-and-display-unlock) distinguish display lifecycle from physical authentication. Keep live endpoint migration open.

[0.2.85 delivery](../../journal/2026-12-25.md#0285-delivery) rechecked the isolated Wi-Fi topology and [worker records](../../journal/2026-12-25.md#physical-receipt-continuity). The P40 lacks one historical Stop outside its original membership. The three workers agree on claims and output for all 157 jobs. Retain the independent provider count and moved physical endpoint checks.

### Phase 11C, Stage 0.1 and 0.5 · Project task review and retry

Trace Tasks through the owner reservation and artifact receipt. Exercise an uncertain run response and reopening the same task after cancellation. Keep a stable ID during retry, reject dismissed Run controls and changed definitions before admission, and preserve existing receipt lookup. Keep task review distinct from submission in the action catalog. Verify the rendered route at narrow and wide widths and use a private owner for the changed-file and interrupted response checks. Record compatibility with older peers.

Stage 0.1 · The [dial inventory](../../docs/cluster-overlay.md#connection-inventory-for-stage-01) traces global intake, project ownership, task execution and subscriptions. [Five independent virtual LAN controls](../../journal/2026-12-25.md#five-private-lan-controls) measured first read, restart, direct return and idle. [Task review](../../journal/2026-12-25.md#task-review-and-uncertain-responses) now preserves the same run across a response loss. Keep the live changed endpoint, sustained activity on both bridges and actual mobile lifecycle observations in the physical gate.

[0.2.86 delivery](../../journal/2026-12-25.md#0286-delivery) verified publication and unchanged historical receipts across a worker restart. Continue Stage 0.4–0.5 and Phase 11C with PR-16.attach. Check the rendered picker and delayed selection after a thread change, grant loss and page replacement. Keep the physical endpoint and active transfer checks separate.

[25 shuffled checks](../../journal/2026-12-25.md#shuffled-withdrawal-and-transfer-replay) passed under race detection. [Installed handbook replay](../../journal/2026-12-25.md#six-handbook-cases-on-the-0286-stamp) passed five of six. The missing onboarding call leaves an optional reliability gap. Keep the physical Stage 0.8 gate open.

Stage 0.3 and 0.6 · [Route expiry with queued jobs](../../journal/2026-12-25.md#route-expiry-with-queued-jobs) separates the route preference from the agreed job and roster on both peers. The expiry instant is injected. Physical routing and movement are separate checks.

[0.2.87 delivery](../../journal/2026-12-25.md#0287-delivery) and [packaged picker](../../journal/2026-12-25.md#packaged-picker-after-clearance-adjustment) verified PR-16.attach on an isolated Linux service at keyboard height. Live Android attachment and route-change evidence remain separate.

Stage 0.7, M0 V19–20 · [Packaged lock and command gestures](../../journal/2026-12-25.md#packaged-drag-and-voice-input) used a private Linux monitor. [Explicit Send and Steer](../../journal/2026-12-25.md#ag-03-staging-with-a-ready-model) and [Separate shell and chat drafts](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts) used synthetic stores at both widths. Android native editor handoff and live multi-console terminal behavior remain open.


### Stage 0.1 · Controlled path checks complete

[The call-site inventory](../../docs/cluster-overlay.md#connection-inventory-for-stage-01) covers the UI, owner, queue and session routes including the direct LAN exception for model layers. [Five private controls](../../journal/2026-12-25.md#five-private-lan-controls) and [the 0.2.88 instrumented repeat](../../journal/2026-12-25.md#stage-01-on-0288) cover A–B–C, changed listener, worker restart, direct recovery and idle traffic. [Delivery](../../journal/2026-12-25.md#0288-delivery) preserved the three workers’ historical receipts. Keep physical endpoint movement under 0.8 and discovery under 0.2. No later stage resumes.

### Phase 10 and 13 · Stage 0.3 and 0.6 actual lifetime

Repeat the queued two-worker route preference check with the real 30-second lifetime and no change to the observation table. Prove preference loss, the same agreed roster and all eight queued records before a fresh status call. Use the existing private TLS peers, disposable stores and synthetic provider. Keep real-device path loss as separate evidence.

[Natural expiry with eight queued jobs](../../journal/2026-12-25.md#natural-expiry-with-eight-queued-jobs) passed in private TLS sessions, including subsequent agreement and dispatch. [Native withdrawal and pane measurements](../../journal/2026-12-25.md#native-field-withdrawal-and-chat-bounds) cover two UI defects in Stage 0.4–0.7. [The optional model replay](../../journal/2026-12-25.md#full-optional-handbook-replay-on-0288) missed two global cases. Physical provider counting and production endpoint changes remain unverified.

Phase 10 and Stage 0.2 · [Same address on a different prefix](../../journal/2026-12-25.md#same-address-on-a-different-prefix) covers selected IPv4 subnet changes, multicast loss and independent resolution on overlapping virtual networks. SE-03 records distinguish interface edits from observed listeners. Keep physical migration and platform listener checks open.

[Network review after an uncertain save](../../journal/2026-12-25.md#network-review-after-an-uncertain-save) requires a fresh owner read before further edits after a failed response. Verified with a synthetic source at both widths. Physical policy withdrawal remains separate.

Stage 0.5–0.6 · Route a real global or project session request from a synthetic client through one GUI relay to its session home. Separate the home, third worker observing the job and executor. Change bridges after provider entry, verify loss of both routes and recover the same receipt through each. Keep this separate from mobile proof.

[Two bridges during chat execution](../../journal/2026-12-25.md#two-bridges-during-chat-execution) verified both transcripts and the independent provider count on isolated Linux. [Two reconciliation cycles](../../journal/2026-12-25.md#two-reconciliation-cycles) verified authorization changes, compacted history and delayed views. Keep the physical role change, live project handoff and independent hardware count open.

[Missing admission](../../journal/2026-12-25.md#missing-admission-during-an-active-route) covers Stage 0.6 progress for an absent client voter packet and an absent owner packet. Both checks withheld dispatch until admission. The client case also recovered Stop through the alternate and checked the same cancelled attempt on three workers. Physical acceptance remains separate.

Stage 0.5–0.6 next check under ROADMAP cluster connectivity and queue recovery. Exercise the documented Stop behavior in both scopes with an offline member, two GUI paths, a changed worker address and a late reply. Use disposable identities. Distinguish the saved user decision from delivery to every replica.

[Stop with an offline replica](../../journal/2026-12-25.md#stop-with-an-offline-replica) passed twice in both scopes. This covers the isolated session control and changed listener cases. It does not establish discovery of a physical move.

[Provider journal coverage](../../journal/2026-12-25.md#v100-request-count-evidence) did not close the independent physical count. The [second redraw](../../journal/2026-12-25.md#second-redraw-after-message-details) and [delayed post](../../journal/2026-12-25.md#delayed-project-acknowledgement) checks use synthetic inputs and preserve the separate Stage 0.8 gate.

Stage 0.4 and 0.5 · [Locked Pixel measurements](../../journal/2026-12-25.md#locked-pixel-on-0298) and [isolated Linux history](../../journal/2026-12-25.md#packaged-commit-detail-on-0298) leave connected mobile idle and routed owner changes open.

M0, V20 and Stage 0.5 · [Delayed chat settings](../../journal/2026-12-25.md#delayed-chat-settings) covers PR-09 and PR-18 at two widths. Keep physical permission changes and terminal handoff open.

Stage 0.4, 0.6 and 0.8 · [Physical topology](../../journal/2026-12-25.md#0299-delivery) and [read-only receipt comparison](../../journal/2026-12-25.md#live-receipt-comparison-during-0299) verified persistence through the same-port service change. The phone reached both transit ports but was awaiting identity unlock.

Stage 0.7d · [Four optional installed-model cases](../../journal/2026-12-25.md#optional-troubleshooting-replay-on-0299) passed both Project checks and missed both Global checks. Retain the separate deterministic results.

Stage 0.4, 0.6 and 0.8 · [Worker restart and provider observations](../../journal/2026-12-25.md#worker-and-provider-continuity-on-02100) on [0.2.100](../../journal/2026-12-25.md#02100-delivery) covered replicated job state and provider availability. Verify active requests and authenticated observer state independently.

Stage 0.4–0.8 · [Connected idle sample and two physical Project Pool handoffs](../../journal/2026-12-25.md#physical-project-pool-handoffs-on-02100) and [live project command](../../journal/2026-12-25.md#physical-project-shell-and-command-approval-on-02100). Follow the terminal plan for bounded recovery of read-only screen requests after a route error. Keep the changed endpoint, permission withdrawal, independent provider count, Global shell and physical transfer requirements open.

Stage 0.3 and 0.8 · [Physical expiry](../../journal/2026-12-25.md#signed-alternate-expiry-on-02100) on both bridges showed new traffic on Steam Machine four seconds after expiry and continuing Chromebase connections. Confirm application-level route attribution separately.

Stage 0.5–0.8 · [Second console](../../journal/2026-12-25.md#relay-renewal-and-second-console-on-02100) matched both Project Pool results and recorded executors on all three replicas. The same dedicated relay scope was renewed.

Stage 0.4–0.8 · [0.2.101 delivery](../../journal/2026-12-25.md#02101-delivery) retained the physical Project Pool records. Verify the new recovery paths on the authenticated phone.

Stage 0.4–0.8 · [Pixel Project recovery](../../journal/2026-12-25.md#physical-project-shell-and-approval-on-02102) verified both physical Project shell handoffs and a pending command through the alternate. No host-account grant changed.

Stage 0.4–0.8 · [Six-minute idle check](../../journal/2026-12-25.md#six-minute-foreground-sample-on-02102) sampled a transition between bridges. [Repeated Pixel conflict](../../journal/2026-12-25.md#pixel-repeated-draft-review-on-02102) verified explicit comparison after the second owner change. Sustained active traffic and model transfer remain open.

Stage 0.4–0.8 · [Six-minute Files watch](../../journal/2026-12-25.md#six-minute-files-watch-on-02102) covered 180 owner changes, a second directory page and automatic removal. Process totals include rendering. Concurrent client load and model transfer remain separate.

Stage 0.2–0.8 · [Two physical Files observers](../../journal/2026-12-25.md#two-physical-files-observers-and-withdrawal-on-02102) and [Physical inventory outage](../../journal/2026-12-25.md#physical-inventory-outage-on-02102) covered concurrent reads, loss of registration and both bridges offline. [Physical worker interface audit](../../journal/2026-12-25.md#physical-worker-interface-audit-on-02102) found no alternate physical binding. Keep the live endpoint and transfer gates open.

Phase 13 and Stage 0.5–0.8 · [Four physical hash pools](../../journal/2026-12-25.md#four-physical-hash-pools-and-replica-recovery-on-02102) verified eight tasks on two independent consoles, alternate retrieval in both directions and 24 matching transitions after a new desktop session. [Live enrollment](../../journal/2026-12-26.md#physical-executor-assignment-scope) showed no assigned direct executor on any of the three workers. Physical role changes and independent inference counts remain open.

Phase 10 and 13, Stage 0.2–0.8 · [Research receipt and socket checks](../../journal/2026-12-25.md#same-research-result-across-physical-networks) recovered the same result on LAN and after return to Azula. The upgraded Pixel had no sampled inbound listener. This did not move the worker.


### Stage 0.1 and 0.5 · December 25

[Direct LAN setup](../../journal/2026-12-25.md#direct-physical-lan-setup-times) measured both bridges in both orders. Keep the full application comparison and physical address change open. [0.2.104](../../journal/2026-12-25.md#02104-delivery) retained all eight task results after the worker restart. Personal phone review remains pending.

Stage 0.2–0.3 and Phase 10. Run the production saved-worker resolver on Steam Machine for the three approved workers and verify the TLS pin independently. Use the exact current address as the only allowed destination, with an optional older address solely for selecting the previous subnet. Exclude HTTP, writes, unrelated names and network changes. Keep this test opt-in and distinguish same-address verification from endpoint movement.

[Overlapping interfaces](../../journal/2026-12-25.md#physical-discovery-on-overlapping-interfaces) confirmed ambiguous subnet and wrong-interface rejection on Steam Machine. Explicit Ethernet resolved all three identities. Chromebase had matching scoped Avahi results. Keep changed addresses and two distinct physical networks with identical host addresses open.

Stage 0.4 and 0.6 · [Locked phone and provider evidence](../../journal/2026-12-25.md#locked-pixel-and-project-pool-evidence-limits) measures a charging phone at the biometric prompt and bounds what the Project Pool journals show. Keep battery and independent provider counts open.

Phase 13 and Stage 0.5–0.6. The product contract keeps the session home independent of the relay and executor. Verify the terminal outbox and history rename on a restarted console whose current roster would select a different writer. Use only temporary workers and signed-in fixture clients.

Stage 0.5 and 0.6 · [Reconnected Global home](../../journal/2026-12-25.md#reconnected-global-terminal-results-and-renames) recovered a pending terminal result and rename in direct and routed fixtures after a reader restart. The callback test supplies a completed result. It requires no production grant.

[0.2.105 delivery](../../journal/2026-12-25.md#02105-delivery) · Stage 0.5–0.8 · Preserved all eight hash results, 24 transitions and worker grants. Keep the physical Global terminal, model transfer and changed endpoint checks open.

Stage 0.6 · [Provider listener check](../../journal/2026-12-25.md#matching-provider-logs-to-physical-handoffs) excluded both readable R720 logs. A count at the configured provider remains open for physical handoffs.

### Stage 0.4 · Withdrawal between listener polls

Phase 10 requires active-stream shutdown on withdrawal. Re-enabling the same Linux interface between polls must not revive old requests. Keep independent incoming and forwarding lifetimes per profile in the existing local transaction. Prove a continuing grant keeps its listener, a replaced grant needs a fresh connection, and a full listener recovers on both Linux paths. Retain the physical gate.

[Reinstatement at capacity](../../journal/2026-12-25.md#linux-listener-continuity-after-reinstatement) passed with 16 synthetic streams, CLI and desktop changes, separate incoming permission and supervisor loss. Keep existing physical grant boundaries and Stage 0.8 open.

Stage 0.4 and 0.7 · [Linux forwarding lifetime and backpressure](../../journal/2026-12-25.md#linux-forwarding-lifetime-and-backpressure) verified slot reuse after five minutes, the outer byte limit and isolation of a stalled reader. The API and overlay now separate limits at the two layers.

[0.2.106 delivery](../../journal/2026-12-25.md#02106-delivery) · Stage 0.4 and 0.8 · The installed worker retained grants, all 176 jobs and eight hash outputs. The release did not exercise live policy changes or replace the bridges.

Stage 0.2 and 0.8 · [Chromebase discovery](../../journal/2026-12-25.md#physical-apparat-discovery-on-chromebase) passed all three worker lookups through three methods twice. The dedicated relay’s approved targets match the current addresses. Keep the grant refresh distinct from personal client discovery after a future move.

### Stage 0.2–0.5 · A worker moves while the personal relay is locked

Phase 10 and V06. Restart the same isolated worker on another private IPv4 network and reopen a personal desktop relay with only its device key and stored public binding. Use an empty client cache, an obsolete address and a new owner project. Verify the expected worker pin before forwarding to a candidate from the saved label. Keep the original caller, fixed worker port, overall deadline and exact scope. Do not save an address without personal sign-in or expand a dedicated relay grant. Test unavailable and mismatched identities separately from successful recovery.

[Cold locked relay](../../journal/2026-12-25.md#cold-locked-relay-after-a-worker-ip-change) · Recovered the same worker after a subnet move with empty route history. Rejected wrong identity and concurrent rename. Repeat on approved physical networks.

Stage 0.7d · [Optional model replay](../../journal/2026-12-25.md#optional-model-replay-with-the-locked-relay-guidance) passed 14 of 17. Preserve the failed Project route read and both compatibility misses independently of the deterministic checks.

[0.2.107 delivery](../../journal/2026-12-25.md#02107-delivery) · Stage 0.8 remains open. The release contains the personal relay fix. Neither a live relay upgrade nor a physical address change was part of worker qualification.

Stage 0.8 · [Steam Machine now runs 0.2.107](../../journal/2026-12-25.md#steam-machine-relay-upgrade-to-02107). Backup path and dedicated targets checked. No worker IP or grant changed.

Stage 0.3 and 0.4 · [Relay measurements](../../journal/2026-12-25.md#locked-relay-measurements-on-02107) verified all three alternate hints, disconnected CPU, memory and descriptor counts. Repeat under authenticated transit.

Stage 0.2–0.5 and 0.7 · [Chromebase namespace runs](../../journal/2026-12-25.md#chromebase-isolated-ip-changes) and [installed Pixel reads](../../journal/2026-12-25.md#pixel-authenticated-reads-through-steam-machine-on-02107) passed. The personal relay was locked for the installed read. Real worker migration is still outstanding.

Stage 0.4 and 0.7 · [Pixel presentation timestamps](../../journal/2026-12-25.md#pixel-frame-pacing-on-02107) showed the change from 9.85 to 59.10 and back to 9.82 fps. Connected process CPU and RSS include rendering. Battery discharge and transport-only costs remain open.

Phase 12 · Stage 0.5 and 0.7 · V09 and V21 · [Physical transfer restart and cancellation](../../journal/2026-12-25.md#physical-transfer-restart-and-cancellation-on-02107) passed across Pixel and attached Steam Machine on 0.2.107. Both observed the V100 interruption, retry and cancellation without manual refresh. Four durable records agreed. Delayed replies were tested in isolation.

Stage 0.4–0.7 · Phase 11C and V20 · [Global shell handoff](../../journal/2026-12-25.md#global-shell-handoff-on-02107) complements [Project approval](../../journal/2026-12-25.md#physical-project-shell-and-approval-on-02102). On the Pixel one pending approval crossed to Chromebase and produced one matching command receipt in each scope. Temporary Global access was revoked, denial observed, and the disposable project removed. Global clipboard on a live Pixel shell remains unverified.

Stage 0.3–0.4 and 0.7 · [Six-minute connection sample](../../journal/2026-12-25.md#connected-terminal-and-inventory-measurements-on-02107) separates matched socket deltas from process cost. All three workers have one LAN binding each. Only the bridges provide alternate paths.

Stage 0.2 and 0.7 · [Pixel discovery suspension](../../journal/2026-12-25.md#physical-discovery-suspension-on-02107) verified listener withdrawal and distinct new registrations across Home and Projects on 0.2.107. Screen-off sleep, denied multicast and movement to another physical worker address remain separate.

[0.2.108 delivery](../../journal/2026-12-25.md#02108-delivery) verified authenticated main and Pixel Projects. The trashcan0 restart preserved worker state and all four copies of the V100 cancellation.

### Stage 0.3 and 0.4 · Per-request route under load

- [x] Run concurrent authenticated reads through two temporary GUI listeners. Attribute each dial to the actual first hop at challenge, login and protected read. Require caller continuity, refusal with no relay and a return to the original relay after reversal. Keep controlled and production counts separate.

- [x] In the same fixture force opposite relay changes between the worker challenge, signed login and first authorized request. Verify the same caller at the pinned destination across all three connections.

[Concurrent route attribution](../../journal/2026-12-25.md#concurrent-route-attribution) passed five race runs with isolated listeners. Physical route attribution and endpoint movement remain separate.

### Stage 0.3 and 0.4 · Participation and saved relay candidates

- [x] Verify that a current local exclusion wins over an old GUI pairing, worker roster, warm route and alternate announcement. Check the actual first hop, a pending pause aimed at the last worker and recovery after reinstatement. Use disposable identities only. No changes to the retirement workflow or live participation.

- [x] Exercise an already open connection when only the originating console records a relay exclusion. Ensure rapid reinstatement cannot keep the old connection alive. An unrelated participation edit must leave it usable. Verify fresh dialing independently.

- [x] Apply the same stream lifecycle to the local device, immediate caller and final target. Exempt only the originating participation control's target from that local pause check. Repeat rapid pause and resume while real bytes cross a disposable two-hop stream.

[Inactive relay selection and stream withdrawal](../../journal/2026-12-25.md#inactive-relay-selection-and-stream-withdrawal) reproduced stale next hops and a missed origin-only exclusion. Two race runs passed after both changes. Remote nodes must receive the policy to apply it. This does not establish a live role change or permit retirement.

[Route cost and recovery](../../journal/2026-12-25.md#route-cost-and-recovery-with-stream-watches) records three 24-run comparisons, five-second TCP idle samples, two natural expiries and the Linux namespace restart. Keep immediate invalidation despite the observed first-read cost. Live endpoint movement remains open.

Stage 0.3–0.4 · [Interrupted directory reads](../../journal/2026-12-25.md#interrupted-directory-reads) now discard the partial directory before relay hint lookup. Seven isolated cases passed twice under race detection. Keep physical changes of address and role separate from these tests.

[0.2.109 delivery](../../journal/2026-12-26.md#02109-delivery) verified authenticated main, five executables, Pixel Projects and retained worker state. [Signed Pixel counters](../../journal/2026-12-26.md#signed-pixel-transfer-counters) matched the four cancellation records. [Pixel landscape on 0.2.109](../../journal/2026-12-26.md#compact-global-on-pixel) passed for the empty Terminal and Split chooser. The [relay check](../../journal/2026-12-26.md#relay-check-after-unlock) found only Steam Machine listening.

Stage 0.3 · [Pixel Cluster refresh traffic](../../journal/2026-12-26.md#pixel-cluster-refresh-traffic) increased on all three worker paths twice. Background traffic prevents per-request attribution.

### Stage 0.4–0.6 · Offline displays across permission withdrawal

- [x] Phase 10 and 13, V09. Reopen each disposable console's durable directory before and after it learns about a block and after authorized readmission. Compare direct and attached Linux views. Require historical inventory and transfer progress only while locally authorized, preserve the worker pin and reject stale administrative state. Keep the offline reader distinct from the synchronized one.

- [x] Restore last contact and retry state over the private Linux directory call. Preserve unnegotiated response shapes and public JSON. Check current and stale reports with equal observation times, a missing contact, access denial and older clients before canonical delivery.

[Linux inventory contact after withdrawal](../../journal/2026-12-26.md#linux-inventory-contact-after-withdrawal) reproduced an attached-only loss of contact state. The corrected direct and attached fixtures passed the normal and extended queue cases. Production role changes remain open.

[0.2.110 delivery](../../journal/2026-12-26.md#02110-delivery) verified the contact fix on authenticated main and preserved worker records. [Released Linux attachment](../../journal/2026-12-26.md#released-linux-attachment) passed two setup-only cycles. Personal contact reporting passed in fixtures. Physical role withdrawal remains open.

### Stage 0.5–0.6 · Local hash recovery

[Offline local hash assignment](../../journal/2026-12-26.md#offline-local-hash-assignment) passed after an isolated worker database restart. No request or subscription drove dispatch. The direct-device and model execution paths have separate acceptance requirements.

[Private topology and queue replay](../../journal/2026-12-26.md#private-topology-and-queue-replay) covered changed ports and addresses under race detection. [Locked Pixel activity](../../journal/2026-12-26.md#locked-pixel-activity-on-02110) measured the foreground and background control. Physical endpoint change and power isolation remain open.

[0.2.111 delivery](../../journal/2026-12-26.md#02111-delivery) preserved all nine local results. The [published worker without a requester](../../journal/2026-12-26.md#published-worker-without-a-requester) completed queued and expired work in isolation. The physical R720s still run 0.2.7.

[Published worker eligibility controls](../../journal/2026-12-26.md#published-worker-eligibility-controls) and [natural lease expiry](../../journal/2026-12-26.md#natural-expiry-after-artifact-failure) passed in temporary stores. The [queue handbook replay](../../journal/2026-12-26.md#queue-handbook-replay-on-02111) passed all four selected Global and Project cases.

[Wide queue responses](../../journal/2026-12-26.md#wide-queue-responses) verified all 2,048 task IDs across 32 disposable pools in one reader round and bounded signed replies for older request widths.

### Stage 0.5 · Administrative service matrix

- [x] [Stage 0 model and administrative operations](../../journal/2026-12-26.md#stage-0-model-and-administrative-operations) passed in disposable stores. Verified benchmark and configuration reads, installation, cancellation, policy change, pause, removal and stale or repeated operations. Production role changes, physical provider counts and the Stage 0.8 gate remain open.

[0.2.112 delivery](../../journal/2026-12-26.md#02112-delivery) preserved all nine physical worker receipts. [Packaged multi-device queue withdrawal](../../journal/2026-12-26.md#packaged-multi-device-queue-withdrawal) denied the removed reader between pages and after restart while its sibling retrieved all 2,048 tasks. The two devices used isolated credentials.

[Executor withdrawal and owner restart](../../journal/2026-12-26.md#packaged-executor-withdrawal-and-owner-restart) exercised live lease expiry and readmission in an isolated worker. [Escaped hash submissions](../../journal/2026-12-26.md#escaped-hash-submissions) passed routed tests at the 4,096-byte input limit.

[Two packaged sessions](../../journal/2026-12-26.md#signed-role-withdrawal-on-two-packaged-sessions) lost administrative detail and queue access on signed policy changes. [Two creators across history compaction](../../journal/2026-12-26.md#two-creators-across-history-compaction) recovered distinct pages, cursors and the original receipt after restart. Both tests used synthetic identities.

[0.2.113 delivery](../../journal/2026-12-26.md#02113-delivery) verified both maximum inputs and denial of one extra byte on all three packaged submission routes. All nine physical receipts matched after qualification.

V04, V14 and Stage 0.6 · [Partial history across three worker versions](../../journal/2026-12-26.md#mixed-versions-with-a-partial-queue-read) retained denial across process replacement and recovered each signed result check after regrant. Apply the history policy only after updating older workers. These were disposable upgrades.

V07, V17 and Stage 0.2 · [Repeated Pixel discovery](../../journal/2026-12-26.md#pixel-discovery-across-repeated-background-transitions) withdrew the listener on Home and reopened it on six returns with the same process. The foreground and background controls used a locked personal identity.

V07, V17 and Stage 0.2 · [Pixel screen sleep and locked wake](../../journal/2026-12-26.md#pixel-screen-sleep-and-locked-wake) removed discovery at both Dozing samples and kept it closed behind Android’s lock screen. Verify foreground recovery separately.

### Phase 10 · Stage 0.4 authorization at each hop

- [x] Extend the two-hop fixture with a valid paired control before and after denials at each neighbor. Verify binding, destination, path, cluster, replay and device scope using only the test listeners. Compare against the ordinary two-hop authenticated worker read. Keep production grants unchanged.

[Two receiving hops](../../journal/2026-12-26.md#stage-04-authorization-at-both-neighbors) each passed two positive controls and eleven denials. The service selection passed twice with race detection.

Stage 0.5–0.6 · [Quota, device scope and five-pool exclusion](../../journal/2026-12-26.md#capacity-visibility-and-delegated-work-on-02113) passed on a disposable packaged worker. [Physical Project cancellation timing](../../journal/2026-12-26.md#provider-timing-for-the-physical-project-cancellation) matched one provider completion. Independent start counts remain open.

V04, V14 and Stage 0.4–0.6 · [Restored queue owner](../../journal/2026-12-26.md#stale-queue-owner-before-its-first-dispatch) learned a signed removal automatically and delayed queued local work until agreement. Other requests before reconciliation remain open. [SQLite recovery destinations](../../journal/2026-12-26.md#sqlite-recovery-files-at-an-otherwise-empty-destination) refused orphan recovery files in fixtures. [Both Linux candidates](../../journal/2026-12-26.md#02114-candidate-and-locked-projects-screen) passed all collision and cross-version checks. The later [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed Projects and publication.

Stage 0.2 and 0.7 · [Locked awake on USB](../../journal/2026-12-26.md#locked-awake-pixel-on-usb) used 1.20% of one core. Android's on-battery accounting did not advance. Keep the battery comparison open.

[Repeated connection costs](../../journal/2026-12-26.md#direct-and-routed-reads-with-both-receiving-hops-checked) stayed within 8% of the December 25 medians on loopback. Retain the stream checks.

V04 and Stage 0.6 · [Signed rejoin after restore](../../journal/2026-12-26.md#restored-replica-with-an-interrupted-signed-rejoin) refused early activation across restart and recovered the original completion before readmission in isolation.

### Phase 10 · Stage 0.4, 0.5 and 0.7 · Denied reader after restart

- [x] Check the denied status and inventory and progress boundary after restoring two independent console databases. Include direct and attached reads, explicit withdrawal, no prior sync, expired transport credentials, and reauthorization. If the reason is lost, preserve it using the existing reader-specific reset and signed view. Keep registrations usable for recovery. Verify exact device and worker scope and update storage and operator guidance. No deployed grants or enrollment changes.

Stage 0.4, 0.5 and 0.7 · [Denied readers after restart](../../journal/2026-12-26.md#denied-readers-after-restart) passed on two isolated consoles through both APIs. A fresh signed view restored access on a reopened reader. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed.

### Phase 10 · Stage 0.4 and 0.6 · Local ownership before provider start

- [x] V04 and V14. Extend TestStaleOwnerParticipation to restore a worker that has already sealed its own grant but has no provider start. Check isolated dispatch, signed withdrawal at the surviving peer, convergence and database reopen. Require the same membership check for a local owner before starting either queued or owned work. Preserve the sealed attempt and one provider invocation after reconciliation. Keep client claims, terminal results and peer-owned execution separate. Use disposable workers only.

Exercise the inverse in the same isolated fixture. If the restored owner itself lost membership while stopped, verify repeated dispatch attempts across a reopen cannot start its previously sealed job. Do not change any live registration.

V04, V14 and Stage 0.6 · [Restored local grant](../../journal/2026-12-26.md#restored-local-grant-before-provider-start) waited for membership agreement and ran once. A removed owner made zero provider calls across two starts. Both checks used disposable workers. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed.

Stage 0.2, 0.4–0.8 · [Twenty cycles of relay and terminal pressure](../../journal/2026-12-26.md#twenty-cycles-of-relay-and-terminal-pressure) passed with 80 checks in one Linux test process. Peak RSS was 199.57 MiB. Each interval returned to five descriptors. [Discovery replay](../../journal/2026-12-26.md#discovery-after-the-local-grant-candidate) passed on private overlapping links, the Android registry on Temurin and the Linux display. Keep native platform and changed physical endpoint checks open. [Local grant candidate](../../journal/2026-12-26.md#local-grant-candidate-on-linux-and-android) passed both Linux architectures. The installed Pixel APK matched. The Android lock screen blocked that attempt. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) subsequently passed.

Stage 0.4–0.6, V04 and V14 · [Reader ahead of the owner](../../journal/2026-12-26.md#a-console-ahead-of-its-restored-queue-owner) reproduced a false denial and loss of cancellation history after an isolated rollback. Conflict, unavailable storage and genuine denial now have separate checks. [Packaged Linux checks](../../journal/2026-12-26.md#packaged-queue-recovery-and-membership-failures) passed on native amd64 and emulated ARM64, including two devices and three independent storage faults. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed on the Pixel and trashcan0.

### Stage 0.2, 0.4 and 0.6 · Sealed grant after a voter moves

- [x] Phase 13 and V08. In isolation seal a job before provider start, close the executor, apply a signed pause and move a required voter. Check worker-owned and client-owned jobs with an unavailable voter, a different pin and the original voter at a new endpoint. Preserve the original attempt and voting set. Use the current authenticated route for each required identity. Confirm one provider start, receipt delivery and no replay on another restart. Leave the physical endpoint check separate.

[Moved voter recovery](../../journal/2026-12-26.md#voter-endpoint-recovery-after-a-signed-pause) passed twice with the race detector. Missing and paused voters and a wrong pin prevented a start. After the original voter returned, both ownership modes preserved their initial receipt and ran exactly once. The live endpoint move remains open.

[0.2.115 delivery](../../journal/2026-12-26.md#02115-delivery) at `c066d70` passed Pixel installation and Projects, trashcan0 qualification, authenticated main read-back and all six LAN discovery and TLS checks. The three worker addresses stayed fixed. Only Steam Machine accepted the Pixel’s relay probe. The moved-voter proof remains isolated.

Stage 0.7d and V23 · [Installed handbook replay](../../journal/2026-12-26.md#installed-handbook-replay-on-02115) passed 14 of 17 optional cases on 0.2.115. Global missed two required lookups and Project failed the compatibility choice. All four queue recovery cases passed.

Stage 0.4–0.8 · [Pixel relay retries on 0.2.115](../../journal/2026-12-26.md#pixel-relay-retries-on-02115) preserved shell input but exhausted retries under loss even after renewal with identical relay scope. [Pixel Global clipboard and compact approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) passed. Keep [Pixel landscape keyboard reproduction](../../journal/2026-12-26.md#pixel-landscape-keyboard-reproduction) open.

Stage 0.4–0.8 · [0.2.116 delivery](../../journal/2026-12-26.md#02116-delivery) verified both bridge listeners, full matching digests on six synthetic jobs and unchanged worker queue records through trashcan0 replacement. The historical Android power counters did not isolate the new interval.

Stage 0.2 · V05–07 · [Saved worker discovery on Chromebase](../../journal/2026-12-26.md#saved-worker-discovery-on-chromebase) passed twice per worker from an incorrect previous address using actual LAN discovery and pinned TLS. No production worker moved.

Stage 0.2 and 0.4 · V05–07 · [Chromebase LAN listener recovery](../../journal/2026-12-26.md#chromebase-lan-listener-recovery) retained the overlay listener through two physical carrier losses. The LAN listener returned on the original address. A worker endpoint change and in-flight recovery require separate evidence.

Stage 0.4–0.6 · Phase 10, 12 and 13 · V09 · Exercise an explicit membership denial during model watch reconnection before inventory polling or ordinary policy sync runs. Compare direct and attached views of two isolated consoles, persisted progress and readmission. Retain last-known data on transport loss and session expiry.

- [x] V09 · [Model watch denial before polling](../../journal/2026-12-26.md#model-watch-denial-before-polling) cleared the second console and its cold restore before ordinary sync in both direct and attached checks.
- [x] V04, V09 and V14 · [Two physical readers and a disposable owner](../../journal/2026-12-26.md#two-physical-readers-and-a-disposable-owner) exercised withdrawal on both open terminal and file streams. The [corrected shell check](../../journal/2026-12-26.md#terminal-watch-correction-and-live-shell-proof) and [Physical repeat](../../journal/2026-12-26.md#two-physical-readers-on-a-running-shell) confirmed output on both clients. [Direct executor on Chromebase](../../journal/2026-12-26.md#direct-executor-on-chromebase) checked recovery, replay and cancellation through two isolated owner crashes. SSH carried the pinned connections. Keep live mesh coverage separate.

Stage 0.1–0.7 · [Same topology workload on both Linux consoles](../../journal/2026-12-26.md#same-topology-workload-on-both-linux-consoles) passed 66 isolated checks. Direct and routed medians, payload counts, resource limits and the scope of the measurements are recorded separately from the live endpoint gate.

Stage 0.7d and 0.8 · [Model watch release checks](../../journal/2026-12-26.md#model-watch-release-checks) passed full verification. Two of five selected optional installed-model cases passed. The other three failures remain recorded separately.

Stage 0.4–0.8 · [0.2.117 delivery](../../journal/2026-12-26.md#02117-delivery) preserved all three worker snapshots apart from the expected process replacement. Both isolated published-package checks passed locally. Chromebase returned for the [Physical repeat](../../journal/2026-12-26.md#two-physical-readers-on-a-running-shell). Authenticated Pixel checks remain separate.

Stage 0.4–0.6 · Phases 10 and 13 · V01, V04 and V14. Reproduce immediate policy and direct hash submission conflicts against a freshly started isolated worker. Check the legacy discovery supervisor for competing writes. Complete any required update recovery before accepting claims. Preserve managed fences, configured interfaces and manual drain recovery. Repeat the identical fast requests with the qualified package.

Stage 0.4–0.6 · V04 and V14 · [Direct hash lease across Pause and restart](../../journal/2026-12-26.md#direct-hash-lease-across-pause-and-restart) passed owner and executor cases on the isolated 0.2.117 package. Both retained the active lease across a short pause and rejected obsolete receipts after expiry and reassignment. [Worker startup write contention](../../journal/2026-12-26.md#worker-startup-write-contention) reproduced the separate first-request failure.

- [x] Stage 0.4–0.6 and V01 · [0.2.118 delivery](../../journal/2026-12-26.md#02118-delivery) passed 64 immediate-start trials, rejected a failed flag write before exposing the socket and recovered the original identity. Both physical-client checks passed over SSH. Keep Stage 0.8 open for the live topology and authenticated phone checks.

- [x] Stage 0.4–0.6 · V04 and V08–V10 · [Counted provider requests](../../journal/2026-12-26.md#counted-provider-requests-on-two-linux-clients) verified priority, duplicate admission and interruption across four pools on a disposable 0.2.118 worker. [Interrupted chat turns](../../journal/2026-12-26.md#interrupted-chat-turns-on-02118) verified cancellation before and after provider completion, Stop during retry delay and distinct recovery jobs for both scopes. The two Linux readers used SSH. Live mesh provider counts and changed worker endpoint remain separate.

Stage 0.2, 0.4 and 0.6 · [Android worker API and session boundaries](../../journal/2026-12-26.md#android-worker-api-and-session-boundaries) exercised authenticated sessions, negotiation, access withdrawal and queue reads in isolated ARM64 tests. [Cancellation order](../../journal/2026-12-26.md#cancellation-before-admission-and-after-completion) proved sibling-device isolation and result stability through a worker restart on Linux.

Stage 0.2 and 0.6 · [Pixel discovery and inference claims](../../journal/2026-12-26.md#pixel-discovery-domain-and-model-store) passed three rounds. Loopback and synthetic interfaces leave real worker endpoint movement and overlapping physical LANs open.

Stage 0.4–0.6 · Phase 13 and V04 · [Signed withdrawal at the retention boundary](../../journal/2026-12-26.md#signed-withdrawal-at-the-retention-boundary) reproduced excess transitions on the released worker. The candidate passed routed race checks and Android persistence checks. Repeat the same isolated Linux client and executor sequence after publication.

- [x] Stage 0.4–0.6 · V04 and V14 · [0.2.119 delivery and signed lease withdrawal](../../journal/2026-12-26.md#02119-delivery-and-signed-lease-withdrawal) verified both retention settings, failure rollback, duplicate policy delivery, owner restart and fencing. The two Linux devices used a disposable owner over SSH. The live changed endpoint, in-flight provider counts and authenticated phone checks remain open.

Stage 0.2 and 0.4 · [Two-way timed device requests and TCP controls](../../journal/2026-12-26.md#real-five-minute-join-between-steam-machine-and-chromebase) passed in both Linux directions with disposable identities. The Pixel reached both bridges and timed out on each worker from Azula. No physical worker address changed.

Phase 11C, Stage 0.5 and V03 · [Overlapping saves](../../journal/2026-12-26.md#overlapping-save-replies-with-identical-text) preserved the newer operation in runtime and attached Linux tests. Android verified the database predicate separately. Physical phone reply loss remains open.

Stage 0.2 and 0.4–0.7 · Native Android fixture coverage. Nine runtime cases stopped before authentication on the Pixel because Android supplied no suitable system hostname. Use installation names on temporary keys to qualify the shared routes, inventory, role changes, progress and queue recovery under Android. Keep all production keys and device settings unchanged.

Stage 0.2–0.7 · [Permission and progress recovery](../../journal/2026-12-26.md#android-runtime-permission-withdrawal-and-cached-progress) and [Native Android mesh checks](../../journal/2026-12-26.md#native-android-mesh-services-and-topology) passed 40 distinct runtime tests in the Pixel shell. Two Android worker model cases stopped at disk admission. Both passed under Linux race detection. All roles were fixtures. The live endpoint gate remains open.

Phase 10 and Stage 0.2 · [Pixel and Steam Machine in both roles](../../journal/2026-12-27.md#five-minute-requests-between-the-pixel-and-steam-machine) verified real five-minute expiry, denial, block and approval through first login over USB with disposable identities. The graphical and live discovery paths remain separate.

Stage 0.4–0.8 · [0.2.120 delivery and live controls](../../journal/2026-12-27.md#02120-delivery-and-live-controls) verified both bridges from Azula and preserved worker receipts. [Android executor recovery](../../journal/2026-12-27.md#android-executor-loss-and-voter-recovery) counted starts after owner loss, voter loss and a mid-provider crash in synthetic roles. Live provider counts and the changed physical endpoint remain open.

Phase 10 and Stage 0.2 and 0.7 · [Cluster review choices](../../journal/2026-12-27.md#cluster-review-choices-across-expiry-and-lock) passed two race rounds and four rendered inspections. Reader replacement, expired choices and matching short keys used synthetic requests.

Stage 0.2–0.7 · [Chromebase desktop and recovery checks](../../journal/2026-12-27.md#chromebase-desktop-and-recovery-checks) passed all 12 isolated cases, including device-bound listener withdrawal and two transfer observers across worker process death.

Stage 0.1, 0.4 and 0.7 · Make the existing direct versus routed inventory test available on Android without the Linux PTY dependencies. Use the same dial counts and silence checks. Compare process CPU time and inner traffic on the authorized phone. Do not infer battery energy from CPU times or USB current.

[Direct and routed refresh cost on Android](../../journal/2026-12-27.md#direct-and-routed-refresh-cost-on-android) measured CPU, memory, dial counts and inner bytes on the physical Pixel running loopback roles. Keep interval energy attribution and end-to-end physical costs separate. [Signed catch-up on the Linux pair](../../journal/2026-12-27.md#signed-catch-up-on-the-linux-pair) and [the Pixel pair](../../journal/2026-12-27.md#signed-changes-after-two-device-approval) passed using private workers. The [recent poll regression](../../journal/2026-12-27.md#refresh-after-a-recent-poll) covers the activity trigger after a routed read.

Stage 0.4–0.8 · [0.2.122 delivery](../../journal/2026-12-27.md#02122-delivery-and-route-controls) verified the scheduler change, five packages, authenticated main, worker continuity, relay listeners and locked Pixel. [R720 handbook sample](../../journal/2026-12-27.md#complete-r720-handbook-sample-on-02122) passed 16 of 17 optional cases. Project compatibility missed the answer after a correct read. Keep the physical checks open.

### Phase 13 and 14 · Stage 0.6 · Owner rollback after delivery

- [x] In internal/app, snapshot queued and sealed work before dispatch. Complete it on the owner, deliver to a surviving peer, stop the original and recover to an empty path. Check that the surviving receipt prevents a second provider start before or after another restart. Keep owner and client voting rules, permissions, and ordinary offline replica delivery intact. Exercise the earlier membership recovery tests under race detection.

[Owner rollback after delivery](../../journal/2026-12-27.md#owner-rollback-after-delivery) reproduced a second provider start in both cases before the fix. Isolated recovery passed on the Pixel and both Linux consoles. The [counted Ollama run](../../journal/2026-12-27.md#counted-provider-call-and-recovery-guidance) verified one agreed job outside production. Live failover counts and physical worker endpoint movement remain open.

Stage 0.6–0.8 · [0.2.123 delivery](../../journal/2026-12-27.md#02123-delivery-and-worker-continuity) passed with the Pixel locked, unchanged grants and receipts, two reachable bridges and three direct timeouts. [Only one eligible address](../../journal/2026-12-27.md#available-worker-addresses) per worker. The physical endpoint change and authenticated recovery remain open.

Stages 0.1 and 0.3–0.7 · [Linux package energy](../../journal/2026-12-27.md#package-energy-during-direct-and-routed-refresh) compared 16 pairs after a noisy first sample. [Android route expiry](../../journal/2026-12-27.md#extended-reconciliation-and-natural-route-expiry-on-the-pixel) preserved eight agreed jobs and bounded reconciliation. These isolated cases leave live traffic attribution and phone energy open.

### Phase 13 and 14 · Stage 0.6 · Recovery after a change of executor membership

- [x] Back up a queued owner before remote execution. Deliver the result, pause that executor with signed fixture policy and restore the old owner. Verify that another active peer's receipt still prevents dispatch without granting the paused executor a vote or copying the output into the owner. Check active peers, unrelated work, restart and original delivery.

- [x] Exercise the matching in-flight window by pausing a different peer during a blocked provider call. The restored owner must see the original active executor across the generation boundary, leave the job pending and accept only its original completion.

[Completed and active attempts](../../journal/2026-12-27.md#completed-and-active-attempts-across-an-executor-pause) reproduced a repeated run after the executor left the active roster. The isolated checks passed on Android and both Linux hosts. Existing workers need the recovery change before relying on the historical receipt after a pause.

Stage 0.4–0.8 · [0.2.124 delivery](../../journal/2026-12-27.md#02124-delivery-and-android-status-controls) verified trashcan0 and the locked Pixel. The live R720s still require a coordinated update. The physical endpoint move, provider counts during failover and signed-in foreground checks remain open.

Stage 0.4–0.6 · [ARM64 reader and device recovery](../../journal/2026-12-27.md#emulated-arm64-reader-and-device-recovery) verified both chat handoffs, cancellation, model withdrawal and retry, queue readmission and policy recovery under Linux emulation. Keep these observations separate from physical provider counts.

Stage 0.4–0.8 · Both transit controls passed and all three direct worker paths timed out on Azula. Signed-in foreground recovery remains open. [0.2.125 qualification](../../journal/2026-12-27.md#02125-delivery-and-desktop-continuity)

Stage 0.2 and Phase 10 · On a disposable Linux interface the portable browser republished a candidate after multicast was disabled. Check portable lookup and browse plus the separate Linux Avahi callback path, including loss during idle and a late callback. Preserve unicast worker access, approved profiles and direct connections.

Stage 0.2 and 0.5 · [Multicast withdrawal](../../journal/2026-12-27.md#multicast-withdrawal-on-an-active-link) passed on independent private links and a real Avahi pair. [Physical lookup](../../journal/2026-12-27.md#physical-discovery-with-two-linux-consoles) verified current pins on both Linux consoles. [Lost workspace replies](../../journal/2026-12-27.md#lost-workspace-replies-on-three-devices) passed in the routed Android runtime and on three physical devices over private USB and SSH sockets. Keep the installed editor and automatic physical relay checks separate.

[0.2.126 delivery](../../journal/2026-12-27.md#02126-delivery-and-discovery-replay) verified the embedded Linux discovery programs on private links, all five published packages, both physical bridge paths, worker continuity and the locked Pixel. The installed editor, live provider count during failover and physical worker address change are still open.

### Phase 13 and 14 · Stage 0.6 · Provider traffic during handoff

Correlate native executor HTTP writes and first response bytes with the sealed job and attempt in local bounded logs. Exercise routed completion and Stop in both chat scopes against an independent provider counter, including failed writes, unavailable logs and redaction. Keep physical counting open until corroborated on the installed executor. Diagnostics cannot authorize retries.

[Executor and provider comparison](../../journal/2026-12-27.md#correlating-a-provider-write-with-a-queue-attempt) passed under race detection on both Linux consoles and twice in the Pixel shell. The isolated installed-model check counted one request. [0.2.126 package baseline](../../journal/2026-12-27.md#packaged-request-count-baseline) covers replay after success, interruption and log failure. Production counts during physical failover remain open.

Stage 0.4–0.8 · [0.2.127 delivery and counted package restarts](../../journal/2026-12-27.md#02127-delivery-and-counted-package-restarts) verified upgrade and rollback in isolation, the amd64 worker on both Linux consoles, Pixel installation, both relay controls and three direct timeouts. Keep production handoff counts, authenticated foreground checks, R720 compatibility and the physical endpoint move open.

Stage 0.4–0.8 · [0.2.128 delivery](../../journal/2026-12-27.md#02128-delivery-and-historical-snapshot-replay) preserved live grants, receipts and migration digests. Both Pixel relay controls and three direct timeouts passed. The installed foreground session remains locked.

Stage 0.2, 0.4 and 0.8 · [Physical port and relay audit](../../journal/2026-12-27.md#physical-worker-ports-and-current-relay-targets) confirms the historical three-worker desktop LAN port migration, current voter and bridge destinations and 120 bounded final-hop connects. The Pixel endpoint move remains open.

Stage 0.6 · [R720 queue recovery](../../journal/2026-12-27.md#r720-recovery-with-four-queue-states) verified the exact cancellation on all three production replicas and the four-state upgrade on both R720s in isolation. Production handoff counts remain open.

### Stage 0.4–0.5 and 0.8 · V15 · Forwarded streams during voluntary update

ROADMAP daemon M5 and M7, Phase 10. Exercise an authenticated relay with the personal session locked during managed and legacy update preparation. Refuse to drain an active path, prevent admission during a successful drain and restore transit on refusal or cancelled installation. Keep grant withdrawal effective. Confirm package, inactive peer and quorum regressions. An idle node still needs an operator check of alternate routes.

[Voluntary shutdown with a live relay stream](../../journal/2026-12-27.md#voluntary-shutdown-with-a-live-relay-stream) reproduced an unsafe shutdown on 0.2.128. The corrected admission and withdrawal checks passed on Steam Machine and the Pixel shell. During a real Chromebase outage the Pixel could still reach Steam Machine. Authenticated application recovery remains unverified for this event.

V15 · [0.2.129 delivery](../../journal/2026-12-27.md#02129-delivery-and-isolated-worker-recovery) passed with queue continuity and both isolated R720 rehearsals. The Pixel reached Steam Machine while Chromebase was unavailable. The live relay pair and R720s remain on earlier versions. Keep the physical gate open.

### Stage 0.4–0.6 · Owner assignment withdrawal

Phase 10 signed policy and Phase 13 direct-device queues, V08. A private 0.2.129 owner accepted the old executor result after removing and restoring its own hash-text service. Require both explicit service edits and device pool selection to expire every affected direct lease in the policy transaction. Preserve active leases in retained pools and when a different owner changes. Check ordered reader progress, rollback, retry, new fences and retention with synthetic keys. Preserve Pause semantics and avoid production grant edits.

- [x] Phase 10 and Phase 13 · [Owner assignment withdrawal](../../journal/2026-12-27.md#owner-assignment-withdrawal-during-direct-execution) corrected direct lease expiry for both owner policy paths. TestMeshDeviceJobs and TestOwnerPoolWithdrawal cover retained pools, stale results and atomic reader updates. [0.2.130 delivery and signed owner withdrawal](../../journal/2026-12-27.md#02130-delivery-and-signed-owner-withdrawal) passed on both Linux packages and two physical Linux clients using disposable identities over SSH. Keep live mesh acceptance separate.

Stage 0.7d · [All 19 bounded handbook cases](../../journal/2026-12-27.md#all-19-handbook-cases-on-the-v100) passed with qwen3.8:27b at 8192 tokens. [Lease guidance](../../journal/2026-12-27.md#direct-lease-guidance-in-both-chat-scopes) reached both scopes on qwen3.5:4b but the model still selected stale work. Keep the optional model results separate from application enforcement.

### Stage 0.4–0.5 · Cached capacity after a narrower directory

Phase 10 membership and the Stage 0 directory matrix, M0 V04 and V06. Compare the raw directory supplied to two readers, including Linux attached displays, after an administrator becomes an ordinary user. The hardware endpoint scopes GUI capacity to the caller’s visible approved devices. Verify saved reports obey that scope after synchronization, delayed results and reopening the database. Keep the worker’s own report and the reader’s visible devices. Preserve observations through ordinary connection loss. Exercise only disposable roles and worker databases.

- [x] [Cached capacity after directory withdrawal](../../journal/2026-12-27.md#cached-capacity-after-directory-withdrawal) passed with two isolated readers, including a late response, storage rollback, an older daemon and reopening. Production role changes remain untested.

Stage 0.7d · [Lease guidance after assignment recovery](../../journal/2026-12-27.md#lease-guidance-after-assignment-recovery) passed 19 of 19 cases with the rebuilt article on qwen3.8:27b. The smaller qwen3.5:4b missed three of four lease questions after retrieval.

Stage 0.4–0.8 · [0.2.131 delivery and directory verification](../../journal/2026-12-27.md#02131-delivery-and-directory-verification) verified all five artifacts, Pixel Projects and worker continuity. Only Steam Machine answered the post-release relay checks. Authenticated Pixel and live membership changes remain unverified.

Stage 0.2, 0.5 and 0.7 · [Discovery expiry after a clock change](../../journal/2026-12-27.md#discovery-expiry-after-a-clock-change) and [Document toolbar after editor replacement](../../journal/2026-12-27.md#document-toolbar-after-editor-replacement) verified isolated network and rendered control behavior. [Chromebase listener recovery on 0.2.131](../../journal/2026-12-27.md#chromebase-listener-recovery-on-02131) verified TCP reachability while the Pixel was locked.

Stage 0.2, 0.5 and 0.7 · [0.2.132 delivery and physical controls](../../journal/2026-12-27.md#02132-delivery-and-physical-controls) verified both listeners, worker continuity, the locked Pixel and five packaged handbooks. [Surface test execution on 0.2.132](../../journal/2026-12-27.md#surface-test-execution-on-02132) passed 288 of 289 named tests. Keep the authenticated editor, physical endpoint move and saved-account clone separate.

Stage 0.4 and 0.5 · M1, V02 and V07 · Check the Linux directory when a worker denial arrives alongside a failed paired-device query. Apply the worker change independently, discard partial peer rows and report the peer failure to the existing display retry path. Preserve strict older frame shapes and session isolation.

Stage 0.4–0.5 · [Worker withdrawal during a peer read failure](../../journal/2026-12-27.md#worker-withdrawal-during-a-peer-read-failure) passed on two Linux hosts and emulated ARM64. Live role changes remain separate.

Stage 0.4 · M5 and V07 · Exercise simultaneous forward and return traffic with both destinations stalled at the next permission check. Verify both rate budgets and release of the blocked readers when transit is withdrawn.

Stage 0.4 · [Withdrawing a relay under simultaneous load](../../journal/2026-12-27.md#withdrawing-a-relay-under-simultaneous-load) passed on Steam Machine and Chromebase with virtual time. Both senders stopped at the first authorization check.

Stage 0.4–0.8 · M1 and M5 · [0.2.133 delivery and relay controls](../../journal/2026-12-27.md#02133-delivery-and-relay-controls) verified the published artifacts, Pixel installation and preserved worker state. Production Linux displays remain on earlier versions.

Stage 0.5–0.8 · V03 and V20 · [0.2.134 delivery and worker continuity](../../journal/2026-12-27.md#02134-delivery-and-worker-continuity) verified the release, Pixel local Projects, both relay listeners and three worker histories. Installed authenticated displays remain a separate check.

Stage 0.2–0.6 · [Native ARM64 daemon on Xavier](../../journal/2026-12-27.md#native-arm64-daemon-on-xavier), [Queue and history recovery on Xavier](../../journal/2026-12-27.md#queue-and-history-recovery-on-xavier) and [Terminal and access recovery on Xavier](../../journal/2026-12-27.md#terminal-and-access-recovery-on-xavier) passed on native hardware with loopback fixtures only. Live roster, physical port changes and provider start counts remain open.

Stage 0.2–0.4, V05–07 · [Intermittent Chromebase gateway and VPN reachability](../../journal/2026-12-27.md#intermittent-chromebase-gateway-and-vpn-reachability) affected LAN and VPN while the daemon remained active. Reconfirm listener and path health independently before the next physical test.

Stage 0.3–0.5 · Phase 10, V05–07 · Test a paired relay that acknowledges a route but loses the worker during pinned sign-in. Check the next explicit read with a second healthy relay. Keep denials, pin checks, concurrent successes and caller cancellation authoritative. Never replay application writes.

Stage 0.3–0.5 · [Worker sign-in lost after relay acknowledgement](../../journal/2026-12-27.md#worker-sign-in-lost-after-relay-acknowledgement) reproduced repeated failed logins and verified alternate selection on Linux and Android. This is separate from physical relay availability.

Stage 0.3–0.8 · [0.2.135 delivery and relay controls](../../journal/2026-12-27.md#02135-delivery-and-relay-controls) verified the fix in isolation on three devices. Live Chromebase reachability remains intermittent and the installed Pixel requires biometric sign-in.

Stage 0.4–0.5 · V04 and V09 · [Model setup after rapid administrator readmission](../../journal/2026-12-27.md#model-setup-after-rapid-administrator-readmission) verified policy changes between consecutive progress checks. The Pixel tested device isolation with disposable records.

Stage 0.4–0.8 · [0.2.136 delivery and preserved worker state](../../journal/2026-12-27.md#02136-delivery-and-preserved-worker-state) verified the Pixel and worker package versions, signatures and history. [Two observers after rapid permission changes](../../journal/2026-12-27.md#two-observers-after-rapid-permission-changes-on-02136) passed in isolation on Steam Machine and trashcan0. The Pixel requires biometric authentication.

Stage 0.4–0.5 · V09 · [Two physical observers after rapid readmission](../../journal/2026-12-27.md#two-physical-observers-after-rapid-readmission) agreed in both directions through private SSH with a simulated registry.

[Two physical project owners](../../journal/2026-12-27.md#two-physical-project-owners-on-02136) on 0.2.136. Stage 0.5 and 0.7 covered two Linux owners through isolated forwards. Check compact save recovery before accepting this editor case. Live mesh acceptance remains open.

[0.2.137 delivery and two-owner recovery](../../journal/2026-12-27.md#02137-delivery-and-two-owner-recovery). Stage 0.5–0.8 verified released files, retained records, both network controls and packaged Linux editor recovery. Android identity was locked. Keep the physical gate open.

[0.2.138 delivery and retained terminal output](../../journal/2026-12-27.md#02138-delivery-and-retained-terminal-output). Stage 0.5–0.8 confirmed artifact delivery, worker records, relay controls and packaged Project terminal recovery. Android remained at biometric authentication. Keep the physical gate open.

- [x] Stage 0.4 and 0.6, V04/V14. Extend TestStaleOwnerParticipation with a client-owned submission before the restored voter starts its watcher. Exercise duplicate submissions, readback, isolation, changed membership, restart and one provider result. Repeat with the restored voter removed. Use generated identities only.

Stage 0.4 and 0.6 · [Client submissions before voter reconciliation](../../journal/2026-12-27.md#client-submissions-before-voter-reconciliation) passed on the Pixel 4a, Chromebase and Steam Machine. Each used generated workers. The active voter completed once after agreement and the withdrawn voter never started. Live provider counts remain separate.

Stage 0.4 and 0.6, V04/V14 · [Restored voter over pinned HTTPS](../../journal/2026-12-27.md#restored-voter-over-pinned-https) passed on the same three devices. Direct submit, relay retry and direct result used independent test networks and fresh listeners. Locked relay and wrong device checks failed closed.

- [x] Stage 0.6, V08 · Count native model requests during the controlled Global and Project relay interruptions using an opt-in installed provider. Delay the first streaming response before the interruption. Require one request per attempt and verify Stop separately from completion. Use private generated roles only.

Stage 0.6 and V08 · [Installed model under controlled relay interruption](../../journal/2026-12-27.md#installed-model-under-controlled-relay-interruption) verified one native request each for Global and Project completion and Stop on the P40. Relay loss and worker address changes used isolated fixtures. Production counts remain open.

Stage 0.4–0.6, V04/V08. Exercise a submitter, device-only relay, session home, executor and third voter in five separate Linux installations on different hosts. Use temporary namespaces, private socket forwards, generated identities, signed fixture relay grants and a counted provider. Compare sealed claims and outputs after interruption. Keep the independent hardware and installed topology gates separate.

Stage 0.4–0.6 · [Five separate queue hosts in both directions](../../journal/2026-12-27.md#five-separate-queue-hosts-in-both-directions). The sender, transit device, Global home, executor and third worker ran on different hosts. Two initial connection failures preceded six passing scenarios. The signed production path, its provider counts and endpoint change remain separate.

Stage 0.4–0.8, V07/V08/V15/V23 · [Sustained reads after recovery on both relays](../../journal/2026-12-27.md#sustained-reads-after-recovery-on-both-relays) verified 940 additional protected reads after controlled lock. [Five-host verification and installed service inventory](../../journal/2026-12-27.md#five-host-verification-and-installed-service-inventory) confirmed each running release. [Handbook replay on 0.2.138](../../journal/2026-12-27.md#handbook-replay-on-02138) passed 18/19 on the installed 27B model. Global lease advice varied even after correct retrieval. Current owner fencing passed three race rounds. Keep physical endpoint migration, installed counts and fleet qualification open.

Stage 0.5, V09/V13/V15 · [Signed update previews on four installations](../../journal/2026-12-27.md#signed-update-previews-on-four-installations) checked activation eligibility without stopping a service. [Model progress without the staging cache](../../journal/2026-12-27.md#model-progress-without-the-staging-cache) preserved interrupted and cancelled attempts across the isolated version change. The production upgrade and endpoint gates remain open.

Phase 11C, Stage 0.5–0.7 and V20 · [Two attached Global terminal displays](../../journal/2026-12-27.md#two-attached-global-terminal-displays-on-02138) verified two-way local shell input, interruption and one display exiting. [Split chat control checks](../../journal/2026-12-27.md#split-chat-control-checks) cover session and worker choices in both layouts. Authenticated Android and the physical gate remain open.

Phase 11C, V20 and Stage 0.5–0.7 · [0.2.139 delivery and two attached shells](../../journal/2026-12-27.md#02139-delivery-and-two-attached-shells) verified both Running labels in the released narrow Split view and preserved an unfinished shell command and an unsent chat draft across display exit. Physical cross-device recovery remains open.

Stage 0.5–0.7, V03 and V04 · [Global receipt status and interrupted display retries](../../journal/2026-12-27.md#global-receipt-status-and-interrupted-display-retries) verified Project owner replay and Global outbox recovery across a registration rename. Both Linux windows on 0.2.139 displayed a false worker receipt for older duplicates. [0.2.140 delivery and offline receipt replay](../../journal/2026-12-27.md#02140-delivery-and-offline-receipt-replay) confirmed that both released displays wait for a worker receipt. The Pixel install and network checks passed. Authenticated phone recovery remains open.

Phase 11C, Stage 0.5, V03 and V20 · [Confirmed revision conflicts](../../journal/2026-12-27.md#confirmed-revision-conflicts-in-attached-editors) verified repeated stale saves and a superseded review on both attached owner paths. The Pixel passed storage and routed fixtures in an Android shell. [0.2.141 delivery and competing editors](../../journal/2026-12-27.md#02141-delivery-and-competing-editors) verified two signed Linux clients, a superseded review and an explicit save against the newer revision. Mobile UI checks remain open.

Stage 0.1, 0.4 and 0.7 · [Three-device reconnect and refresh measurements](../../journal/2026-12-27.md#three-device-reconnect-and-refresh-measurements) on 0.2.141 passed 96 reconnect and bounds pairs and 18 subscription checks. One Steam Machine direct batch exceeded the investigation threshold. Both pooled medians stayed within it. Physical LAN comparison and signed-in Pixel checks remain open.

Stage 0.7d and V23 · [Handbook comparison on 0.2.141](../../journal/2026-12-27.md#handbook-comparison-on-02141) passed 19/19 against the installed V100 model. Retained the original wording after the edited article missed a Global lease case. Prior reliability gaps and the physical gate remain open.

Phase 11C, Stage 0.5 and V20 · [Project terminal availability on Linux hosts](../../journal/2026-12-27.md#project-terminal-availability-on-linux-hosts) verified early refusal on Xavier with Bubblewrap 0.4.0, Global recovery on ARM64, and both scopes with withdrawal and eight readers on Chromebase. Physical Android remains separate.

Phase 11C and Stage 0.5 · [First Project chat sandbox failure](../../journal/2026-12-27.md#first-project-chat-sandbox-failure) exercised a read-only availability check after a failed start at 390 and 1280 pixels. Check the first notice in the published pair.
