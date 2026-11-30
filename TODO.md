## TODO

This file is an asynchronous inbox for user-captured tasks and questions. It is not execution authority, a roadmap, or an approved plan. Agents should read it for context, but only act on items here when the user explicitly asks to pull one into the active plan.

Key: `[ ]` pending, `[-]` in progress, `[x]` complete

- [x] remove the squiggly equal sign at the begining of the context button
- [x] figure out why cluster status (and some other pages) constantly scrolls back to the top no matter how many times you keep scrolling down and trying to read something below.
- [x] remove inference tasks section from cluster status. change devices to a table. 
- [x] add a list of sections to the text generation page under inference types. It should have a heading for each hostname, briefly listing the cpu/ram/vram/gpu specs of the machine, and then under that a table of moving-average tps benchmarks for prefill and eval on the last five tasks.
- [x] Make the "Cluster Status" heading actually be a heading. its normal font sized.
- [x] remove the claim agreement and text inference providers sections from the cluster status page
- [x] Add a table to the clsuter status page that with columns showing gpu, hostname, moving average last five prefill tps, moving average last five eval tps, how long since last task completed task
- [x] in the tool call box, the reason for the tool call is being showin in the code block as though it's part of the code. it should be above the "Tool Call:" heading, and in the same style as the heading but not bold.
- [x] the draggable column dividers should have a little padding next to them. it should match the padding between the edge ot the screen and the contents of the rest of the app.