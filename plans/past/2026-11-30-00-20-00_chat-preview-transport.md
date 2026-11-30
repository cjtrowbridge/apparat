---
plan_id: 2026-11-30-00-20-00_chat-preview-transport
title: Restore live chat generation previews
summary: Exercise the worker preview socket with production traffic metrics enabled and preserve its WebSocket upgrade.
status: past
created_at: 2026-11-30-00-20-00
---

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

Roadmap chat generation previews and README streamed replies. Reproduce using the normal worker middleware and verify that the first reply chunk arrives before provider completion, including after reconnect.

- [x] With worker metrics enabled the WebSocket handshake failed before the first frame. Exempted the preview endpoint alongside the other WebSockets. Three integration runs verified partial reply delivery before completion and prefix replay after reconnect.
