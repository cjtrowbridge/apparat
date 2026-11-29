## TODO

This file is an asynchronous inbox for user-captured tasks and questions. It is not execution authority, a roadmap, or an approved plan. Agents should read it for context, but only act on items here when the user explicitly asks to pull one into the active plan.

Key: `[ ]` pending, `[-]` in progress, `[x]` complete

- [x] the split terminal/chat view should be the default on desktop (50/50), while just the chat should be the default on mobile
- [x] the message that says "[hostname] is preparing your promt." doesn't make any sense. It never moves on to the generate a response item until it's over. If we want to actually show the difference between prefill and eval, we need to figure out how to actually do that, otherwise these two items should be combined and it should just say something like "[hostname] is working on your prompt."
- [x] in chats, the send button should be right-aligned, and it needs to look like a button.
- [x] update the approval dialog to have an option to deny and reply with a message