# Domain

This package tree owns Apparat's product rules and durable concepts.

Domain code defines identity, projects, queues, tasks, capabilities, workload classes, commands, events, policies, and validation rules without depending on UI, SQLite, HTTP, WireGuard, model runtimes, or platform APIs.

## Boundaries

- May depend on the Go standard library and other domain packages.
- Must not depend on `internal/adapters`, `internal/platform`, Ebitengine, SQLite drivers, network clients, or source-reference checkouts.
- Must remain testable without a window, GPU, database, network, model runtime, microphone, or filesystem layout.

## Source inventory

- `doc.go`: Documents the internal/domain package boundary.

- `id.go`: Creates and validates canonical ULID identifiers without runtime services.

- `service.go`: Defines local service intent, safe immutable query values and display-safe worker refusal and changed-review errors. TestAttachedClaimOutcome checks both errors and generic fallback.

- `id_test.go`: Tests canonical durable identifiers and deterministic intent validation.

- `preferences.go`: Defines validated local display preferences and normal desktop window geometry.

- `project.go`: ErrWorkspaceConflict identifies a verified revision mismatch. ErrSaveUnconfirmed leaves the outcome unknown. separates temporary catalog failures from notices that need operator action and describes a local checkout registration and its observed branch and task labels. ErrSaveUnconfirmed distinguishes an absent save response from an owner decision.

project.go also defines the project-scoped workspace request and bounded text view shared by the runtime and UI.

- `cluster_page.go`: Defines the initial routing pools, detail routes and explicit worker commands. ErrClusterNameUnconfirmed means the installation saved its name but the worker result requires review.

- `device_name.go`: validates Apparat host labels and resolves display names without changing endpoint selection.

The canonical delivery allocates the number in release.txt before compilation. ReleaseVersion returns that embedded number for the running process, including offline node health and Linux Settings.

- `git_provider.go`: Defines authenticated provider capabilities and host operation progress.

- `chat.go`: defines session identity, scope, descriptive metadata and ordered turns. A submitted turn with no reply stays pending indefinitely. Redelivery of the same turn and content is idempotent.

- `chat_model.go`: provider-neutral requests, job IDs, assistant tool calls and correlated results shared by synchronous and deferred providers.
- `inventory.go`: typed timestamped worker observations, installed model metadata, capacity counters and fresh text capability checks.

- `model_choice.go`: Identifies a chat model independently of the worker chosen to serve a turn. Each catalog entry carries ordered, worker-specific offerings with their identity, freshness, context sizes and thinking settings.

- `inference_claim.go`: binds jobs and digests to an inference roster and arbitrates in-memory reservations. The table starts in recovery. RestoreClaim loads admitted, matching ledger entries before voting opens. Finished attempts remain visible even when the executor is no longer a member. A malformed receipt stops recovery. Authenticated transitions reject conflicting claims, stale withdrawals and attempts to withdraw an owned job.
- `inference_timing.go`: records bounded full-roster confirmation and applied-event timing samples. Failed rounds have a separate counter. Five samples of each type enable a three-times-p99 recheck interval, with a 250 ms floor and gradual decreases.
- `inference_job.go`: defines roster identities, model-step records, canonical digests and the four-priority ordering.

- `global_artifact.go`: Global session replica envelope and deterministic transcript writer.
- `inference_claim_test.go`: Checks adaptive timing, cold-start votes, withdrawal replay and owner fencing. TestInferenceWithdrawalOrder sends a newer withdrawal before releasing an older live reservation. The later attempt stays fenced. TestHistoricalExecutorClaim verifies recovery-only writes, malformed records and denial of votes from an inactive historical executor.

- `chat_terminal.go`: Defines a pending terminal observation or command and consumes a result for its matching model job. TerminalTransportInterrupted recognizes temporary transport failures and excludes cancellation and access denial.

- `chat_knowledge.go`: bounded sending-device observations recorded on the admitted chat turn.
- `tool_fork.go`: durable child attempts, parent judgments and verbatim line-range materialization.

- `chat_control.go`: fences stop and steering requests to a specific pending turn. Duplicate steering delivery preserves the same replacement turn and history.
- `thinking.go`: preserves optional typed thinking values and checks them against the executor's advertised controls.

- `chat_approval.go`: Validates the pending job and tool call and records the first operator decision.
- `decision.go`: Validate System One inputs, answers, probabilities and type-specific eligibility. Exercise TestDecision cases before routing new variants.
- `model_setup.go`: Shared installer allowlist, disk thresholds and worker verification reports. Unlisted tags can only be checked after installation.

- `local_window.go`: Defines the local window snapshot, edit, conflict and subscription contract. DisplayService distinguishes accepted presentation edits from unknown outcomes.

model_setup.go owns recommendation order, exact admission and progress states. Check matrix tests for catalog changes. Keep the public package pins synchronized.

`WorkspaceView.AccessRevoked` in `project.go` signals explicit live watch denial across the personal session boundary. An empty screen alone does not indicate denial. Verify delivery with the app package’s `TestPersonalSessionBoundary`.
- `device_request.go`: describes public request details for Cluster review. Request IDs expire and cannot be reused.

ClusterDevice.AccessDenied and Incompatible are local directory observations. InferenceStatus.Incompatible is a local marker for unsupported status replies. None is part of public JSON or an authorization input. Verify with TestDirectoryStatusNegotiation and TestMeshModelRetry.

In service.go, ClusterDevice.LoginMicros and LoginRelays describe the last successful worker sign-in on this runtime. A missing duration means no sample. A zero count on a mesh route means unknown. Both fields stay out of public JSON. TestDirectoryStatusNegotiation verifies that boundary. RestrictHardware in service.go filters a private report map using the worker, reader and visible device roster. Callers must copy shared maps before filtering. TestCachedHardwareScope and TestDirectoryHardwareScope cover disk and display use.

ClusterDevice.DeniedRegistration in service.go preserves the saved worker pin, address choices, cluster and local participation state after explicit denial. Use it before projecting an older snapshot. TestDeniedDirectoryProjection and TestDirectoryStatusNegotiation exercise the GUI and Linux display boundaries.

SetupOrderID in model_setup.go binds an install to a cluster, predecessor, model, workload and transfer options. MatchesSetupOrder preserves legacy IDs. TestAttachedModelAdmission compares a separately constructed versioned request against worker admission.

DistinguishDeviceNames in device_name.go qualifies colliding names in a fresh display map by short public fingerprint or the full fingerprint when prefixes also collide. It removes empty IDs. TestProjectOwnerChoices checks normalized command paths and selection after an owner disappears.

ModelSetup.LastSeenTransfer in model_setup.go includes active phases, Interrupted and Cancelled. It excludes Ready. TestDisconnectedTransferOutcome checks the distinction during retry and disconnection.
