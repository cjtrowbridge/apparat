# Node identity and API access

The [0.2.1 authority model](architecture/daemon-client.md) separates daemon startup from personal sign-in. Follow [first run and adoption](lifecycle.md) for the target design. Current GUI procedures follow.

The GUI inspects the active signing identity on startup. If keys are missing, the modal explains that a returning user must restore the original private key to retain their cluster connections. Choose **Find existing keys** to open a legacy encrypted device key or a portable recovery copy. **Generate new keys** requires confirmation of the identity change. Cancel leaves signing locked and permits offline work. Existing encrypted keys go directly to password or OS unlock. Cancelling leaves signing locked. A damaged device identity offers restoration only. First-owner claiming requires the saved user and device identities.

Apparat verifies a new pair before switching a private `identity/active.json` pointer to its generation. The previously active files remain available for recovery. A surviving valid manifest constrains which key can be restored. The current implementation protects the private key with the existing Argon2id/XChaCha20-Poly1305 format. System enrollment uses a randomly generated secret protected by the selected OS facility. Save a password-protected portable recovery copy when offered, especially with device-bound protection. Moving the active directory alone may not transfer access to its system credential.

The following sections describe the wider Phase 10 design, including additional protection management, authenticated HTTP and enrollment.

## One signing identity per node root

The process that owns the node lock inspects the device manifest and private file before offering setup. Generate a device key only in a new root with both files absent. If setup was interrupted or the files disagree, report recovery required and preserve the evidence. For a valid existing identity, use its recorded format regardless of which executable starts. Opening the GUI on a daemon-created root, restarting, upgrading, or changing protection must preserve the fingerprint. The policy here applies to the node signing key. User identity, cluster CA, TLS leaf and WireGuard keys have separate lifecycles.

| First setup | Default and alternative |
| --- | --- |
| GUI | Ask for and confirm a masked passphrase. Offer an explicit unencrypted option. |
| Headless | Create an owner-only unencrypted key for unattended restart. Offer encrypted setup before first service startup through an interactive terminal with hidden input. When encryption is requested without an available secret, leave setup pending. |
| Existing node | Reuse the current mode. The daemon can run locked and serve a validated public manifest until the local owner unlocks it. |

Show the consequence of unencrypted storage at setup and in Settings. Anyone who reads the private file can impersonate the node. Create the directory and private file with owner-only access from the first write (0700 and 0600 on Unix, restricted ACL on Windows). Fail setup if protection cannot be established. Keep secrets out of SQLite, command arguments, logs and diagnostics.

## Encrypted storage and native unlock

Use a versioned authenticated envelope. Encrypt the signing key with a random data key using XChaCha20-Poly1305. Wrap that data key with a passphrase-derived Argon2id key using a fresh salt and independent nonce. Bind the node identity and format version to the authenticated data. Optional OS unlock protects another copy of the same data key. The password path remains usable after OS credential loss. For legacy files, unlock with the existing passphrase, derive the public key, and compare it with the manifest before migration. For changes of format, verify the staged replacement and its fingerprint before atomic promotion. Reject unknown formats. An incorrect password, cancelled prompt or crash must never generate a new identity.

Offer encryption and passphrase changes locally. Removing encryption requires a successful unlock and explicit confirmation. Retire superseded OS entries after the replacement is durable. Changing local protection cannot revoke copies already made of a plaintext key. An explicit lock or shutdown clears the active signing session and invalidates its tokens. Android retains the unlocked session while switching apps. Finishing the activity or ending the process releases it. When both identities use Android unlock, one device-key authentication unlocks both at launch. Previously independent Keystore credentials require one final separate personal unlock to migrate. Remote API requests cannot open an unlock dialog.

| Platform | Proposed integration and fallback |
| --- | --- |
| Android | Offer a Keystore wrapping key requiring user authentication and bind the unwrap operation to BiometricPrompt. Probe device and Android-version capability, including the API 23 floor. Cancellation leaves the node locked. On invalidation offer the Apparat passphrase and local re-enrollment. |
| Linux desktop and Steam Deck | Offer “Use system keyring” when a Secret Service provider is available. It may unlock with the login session. Test desktop and Gaming Mode separately. |
| Linux headless | Support unattended plaintext mode and explicit passphrase setup/unlock at a local terminal. An encrypted daemon starts locked after reboot. |
| Windows | Offer passphrase first, then opt-in user-scoped DPAPI with a restricted file ACL. Label this Windows sign-in. A Windows Hello claim requires a separately verified gesture-bound implementation. |
| macOS | Offer a device-local Keychain item with access controls requiring user presence and Touch ID where available. Verify packaged application access across restart and upgrade. |

All GUI targets retain passphrase unlock if native facilities are absent. Report native support per platform only after exercising it on that platform.

## API hosting policy

