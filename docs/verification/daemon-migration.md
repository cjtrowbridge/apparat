# 0.2.1 verification and migration gates

[Baseline and ownership register](migration-baseline.md) · [Static desktop inventory](desktop-inventory.md)

[Execution plan](../../plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md) · [Architecture](../architecture/daemon-client.md) · [Lifecycle](../lifecycle.md) · [UI](../ui/README.md) · [Page catalog](../ui/page-hierarchy.md) · [Regression history](../cluster-regression-review.md)

These are planned tests. Prior evidence is useful for choosing fixtures. Reproduce it on the candidate before claiming success. Start from published 0.1.181 and preserve fixtures for earlier layouts, fresh installs and interrupted conversions. Never copy production credentials into test fixtures.

## Evidence model

Assign each case a stable ID, requirement IDs, fixture generation, commit and artifact digest, versions, environment, account/role, device, viewport, input, starting state, steps, expected observations, actual observations, sanitized evidence link, cleanup, disposition and retest. Separate baseline, candidate and rollback. Use pass, fail, blocked, pending or inapplicable with reason. A skipped hardware check remains pending. Record per-component results and an overall decision. Retain failures and corrections.

1. Unit and contract tests cover commands, permissions, revisions, migrations, setup transitions, error mappings and compatibility. Run the same fixtures against the direct test adapter, real private transport and mobile binding.
2. Multi-process integration starts isolated roots with independent keys, private sockets, real SQLite and deterministic clocks or fault controls. Force process death, partitions, reordering, replay, delayed replies and backpressure. Inspect committed state through supported queries and offline integrity checks.
3. Rendered tests open the real parent route, operate controls by input, measure layout and inspect resulting state. Use deterministic populated fixtures and repeat critical paths against real services. Paired screenshots and assertions must distinguish an aligned table from a text dump.
4. Package tests install, adopt, update, repair and remove on disposable systems. Validate startup and cleanup after reboot under the actual service account. Only then qualify authorized hardware and stage a rolling deployment.
5. Measure cold and warm startup, idle CPU and memory with GUI closed, IPC and routed read p50/p95, event lag, UI frame stalls, transfer volume, time to recover, disk growth, mobile background time and battery. Freeze workload, repetitions and numeric budgets in M0 before candidate testing. Record baseline variance and explain regressions. No tolerance for lost identity, unauthorized access, unacknowledged data loss or duplicate accepted work.

## Architecture and network matrix

| ID / contract | Exercise | Required evidence |
| --- | --- | --- |
| V01 A01–02 | Boot daemon alone, attach two clients, crash or close each, log out, reboot before login, restart under load, attempt second owner through an alias path | One lock, fingerprint and writer. Background work continues where authorized. Locked storage reports limitation. No relaunch loop or duplicate provider. |
| V02 A03–04 | Wrong local account, counterfeit or stale socket, replay, oversized message, old/new client, unsupported command, leaked handle, lock and revoke midstream | Fail closed, private endpoint only, no sensitive event after withdrawal. Compatible clients get negotiated features. Recovery path remains accessible. |
| V03 A04 | Interrupt snapshot, skip revisions, duplicate events, slow reader, reconnect after commit before reply, concurrent edits and client cancellation | Bounded queues, explicit resync, consistent snapshot, one durable result, visible conflict and no leaked work or subscriptions. |
| V04 A05 | Empty replica, offline divergence, duplicate, out-of-order and missing changes, compaction, stale backup, concurrent rename, removal and rejoin | Per-family merge and owner rules hold. Check authorized state digests, cursors, tombstones and denial of unauthorized payloads. No retired identity revival. |
| V05 A06 | Direct LAN only, Tailscale only, both, neither, disabled inbound, tunnel without Apparat grant, disconnected service, changing addresses and expired route | Observe exact listener addresses, interface scope and peer authentication. Verify denial through unselected interfaces. Never infer public exposure or safety from a Settings label. |
| V06 A06 | Authorized phone → Steam Machine → LAN workers. Block direct LAN. Cold restart and refresh Projects. Close GUI, lock personal session and repeat with a fresh remote change and authorized job | Fresh owner results, observed route and matching receipts while GUI absent. Deny access to locked personal material. Verify an empty cache and stale saved endpoints independently. |
| V07 A06 | Lose sole relay, restore it, add second relay, break preferred path, cycle VPN, roam Wi-Fi to cellular and back, suspend, change fixed/dynamic endpoints | Show specific loss, age and recovery. Fail over without manual gateway, loops, repeated side effects or permanently pinned stale routes. Prefer healthy direct path again. Measure whole request budget including discovery, fallback and login. |
| V08 A05–07 | One and multiple eligible workers, old two-worker receipt with expanded roster, competing claims, unavailable owner, incompatible pool, Stop while no executor, delayed result and reboot | Compare job IDs, execution count, membership revision, receipts and terminal state across permitted replicas. Recover a valid late result. Reject conflicting evidence. No extra voter from GUI installation. |
| V09 A07 | Local and routed model pull, duplicate order, interruption, disk exhaustion, unsupported runner, wrong GPU, mixed providers, failed native allocation and explicit override | Same target and promotion evidence after reconnect. No repeated verification of unchanged models. Capture actual loaded context and accelerator. Decision API errors stay typed. |
| V10 A07 | Agent tool approval, interrupted Git mutation, editor conflict, terminal takeover and detached job, scheduled task and artifact recovery | Same project owner, authorization and operation identity. No duplicated shell input, lost edits or false success after disconnect. |

