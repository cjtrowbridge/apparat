# Config Package

This package owns runtime configuration parsing and path resolution.

It defines GUI/headless/auto modes, command flags, environment precedence, one default node root and explicit independent roots, and derived paths such as database, logs, identity, cache, artifacts, backups, recovery, and `last_run.log`.

Configuration code should stay deterministic and testable without opening databases, starting the GUI, or touching network services.

## Source inventory

- `config.go`: Defines configuration values and their defaults.
- `config_test.go`: Verifies defines configuration values and their defaults.

The experimental Linux `apparatd --desktop-service` mode selects a non-worker role. It rejects GUI, demo, maintenance and smoke combinations. It never implies provider setup. Existing worker invocations are unchanged.

OutboundOnly excludes terminal chat from worker eligibility and inbound discovery. An address alone cannot enable the local diagnostic service. TestTerminalClientOnly in cmd/apparatd checks Linux process sockets while creating and listing a conversation.

Linux resolves an implicit installation from the supplied environment. A missing home with no XDG data directory, a relative default or an empty directory flag fails before opening storage. TestLinuxUnavailableHome checks these cases and the explicit paths used by managed services. Run it with `python3 scripts/build_gate.py -- go test ./internal/config`.
