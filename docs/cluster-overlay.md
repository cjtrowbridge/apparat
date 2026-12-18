# Reaching a saved worker over Tailscale

## Findings from the December 17 review

The GUI stored one private LAN IP and port per worker. Three workers answered trusted LAN SSH and local Ollama checks. None reported a tailscale0 interface or a Tailscale executable. The fourth appeared offline and SSH timed out. A subnet router could still route a LAN address, but no off-LAN application session was verified. This does not establish a failure in Tailscale itself.

* In internal/adapters/discovery/linux.py, profiles can identify a running tailnet. Initial hosting picks a physical LAN. Each approved interface has a separate bound listener on port zero, assigned at runtime. The Tailscale listener skips Avahi publication. A MagicDNS name alone cannot tell a client the port.
* internal/adapters/persistence/claimed_workers.go keeps a single address per fingerprint. internal/app/claim.go tries it and falls back on transport failure. internal/adapters/discovery/reconnect.go requires a multicast-capable local interface covering the previous address. A client roaming to cellular can lose that route entirely.
* Projects and inventory share worker connection logic through project_hosts.go and workspace_cache.go. A failed cached connection can be evicted, but retrying the same LAN resolver cannot create an overlay endpoint. An unreachable required validator can also delay a claim after the GUI reaches one worker.

## Proposed sequence for Phase 10

1. Establish an operator-managed path. Use approved Tailscale membership on each worker with an explicit overlay listener grant, or an approved [subnet router](https://tailscale.com/docs/features/subnet-routers) to the existing LAN listeners. Check route acceptance, overlapping LAN ranges, grants and host firewall independently. Never expose Ollama or broaden existing Apparat ingress automatically.
2. Give each approved overlay listener a stable configured port with an explicit collision error. Support manual host and port entry for bootstrap. Retain LAN discovery. Share bounded authenticated endpoint updates by fingerprint, preserving explicit entries across restarts. Record scope, expiry, last success and failure per endpoint.
3. Use the same resolver for inventory, project reads, terminal sessions, chat and worker-to-worker traffic. Try the last successful path with a bounded connect budget and fall back on transport failure. Verify the expected pinned worker, cluster and user before caching. Stop on identity mismatch, denial or revocation. Invalidate failed clients on route changes. Never replay a mutation whose outcome is unknown.
4. Show the active path, last authenticated contact, service health and sanitized failure reason independently. Keep membership and validator policy stable during outages.

## Acceptance

From outside the LAN with Wi-Fi disabled, test the approved address and port, then pinned Apparat authentication, Projects, inventory, a read-only terminal operation and an isolated queued turn. Test worker-to-worker validation separately. Repeat after listener restart, LAN return, VPN loss, route overlap, denied grant, changed pin and revocation during a stream. Confirm no duplicate action, no credentials sent to a different identity and no unintended listener. Repeat on Linux and the authorized Pixel 4a. A Tailscale ping alone cannot qualify the application path.
