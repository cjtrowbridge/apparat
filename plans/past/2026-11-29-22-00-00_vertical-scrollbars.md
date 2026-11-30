---
plan_id: 2026-11-29-22-00-00_vertical-scrollbars
title: Visible vertical pane scrollbars
summary: Show and operate independent overflow scrollbars in the responsive HUD.
status: past
created_at: 2026-11-29-22-00-00
---

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Roadmap Phase 8 scrolling and input equivalence. Preserve responsive HUD pane boundaries and existing input ownership.

- [x] Share proportional thumbs, page clicks and captured pointer drags across vertical viewports including terminal history and command browsing.
- [x] Verify wide and narrow layouts, overflow, independent movement and release handling. The complete GUI suite passed, including restoration after transcript reflow. Rendered device-view checks covered 1280×800 and 390×844. Release qualification is recorded by the canonical build in releases/verified.json.
