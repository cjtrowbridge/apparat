# `apparatd`

`cmd/apparatd` is the headless worker and service entrypoint.

It loads configuration with binary name `apparatd`, creates the shared application runtime, supports `--smoke-test` and `--doctor`, and runs without initializing Ebitengine.

At startup it prints the selected runtime root and `last_run.log` path before entering the service loop. By default on Linux, the headless runtime root is `~/.local/share/apparat/node` unless `XDG_DATA_HOME`, `APPARAT_RUNTIME_DIR`, or `--runtime-dir` overrides it.

The release pipeline builds this command without the `gui` build tag into:

```text
releases/<goos>/<goarch>/apparatd/latest[.exe]
```

Use this binary for display-free devices, service-manager integration, and headless smoke validation.

## Source inventory

- `main.go`: Parses command options and runs the headless worker.

Phase 8 adds `--demo-services`, `--services`, `--backup`, and `--restore-backup`. GUI/headless are alternative owners of the same locked node root; see root README for migration and recovery. On Linux, starting an unconfigured legacy headless worker automatically saves a scoped grant for its first eligible LAN and publishes the worker in local discovery. An operator can disable or revoke that grant persistently. Linux headless configuration uses api-list, api-grant RULE, api-revoke RULE and api-disable.

- `updates.go`: Coalesces request and owner signals, verifies the Linux worker release and initiates graceful restart.
- `identity.go`: Provides offline owner setup with `apparatd identity-setup [--runtime-dir DIR]`, a controlling terminal and hidden password entry. Stop the node before using it. A fresh standalone Linux service creates its owner-only unattended identity. An existing database without a key requires an explicit recovery or creation choice. Incomplete setup or failed unlock returns nonzero. A fresh key can initialize the private data directory before the first network selection. See [terminal recovery](../../docs/node-identity.md#linux-terminal-setup).

A returning headless installation with an existing database and missing key waits for operator recovery. After explicitly deciding to generate a new worker key, stop the service, run `apparatd identity-setup --generate-if-missing` as the service account with its normal node root and restart the service. The command holds the node lock, refuses an existing or inconsistent identity and prints the new public fingerprint. The owner-only unencrypted worker key permits unattended startup.

Run `apparatd trust-host` in the service account’s environment to inspect the active public device fingerprint. With one personal fingerprint argument it confirms the intended owner in the worker database. On a claimed worker it only accepts the original owner and worker key. Use the same APPARAT_RUNTIME_DIR as the service. A mismatch or missing active manifest fails without changing ownership.

Use `apparatd workspace-access grant|revoke PROJECT_ID USER_FINGERPRINT SCOPE` on the owner to manage task and terminal grants. Approved membership supplies file reads and cluster administration supplies file writes. Use `workspace-access status PROJECT_ID USER_FINGERPRINT` to inspect effective access. It can run alongside the service. Scopes and required combinations are described in the [workspace guide](../../docs/workspaces.md).

- `chat.go`: interactive owner-local terminal client for the shared chat harness. It registers the selected Git checkout and owns the runtime root for the duration of the conversation. Set APPARAT_RUNTIME_DIR to an unused root when another node owns the default root. The chat endpoint and model are explicit; set APPARAT_CHAT_API_KEY only when required. Each submitted line and consequential tool exchange is recorded in the checkout.

For an Ollama service with a tool-capable model installed, use its Chat Completions endpoint:

```sh
export APPARAT_CHAT_ENDPOINT=http://127.0.0.1:11434/v1/chat/completions
export APPARAT_CHAT_MODEL=your-installed-model
apparatd chat --repo . --topic "Release planning"
```

Enter a line and press Return. Use /quit to detach. List transcripts with `apparatd chat --repo . --list` and reopen one with `apparatd chat --repo . --session SESSION_ID`. Use --global with the checkout chosen to own a new global transcript. Session listing works offline. An uncertain delivery stays pending, and /cancel abandons it locally. A cloud configuration sends conversation history and selected tool results to its configured endpoint. Use an approved provider and project for that route.

- `chat_test.go`: verifies the terminal entrypoint, actual JSON/HTTP tool round trip, session listing and resumed conversation against a local fixture.

The installer calls `user-fingerprint` locally to verify the stored signed user profile and `trust-host --install OWNER_FINGERPRINT` on the worker to reserve its first login. A repeat with the same admin succeeds. A conflicting reservation stops the installer.
Use `network-setup INTERFACE...` or `network-setup none` for first-time grants. Interactive identity setup offers the same choice. Existing settings are preserved. Use api-list to verify, and Worker settings to edit later.

### Experimental desktop service

The 0.2.1 development invocation `apparatd --desktop-service --runtime-dir PATH` takes exclusive ownership of an isolated existing Linux node. Using the 0.1.x GUI against the same root would conflict. Keep this experimental mode off production roots until client migration and qualification finish. It waits for OS device key access, keeps the personal session locked and can relay authenticated traffic on approved interfaces. It does not enroll a worker or run chat, model or provider loops. See [migration evidence](../../docs/verification/migration-baseline.md).

- `desktop_linux.go`: Publishes a restricted local endpoint while the desktop service owns the runtime. Query it with `apparatd desktop-status --runtime-dir ABSOLUTE_PATH`. The JSON response reports version, key readiness, personal lock state and transit supervisor stage. A running supervisor alone does not prove a route.
- `desktop_other.go`: Refuses desktop service requests on platforms without a qualified local adapter.
- `desktop_linux_test.go`: Exercises status without an owner, repeated independent CLI clients, competing owners, SIGTERM cleanup and restart on a disposable Linux root. TestTerminalIdentitySetup uses util-linux script and system Python with a private pseudo-terminal, synthetic hostname and empty route fixture. TestNetworkSetupAfterIdentity verifies recovery from missing database storage with no resolver tools, a locked key and no inbound selection.

- `initialize_linux.go`: The installer calls `apparatd initialize-worker --runtime-dir NEW_ABSOLUTE_PATH` with a version 1 worker configuration on stdin. Requires explicit unattended protection, a public owner fingerprint and an exact list of approved active profiles. An empty list disables incoming access. The worker is prepared offline and published by atomic no-replace rename. No service starts. TestFreshWorker verifies reservation and refusal to replace existing data.

An existing unattended worker can run `--managed-worker --runtime-dir PATH` under the managed unit. It publishes private client access while retaining its worker identity, inference and pool services. The discovery helper keeps only existing inbound grants. The Go supervisor owns transit. Managed workers bypass the single-binary updater. If key protection is incompatible, leave it intact and resolve startup with the operator. Never downgrade a protected installation. TestManagedWorkerAttachment checks that an empty destination cannot enroll by service startup.

In the Linux migration candidate, `desktop-status --runtime-dir ABSOLUTE_PATH` reports the process ID, role, release, key, local transit and personal unlock state. Compare the PID and executable with the expected service manager. Remote connectivity requires a separate authorized request. The update coordinator uses `prepare-upgrade --runtime-dir ABSOLUTE_PATH` from the matching installed daemon executable. A successful request **stops that node** after admission closes. It can interrupt transit. Use [the supervised update flow](../../docs/verification/desktop-rehearsal.md#managed-update) to validate a package and recovery destination first. On a missing acknowledgement inspect the process before taking any further action. TestDesktopCLI exercises voluntary exit and normal termination on isolated roots.

`identity.go` dispatches [workspace trials](../../docs/workspaces.md#disposable-worker-project) against an initialized store. Check `workspace-access --help` and verify that closing stdin removes the temporary project.

## Device enrollment

Run `apparatd request-device fingerprint --runtime-dir PATH` on each initialized installation to read its public device fingerprint through a trusted channel. Stop the receiving service first. Run `apparatd request-device relay ADMIN_HOST ADMIN_DEVICE_PIN --runtime-dir PATH` there with the enrolled desktop's pin. Keep its personal GUI unlocked and [review on Cluster](../../docs/node-identity.md#personal-device-pairing). The requester needs system keyring access and a reachable granted TCP 44572 listener. Cancellation, pin mismatch, refusal and expiry require a new request. Relay approval saves only a public, signed forwarding scope in an otherwise dedicated node database. Select network grants separately. Use `identity` in place of `relay` on a fresh personal device to receive an encrypted bundle and unlock it locally. Existing identities are preserved. Check `request-device --help` and run TestDeviceRequestExchange for the isolated protocol checks.

- `chat_linux_test.go`: TestTerminalClientOnly compares the process’s own listening socket descriptors while creating and listing a disposable session. It requires Linux procfs and Git. TestTerminalConversation independently checks outbound calls.

Terminal chat always starts outbound-only. On Linux, `apparatd api-address` and `apparatd api-token` contact the existing desktop or managed worker service through its private owner channel. Both accept `--runtime-dir ABSOLUTE_PATH`. Explicitly allow loopback first. The token command returns secret JSON on standard output. Pass it directly to a trusted client, never to a log. See [diagnostic access](../../docs/api.md#current-loopback-operations).

- `admin_help.go`: Handles local worker administration help before loading configuration, opening SQLite or contacting the owner. Run apparatd COMMAND --help on the intended worker or console. Use APPARAT_RUNTIME_DIR in the service account environment for commands without a runtime flag.
- `admin_help_test.go`: Exercises 15 command help paths on a missing root and checks ordinary commands keep their handlers. Run TestAdministrativeHelp under the race detector.

For a single Linux worker profile follow [Changing one Linux listener](../../docs/cluster-overlay.md#changing-one-linux-listener). A single incoming grant cannot enable new forwarding. The JSON transit field lists the enabled forwarding subset. Use a separate administrative connection for recovery.

If an approved request-device identity transfer stops after writing the encrypted identity but before committing the directory, resolve any saved worker name conflict and repeat the same command. Use the same sender pin, local installation and personal password. The administrator must approve a new five-minute request. Completed installations and unrelated users remain ineligible for this retry. Never remove the identity files to retry. See [personal device pairing](../../docs/node-identity.md#personal-device-pairing).

For an existing password-protected device key use `identity-setup --change-password [--runtime-dir DIR]` under the same offline lock. Python 3 must have a controlling terminal with echo suppression. Empty input, mismatch, failed authentication or another owner returns nonzero. This command skips first-run setup and network selection. TestTerminalIdentitySetup uses a private PTY and checks the unchanged fingerprint, credentials after restart, contention, hidden input and grants. See [Linux terminal setup](../../docs/node-identity.md#linux-terminal-setup).
