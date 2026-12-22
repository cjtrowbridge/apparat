# Private local client adapter

This Linux adapter separates display access from authorized personal operations. It is not a general remote API. It requires a daemon-held root lock, a private user directory, matching peer UIDs, an expected installation ID and a scoped secret provisioned to both sides by the caller. Only the explicit desktop service publishes this temporary capability automatically. Never reuse a device or user signing key here.

- `wire_linux.go`: Bounds length-prefixed messages and authenticates the session challenge and request for both peers.
- `server_linux.go`: Owns the private socket, admission limit, operation allowlist and shutdown.
- `client_linux.go`: Implements the typed display contract and reconnectable revision watch.

A watch returns a fresh complete snapshot. Resume from its revision. On a dropped edit response retry the identical operation ID and base, then reconcile a conflict by reading the latest state. An unreachable socket, incompatible peer, stale endpoint or failed authentication cannot start a replacement owner. The owner must confirm a stale endpoint offline before cleanup. Run the Linux local client tests in internal/app with the host build gate.
- `wire_linux_test.go`: Rejects oversized, truncated, replayed or tampered frames and unknown methods.
- `discovery_linux.go`: The Linux desktop service publishes an owner-only ephemeral endpoint under the locked root. This capability is scoped to local status and display state. Never log, export or back up client-v1.json. Discover checks ownership and path binding before dialing. Clients must rediscover after restart.
- `display_linux.go`: Supplies authenticated status, service list, window and display settings to the attached GUI. Mutations depend on the prior read. Stale writers must reload. Network authority, personal data and inference settings are outside this grant.
- `session_linux.go`: Separates short-lived personal access from the shared display grant. Checks originating PID, owner, random lease and live control connection. Up to four concurrent leases expire after 30 minutes or earlier on disconnect. A missing or revoked lease cannot be reused.
- `personal_frames_linux.go`: Orders individually authenticated request and response segments up to 4 MiB per message. A framing or transmission failure requires reconciliation before retrying a mutation.
- `personal_linux.go`: Typed GUI calls and explicit daemon dispatch for authorized project, workspace, model, personal, planning and network operations. For wide planning views the existing planning request carries History so the daemon returns the selected chat and remote headers together. Narrow chat reads can omit history. TestPersonalSessionBoundary checks owner isolation and forwarding. Rejects unsupported methods and does not marshal callbacks.
- `directory_linux.go`: Maps private directory and device measurements without exposing these fields in the public JSON protocol. The HUD reads cached values after the asynchronous directory query.
- `pages_linux.go`: Converts cluster pages to data and expiring one-use session references. A denied, stale or consumed command needs a newly fetched page. Never send functions across IPC.
- `identity_linux.go`: Runs identity and worker trust prompts on the daemon desktop for an approved lease. The GUI receives setup hints and claim status only. A diagnostic review sends only an action and receives completion status.
- `watch_linux.go`: Streams workspace invalidations, terminal screens and scoped chat previews in order. One focused directory per personal client. Reconnect with bounded backoff after a dropped stream.
- `enrollment_linux.go`: Receive-only discovery during first pairing. The lease permits no project, command, sender or network edits. The client reopens for separate consent after an approved transfer.

For an operation inventory see [the private API](../../../docs/api.md#experimental-linux-local-api-v1). Maintenance is separate from the display interface. The server requires the same user and executable as the daemon and exclusive admission before requesting a drain. Active requests and leases defer the attempt. A successful drain signals the daemon to exit. The client must verify an actual clean stop before offline selection. TestPersonalSessionBoundary rejects the request with an active lease.

Only a personal lease can list device requests or decide a specific request ID. The enrollment lease remains receive-only. Pair and receive operations allow eight minutes for local verification, the independent five-minute server deadline and local unlock. Other call deadlines stay unchanged. Exercise lease restrictions with the Linux enrollment tests.

The personal directory request accepts Variant worker-status-v1. Only that variant receives optional AccessDenied and Incompatible flags. An older server ignores the variant. Absent flags give no positive access or version guarantee. TestDirectoryStatusNegotiation checks both shapes and route preservation through JSON.

The api-address and api-token exchanges use the same account check, private capability and authenticated single-request frame as desktop status. They require a running service and an explicit loopback grant. A token reply is secret. Never log the reply or retry issuance automatically. TestLocalDiagnosticService in internal/app exercises the channel through a disposable Linux service.
