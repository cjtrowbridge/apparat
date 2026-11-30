# Release Artifacts

Build outputs use this canonical path:

```text
releases/<goos>/<goarch>/<binary>/latest[.exe]
```

The `<goos>` and `<goarch>` directory names use Go's `GOOS` and `GOARCH` values, such as `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/arm64`, or `android/arm64`. The `<binary>` directory is `apparat` for the GUI console and `apparatd` for the headless worker/service.

Generated `latest`, `latest.exe`, and `latest.apk` artifacts are tracked in Git by policy. This directory is the canonical latest-build surface so other devices can pull known-good binaries directly after a build checkpoint is committed and pushed.

The Debian amd64 release host also publishes the Linux ARM64 desktop GUI at `linux/arm64/apparat/latest` and the headless worker at `linux/arm64/apparatd/latest`. Both pass AArch64 ELF and emulated runtime checks. The worker runs its doctor and isolated headless smoke test.