## Lifecycle matrix

For each supported host architecture cross fresh, current desktop, worker-only, retained data and custom-root installations with each applicable component transition. Include current-to-current repair, legacy-to-0.2.1, later compatible patch, rejected downgrade, mixed peers and forward recovery. Repeat with GUI open, closed and absent. Record all excluded combinations.

| ID | Required exercises and assertions |
| --- | --- |
| V11 L01–03 | Interactive, unattended, SSH and GUI setup converge. Dry run makes no changes. Exercise cancellation and resume at each step, duplicate invocation, no privilege, spaces in paths, multiple roots, wrong account, missing key, expired claim and offline setup. No accidental key generation. |
| V12 L02–03 | Add/remove GUI without touching service, reboot, logout, missing user manager, encrypted home, restricted handheld, no GPU, missing driver, existing native and Docker runners, conflicting port and custom mounts. Check least privilege and actual provider volume. |
| V13 L04 | Reject corrupt, substituted, truncated, stale, unsigned and wrong-architecture artifacts before switching. Interrupt every journal boundary with disk full, power loss, staging loss or failed restart. Verify the active pair, restore path and no second writer. |
| V14 L04–05 | Compare every preservation row before/after, including WAL with committed pending data. Drill successful rollback before writes and blocked rollback after key revocation or new accepted work. Exercise broken backup, failed repair and restoration without exportable keys. |
| V15 L04–06 | Canary with old client/new daemon and reverse, staggered peer upgrades, last relay and quorum loss. Demonstrate safe refusal or compatible operation, deferred drain, interrupted model setup and forward fix. No silent fleet success. |
| V16 L05 | Uninstall GUI only, retain-data removal and reinstall, cancelled purge and disposable confirmed purge. Verify exact paths and absence of damage to external providers, projects, other accounts or unrelated services. |
| V17 A08 L06 | Android signed upgrade over populated data, denied install, old code, wrong signer, background restrictions, OS kill, reboot, biometric cancellation, Activity recreation and network handoff. Verify one runtime, safe recovery and honest availability. |
| V18 A08 L06 | Future iOS simulator and hardware test plans cover protected files, entitlement denial, keychain continuity, background expiration, force termination and foreground convergence. Keep iOS support unclaimed until independently qualified. |

## Rendered and agent matrix

