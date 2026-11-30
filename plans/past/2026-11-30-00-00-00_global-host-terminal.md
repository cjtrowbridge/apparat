---
plan_id: 2026-11-30-00-00-00_global-host-terminal
title: Real host terminals for global chat
summary: Start and recover host-account shells for global sessions on their selected Linux host.
status: past
created_at: 2026-11-30-00-00-00
---

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Phase 11C chat terminals. Route every global terminal operation to a host-account-only namespace. Keep old sandbox approvals separate, preserve project shell behavior and require an explicit worker-side host-account grant in addition to existing checkout grants. Verify startup, commands, reopening and revoked grants before release.

- [x] Tested actual host directory writes, host-account recovery and retry, default permissions after migration, and authenticated worker denial, grant and revocation. GUI, application, terminal, persistence and HTTP suites passed. The canonical pipeline records release evidence.