Inbound hosting and outbound client access have independent lifecycles. All GUI platforms start client-only. When a Linux headless service has no saved policy, it selects the first available hardware-backed LAN default-route profile and persists its exact rule. It retries while networking starts. With no matching affirmative grant there is no HTTP or HTTPS socket, public-key response, authentication message or API service advertisement. This includes IPv4 and IPv6 loopback. The in-process GUI and owner-only local administration socket remain usable to configure an inactive server.

**Settings → Network interfaces → Select network interfaces for Apparat to use** opens a Linux in-app modal. It also appears during first device-key setup. Select each network separately, including loopback or Tailscale if needed. Saved unavailable rules can be removed. Save applies the selection, an empty selection disables hosting, and Cancel discards edits. Reload after a conflicting change. A saved permission does not prove a listener is reachable. A worker administrator can open the same control under Worker settings. Retain console access before withdrawing the active path. Terminal identity setup offers the same first-install choice. See [connection checks](cluster-overlay.md).

Persist node-local hosting intent and approved pairs in SQLite. Unconfigured headless installations follow the same LAN initialization on upgrade. Preserve all explicit decisions including disabled and empty policies. A legacy listen address or existing cluster membership supplies no approval. The runtime owns one policy for bootstrap, authenticated routes, diagnostics, and future provider streams. Before accepting or advertising traffic, require hosting enabled, an exact match to an approved network **and** interface, and eligibility for that transport. Never bind wildcards. Scope ingress to the approved interface as well as the local address, using platform-supported socket or network controls. A local IP, adapter name, SSID or private subnet alone cannot establish the approved network. Use a stable platform network/profile or tunnel identity and verified interface association; when the platform cannot distinguish or enforce the pair reliably, leave it inactive and explain why. Treat loopback as its own local-only pair.

Reconcile on startup, resume, VPN changes, roaming, address changes and policy edits. Invalidate affected sockets, accepted connections, long-lived streams and advertisements when permission or network identity is lost. Revalidate the actual ingress path when admitting connections and suppress serving while network state is uncertain. Failures must never broaden the binding. A network grant only selects where the API can listen; cluster authentication and operation-specific authorization still control who may use it. Future LLM serving on Windows or Android follows these same gates.

## Local network discovery milestone

Use DNS-SD over link-local mDNS with service type `_apparat._tcp.local.`. Publish an instance label, service port and protocol version after the explicitly granted bootstrap listener is ready. The workstation installer reserves its verified personal fingerprint over trusted SSH. Only a signed login for that user can establish the first admin. Headless workers stop publishing the browsing PTR once their first claim commits. Direct SRV and TXT lookup by saved hostname continues on the granted interface. A restart reads the durable claim before publishing. Minimize TXT data. Withdraw the advertisement and stop serving on grant removal, loss of the network or shutdown. This narrow bootstrap exception precedes enrollment; the full diagnostic handler and authenticated network operations retain their later gates.

Opening Local network discovery starts a cancellable browse on a user-selected local network. Leaving the screen stops it. Browsing requires neither inbound API activation nor advertising this client. Show searching, empty, permission-denied, unavailable and discovered states. Associate results with their receiving interface, expire stale entries, suppress self and bound untrusted labels and result counts. No automatic URL fetch or membership write. Link-local multicast can be unavailable across VPNs or isolated Wi-Fi; report that condition without widening the search or requesting router port mappings.

## Caller credentials and network boundaries

On loopback, the operator can issue a short-lived opaque bearer token after local unlock. For an unencrypted daemon, an owner-restricted Unix socket checks the connecting account before issuing a token. Use an equivalently user-restricted named pipe on Windows if headless administration is supported there. An encrypted node additionally requires an unlocked local owner session. Generate tokens with a cryptographic random source, retain only a verifier, expiry and local read scope in memory, and accept tokens only in the Authorization header on loopback. Expire them on timeout, lock or restart. The ordinary HTTP listener cannot mint a token.

