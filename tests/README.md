# Tests

This directory contains Python tests for repository scripts and build/governance behavior.

Run with:

```bash
python3 -m unittest discover -s tests -p '*_test.py'
make test-build
```

Tests here should avoid network access and should not require GUI libraries. Go package tests live next to the Go packages they verify.

## Source inventory

- `build_pipeline_test.py`: Checks build pipeline test behavior with isolated unittest fixtures. The Linux receiver test feeds interrupted and complete streams to the installer shell body in a private home with a minimal PATH and inert service commands. It checks digest rejection, cleanup, termination of its own receiver and retry without SSH or live services. The hard-kill case leaves a private partial until fixture cleanup.
- `code_size_test.py`: Checks code size test behavior with isolated unittest fixtures.
- `directory_docs_test.py`: Checks directory docs test behavior with isolated unittest fixtures.
- `gitingest_artifact_test.py`: Checks gitingest artifact test behavior with isolated unittest fixtures.
- `governance_migration_test.py`: Checks governance migration test behavior with isolated unittest fixtures.

- `build_governance_test.py`: Checks root, Make, VS Code and PowerShell build delegation, read-only/idempotent bootstrap, failing and interrupted build gates, and single-command status propagation without invoking compilers.

- `mobile_sources_test.py`: Checks isolated Android engine regeneration, unchanged checkout bytes on success/failure, and complete Java template substitution.

- `build_preparation_test.py`: Checks read-only mobile capability inspection, single preparation and failure-before-binding without producing artifacts.

- `android_release_test.py`: Verifies signer, package, version and missing-key publication boundaries.

- `UpdateTransferTest.java`: Tests the production Android copy loop with deterministic slow streams, timeout, cancellation size failures and exclusive installer handoff across pause, replacement, delayed completion and retry. Requires OpenJDK 21; run separately from Python tests:

```bash
python3 scripts/build_gate.py -- javac -d .tmp/update-transfer-test android/apparat/src/com/cjtrowbridge/apparat/UpdateTransfer.java tests/UpdateTransferTest.java
python3 scripts/build_gate.py -- java -cp .tmp/update-transfer-test com.cjtrowbridge.apparat.UpdateTransferTest
```
- `qualification_test.py`: Check registered checkout boundaries, dependency pins, missing and unverified candidates, interrupted promotion, gallery focus after key release and Pixel selection. These tests use simulated Git responses and device listings. No real installation occurs.

- `build_delivery_test.py`: DownloadTest checks transient errors, retry limits, redaction, refusal and integrity failure using in-memory streams. Exercises the canonical delivery state transitions using a temporary Git remote, including failed qualification, rejected push, interrupted download verification, dirty main, out-of-matrix artifacts, stale input reports, changed artifact bytes and repeated identical runs.

- `discovery_test.py`: FirstStartTest also checks the SQLite change counter across headless startup with saved listener settings. Exercises loopback grant activation, JSON responses, socket shutdown after revocation and bootstrap network configuration. ScheduleTest uses in-memory queues and a fixed lease boundary to detect automatic updates during backlog, late admissions, unsafe manual drains and stale installation flags without invoking an installer.

- `ollama_setup_test.py`: Checks fresh standalone GPU host settings, existing-container idempotence and detection of port changes before replacement.

- `daemon_inventory_test.py`: Compares static HUD, catalog, game, client and composition declarations against the reviewed desktop migration inventory. Includes inline assertions through local variables, excluding widget text, focus traversal and native GitHub login. Checks the local API allowlist, including read-only display edit confirmation. Use Python unittest discovery with that filename. Inspect route changes alongside the UI acceptance catalog before editing the fixture. InventoryTest checks the static and attached Settings entries and Cluster page references from the GUI, app and local client against named records. It follows gofmt literals, Page assignments, comparisons, case lists and current link, worker, task and recording helpers. Extend the extractor when adding another way to construct a route. A reference can be a receiver with no active entry point. It also compares the local API authority table with request literals and the daemon dispatch switch. This check does not launch the renderer. The action inventory follows gofmt function declarations accepting add registerAction and records direct catalogAction construction counts. It lists declaration sites, not runtime action counts. Check dynamic addresses and stale selection in the rendered GUI tests.
- `linux_manifest_test.py`: Creates temporary Ed25519 keys to test paired artifact signing, substitution, replay, expiration, file permissions and mismatched signer rejection.
- `node_first_run_test.py`: Unit checks cover input, isolation and interrupted setup. After a trusted held canonical build run `python3 scripts/build_gate.py -- python3 -m tests.node_first_run_test .tmp/build-runs/RUN`. The explicit rehearsal executes the trusted local Linux candidates with a temporary HOME, private keys and empty grants. It uses synthetic version metadata and a disposable signer to test the transaction, repeated installs, adding a GUI and stopped/active checks. It cannot qualify the actual release version or publication. The rehearsal also uses the published 0.1.181 worker to initialize isolated legacy data, adopts that node, restores its snapshot to a separate offline path and compares all original identity files after restart. Local HTTP provides synthetic provider metadata. Requires Linux, the util-linux script command, OpenSSL 3, loopback sockets and space for all staged programs and recovery copies.
- `SpeechPhrasesTest.java`: Checks chat sentence, list, abbreviation and long-clause boundaries with the production SpeechPhrases helper.

