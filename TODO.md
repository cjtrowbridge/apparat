## TODO

This file is an asynchronous inbox for user-captured tasks and questions. It is not execution authority, a roadmap, or an approved plan. Agents should read it for context, but only act on items here when the user explicitly asks to pull one into the active plan.

Key: `[ ]` pending, `[-]` in progress, `[x]` complete

- [x] chat sessions in the lists of chat sessions should have a right-aligned emoji showing their state; the apparat gear animation if they are working, a green check if they are done, a question mark emoji if they have a question, and a red x if there is an error.
- [x] the show/hide progress button should be inside the toolbar in the bubble that has the info and copy buttons, and that toolbar should not expand when moused over, it should just be blank until moused over, so that mousing over bubbles doesn't change the size and shape of the bubbles, it just shows the buttons at the bottom in the blank space that was there before it was moused over.
- [x] settings needs to have a model selector for chat session names. these should be based on the first message in the session. by default, this should be qwen3.5:2b. there should also be a checkbox under that to automatically download this model on all inference nodes. if it's not found on any inference nodes when a session's first prompt is sent, then the first sentence of the prompt should be the title/description of the session. If this model is found on any nodes, then we need an automatic very concise summary to be generated based on what that first message implies the session will be about.