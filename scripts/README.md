# Scripts

The [0.2.1 lifecycle specification](../docs/lifecycle.md) describes proposed installation, verification, repair and upgrade commands. The inventory below documents available tooling.

This directory contains repository-local automation used by developers and CI-like local checks.

Run scripts from the repository root unless a script explicitly says otherwise. Prefer Makefile targets when they exist because they provide the expected Go cache and tool settings.

## Inventory

- `build.py`: Builds canonical local release artifacts for `apparat`, `apparatd`, and the Android GUI APK.
- `build_orchestrator.py`: Implements the no-flag target detection/report/build loop used by `build.py`.
- `assemble_global_prompt.py`: Uses Python 3, Git and the pinned local framework objects to assemble `docs/global-chat-prompt/system.txt`, or `compact.txt` with `--compact`. Compact check mode verifies the hash-bound 40,000-token measurement. Run explicitly to replace the candidate or pass `--check` to verify without writing. Missing objects, unsupported entries and stale bytes fail verification. See the [candidate record](../docs/global-chat-prompt/README.md).
- `generate_gitingest.py`: Creates a project-focused GitIngest digest and provenance manifest for deep research.
- `android_wrapper.py`: Assembles the Android GUI wrapper APK from Ebitengine mobile binding output and tracked Apparat Android sources.
- `check_code_file_lines.py`: Fails when host-owned code files exceed the 400-line limit; Git submodules, third-party sources, generated releases, plans, and journals are excluded.
- `check_directory_docs.py`: Fails when source directories or scripts are missing required documentation.
- `regenerate_plan_indexes.py`: Validates plan files and regenerates plan indexes.
- `run_artifact.py`: Runs a built artifact while forwarding arguments after an optional `--`.
- `run_build_pipeline.ps1`: Host-owned Windows VS Code/local prerequisite boundary that verifies the selected Agentic Pipelines submodule and Python before delegating once to the canonical build script.

## Desktop Build Script

Canonical build commands:

```bash
make build
python3 scripts/build.py
```

`make build` is preferred because it applies repo-local Go cache settings. `python3 build.py` at the repository root is a compatibility wrapper that delegates to `python3 scripts/build.py`. The build script intentionally has one no-flag entry point: it detects the host, prints possible and impossible targets with reasons, and builds every possible target.

On Windows the VS Code `Apparat: Build Pipeline` task and primary play action enter `run_build_pipeline.ps1`. The wrapper installs nothing and does not invoke inference: it checks that `agentic-pipelines/AGENTS.md` and Python are available, then runs `scripts/build.py` exactly once and preserves its exit status. Run it with `-Help` for usage. A missing submodule is repaired explicitly with `git submodule update --init --recursive agentic-pipelines`. Linux/macOS task and launch entries invoke Python directly; Windows retains the PowerShell wrapper. All enter the same bootstrap/source gate inside build.py. Linux is the validated host; macOS/Windows remain independently unverified.

