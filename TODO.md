## TODO

This file is an asynchronous inbox for user-captured tasks and questions. It is not execution authority, a roadmap, or an approved plan. Agents should read it for context, but only act on items here when the user explicitly asks to pull one into the active plan.

Key: `[ ]` pending, `[-]` in progress, `[x]` complete

- [x] include a meter at the bottom of the chat to the right of the permissions selector which shows the total available context versus usage (as a progress bar with different colors) so that we will know if compaction is required. This should also include an estimate of the curren't prompt's context cost as another color on the progress bar sort of adding to the already used context, plus the reserve for the response. If that's more than the total context then we need to compact before starting the next prompt.  we aren't actually implementing compaction yet, just the context usage meter.
- [x] we need a stop button  for chats. the "send" button should change to stop if the inference is in progress. and if inference is in progress and the user types something in the prompt box, the button should change to "steer" and pressing it should steer the conversation.
- [x] the system prompt needs to explain the three permission options and explain that if the agent is in read-only mode, but it needs write permissions to do the task it has been assigned, it can stop and ask the user to switch permissions profiles.