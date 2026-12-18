# Security Contract

For 0.2.1 also enforce [separate device and personal authority](architecture/daemon-client.md#a03--device-personal-and-client-authority), [release integrity](lifecycle.md) and [negative tests](verification/daemon-migration.md).

## Threat Model

Apparat defends against local LAN observers, unauthorized LAN peers, stolen devices, malicious enrolled peers, replay, duplicate delivery, queue abuse, confused deputies, compromised workload services, leaked logs, and lost enrollment material.

It does not treat WireGuard reachability as authorization. HTTPS authentication remains mandatory on trusted LAN and WireGuard networks.

## Identity Model

- User identity: long-lived owner identity.
- Device identity: Apparat device signing key and device record.
- Cluster identity: signed directory and trust policy.
- WireGuard identity: network reachability key bound to, but separate from, Apparat identity.
- TLS identity: mTLS certificate bound to the Apparat device identity.
- Future transport identity: adapter-specific identity mapped to Apparat authorization.

Phase 3 implements local Ed25519 user/device key generation, signatures, public manifests, startup consistency classification, archived reset, and encrypted private-key files using Argon2id-derived XChaCha20-Poly1305 keys.

The [Phase 10 node identity design](node-identity.md) defines setup defaults, optional unencrypted device keys, native unlock, legacy migration and local credential issuance.

The planned inbound permission is the intersection of server activation, the approved network and the approved interface. All three are checked before serving even public resources. An owner-only local control channel configures headless hosting with an empty initial allowlist. Authentication and scopes then authorize requests on an eligible connection. See [API hosting policy](node-identity.md#api-hosting-policy).

## X.509 And TLS

The MVP uses one cluster-local X.509 root CA whose certificate fingerprint is included in the out-of-band verified cluster identity. One currently authorized enrollment authority controls issuance under that root during the MVP. Multiple concurrent issuers, delegated intermediates, or threshold issuance require a later explicit hierarchy and conflict-resolution design.

Each device generates its TLS leaf key separately from its Apparat Ed25519 signing key. The device proves possession of both during enrollment. A signed device record binds the Apparat signing public key, TLS leaf public key, certificate serial and fingerprint, WireGuard public key, cluster identity, roles, scopes, validity interval, and status. Peers require both a valid mTLS chain to the cluster root and a current authorized device-record binding; possession of only one key is insufficient.

Mutating operations disable TLS 0-RTT. Rotation creates a new leaf key/serial and signed binding before the old binding is retired. Revocation or lost-device recovery invalidates authorization for both the device record and its TLS certificate even if a cached certificate still chains to the root.

## Enrollment

Enrollment uses an out-of-band QR code or invite containing cluster fingerprint, one-time token, endpoint hints, expiration, and intended role. The enrolling device confirms both sides before trust is recorded.

## Authorization Scopes

Scopes cover projects, queues, services, tasks, settings, enrollment, transports, research, comrades, and diagnostics. Shared compute grants never imply project, file, secret, tool, shell, or administrative access.

Project discovery and project operation are separate permissions. A device may be allowed to see an authorization-filtered project summary in the cluster-wide catalog without receiving file, Git, Task-execution, mutation, secret, or artifact access. Every remote project operation is authenticated and authorized by the device that owns the repository; cached project metadata grants no authority and never provides direct filesystem access.

A Task is an executable Project entrypoint. Manual invocation, schedule management, webhook binding, event binding, owner-local project effects, routed workload submission, approval, and result visibility may require distinct permissions. Webhook possession alone is not project authorization; webhook requests are authenticated, bounded, replay-protected, and mapped to a specifically allowed Task.

Queue permissions distinguish submission, status/result visibility, cancellation, worker membership, claim, heartbeat, and completion. The queue owner revalidates every REST request. A worker receives only a bounded leased task it is authorized and capable of executing; it does not gain queue administration, unrelated job visibility, project access, provider credentials, or other cluster state.

Worker completions must bind the worker identity, queue, job, attempt, lease, fencing token, result schema, artifact hashes, and idempotency identity. The owner rejects expired, superseded, replayed, unauthorized, or mismatched results before they affect authoritative queue state.

## Local Inference Gateway

Remote peers invoke local inference only through authenticated Apparat resources using logical device, service, capability, and model identities. Gateway authorization, queue admission, limits, audit, and routing are evaluated before a provider request. Provider localhost URLs, credential references, tokens, raw failures, prompts, and results are not advertised or disclosed through general health responses.

SQLite stores opaque provider credential references, never credential values in general provider configuration. A secret adapter resolves values from an OS credential store when available or an Apparat-managed encrypted secret file. Every service instance has independent enablement, advertisement, admission, concurrency, cancellation, and failure boundaries so compromise or failure of one endpoint does not implicitly authorize or disable another.

Expired service advertisements are never eligible for routing. Owners refresh the default 120-second advertisement by 60 seconds; stale metadata may remain visible for diagnosis for 24 hours but grants no execution authority.

## Task And Artifact Safety

Task entrypoints execute only versioned allowlisted application actions, Project-scoped filesystem/Git operations, and explicit typed service calls. Definitions contain secret references instead of values. Consequential actions may require configured human approval. Apparat exposes no unrestricted remote shell or arbitrary process/tool endpoint.

Artifact authorization is distinct from Project discovery, job status, or queue membership. Transfers are authenticated, bounded, resumable, and verified by SHA-256 digest before finalization. Queue owners validate the active lease, artifact provenance, ownership, authorization, size, and digest before accepting a worker result. Retention and deletion remain owner-controlled and auditable.

## Audit And Redaction

Audit events record identity changes, enrollment, revocation, auth failures, project advertisement/access/mutation, Task invocation and trigger cause, queue submission/admission/rejection, lease issue/renewal/expiry, cancellation, worker completion acceptance/rejection, policy denial, service health, and configuration changes.

Logs redact private keys, passphrases, tokens, raw voice, prompts, model outputs, chat bodies, file contents, project secrets, and transport credentials by default.

## Phase 8 local boundary

The HTTP listener is numeric loopback-only and read-only, without enrollment or remote authorization. Local untrusted processes with loopback access can inspect its deliberately safe projections. No network security conclusion follows from `identity_status=ready`: it means bounded local manifest/key-file structure and consistency only. Legacy encrypted files without a public-key hint cannot prove manifest/private-key pairing until explicit decryption/repair. Phase 10 owns enrollment, mTLS, authorization, replay and remote audit.

Identity decoding rejects unknown/trailing JSON, invalid lengths/algorithms, inconsistent keys and public Unix private-key permissions. Writes use same-directory temporary files, sync and rename with cleanup on failure. Pair replacement is not a two-file transaction: interrupted rotation is classified inconsistent and requires explicit passphrase-backed repair. Windows ACL enforcement and keychain integration require native platform evidence. Structured field redaction recursively covers sensitive names, errors, byte payloads and bounded nesting, including structs/maps/slices; callers must not put sensitive data into free-form log messages or unclassified fields.

Android updates are user initiated, one download at a time, limited to 128 MiB/two minutes, with connect/read timeouts, no redirects and temporary-file cleanup. Activity destruction disconnects/interrupts work. Package identity, installed signing certificates and strictly increasing version codes are checked before installer handoff and again immediately before opening it. The system package installer remains the final signature/permission authority. Equality hashes alone are not trust. Unknown-source permission is neither granted nor bypassed. Development signing is not release-grade trust; signed manifests, key rotation/custody, production update tests and rollback are Phase 17.

## Provider listeners during migration

Inspect Apparat and model-provider sockets separately on each host. Apparat's interface selection controls its own listeners. It cannot secure a separate Docker publication, native provider, reverse proxy or network gateway. [Docker's publication rules](https://docs.docker.com/engine/network/port-publishing/) explain wildcard IPv4 and IPv6 mappings and the older loopback publication caveat. [Ollama's local API](https://docs.ollama.com/api/authentication) accepts local requests without a sign-in. Never assume a direct client of that API passed Apparat's cluster checks.

Record socket scope, container mapping, owner, approved direct callers and any independent access controls. Confirm the intended interface on both IP families. Check actual ingress policy, forwarding and proxy configuration with the operator before drawing conclusions about external access. A wildcard listener is cause for review. It alone cannot prove an internet path. If an installation needs only local provider access, select a loopback address and keep the intended port. Changing the publication of a running workload requires a maintenance plan covering active jobs, image digest, GPU selection, environment, persistent volumes, known clients and recovery. Never recreate an existing operator service from a generic first-run example.