Run `make test-build` to exercise launcher delegation, checkout registration, candidate qualification and recovery with isolated fixtures. A missing Pixel leaves physical checks pending. An unexpected signer blocks installation. A failed target cannot promote its candidates. Correct the reported input or environment issue and rerun `python3 scripts/build.py` in the registered checkout. Keep the promotion journal intact so the pipeline can restore prior outputs. See the [platform evidence](../docs/platform-matrix.md#delivery-evidence--0212).

## GitIngest Digest

Generate a prompt-friendly digest separately from application builds:

```bash
python3 scripts/generate_gitingest.py
```

The command bootstraps the pinned GitIngest 0.3.1 release in the ignored `.tools/gitingest-venv` environment when needed. It stages the digest in ignored `.tmp/` before collecting provenance, so that staging does not make a clean repository appear dirty. It atomically replaces two ignored root-level outputs:

Output `gitingest.txt`: the default project-focused corpus, containing Apparat-owned code, tests, documentation, plans, governance, and build files. It excludes recursive third-party source, release artifacts, and tool/cache directories.
Output `gitingest.manifest.json`: schema-versioned provenance containing the commit, branch, dirty state, sanitized remotes, recursive submodule revisions, `go.mod`/`go.sum` hashes, generator settings, and the digest SHA-256.

Use `python3 scripts/generate_gitingest.py --include-submodules` only for a targeted review that genuinely requires full third-party source bodies. The default does not recursively ingest submodule contents; their exact revisions remain in the manifest for later pinned-source retrieval. Use `--output` or `--manifest` to choose alternative artifact paths. Its first run needs network access; run `git submodule update --init --recursive` if generation reports a missing submodule.

Desktop outputs:

```text
releases/<goos>/<goarch>/apparat/latest[.exe]
releases/<goos>/<goarch>/apparatd/latest[.exe]
```

The `apparat` target is compiled with the `gui` build tag. On Linux, it requires native desktop development headers used by Ebitengine and GLFW, including `libx11-dev`, `libxcursor-dev`, `libxrandr-dev`, `libxinerama-dev`, `libxi-dev`, `libgl1-mesa-dev`, `libxxf86vm-dev`, and `libasound2-dev`.

The `apparatd` target avoids the GUI build tag and is the correct target for headless workers and display-free validation.

## Android Build Script

Android is part of the same no-flag build pass:

```bash
make build
python3 scripts/build.py
```

Android output:

```text
releases/android/arm64/apparat/latest.apk
```

Phase 5 intentionally supports only the Android arm64 GUI APK. Android `apparatd` is reported as impossible with an explicit headless-out-of-scope message because Android headless needs a later Termux/service-worker strategy.

Android prerequisites:

- OpenJDK 21 (Eclipse Temurin preferred; Oracle JDK is prohibited), discovered through `JAVA_HOME` or the ignored repo-local `.tools/jdks/openjdk-21` path. The selected `JAVA_HOME` must provide `java`, `javac`, and `keytool`.
- Android SDK platform/build tools under `ANDROID_HOME`, `ANDROID_SDK_ROOT`, or ignored `.tools/android`; SDK manager is not required by the direct packaging path.
- Android platform `android-35`.
- Android build-tools `35.0.0`.
- Android NDK `27.2.12479018`, discovered through `ANDROID_NDK_HOME` or the SDK `ndk/27.2.12479018` directory.
- Ebitengine `github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6` in the Go module cache.

`scripts/build.py` checks those prerequisites while producing the target report and rebuilds an ignored `.tools/bin/gomobile-apparat` helper from the pinned source on each preparation. That helper is a small local build-tool patch for the pinned Ebitengine gomobile scanner: the upstream tool checks for `github.com/ebitengine/gomobile/app` but its symbol-scanning regular expression only matches `golang.org/x` import paths. The patch broadens the scanner, supports local module replacement for wrapper binding, and synthesizes `minSdkVersion=23` plus `targetSdkVersion=35` while compiling/package-building against Android platform 35. The pipeline exports the exact Ebitengine Git revision to ignored `.tmp/mobile-engine`, guards nonpositive cached display metrics in that copy, and binds against it without editing the tracked checkout. It binds `cmd/apparatmobile`, generates Ebitengine mobile view classes, compiles tracked `android/apparat` wrapper sources and resources, then zipaligns/signs the APK with a retained certificate-pinned development keystore. It does not fork application source.

The pipeline verifies the retained ignored development keystore before wrapper assembly, because the wrapper signs its intermediate APK before final alignment, signing, and verification. It never writes the keystore or its password to tracked files.

On Windows, the pipeline resolves Android's actual launcher names: `sdkmanager.bat`, `apksigner.bat`, and `d8.bat`, alongside `aapt2.exe`, `zipalign.exe`, and `adb.exe`. It constructs child-process `PATH` values using the host path separator so the generated `gobind.exe` remains discoverable by Gomobile, and pins the patched helper plus generated binding module to Go 1.26.12 even when Gomobile's own module declares an older Go version. Both `python scripts/build.py` and `python -m scripts.build` work from the repository root; use the normal no-flag `make build`/`python3 scripts/build.py` workflow on platforms where those commands are available.

For local machine-specific paths, copy `scripts/build_environment_sample.py` to ignored `build_environment.py` and update environment values there. The build script loads that file opportunistically before target detection.

Android build side effects:

- Rebuilds `.tools/bin/gomobile-apparat` from pinned source and current patches, preventing stale helper reuse.
- Uses `.tmp/gomobile-apparat-src` as disposable patched-tool source.
- Regenerates `.tmp/mobile-engine` from the exact engine commit and records revision, display guard version and patched-file SHA-256 in `.apparat-source`; unexpected source fails before binding and tracked submodules remain unchanged.
- Writes the APK to `releases/android/arm64/apparat/latest.apk`.
- Removes temporary unsigned/aligned APKs and optional signing sidecars after the final signed APK is verified.
- Does not read from or reference `third_party/salvagecore`.

## Verification Scripts

Run:

```bash
make check-code-size
make check-docs
make test-build
```

`make verify` runs all three checks along with Go formatting, Go tests, race tests, linting, and vulnerability scanning.

## Failure Modes

- Missing Go modules: rerun through `make build` or allow network access so Go can populate the module cache.
- Missing GitIngest: allow network access for `python3 scripts/generate_gitingest.py` to create the pinned `.tools/gitingest-venv`; initialize submodules recursively before rerunning if provenance collection reports a missing submodule.
- Missing Linux GUI headers: install the native desktop development packages listed above, then rerun `make build`.
- Missing Android SDK/OpenJDK/NDK: set `JAVA_HOME`, `ANDROID_HOME`/`ANDROID_SDK_ROOT`, and `ANDROID_NDK_HOME`, or configure ignored `build_environment.py`, then rerun `make build`. Use an OpenJDK 21 distribution, never Oracle JDK.
- Missing Android gomobile module: run `go mod download github.com/ebitengine/gomobile` with writable `GOMODCACHE`, then rerun the Android preflight.
- Missing `adb` or sandbox-blocked `adb`: APK builds can still pass, but install/launch validation must be performed from an environment where `adb devices`, `adb install`, and `adb logcat` work.
- Missing directory docs: add a `README.md` to the source directory reported by `check_directory_docs.py`.
- Missing script help: add argparse-style `--help` output before considering the script complete.

## Source inventory

- `__init__.py`: Apparat repository scripts.
- `bootstrap-v1.py`: Inspect and repair declared Apparat prerequisites in ignored project-local paths.
- `bootstrap.py`: Dispatch Apparat prerequisite checks to the selected bootstrap v1.

- `build_environment_sample.py`: Optional machine-local build environment defaults; copy the root compatibility sample to ignored build_environment.py to customize.

- `bootstrap_downloads.py`: Verifies and extracts official SDK/NDK archives and Temurin 21 into ignored .tools; invoked only by bootstrap --install-android.

Bootstrap v1 supports `--check` (read-only), `--android` (require Android tools), and explicit `--install-android` (Linux amd64 archive repair). `--go-source` and `--native-source` copy existing distributions into ignored local directories without retaining a dependency on the source checkout. Network/archive/digest failures stop setup visibly; existing unmanaged directories are preserved and reported. Android SDK archives use Google's repository checksums; Temurin uses Adoptium's SHA-256 metadata, retained alongside the local JDK. ADB remains the system PATH installation. No system packages or Python environment are changed.

- `build_gate.py`: Runs read-only bootstrap, canonical source governance and physical-line checks before delegating a command; selects local Go/JDK/native caches and propagates failures. Use `python3 scripts/build_gate.py -- COMMAND` for build/test tools.

Every supported build enters this gate before compiler or mobile-tool generation. `scripts/build.py` and its root compatibility wrapper enter it automatically; Make verification/tool targets use the same gate. Bootstrap setup is explicit; build check mode does not install prerequisites. Failed checks block compilation. Native prerequisites may be copied from a provisioned sysroot using bootstrap; they are independent copies, never application imports.

- `android_prerequisites.py`: Resolves and validates one OpenJDK 21 home for bootstrap and APK packaging; rejects missing sibling tools, Oracle JDK and incompatible compiler majors.

- `mobile_sources.py`: Exports the exact engine Git revision into ignored .tmp/mobile-engine and guards invalid cached display metrics there; unsupported source fails clearly. It never patches the tracked engine tree.

Phase 8 build preparation: capability inspection checks prerequisites and the pinned gomobile source without compiling or exporting source. An eligible Android build prepares its engine export and helpers once before binding. Explicit GOMOBILE overrides must exist and retain operator-owned provenance. Preparation failure prevents binding; no persistent helper cache is introduced.

`bootstrap.py --install-go` downloads the selected Go 1.26.12 Linux amd64 archive from go.dev, checks the official SHA-256, extracts to ignored `.tools/go1.26.12`, and records provenance. Check mode never downloads. Existing installations are validated without replacement; partial archive extraction is discarded on a deliberate retry. Other hosts may use `--go-source`. This patch baseline removes the standard-library advisories exposed by the Phase 8 HTTP surface.

`make build-fast` is a compatibility alias for the full build; test-fast runs unit tests only.

Host formatting is scoped to `cmd/` and `internal/`; `make fmt` must not format source inside framework or vendor submodules.

- `android_release.py`: Verifies Android signing continuity and strictly newer APK publication candidates.

- `build_delivery.py`: Publishes under the exclusive canonical build lock. Stage intended source changes, authenticate Git and the GitHub CLI for the private repository, and run `python3 scripts/build.py`. It fetches the published Android baseline, assigns the next version, validates the APK with the retained signing key and uses the Pixel 4a when available, commits the reviewed index plus qualified outputs, pushes main, then reads the artifact bytes back from GitHub using the authenticated contents API. Each raw download can make up to four attempts with fresh authenticated URLs and delays of one, two and four seconds after a connection interruption, timeout or HTTP 408, 500, 502, 503 or 504. A nonzero Retry-After, access refusal, unexpected host or digest mismatch stops that run. Check the reported status and honor any server delay. Re-run the same command after interrupted publication. A non-fast-forward requires reconciling main. An unchanged input set with matching qualified artifacts reuses them and verifies the downloads. The build requires network access and fails if remote verification is incomplete. Other hosts' artifacts remain intact. See `python3 scripts/build.py --help`.

- `checkout_identity.py`: Read-only main/root check. On first setup from the intended Apparat main only, run `python3 scripts/checkout_identity.py --register`. Registration lives in ~/.config/apparat-build/checkout.json and is never replaced automatically.
- `artifact_acceptance.py`: Internal artifact tests locate the 24-pixel Projects divider in the rendered desktop frame before dragging it. The gallery check waits for the first tile’s rendered focus outline before opening the game. Linux uses Xvfb, xwininfo, libXtst, ImageMagick and Pillow. Android uses system ADB and one unlocked, authorized Pixel 4a with existing Apparat signing continuity. Reinstalls the ordinary package in place and opens Projects. Captures stay private in the run directory. A failed test prevents promotion.

- `build_evidence.py`: Stages per-run candidates under .tmp/build-runs on the same filesystem, records checksums/tests, and promotes only complete runs. An interrupted promotion restores backups before the next build. The per-machine report is private; keep release metadata free of credentials.
Desktop and Android read the same upstream STMPCK module directly from `third_party/stmpck`. The build gate checks that its importable surface is present and the checkout matches the staged pin. Initialize it with `git submodule update --init third_party/stmpck`.

Linux GUI artifact acceptance opens STMPCK with Alt+5, starts Merge, makes moves and checks the isolated save for undo history. Gallery and board screenshots accompany each run.

Linux GUI qualification also drags the Projects divider across two pointer updates and checks that both the held and released frames reflect the new position. The check allows up to five seconds for the held frame to render under load.

Projects artifact acceptance checks the selected hammer tab on the published GUI and APK. Registry lifecycle tests independently verify real checkout rows and action markers.

- `speech_build.py`: Called by the canonical GUI build to verify bundled Tiny and incrementally build static whisper.cpp for the host compiler or Android NDK under .tmp. Requires CMake, make and C/C++; bootstrap.py --install-cmake installs pinned CMake locally on Linux amd64. An unavailable compiler, dirty speech checkout or digest mismatch stops the build. Inspect helper usage with --help.

Android APK publication requires valid build inputs, package and ABI checks, the pinned signer, an advancing version, and GitHub download verification. Without system ADB or the authorized Pixel 4a, the build records `device_test.state=pending` and the reason. When available, the Pixel install, byte comparison, launch and screenshot checks must pass. Rerunning the canonical build with unchanged inputs and a newly available Pixel checks the previously published APK in place.

Host Python 3.10 uses chunked SHA-256 reads in `build_evidence.py`,
`build_delivery.py` and `speech_build.py`; no Python 3.11-only digest helper is
required. Linux GUI qualification may use an independently staged native sysroot
through `bootstrap.py --native-source`; it needs Xvfb, xauth, ImageMagick, libXtst
and their runtime libraries in addition to the desktop development headers.

The physical-line checker prunes excluded dependency/generated directories and
private `.aws`, `.codex`, `.agents` mounts before traversal; disappearing private
mounts cannot interrupt the first-party scan. Errors in included directories still
fail the gate. Xvfb qualification explicitly sets `EGL_PLATFORM=x11` for its child
process: an inherited Wayland EGL platform can crash before window creation.
This affects host verification only, not the installed Steam Deck graphics driver
or the parent desktop environment.

Linux GUI artifact qualification enters the STMPCK toolbar with Enter, waits for the rendered toolbar focus, holds Down once until the first tile takes focus and checks that the outline in `gallery-focus.png` remains after release, then opens Merge and verifies its saved move. If either focus check times out, inspect the last frame. A slow emulator can still show the toolbar after the key has been sent.

- `trashcan_acceptance.py`: runs inside canonical Linux amd64 delivery, including reuse. Trusted batch public-key SSH to trashcan0 installs the verified worker in ~/.local/bin after an isolated smoke run and SHA-256 check. SSH unavailability is pending. A reachable incompatible host or failed install blocks publication. Optional systemd user service apparatd.service restarts on replacement.

GUI qualification handles the first-run key dialog through its Cancel control. It checks the ordinary Projects screen with the identity still pending and preserves any identity already on the Pixel.

During Pixel GUI qualification, `artifact_acceptance.py` dismisses the Apparat startup unlock prompt to check offline Projects navigation.

Delivery allocates a shared release number in internal/domain/release.txt before compilation and records it on each rebuilt target in releases/verified.json. Linux-only delivery preserves the last qualified APK and its metadata. Reused outputs retain their original version.

The canonical build requires Git, loopback TCP and writable temporary storage for its workspace role acceptance gate. Before target qualification, it runs the role matrix on two direct workers and one routed worker and the workspace session boundary test uncached. A failure or a missing test stops delivery before artifact promotion. The gate uses temporary identities and repositories.

- `install_worker.py`: Run `python3 scripts/install_worker.py HOST` from the installing admin’s Linux amd64 or arm64 workstation with a saved Apparat user identity, a verified release and trusted key-only SSH. A desktop with ssh-askpass can unlock a key in the OpenSSH dialog. Headless installs use existing key access. The installer selects the qualified worker using the remote host’s architecture. The target needs Linux amd64 or arm64, an active systemd user manager, permission to enable linger, NetworkManager, Avahi and the Linux discovery dependencies. Uses the service account’s default Apparat root and stock service path. Checks the executable digest, smoke-tests an isolated root, reserves the installer’s public fingerprint, installs the worker atomically and enables its user service at boot. A missing identity, unknown SSH key, conflicting reservation, or failed smoke test stops installation. Repeat with the same admin after correcting the error. Compare the printed worker fingerprint during first claim. A transport interruption before digest verification leaves the installed worker selected. Killing the receiver itself can leave a private .apparat-install.* directory in the service account’s .local/bin. Check available space and retry the original command. Each attempt uses fresh staging. Keep the install lock and never run an abandoned partial.

The canonical delivery runs the offline TestKnowledge graph and prompt-declaration check before publishing. A broken handbook or prompt citation stops the build.

- `linux_arm64.py`: Inspects Debian multiarch cross tools and target GUI libraries. Run with `--help` for usage. On a Debian amd64 release host, `python3 scripts/bootstrap.py --install-linux-arm64` enables the arm64 package architecture, refreshes apt indexes and installs the GNU cross compiler, ARM64 GUI development/runtime packages and QEMU. This explicit setup needs administrator access and refuses package removals. Package conflicts or unavailable mirrors stop setup.

The no-flag build adds `linux/arm64/apparat` on Linux amd64. Its CGo compilation uses the ARM64 pkg-config directory and builds Whisper in `.tmp/whisper-linux-arm64`. Qualification checks the actual ELF machine, runs the release doctor, and exercises the candidate GUI under QEMU on a virtual X display. An unavailable cross prerequisite or a failed smoke test blocks delivery.

- `setup_ollama.py`: Configures standalone NVIDIA Docker workers. Docker must support
  CDI and resolve `--device nvidia.com/gpu=all`. The script probes the same image with
  `nvidia-smi -L` before replacing a service. On a new worker, supply `--image IMAGE`
  and `--publish HOST_IP:11434:11434` (repeatable). On existing workers omit both.
  It migrates the standard all-GPU configuration and rejects other device selections.
  The persistent model volume, image, ports, single-slot settings and Q8 caches are
  preserved during migration. Use `--cache-ram-mib` for a hardware-specific cache limit.
  Supply `--api-url http://NODE:11434` for an nginx endpoint. Otherwise the check uses
  a Docker-published port. Choose a model that fits fully on GPU with `--model TAG`
  (default `qwen3.8:27b`). Preload it or pass `--pull-model` to download it.
  Setup sends a short chat and checks the matching model's VRAM allocation on every run,
  including after maintenance. Failure during replacement restores the previous service.
  After success its stopped container remains available for rollback.
On first installation `install_worker.py HOST --interface ens18 --interface tailscale0` selects existing interfaces before service startup. Use `--interface none` for client only. Interactive installs prompt on a fresh host. Unattended installs without options retain first-LAN provisioning. Existing grants are preserved. Missing interfaces stop setup. Check `apparatd api-list` on the worker.

### 0.2.1 delivery

The operator authorized publication after the private rollout. The no-flag build now allocates 0.2.1 after 0.1.181, increments the Android code, qualifies available devices, signs the paired Linux catalog and verifies downloads from main. Provision the existing owner-only signing key and Android keystore before delivery. A missing key, reachable device failure or signed set mismatch blocks publication. A download failure after push requires read-back and retry through the same entrypoint. The source-level migration hold is off. Its fixture still checks that enabling it prevents promotion, device installation and publication.

- `linux_manifest.py`: Authenticates a release directory containing both Linux GUI and daemon pairs. Run `python3 scripts/linux_manifest.py BUNDLE --minimum 0.2.1` with Python 3.11+ and OpenSSL 3. It reads the embedded public key, verifies the bounded signed envelope and compares all four files. Temporary verification files are private. A missing pin, unsupported schema, older version, expiry or digest mismatch rejects the set. Only delivery invokes signing, using the owner-only external Ed25519 key under ~/.config/apparat/release-signing. No key generation or replacement occurs during build.

### Development lifecycle tools

- `node_lifecycle.py`: Shared Linux inspection, exclusive locking and verified package staging. Service operations are explicit.
- `verify.py`: Read-only root preflight. Use `python3 scripts/verify.py --json` and optionally `--generation PATH` for a staged package. Add `--offline-database` on a cleanly stopped node with Python sqlite3 for an exclusive, immutable schema 43, integrity and foreign key check. Refuses a busy or missing node lock and nonempty WAL or journal. Never remove these files to force a pass. This does not verify migration checksums, private key decryption or live routing.
- `install.py`: Stage a daemon or matched desktop set with `python3 scripts/install.py --bundle PATH --gui` or `--headless`. Use `--dry-run` to preview bytes and component choice.
- `update.py`: Prepare an authenticated replacement for an existing node with the same arguments. Set `--minimum VERSION` to the installed version or higher.
- `repair.py`: Verify and restage missing release directories for an existing node. Conflicting generations require recovery. Never regenerate identity or overwrite a damaged root.

Linux amd64/arm64, Python 3.11+ and OpenSSL 3 are required. Run each entry with `--help`. Specify `--runtime-dir` for a custom node, and `--home` for an independent private releases directory. Status is JSON with progress on stderr. Failure exits 1, argument errors 2, interruption 130. Ambiguous roots, missing keys, revoked or mismatched public metadata, unsafe paths and incompatible bundles require review. Staging is the default. Add `--service worker` or `--service relay` to an explicit offline install or repair to enable and start the corresponding user unit. Initial setup and service roles must match. Use the same option on verify.py for a running service check. Active and ready are separate states. A locked OS key can delay readiness. Service checks require a user systemd manager, an authenticated owner response matching its PID, role and installed version, and the selected executable. Check remote reachability separately. For voluntary drain see node_upgrade.py. Automatic rollback and provider provisioning remain pending. Do not use staged components to replace a running deployment.

- `node_recovery.py`: On Linux with Python 3.11 and sqlite3, use `checkpoint --source NODE --destination NEW` to copy a cleanly stopped schema 43 installation into an independent private directory. Preserve the JSON inventory digest separately. Use `rehearse --source NEW --destination NEW_OFFLINE --inventory-sha256 DIGEST` to compare all files and rehearse an offline restore. Both accept `--dry-run`. Use a private encrypted volume with room for the entire root, including protected identity files, local repositories, artifacts and existing backups. Stop all external file writers first. Logs, cache, locks, temporary client endpoints and sockets are excluded. Links, special permissions, mount crossings, active owners and recovery journals block the copy. Rehearsal never starts a second identity. Never point a live service at a rehearsal. External OS key access, provider volumes, external projects and service units need separate verification.
- `node_activation.py`: Read a generation pointer and interrupted transaction with `--home RELEASES --runtime-dir NODE`. For isolated schema 43 installations, add `--activate-offline NEW_CHECKPOINT` to install, update or repair. Stop all owners and external writers. The shared installer verifies a separate copy, takes both node locks, checks for intervening writes, journals the transition and atomically selects matching programs under `RELEASES/current`. Save the returned inventory digest independently. Supply the same package and paths plus `--resume ID` after interruption. Refuse conflicting identities, a lower version, missing recovery inventory or post-checkpoint changes. No database migration or automatic restore. Offline selection does not prove the new service is healthy. Keep the old generation until live tests pass.
- `node_service.py`: Use `install|start|stop|verify|remove --role relay|worker --home RELEASES --runtime-dir NODE` on a Linux account with a user systemd manager. Preview with `--dry-run`. Install explicitly enables and starts the owned unit and leaves lingering unchanged. The worker role is for an already configured worker. Relay starts without compute enrollment. Verification compares the running executable to the selected daemon. It cannot certify network health. Stop before offline selection. Start after checking the new selection. Existing worker integration, modified units, overrides or mismatched identities require independent review.
- `uninstall.py`: With --role, use the service arguments without the operation for managed service removal. For offline component changes see [Remove the Linux GUI](#remove-the-linux-gui). Stops and disables only an exact matching unit. Retains the user manager, packages, projects, credentials and provider data. See [offline removal](#remove-managed-linux-packages-or-selected-node-data) for a separate package or scoped purge preview.

The accepted receipt pins the exact signed catalog digest. Verify an accepted installation with the original `--home`, `--runtime-dir` and `--generation /absolute/home/VERSION-desktop` or the corresponding headless directory. Catalog expiry blocks fresh staging. Service verification of a previously accepted installation still requires its unchanged signed catalog, expected version, matching components and node fingerprint. Never edit the receipt to repair a mismatch.

- `node_first_run.py`: Validate a versioned first-run file with `python3 scripts/node_first_run.py CONFIG`. The installer invokes the signed generation only when explicitly given `--config CONFIG` and a new absolute `--runtime-dir` under an existing private parent. Use `--dry-run` first. The private release home records setup progress in first-run.json. Repeat the same request to resume. Different requests, an existing unrecognized root, credential loss or an incomplete network selection require review. No background service is enabled by first setup.

For an interactive relay, pass `--gui` and `{"format":1,"role":"relay"}`. Approve only the expected local PID, complete the device and personal prompts, save the network selection and close the window. A temporary daemon runs during the setup window. Keep all interfaces unchecked for client only. Setup requires a desktop session with Python GTK available.

For unattended worker setup, pass `--non-interactive` and a JSON object with `format` 1, `role` worker, `hostname`, `owner` (public personal fingerprint), `protection` unattended and `interfaces` (array of complete active profile IDs, empty for no incoming connections). This explicitly creates a new unencrypted device key under private account permissions. Never supply a private key or passphrase. The daemon reserves the specified owner and stores only the requested network and transit grants. No provider installation, model download or cluster admission occurs. The optional `--activate-offline` checkpoint and service installation are separate operations. Use `--role worker` for a worker with existing unattended protection. The managed service never converts key protection, initializes LAN access or runs the legacy single-program updater.

- `node_upgrade.py`: Managed Linux update coordinator behind `python3 scripts/update.py --help`. Requires a healthy matching Apparat user unit, a signed local bundle, a private release home and room for a separate checkpoint. Use `--apply-managed relay` or `--apply-managed worker` with `--checkpoint NEW_ABSOLUTE_PATH`, the original component selection, `--runtime-dir`, `--home` and `--bundle`. Dry run validates inputs without requesting a stop. Close personal clients and wait for work to finish. A live transit listener requires explicit `--allow-transit-outage`. The daemon exits voluntarily and the coordinator verifies the new owner twice, preserving the previous binaries and checkpoint. Inspect the selection, pending transaction and user service after interruption. A failed post-start check requires investigation before recovery. Never restore over new writes. Local health excludes remote route verification.

- `node_provider.py`: Use `--port 11434` for read-only local Ollama version and inventory counts. No redirects, model prompts or downloads. Optional worker setup field `"provider":{"mode":"existing","port":11434}` checks a loopback service without changing it. This cannot determine other listeners or firewall rules. For an explicitly new Linux NVIDIA container select `"mode":"docker-nvidia"`, `"port":11434`, `"gpus":"all"` and `"image":"ollama/ollama@sha256:..."` with the full trusted digest. Requires local Docker access, existing NVIDIA CDI and permission for image download, all GPUs and persistent storage. This starts a dedicated automatically restarted container with a private volume and IPv4 loopback publication. It never changes another service, installs drivers or pulls model weights. Leave the field out to skip provisioning. On failure preserve the first-run receipt, inspect the installation-specific volume, device access, free space, service health and port, then retry the same request. Service removal retains provider resources.

### Seed a model from an existing Docker volume

- `model_seed.py`: Run `python3 scripts/model_seed.py --container ollama --allow-metadata laya:latest` on the source Linux account with Python 3.11+, Docker read access and space for a separate verified cache under the Apparat node's cache/model-blobs directory. Use `--blobs PATH` instead for an ordinary Ollama blobs directory or `--cache PATH` to specify a private destination. Each component must match the embedded package index. Only the optional metadata switch may retrieve missing small non-weight components. A different quantization, missing file, inaccessible volume or inadequate space stops seeding. The daemon never needs Docker socket access. Run --help for accepted tags.

- `model_access.py`: On Linux with systemd, util-linux and the standard rootful Docker ollama named volume, run `sudo python3 -I scripts/model_access.py --user cj --install` with the actual daemon account. Creates and enables apparat-models-UID.service for a private group and verifies the read-only, noexec, nodev, nosuid blob mount. Omit --install to check only. Unexpected ownership, groups, layouts, mounts or units fail closed. No provider restart. Disable with `sudo systemctl disable --now apparat-models-UID.service` after transfers stop. The view includes all provider blobs, so grant only to a trusted account. The HTTPS service exposes only approved digests.

`pocket_assets.py` is an internal Android wrapper helper. Run `python3 scripts/build.py` for delivery. Python 3 fetches pinned Pocket TTS files, notices and ONNX Runtime into ignored .tools/pocket on first build. SHA-256 mismatch stops packaging. Remove the named corrupt cache entry and retry with access to Hugging Face, GitHub and Maven Central. The APK includes arm64 JNI, three CPU graphs, a Unigram vocabulary and compact Alba and text tensors. Verify with a local chat on the Pixel 4a. Run the helper with --help for its role.
- `pocket_assets.py`: Pins and packs offline synthesis assets.

## Remove the Linux GUI

On the installation account, close the GUI and cleanly stop the isolated Linux node. Use Python 3.11+, OpenSSL, a stopped schema 43 installation, a matching signed release bundle and absolute private paths. Set BUNDLE to the package root, HOME_DIR to the release home, NODE to the runtime directory and SAVE to a new recovery path outside both.

```bash
python3 scripts/install.py --bundle "$BUNDLE" --home "$HOME_DIR" --runtime-dir "$NODE" --headless
python3 scripts/uninstall.py --gui-only --home "$HOME_DIR" --runtime-dir "$NODE" --checkpoint "$SAVE" --dry-run
python3 scripts/uninstall.py --gui-only --home "$HOME_DIR" --runtime-dir "$NODE" --checkpoint "$SAVE"
```

The first command stages signed components. The preview checks the stopped node and capacity. The final command verifies a checkpoint and selects the headless generation. JSON reports the active generation and retained paths. The previous desktop package stays on disk for recovery. The user unit, startup policy and runtime data remain in place. Start and verify the service separately. Reinstall with the matching install command using --gui and --activate-offline with a fresh checkpoint.

A busy node, changed identity, extra package files or mismatched catalog prevents selection. If interrupted, inspect node_activation.py with the same --home and --runtime-dir. Resume the last command with --resume and its transaction ID. Preserve the original checkpoint. Ordinary activation cannot resume this operation. Test with component_removal_test.py before using a new package.

## Remove managed Linux packages or selected node data

- `node_removal.py`: Internal offline preview and confirmation checks used by uninstall.py. Uses the signed package verifier, existing installation receipt and independent recovery inventory. Run the disposable cases in component_removal_test.py. This helper has no standalone command.

Use the installation account with the prerequisites above. Close all clients, drain work, remove the owned user unit separately and stop every external writer. Both the managed and legacy service names must be absent and inactive in the user manager. Resolve a pending transaction or other package versions separately. Run from a bootstrap outside the software and data paths.

```bash
python3 scripts/uninstall.py --remove-packages --home "$HOME_DIR" --runtime-dir "$NODE" --dry-run
```

Read the JSON paths and exclusions. Omitting --confirm is also a preview. To remove the listed signed generations, pointer and acceptance receipt, repeat the command without --dry-run and add --confirm followed by the exact preview digest. This leaves the runtime in place. Reinstall from a signed bundle with a fresh offline checkpoint, then explicitly restore service integration.

Scoped purge is a separate choice **instead of** the preceding package removal. It additionally removes the listed local SQLite files, active device credentials and local personal credential files. Create and independently retain a fresh checkpoint and its inventory_sha256. The backup contains sensitive identity data. Store it privately. Use the checkpoint digest for RECEIPT.

```bash
python3 scripts/node_recovery.py checkpoint --source "$NODE" --destination "$SAVE"
python3 scripts/uninstall.py --purge-node --home "$HOME_DIR" --runtime-dir "$NODE" --checkpoint "$SAVE" --receipt "$RECEIPT" --dry-run
```

Review the exact list before any irreversible confirmation. Cancel by leaving out --confirm. Only a matching purge preview digest can confirm this choice. Both modes preserve unlisted paths, including projects inside data/repos, terminal history, artifacts, provider data, caches, logs, archived keys, OS credential stores, backups and external accounts. Neither operation retires membership or deletes remote history. Treat retained material as private. A changed path, ownership, backup or inventory requires a new review. File removals are individually synced. An interruption can leave a partial removal. Keep the service stopped, inspect the remaining paths and rehearse the verified backup in a new offline location before choosing recovery.
