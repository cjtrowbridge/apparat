## TODO

This file is an asynchronous inbox for user-captured tasks and questions. It is not execution authority, a roadmap, or an approved plan. Agents should read it for context, but only act on items here when the user explicitly asks to pull one into the active plan.

Key: `[ ]` pending, `[-]` in progress, `[x]` complete

- [x] the split terminal/chat view should be the default on desktop (50/50), while just the chat should be the default on mobile
- [x] the message that says "[hostname] is preparing your promt." doesn't make any sense. It never moves on to the generate a response item until it's over. If we want to actually show the difference between prefill and eval, we need to figure out how to actually do that, otherwise these two items should be combined and it should just say something like "[hostname] is working on your prompt."
- [x] in chats, the send button should be right-aligned, and it needs to look like a button.
- [x] update the approval dialog to have an option to deny and reply with a message
- [x] make all tool calls require a detailed explanation of why they are necessary, and show that at the top of the tool call.
- [x] we need to add an option to all replies from the ai in the chats to fork the chat at that point. the new chat should be called "Forked: " and then the name of the old chat, potentially with an increment in parenthesis ie Forked(1): xyz, if there are other forks with the same name.
- [x] review the confusion in the latest reply in the global chat. the agent is not understanding the overall architecture of the relationship between apparat nodes and apparatd nodes. its starting to go down tangets trying to guess and understand what's going on. all of this basic stuff should be clear to it based on the system prompt alone. do a deep dive and make recommendations about how to resolve this architectural issue with the prompting.