- **V19 BO, SH, SE.** Execute every setup, setting, confirmation, menu, keyboard, gesture, command and native prompt with applicable UI-01–09 checks. Include both PTT buttons, stationary lock boundary, locked release and finish, cancellation, focused search, controller disconnect and no microphone. Verify interface selection, older narrow grants, no unintended exposure and version recovery.
- **V20 PR, AG.** Test each Projects child and global agent path, repeated titles, mixed responsive and unreachable owners, real list changes following pull, chat history without refresh, failed tool approval and resumed streaming. Verify tab spacing and return focus. Exercise local, direct and routed data.
- **V21 CL.** Test status totals, device identity and all columns, settings, permissions, routing, pools, tasks and all six inference types. Run UI-CL-DG-001 through 020. Test missing and verified cells, first setup and post-restart state. Confirm removal via the actual UI on a disposable fixture, check cancel, scratch-setup warning, surviving members and preserved history.
- **V22 CO, RE, GA.** Confirm preview boundaries. Enumerate all enabled games and launch each through gallery and voice. Check exact setup title, player action, pause, resume, return and input isolation.
- **V23 Knowledge.** Run both chat scopes through [the knowledge dispatcher](../../internal/app/chat_knowledge.go) and [TestKnowledge](../../internal/app/chat_knowledge_test.go). Test lookup of each article, valid ancestors, authorized live reads, unsupported version, locked identity and unavailable daemon. Check that an agent distinguishes saved registration, live route, ready provider and permitted action.

For V19–22 use wide and narrow desktop, Steam Deck 1280×800, touch phone portrait and landscape, large text and long labels. Exercise keyboard, mouse, D-pad, controller, touch and local speech as supported. Include loading, empty, partial, denied, stale, failure, reconnect and populated states for each applicable record. Require a manifest comparison of registered routes, action providers, overlays and evidence. Fail unexplained additions, disappearances and missing assertions.

## Agent documentation gate

Keep [embedded knowledge](../../internal/app/knowledge.md) aligned with available behavior in each implementation slice. Under `knowledge/apparat` publish the following article families with parent summaries, version applicability, required authority, exact supported actions, expected evidence, common failures, safe recovery and related paths. Preserve existing links or redirects. Proposed paths below are editorial assignments. Never instruct a released agent to invoke an unshipped script.

| Articles | Required coverage |
| --- | --- |
| `architecture/{daemon,local-clients,replication,capabilities}` | Ownership, GUI exit, device versus personal sessions, local API, stale snapshots and background limits |
| `installation/{desktop,headless,inference-server,android,first-run}` | Supported profiles, adoption, prerequisites, identity, claim, provider setup and deferred choices |
| `lifecycle/{verify,update,repair,backup,recovery}` | Installed versus running, staged activation, preserving state, rollback fences, lost keys and escalation |
| `identity`, `security`, `nodes` and existing enrollment pages | Fingerprints, revocation, permissions, pause, removal warning, historical records and re-enrollment |
| `networking/{interfaces,tailscale,mesh,troubleshooting}` and existing `nodes/mesh` and `nodes/troubleshooting` | Outbound versus hosting, actual listener checks, route diagnosis, relay loss, no arbitrary forwarding |
| `inference` and its existing children, `queues` and `queues/recovery` | GPU and Docker safety, typed requests, native context, matrix actions, eligibility, cancellation, receipt recovery and uncertain results |
| `projects`, `tasks`, `terminals`, `ui` | Owner-local operations, reconnect, approvals, hierarchy, refresh, PTT and diagnostics |

## Physical qualification and stop gates

- Use disposable fixtures first. Historical [review](../cluster-regression-review.md) and [journal](../../journal/2026-12-17.md) record regressions and prior fixes. Recheck the actual installation. Historical evidence never grants permission to change a device.
- Steam Machine is the non-inference relay case. Prove service presence over logout and reboot. Demonstrate loss only when the serving path actually disappears. A second simulated route does not certify a second physical relay.
- Use the authorized Pixel 4a (`08051JEC218861`) after system `adb devices -l` verification. Separate-Wi-Fi evidence cannot certify cellular handoff. Pixel 10 Pro XL stays on user-managed GitHub updates. No direct install, reset or substitution.
- Reinspect trashcan0 and both R720s before tests. Check provider reachability independently of Apparat grants, including previous wildcard, LAN and loopback differences. Record the Nemotron runner limitation, alias inventory, native defaults and actual placement. Do not claim unsupported inference, alter external bindings or retire big-ai under this test plan.
- Release requires passing applicable tests, artifact qualification, migration and recovery evidence, docs and knowledge parity, explicit pending-device reporting and verified publication under repository policy. Stop and preserve diagnostics on identity mismatch, exposure, loss of authority, data or route continuity, unresolved operation outcome, unexpected restart or unexplained UI regression. Resolve or explicitly defer with scope and risk recorded before resuming.
