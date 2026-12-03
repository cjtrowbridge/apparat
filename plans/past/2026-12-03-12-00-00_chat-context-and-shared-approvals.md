---
plan_id: 2026-12-03-12-00-00_chat-context-and-shared-approvals
title: Chat context size and shared command approvals
summary: Bind context limits to submitted turns and resolve pending terminal decisions across chat clients.
status: past
created_at: 2026-12-03-12-00-00
---

# Chat context size and shared command approvals

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

The operator approved implementation for Projects and Global Planning. Extend the roadmap's terminal handoff and composer reasoning controls. Preserve terminal grants, transcript ownership, stable job identity, the usage meter and existing chats.

- [x] Add scoped defaults, transcript overrides, a composer picker and immutable per-turn provider limits.
- [x] Serialize decisions at the transcript owner and deliver execution to the chat's terminal.
- [x] Verify provider packets, handoffs, races and navigation. The no-flag release pipeline qualifies and publishes the resulting artifacts.

## Evidence

The authenticated worker fixture uses separate phone and desktop credentials, a separate Bash host and a file in a temporary checkout to verify one execution after repeated approval and a competing denial. Both project and global transcript tests cover denial with a message and stale decisions. Provider and storage tests cover the captured window, distinct scope defaults and preservation of model choices. Rendered phone and desktop tests exercise the chooser, inheritance and keyboard focus. The canonical release report is at `releases/verified.json`.
