# Apparat UI requirements

[Page hierarchy and feature requirements](page-hierarchy.md) · [Input map](../controller-map.md) · [HUD acceptance](../../playbooks/how_to_add_or_modify_hud_tab_contents.md) · [Architecture](../architecture/daemon-client.md) · [Verification](../verification/daemon-migration.md)

This is the 0.2.1 design and regression contract. Preserve existing behavior unless a linked requirement explicitly changes it. Shared requirements apply to every descendant, including custom drawing, menus, temporary surfaces, system prompts and error recovery. The [tab descriptors](../../internal/hud/tabs.go), [HUD](../../internal/hud) and [rendered adapters](../../internal/adapters/gui) supply the initial inventory. Check the actual build with each supported capability combination before declaring coverage.

Use the [surface register](surface-register.md) for the family and child keys. See the first [physical Android records](pixel-baseline.md) for Projects, Cluster and Settings.

## Definition of a page record

Expand the [hierarchy](page-hierarchy.md) into one record per independently reachable surface during M0. Use the parent ID plus a stable child suffix. Generate parameterized instances for entities, games, providers and conditional controls. Preserve IDs across relabeling. Each record must resolve all 28 fields below directly or by named inheritance. Give a reason for each inapplicable field. An unresolved field blocks parity.

| # | Field | # | Field |
| --- | --- | --- | --- |
| 1 | Stable ID and requirement revision | 2 | Exact visible title, glyph and accessible name |
| 3 | Parent, breadcrumbs and depth | 4 | Entry routes, deep links and return target |
| 5 | Purpose and success condition | 6 | Baseline status, platform and capability flags |
| 7 | User, device, session and permission predicates | 8 | Data owner, query, revision and freshness |
| 9 | Commands, side effects and operation IDs | 10 | Subscriptions, invalidation and resync |
| 11 | Sections, columns, units and sorting | 12 | Controls, enabled states and defaults |
| 13 | Child pages, menus, dialogs and native prompts | 14 | Validation, confirmations and recovery |
| 15 | Initial load and progress | 16 | Empty and partial results |
| 17 | Offline, stale, retry and reconnect | 18 | Locked, denied, removed and incompatible |
| 19 | Editing, draft and persistence behavior | 20 | Refresh policy, scroll and pagination |
| 21 | Keyboard, focus order and shortcuts | 22 | Controller, D-pad and Back |
| 23 | Touch, pointer and gesture arbitration | 24 | Voice, dictation and action provider |
| 25 | Narrow, wide, scaling and safe areas | 26 | Accessibility, sensitive data and diagnostics |
| 27 | Automated and rendered test IDs | 28 | Evidence, owner, open gaps and release gate |

## Shared acceptance

- **UI-01 Navigation.** Preserve the seven-tab order, stable IDs and Settings last for every edition. STMPCK immediately precedes Apparat Global Planning Agent. Retain selection, scroll and focus by entity when switching tabs, resizing and reconnecting. If a target vanishes, explain and select a safe ancestor. Touch, keyboard, D-pad, voice and command directory reach the same permitted destinations. Re-resolve identity and permissions at activation.
- **UI-02 Pages and forms.** Use child pages for multi-choice details with touch-sized 🔙 Back first, then heading and choices. Narrow layouts show the same hierarchy full width. Follow the HUD playbook's form typography, aligned labels, spacing, validation and progressive choices. Test initial focus, Tab and Shift+Tab, arrows, D-pad, Enter, controller A, Escape, B and Android Back. Trap focus within a true modal, prevent click-through, consume dismissal input and restore invoking focus. Cancel preserves previous values. Sensitive or destructive actions disclose target, consequence and recovery and require explicit confirmation.
- **UI-03 State.** Query local daemon snapshots with age, source and per-owner completeness. Distinguish loading, refreshing, empty, partial, cached, unreachable, unauthorized, locked, incompatible, interrupted, retired and failed. Preserve permitted last results on a transient failure. Withdraw revoked data and clear sensitive content on lock. Keep controls responsive on slow hosts. On reconnect resubscribe or requery by revision. Ignore late replies for an old selection. Recover submitted commands by operation ID.
- **UI-04 Refresh.** At the top of a changing collection, a deliberate downward pull shows progress, arms a release threshold and triggers one refresh on release. Short pull, reversal, cancellation and secondary touches do nothing. Offer an accessible Refresh action using the same query, coalesce concurrent requests and show completion or per-source errors. Preserve filters, selection, edits, scroll anchor and last good rows. Prove freshness with a remote mutation. Do not compete with horizontal table scroll, tab swipes, PTT, text selection or native gestures.
- **UI-05 Collections.** Apply UI-04 to Projects and repository pickers, Files directories, Git changes/history/branches, task lists/runs, conversation indexes, device discovery, status, pools, people, queues, inference matrices, model and remote capability lists, eligible changing research and peer lists. Exclude chat streams, terminal and log tails, editors, fixed settings, setup forms, games and static catalogs. Preserve older-message paging and bottom-follow only when already at the live edge.
- **UI-06 Tables.** Actual grid cells with one value per column, readable headings and units, stable row identity and associated action targets. Keep model/device identity visible or readily recoverable during horizontal navigation. Align headers and rows through scroll, long labels, large text, rotation, safe insets and narrow screens. Offer touch pan and focusable column controls. Isolate table gestures from tab changes. Test first, middle and last cells on desktop and Android with actual data. Flattened text fails.
- **UI-07 Voice.** Both PTT controls retain visible labels and feedback for idle, pressed, recording, locked, submitting, cancelled and unavailable. Test hold, drag to lock, stationary threshold, release while locked, finish, cancel, loss of capture, device removal and permission denial. Freeze the role at press. An editor, including action search or a native editor, receives dictation exclusively. Only final commands can dispatch. Local-only processing, no transcripts in logs. Use one deterministic engine for voice and command directory. A unique exact navigation match may open. Ambiguous and suggested matches require choice. No match leaves the page unchanged. Center clarification at two-thirds width and height, support all inputs and consume outside dismissal. Never execute a consequential operation by navigation alone.
- **UI-08 Accessibility and lifecycle.** Provide descriptive focusable controls, visible focus, text equivalents for color and icons, legible contrast, nonoverlapping touch targets and accessible status changes. Test keyboard/IME occlusion, rotation, pause, process death, lock, screen resize, service version mismatch and resume. Keep live subscriptions bounded and detach cleanly. Verify privacy in screenshots, logs, recent-app previews and exports.
- **UI-09 Evidence.** Match each visible operation to its action provider or documented internal input role. Pair a rendered assertion with an observable daemon or platform outcome. Record exact fixture, controls, build, viewport, input path, expected and observed outcome and retained state after reopening. A successful screenshot alone cannot certify a mutation.

Use the [surface register](surface-register.md) for child keys, authority and inherited verification fields. Pending evidence blocks parity.