- `LanRecordsTest.java`: verifies Android discovery capacity, duplicate handling, dismissal and lookup invalidation after network replacement. Use the configured OpenJDK 21 with the production registry. No Android device or network is required.

```sh
python3 scripts/build_gate.py -- javac -d .tmp/lan-test android/apparat/src/com/cjtrowbridge/apparat/LanRecords.java tests/LanRecordsTest.java
python3 scripts/build_gate.py -- java -cp .tmp/lan-test com.cjtrowbridge.apparat.LanRecordsTest
```

BuildPipelineTest.test_android_launcher_reuses_top_activity in build_pipeline_test.py checks the MainActivity launch mode to catch duplicate top Activity creation on launcher reentry. Use make test-build, then check the packaged Pixel application with the procedure in the Android wrapper directory.

- `StartupDisplayTest.java`: Runs the production startup display state machine and foreground timing, editing, game, input and graphics save exclusions. Checks startup through ten sequences of Home, resume, timeout, identity completion, replacement and destruction. No device or identity files are needed. A failed assertion names the callback order and the observed resume and pause events. Use OpenJDK 21.

```bash
python3 scripts/build_gate.py -- javac -d .tmp/startup-display-test android/apparat/src/com/cjtrowbridge/apparat/StartupDisplay.java android/apparat/src/com/cjtrowbridge/apparat/HudFrames.java tests/StartupDisplayTest.java
python3 scripts/build_gate.py -- java -cp .tmp/startup-display-test com.cjtrowbridge.apparat.StartupDisplayTest
```

- `component_removal_test.py`: Uses linux_manifest_test disposable keys and SQLite fixtures to verify Linux GUI removal, retained state, interruption and reinstall. Run unittest discovery with this file pattern and OpenSSL on PATH. Never point the tests at a real unit or node.

The Linux component suite also uses a simulated user manager for preview cancellation, busy state, altered backup, stale inventory, scoped purge and retained package reinstall. All selected paths are in temporary directories.

- `UpdateEligibilityTest.java`: Tests the package, signer and version rejection codes with synthetic metadata. It uses no package manager or credentials. With OpenJDK 21 run the following from the repository root.

```bash
python3 scripts/build_gate.py -- javac -d .tmp/update-policy android/apparat/src/com/cjtrowbridge/apparat/UpdateEligibility.java tests/UpdateEligibilityTest.java
python3 scripts/build_gate.py -- java -cp .tmp/update-policy com.cjtrowbridge.apparat.UpdateEligibilityTest
```

FirstStartTest in discovery_test.py uses temporary policy databases and a simulated profile inventory to check individual incoming edits, retained transit, delayed setup and stale revisions. Run the complete discovery suite on Linux with loopback socket access. The client-only case simulates unavailable profile enumeration and checks that a second setup cannot broaden the saved choice.

BootstrapTest checks the complete anonymous JSON error, absence of diagnostic data, loopback withdrawal and a simulated child startup delayed across a grant change. The startup races intercept bind or activation. They do not authorize external listeners.

In daemon_inventory_test.py, test_detailed_surface_records checks the explicit 28-field tables in docs/ui/surface-register.md against declared child keys and first-party Go test names. A failure can mean an incomplete or duplicate table, a changed identifier or an obsolete test reference. Require one explicit table for every declared child and reject duplicate child declarations. Preserve stable record IDs when updating coverage. Declaration checks establish neither test execution nor physical acceptance.

The desktop inventory test also validates the child keys after each arrow in the catalog sections against docs/ui/surface-register.md. Review the handler and its scope before updating a mapping. Include bulleted, tabular and standalone family IDs when extending the page hierarchy. A static match does not exercise a runtime action.

The daemon inventory test requires all eight CL-09 pool records, seven CL-10 queue records, six CL-12 model tables and five PR-10 terminal decision records. Its declaration check cannot establish that a physical device or worker accepted a policy change.

- `KeyDocumentsTest.java`: Uses synthetic request owners and disposable bytes to check Android recovery picker routing, cancellation, duplicate and stale results, restored request numbering and exhaustion. Run in a separate OpenJDK 21 process. A failed assertion indicates that the wrong operation might receive a document. This test does not open a real picker.

```bash
python3 scripts/build_gate.py -- javac -d .tmp/key-documents-test android/apparat/src/com/cjtrowbridge/apparat/KeyDocuments.java tests/KeyDocumentsTest.java
python3 scripts/build_gate.py -- java -cp .tmp/key-documents-test com.cjtrowbridge.apparat.KeyDocumentsTest
```

- `discovery_browser_test.py`: Splits BrowserTest from discovery_test.py. Exercises Avahi capacity, both protocol withdrawals, disabled multicast at startup, idle withdrawal, late callbacks and stale indexes. Run Python unittest discovery with the discovery prefix. The bus and mutable network state are simulated. Linux index checks use read-only queries.
