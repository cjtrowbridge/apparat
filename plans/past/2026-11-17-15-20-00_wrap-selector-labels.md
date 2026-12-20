---
plan_id: 2026-11-17-15-20-00_wrap-selector-labels
title: Wrap selector button labels within their pane
summary: Use the current pane width to size selector labels and verify narrow desktop geometry.
status: past
created_at: 2026-11-17-15-20-00
---

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Phase 4 HUD master-detail layout. Wrap selector buttons at the pane's inner width, including the reserved Projects action icon area. Verify narrow selector geometry, check the rendered Cluster layout and run the canonical build through private delivery.

## Phase 4 acceptance · December 20

- [x] TestSelectorButtonsFitNarrowPaneAndReserveActionIcon and TestProjectSelectorShowsFullCheckoutLocation passed under race detection.
- [x] Rendered 960 × 940 under Xvfb with the selector set to its 170-pixel minimum. A synthetic [Cluster worker](../../docs/verification/selector-cluster.png) and [registered project](../../docs/verification/selector-projects.png) wrap within their buttons. The capability and configured-action icons remain visible beside the labels. They decorate selectable rows and have no independent action.
- [x] Release 0.2.12 passed qualification and authenticated read-back at d287755.
