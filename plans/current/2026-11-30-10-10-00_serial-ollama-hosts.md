---
plan_id: 2026-11-30-10-10-00_serial-ollama-hosts
title: Serial Ollama GPU host setup
summary: Apply single-slot scheduling and target and draft Q8 settings to the supported Docker GPU deployment.
status: current
created_at: 2026-11-30-10-10-00
---

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Roadmap worker onboarding and inference inventory. Preserve existing ports, models, image and hardware options, provide a repeatable new-host entry point and verify the live R720 workers and setup defaults.

- [x] Added the standalone Docker setup command and updated the saved R720 installer and cache-tuning copies. Fresh-host defaults, no-op reruns and rejection of port drift passed automated tests.
- [?] Live rollout on both workers requires their local Docker administrative authorization. Verify readiness and generation after container replacement.

- [x] Use CDI for fresh and migrated all-GPU deployments. Probe Docker device access before replacement and require published API inference with full GPU placement on setup and reruns. Cover rollback and CPU fallback in setup tests.
