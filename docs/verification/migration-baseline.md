# 0.2.1 migration baseline and decisions

[Active plan](../../plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md) · [Desktop inventory](desktop-inventory.md) · [Qualification](daemon-migration.md)

## M0 observations

Measured on Steam Machine from main c49a50f, release 0.1.181, Android code 182. All five passed targets in [the baseline manifest](https://github.com/cjtrowbridge/apparat/blob/c49a50f/releases/verified.json) matched the on-disk SHA-256 values. The manifest's source head precedes the delivery commit. No remote read-back is implied. System ADB reported the authorized Pixel 4a. Steam Machine reported a Tailscale address and no active Apparat user unit. No phone installation, service change or external write was performed.

| Check | Result | Repeat or gate |
| --- | --- | --- |
| Host Go tests with uncached execution | Passed after running outside the sandbox which rejects socket creation | Repeat under the build gate with real local sockets |
| GUI package with gui tag in Xvfb | Passed in 6.166 seconds | Compare rendered controls and live interaction separately |
| Published amd64 fresh-root smoke, elapsed ms, five sequential invocations | daemon 31, 31, 32, 32, 37 and GUI 49, 39, 38, 42, 40 | Compare median for identical smoke probe. Investigate over 20% increase. This measures process smoke, not window readiness. |
| TestMeshReconnect, TestMeshBounds and shared-root test, three runs | Direct authenticated reads 5.61, 6.76, 6.51 ms and routed 13.91, 17.57, 16.65 ms | Repeat local fixture. Investigate median increase over 20%. Never infer WAN latency from loopback. |
| Release hold | Delivery refuses promotion before touching the release journal, allocation, device tests or publication | Keep the hold until reviewed M11 cutover. Test the older delivery mechanics only in disposable fixtures. |

Measure client latency with at least 100 local reads and one outstanding command per client. Start with a 50 ms p95 local read budget and no synchronous I/O in the render loop. Require no lost accepted operation, duplicate authority, misrouted control or private data leak. Physical power, idle memory, frame-time, cold network and real device budgets need measurements on like hardware. Leave those gates open.

### Historical release comparison · December 22

Authenticated GitHub commit and raw manifest reads matched both delivery commits. Streamed each historical target from its Git object through SHA-256 without checking out another source tree. The [0.1.180 regression record](../../journal/2026-12-17.md#01180-live-regression-evidence) applies to [623a6a1, Android 181](https://github.com/cjtrowbridge/apparat/blob/623a6a1e96058418cbedd45a0b2cc626a1e80af9/releases/verified.json). Keep the [0.1.181 baseline, Android 182](https://github.com/cjtrowbridge/apparat/blob/c49a50f7b3ca4cea32466434a6a2302066f96162/releases/verified.json) separate. These checks verify the committed packages and their recorded versions. Historical device state comes from the contemporaneous journal.

| Target | 0.1.180 SHA-256 | 0.1.181 SHA-256 |
| --- | --- | --- |
| linux/amd64/apparat | `4c4103e5bac30feaf06a4119bfeebd08e9128a4e05cfee827db7365118bca278` | `15f673cd1cf2d9f08b9f7d5e2c38400f42677444a1eafc675911925ced6c59aa` |
| linux/amd64/apparatd | `47515214be785f34c0c3c0b2c030ef102bb36de9657baba9fca3461fbbd04dbc` | `5e26d362d5508cd0291d1678057a32267d93fe2c5372f18b569b27da99d19c2f` |
| linux/arm64/apparat | `00adb8e564d320b048aeebd8d73cd1b9586104cea82d1905dbd897b1444e5810` | `0c5e803aca343e08fa3984ad2793152c1023a7806dcc0b8b6c0c1845578b9b97` |
| linux/arm64/apparatd | `14a73732d7d67bf946fbf097a3524a514a3c3c34a96a0be51884c70f16d43c71` | `6ff6890c3779b8d08a32c036d96345e2023ccdcc0c5111f44636f6517c3d16d4` |
| android/arm64/apparat | `af1a0812cefe1972a2f656aef36fd85f8d6c2cb0df578c7491c119c52d797933` | `dde9fb0029ec388b2b61c7c28508d24af95baefb1ab4009bf191ca4356b74ef6` |

[0.2.36 Linux observations](../../journal/2026-12-22.md#0236-delivery-and-compatibility) put the daemon smoke median at 32.95 ms against 32 ms on 0.1.181, and GUI smoke at 39.57 ms against 40 ms. The newer run used ten alternating starts per package compared with five in the original observation. Both CLI readers stayed under the 50 ms p95 budget.

## Ownership and authority register

| Legacy path | Migration action | Evidence needed |
| --- | --- | --- |
| cmd/apparat creates Runtime and defers Close around the window | Attach local clients. Keep only OS integration callbacks, navigation, capture and rendering client-side. | V01, V02, V19–22 |
| cmd/apparatd sets WorkerEvents and runtime.go uses that writer as a proxy for worker mode, first-key creation, inference and discovery | Use explicit service roles. Existing installations retain their role. New desktop installs never become workers by attaching. | V01, V09, V11 |
| mesh_routes.go returns an empty non-worker directory without a personal session. Discovery and mesh listeners follow runtime context. | Persist approved device-scoped, revocable routing records. Do not retain an unlocked user key. | V04–08 with an independent requester and locked relay |
| GUI ServiceQueries and optional interfaces, native dialogs, folder grants, browser authorization, callbacks and stream channels | Translate ordinary reads, revisioned writes and bounded subscriptions separately. Replace closures with revocable handles. Never encode a function, password or raw platform capability as a generic command. | V02–03, V10, V19–23 |
| Worker claims and discovery helper use local sockets and helper processes. Legacy setup and maintenance commands access state outside the GUI. | Keep internal worker protocol private. Coordinate legacy maintenance under offline ownership or authenticated local commands. | V01, V05, V11–16 |
| SQLite schema 43, service and policy projections, durable stores and filesystem artifacts | Retain the schema for first client experiments. Exercise a snapshot held under exclusive ownership before altering schema. | V04, V13–14 |
| Android Activity, native callbacks and mobile entry point | One service lifecycle with scoped handle transfer. Preserve signing, key storage, permissions and foreground recovery. | V17 |

The static inventory covers tab declarations, Settings IDs, game IDs, source registrations, literal page references, query interfaces and composition dependencies. It detects declaration drift. Runtime-only surface enumeration, physical interactions and per-record evidence remain open. [Page families](../ui/page-hierarchy.md) define the visible acceptance criteria.

## M1 decisions for isolated client qualification

Use the existing OS account and installation root. The daemon holds the sole writer lock. An absent or locked key blocks device networking. Never silently change a passphrase-protected key into an unattended credential. Retain an authorized machine-level grant only when device storage allows it. Legacy personal-only grants need independent enrollment before unattended access.

The first private transport experiment uses Linux Unix sockets, both peer UIDs, private directory and socket permissions, installation binding, a fresh epoch, protocol 1, bounded messages and one authenticated operation per connection. Only local display state is eligible for the OS-account role. This authority cannot access cluster operations, personal records or secrets. GUI credentials, mobile identity and privileged methods need their own grants before widening the allowlist. Use a revisioned complete snapshot for replaceable state and a durable operation record for reconnect. Probe mismatched versions, stale writers, restart and dropped replies. This experiment must not enable a new production listener until review.

Keep personal and device custody, application signing and release signing separate. Do not trust a signing key supplied by the manifest it authenticates. A production update needs a pinned independently authenticated release key, a minimum reader version and tested forward recovery before enabling cutover.

## Implementation evidence in progress

These tests exercise individual contracts before production conversion. They leave the end-to-end client, live deployment and mobile gates open.

- **V01–03**. Direct and private socket window snapshot, conditional edit and revision watch passed three race-enabled runs. TestLocalProcessCrash passed three runs. A competing writer failed to acquire the lock, a child exited after committing but before replying, and a new owner recovered the original revision when the client retried. The fixture passes a fresh capability via a private pipe. The experimental Linux service now publishes a temporary local capability under the private root. Production client provisioning remains open.
- **V05–06**. The non-compute desktop role skips worker enrollment, provider loops and personal chat. The isolated TestDesktopRelayLockedPerson routed a real authenticated Projects read with no unlocked personal key at the relay. Only the signed public device binding, an authorized user directory and already selected transit interfaces are eligible. TestDeferredDeviceUnlock used a disposable credential lookup to verify the wait and recovery behavior. User decision on 2026-12-17 keeps existing OS protection. No boot bypass. Physical reboot, OS credential release, network turnover and off-LAN tests remain pending.
- **V10**. The first race suite failed TestApprovedChatCommand at the recovered shell result. The shell wrote a numeric status before the terminal parser reached the final output. This reproduced four times in twenty runs on the unmodified terminal path. The updated shell emits an in-band terminal title marker tied to the job before writing status. Refresh waits for that marker. Thirty race-enabled repetitions passed. Verify prompt customizations, interrupted commands and terminal control handoff separately.
- **V13**. The operator chose a separate Linux Ed25519 key with the existing Android signing lineage unchanged. A new owner-only file was generated outside the checkout. The release scripts have a pinned public key and a paired Linux catalog. Ephemeral key tests reject wrong keys, changed bytes, missing components, downgrade and expiration. The production key has not signed a release. Operator backup, trust distribution to old clients, paired activation, rollback and independent review remain required.
- **M9 tooling**. The first successful full race run then reached the historical lint limit. The original count of 64 was capped. Uncapped checks found additional findings. Resolved cleanup handling, unused assignments, condition clarity and stale errors across affected packages. Uncapped lint reported zero. Record full verification and platform results separately.

## 2026-12-17 verification checkpoint

- **P4-A**. [Three 28-field records](../ui/pixel-baseline.md) separate actual observations from target behavior. The operator unlocked the Pixel 4a. Local Projects rows appeared while worker reads were in progress. Cluster Status showed both R720s and trashcan0 retrying. Steam Machine appeared unknown. Tailscale listed the phone as active while Steam Machine had no running Apparat process, user service or observed Apparat listener. This is baseline failure evidence. A cold off-LAN comparison with a fresh owner response remains outstanding.
- **V01–03**. TestDesktopServiceDiscovery rejected a group/world-readable locator and rejected a previous session after endpoint rotation. TestLocalWindowDisconnect released a dropped subscription within one second. Three sets of 100 sequential authenticated window reads measured median 0.171, 0.199 and 0.187 ms and p95 0.268, 0.343 and 0.260 ms. Each used a real socket and SQLite on Steam Machine in the same process. TestDesktopCLI ran three times under the race detector with two start/stop cycles per run. Independent clients reported setup required, a second owner failed, SIGTERM withdrew the locator, and status before startup created no state. This exercised CLI dispatch via test processes, not a production binary or a boot service.
- **V11–14**. Seven synthetic Linux catalog and lifecycle tests passed. The offline check also passed against the database generated by the published 0.1.181 amd64 daemon on an empty disposable root. It checked SQLite integrity, references and the 43 version numbers. It does not attest migration contents, prove access to keys or validate restore of artifact dependencies.
- **Host tooling**. Updated the governed Go toolchain to 1.26.12 and x/net to v0.64.0 after an earlier audit failed. The second full make verify run passed with 92 Python tests, Go tests, race checks, lint, vulnerability audit and Xvfb HUD checks. Uncached GUI tests passed in 6.782 s. After adding the CLI fixture and editing the handbook, the focused CLI and TestKnowledge race checks passed three times. The no-flag build passed the workspace permission fixtures and exited at the migration hold as intended. No target qualified for release.

## Additional isolated evidence

The first held canonical build produced five locally checked candidates. The Linux amd64 GUI opened Settings at 440×740 and 1050×760 through a separate owner under Xvfb. Closing the window left the daemon responsive. These development artifacts retained the baseline version. The first render exposed controls outside the display grant. TestAttachedDisplayCatalog covers the correction. A physical desktop session, off-LAN result and package adoption remain separate gates.

The [private session tests](desktop-rehearsal.md#personal-session) found and fixed a test identifier that did not satisfy the existing job ULID contract. The approved client received both preview fragments in order, a directory invalidation and a 64 KiB terminal screen. Denied consent, a different preview owner, disconnected clients, malformed segments and reused page actions were rejected. The host suite passed with 99 Python tests before the final service-role change. Thirteen signed Linux fixture tests include interrupted selection, owner checks and verification after catalog expiry. No fixture used the production signing key.

The baseline WorkerEvents observation above describes the older implementation. The experimental daemon now sets worker authority separately from update notifications. Backup and restore skip live discovery and background chat. The desktop process uses its database connection for grant selection and passes only profile enumeration to the helper. A legacy inbound-only network remains narrow after unrelated edits. Steam Machine logout and reboot await a maintenance window by operator request.

## Isolated desktop and installation results

The published GUI and an attached development client were rendered under Xvfb at 1050 × 760 and 440 × 740. The seven top-level destinations were inspected using keyboard navigation. Closing the personal client left the daemon responsive, the device unlocked and the personal session locked. No incoming interfaces were granted. This does not exercise a physical controller, full child coverage or an actual relay. The [phone input observations](../ui/pixel-baseline.md#p4-a-input-follow-up) remain a separate baseline.

The disposable worker rehearsal used an owner reservation and empty network selection. An independent desktop rehearsal completed local consent and identity prompts, explicitly saved no interfaces and repeated the installation with the same device fingerprint. The compiled managed worker stopped voluntarily and restarted after adding a GUI to the same node. Its earlier and later fingerprints matched. The systemd manager and unreleased version were simulated. A group-writable unit fixture was rejected and corrected to match the installer's private mode. The [upgrade procedure](desktop-rehearsal.md#managed-update) describes the remaining live checks. Fixture tests refused active leases, mismatched health, unapproved transit loss and changed state during interrupted selection. A failure before selection restarted the original service in the simulation. A listener mismatch after selection preserved both generations and withheld health acceptance.

## 2026-12-18 independent owner checks

- A separate transient systemd user service ran the compiled amd64 candidate under a disposable home and new installation. The test created no inbound grants and used a unique unit name, a 100-second maximum lifetime, private umask and restart on failure. The manager recovered a killed worker with a different PID, the same public fingerprint, the intended executable, an unlocked device and disabled transit. The authenticated maintenance exit stayed stopped after the restart delay. Offline database integrity and schema 43 passed. The transient unit was stopped and the temporary files removed. This checks actual process supervision separately from the simulated upgrade manager. No user unit was enabled, no boot policy changed and the desktop remained logged in.
- TestDesktopRelayLockedPerson passed three times with the race detector. A client with an unreachable direct worker address used a non-compute relay with the personal identity locked. The intended worker accepted a repeated submission. While the device key was locked at the relay the worker executed once and the caller could not fetch the result. Releasing the device key restored the result without unlocking the person or executing twice. This uses authenticated loopback peers, an explicit dispatch step and a synthetic model provider. Physical Tailscale, provider capacity and unattended boot remain separate checks.

## Candidate comparison on 2026-12-18

The held run `tmp9njf_931` built and locally exercised both Linux programs on amd64 and arm64 and the Android arm64 GUI. The report recorded `local_checks_passed=true` and `accepted=false`. The hold prevented promotion, remote installation and publication. Release metadata still identified 0.1.181. Android tooling reported deprecated Java options and APIs. The host verification run passed with 109 Python tests, race checks, GUI checks, lint and vulnerability scanning. The added [local API authority inventory](../api.md#experimental-linux-local-api-v1) is also checked against client requests and handlers.

Ten alternating fresh-root amd64 smoke runs per program and build used Xvfb and disposable homes on the same machine. Published and candidate medians were 40.65 and 45.59 ms for the daemon, 52.96 and 50.04 ms for the GUI. The daemon difference was about 12%. The non-window probes are below the 20% comparison threshold in this paired run. Three repeat TestMeshReconnect runs had median direct and routed reads of 7.74 and 17.24 ms against the earlier 6.51 and 16.65 ms. These loopback measurements cannot establish WAN recovery time or real first-frame latency.

A second desktop setup run launched the selected GUI without arguments, passed approval and both password prompts, rendered seven tabs at both sizes and left the unlocked device with the personal identity locked after window close. A worker run used an HTTP fixture for existing-provider discovery and a nonstandard loopback port. GPU container tests used simulated Docker responses. No production workload or model was used.

A separate adoption drill verified the published 0.1.181 worker digest, initialized an isolated worker without grants and selected the candidate after a clean checkpoint. The original files matched before first startup. The snapshot restored to a separate offline destination with the same inventory. The selected worker restarted with the same fingerprint and protection, preserved every original identity file, stopped voluntarily and passed offline database verification. The first assertion incorrectly required a hostname file even when the OS supplies the name. The corrected test checks presence and contents against the original. This exercise did not contain real operator data or active work.

## Remaining qualification by acceptance case

Keep this table alongside [the full procedures](daemon-migration.md). V03–V10 include the [December 19–22 recovery checks](current-plans-2026-12-19.md#recovery-checks-shared-across-plans). Partial evidence does not close a case. A locally passing candidate remains ineligible for deployment while the migration hold is active.

| Case | Evidence already available | Missing proof or correction |
| --- | --- | --- |
| V01 | Exclusive writer, simultaneous clients, independent systemd restart | [Linux Secret Service](../../journal/2026-12-22.md#stage-07a--cli-and-linux-system-credentials) passed in a private session. [Competing alias starts](../../journal/2026-12-22.md#0243-delivery-and-enrollment-retry) were refused. [Unset HOME](../../journal/2026-12-22.md#v01--unavailable-home) reproduced temporary database creation. [0.2.44](../../journal/2026-12-22.md#0244-delivery-and-linux-storage-recovery) refused temporary fallback and recovered the original managed worker. Verify operator lock, logout, physical reboot and encrypted storage |
| V02 | Stale locator and token denial, bounded frames, same-process consent checks and [four 0.2.35/0.2.36 Linux CLI combinations](../../journal/2026-12-22.md#0236-delivery-and-compatibility) plus [four rendered display-only pairs](../../journal/2026-12-22.md#m0-and-v02--repeat-comparisons). [Mixed native personal sessions passed](../../journal/2026-12-22.md#v02-and-v11--native-personal-session). [Two concurrent displays](../../journal/2026-12-22.md#linux-display-interruption-and-offline-recovery) | Independent OS accounts and real credential-store failures remain open |
| V03 | Lost placement reply, ordered previews, routed draft recovery and idempotent saves | [Maximum-size workspace edits](../../journal/2026-12-22.md#v03--bounded-edits-and-personal-lock) recovered after route loss. [Display expiry](../../journal/2026-12-22.md#v03--real-personal-display-expiry) preserved the pending edit. General pending mutation lookup and other large transfers remain open |
| V04 | Reopened signed result and duplicate completion. Two routed consoles lost cached roles and progress on denial. SQLite rejected a delayed initial snapshot across withdrawal and readmission. [Two readers](../../journal/2026-12-22.md#policy-and-attached-recovery-after-0236) converged after compaction and membership changes | Retirement markers and offline backup restoration |
| V05 | Loopback grant and profile withdrawal stopped open and new sockets. The Linux diagnostic service required an explicit grant and a new credential after restart. Direct LAN and separate Wi-Fi controls on Pixel | [Receive index and startup withdrawal](../../journal/2026-12-22.md#phase-10--delayed-listener-startup-and-bootstrap-contract) checked in isolation. Physical overlapping networks and interface withdrawal remain open |
| V06 | Off-LAN Pixel reached three workers through the personally locked Steam Machine with its GUI closed. Global result agreed across replicas on 0.2.10. Changed owner file reopened on 0.2.11 | Repeat both on one release from cold start with empty caches and stale endpoints |
| V07 | 0.2.11 recovered automatically after a 15-second physical relay outage. Direct LAN and separate Wi-Fi transitions passed. On 0.2.19 Pixel Files received new owner entries through each surviving physical bridge. Fixtures covered endpoint changes, saved-name recovery, ambiguous interfaces and alternate routing | In-flight physical queue failover, cellular, VPN cycling, suspend and full timing distribution |
| V08 | Competing claims and retried Stop over a fixture relay. [Three-worker recovery](../../internal/app/inference_receipt_test.go) covers executor process loss with a pending result, owner and voter interruption, Stop without an executor and a two-worker receipt after roster expansion | Worker reboot with outstanding obligations and physical alternate-path delivery |
| V09 | Routed mock registry interruption, worker pool restart, cancellation and late snapshot rejection. Two fixture consoles observed the same restart and cancellation. Linux staging allocation, simulated quota and disk failures, partial resume and retry after interrupted local import passed | Physical restart during transfer, real disk pressure, native allocation and actual GPU placement |
| V10 | Routed shell failover with eight fixture readers, independent view and control withdrawal, draft conflict and terminal result recovery. [Attached desktop clients](../../internal/app/attached_recovery_linux_test.go) recovered an edit after database reopen and a terminal question in both chat scopes after changing relay and display lease | Physical GUI approval, host migration and task interruption |
| V11 | New worker, interactive desktop, repeat setup, [11 interruptions during new identity creation](../../journal/2026-12-22.md#linux-display-interruption-and-offline-recovery) and [interrupted local imports, cancelled enrollment and file denial](../../journal/2026-12-22.md#native-recovery-supervisor-refresh-and-update-interruption) | Remote lifecycle parity, interruption during transfer and native credential providers outside the isolated Linux session |
| V12 | GUI addition, transient service crash recovery and simulated CDI setup | Physical logout and reboot, GPU hosts, user manager restrictions and existing Docker deployment |
| V13 | Disposable signature checks, atomic selection, failed snapshot, mismatched readiness, [five interrupted activation points, five mocked managed interruptions and simulated clock and capacity failures](../../journal/2026-12-22.md#native-recovery-supervisor-refresh-and-update-interruption) | Release trust transition, live managed service interruptions and real filesystem pressure |
| V14 | Offline restored legacy worker and same-fingerprint restart and [nonempty WAL recovery](../../journal/2026-12-22.md#linux-display-interruption-and-offline-recovery) | Full external volumes, revocation and refusal of unsafe in-place rollback with new writes |
| V15 | Single-owner simulated upgrade and isolated roster transition | Mixed-version canary, real quorum and last usable relay protection |
| V16 | Exact owned unit removal and [retained service reinstall](../../journal/2026-12-22.md#v16--retained-service-reinstall) with signed 0.2.38 and a simulated manager | GUI-only selection and reinstall passed [offline](../../journal/2026-12-22.md#v16--explicit-linux-gui-removal-and-reinstall). [Package reinstall and scoped purge](../../journal/2026-12-22.md#v16--package-removal-and-protected-recovery) passed in isolation. [Partial removal recovery](../../journal/2026-12-22.md#v16--interrupted-disposable-removal) passed offline. Live service removal remains unqualified |
| V17 | [Pixel upgrade and same-task resume](../../journal/2026-12-22.md#0237-delivery-and-activity-recovery), pinned observer pause and fresh reads in a fixture | [Locked process eviction and signer metadata](../../journal/2026-12-22.md#v17--android-background-eviction-and-update-eligibility) and biometric cancellation passed. Installer denial, reboot, VPN handoff and authenticated background behavior remain open |
| V18 | Future platform contract documented | Hardware qualification deferred. No iOS support claim |
| V19 | Desktop tabs, personal prompts, saved empty grants, phone navigation | Full form and PTT matrix with the candidate on hardware |
| V20 | Catalog, queue, preview and workspace tests | Two real project owners, mixed availability and every child surface on both clients |
| V21 | Physical baseline tables and rendered final-row regression | Candidate tables with live inventory, downloads and authenticated results across all host classes |
| V22 | [18 Pixel gallery titles and Linux voice-dispatch fixtures](../../journal/2026-12-22.md#v22--pixel-gallery-and-voice-fixtures-on-0239) | Physical voice and gameplay, restoration, input and preview checks |
| V23 | Handbook cross-links and read dispatcher in both scopes | Installed-model behavior under real permissions and unavailable resources |

## Read-only worker inspection on 2026-12-18

Trusted key-only SSH found the original user service active on all three workers. The managed unit was inactive. Each installed daemon file matched the published amd64 worker SHA-256. The check compared installed files, not a running process image or a remote result. No firewall, route, service or container was changed.

| Device | TCP 44571 | TCP 44572 on worker | TCP 11434 |
| --- | --- | --- | --- |
| trashcan0 | Private IPv4 | No observed listener | Wildcard IPv4 and IPv6, also confirmed by the Docker publication |
| r720-p40-0 | Private IPv4 | No observed listener | Loopback |
| r720-v100-0 | Private IPv4 | No observed listener | Loopback and private LAN |

The [December 22 recheck](../../journal/2026-12-22.md#phase-10--delayed-listener-startup-and-bootstrap-contract) found the same scope categories. These are local listener observations. Internet accessibility was not tested. The prior provider configurations need separate review before deployment. Check intended direct clients and the actual network boundary. Apparat's incoming-interface selector does not change an independently published provider. Follow the [provider exposure guidance](../security.md#provider-listeners-during-migration).

## Held qualification after the clearance and handbook corrections

On 2026-12-18 run `tmp0jaz1mx5` used main at `c49a50f7b3ca4cea32466434a6a2302066f96162` with uncommitted build input fingerprint `dafd3ecc2d002e9f70cd3468b13215ade1a60c978b144605a78d3f00ad204f71`. Each local file was independently rehashed against the run report and the checkout fingerprint rechecked. The canonical build exited 1 at the deliberate M11 hold after all five local checks passed. The Android daemon remains unsupported. These are development digests and confer no release authority.

| Candidate | SHA-256 |
| --- | --- |
| linux/amd64/apparat | `dfdee4773439e094a0cb9e766a2dd9717bfc6e9f015e50c62105b1f799c407a0` |
| linux/amd64/apparatd | `f585bcbe09b907bba8ad59846ac5a90df6ee78950120c8ea365b7e73e58aa838` |
| linux/arm64/apparat | `8466ed0f242e8155f8b55bf39af7c22eb0a87210befc2a4bcf7885238f786741` |
| linux/arm64/apparatd | `cce45d41b83bd8f139f1fc9054e996a26ca0dcc627ce016ef93ea417eec6eeb2` |
| android/arm64/apparat | `b21354f54a91e6730d683fdd5db9d5f730b0088c6419dea9e54aa9e480951969` |

Host verification passed with 110 Python tests, Go tests including race detection, the rendered GUI suite, lint, vulnerability scan, code size and directory documentation checks. The private client inventory test compared the documented operation groups to the actual handler names. The handbook reader tested the authorization, update and provider articles in both scopes. The current compiled worker passed fresh setup with a loopback metadata fixture, GUI addition, voluntary shutdown, preserved identity after restart, published worker adoption and offline recovery. The managed desktop installed, reopened through the default launcher with credentials in the isolated prompts, exercised all seven tabs twice and released the personal session on close.

A fresh unconfigured desktop service on Steam Machine responded to its first authenticated status command in 47.97 ms including startup and polling. For 100 sequential independent CLI processes the median was 5.32 ms and the 95th percentile 6.41 ms. Over the following 15 seconds the daemon's resident set remained 29.36 MiB and its CPU tick count did not measurably advance. This is the empty setup state. Measure again with authorized relay traffic, replication and the actual OS key store before making an operating budget claim.

## Private rollout on 2026-12-18

After the held build, the operator explicitly requested the newest binaries on all nodes and clarified that the published files were insufficient. This supervised installation used the locally checked outputs of `tmp0jaz1mx5` directly. The ordinary delivery pipeline still refuses promotion. These files display 0.1.181 and lack a production 0.2.1 release receipt. Use the hashes above for identification.

- Steam Machine received both Linux programs in `~/.local/bin`. The enabled user unit `apparat-node.service` runs the relay with the existing root. Start **Apparat (local daemon)** from the desktop menu for personal attachment. The OS unlocked the device key, personal access stayed locked and transit listened only on tailscale0 at port 44572 with the GUI closed. User lingering is off. Logout, reboot, personal attachment and an actual off-LAN transaction remain unverified.
- Both R720s and trashcan0 passed separate isolated smoke checks. Before each change the database passed quick_check at schema 43 with no owned or executing inference and no running pool task. Each existing user unit received `apparatd.service.d/90-apparat-pilot.conf` for managed worker mode. All retained their original private interface on 44571 with transit disabled. Each identity directory compared equal after restart. All four Linux services reported enabled, active, zero automatic restarts and matching live daemon SHA-256.
- Pixel 4a passed package and signer checks, in-place installation, APK read-back, launch and rendered Projects selection. Remote data access requires a separate authenticated test. Pixel 10 remains on its GitHub channel.

For recovery, first drain work, stop the affected user service and preserve the newer state. Steam Machine has a verified offline checkpoint at `~/.local/share/apparat/pilot-backup`. Disable the pilot unit before reverting to the published embedded GUI. Workers retain `previous` and the stopped `node` copy under `~/.local/share/apparat/qualification/rollout.*` (P40 OZep42L6, V100 N0HHIAje, trashcan0 IpusDzWY). Verify the previous binary against the published digest, remove only the pilot override, restore the binary atomically, reload the user manager and verify startup, identity and listener scope. Preserve newer receipts and reconcile any differences before considering a data restore. Remove or migrate pilot units before adopting the signed installer. No managed package update or rollback was certified by this exercise.

## V21 · Decision Generation checks on 0.2.45

These rows follow the [UI-CL-DG cases](../ui/page-hierarchy.md). The [rendered grid tests](../../internal/adapters/gui/pull_refresh_test.go) use synthetic projections in a Linux display. The [worker tests](../../internal/app/decision_tool_test.go) use a local provider fixture. The request and answer boundary assertions were added after publication. A rendered fixture cannot establish physical input behavior, current runner compatibility or live authorization.

| Case | Evidence | Remaining check |
| --- | --- | --- |
| 001 | TestClusterModelMatrix selects the Decision Generation section. TestActionBrowserAndExclusiveDictation checks shared action search. | Compare its accessible name, directory and spoken destination on the phone. |
| 002 | Three panes render at 400 px. The [matrix renderer](../../internal/adapters/gui/model_matrix.go) orders Models by Host, Prefill TPS and Eval TPS. | Inspect all three on the deployed wide and narrow interfaces. |
| 003 | TestRecommendedMatrix retains recommended rows with no installation. The renderer uses one device slice across the tables. | Track identities during reorder and duplicate host names on connected clients. |
| 004 | TestRecommendedMatrix checks Laya, Clef, Clef-2 and Nemotron recommendations. TestDecisionAgreement excludes decision-only inventory from chat. | Compare live tags with ordinary chat and text selectors. |
| 005 | TestClusterModelMatrix distinguishes metadata, measured readiness and a changed digest. | Reopen a verified cell on hardware and confirm no repeat request. |
| 006 | TestRecommendedMatrix checks Copy, source indexing, peer loss and download confirmation. | Observe storage and source selection on an authorized physical pair. |
| 007 | TestModelAccessWithdrawal and TestMeshModelRetry exercise denial, pause, incompatibility and stale progress. TestModelStagingPressure checks allocation failure. | Review each blocking message in the live grid. Paused workers are filtered by ActiveWorkers. |
| 008 | TestModelActionInline and TestModelProgressRecovery reject stale actions and old confirmations. | Review the displayed host, model and resource implications with real capacity. |
| 009 | TestMeshModelRetry follows two routed watchers through interruption, retry and cancellation. TestModelProgressRecovery renders at 390 and 1500 px. | Observe both physical clients during the same restart. |
| 010 | TestDecisionAgreement checks automatic setup verification, readiness and duplicate orders. | Confirm first install against the actual approved runner. |
| 011 | The matrix distinguishes limited context. | Verify the loaded native window, an explicit override and a resource refusal on the target provider. |
| 012 | The renderer uses CatalogTag before adding rows. TestRecommendedMatrix checks deduplication. | Replay a legacy alias through stale inventory and replication. |
| 013 | [TestModelSpeed](../../internal/adapters/persistence/model_speed_test.go) checks prefill against executor measurements. | Compare host cells with live samples. |
| 014 | TestModelSpeed checks evaluation separately. TestTextBenchmarkLifetimeAndModelRows renders a single measured rate. | Compare live results when only one rate qualifies. |
| 015 | Missing measurements yield a dash. The grid provides a legend explaining the dash. | Inspect a decision-only workload without qualifying text rates. |
| 016 | TestMatrixClearance checks the last table edge under top and bottom controls. | Check row and column recovery at both scroll extremes on the Pixel and desktop. |
| 017 | TestRefreshGesture checks activation and cancellation. TestModelWatchMigration checks endpoint movement. | Trigger a refresh during partial host failure and compare all three tables. |
| 018 | TestModelActionInline checks inline actions and stale activation. | Exercise cell selection with touch, pointer, controller and keyboard. Confirm spoken navigation issues no setup request. |
| 019 | TestDecisionAgreement checks one provider start over a relay. TestMeshModelRetry rejects duplicate setup and old cancellation. | Compare a physical route switch and its owner receipt. |
| 020 | TestDecisionGuide checks four examples, missing or mistyped answers, model mismatch, negative usage, invalid probabilities and inconsistent scores. TestDecisionBounds checks 64 KiB, 64 questions, malformed criteria, stale inventory and refusal of text fallback. | Confirm unavailable-runner reporting on the current installation. |
