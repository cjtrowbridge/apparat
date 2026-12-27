# Daemon and client rehearsal

These procedures apply to isolated migration candidates only. See the [execution plan](../../plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md), [lifecycle](../lifecycle.md), [UI criteria](../ui/README.md) and [baseline](migration-baseline.md).

## Private attachment

Use a new, private, short absolute directory. The daemon owns a Linux Unix socket inside it. Allow space for the generated socket name within the system pathname limit. In separate terminals run the candidate `apparatd --desktop-service --runtime-dir PATH`, `apparatd desktop-status --runtime-dir PATH` and `apparat attach --runtime-dir PATH`. The ordinary 0.1.x launch path still owns an embedded runtime. Keep it away from the test root.

Check Settings → Local daemon. A fresh root reports setup required. No device or user key should be created. The display grant permits daemon status, the service list, geometry and presentation settings. It cannot enable model downloads, grant network access, sign user operations or enroll a worker. Personal access requires a separate lease. Managed updates still need qualification. Closing the client leaves the daemon running. A second daemon must fail to acquire ownership. After SIGTERM the private locator must disappear. A subsequent attach must fail without writing node state. Relaunch the same owner and verify rediscovery. A stale display writer should reload the saved state before another edit.

To exercise placement conflicts, open two display-only clients on the same fresh root and let them settle. Resize the first, wait for its save, then resize the second. Inspect desktop_window and window_receipt in a read-only transaction after each step. Allow more than the 500 ms coalescing interval. The first placement should remain stored while the second display refreshes its revision. Move or resize the second again. Its new geometry should now be stored under the next revision. Close both and reopen to verify restoration. TestPlacementConflict checks the same behavior when a write is pending at shutdown or the revision read fails.

