---
plan_id: 2026-11-22-12-00-00_node-identity-and-rest
title: Node setup, key protection and authenticated REST
summary: Deliver persistent node identities, optional OS unlock and an authenticated local API before cluster enrollment.
status: current
created_at: 2026-11-22-12-00-00
---

# Node setup, key protection and authenticated REST

Bound to [Phase 10 local identity and authenticated loopback REST](../../ROADMAP.md#local-identity-and-authenticated-loopback-rest). Preserve the Phase 8 diagnostic projections, shared runtime lock and offline workspace. Implement the [identity design](../../docs/node-identity.md) and [HTTP contract](../../docs/api.md#phase-10-local-authentication-contract) in the existing identity package, core and REST adapter.

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

## Deliver discovery first

- [x] Qualify and atomically install the Linux amd64 worker on trashcan0 through trusted key-only SSH whenever available. Verify its digest, remote smoke run and discovery on the Pixel and local Linux GUI.

Execute the hosting-default and activation-control tasks below first, limited to the isolated anonymous responder. Use an owner-local administration path for headless configuration. Exercise installation upgrades as well as fresh roots. The first deliverable ends at browsing and a JSON authentication-required response.

- [x] On Linux headless startup, initialize an absent hosting policy with the first eligible hardware LAN profile. Retry after late networking, preserve saved grants and explicit disable/revoke, verify discovery from a second machine.
- [x] Move the existing add-new-device selector directly below the Cluster Devices heading. Reuse the Projects plus glyph and keep the stable action ID. Populate the right pane with Local network discovery and provide the usual back navigation on narrow layouts. Verify action catalog, voice, keyboard, controller and pointer navigation by ID after reordering.
- [ ] Add a bounded, per-interface DNS-SD browser and publisher. Publish only after successful listener activation. Test cancellation, goodbye/expiry, duplicates, malformed records, link loss, app suspension and blocked multicast. Display candidates without storing trusted devices or enabling an add/join action.
- [x] Implement the bootstrap HTTP contract independently of the current Phase 8 router. Verify the exact JSON 401 and absence of health, projects and service data on that listener. Probe that no socket or advertisement is reachable on a denied interface before and after grant changes.
- [ ] Exercise Linux GUI and headless hosting, Pixel foreground browsing with hosting off, and reversed roles wherever network scoping is enforceable. Verify layout on a narrow Pixel and desktop/Deck split pane. On Windows validate adapter/profile and firewall behavior, on macOS Bonjour interface scope and permission denial, and on Android validate network-specific NSD and callbacks across Wi-Fi/VPN changes at supported API levels. Report unavailable target checks explicitly. Never use an all-interface fallback.

Linux and Pixel 4a each displayed the deployed worker in the real Cluster view. The wired HTTP check returned the specified JSON 401 and an unknown resource returned JSON 404. The ungranted Docker address refused the connection. Disabling the grant withdrew DNS-SD and closed its old port. Restoring the wired grant republished the service. Roaming, physical controller and additional OS checks remain open.

- [x] Present live candidates as plus-and-hostname buttons, open an unpaired node detail view, and show claim eligibility. Resolve transient destinations at activation and verify narrow and wide layouts. Trusted enrollment depends on identity setup.

## Standalone Linux worker updates

- [x] Reuse the Linux release validator for the worker artifact, with persisted headless defaults and request-driven scheduling including anonymous responses. Exercise success, failure, suppression, manual override, promotion and restart. Preserve desktop update behavior.
- [x] Document the owner commands, quiet-node semantics and subsequent pool queue, drain and rejoin gates in the roadmap.

## Startup key setup and recovery

- [x] On startup inspect the current node identity. Give returning users a recovery warning, a private-key file chooser and explicit confirmation before generating a replacement. Stage and verify the selected pair, preserve legacy files and keep the same fingerprint on import.
- [x] Support masked password setup and unlock, capability-gated system credential protection, unattended fresh Linux workers, and local recovery. Verify actual startup, cancellation, restart, bad-password and mismatched-key paths.

Release 0.1.45 passed canonical delivery. The Linux GUI created and unlocked a password-protected identity after restart. An encrypted recovery copy retained its fingerprint on import to another node. A new headless worker retained its owner-only identity after restart. A disposable Secret Service keyring passed store, lookup and removal. On the Pixel 4a, the initial warning, system document picker, new-identity confirmation, password and Android protection choices were exercised. The real system authentication sheet opened and cancellation returned to setup. Successful owner authentication on the Pixel, Windows sign-in/ACL on native Windows, and native macOS Keychain enrollment remain unqualified. The Windows Go path was cross-compiled. Claiming remains disabled.

## Subsequent identity and enrollment work

- [ ] **Persist and recover a node identity.** Inventory all startup paths and legacy files. Add explicit storage format/version and distinguish missing, locked, usable and inconsistent states. Perform initial writes under the existing node lock. Test absent, partial, mismatched, revoked, invalid-permissions and legacy fixtures, concurrent startup, injected write failure and interrupted migration. Verify fingerprint and a signing challenge before and after each protection change. Keep recovery operator-driven.
- [ ] **Complete setup through real entry points.** Share the setup operation between GUI and daemon. Add first-run choice, masked passphrase confirmation, Settings controls for lock, unlock and conversion, and a local terminal flow for headless setup. Register eligible navigation and operations with the action catalog and verify keyboard, D-pad, pointer and native modal ownership. Keep passwords outside dictation, command history and logs. Exercise fresh roots with each default and opt-in, wrong password, cancellation, GUI-to-daemon restart while encrypted, and daemon-to-GUI restart while unencrypted.
- [ ] **Make inbound serving opt-in before adding any public route.** In shared runtime startup, decouple outbound clients, internal queries and the local administration channel from HTTP startup. Keep GUI roots client-only by default. Initialize unconfigured headless roots on their first eligible LAN. Persist activation and network/interface pairs, implement effective ingress checks and lifecycle cleanup as specified in the hosting policy. Update legacy listen flags, health probes, examples and smoke tests so an address argument alone cannot authorize serving.
- [ ] **Make activation usable locally.** Implement Settings → API configuration with unchecked pairs, an explicit enable action, Save/Cancel, saved versus effective addresses, unavailable-rule reasons and revocation. Provide equivalent Linux daemon CLI operations over the owner-only channel. Register the modal and eligible actions with the action catalog, retain local confirmation, and validate keyboard, D-pad, touch and narrow-screen focus.
- [ ] **Prove isolation from a second client.** On fresh Windows and Android GUI nodes and an explicitly disabled Linux service, verify zero listening sockets (including loopback) and successful outbound calls to an enabled peer. Save a loopback-only grant for local authentication tests. For the later network milestone, approve just a tunnel while home Wi-Fi is also connected, then independently grant and revoke home Wi-Fi. Probe the public-key and protected endpoints over each path on IPv4 and IPv6. Test alternate ingress to an approved local address, same adapter on a different network with reused addresses, VPN loss, restart, resume, Cancel, disable and a live stream during revocation. Require denied paths to return no API response and permitted paths to retain authentication. Record unsupported platform enforcement as inactive, with visible status.
- [ ] **Deliver usable caller authentication.** Implement local token issuance through the unlocked owner UI and account-restricted headless channel. Specify and test finite token lifetime, scope, revocation and restart behavior. Reject unauthorized socket/pipe clients. Wire a single authorization policy across the existing handler. Add the anonymous/authenticated root and public-key resource. Update every local caller and existing smoke check in the same checkpoint. Test the documented status/body/content-type matrix, missing and corrupt manifests, malformed/expired tokens and concurrent requests. Inspect diagnostics for secret leakage using synthetic credentials.
- [ ] **Prove the first local milestone on Linux and Android.** On the Pixel 4a, use a Keystore wrapping key with biometric authorization. Test success, cancellation, unavailable authenticator, invalidation and passphrase recovery. On both platforms show anonymous lookup with a locked key, denied protected access, successful authorized query and failed token reuse after restart. Check that HTTP traffic alone never prompts the owner. Measure unlock latency and memory on the Pixel before settling encryption parameters. Exercise Linux headless unattended and locked reboot paths.
- [ ] **Qualify each desktop unlock option.** Implement the platform adapters behind the shared wrapping operation. Test unlocked, locked and missing Secret Service in Linux and Steam Deck sessions, user-scoped DPAPI and restrictive ACLs under different Windows accounts, and macOS Keychain with user presence after app upgrade. Exercise fallback, OS enrollment removal and device-local credential loss. Record which OS/device/session was actually tested and leave unsupported native options hidden.
- [ ] **Verify cluster handoff with Phase 10 enrollment.** Use the same fingerprint in the trusted worker console, bootstrap HTTPS projection and signed device record. Verify on two nodes that substitution or an expired challenge fails, that an enrolled peer can access its authorized scope, and that revoked peers and local bearer tokens cannot access protected network routes. Keep this milestone dependent on the roadmap's certificate, trusted directory, revocation and audit work.

## Claim a node and admit users (planned)

Bound to [Phase 10 user claims and node administration](../../ROADMAP.md#user-claims-and-node-administration). The original discovery release left Claim disabled. Claim is now available from discovered worker details using saved identities. Preserve offline use and the existing interface allowlist.

1. **Set up the person.** After the node-key step, resolve the local user signing identity independently of the device key. Support recovering the same user on another device. Prompt for a screen name only if missing, offer the equivalent local setup for a human using the CLI, and persist it in the local SQLite profile. An unattended worker needs no fabricated user. Settings can rename the user. Validate length, whitespace and control characters. Permit duplicate and changed names. Use the user-key fingerprint as the stable identifier in grants, future chat and scores. Show a short fingerprint alongside ambiguous names in administration.
2. **Make Claim one user action.** From the discovered host detail, confirm the target node fingerprint by comparison with the worker console or trusted SSH. Use HTTPS on an approved network/interface. The worker serves `GET /v1/auth/challenge` and `POST /v1/auth`. The final JSON includes the claimant’s user public key, screen name, originating hostname and node public key, target node and intended cluster IDs, challenge ID and signatures. Use a short-lived, unpredictable single-use challenge. Bind proof to the protocol version, operation, recipient and submitted metadata using a specified byte encoding; verify user and device possession separately. Return JSON on every outcome. Only public data and proofs cross the network. Existing device enrollment, certificate issuance and cluster authority checks still govern binding the target to the selected cluster. A later registration cannot move an already-claimed host.
3. **Commit the first admin exactly once.** Store node-local user records in SQLite keyed by user fingerprint, with display metadata, role, access state and audit timestamps. Keep the initial claimant fingerprint and cluster binding durable. In one transaction recheck admission policy, consume the challenge, verify eligibility for initial claim and record the outcome. Only the personal identity confirmed on the worker can become the first approved admin with access to all services offered by that node. Later distinct users start pending with zero service access. A repeated proof cannot replay; a fresh proof from the same user returns the existing record without duplicate notices or changed privileges. A blocked key stays blocked. Restart, demotion and deletion must never reopen first-admin election.
4. **Enforce decisions at the node.** A verified user can establish a short-lived authenticated session and inspect their own status. Check current node-local approval and scope on every protected service call; require current admin authority for administrative changes. Cluster → node detail lists authenticated users, screen names, fingerprints, role and pending/approved/blocked status. Admins approve access, block it, promote approved users to admin, and demote admins. A block invalidates active access and pending credentials. Preserve at least one approved admin, and recover lost admin credentials through an owner-local process. Record administrative changes without logging credentials or private payloads.
5. **Open or close new registrations.** Give admins a persistent switch on that node’s Cluster screen. Closing stops first-time proofs from creating new user records, approval notices or pending clutter, including challenges issued before closing. Returning known users can still authenticate under their existing policy. Existing pending users stay pending and blocked users stay blocked. Opening or closing registration does not alter listeners, network grants or independently exposed provider APIs. Document whether each service is reachable directly; where Apparat approval must govern all access, require a private provider listener or equivalent provider-side enforcement.
6. **Reuse the name deliberately.** Future chat shows the current screen name of the authenticated sender. On first eligible STMPCK score submission, ask whether to publish scores with this screen name. Default to local scores until affirmative opt-in. Keep leaderboard participation and screen-name editing in Settings. Declining creates no public score or repeated prompt; switching it off stops future submissions. Define treatment of previously published entries before enabling publication.
7. **Test the whole path.** Race two first claims and verify exactly one approved admin. Cover copied public keys, expired/replayed proofs, changed hostname/name/target/cluster, duplicate names, duplicate registrations, restart, blocked-user retry and last-admin protection. From two real clients demonstrate pending denial, approval and service use, promotion and admin action, immediate block, closed admission and known-user reauthentication. Verify that renaming preserves grants, a declined leaderboard prompt sends nothing and a new device using the same user key retains its identity. Exercise screen-name onboarding, accessible Cluster controls and action-catalog availability on narrow and wide layouts.

**Shipped bootstrap decision.** On the host console or through trusted SSH, inspect the worker fingerprint with `apparatd trust-host` and confirm the intended personal fingerprint with `apparatd trust-host OWNER_FINGERPRINT`. Compare the worker identity at first connection. Subsequent connections pin the signing key across leaf renewal. A different signing key requires manual review on the client. Existing workers also need local owner confirmation before exposing provider operations. The installed worker’s owner was matched to the existing desktop identity before the private-clone acceptance test.

For implementation checkpoints, run checkout identity before edits, package and race tests through the build gate, documentation and navigation checks, then the canonical no-flag build. Record eligible artifacts and GitHub readback. Record physical Pixel validation as pending if unavailable. Promote local functionality independently of later cluster work. Close the full plan when each claimed platform and network behavior has acceptance evidence or an explicitly recorded deferral.

The [personal cluster execution plan](2026-11-22-15-00-00_personal-cluster.md) governs portable user pairing, user-owned claims, SQLite policy and the initial queue slice.

Worker claiming uses the existing unlocked credentials directly from discovery. The host-confirmed owner’s verified login establishes ownership. Personal app pairing uses five-minute requests in the Cluster tab.

- [x] Phase 10 worker discovery ends after the first committed claim. Verify withdrawal, authenticated endpoint continuity and saved-host resolution after restart. Keep personal identity pairing separate from the signed worker login.

- [x] Phase 10 provisioning reserves the installing admin before enabling the Linux worker service. The persistence regression exercises matching retries, conflicting reservations and concurrent signed claims. Release acceptance includes provisioning big-ai.

Repair desktop personal launch unlock in the node/personal identity phase. Read existing device-wrapped credentials after system unlock on Linux, preserve desktop provider references, and enforce the wrapping policy inside identity setup for every caller. Verify desktop and Android fixtures across fresh launches.

### December 20 · Phase 10 evidence by boundary

| Boundary | Verified in isolation on 0.2.11 source | Still open |
| --- | --- | --- |
| Device identity | TestSetupContinuity, TestMissingPointerOnlyOffersRecovery and TestDeferredDeviceUnlock cover restart, missing state and waiting for OS unlock. TestMeshWorkerPortRecovery rejects a changed pin. | Cross-platform recovery through rendered entry points |
| Anonymous discovery | Prior claimed-worker withdrawal evidence above | Full browser expiry, suspend and network-change matrix |
| Authenticated network | TestTransitWithdrawal closes both accepted and listening loopback sockets when the grant or active profile disappears. TestWorkspaceSessionBoundary checks anonymous, expired and incorrectly bound sessions. | Physical listener census on Windows and Android, full local token lifecycle |
| Read-only loopback HTTP | TestLoopbackOnlyAndShutdown rejects non-loopback bindings and closes the Phase 8 listener. | Cross-platform startup defaults |
| Private daemon client | TestPersonalSessionBoundary checks consent and lease withdrawal. TestEnrollmentBoundary restricts the pairing session. | Independent accounts and compatibility across releases |

### December 21 · Phase 10 and Stage 0.5 discovery continuity

Exercise the transient candidate lifecycle before authenticated routing. Check duplicate and malformed names at capacity, goodbye, expiration after sleep, callback delivery after dismissal and a switch between two networks sharing an interface name. Prevent a delayed selection, trust answer or resolver response from carrying over to a replacement browse session. Preserve direct manual endpoints and saved-worker pin checks. Verify the embedded Linux adapter, portable browser, Android state and shared command provider with isolated fixtures. Use the canonical build for the Pixel and worker checks. Record physical platform gaps separately.

The 0.2.24 Pixel showed no inbound Apparat sockets across two foreground snapshots. The existing data root does not establish fresh-install behavior. BrowserTest reproduced the drop from 128 to 127 hosts on a duplicate. TestDiscoverySessionReplacement reproduced two command candidates for one name. Both passed after correction. Two race runs passed exact expiry, malformed records, goodbye, capacity, cancellation and lost interface checks. LanRecordsTest on Temurin 21 passed withdrawal, pause and replacement with the same name. Physical OS suspend, VPN roaming and fresh Windows and macOS checks remain open.

### Phase 10 · Pixel system Back from discovery

On 0.2.25 Android registered scoped discovery on entry, withdrew it on pause and started a fresh listener on resume. System Back then left the activity instead of returning to Cluster Devices. Route the device request through the existing HUD Back behavior, preserving the peer page, modal and editing precedence, split pane and root exits. Repeat on Pixel after delivery and compare with the visible Back control.

TestDiscoveryDeviceBack reproduced Android declining the second navigation step at width 390. Both race runs passed at 390 and 1280 after consolidating the HUD handler. The normal Activity exit remains available at the root. The physical 0.2.25 pause and resume on Azula had no local candidates.

**Pixel 4a, 0.2.26 (208), 04e4968.** Confirmed Add New Device immediately below Cluster Devices. On Azula, backgrounding removed the scoped Android listener. Returning installed one fresh listener. System Back, the visible Back button and a held Escape each restored the list and withdrew the listener. Android recorded four starts and four stops across these checks. No candidates were advertised on this network. Positive roaming, actual device sleep and other operating systems remain separate verification.

### Phase 10 · Recovery on another subnet

Verify that recovery using a saved hostname on the stable worker port cannot change the pinned identity. Reject mismatched candidates before personal login. Keep known explicit endpoints usable and recheck the original registration before a delayed endpoint update. See the Stage 0.1–0.3 cluster checks for the shared evidence.

### December 22 · Worker name and interface recovery

The console probes bounded system name results before login, preserves existing trust on a wrong answer and checks participation and conflicting bindings before recording an endpoint. The Go LAN resolver binds a matching IPv4 address and closes on cancellation. Three race runs of discovery passed with overlapping prefixes, a secondary address, a down interface and 13 SRV cases. See [the recovery evidence](../../journal/2026-12-22.md#saved-address-recovery-and-discovery). Live roaming, listener defaults and token lifecycle remain separate.

[0.2.34](../../journal/2026-12-22.md#0234--delivery-and-recovery-evidence) passed authenticated read-back and on-device qualification. The new component field check passed, including the previously missing provider and project fields. OpenAPI path parameters and references resolved. Physical endpoint changes remain unproved.

### December 22 · Phase 10 local identity and authenticated loopback REST

Bind this checkpoint to the roadmap’s local identity and authenticated loopback REST section and the README hosting rule. Eliminate implicit diagnostic startup in terminal chat and the address-only configuration path. Scope the first Linux diagnostic listener to the explicitly approved loopback pair and local owner channel. Check anonymous lookup, read scope, lock and restart invalidation, malformed credentials, grant withdrawal, outbound-only operation and contract conformance. Keep GUI issuance, physical cross-platform and roaming checks distinct.

TestLocalDiagnosticService passed on a private Linux runtime through its real owner socket. It rejected unapproved access, served the same fingerprint through restart, rejected the old credential, supported locked lookup and closed the listener on withdrawal. TestLocalDiagnosticOwner checked a separate encrypted installation, including personal lock and re-entry. TestLocalDiagnosticManifest rejected missing, revoked and corrupt device manifests. TestContractRoutes checked eight response projections. TestTerminalClientOnly sampled the process’s own listening descriptors during chat and listing. TestTerminalConversation separately verified outbound traffic. The Linux command path requires an existing desktop or managed worker service. GUI issuance, other platforms and physical identity migration remain open.

### December 22 · Phase 10 packaged diagnostics

The [0.2.36 delivery](../../journal/2026-12-22.md#0236-delivery-and-compatibility) exercised a temporary Linux installation through the public CLI. Both status clients worked across the upgrade. Unsupported issuance and absent permission failed closed. The public fingerprint survived restart. Old tokens failed after rotation and restart, and withdrawal stopped listening. Keep native UI issuance, other platforms and physical interface changes open.

[Native Linux GTK verification](../../journal/2026-12-22.md#v02-and-v11--native-personal-session) passed with password-protected disposable keys. Both wrong passwords and withheld client consent failed closed. The detached user locked. Both credentials worked after a restart. The test environment had no system keyring.

### December 22 · Phase 10 Linux owner review

Extend the existing local diagnostic contract to the approved Linux personal display. Confirm rotation in a daemon-owned prompt, bind the read credential to both uninterrupted unlock sessions and keep its value out of the display protocol. Verify consent, withdrawal, lock, stale actions, transport isolation and keyboard operation. Preserve account-only headless operation.

- [x] Verify Linux personal review, native keyboard handling, lease separation and read revocation [in isolated tests](../../journal/2026-12-22.md#concurrent-workspace-capture-and-linux-api-review). Keep packaged and other platform checks separate.

[Native Linux recovery](../../journal/2026-12-22.md#native-recovery-supervisor-refresh-and-update-interruption) preserved the same device fingerprint and encrypted owner bundle after separate interruptions. Wrong credentials and file permission denial did not overwrite the owner. This covers the isolated Linux password path.

### December 22 · Phase 10 · Android socket snapshots

On the [upgraded Pixel](../../journal/2026-12-22.md#pixel-frame-and-listener-controls) with setup cancelled, the running app UID had no TCP or UDP sockets in either IP family on 0.2.39 or 0.2.40. The separate fresh-install, authorized outbound and authenticated inbound checks remain open. Never clear the operator installation to simulate a new identity.

### Phase 10 · Linux administrative CLI

Verify each administrative help route is safe on an empty installation. Scope single-rule changes to the target rule and preserve unrelated active grants. Exercise disabled, unavailable, inbound-only and transit selections in the discovery tests. Keep live service grants unchanged.

[Linux system unlock and CLI results](../../journal/2026-12-22.md#stage-07a--cli-and-linux-system-credentials) verified signed 0.2.41 binaries on a synthetic Xvfb session with an unlocked, missing and locked Secret Service, including personal lease release and noninteractive retry. The separate worker namespace verified denied access before grant and after withdrawal and stale tokens on restart. Native Steam Deck, Windows and macOS qualification and a fresh Android identity remain open.

### Phase 10 · Anonymous discovery on overlapping networks

Verify the incoming interface on each DNS-SD answer in both the transient browser and the saved worker resolver. Record native and simulated platform coverage in the journal. Continue to treat a valid record as a candidate only.

[TestDiscoverySelectorRoutes and Back](../../journal/2026-12-22.md#phase-10--discovery-selector) verified the existing selector and shared navigation. Physical network and enrollment evidence remains separate.

### Phase 10 · Bootstrap listener launch race

Check the anonymous JSON response and isolation from diagnostic routes, including a delayed listener child that starts after a grant is removed. Require the current rule before bind and activation and verify a denied child never advertises. Cover incoming and transit changes separately.

The [bootstrap contract and launch checks](../../journal/2026-12-22.md#phase-10--delayed-listener-startup-and-bootstrap-contract) passed on loopback and mocked bind and activation. The [system unlock exercise](../../journal/2026-12-22.md#v01-and-v11--recovery-after-native-linux-unlock) verified recovery on the same daemon and credential loss on restart. Physical denied-interface service browsing remains open.

- [x] Verify [foreground discovery and Back on the Pixel 4a](../../journal/2026-12-22.md#pixel-4a--foreground-discovery-on-0241) without app-owned listeners. Wi-Fi replacement, reverse hosting and live discovery of a consenting peer remain separate.

### Phase 10 · Same-identity enrollment retry

Follow the personal-cluster recovery exercise after an interrupted local save. An existing device or person must never be replaced to retry a transfer. Verify explicit fresh approval, user and receiver checks, password failure, directory rollback and restart behavior. Preserve the existing relay-only restriction.

The [interrupted enrollment exercise](../../journal/2026-12-22.md#phase-10--local-enrollment-save-interruption) reproduced the existing command refusal and passed three race rounds after adding a public retry record. Existing unmarked installations cannot prove an interrupted save.

[The signed Linux diagnostic token](../../journal/2026-12-22.md#phase-9--signed-linux-diagnostic-expiry) worked at 294 seconds and was denied at 301 seconds. This private listener test leaves the physical platform matrix open.

### Phase 10 · Independent interface controls

- [x] Verify the [anonymous bootstrap and advertisement matrix](../../journal/2026-12-22.md#phase-10--bootstrap-and-dns-on-two-linux-networks) from two separate client networks before grant, during route loss and restoration and after withdrawal. The Linux guest used a profile ID fixture. Physical roaming, reverse hosting and other OS checks remain open.

### Phase 10 · Boundary review on 0.2.56

Use the [release race selection](../../journal/2026-12-22.md#phase-10--identity-and-policy-on-0256) together with the physical and package evidence below. This updates the December 20 assessment. A passed isolated row covers only the named behavior.

| Boundary | Verified | Open |
| --- | --- | --- |
| Device identity | Missing pointer, malformed state, failed write cleanup and recovery tests. [Linux native restart and credential loss](../../journal/2026-12-22.md#v01-and-v11--recovery-after-native-linux-unlock) [Linux GUI and terminal continuity, missing pointer and portable recovery](../../journal/2026-12-27.md#offline-password-change-and-native-linux-recovery) | Protection conversion and recovery across remaining OS entry points. Native Steam Deck, Windows and macOS qualification. |
| Anonymous discovery | Browser cancellation, expiry, goodbye and duplicate suppression. [Two Linux networks](../../journal/2026-12-22.md#phase-10--bootstrap-and-dns-on-two-linux-networks) and [foreground Pixel browsing](../../journal/2026-12-22.md#pixel-4a--foreground-discovery-on-0241) | [Locked wake](../../journal/2026-12-26.md#pixel-screen-sleep-and-locked-wake) confirmed listener withdrawal. [Linux interface withdrawal](../../journal/2026-12-27.md#multicast-withdrawal-on-an-active-link) passed. Verify unlocked resume, roaming with the same address, native mobile multicast denial, reverse hosting and other platforms. |
| Authenticated network | Pinned claim, expired workspace sessions, denied implicit transit and grant withdrawal. [Separate Wi-Fi control](../../journal/2026-12-22.md#0256-delivery-and-terminal-handoff) | Changed physical endpoint, overlapping interfaces and full platform ingress matrix. A successful TCP connection cannot prove session authentication. |
| Loopback diagnostics | Locked manifest lookup, protected owner reads, credential rotation, restart and [observed expiry](../../journal/2026-12-22.md#phase-9--signed-linux-diagnostic-expiry) | [Android shell and Linux client runtime](../../journal/2026-12-27.md#fresh-client-and-disabled-worker-sockets) sampled. Fresh Windows and installed Android Activity listener census, native local issuance and OS credential recovery. |
| Private local client | [Two Linux accounts](../../journal/2026-12-22.md#v02--two-linux-accounts-on-0246), enrollment confinement and [mixed Linux clients](../../journal/2026-12-22.md#0256--model-replay-and-mixed-linux-clients) | Other native clients and remaining M3/M5 session and listener checks. A display lease is separate from an HTTP credential. |

### Phase 10 · Ordering recovery after device loss

[Two isolated installations](../../journal/2026-12-24.md#routed-ordering-recovery-and-review-lifetime) used a restored synthetic owner and different device keys. Both the existing authorization and fresh login failed for the explicitly revoked device. Check the [API description](../../docs/api.md#pinned-worker-api) and nested proposal fields with TestWorkerSchemaFields. The [Android listener census](../../journal/2026-12-24.md#0261-delivery-and-bridge-baseline) was unavailable through the system shell and remains open.

### Phase 10 · Linux terminal completion and client-only setup

The [fresh terminal failure](../../journal/2026-12-24.md#phase-10--fresh-terminal-setup-failure) affects first-run identity and explicit network selection in V11 and Stage 0.4. Require successful unlock before reporting completion, prepare private database storage for an initialized node and preserve earlier grant choices. Verify cancellation, wrong and valid passwords, client-only selection and existing-identity recovery through the Linux entry point. Keep unattended installation behavior unchanged.

[Linux CLI and discovery tests](../../journal/2026-12-24.md#phase-10-and-v11--linux-client-only-selection) covered encrypted generation, client-only setup, interrupted selection, unlock outcomes and fingerprint continuity. Retain independent desktop conversion and native platform checks.

[Signed standalone startup](../../journal/2026-12-24.md#0264-delivery-and-locked-linux-startup) and [recovery copy](../../journal/2026-12-24.md#0264-terminal-recovery-copy) passed in a Linux network namespace. The operating system credential and hardware checks remain separate.

### December 24 · Phase 10 · Overlapping IPv4 links

- [x] Check saved candidate rejection and interface selection with the [Linux namespace test](../../journal/2026-12-24.md#stage-02-and-03--live-sockets-on-overlapping-virtual-links). The same address and service instance resolved to different ports. Expiry, either link down, restored ambiguity and both links down passed three times. Physical roaming and non-Linux platforms remain open.

### Phase 10 and V21 · Lifetime of worker identity checks

Bind the manual worker probe to the endpoint being reviewed and each trust choice to its live question. Reject stale actions after editing the endpoint or leaving and reopening the same worker. Verify both widths with injected trust dialogs and keep pairing and worker authorization separate. No live grant changes.

For CL-05.replacement exercise the full runtime through a temporary old and new worker. Change the registration or withdraw access while the question is visible. A stale answer must leave the current registration in place. A fresh administrative review of the same cluster can accept the new pin. Recheck immediately before login and at local commit.

[Worker trust review](../../journal/2026-12-24.md#stage-02-and-v21--lifetime-of-worker-trust) reproduced stale endpoint and fingerprint choices at two widths and invalidated three delayed runtime approvals in disposable installations. Keep the independent administrator path, other platform listeners and physical roaming open.

### Phase 10 · Independent administrator confirmation

Use distinct temporary owner and administrator identities and three disposable workers. Show that the non-owner cannot approve replacement without a trusted administrator connection to another peer. Compare an unavailable peer, ordinary membership, live admin, and a role withdrawal while the question is visible. Recheck the saved worker after each decision.

[Packaged 0.2.68 testing](../../journal/2026-12-24.md#0268-delivery-and-worker-replacement) found that Keep disconnected surfaced a generic local failure. Preserve the refusal and a superseded review as distinct safe outcomes across the attached display, retain failure semantics, and never forward arbitrary backend error text. Recheck the packaged refusal and acceptance.

[Independent confirmation and attached claim results](../../journal/2026-12-24.md#independent-confirmation-and-attached-worker-review) cover changing administrator authority on isolated workers. No live replacement.

[0.2.69 packaged comparison](../../journal/2026-12-24.md#0269-delivery-and-attached-comparison) verified refusal, retry and replacement with isolated Linux workers. The Pixel required biometric unlock after qualification.

[December 25 worker checks](../../journal/2026-12-25.md#worker-listener-and-model-inventory) confirmed the three listener scopes and 19 configured native contexts. No model was loaded. Provider scope and live capacity remain separate checks.

[Entry point recovery](../../journal/2026-12-25.md#0276-delivery-and-entry-point-recovery) passed in both directions using disposable Linux identities. [Concurrent idle samples](../../journal/2026-12-25.md#concurrent-idle-controls) cover the locked Pixel and two idle bridges.

### Phase 10 · Owner identity after ordering recovery

Test the limits of lost-device recovery with disposable identities. After worker handoff and device revocation, close registration and compare a different personal key with the same name and a restored owner on a fresh installation. Check the signed policy head and original owner. Do not substitute another owner or change the trust rules.

[Closed registration after recovery](../../journal/2026-12-25.md#device-revocation-and-the-owner-key) distinguished a new key from another installation with the same owner key across three race runs. Personal key rotation and recovery from actual compromise remain open.

[Superseded fixed port](../../journal/2026-12-25.md#superseded-fixed-port) reproduced a login escaping a rejected registration update. Three private network runs now rejected the stale result and recovered through the relay and LAN. The [unlock checks](../../journal/2026-12-25.md#node-and-display-unlock) distinguish display lifecycle from physical authentication. Keep live endpoint migration open.

For Phase 10 and M0 / V17–19, verify SH-03.documents and SH-03.password during Android identity setup. Bind recovery picker results to the original setup operation and Activity. Exercise cancellation, repeated delivery, interrupted setup and Activity recreation with disposable inputs. Do not use a production recovery file. Keep installed-device validation separate from callback fixtures.

[Android recovery results](../../journal/2026-12-25.md#android-recovery-results) passed one-shot ownership and cancellation with synthetic data. Added SH-03.documents and SH-03.password records. Keep real file-provider writes separate from the normal upgrade check.

[0.2.85 delivery](../../journal/2026-12-25.md#0285-delivery) qualified the installed Pixel and restored the native unlock prompt. No personal credentials or recovery documents were used. Both bridges remained available during the [worker replacement](../../journal/2026-12-25.md#physical-receipt-continuity).

Phase 10 · [Repeated network checks](../../journal/2026-12-25.md#route-expiry-with-queued-jobs) exercised overlapping names and addresses on virtual links and an isolated worker port change. Keep physical endpoint movement open.

Phase 10 and Stage 0.2 · [Same address on a different prefix](../../journal/2026-12-25.md#same-address-on-a-different-prefix) covers selected IPv4 subnet changes, multicast loss and independent resolution on overlapping virtual networks. SE-03 records distinguish interface edits from observed listeners. Keep physical migration and platform listener checks open.

[Network review after an uncertain save](../../journal/2026-12-25.md#network-review-after-an-uncertain-save) requires a fresh owner read before further edits after a failed response. Verified with a synthetic source at both widths. Physical policy withdrawal remains separate.

Phase 10 · [Upgraded Pixel socket census](../../journal/2026-12-25.md#locked-pixel-on-0298) covered the locked foreground process only. Fresh startup and active identity coverage remain separate.

Stage 0.2–0.8 · [Physical worker interface audit](../../journal/2026-12-25.md#physical-worker-interface-audit-on-02102) verified three device-scoped bindings, one per worker. Physical movement remains open.

Phase 10 and 13, Stage 0.2–0.8 · [Research receipt and socket checks](../../journal/2026-12-25.md#same-research-result-across-physical-networks) recovered the same result on LAN and after return to Azula. The upgraded Pixel had no sampled inbound listener. This did not move the worker.

Phase 10 · [Public REST on the workers](../../journal/2026-12-25.md#public-worker-rest-over-physical-lan) matched the independent public pins and anonymous denial on both bridges. [Exact-name discovery](../../journal/2026-12-25.md#physical-discovery-on-overlapping-interfaces) verified Ethernet replies, wrong-interface rejection and scoped Chromebase Avahi results. Distinct physical LANs with overlapping ranges and a moved endpoint remain open.

Phase 10 · Verify loopback authority during rapid network withdrawal and reinstatement, including a pending diagnostic approval and an issued token. Reuse the listener lifetime in Stage 0.4. No new grants or production policy edits.

[Linux diagnostic approval and regrant](../../journal/2026-12-25.md#linux-listener-continuity-after-reinstatement) reproduced an interrupted review issuing a token and verified rejection after the correction. This exercises private Linux roots, without changing live grants.

[0.2.106 packaged withdrawal and upgrade](../../journal/2026-12-25.md#packaged-loopback-withdrawal-and-recovery) · The Linux managed worker preserved its public key and inbound-only rule while rejecting the previous service token. All three reinstatements rejected the old token.

Phase 10 and Stage 0.2 · [Chromebase Apparat resolver](../../journal/2026-12-25.md#physical-apparat-discovery-on-chromebase) passed 18 address and pin comparisons on its single matching network. Worker movement and physical overlapping subnets remain open.

Stage 0.2 and 0.7 · [Pixel discovery suspension](../../journal/2026-12-25.md#physical-discovery-suspension-on-02107) verified listener withdrawal and distinct new registrations across Home and Projects on 0.2.107. Screen-off sleep, denied multicast and movement to another physical worker address remain separate.

Phase 10 · [Current native unlock coverage](../../docs/node-identity.md#current-native-unlock-coverage) distinguishes platform code from [tested sessions](../../journal/2026-12-25.md#phase-10-native-unlock-coverage). Keep the outstanding hardware rows open.

V07, V17 and Stage 0.2 · [Repeated Pixel discovery](../../journal/2026-12-26.md#pixel-discovery-across-repeated-background-transitions) withdrew the listener on Home and reopened it on six returns with the same process. The foreground and background controls used a locked personal identity.

V07, V17 and Stage 0.2 · [Pixel screen sleep and locked wake](../../journal/2026-12-26.md#pixel-screen-sleep-and-locked-wake) removed discovery at both Dozing samples and kept it closed behind Android’s lock screen. Verify foreground recovery separately.

Phase 10 · [Approval through first login](../../journal/2026-12-26.md#approved-transfer-through-first-login) passed with a restored personal identity, distinct installation and transferred worker pin in fixtures. [Concurrent first startup](../../journal/2026-12-26.md#concurrent-first-startup-across-worker-packages) installed one identity per root and refused partial or incorrectly permissioned state. Physical enrollment remains separate.

Stage 0.2 · [Discovery replay](../../journal/2026-12-26.md#discovery-after-the-local-grant-candidate) passed on private overlapping links, the Android registry on Temurin and the Linux display. Keep native platform and changed physical endpoint checks open.

V17 and Stage 0.7 · [Locked Pixel on 0.2.115](../../journal/2026-12-26.md#locked-pixel-on-02115) had no observed sockets in 61 samples. The phone retains its existing identity. Fresh Android setup is still open.

Stage 0.2 and 0.4 · [Chromebase worker identity](../../journal/2026-12-26.md#worker-identity-from-chromebase-on-02115) verified all three worker chains and anonymous inventory denial over TLS 1.3 while transit was unavailable.

Phase 10 · [Reverified physical policy signatures](../../journal/2026-12-26.md#reverified-physical-policy-signatures) checked each worker’s installed public identity against its signed console view, one profile and three approved bindings per worker. No new enrollment was exercised.

Stage 0.2 · V05–07 · [Saved worker discovery on Chromebase](../../journal/2026-12-26.md#saved-worker-discovery-on-chromebase) passed twice per worker from an incorrect previous address using actual LAN discovery and pinned TLS. No production worker moved.

Stage 0.2 and 0.4 · V05–07 · [Chromebase LAN listener recovery](../../journal/2026-12-26.md#chromebase-lan-listener-recovery) retained the overlay listener through two physical carrier losses. The LAN listener returned on the original address. A worker endpoint change and in-flight recovery require separate evidence.

Phase 10 · [Natural expiry with a running Project shell](../../journal/2026-12-26.md#natural-expiry-with-a-running-project-shell) verified two abrupt stream closures at 300 seconds and denial of the expired token on three protected reads. Fresh login recovered the same resource. Keep this worker credential distinct from the local diagnostic token.

Phase 10 · V01 and V04 · The Pixel shell persistence suite exposed two fixture logins relying on a usable system hostname. Assign names to disposable installations through SetHostname and rerun the Android and Linux suites. Preserve the actual hostname prompt and existing phone identity.

- [x] Phase 10 · V01 and V04 · [Android persistence and identity](../../journal/2026-12-26.md#native-android-persistence-and-identity-on-02118-sources) passed the two previously failing login fixtures and twelve portable identity cases. Desktop keyring policy was skipped on Android. Native biometric recovery remains separate.

Phase 10 and Stage 0.2–0.4 · Apply the same synthetic hostname setup to portable worker claim, workspace session, identity transfer and mesh negotiation tests. Run the complete Android HTTP suite with its API contracts on the authorized phone and Linux under race detection. Preserve normal setup, authentication and transport rules.

- [x] Phase 10 · [Android worker API and session boundaries](../../journal/2026-12-26.md#android-worker-api-and-session-boundaries) passed 26 top-level cases on the Pixel. The desktop Git backend subtest ran separately on Linux. These fixtures used isolated stores and local transports.

Phase 10 · [Real five-minute join](../../journal/2026-12-26.md#real-five-minute-join-between-steam-machine-and-chromebase) verified a distinct receiving device, restored worker pin and authenticated first worker read on Chromebase. Native production credentials and live cluster configuration stayed unchanged.

Phase 10 and Stage 0.2 · [Pixel and Steam Machine in both roles](../../journal/2026-12-27.md#five-minute-requests-between-the-pixel-and-steam-machine) verified real five-minute expiry, denial, block and approval through first login over USB with disposable identities. The graphical and live discovery paths remain separate.

### Phase 10 · Fresh client listener checks

- [x] [Sampled client sockets](../../journal/2026-12-27.md#fresh-client-and-disabled-worker-sockets) · Measure the fresh packaged GUI runtime from inside its own process on the Pixel. Use disposable roots, include a positive listener control and a separate pinned worker process, verify authenticated outbound inventory, close and reopen the owner and check foreground and paused states. Check Linux with hosting explicitly disabled. Keep the Android shell test distinct from the installed Activity, Keystore, Windows and the full platform matrix.

### Phase 10 · Offline device password change

- [x] [Offline terminal checks](../../journal/2026-12-27.md#offline-password-change-and-native-linux-recovery) · Under the existing owner lock, authenticate the active password-protected device key and confirm a replacement locally. Verify the staged file against the same signing challenge and manifest before atomic replacement. Preserve recovery copies and network configuration. Test cancellation, failed authentication, collision with another owner, legacy roots, restart and the actual terminal. Keep unattended and OS-protected modes separate from this operation.

### Phase 10 · Pixel unlock cost

- [x] [Android and Linux measurements](../../journal/2026-12-27.md#pixel-password-unlock-cost) · Measure the current password unlock with a synthetic saved identity and verify the public key at each restart. Record elapsed times, allocations and process memory on the Pixel. Compare a Linux control. Keep biometric, user input and Activity costs separate.

Phase 10 · The prior and current GTK clients accepted the same updated device password. Restored backup and unattended pointer recovery passed. [0.2.125 qualification](../../journal/2026-12-27.md#02125-delivery-and-desktop-continuity)

### Phase 10 and Stage 0.2 · Multicast withdrawal on a selected interface

- [x] On isolated Linux links, withdraw multicast without changing the IPv4 address, mask, name or device index. Check an existing browse, fresh browse and explicit worker lookup. Require no candidate after withdrawal, retain independent discovery on the other link and verify recovery after an explicit new selection. Preserve cancellation and loopback packet tests. Keep this distinct from silent network filters and the Android native service browser.

[Multicast withdrawal](../../journal/2026-12-27.md#multicast-withdrawal-on-an-active-link) passed on independent private links and a real Avahi pair. [Physical lookup](../../journal/2026-12-27.md#physical-discovery-with-two-linux-consoles) verified current pins on both Linux consoles.

Phase 10 · [Published discovery helper](../../journal/2026-12-27.md#02126-delivery-and-discovery-replay) terminated after multicast withdrawal. No Android native discovery behavior changed.

### Phase 10 and Stage 0.2 · Portable discovery expiry

ROADMAP first deliverable, browse nearby Apparat hosts. Verify the 30-second maximum in docs/node-identity.md when a clock adjustment moves time backward during a record lifetime and after a long sleep. Use synthetic times without changing device clocks. Preserve duplicate refresh, goodbye, capacity, interface scope and separate authentication. Keep Linux Avahi and mobile Activity qualification separate.

- [x] [Discovery expiry after a clock change](../../journal/2026-12-27.md#discovery-expiry-after-a-clock-change) verified the portable browser across sleep, backward samples and overlapping isolated links. Native macOS and Windows listener checks remain open.

Stage 0.2, 0.5 and 0.7 · [0.2.132 delivery and physical controls](../../journal/2026-12-27.md#02132-delivery-and-physical-controls) verified both listeners, worker continuity, the locked Pixel and five packaged handbooks. [Surface test execution on 0.2.132](../../journal/2026-12-27.md#surface-test-execution-on-02132) passed 288 of 289 named tests. Keep the authenticated editor, physical endpoint move and saved-account clone separate.

Stage 0.2–0.4, V05–07 · [Intermittent Chromebase gateway and VPN reachability](../../journal/2026-12-27.md#intermittent-chromebase-gateway-and-vpn-reachability) affected LAN and VPN while the daemon remained active. Reconfirm listener and path health independently before the next physical test.

Phase 10 · [Missing and incorrect Linux keyring entries](../../journal/2026-12-27.md#missing-and-incorrect-linux-keyring-entries) verified device-only recovery in one running Linux daemon and after restart with an isolated GNOME collection. Native mobile recovery remains open.

Phase 10 · [Linux device recovery after losing the system credential](../../journal/2026-12-27.md#linux-device-recovery-after-losing-the-system-credential) passed for the published 0.2.135 GUI and daemon with an empty collection, wrong recovery password and correct retry. Keep mobile recovery separate.

Phase 10 · V02 · [Personal backup between Steam Machine and Chromebase](../../journal/2026-12-27.md#personal-backup-between-steam-machine-and-chromebase) and [Lost Linux personal unlock entry](../../journal/2026-12-27.md#lost-linux-personal-unlock-entry) verified approved attachment and relock on 0.2.135. Keep Android Keystore and live user recovery separate.
