---
plan_id: 2026-11-17-15-00-00_desktop-divider-drag
title: Restore desktop divider dragging
summary: Keep the divider's mouse capture through layout rebuilds and qualify the desktop drag.
status: past
created_at: 2026-11-17-15-00-00
---

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Phase 4 HUD panel resizing. Move divider dragging into the shared pointer owner, retain width bounds and verify multi-frame dragging on the Linux GUI. Run the canonical build and qualify all eligible targets before private delivery.

## Phase 4 acceptance · December 20

- [x] Verify the pointer stays captured through two layout changes and release. The [release check](../../scripts/artifact_acceptance.py) moved the divider by 48 and then 100 pixels on Linux amd64 and emulated arm64. In local run tmpoa8jio1o see tests/linux/{amd64,arm64}/apparat/divider-{before,held,released}.png.
- [x] Verify limits and keyboard operation. At 960 × 940 a fixture clamped requests of −500 and 5000 to 170 and 520 pixels. The [clamp](../../internal/adapters/gui/debug_overlay.go) also reserves 220 pixels for detail when space allows. TestDirectionalPaneDivider passed under race detection.
- [x] Release 0.2.12 qualified all five eligible targets and passed authenticated read-back at d287755. This check covers the master-detail divider.
