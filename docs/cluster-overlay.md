# Reaching a saved worker over Tailscale

On Linux a permitted [supervised daemon](architecture/daemon-client.md#a06--connectivity-and-authenticated-transit) can carry traffic after GUI exit. The 0.2.10 verification used a locked personal identity and an available device key. [Route qualification](verification/daemon-migration.md) covers relay loss and recovery.

## Using authenticated transit

On Linux open Settings → Select network interfaces for Apparat to use. The same page appears at first GUI setup and in Worker settings for authorized administrators. One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save. Explicit terminal selection on a new worker grants both functions too. Keep the intermediate daemon running with its device key available. The personal session may stay locked.

A phone on separate Wi-Fi can use its VPN to reach a Linux peer with both VPN and LAN access. The daemon checks the caller’s same-user binding and recognizes it through a direct pair or the destination’s signed directory for that installation. If a bridge disappears, keep Projects open for a fresh read or choose Refresh. A failed read never authorizes replaying a write. The phone needs the worker pin and a known neighbor whose device name resolves, for example via MagicDNS. The LAN worker needs its usual network grant. Check Cluster Status for a fresh **Connected via Apparat mesh** observation and read a project or queue from its owner. A second eligible peer with its own grant can take over when a new stream opens. There is no preferred gateway setting. Client-only installations initiate traffic. Only Linux currently accepts transit.

| Symptom | Check |
| --- | --- |
| Can ping a GUI but no route | Confirm the saved identity, matching name resolution from the phone, running app, interface profile and explicit transit permission. Check port 44572 for a conflict. A pre-mesh release cannot relay. |
| One worker missing | Check the intermediate peer's active directory and the LAN worker's listener on 44571. An old dynamic address can recover directly on that IP after pinned authentication. A changed IP may require local discovery. |
| Changed key or denied login | Stop. Compare the installation fingerprint independently and have the owner verify admission, revocation and service permissions. |
| Paused, stale or retrying | Verify the worker's intended participation and refresh its inventory. Loss of contact leaves membership and history intact. |
| Queue pending | Locate the session home or project owner, required validators and eligible executors. Check the job receipt before taking further action. |

Each Linux listener accepts up to 16 concurrent connections, including handshakes. Additional connections close immediately. A stream can carry up to 32 MiB in each direction and lasts up to five minutes. The relay rechecks authorization every two seconds. If the listener fails, the daemon closes its remaining streams before replacing the listener on a subsequent network check. After an interruption, check the owner receipt before retrying a change.

To withdraw a network clear its selection and save. This removes both services. Reload after simultaneous edits. Keep an independent access path when editing a remote worker.

## Adding and testing a second Linux bridge

1. Sign in to the Linux desktop that will run Apparat. For system unlock, check that the account’s default keyring is unlocked. A working SSH session or a visible forwarded setup dialog can coexist with a locked keyring.
2. Install the signed Linux desktop package using a separate node root. Initialize its own system-protected device key. For a dedicated bridge stop setup before importing an identity. Use [request-device](../cmd/apparatd/README.md#device-enrollment) with the enrolled desktop's public device fingerprint. On the enrolled desktop open Cluster, compare the requester key, verify **Join as a relay** and approve within five minutes. This grants only final hops to workers where the owner can currently demonstrate administrator access. The relay checks the caller key against the saved list and its signed owner binding. Each worker independently authenticates the inner connection.
3. On the new bridge save only the intended LAN and VPN profiles. Check the signed grant and refresh it through another approved request if worker addresses or callers change. A successful hop through the issuer can supply one signed alternate per worker to same-owner clients for 24 hours. Renew enrollment to issue fresh hints after expiry. Check the bridge can open each worker. Refresh the phone’s directory and check it knows both bridges. Confirm both names resolve on the phone’s VPN and that each bridge listens on its approved addresses. A discovered name alone cannot authorize a hop.
4. On separate Wi-Fi, rule out direct access to each worker. Start a fresh read of a [disposable project](workspaces.md#disposable-worker-project). Correlate the phone’s status with a live transit connection on one bridge and a matching read at the owner. During a controlled read interrupt that bridge, leaving the other available. Require fresh owner data through the other bridge without manual selection. Restore the original service and check both listeners before testing the opposite direction.
5. If a request was interrupted, check the owner’s receipt before resubmission. Reopen files to verify current contents. Use a new read to distinguish recovery from a cached screen.

In 0.2.21 the [route selector](../internal/app/mesh_routes.go) first tries a still-known successful neighbor for up to 30 seconds. Otherwise it tries GUI peers in device ID order, then a valid signed alternate if distinct, then worker peers in device ID order. Each search tries at most four eligible next hops within the remaining deadline. The initiating mesh dial has a seven-second budget. After failure, a search within five minutes starts after the last attempted peer if it remains in the directory. This gives later candidates a turn even when four earlier names are offline. Closing the process clears the retry position. Signed alternates persist separately. A valid announcement with the same or earlier expiry leaves the saved alternate unchanged. Connections already in progress need to reconnect. The [physical Files watch test](verification/current-plans-2026-12-19.md#two-bridge-recovery-on-0219) passed in both directions.

## Which connection a request uses in 0.2.12

| Caller | Lookup and recovery |
| --- | --- |
| Console opening a saved worker | [Worker paths](../internal/app/worker_paths.go) tries the saved and explicit alternate addresses, starting with the recorded alternate when selected. It then tries the same unicast IP on 44571 and finally authenticated transit. Each endpoint gets up to four resolved addresses, a four-second budget and 1.2 seconds per TCP dial, subject to the caller deadline. |
| LAN rediscovery | [Saved worker recovery](../internal/app/claim.go) asks [discovery](../internal/adapters/discovery/reconnect.go) for a new endpoint only after interrupted contact. Exactly one active multicast interface must match the old subnet. The console authenticates the expected worker, user and cluster before persisting an address. A changed pin or denied login stops fallback. |
| Projects, files and terminals | [Project hosts](../internal/app/project_hosts.go) opens the checkout owner. The [client cache](../internal/app/workspace_cache.go) reuses credentials for up to four minutes per user, device and host. Directory and terminal [subscriptions](../internal/app/workspace_live.go) request fresh snapshots after disconnection. A failed watch discards its cached client before retrying. Closing the view preserves a healthy shared session. Retry delays grow from one to thirty seconds and reset on a notice. |
| Inventory and global chat | [Inventory](../internal/app/inventory.go) limits refresh to four workers concurrently with a 25-second deadline per worker. [Planning](../internal/app/planning_hosts.go) checks protocol 2 and roster state before using peers. [Intake](../internal/app/inference_intake.go) records the turn before forwarding it to the session home, which controls transcript writes. |
| Worker votes and results | [Peer clients](../internal/app/inference_observer.go) check participation before reusing a pinned transport. [Peer routing](../internal/app/mesh_routes.go) tries the registered endpoint, stable port and then the mesh for roster members. [Delivery](../internal/app/inference_delivery.go) retains outstanding receipts. |
| Model setup | The administrative request can use the mesh. [Peer model copies](../internal/app/model_transfer.go) require a direct eligible source and a separate pinned client. If the source is unavailable, check its address and verified offer before retrying. |

A cached credential, a successful connection and a current receipt answer different questions. Verify an owner-side change or a new job result after roaming. The Pixel test saw a changed file after reopening it. An already open editor retained its previous text during the observation. For timing and remaining limits see the [recovery checks](verification/current-plans-2026-12-19.md#recovery-checks-shared-across-plans) and [transit protocol](api.md#apparat-transit-v1).

## Required mesh milestone

[Stage 0 of the active plan](../plans/current/2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md#0-automatic-authenticated-apparat-mesh) takes priority. Apparat must automatically find a path through authorized GUI or headless peers across approved networks. The primary test keeps the workers LAN-only and reaches them through Steam Machine from the Pixel 4a. Direct connections and operator-managed subnet routes remain optional alternatives. They cannot prove the mesh works.

## Connecting a Linux worker directly in 0.1.178

For a directly joined Linux worker, open Worker settings → Select network interfaces for Apparat to use. Select the Tailscale entry, save, and verify that TCP 44571 is available on that address. A port conflict prevents binding. Keep LAN grants if still required. A missing Tailscale entry means Apparat could not verify a running tunnel, its identity and its IPv4 address. The selector cannot install a VPN or approve routes. The phone remains an outbound client.

For an existing registration, use Worker settings → Alternate endpoint on each console. Enter host:port or [IPv6]:port. Verify and save requires the expected worker pin, cluster, user and administrator access. An empty value removes the alternate. The last successful path is preferred in memory. Each endpoint has a four-second connection budget. Only transport failures allow fallback. For first enrollment, use Add New Device → Worker host and port and compare the displayed fingerprint with the installation record. Multicast remains LAN-only. Cross-worker voting still requires mutually reachable roster addresses.

The separate-Wi-Fi Pixel had a VPN route to a desktop peer but used Wi-Fi for the worker subnet. The advertised subnet was different. No worker had a direct tunnel. The released direct-only path would require a reachable worker endpoint. The Pixel did resolve and reach Steam Machine over Tailscale, providing the first hop for the planned mesh. No temporary relay, router changes or broader listener grants were applied.

## Before these changes

The GUI stored one private LAN IP and port per worker. Three workers answered trusted LAN SSH and local Ollama checks. None reported a tailscale0 interface or a Tailscale executable. The fourth appeared offline and SSH timed out. A subnet router could still route a LAN address, but no off-LAN application session was verified. This does not establish a failure in Tailscale itself.

* In internal/adapters/discovery/linux.py, profiles can identify a running tailnet. Initial hosting picks a physical LAN. Each approved interface has a separate bound listener on port zero, assigned at runtime. The Tailscale listener skips Avahi publication. A MagicDNS name alone cannot tell a client the port.
* internal/adapters/persistence/claimed_workers.go keeps a single address per fingerprint. internal/app/claim.go tries it and falls back on transport failure. internal/adapters/discovery/reconnect.go requires a multicast-capable local interface covering the previous address. A client roaming to cellular can lose that route entirely.
* Projects and inventory share worker connection logic through project_hosts.go and workspace_cache.go. A failed cached connection can be evicted, but retrying the same LAN resolver cannot create an overlay endpoint. An unreachable required validator can also delay a claim after the GUI reaches one worker.

## Additional direct-path acceptance after the mesh milestone

1. Establish an operator-managed path. Use approved Tailscale membership on each worker with an explicit overlay listener grant, or an approved [subnet router](https://tailscale.com/docs/features/subnet-routers) to the existing LAN listeners. Check route acceptance, overlapping LAN ranges, grants and host firewall independently. Never expose Ollama or broaden existing Apparat ingress automatically.
2. Give each approved overlay listener a stable configured port with an explicit collision error. Support manual host and port entry for bootstrap. Retain LAN discovery. Share bounded authenticated endpoint updates by fingerprint, preserving explicit entries across restarts. Record scope, expiry, last success and failure per endpoint.
3. Use the same resolver for inventory, project reads, terminal sessions, chat and worker-to-worker traffic. Try the last successful path with a bounded connect budget and fall back on transport failure. Verify the expected pinned worker, cluster and user before caching. Stop on identity mismatch, denial or revocation. Invalidate failed clients on route changes. Never replay a mutation whose outcome is unknown.
4. Show the active path, last authenticated contact, service health and sanitized failure reason independently. Keep membership and validator policy stable during outages.

## Acceptance

From outside the LAN with Wi-Fi disabled, test the approved address and port, then pinned Apparat authentication, Projects, inventory, a read-only terminal operation and an isolated queued turn. Test worker-to-worker validation separately. Repeat after listener restart, LAN return, VPN loss, route overlap, denied grant, changed pin and revocation during a stream. Confirm no duplicate action, no credentials sent to a different identity and no unintended listener. Repeat on Linux and the authorized Pixel 4a. A Tailscale ping alone cannot qualify the application path.

## Targeted hash jobs

A requester sends a stable job ID to its pinned owner over direct HTTPS or the authenticated tunnel. An enrolled worker polls that owner separately and signs the hash result. The requester can lose its relay without changing the executor or owner. Reconnect to the same owner and inspect the same ID. An earlier local observation cannot establish current progress. See [device job recovery](api.md#direct-device-jobs) for permissions, lease expiry and retries.