[Display placement across three published versions](../../journal/2026-12-27.md#display-placement-across-three-published-versions) verified that the 0.2.134 client recovers with 0.2.19, 0.2.107 and 0.2.134 daemons. The 0.2.19 and 0.2.107 clients can remain stuck on the stale revision after a conflict even with the newest daemon in that test. Include the display in the upgrade and check the next resize after reconnecting.

For a lost display settings reply, compare TestDisplayReplay and TestDisplayReconciliation against the [local API](../api.md#experimental-linux-local-api-v1). Save a different font, restore the original from another client, then confirm the first edit by its exact ID and contents. Confirmation must leave the restored value in place. A delayed write with the original ID must conflict. Verify that result after a daemon restart. An unknown ID is inconclusive. Reload preferences before deciding whether to make a new edit. TestLegacyDisplayReceipt covers preserving the previous release’s last receipt during an ordinary save.

## Transit

The experimental Linux desktop role waits for access to its original device key. The OS profile adapter enumerates active profiles without opening the node database. The daemon intersects each complete profile identity with existing inbound and transit grants in a single SQLite snapshot. Only that device and assigned IPv4 address can bind TCP 44572. A network change cancels the associated listener and its sessions when detected. A failed bind is visible and retried. Channel authentication and destination authorization still apply. A listening socket says nothing about the success of a particular route.

Inspect the user manager, process, exact listening addresses and a fresh authenticated owner response. Test disabled inbound, an authorized and an unselected interface, a missing tunnel and a changed profile. Repeat the routed read with the GUI closed. Reconnect two clients, then stop the service while a read is active. Check that a registration alone cannot become live evidence. Do not change router policy, expose Ollama or use a wildcard listener.

## Linux maintenance

The [script guide](../../scripts/README.md) describes inspection, signed staging, offline switching, recovery and service management. Do not use an unsigned fixture outside a test. On a stopped schema 43 test node, preserve external credential and volume dependencies separately. Use a private recovery volume outside the root and package directory.

1. Verify the existing installation and offline database. Record its identity and inspect the existing service before adoption.
2. Preview the package and checkpoint. Verify the package uses the trusted key, matching architecture and version. Keep a copy of the recovery digest outside the installation.
3. Exercise the exclusive switch with the same root and service role. Rehearse the snapshot to a new offline location. Verify every file and the database. Never launch an identity copy on the live network.
4. Test a failure before selection, between the selection and receipt, and after the receipt. Resume only the matching transaction. A changed root requires reconciliation. A previous generation remaining on disk grants no permission to restore older state.
5. Verify the generated unit with the user manager. Start, verify the selected executable, observe readiness, then verify a real user operation. Exercise stop and removal against a disposable unit. Reject foreign or modified units. Keep boot policy, keys, data and provider volumes intact.

The current offline selector does not migrate schemas, drain a running worker, prove access to OS secrets, authorize an automatic rollback or attest external dependencies. Complete these gates before production adoption.

### Model progress after a checkpoint

The recovery tool excludes the node's cache and logs. It preserves transfer records in SQLite. The completed byte count describes the previous attempt. A restored node can show that count even when none of the partial file is available. Preserve the existing cache and provider volumes during an in-place update. Budget for a full transfer if the cache is lost.

1. Use a disposable worker on an isolated network. Record the device fingerprint, active and cancelled setup IDs, revisions, sources, counters and admission receipts. Stop the worker and create a checkpoint. Rehearse the checkpoint offline and check that the database retains the same records while the cache is absent. Keep the restored copy offline.
2. Set aside only the disposable worker's cache and start the original fixture. Verify that active attempts become Interrupted with a newer revision. Check that the original IDs and counters remain intact, cancelled attempts stay cancelled and the worker starts no replacement transfer.
3. After another clean restart, compare the records again. A second startup should leave the interrupted revisions unchanged. Refresh the destination and check its installed model and available sources before authorizing another transfer. An interrupted attempt alone cannot establish that a model is installed.

## Personal session

Use only a disposable test identity. Start the owner from a graphical login with access to its normal desktop prompts. Launch `apparat attach --personal --runtime-dir PATH`. For a signed matching release verify automatic client recognition, key unlock, close and reopen. For the unrecognized development build compare the PID in the terminal with the local approval dialog. Deny a first attempt and check that no personal data appears. Approve only the client you started. Keep private credentials in the daemon's native prompts. Unattended personal login is outside this experiment.

The control socket holds a lease for up to 30 minutes. Four clients may hold leases. Each operation requires the same kernel process, current owner, private endpoint and lease token. Disconnect, identity change and expiry invalidate access. The last release locks personal credentials while preserving the device key. Loss of the control connection currently closes the window. Save work before expiry. Automatic draft recovery and reauthorization remain outstanding. An interrupted command may have reached its owner. Reconcile the result before issuing another command.

The private client carries project, Git, workspace, terminal, network, cluster, inference, chat and planning operations. Workspace events and preview frames have independent sequence numbers. A message is bounded to 4 MiB in each direction. A larger message needs pagination or a separate transfer path. A cluster action belongs to one lease and can be consumed once within five minutes. Refresh the page to get a new action. Speech capture and the local decoder stay on the client. Only the model preference crosses this interface. Confirm microphone permission separately.

Run TestPersonalSessionBoundary with the race detector. It uses a disposable owner, synthetic consent, two Unix-socket clients and synthetic watch callbacks. Compare with TestAttachIndependentOwner for real process separation. TestDisplayOnlyCapabilities compiles the personal HUD contract and checks that display-only clients lack sensitive operations. TestInterfaceSelection checks atomic edits, stale revisions, profile loss, revocation and narrow legacy permissions. Selecting a new network selects both incoming connections and transit. To extend a legacy inbound-only selection, remove and reselect that network before saving. Saving an unrelated edit must preserve the old scope.

A selected desktop generation launches the personal client against the root recorded in its installation receipt. An incomplete transaction or stale generation prevents default launch. An explicit Join choice can open a receive-only pairing session. It cannot browse projects or offer an identity. The sending daemon uses a selected network for the bounded pairing window. After successful receipt, restart the client and approve the new session. TestEnrollmentBoundary covers restricted access using a synthetic transfer. Physical two-device enrollment, headless prompt handling, long transfers, draft recovery, concurrent action reconciliation and live off-LAN operation still require qualification. Keep the published owner and real node state separate. Steam Machine logout and reboot are deferred to an operator maintenance window.

## Managed update

Use an isolated Linux account with an Apparat-owned user unit. Confirm the service role, location and old public fingerprint. Review `scripts/update.py --help`. Example for a worker with an installed GUI, using absolute paths and an unused recovery destination.

```sh
python3 scripts/update.py --home "$RELEASES" --runtime-dir "$NODE" --bundle "$BUNDLE" \
  --gui --apply-managed worker --checkpoint "$CHECKPOINT" --dry-run
```

The preview checks the signed bundle and installation inputs. It leaves process readiness, backup contents, free space at copy time and peer participation unproven. Before applying, save work, close clients and confirm another usable route. Use the same command without `--dry-run`. Set `--headless` for daemon-only and `--apply-managed relay` for a relay. A listening relay requires explicit acceptance of temporary interruption with `--allow-transit-outage`. This option does not establish that an alternate route exists.

1. Validate the active selection, unit contents and executable. Authenticate local status and compare PID, role, version, key availability and transit readiness. An unchanged generation avoids a restart.
2. The selected daemon executable requests voluntary shutdown over authenticated IPC. The server verifies the caller executable and defers during active requests, personal sessions, terminals, setup, running jobs or outstanding ownership. It checks for active forwarding and fences new transit and dispatch before seeking peer acknowledgement. A connecting hop counts from permission approval through stream cleanup. An idle relay still needs an alternate route check by the operator. A lost reply requires checking actual service state. Never assume a timeout means no action occurred.
3. Wait for successful exit, independent snapshot verification and selection under the lifecycle lock. A failure before the pointer transaction can restart the previous generation. If a transaction exists, inspect `node_activation.py` and resume the matching ID with the original checkpoint via the offline path. Keep both generations.
   If a whole staged generation is missing, supply the same signed bundle, component selection, paths and transaction ID to the offline update. The updater can [restage missing files](../../journal/2026-12-25.md#signed-linux-release-history-and-lost-staging) before it checks the ID. A directory on disk alone cannot confirm selection. If a generation conflicts, the database needs recovery or newer writes have changed the checkpoint comparison, keep both copies and reconcile before proceeding. Never overwrite newer work with the checkpoint. After resume, run `verify.py` with the original `--home`, `--runtime-dir`, explicit `--generation` path and `--offline-database` while stopped.

4. On restart the exclusive owner clears only its own installation fence. Check process identity, device fingerprint, listener state and version twice before writing `health.json`. Match the health receipt to the current transaction ID. If health fails after selection, preserve the database and logs and investigate. Do not revert state automatically. Independently test remote access, replication and a completed job. A legacy remote update request records intent on managed workers without enabling automatic replacement.

Run the optional process exercise through `python3 scripts/build_gate.py -- python3 -m tests.node_first_run_test .tmp/build-runs/RUN`. It requires a completed held build with all Linux candidates and disposable signing keys. It simulates the user manager and maps fixture catalog version 0.2.1 to the embedded development version. The process exit, IPC, checkpoint, component selection, restart and fingerprint checks run against real temporary files and processes. It cannot establish live systemd behavior, genuine release version alignment or actual cluster health.
