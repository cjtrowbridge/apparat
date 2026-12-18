# `apparat`

`cmd/apparat` is the GUI console entrypoint.

It loads configuration with binary name `apparat`, creates the shared application runtime, supports `--smoke-test` and `--doctor`, and starts the GUI adapter during normal execution.

At startup it prints the selected runtime root and `last_run.log` path before entering the Ebitengine loop. By default on Linux, the GUI runtime root is `~/.local/share/apparat/node` unless `XDG_DATA_HOME`, `APPARAT_RUNTIME_DIR`, or `--runtime-dir` overrides it.

The desktop release pipeline builds this command with the `gui` build tag into:

```text
releases/<goos>/<goarch>/apparat/latest[.exe]
```

The Android release pipeline does not use this desktop command as the render entrypoint. It binds `cmd/apparatmobile` and the tracked `android/apparat` wrapper into:

```text
releases/android/arm64/apparat/latest.apk
```

Legacy direct-gomobile packaging files in this directory:

- `AndroidManifest.xml`: owns the package ID `com.cjtrowbridge.apparat`, app label `Apparat`, launcher `GoNativeActivity`, portrait phone orientation, debug metadata, and `INTERNET` permission for HTTPS over external WireGuard/local networks.
- `gomobile_app.go`: is Android-only and references `github.com/ebitengine/gomobile/app` so the Ebitengine gomobile builder recognizes the package as a mobile app.

Android broad storage, microphone, VPN-service, and app-managed WireGuard permissions are intentionally absent until those behaviors are implemented and validated. The build helper patches gomobile so the APK declares `minSdkVersion=23` and `targetSdkVersion=30`, preserves modern manifest attributes, signs with a generated debug keystore, and links the native library with 16 KB page alignment; release signing and store packaging are future work.

On Linux, normal GUI builds require Ebitengine native desktop dependencies such as X11, cursor, randr, xinerama, xi, OpenGL, xxf86vm, and ALSA development headers.

## Source inventory

- `main.go`: Parses command options and runs the GUI console.

Phase 8 adds `--demo-services`, `--services`, `--backup`, and `--restore-backup`. GUI/headless are alternative owners of the same locked node root; see root README for migration and recovery. API hosting requires an explicit grant. Linux headless configuration uses api-list, api-grant RULE, api-revoke RULE and api-disable.

A Linux self-update restart returns reserved exit result 75 internally after GUI close. The entrypoint closes the node before re-executing its original path and arguments; failed shutdown prevents restart. No shell, detached launcher or second node owner is involved. A failed exec leaves the updated binary available for a normal Steam relaunch.

### Development attachment

- `attach_linux.go`: Use `apparat attach --runtime-dir PATH` with a separately running experimental desktop service on an isolated private root. Service state, window geometry and local presentation settings go through the Linux client. No GUI-side node initialization, migration or standalone self-update occurs. The remaining features have not migrated. Do not use this preview for normal work.
- `attach_other.go`: Reports unsupported attachment without creating an owner.

Check Settings for Local daemon. Closing this client must leave the service running. A missing owner fails before opening a window. Restore the correct service and retry. Exercise the attachment tests under the build gate.
- `attach_linux_test.go`: Starts a disposable owner in another process and connects twice through the GUI entry path. Checks stale writes, prohibited operations and owner loss.

On an isolated Linux desktop use `apparat attach --personal --runtime-dir PATH` for a personal session. Compare the PID printed by the launcher with the daemon's approval prompt. The daemon must have access to the same graphical session. Deny unsolicited prompts. Voice capture, model files and game state use client-side platform adapters. The daemon owns SQLite, identity and authorized worker requests. Exit on loss of authorization. Save unsent work before the current 30-minute experimental limit. See the [rehearsal](../../docs/verification/desktop-rehearsal.md).

With a default Linux daemon locator, ordinary startup follows attach --personal. Test both a live owner and a stale locator with attach_linux_test.go.
