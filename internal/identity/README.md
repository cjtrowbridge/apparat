# Identity Package

This package owns local identity file handling and diagnostics.

It classifies identity state and contains user/device key, manifest, recovery, and consistency behavior as the identity system grows.

Identity code must redact private keys, passphrases, tokens, raw prompts, raw voice data, and other sensitive material before logging or returning diagnostics.

## Source inventory

- `identity.go`: Creates and persists signing identities with encrypted private-key storage.
- `identity_test.go`: Verifies creates and persists signing identities with encrypted private-key storage.

- `validation.go`: Validates bounded identity files and replaces them atomically.

- `validation_test.go`: Exercises strict identity parsing, key consistency and private-file permissions.

- `session.go`: Loads and locks the node signing session. A verified new generation becomes active through one atomic pointer change. Restoration checks any surviving valid manifest and retains the old generation.
- `setup.go`: Drives recovery, creation, masked password or system protection and optional encrypted portable backup using the platform's native dialogs.
- `access_unix.go`: Restricts the identity directory to the owner before creation.
- `access_windows.go`: Applies an inheritable current-user-only DACL before creation.
- `session_test.go`: Verifies cancellation, restart, locking, wrong-key rejection, recovery and explicit replacement with signing challenges.

- `personal.go`: owns the signed screen name and password-encrypted portable user key. The GUI stores the bundle in `user-identity/user.json` under its node root, separately from device keys.
- `personal_setup.go`: prompts for creation, restore, recovery export and unlock after native device setup. Cancel keeps the local console usable. The headless runtime has no personal session.
- `personal_test.go`: exercises restore, signed profile changes, incorrect passwords and rejection of a bare node backup.
- `device_binding.go`: Issues and verifies a domain-separated signed authorization for a distinct device public key and reads the corresponding signed user profile.
- `claim.go`: Computes stable SHA-256 identifiers used by cluster signatures and personal cluster IDs.
- `policy.go`: Signs proposed administrative edits with both identities, binding the command ID, cluster and base revision.
- `auth.go`: Creates and verifies domain-separated worker login proofs that require both unlocked keys.
- `pair_transfer.go`: Signs the encrypted recovery bundle and saved worker directory for a specific receiving device. The recipient checks the signed profile, device key, envelope signature and recovery password before installing a missing identity.

- `launch_unlock.go`: Wraps the opted-in local personal unlock with the OS-protected device secret and migrates independently protected references after a successful unlock.

- `device_name.go`: prompts for a specific hostname if the OS cannot supply one and saves the installation choice beside its device identity.

- `model_default.go`: Signs and verifies global model default revisions for authenticated replication.
- `relay_hint.go`: signs and checks expiring, worker-specific relay candidates. Invalid or stale hints are ignored.

DiagnosticIdentity requires an active, consistent device generation. Its unlock counter changes at lock, install and successful unlock. Personal.UnlockEpoch lets encrypted installations bind diagnostic reads to one continuous personal session. TestLocalDiagnosticOwner and TestLocalDiagnosticManifest in the HTTP adapter cover lock, re-entry and unavailable keys.

ReceivePair in pair_transfer.go accepts a pre-write callback for a new personal identity. importBundle in personal.go runs it after transfer, password and destination checks and before installing the encrypted bundle. The callback receives only the public user fingerprint. A callback failure stops installation. Ordinary imports and existing unlocked users skip this hook. Verify with TestInterruptedIdentitySave in internal/app.

- `password.go`: Authenticates an offline password-protected device under the caller's exclusive node lock. It reopens the staged ciphertext and checks the active identity and signing challenge before replacing only that key. Failure before promotion leaves the previous file in place.
- `password_test.go`: Exercises legacy and generation layouts, an interrupted change, mode restrictions and restart signature continuity. Run the identity package tests and the daemon terminal setup test together. BenchmarkDeviceUnlock measures a saved synthetic key with -benchmem, excluding enrollment and prompts. It checks the public key after each unlock.
