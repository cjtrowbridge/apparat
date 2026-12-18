# Scripts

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

VS Code's local `Apparat: Build Pipeline` task and primary play action enter `run_build_pipeline.ps1`. The wrapper installs nothing and does not invoke inference: it checks that `agentic-pipelines/AGENTS.md` and Python are available, then runs `scripts/build.py` exactly once and preserves its exit status. Run it with `-Help` for usage. A missing submodule is repaired explicitly with `git submodule update --init --recursive agentic-pipelines`. Linux/macOS task and launch entries invoke Python directly; Windows retains the PowerShell wrapper. All enter the same bootstrap/source gate inside build.py. Linux is the validated host; macOS/Windows remain independently unverified.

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

On Windows, the pipeline resolves Android's actual launcher names: `sdkmanager.bat`, `apksigner.bat`, and `d8.bat`, alongside `aapt2.exe`, `zipalign.exe`, and `adb.exe`. It constructs child-process `PATH` values using the host path separator so the generated `gobind.exe` remains discoverable by Gomobile, and pins the patched helper plus generated binding module to Go 1.26.11 even when Gomobile's own module declares an older Go version. Both `python scripts/build.py` and `python -m scripts.build` work from the repository root; use the normal no-flag `make build`/`python3 scripts/build.py` workflow on platforms where those commands are available.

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

`bootstrap.py --install-go` downloads the selected Go 1.26.11 Linux amd64 archive from go.dev, checks the official SHA-256, extracts to ignored `.tools/go1.26.11`, and records provenance. Check mode never downloads. Existing installations are validated without replacement; partial archive extraction is discarded on a deliberate retry. Other hosts may use `--go-source`. This patch baseline removes the standard-library advisories exposed by the Phase 8 HTTP surface.

`make build-fast` is a compatibility alias for the full build; test-fast runs unit tests only.

Host formatting is scoped to `cmd/` and `internal/`; `make fmt` must not format source inside framework or vendor submodules.

- `android_release.py`: Verifies Android signing continuity and strictly newer APK publication candidates.

- `build_delivery.py`: Publishes under the exclusive canonical build lock. Stage intended source changes, authenticate Git and the GitHub CLI for the private repository, and run `python3 scripts/build.py`. It fetches the published Android baseline, assigns the next version, validates the APK with the retained signing key and uses the Pixel 4a when available, commits the reviewed index plus qualified outputs, pushes main, then reads the artifact bytes back from GitHub using the authenticated contents API. Re-run the same command after interrupted publication. A non-fast-forward requires reconciling main. An unchanged input set with matching qualified artifacts reuses them and verifies the downloads. The build requires network access and fails if remote verification is incomplete. Other hosts' artifacts remain intact. See `python3 scripts/build.py --help`.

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

Linux GUI artifact qualification enters the STMPCK toolbar with Enter, uses Down to focus the first tile, checks the rendered outline in `gallery-focus.png`, then opens Merge and verifies its saved move.

- `trashcan_acceptance.py`: runs inside canonical Linux amd64 delivery, including reuse. Trusted batch public-key SSH to trashcan0 installs the verified worker in ~/.local/bin after an isolated smoke run and SHA-256 check. SSH unavailability is pending. A reachable incompatible host or failed install blocks publication. Optional systemd user service apparatd.service restarts on replacement.

GUI qualification handles the first-run key dialog through its Cancel control. It checks the ordinary Projects screen with the identity still pending and preserves any identity already on the Pixel.

During Pixel GUI qualification, `artifact_acceptance.py` dismisses the Apparat startup unlock prompt to check offline Projects navigation.

Delivery allocates a shared release number in internal/domain/release.txt before compilation and records it on each rebuilt target in releases/verified.json. Linux-only delivery preserves the last qualified APK and its metadata. Reused outputs retain their original version.

The canonical build requires Git, loopback TCP and writable temporary storage for its workspace role acceptance gate. Before target qualification, it runs the two-worker role matrix and the workspace session boundary test uncached. A failure or a missing test stops delivery before artifact promotion. The gate uses temporary identities and repositories.

- `install_worker.py`: Run `python3 scripts/install_worker.py HOST` from the installing admin’s Linux amd64 or arm64 workstation with a saved Apparat user identity, a verified release and trusted key-only SSH. A desktop with ssh-askpass can unlock a key in the OpenSSH dialog. Headless installs use existing key access. The installer selects the qualified worker using the remote host’s architecture. The target needs Linux amd64 or arm64, an active systemd user manager, permission to enable linger, NetworkManager, Avahi and the Linux discovery dependencies. Uses the service account’s default Apparat root and stock service path. Checks the executable digest, smoke-tests an isolated root, reserves the installer’s public fingerprint, installs the worker atomically and enables its user service at boot. A missing identity, unknown SSH key, conflicting reservation, or failed smoke test stops installation. Repeat with the same admin after correcting the error. Compare the printed worker fingerprint during first claim.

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