A discovery result supplies a candidate identity. On the worker console or over trusted SSH, run `apparatd trust-host` to inspect the worker fingerprint. Compare it with the GUI and use `apparatd trust-host OWNER_FINGERPRINT` to authorize the intended personal identity locally. Login uses the saved user and device keys, a fresh challenge and the verified worker TLS connection. The device signing key anchors TLS leaf renewal. A change of signing key requires manual approval on each connecting installation. The local diagnostic listener, scoped bootstrap routes and protected worker services have separate access rules. [Worker authentication and available routes](api.md#pinned-worker-api)

## Personal identity setup in the GUI

After unlocking the device identity, create a personal identity with a screen name and confirmed password, or restore the encrypted personal recovery file. The two recovery dialogs expect different file formats. Apparat verifies the signed profile before accepting a personal backup. Selecting an existing device backup in the personal dialog fails. A personal recovery file carries authority to act as the user after unlock and belongs only on personal devices.

The private file is `user-identity/user.json` under the app data root. Optional system unlock stores the password through the native credential adapter and keeps its local reference separately. Restoring a portable backup requires the original password. SQLite stores the signed public profile and a user-signed binding to this installation's device key. A screen name is a display label and does not identify an administrator. The headless runtime never starts this personal setup.

Selecting a discovered worker authenticates the already configured user and device with a fresh signed challenge. SQLite admits the personal identity explicitly confirmed through the worker console as the first admin. Compare the displayed worker fingerprint before accepting. A known worker must present its saved key on subsequent connections.

## Personal device pairing

Use an unlocked Linux desktop service with a personal display and a granted LAN transit profile. In Cluster → Add New Device, browse that profile and select **Pair another personal device** to advertise for five minutes. Check the sender key on the receiving installation before requesting your identity. Discovery supplies only a candidate address. On the Linux Cluster list, compare the request key with the receiving device using a trusted view of that device. Names and OS labels are self-reported. Approve only if both the device and purpose match. No codes are exchanged.

Each authenticated connection may have one active request. The sender allows four pending requests. Closing the connection, ending the last personal session, losing the grant or reaching five minutes ends the pending request. Deny permits a fresh request. Block persists locally for this device key across restarts and applies to both purposes. A block does not revoke an earlier transfer or an existing grant. A new key is a different installation.

Identity approval signs the encrypted portable bundle and saved worker pins for the certified receiver key. The receiver verifies the signature and password locally. The recovery password and system unlock references stay local. Relay approval only issues a signed public routing grant. See [bridge setup](cluster-overlay.md#adding-and-testing-a-second-linux-bridge).

## Worker administration and app replicas

After authenticating to a pinned worker, personal apps post a view revision and reader-specific queue cursors to `/v1/sync`. An unchanged batch returns an empty JSON object. Changes to worker governance return a signed snapshot binding the worker, cluster, user and device. The recipient verifies that signature and commits the new view and any removals to SQLite. Queue pages contain up to 64 visible transitions per pool. A changed snapshot arrives before queue catch-up. Apps reduce repeated network activity by coalescing triggers, using the policy interval and backing off on errors. A confirmed denial invalidates the reader's replica.

Worker administration uses the current worker's approved-admin projection. The original owner and ordering device can explicitly hand ordering to the worker. After that, approved administrators can submit policy edits with the current revision. The UI exposes admission, user roles, pool configuration and the polling interval. Pool tasks provides the hash-text service and checks the returned artifact digest.

Policy changes carry a revision. New administration clients also sign the active authority epoch. The installed worker fences a handoff in the same transaction that changes authority and appends its receipt. If the original ordering device is lost, the approved owner can select **Recover lost authority** on a paired device. This requires the same personal owner key and a currently authorized device. The worker checks the old authority, epoch, owner and current revision, countersigns the recovery, and advances the epoch. Apps verify the owner proof and worker countersignature when replaying that transition. Possession of a screen name or a different admin identity does not recover ownership. If the user private key may have been extracted, revoking a device alone is insufficient: another holder of that user key can authorize a new device. Preserve offline recovery material and treat owner-key compromise as a separate recovery operation.

Group membership expands into effective pool grants for submission, leasing, queue history and result retrieval. A pool defaults to 64 active tasks per user. An approved administrator may set a different limit from 1 to 4096. A submitted task retains its identity, prompt and result across exact retries. A worker draining for an update refuses new admissions and leases across all pools. A locally completed job carries a signed result receipt for its fenced attempt. Older results remain downloadable via the task API, with their original integrity digest; the signed-result UI requires a receipt.

Linux system unlock uses the desktop keyring on each launch. Existing personal unlock references wrapped by the unlocked device key can also be read. Desktop launches preserve both formats. Android retains its device-wrapping migration. Explicit password-only profiles still prompt on launch.

## Linux relay setup recovery

If **Protect your device identity** reports that system credential enrollment was cancelled or unavailable, check the Linux desktop session on the destination machine. Sign in there, unlock the default keyring and resume the same signed package with the same runtime directory. A keyring service can answer availability checks while its collection is locked. Check for a saved device identity before retrying generation. Preserve existing keys, grants and the first-run record. A headless worker reservation cannot complete personal desktop pairing.

A paired device receives encrypted personal data. Enter the recovery password in the receiving app when prompted. An unlocked session on another machine cannot supply that password. Once enrolled, an available device key and signed binding allow the daemon to relay while the personal identity stays locked. See [second bridge checks](cluster-overlay.md#adding-and-testing-a-second-linux-bridge).

## Transit identity

Follow [the interface procedure](cluster-overlay.md) before testing an intermediate peer. A routed connection has two trust checks. Each hop proves its device key with a node-certified TLS leaf and checks the neighbor against its local directory. GUI callers supply a user-signed device binding. A GUI relay requires the same personal identity, while a worker checks current access. Worker neighbors require membership. The original caller then verifies the final worker pin and signs in directly inside the stream. A saved directory may lag policy changes. Final worker admission remains authoritative. Stop on a changed key or denied operation. Withdrawing transit does not erase history or enrollment.

Promote a roster hint to the personal worker directory only after pin verification, approved login under the current identity and matching cluster and worker membership. Preserve previously known rows on a temporary read error only within the same unlocked identity. One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save.
