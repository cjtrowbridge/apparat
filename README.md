# Apparat

<img src="internal/adapters/gui/logo.png" alt="Official Apparat gear" width="80" height="80">

Apparat is a controller-first console for building and operating a personal-area network: a cluster made from some or all of one person's computers, handhelds, phones, servers, single-board computers, and compute devices.

The cluster coordinates projects, typed compute and inference services, durable message queues, automation, and device capabilities. Apparat initially uses a game engine to deliver a portable HUD rather than to build a game. Gamification comes later. The first target is Steam Deck, followed by Debian/Linux, Windows, macOS, and Android; both headless workers and the full UI/UX.

The canonical implementation sequence lives in [ROADMAP.md](./ROADMAP.md). Product implementation proceeds through focused approved execution plans bound to its phase checklist and the detailed contracts linked from this README.

## Apparat 0.2.1

The [approved plan](plans/current/2026-12-17-21-39-47_universal-daemon-and-lifecycle.md) makes `apparatd` the minimum installation. It owns device identity, storage, replication, authenticated transit, queues and enabled services. A desktop GUI connects locally and can close while the daemon continues authorized work. Compute is optional. Android packages the runtime and GUI together under mobile lifecycle limits. iOS remains a future target.

Read the [architecture specification](docs/architecture/daemon-client.md), [installation, first run and upgrades](docs/lifecycle.md), [UI requirements](docs/ui/README.md), [page hierarchy](docs/ui/page-hierarchy.md) and [verification matrix](docs/verification/daemon-migration.md). The [roadmap](ROADMAP.md#apparat-021) governs migration order. The 0.2.1 release includes the daemon and client alongside the legacy launch path. Installing updated binaries alone does not convert a legacy desktop to a managed service. Keep a legacy transit GUI open and unlocked until you verify the independent relay. See the [rollout and recovery notes](docs/verification/migration-baseline.md#private-rollout-on-2026-12-18) for tested scope and remaining checks.

See the [isolated daemon and client rehearsal](docs/verification/desktop-rehearsal.md) for the implemented subset, test commands, and remaining migration boundaries. The development display has limited permissions. On Linux, launching `apparat` with the daemon locator present opens a personal client. The daemon checks the connecting executable against the signed release. An unfamiliar client can trigger an approval prompt. Personal key unlock remains separate. Save edits before disconnect or expiry.

In an isolated Linux installation, the [managed update rehearsal](docs/verification/desktop-rehearsal.md#managed-update) covers voluntary shutdown, checkpoint verification and local readiness. The installer can explicitly enable a matching user service. For a stopped installation, [remove the GUI from the active generation](scripts/README.md#remove-the-linux-gui) while keeping the service configuration and node data. [Offline package and node removal](scripts/README.md#remove-managed-linux-packages-or-selected-node-data) requires an exact preview and separate confirmation. VS Code tasks **Inspect Linux node**, **Inspect Linux selection** and **Check Linux setup file** call the read-only helpers with paths you supply. Use Python 3.11 or newer. Check the paths, private permissions and installation receipt if inspection fails. Never paste a key or password into a task prompt.

## Vision

Personal computing is increasingly distributed across devices with very different strengths: a handheld is convenient, a workstation has storage and a keyboard, a server is always online, a Jetson has inference hardware, an old cell phone is just as capable as a Jetson, only slower.

Apparat treats those devices as one personal cluster. From one HUD, a user should be able to:

- Chat with real friends and deliberately share unused inference capacity with them.
- See which devices are online, what they can do, and what they are currently doing.
- Open project workspaces containing chats, files, artifacts, and safe Git operations.
- Route text, image, video, speech, and research workloads only to devices, pools, services, models, or fallback queues that support the requested workload class.
- Run scheduled, webhook-driven, event-driven, and manually approved automation.
- Delegate explicitly budgeted compute to validated public-interest research.
- Continue useful work while devices are offline and reconcile durable state after reconnection.
- Use controller-first voice and text interactions without giving up keyboard, mouse, touch, or headless operation.

### Conversational control of the cluster

The goal is for a user to operate their projects from one ongoing conversation. Holding push-to-talk (PTT) and asking “How is project X going?” should bring back what is running, what finished, what needs a decision and how recent that information is. The user can ask a follow-up, delegate work to a project session or open that session to take direct control. A focused text field keeps PTT for dictation. Exact navigation commands retain their existing behavior.

The global conversation and project chats use the same small Go harness with different scopes. Each project owner hosts its own conversations and their work, so closing a HUD or switching devices leaves active sessions on the owner. A project may have any number of saved and concurrently active sessions, subject to available resources. Authorized clients use the owner's REST API to read state and submit requests, and its authenticated WebSocket to follow updates. A session can use a permitted Ollama service elsewhere on the cluster or call a configured cloud provider such as Cerebras or OpenAI while the project owner retains its history and authority over tools and approvals.

On wide Linux displays an attached client refreshes history from other devices while keeping the current conversation selected. Global chat displays saved session history and conversation text from this device while it checks workers for updates. A conversation first opened on this device may need to load from a worker.

Pi is the design reference for the interface a model sees during a turn, including tool definitions, calls, results and discoverable skills. The aim is to reuse familiar conventions in a native Go runtime and test whether models tuned for Pi make fewer invented or malformed calls on Apparat tasks. The first meaningful measure is whether a user gets an accurate answer or the intended authorized action.

The static Apparat system prompt describes a project lookup tool. One call can list the projects visible to the caller or select a particular project, with its owner, active sessions, work in progress, results, pending decisions, next steps and the freshness of each report. Changing project details enter the conversation through tool results. Stable instructions and tool definitions form a reusable prompt prefix. Project sessions include the owner checkout’s root AGENTS.md when present (lowercase agents.md is accepted). Global sessions use the shared instructions. The system prompt always ends by asking for exactly “Ready for prompt.” The request constructor replays that fixed assistant acknowledgement immediately before conversation history, outside the saved chat. A provider with warm-up support can generate the acknowledgement once for the identical prefix and reuse it across matching sessions. On backends with persistent prompt caches, the goal is to prefill that prefix once and restore it from disk when a session starts. Cache reuse and time to first useful output must be measured for each backend.

PTT and typed chat share a deterministic path for known requests. For example, within a project, “commit everything and push” should invoke that project's authorized, repeatable Task directly. The Task runs its checks and reports what actually happened, including partial success such as a local commit followed by a rejected push. Recurring requests with a stable trigger, scope and expected behavior should become named automations. An unfamiliar failure is a reason to use inference to diagnose the case. When the resolution generalizes, verify it against the failure and incorporate it into the automation so the same case can run without model inference next time.

Global chat shows one send checklist under each pending message. A single model-work row stays active while the worker handles the prompt. Live reasoning, tool generation, and reply events update that row when available. A green check confirms a completed step, the spinning gear marks the current wait, and empty squares show upcoming steps. A red X marks a stopped send and displays the reason. Host-specific actions appear as indented checklist rows and retain their latest result on the viewing device. Reveal the reply toolbar and select **Show progress** to review its completed steps.

An inference call is a durable asynchronous operation. Every global or project session must be able to wait indefinitely, both in the pool queue and after a provider accepts the call, including before the first token or between tokens. Project sessions may wait hours while the same hardware serves higher-priority PTT work. The session owner records the pending turn and stable job ID before submission and resumes it when the queue owner records a result. An open global or project chat subscribes directly to its generating worker. Until the worker reports streamed output, the gear shows that it is working on the prompt. Reasoning tokens change the status to “Thinking”. Visible output appears above the gear as it arrives, with “Generating reply” beneath it. Tool generation has its own status. Closing the view releases its subscription. Reopening loads the live prefix or the completed transcript. An immediate reply takes the same path. Waiting sessions release execution slots and survive HUD disconnects and host restarts.

**Projects → Chat** opens a fresh composer. Sending the first message uses its opening sentence as the initial title. In Settings, **Chat session names** selects a naming model (default `qwen3.5:2b`) and offers automatic downloads through administrator connections to inference nodes. When a worker reports the selected model available, a separate tool-free inference job summarizes the first message. The owner keeps a manually edited title and retains the opening sentence if naming is unavailable. Global and project session lists show a rotating gear for work, a green check for completion, a question mark for a terminal decision, and a red cross for a stopped turn. In session history, bold names sit above a regular-weight Last Update line showing relative age and local date and time. Older global sessions use their most recent recorded activity when an exact update timestamp is unavailable. Back opens session history. For filesystem projects, sending creates a session in the owner's `.apparat/chats/` directory. The conversation shows user, assistant and pending turns, the project model chooser, and a fixed composer. Use the pencil to rename it. In a narrow project conversation, scroll to the top for workspace navigation. When the keyboard leaves little space, model and attachment controls scroll above the messages. The editor, Send and PTT stay accessible. The open conversation refreshes replies while preserving its compose buffer. An owner-saved turn can still be awaiting dispatch. Older workspace threads and Android document-provider projects retain their existing posting path.

In global and project chats, the rectangular Send button sits beside the message input. The round PTT button sits in the lower-right corner. Both controls have the same height, blue fill and light border. Scroll up and select **↓** to jump back to the bottom. Each tool request starts with a bold **Tool Call:** heading above its green monospace content. Each permitted operation saves its result once. Its child session receives the parent’s assignment and selects line ranges using the read-only excerpt tool. The owner copies exact source bytes and the child supplies a separate answer. The parent model grades the child as success, not found, or failed instructions, with a reason. Select **View result** to inspect the raw receipt and private fork attempts, including rejected calls. Child extraction and answer generation each have one repair attempt. An unavailable or invalid parent assessment remains pending and retries with backoff using the saved evidence. Legacy turns retain their original takeaway. Terminal commands display their shell text with the original quotes and line breaks. Hover over or activate a message to reveal 📋 Copy and ℹ️ Information. Global and project bubbles and live previews render CommonMark with GitHub Flavored Markdown extensions. Copy preserves source Markdown. Links are styled text and images show their alt text. Embedded HTML is suppressed. Information shows each completed model call, prefill and evaluation throughput, durations, and any speculative decoding counters supplied by Ollama. Back returns to the conversation. Older replies can lack measurements.

The inference order is Chat Pool (global planning), Project Pool (project sessions), Comrade Pool, then Research Pool. Each model step has one stable job ID. Any node can write a claim proposal. For a worker-owned chat job, the worker that owns the job records one executor before inference starts. For new work the first free eligible worker can claim the job even when other replicas are unreachable. After an owner restart, a job recovered from the queue can wait for every active peer to check its claim history. If a peer reports an earlier completion, compare receipts for that same job before retrying. Pausing the executor does not erase a completion that another worker recorded. Upgrade every worker before relying on that check during recovery from backup. Returning replicas receive the completed result. Client-owned submissions use the agreed voting roster. The existing hash-text worker already exercises the prioritized atomic claim on its local queue; text inference uses the worker’s advertised model and the user’s pool permissions. Personal is retired from active scheduling and pool configuration. Historical policy and task receipts remain readable through their original records.

**Cluster → Cluster Devices → this device → Performance** captures timestamped hash-queue counts, eligible backlog, oldest eligible creation time, live and expired leases, update draining, and local Ollama inventory freshness and availability. The existing peer inventory poll records worker reachability with elapsed time. Record a diagnostic session for successive samples or save a paired capture as an administrator. When workers have the same name, check the device ID suffix before saving a paired capture. If access changes, refresh the page. If a worker is unreachable, check the local capture before trying again. Several successive samples with eligible work, zero active leases and no drain identify an unserved queue worth investigating. Cluster Status shows the live model slot and the time an eligible turn first waited for a claim. Captures contain counts and worker identifiers, without prompts or model replies.

Authenticated cluster workers participate automatically. A single worker claims work locally. Adding a worker synchronizes its authenticated identity and address during normal cluster discovery. Each worker remembers previous peers across disconnects. A worker takes the highest-priority permitted job when its fresh Ollama inventory contains a text model with the requested tag or digest. On each worker, an exact tag-and-digest match wins, followed by a digest-matching local alias, then the requested tag with a different digest. A tag match can therefore serve a different version. The worker calls Ollama with its installed tag and records measurements against the model it served. User access to text generation follows pool policy. Hash-service assignments control the hash service. During a coordinated updater restart, the remaining workers keep serving and the returning worker reconciles job receipts before voting again.

Global Planning Agent sends persist on the originating device before transfer. If the display loses confirmation, reopen the same conversation and check the pending message. Retrying the unchanged prompt in that composer reuses its turn ID. A worker rename during retry preserves the original snapshot. Local copies alone cannot confirm worker receipt. When a delayed confirmation appears, Apparat clears only the matching prompt and keeps a different draft. An agreed worker orders edits for each global session and all roster workers receive private, revisioned replicas. Their Markdown transcripts live under the worker artifact directory at `global/<user>/.apparat/chats/`. The originating app refreshes pending transcript revisions in the background even when its chat tab is closed. A second signed-in device can open a session through history. Project turns keep their Markdown on the project owner. The owner stores a frozen packet per model step, queues global steps in Chat Pool and project steps in Project Pool, applies tool results and submits the next step if needed. The pool browser exposes a user's task inputs and outputs. Exact owner-supported chat commands such as “list projects” complete without consuming a model slot.

Wide desktop Global Planning shows session history, the selected conversation and its terminal in three equal columns. Select a session to switch the conversation and terminal together. Drag either divider to resize adjacent columns. Narrow windows and mobile retain the Chat, Split and Terminal views. Desktop project chats start in a 50/50 split. Mobile chats start with the conversation alone. Use the view buttons to switch, or drag the divider to resize Split. Global chats initialize a real Bash terminal on the selected Linux host with the host account’s files, processes and network. Project chats default to an isolated terminal. Focus the terminal screen to type, use Ctrl+Shift+V to paste and Ctrl+] to return keyboard control to the HUD. Back lists this chat's terminals and ➕ opens another. An Ended terminal retains its last screen. When the agent needs another command, it can call `terminal_open` to start and select a fresh shell of the same type on the same host. Always Ask shows an approval for opening the shell and another for the command. Yolo permits automatic recovery. Read-Only permits screen inspection. Project terminals use the checkout owner. A new global chat uses the originating device's local clone directory, and a client without local terminal support can select an authorized Linux worker checkout. For a bound worker, global chat requires the explicit host-account grant in addition to terminal view and control. After upgrading, existing global chats keep their conversation and host binding and start with a new terminal selection and Read-Only command permissions. Project sandbox hosting requires Bash, prlimit, a user systemd session and Bubblewrap with `--disable-userns`, `--size` and `--clearenv`. If the owner reports a missing option, update Bubblewrap on that Linux host and reopen the terminal list. The host checks the installed options before creating an isolated session. Project chat can show the same host requirement after a failed start without retrying the shell. Local namespace policy can still prevent startup. Start Apparat with the session’s normal XDG_RUNTIME_DIR. If a live screen, input or resize loses its connection, Apparat clears queued keystrokes and hides the previous screen. For temporary unavailability, timeouts and interrupted reads, it tries to read the same shell again after delays of 1, 2, 4 and 8 seconds. It never resends input during recovery. Check what reached the shell before typing again. If recovery fails, reopen the shell from Terminal sessions. Update both the Linux service and attached display for automatic recovery. An older service can return a generic error that requires reopening the shell.

On a phone, open **Projects → Chat** and choose Split or Terminal. In narrow split views of project and global chats, scroll the terminal toolbar to see the full host and status. Scroll the project controls above the shell to return to project navigation. Scroll down in that toolbar to reach session selection, settings and Paste. With the keyboard open, the model and attachment choices move into the scrolling project controls. The message draft stays beside Send. In Android landscape, when the keyboard leaves very little room, only the active editor, its controls and PTT stay visible. Hide the keyboard to see the whole conversation again.

Terminal controls apply to the shell on screen. If you switch hosts, environments or sessions, check the new screen and choose the control again. In **Projects → Terminal**, the input draft is separate from chat. Refresh and Retained output preserve it. Choosing another shell or losing permission to view the session clears it. Send line adds Enter and Send text without Enter sends the draft as typed. Take control and End session each require a second press on the matching Confirm button. In chat, Paste sends directly to a running shell.

The permissions button sits between Model and Send. 🔒 Read-Only lets the agent observe terminal output while you operate the shell. 🔍 Always Ask lets you approve once or choose **Always allow this exact command**. The terminal host remembers that choice for this device, user, chat and terminal. Changing any command text, including whitespace, prompts again. A rule for another shell or controlling device leaves the request open for review. Read-Only overrides remembered approvals. Choose **Deny with message…** to tell the agent why you declined or what to try next. **Deny and send** returns your message with the denied tool result. **Cancel** returns to the pending decision. 🦅 Yolo runs agent commands automatically in the chat's selected terminal without per-command approval. Isolated shells have a read-only checkout, private temporary storage and no network; the host-account shell runs with the terminal host account's privileges and network. Agent commands run at the selected shell’s empty prompt and share its working directory and variables. The project chat session chooser on Linux also offers a local host-account shell. The chat releases its inference slot during each wait. The purple panel above the message input shows the terminal and command. Always Ask waits for your decision, including when you leave the chat. Open the conversation on another device signed in to your identity to approve, deny or send a denial message. The chat owner records the first decision for that tool call. A worker-hosted terminal continues with the desktop app closed. A terminal hosted by the desktop itself needs its runtime online to execute the accepted decision. Approve once starts the command wait on dispatch. Its timeout is capped at 30 minutes. Denial or a command result resumes the same conversation with a new inference task. An expired wait can leave the process running; inspect its terminal for progress.

In global and project chat, Apparat rechecks the pending request when you choose an approval. If the permission, terminal, host, shell mode or command changed, the old button can no longer submit a decision. Global chat also checks the selected checkout and terminal binding. Review the current request before approving it.

Global and project agents receive a role map and session facts for the sending GUI, transcript writer, inference executor, terminal controller, terminal host, checkout and last observed shell mode. An isolated shell shows its mounted directory and private process and network view. Missing services there cannot establish the installation state of a physical host.

Select a completed assistant reply and choose **Fork here** to continue from that point in a new chat. The fork copies earlier messages and tool history. It starts with the name **Forked: original title** and adds a number for subsequent matches. Every new tool call requires an explanation of its purpose, shown above the call in the transcript and terminal approval panel.

Terminal approvals appear beneath the tool request as right-aligned decision cards. ✅ approves once, ❌ denies, ❌❓ denies with a reply, and 💯 remembers the exact command for that terminal. The card appears when you choose, shows delivery progress, and stays in the shared transcript after acknowledgement. Later matches identify the saved rule. The initiating device saves an observed terminal result before sending it to the chat owner. Retry resends the saved result without executing the command again. If the wait expires before a result is observed, inspect the terminal to see whether the process is still running.

**Cluster Status** opens with physical CPU cores, logical threads, RAM, dedicated VRAM, mounted disk capacity and estimated total INT8-equivalent operations per second. Linux workers count physical PCI GPUs even when utilization counters are unavailable. Virtual console adapters and display connectors are excluded, and NVIDIA memory reports are matched to the same PCI card. Totals follow cluster membership. Each worker keeps the last installed capacity reported by its authorized GUI devices, and each GUI saves the hardware directory from its workers. A temporarily offline worker still contributes its last known capacity. When a signed directory removes a device from your view, its capacity disappears with it, even if the next hardware refresh is delayed. “Includes saved reports that may be stale” appears when any contributing report lacks fresh observations. Check Connection, Last contact and Inference under Devices before relying on that capacity. Devices awaiting a first report appear in the coverage count. Fractions beside a metric show partial coverage. Linux reports from the same boot count once. The compute score adds a one-time 50 ms scalar CPU sample saved in the node database to reported GPU FP32 estimates, then multiplies by four. Linux estimates AMD compute from KFD topology or the identified Apple D700 board rating. Detected GPUs without a rate appear in the coverage note. The device list includes GPUs awaiting measurements and shows each worker’s cumulative reported output tokens and completed provider prompts. Authenticated inventory and database synchronization carry the counters. The desktop grid fits up to four columns.

When a queued chat lists a worker awaiting confirmation, check Cluster Status. The worker may be offline or may still need the queued request. Wait for synchronization and check the same job again before submitting more work.

**Cluster Status** shows hardware and device inventory. When device names match, compare the fingerprint shown under each name in Cluster Devices. Renaming this installation saves its name locally first. If the worker cannot confirm the cluster name, reopen Cluster Devices and check the same fingerprint before publishing again. Command search shows the same distinction. Text Generation keeps reports from different device identities separate even when their hostnames match. Each device’s inference totals list tokens generated and prompts served on separate lines. Text Generation shows each device’s lifetime Tasks Completed, including successful calls of any size. Each model’s prefill and evaluation rates use its own latest five qualifying calls on that worker for your account. A call qualifies with more than 100 uncached prefill tokens, more than 100 generated tokens, and positive durations for both phases. Each rate divides the combined token count by the combined time for its phase. Missing rates appear as dashes. The gear beside Cluster Status opens Cluster settings, where OpenAI and Cerebras appear as disabled cloud API options. The cold recheck interval is three seconds. After five observations of each kind the worker targets three times the slower p99 of all-validator confirmation and applied-event propagation. It uses up to 128 samples per series, increases immediately, decreases gradually and floors the interval at 250 ms. A missing reply from a required claim participant delays execution. An elapsed interval triggers a new inspection. Each validator answers a reservation request in memory. Every validator must then persist the same ownership receipt before the executor records its unique provider start. If the worker loses the provider connection or restarts after that start, the turn reports an unknown outcome and retains the original attempt.

The [rotating Apparat gear](./wait.svg) represents a session waiting for a reply. The gears keep turning across the cluster while an individual session waits its turn. Pair the gear with the owner’s recorded status so the user can distinguish queued work from generation in progress.

If a worker finishes without returning any answer or tool call, the chat shows the empty-reply cause and automatically retries the saved inference step with backoff. Earlier tool results and approval decisions stay in the turn. Pool priority determines which eligible job starts next. Elapsed time alone never fails, cancels, duplicates or reroutes a session inference job. Transport requests can reconnect and worker leases can renew independently of token delivery. After an interruption, reconcile the existing job before considering another provider attempt. If the executor records an unknown outcome after losing the model connection, the chat owner automatically retries that step from its saved request. The same turn keeps its completed tool results and approval decisions. Repeated interruptions increase the retry delay up to 256 seconds. The Current Request Status box explains what the worker observed, such as a restart or a response stream ending early. The recovery note stays with the turn after it receives a reply. The operator can inspect or explicitly cancel pending work.

When a worker advertises selectable reasoning modes for the chosen model, global and project agent chats show **Thinking** immediately left of the context size selector. Open it to choose an advertised level or **Use global default**. The latter shows the configured level in parentheses and the menu identifies its Settings location. Settings → Default thinking level starts at Medium. All sessions follow that setting until explicitly overridden. A saved session’s override travels with its transcript across devices, and restoring the global default resumes inheritance. A cluster administrator can change the shared default, and standalone consoles save it locally. On/off models use On for positive settings. For a missing named level, Apparat selects the closest advertised level, preferring the lower level on a tie. Send and Steer capture that setting for the new turn. Main-chat continuations and retries reuse it, and the worker must advertise the chosen value to claim the request.

Open **Context size** in a global or project chat to choose a supported token window. The compact button shows **Max** or the current size. Choose **Save … for this chat** to keep an override across devices, or **Set … as project default** or **Set … as global chat default** to have this chat and other inheriting chats use that size. Each project has its own default. **Use … default** restores inheritance. The initial default is **Model maximum**. Send and Steer capture the window for the new turn, including its main-chat retries and continuations.

Global and project agent chats show a separate context usage meter. Before a response reports usage, the button shows **Context** and the advertised token limit if available. Once usage is measured, the button shows **(used + reply reserve) / context capacity**. Used includes the current draft estimate. The ratio stays visible if the total exceeds capacity. Blue shows reported prompt and available output tokens from the latest response, amber estimates the current draft, and purple reserves 4,096 tokens for the next response. Open the button for an expanded context bar and a labeled breakdown of reported usage, draft cost and reply reserve. The details show the selected model’s advertised runtime window and model maximum, when available, even before sending a message. Across eligible workers the meter uses the smallest reported window. If the runtime window is unavailable, the meter uses the reported model maximum as an upper bound. A saved advertisement for the same model digest can supply that maximum when reopening a thread. A question mark in the denominator means neither limit is available. When the estimated total exceeds a known window, shorten the draft or start a new session. Automatic compaction is pending.

The agent can use knowledge reads and observe the terminal in Read-Only. When a necessary terminal action is blocked, its instructions direct it to name the host and action and ask the user to select Always Ask. The selector also offers Yolo for automatic terminal approvals.

While a request is pending, activate **Stop** to end that turn, or enter guidance and activate **Steer** to continue in the same conversation. The session owner preserves the interrupted turn and its tool history, rejects late responses, and requests cancellation of its worker generation. Previously dispatched terminal commands can still finish on their host.

## MVP

The MVP is deliberately smaller than the complete vision. It proves the architecture with one Steam Deck console and one laptop or headless Linux worker.

The next milestones deliver offline local repos, then trusted cluster membership, then a read-only catalog of projects hosted by members. The eventual two-device queue proof proceeds as follows:

1. Both devices are connected through an externally configured WireGuard network.
2. A temporary static peer manifest may be used for the earliest smoke test.
3. The final proof uses authenticated enrollment and a signed cluster directory.
4. The Steam Deck submits an idempotent echo or mock-inference job to the queue-owning worker through HTTPS REST.
5. The queue owner validates the request and persists the authoritative queue entry in SQLite.
6. An authorized inference worker pulls a leased task from the queue owner through HTTPS REST, executes it, and posts the result back to the owner.
7. Either device may restart or temporarily disconnect.
8. The Steam Deck reconnects, resumes from durable local state, and retrieves the result.
9. The HUD and structured logs show the job's owner, correlation ID, attempts, state transitions, and final outcome.

This slice proves the HUD, controller input, identity, networking, API, persistence, queue ownership, offline recovery, and headless runtime before real model runtimes or automation make failures harder to diagnose.

## HUD

The game engine renders the application HUD and input system. For the MVP, there is no RPG world, quest system, progression system, or active gameplay layer. Comrades and Research are visible as future-facing tabs but are not actively developed beyond navigable placeholders.

The GUI includes the offline STMPCK gallery on Linux and Android. Both targets import the shared game surface directly from the pinned upstream STMPCK submodule. Its 💉 tab sits immediately before Apparat Global Planning Agent. Settings is always last when adding or reorganizing tabs.

The canonical order is Comrades, Projects, Cluster, Research, STMPCK, Apparat Global Planning Agent, Settings. Comrades is a local preview. The reply field is for trying text entry. Send does not deliver a message.

The tab strip uses compact symbol-only buttons: ☭ Comrades, 🔨 Projects, 🖧 Cluster, 🧪 Research, 💉 STMPCK, 🧠 Apparat Global Planning Agent and ⚙️ Settings. Swipe the strip on narrow displays. Tab buttons have no popup tooltips. The active tab has a fixed page heading. STMPCK places its heading in the gallery toolbar, immediately before the star. Emoji artwork is bundled offline with [attribution](internal/adapters/gui/emoji/README.md), independent of device fonts.

Cluster uses a selector panel for device and operations context. Its content panel includes Routing and Tasks; Tasks manages schedules, webhooks, approvals, and run history without becoming a top-level tab.

For controls in the right-hand detail pane, the default layout for choosing among options is a child page in that pane. It starts with a touch-sized 🔙 Back button, then a heading, then the options. On a phone the page uses the full detail area. Back returns one level and restores the previous selection and scroll position. System-owned prompts such as biometric unlock and brief confirmations of consequential actions may interrupt the page.

### Comrades

Comrades will eventually contain real friends and trusted groups. It is the social and cooperative-compute surface for:

- Direct and group chat.
- Friend requests, trust, blocking, and revocation.
- Explicit compute-sharing grants.
- Shared typed-inference queue status.
- Usage, quotas, availability, and audit history.

A **comrade queue** is an owner-controlled low-priority inference queue that may include some or all of the owner's compatible compute devices or pools. The owner may grant some or all comrades permission to submit specific workload classes to that queue.

Comrade work is lower priority than the owner's personal work by default and should run only within owner-defined idle-capacity, schedule, model, concurrency, quota, privacy, and power limits. Access is revocable and auditable.

The default shared capability is inference-only. A comrade queue does not grant access to project files, chats, secrets, arbitrary tools, or remote shell execution.

The Comrades tab is first in the HUD so the long-term product shape remains visible, but chat and resource sharing are explicitly outside the active MVP.

### Node keys

At GUI startup, Apparat loads the saved identity using its configured protection. A password or system unlock prompt may appear. The restore-or-create choice appears only when the device identity is missing. If you have previously used the device, restore its original private key. Cluster peers recognize its signing identity. Generating a different key requires pairing again. Choose **Find existing keys** or confirm **Generate new keys**, then create a password or use the system credential option when available. Save a password-protected recovery copy somewhere private. Cancel keeps signing locked and lets you work offline. Node keys alone do not enroll a peer. See [node identity and recovery](docs/node-identity.md).

To change an existing device password on Linux, stop the node and run [`apparatd identity-setup --change-password`](docs/node-identity.md#linux-terminal-setup) as the owner on the same runtime directory. Keep the original password for any existing recovery copies.

First-time personal setup asks whether this is your first Apparat device or you are joining an existing cluster. Joining opens local pairing discovery or restores an encrypted backup. New devices request access from an unlocked Linux desktop. Check the alert on **Cluster** within five minutes. Update both apps before pairing. System unlock is optional on devices with a [supported credential provider](docs/node-identity.md#current-native-unlock-coverage). Android device unlock requires Android 11 or later and an available strong biometric or device credential. Keep your Apparat passphrase for recovery.

If the ordering device is lost, use **Cluster settings → Synchronization → Recover lost authority** from another authorized device with the same personal owner identity. Select the worker if prompted. Confirm the intended worker before submitting. Back cancels the review. This changes who orders policy. The personal signing key stays the same. Closing registration still allows the existing owner to use that key on another device. Check [ordering recovery and separate device revocation](docs/node-identity.md) before proceeding.

If the Linux `apparatd request-device identity` command stops after saving your encrypted identity, preserve the installation. Follow [interrupted save recovery](docs/node-identity.md#recovering-an-interrupted-identity-save) to retry the worker directory with the original sender and a fresh Cluster approval.

### Cluster

Open Cluster to see the workers saved for your user identity. Selecting a worker shows its fingerprint, cluster and last known address. Add New Device opens local discovery. If the selected IPv4 network changes during a search or a worker lookup, reopen discovery and select the current interface. Desktop discovery also stops when the selected interface loses multicast support. Once multicast is available again, start a new search. A familiar interface name and local IP can belong to a different subnet. Inference Types lists devices with fresh, authenticated capability reports. Pending device requests appear above **➕ Add New Device** on the Cluster list. It opens **Local network discovery** in the right detail pane, or a full-width detail screen on narrow devices. A client can browse while its own server is off. A host appears only when its bootstrap API and advertisement are active on an explicitly approved network/interface pair. Select a ➕ hostname to open its node details. Results are temporary, unverified candidates. Choose **Claim this host for your cluster** to authenticate with the user and device identities already unlocked on this installation. On the worker console or through trusted SSH, run `apparatd trust-host` and compare its fingerprint with the one shown during setup. Authorize the personal fingerprint shown in the app with `apparatd trust-host OWNER_FINGERPRINT`. Only that user can establish the first administrator. Additional users start pending while registration is open. Apparat asks you to verify the fingerprint before logging in. It pins the worker identity across TLS certificate renewals. A different signing key interrupts the connection for manual review. **Keep disconnected** preserves the saved key. An administrator other than the original owner needs another trusted worker in the same cluster to confirm administrator access before and after the comparison. If the endpoint or your access changes during review, check the worker again and compare the current fingerprint before accepting it. Linux can host the bootstrap API on an approved IPv4 interface. Pixel devices running Android 13 or later can browse on Wi-Fi. On Linux, select the interface to browse. Windows and macOS have an IPv4 browser and still need on-device qualification.

To pair a Pixel with your existing Linux Apparat identity, enable API hosting and transit for the desired home network and interface in Settings on Linux. In Cluster → Add New Device, browse that interface and select **Pair another personal device**. On the phone, unlock the device identity, dismiss personal identity creation if offered, select the Linux hostname in discovery, and choose **Receive my identity from this device**. Compare the sender key on the phone with the one on Linux and select **Request my identity**. On Linux, return to the **Cluster** list. A dot on the tab signals a pending request. Check the device name, OS, address, full device key and requested access. Only approve an expected request with a matching key. **Approve** delivers the requested access, **Deny** ends this attempt, and **Block device** also rejects future requests from that key on this installation. Requests expire after five minutes. If a request disappears while you are choosing between devices, the list closes. Open Cluster again to review the remaining requests. Enter your existing recovery password on the phone after approval. The phone retains its own device key. Select a saved worker and choose **Check my access** to contact it directly. Pairing copies the signed worker directory once. After pairing, each unlocked app polls its saved workers and refreshes on opening Cluster or Projects. The worker supplies a signed view scoped to that user and device. Worker details show the last applied revision. Administrators can change registration, the polling interval, user roles, pools and service grants. Pool tasks lets an authorized user submit text to hash and retrieve the verified result. The default interval is five minutes.


After device unlock, the GUI offers to create or restore your personal identity. Choose a screen name, protect the user key with a password and save its encrypted recovery file. Tap the pencil beside your screen name in **Settings → Personal identity** to edit it. Android keeps your identities unlocked when switching apps. When both identities use Android unlock, one prompt opens a new session after any one-time credential migration. System unlock is optional on each personal device. The worker stores public user credentials only.

The planned personal cluster separates a portable password-protected **user identity** from each installation's **device identity**. Personal pairing transfers the encrypted user key to another explicitly confirmed personal app; headless workers see only public user credentials. Cluster policy in SQLite determines admin roles, service access, groups and pools. Any cluster admin may issue a change. A designated authority orders changes, and peers use authenticated revision checks to synchronize on relevant actions and at a policy-controlled background interval (default five minutes). Pool queues use independent revisions and a common local task table. A worker accepts leased jobs; authorized clients retrieve verified artifacts separately. See the [delivery milestones and acceptance conditions](ROADMAP.md#personal-cluster-governance-and-queue-sync).

The planned claim flow registers the person’s public key, screen name and originating hostname, and verifies possession of the signing key. The locally confirmed owner becomes the first approved administrator. Later users await approval. Node admins manage service access, admin roles and new registrations in Cluster. The editable screen name is also intended for chat and separately opt-in STMPCK leaderboards. See the [Phase 10 roadmap](ROADMAP.md#user-claims-and-node-administration).

The first membership workflow will let a user create a cluster, discover it from another device or use an explicit invite, verify and approve enrollment, reconnect, leave, and revoke access. Discovery supplies candidate addresses. Membership requires confirmation and authentication.

The full Cluster view will show:

- Enrolled and known devices.
- Device roles, trust, connectivity, and last-seen state.
- Safe resource telemetry: CPU capacity and utilization; RAM and swap total, used, and available; disk capacity, used, and free space; and GPU/accelerator identity, utilization, and VRAM capacity, used, and available.
- Resource-observation timestamp, freshness, unavailable/unknown state, and the peer address currently reached; telemetry is advisory and never grants trust or authorizes work.
- One stable peer identity with multiple candidate addresses, including LAN, externally managed WireGuard, Tailscale, or another overlay; addresses are reachability hints, not separate devices or sources of trust.
- Installed version, compatible update availability, update channel, and update/rollback progress for every enrolled Apparat node.
- An authorized node can request a target node's update through the cluster API; the target independently verifies the signed release and applies its own safe update, migration, restart, and rollback procedure.
- Supported workload classes such as text generation, image generation, video generation, speech-to-text, text-to-speech, and BOINC research compute.
- Running and queued work.
- Queue depth, utilization, failures, and recent activity.
- Logs, health checks, diagnostics, and cluster operations.
- Routing detail for typed workload queues, compatibility filters, priorities, fallbacks, and service health.

### Projects

Project Repos lists working trees registered on this device and live checkout summaries from connected workers you administer. It works offline before the device joins any cluster. SQLite remembers the registration and its stable project ID. The checkout supplies the current Git branch and labeled tasks from a JSON-format .vscode/tasks.json. Apparat displays the labels without running repository commands. A moved or inaccessible checkout can be reconnected, and removing a registration leaves its files intact.

Open **Projects → Files → Changes → History** and select a commit to see its author, message and changed paths. Apparat compares against the first parent for merges. A move appears as a deletion and an addition. The list shows up to 256 paths within a 32 KiB display budget and reports how many more were omitted. If parent history is unavailable, the commit metadata remains visible. Matching short IDs expand to full IDs on the same page. Selecting a branch opens its review page.

In Projects, command search can focus **Review file deletion**, **Review draft removal**, **Review edit cancellation**, **Review branch switch** and **Review conflict resolution** when the corresponding action is visible. Check the selected file or branch before acting. Select the action once, then select the displayed confirmation. A repeated click on the original button cannot confirm. Cancelling a changed edit restores the text you started editing. Discard draft removes the stored draft.

To unregister a local project, open **Files → Folder options → Repository details**. A missing checkout opens directly to its registration. Select **Remove from list**, then **Confirm removal of project records**. Leaving the registration, editing it or reloading the list cancels the review. **Review project removal** in the command directory focuses the button. It cannot confirm removal.

When workers share a short name, Projects adds a public fingerprint to each matching worker label. Compare it with Cluster Devices before opening or saving a checkout. If a worker connection drops, leave the Projects list open. When all failures are temporary, Apparat retries the list after 10, 20, then 40 seconds and once a minute thereafter. Select **Refresh** for an immediate check. A successful read clears the warning. Resolve permission and identity problems before refreshing. Automatic checks never repeat a project change.

If the editor says **The saved file changed**, choose **Compare with saved file**. Review the owner's version alongside your draft. **Keep draft against reviewed revision** updates the revision your draft is based on. You still choose when to save. If the file changes again, compare again.

If a Linux editor connected to the daemon shows **Save unconfirmed**, keep the editor open. Choose **Compare with saved file** to inspect the checkout. Pressing **Save** again for the same edit reuses the request ID. If the owner already accepted it, a later change to the file stays intact. [Save recovery](docs/workspaces.md#viewing-and-editing-a-file) explains when a retry becomes a new request.

Projects keeps **➕ New Project** pinned above the checkout list as you scroll.

- **➕ New Project** opens a device search above the repository choices. Filter by device name or the public fingerprint shown beside a repeated name. Select where the checkout should live. This device supports local setup. GitHub cloning requires administrator access on an active, confirmed worker. If access changes, check the worker again and reselect any saved account before retrying. Other GUI devices appear in the selector for planned remote setup.
- **Create a new repository** defaults to the planned Agentic Pipelines starter. Its repeatable bootstrap will come from a public template repository once published. Choose **Empty Git repository** to initialize a working tree on `main` now.
- **Bring in a repository** offers a shallow GitHub clone or an existing Git working tree. Preview the destination and optional desktop GitHub account before cloning. The default clone path is `<node-root>/data/repos/<owner>/<repo>`. Existing folders register in place. Setup shows progress and opens the registered workspace on success.

The Linux folder button uses Zenity when installed, and the path field also accepts absolute paths. Linux uses the system GitHub CLI for private clones, with a default account and per-repo overrides. Android starts with local checkouts and public clones. Phase 11B adds Android GitHub sign-in and private clones. Local checkouts open offline regardless of sign-in state.

#### Clone on a cluster worker

1. Open **Projects → ➕ New Project**, select the worker, then choose **Bring in a repository → Clone from GitHub**. Enter the GitHub owner/repository or its URL.
2. Leave **Use no credentials** selected for a public clone. For a private clone, open the chooser and select **Use GitHub as @username** from accounts saved by the worker’s service user. If the worker keyring is locked, public access and saved-account choices remain available. Open **How to add a GitHub account** for the enrollment prerequisite on that worker. Changing the selected host changes the account directory. Your desktop or phone’s own GitHub login supplies no authority on the worker.
3. If GitHub CLI is missing, the chooser offers a package installation when the worker has a supported installer and sufficient privileges. On a Linux worker with multi-account GitHub CLI, an unlocked default Secret Service collection and private memory-backed staging, **➕ Add GitHub account** starts device authorization. Choose **Copy code and open GitHub**, approve the displayed code on GitHub, and wait for Apparat to show the result. If enrollment is unavailable, run `gh auth login --hostname github.com` locally as the worker service user and refresh the chooser. An existing saved account can still work when enrollment is unavailable.
4. Choose **Clone on** the selected worker. Apparat shows progress and offers Cancel. The worker publishes the checkout under `<node-root>/data/repos/<owner>/<repo>` and registers it in its own SQLite database. Success selects its workspace with the host, location, branch and revision. The worker checks separate permissions before serving project contents. Refreshing Projects lists reachable confirmed workers’ remote-created checkouts. An unreachable worker can disappear from that live list.

The worker checks current cluster administrator access over a pinned, device-authenticated TLS connection even for a public GitHub clone. Confirm the owner locally with `apparatd trust-host OWNER_FINGERPRINT` and compare the worker fingerprint on first contact. Android can control a Linux worker while Android-local private cloning remains a later milestone. The live catalog pages through registered worker checkouts. File and terminal permissions are granted separately. Offline replication of the wider signed catalog remains a later milestone. [Worker API and installation requirements](docs/api.md#worker-provider-operations-and-project-registration) · [Phase 11](ROADMAP.md#phase-11-browse-projects-hosted-by-cluster-members)

The Project Repos list uses blue outlines for repos without configured actions and purple outlines for repos with configured actions. Repos with configured actions also show 🧠 on the right. Both rows and workspace headings use the owner’s hostname, for example `worker://example`. Workspace headings use up to two lines. Chat headings and longer addresses keep both ends visible with an ellipsis when needed. Task results and Output details wrap long checksums across lines. Choose a row to open its workspace. Each row shows the full checkout location beneath its name, prefixed with `local://` for this device or the worker hostname followed by `://`, followed by the current branch and abbreviated checkout commit. On Android, `local://apparat/` starts at this installation’s data directory and `local://~/` starts at primary shared storage. Other volumes keep their own labels.

Phase 9A provides offline file editing, Git operations, durable local drafts and manual Task results before cluster enrollment. Phase 11A will verify those workflows in the mixed local and remote catalog. Phase 11C adds the owner workspace protocol. Files, Editor, Terminal and Tasks operate on the selected checkout. Projects → Chat returns to unsent text or a selected run when you switch between tabs in the same checkout. Choose New conversation to start fresh. If the file changes while you review a conflicting draft, [compare again before saving](docs/workspaces.md). If write access ends during review, the draft stays available for copying. Reopen the file to check your access.

To test a remote project using synthetic data, run `apparatd workspace-access trial` on the initialized worker as the service user. Keep the terminal open and finish within 30 minutes. Press Enter to delete the disposable checkout. See [trial cleanup](docs/workspaces.md#disposable-worker-project).

For worker access, run `apparatd workspace-access grant PROJECT_ID USER_FINGERPRINT read` as the service user on the worker. Grant additional scopes individually. Select **Cluster → this device → Performance** to save a recent capture, record a diagnostic session or inspect a saved file. Owner captures separate Task admission time from execution and final recording. [Workspace operation and diagnostics guide](docs/workspaces.md)

The longer-term workspace includes:

- VS Code-like project chats.
- File browsing and editing.
- Artifact galleries and generated outputs.
- Project-specific inference routes.
- Safe Git status, diff, stage, commit, branch, history, and conflict views.
- Offline drafts and owner-device transaction state.
- Task entrypoints, triggers, typed inputs and outputs, approvals, routing, and run history.

Project operations use constrained application APIs. Apparat does not expose an unrestricted remote shell.

A Pipeline is not a separate repository or workflow authority. It is a project that defines at least one Apparat-executable entrypoint. Each entrypoint is a Task owned with that project. A Task may be run manually with no trigger, or connected to one or more interval, webhook, internal-application, or cluster-event triggers.

### Worker resources and Ollama discovery

Cluster Status lists connection and inference separately for each device. Unlock your personal identity to see saved devices. A Linux display-only connection needs a personal display for this view. If the directory refresh is incomplete, use Refresh before relying on earlier rows. Connected means authenticated inventory contact within two minutes. Text available requires a fresh healthy text advertisement. Pool eligibility and model memory capacity are separate checks. Retrying, stale or unknown reports retain historical totals. A roster entry alone gives no direct reachability evidence. Scroll across Devices with the Columns arrows. **Via (relays)** counts the relays reported at the last successful sign-in. Direct connections show zero. **Sign-in ms** measures the time to connect and authenticate on that path. A dash means the measurement is unavailable. During retries, check Last contact before relying on an earlier route. If an attached Linux display stays on Retrying with no contact time, check that the GUI and daemon are both up to date. Older daemons omit contact information. When a relay disappears, check its [participation and network permissions](docs/cluster-overlay.md#which-connection-a-request-uses). A saved pairing cannot override a known pause, pending rejoin or removal.

**Direct**, **Direct (LAN)** and **Direct (alternate)** identify a successful connection to the worker itself. **Apparat mesh** means an authorized relay carried the connection. During retries the route describes the last success. A relay can close a quiet stream after two minutes. Check the original receipt before repeating a request. Check network permissions and worker availability before relying on cached totals. **Access denied** means the worker rejected access. The warning stays visible after restart until the console receives a fresh signed view. Ask an administrator to check membership. After access returns, wait for a fresh sync and inventory read. The console discards earlier inventory and transfer replies even if they arrive after readmission. **Incompatible** means the worker answered with an unsupported inference protocol. Update the worker and console. An older attached client or daemon may lack these labels.

After an administrator changes your role, refresh Cluster. When the console next synchronizes with the worker, it discards credentials for the previous role. Open settings and confirmations for a worker can close when access changes. Check the result of an action already sent before trying it again. A denied sign-in clears the worker’s cached policy, inventory and transfer progress for that reader. This also happens when the model or inference subscription reconnects, even before the next scheduled refresh. Its saved address and fingerprint remain available for reconnecting. If the worker is unreachable, last-known values can still appear. Check fresh worker status before acting on them. On Linux, a failed lookup of paired devices can leave that list temporarily out of date. The display still applies worker access changes received in the same refresh.

The worker uses the loaded context first, then Ollama’s reported serving window or configured num_ctx. The architecture maximum remains a separate value. A new pull may replace local model defaults. Recheck the serving window and available memory before loading a large context.

See the [Decision Generation guide](docs/decision-generation.md) for typed scoring and model availability, and the [overlay investigation](docs/cluster-overlay.md) for current reachability limits.

Open **Cluster → an inference type** for three tables with the same host columns and model rows. When names match, compare the public fingerprint beside each name before choosing a worker. Loss of access hides its cached progress, rates and copy offers. Read the source and completed bytes in the destination cell. Last seen marks a previous report. A busy worker can still show the outcome of an earlier attempt. In Models by Host, **Copy** starts immediately from a verified LAN peer. Watch progress, cancel or read the error in that cell. If a reply is lost, refresh the destination before trying again. After cancellation, starting again from the refreshed row creates a new attempt. A disconnected client shows the last observed progress even if you just requested cancellation. Last seen can include Interrupted or Cancelled. Refresh for current status. Check the destination for Cancelled after reconnecting. The worker closes workspace, model, preview and inference subscriptions after a pause, device revocation, membership loss or key lock. An authorized client retries after ten seconds. Check the destination before retrying an interrupted setup. If the initiating administrator loses permission, restoring it leaves that attempt stopped. Refresh the destination and start a new attempt if still needed. If setup changes during a confirmation, refresh and check the destination and source again. A peer with an installed tag but no verified offer shows **Source unavailable**. For standard Docker workers configure read-only blob access once with `scripts/model_access.py`. **Download** requires confirmation for internet access. See [model distribution](docs/model-distribution.md) for recommendations, source preparation, progress and cancellation. Prefill TPS and Eval TPS show measurements for models in a current inventory. A dash means the rate is unavailable. If the worker is retrying or its report expired, refresh inventory before comparing rates. Swipe sideways or use the column arrows on smaller displays. Cluster Status shows connection, availability, resources and performance. Device details include installed and loaded context sizes. Setup requests the full native window for new Ollama installations. Actual capacity depends on memory and runner support. See the guide above for decision model limitations. If a setup reports **Access withdrawn**, check the worker’s pause state and the initiating administrator’s current permissions. Refresh inventory before retrying. Files already installed can remain on the worker.

Linux model copies require staging storage that supports fallocate. If a reservation fails, check free space, account quota and filesystem support on the destination. Allow space for the provider’s copy as well. See [model distribution](docs/model-distribution.md).

For a saved node, open **Worker settings**. **Alternate endpoint** verifies a second address against the existing identity. For a first connection use **Add New Device → Worker host and port → Check worker identity** and compare the fingerprint independently. A directly enrolled Tailscale worker with the tunnel selected uses port 44571. A routed LAN connection uses the LAN listener port. A client still needs a working route.

When a saved address and its alternate stop responding, Apparat retries the saved IP on port 44571. It can then ask the system resolver for the active worker’s saved name, which may send that name to your configured DNS service. Apparat checks the worker key before signing in at a new address. If lookup fails it can still try the mesh and local discovery. A changed key at a configured address or a denied login needs attention.

A personal desktop can relay a connection while your personal identity is locked. If the worker’s saved IP stops responding on port 44571, the desktop can send its saved worker name to the system resolver. It checks the worker key at private addresses only and keeps the saved IP unchanged. A dedicated relay needs an updated grant when the approved address changes.

**Remove from cluster** requires a separate confirmation and a reachable surviving administrator-accessible worker. Use Pause for a temporary absence. Removal blocks the old identity permanently, including when the target is offline. Set the node up from scratch with a new identity to return. Historical work and files remain. Unconfirmed work can remain pending. Other workers synchronize when reachable.

Pull down from the top of Projects or another supported remote list and release when prompted, or activate Refresh. The gesture leaves transcripts, terminal sessions and editors alone. See [list coverage](docs/controller-map.md#pull-to-refresh).

Open **Cluster → Cluster Devices → a worker** to see separate cards for device identity, system resources and each of the six inference types. Linux workers report CPU use, RAM, swap, local disk space and VRAM where the driver exposes it. Unknown counters display as unavailable. Disk figures distinguish used space from space available to the service account.

Each worker checks Ollama on its own `127.0.0.1:11434` at startup and every 45 seconds. An administrator can open **Text Generation → Configure Ollama port**, enter the loopback port and choose **Test and save port**. The worker saves the first verified port, including the default, in its own database. Every authorized device reads this shared configuration on unlock and on opening Cluster. A configured worker offers **Change Ollama port** after a failed check. A successful check hides the port control, including when no text models are installed. A service outage is reported separately and the worker retries the saved port. A failed trial explains which check failed and preserves any working port. The model list distinguishes installed models from those currently loaded. A reported completion-capable model adds 💬 to the worker button and lists the worker under **Inference Types → Text Generation**. During a connection interruption, Cluster keeps the last authenticated service and model list, shows how long ago the worker answered, and retries automatically. An open worker detail retries its failed read every ten seconds. A successful inventory refresh replaces the cached list, including services the worker has removed. Model weights stay on the worker. Discovery reads metadata and issues no generation requests. Image, speech and video sections currently show their unavailable state.

Worker model advertisements carry the loaded or configured context window, the architecture’s maximum context when known, and the ordered thinking settings and default supported by that model on that worker. The model catalog keeps each worker’s values and freshness together, including when workers share a model digest. Choosers can read these directly from the available-model list. Missing metadata stays unknown. Main Ollama chats request the submitted context size, capped at the executing model’s advertised maximum. Model maximum uses the existing worker default when the maximum is unknown. The chat meter uses that limit and reports the observed runtime window separately in its details. Tool forks and title generation use smaller windows.

Personal pairing saves each GUI peer on both devices. Existing installations also learn GUI peers from their synchronized worker directory. With the GUI closed, a desktop relay can recognize a same-user caller from the destination worker’s signed directory for this installation. If that directory is missing, open the desktop GUI and synchronize with the worker. The worker still checks access on each request. Cluster Devices lists authenticated GUI installations above headless workers. 🎯 marks the installation you are using. Setup asks for a hostname when the OS supplies a generic name such as localhost. On a headless node use `apparatd identity-setup` for that prompt. From any administrator app, open a device, choose **Rename** for the displayed device, enter a hostname and save. The cluster synchronizes the name by device fingerprint. The operating system hostname, network address and credentials stay independent. Phone and laptop icons indicate the platform reported during login. A network icon marks an older app until it reports its platform. Pool pages open on 🖧 Devices. Select an assigned worker to open its controls and use Back to return to the pool. The second tab, ☑️ Tasks, initially shows completed tasks sorted newest first. Change the status or order to browse other synchronized tasks. 👥 Authorized users shows visible members, including yourself when eligible. Administrators use ➕ to grant an approved comrade access. Add New Device hides hostnames already in the device directory. Administrators can open **Select pools** on a headless worker and check or uncheck each pool. **Save changes** commits the selection in one signed SQLite policy revision. **Cancel** or Back discards edits. Connected app peers copy the authorized membership on their next scheduled synchronization. A worker selection controls its hash-text service. GUI devices appear in the directory for pairing and identification. Pool membership is available only to headless workers. If you skip naming your installation during setup, open its 🎯 entry and choose Rename. Spaces in a local name become hyphens. A cluster publication failure leaves the name saved locally and offers a retry.

On Linux, [offline worker identity setup](docs/node-identity.md#linux-terminal-setup) returns a nonzero exit status if you cancel or the key stays locked. If the key was saved but network selection failed, finish with `apparatd network-setup none` on the same root for client-only operation. Existing network selections are preserved.

In **Chat Pool → Devices**, the table compares workers on the global chat default and the model used by projects without an override. It shows uncached prefill and output evaluation tokens per second, ordered by global-default prefill then eval, highest first. The same success, token-count and duration requirements as Text Generation apply. Each rate divides total measured tokens by their total duration on that worker for the exact model. A dash means the measurement is unavailable.

The Cluster heading gear opens settings for people, groups, pools and synchronization. Worker settings contain registration and update controls. Open Pool tasks on a worker to submit a task, check progress or retrieve a verified result. New clusters start with Chat Pool (high), Project Pool (medium), Comrade Pool (low) and Research Pool (last). Each starts empty. Enabling services and granting access are separate administrator actions.

When names repeat in **Cluster settings → People and groups**, compare the public fingerprint beside the name with the intended person before confirming. If worker details or access change during review, reopen the worker and check the current role and policy revision. An old confirmation stays invalid after access returns.

### Routing (Cluster detail)

Routing manages:

- Device and pool queues.
- Inference services and model inventories.
- Project, chat, workflow, and task routing profiles.
- Required workload class.
- Required capabilities and privacy boundaries.
- Queue priority and workload-specific timeout policy. Session inference has no elapsed-time deadline.
- Ordered fallback destinations.
- Service health and availability.

The MVP uses explicit routes and ordered fallbacks. Dynamic optimization by load, latency, cost, or quality is deferred.

### Tasks

Tasks are Apparat-executable project entrypoints. A Task belongs to one project and is authoritatively defined and started by that project's owner device. The Task may perform owner-local project operations and submit typed workload steps to routing queues.

Tasks manages:

- Manual execution without a trigger.
- Cron-like schedules.
- Webhooks.
- Internal application and cluster events.
- Durable multi-step workflows.
- Typed workload submissions and awaited results.
- Human approval steps.
- Retry, timeout, failure, and run history.
- Future Signal and Meshtastic triggers.

Attaching a trigger is optional: a Task with no trigger is still a valid manually executable project entrypoint. Task definitions, trigger bindings, run state, and results remain durable across application and device restarts.

### Settings

Settings contains:

- User, device, and cluster identity.
- Device enrollment, revocation, and recovery.
- WireGuard and LAN endpoint configuration.
- Storage and database diagnostics.
- Controller, keyboard, touch, audio, ASR, and TTS preferences.
- Logging, backup, repair, and platform diagnostics.

### Research

Research follows Cluster in the HUD tab order, placed alongside the people, projects, and local infrastructure that give the cluster its purpose. It will allow users to delegate explicitly budgeted compute resources to validated BOINC projects and other future public-interest research systems.

Research will show:

- Candidate and validated research projects.
- Project purpose, operator, software, resource requirements, and validation evidence.
- Opt-in device and pool assignments.
- CPU, accelerator, memory, storage, bandwidth, power, thermal, schedule, and priority budgets.
- Active work units, progress, contribution history, results, failures, and estimated impact.
- Isolation, provenance, and audit state.

BOINC work must remain lower priority than the owner's personal workloads unless the owner explicitly chooses otherwise.

Project validation will eventually participate in Apparat's gameplay mechanics. Those mechanics may make reviewing evidence, validating project legitimacy, selecting trusted research, contributing work, and tracking collective progress more engaging. The exact validation and gameplay design remains open and must not imply that points or popularity replace technical, security, legal, or scientific review.

The Research tab is visible in the HUD but BOINC integration and gameplay are not actively developed in the MVP. Until then, enrolled-project placeholders show a clearly labeled mock personal contribution and sortable mock friend-contribution table; neither represents a live BOINC account, research result, or social-graph record.

## Input And Controls

Changing lists must follow the [pull-to-refresh requirements](docs/controller-map.md#pull-to-refresh). Gesture coverage is pending. Chat transcripts and terminals keep their existing scrolling behavior.

All GUI targets use one application action model for tab selection, focus movement, activation, cancellation, contextual actions, scrolling, text entry, and push-to-talk. Controller, keyboard, mouse, and touch bindings dispatch the same actions rather than maintaining separate UI behavior.

### Steam Deck Controller

The initial Steam Deck mapping is:

- **`L1`**: previous top-level tab.
- **`R1`**: next top-level tab.
- D-pad or left stick: move focus.
- **`A`**: activate the focused control.
- **`B`**: back or cancel.
- **`X`**: contextual actions.
- Menu: command palette.
- Right stick: scroll long views.
- **`L2`**: hold to talk.

Holding `L2` begins local audio capture. Releasing it ends capture and submits the buffered audio to the selected ASR route. The HUD must visibly distinguish recording, cancellation, upload or queueing, transcription, failure, and completion.

Steam Deck text fields support the system `Steam+X` on-screen keyboard shortcut and expose a visible keyboard action beside text inputs.

### Debian GUI

Debian GUI mode supports the Steam Deck controller mapping unchanged when a compatible controller is attached. Its default keyboard mapping is:

- **`Ctrl+PageUp`**: previous top-level tab.
- **`Ctrl+PageDown`**: next top-level tab.
- `Alt+1` through `Alt+7`: open Comrades, Projects, Cluster, Research, STMPCK, Apparat Global Planning Agent, or Settings directly.
- `Tab` and `Shift+Tab`: move to the next or previous focusable control.
- Arrow keys: move within lists, trees, grids, menus, and spatial focus groups.
- **`Enter`**: activate the focused control or submit the current form.
- **`Space`**: activate a button or toggle the focused checkbox, switch, or selection.
- **`Escape`**: close a modal, leave the current focus scope, go back, or cancel the current safe operation.
- Menu key or `Shift+F10`: open contextual actions for the focused item.
- **`Ctrl+Shift+P`**: open the command palette.
- `PageUp`, `PageDown`, `Home`, and `End`: navigate long views and collections.
- Right `Ctrl`: hold to talk; release to submit captured audio to the selected ASR route.

Pressing `Escape` while right `Ctrl` is held cancels the recording, and releasing right `Ctrl` after cancellation must not submit it. Push-to-talk and other bindings are configurable, but these defaults remain the documented fallback and automated-test contract.

The default mouse mapping is:

- Left click: focus and activate the selected control according to its normal desktop behavior.
- Right click: open contextual actions.
- Wheel, touchpad scroll, or touch drag: scroll the focused or pointed scroll container. Overflowing panes show independent vertical scrollbars. Drag a thumb to move through its pane or press the track to move one page.
- Mouse back button: back or cancel when available.
- Drag: resize approved panes, adjust sliders, select text, or perform an explicitly represented reorder operation.

No essential operation may require pointer-only drag behavior. Complex drag operations must also expose keyboard and controller actions such as move up, move down, move before, move after, or resize by step. An additional mouse button may be configured for push-to-talk, but no mouse-specific push-to-talk binding is required by default.

Arrows and the Steam Deck D-pad switch tabs immediately along the tab bar. Move toward the page to focus its controls. Enter or A activates the focused control or starts editing a field. Escape or B leaves editing with the draft intact. See [Input and Focus Contract](docs/controller-map.md).

When a text editor or text field owns focus, ordinary Debian text-editing and clipboard behavior takes precedence over unmodified navigation keys. Global bindings use explicit modifiers so normal typing does not trigger application navigation.

Use Ctrl+A, Ctrl+C, Ctrl+X and Ctrl+V in focused fields. In project and global chat, drag across a completed message and press Ctrl+C to copy the highlighted passage. On a touchscreen, hold a word, drag to extend the selection, then tap **Copy selection**. **Copy message** copies the entire original Markdown. While the same project stays open, switching conversations keeps your unsent text in this display. Use Back to reopen a saved conversation or choose an **Unsent draft** by time and short ID. Opening a draft never sends it. Changing project, locking your personal identity or closing the display clears these drafts. A permission denial removes run attachments. You can edit the draft while a post is being saved. When the owner confirms the post, Apparat keeps any changed text or newly selected run. **Message information** shows recorded measurements. Back reopens the controls on the same message when it is still in the conversation. In a terminal, drag across output and press Ctrl+Shift+C, or hold a word on a touchscreen, extend the selection and tap **Copy** (**Copy selection** in history or the standalone Projects terminal). Live screens and retained history keep the selected text steady while you copy. **Paste** and Ctrl+Shift+V send the clipboard text to the focused live shell exactly as copied, including any line breaks. Ctrl+C interrupts the shell. If the session, host or shell environment changes, Apparat drops pending input. Check the new terminal before typing or pasting again. The separate Projects terminal input holds pasted text until you activate Send. On Linux, Apparat uses wl-clipboard when available and can transfer through GTK 3 using the system Python GObject bindings on X11, XWayland, or a focused Wayland window. A failed transfer explains the observed cause and leaves selected text in place. On Android, Apparat retries a brief loss of foreground clipboard access.

### Debian Headless

Debian headless mode has no HUD focus map and must not initialize Ebitengine. It is operated through:

- Documented CLI commands and configuration.
- The authenticated HTTPS REST API.
- Service-manager operations and health checks.
- `SIGINT` or `SIGTERM` for graceful shutdown.

An interactive terminal UI is not part of the MVP. Adding one later requires a separate input contract and is the admission gate for reconsidering termframe.

### Shared Input Requirements

- Every visible focusable control has a visible focus state.
- Modal surfaces trap focus and restore it when closed.
- Disabled controls are skipped or explained consistently.
- Scrolling has deterministic entry, movement, boundary, and exit behavior.
- Essential HUD operations are never mouse-only.
- Input bindings dispatch commands; they do not mutate durable state directly.
- Binding conflicts, rebinding, and platform-reserved shortcuts are surfaced through Settings rather than silently ignored.

## System Model

### Devices And Roles

GUI and headless modes share the same domain, persistence, identity, networking, queue, task, and logging layers.

The shared core exposes a transport-neutral internal application API made of typed commands and queries. In 0.1.x the GUI calls that API directly in-process. In 0.2.1 the GUI uses a private versioned local client to reach the daemon-owned API. The REST server is an external adapter that maps versioned HTTP resources onto selected operations from the same internal API. GUI adapters and REST handlers do not access SQLite directly or maintain parallel product rules.

SQLite is the authoritative durable store behind the internal application API. Before cluster identity and request signing are established, the REST adapter is loopback-only and exposes selected read operations. Local commands require the applicable session and authorization checks. After authentication, authorization, signing, replay protection, and audit are active, the REST adapter may expose selected existing commands to trusted remote devices without creating REST-specific setters or state transitions.

A device may hold several roles:

- GUI console
- Headless worker
- Service host
- Queue owner
- Project owner
- Enrollment authority

No permanently online central server is required. One device may authorize enrollment, but enrolled devices cache signed directory and peer records so the cluster can degrade gracefully when devices are offline.

During the MVP, the Project owner evaluates that Project's Task trigger bindings and owns its Task runs. Scheduling is an owner-local responsibility, not a separately elected authority. Scheduler failover is a later resilience feature and must not silently move Project or Task ownership.

### Projects

Every project is an ordinary Git repository whose working tree lives on one authoritative owner device. That device owns the project because it stores and runs the repository; changing ownership requires an explicit future migration rather than an incidental cache or clone.

Project chat transcripts belong in Git alongside the code and planning documents whose decisions they explain. The chat harness must keep one Markdown transcript per session in the owning repository under `.apparat/chats/`, including sessions delegated from global PTT. Use a sortable UTC start timestamp such as `2026-11-23-19-42-08.md` and disambiguate sessions started in the same second. YAML front matter carries a stable session ID, start time and a plain-language description of what the conversation covers. The body preserves the conversation in order.

Apparat generates a browsable chat index from those descriptions and relative file paths. A maintainer with a fresh clone can trace a decision from the index to the original exchange. An agent can search both descriptions and transcript bodies through a project-scoped tool and read the relevant passage on demand.

The headless command `apparatd chat --repo .` opens an owner-local terminal conversation through a configured Chat Completions service. It shares its conversation loop and repository transcripts with the application API. [Provider setup, session listing and resume](cmd/apparatd/README.md)

The shared Go runtime now supports owner-local session creation, turn submission, inspection and reply completion for project and global scopes on registered filesystem checkouts. Its Markdown transcript preserves a pending turn across process restarts. Callers select the repository explicitly, including for global sessions. The existing local Chat UI persists pending messages in SQLite. In the planned harness, SQLite retains operational state such as drafts, delivery state and rebuildable search indexes. The repository files are authoritative for project conversation history.

Once catalog sharing is implemented, each enrolled device maintains a cluster-wide project catalog assembled from its local projects and authorized project summaries advertised by other devices. Therefore the Projects list on any enrolled device includes every project in the cluster that the current user/device is authorized to know about, along with its owner, availability, and freshness. Cached metadata may keep an offline owner's project visible as stale or unavailable, but the cache is not the repository and does not become authoritative.

All remote project listing, metadata, file, Git, Task, and transaction operations go to the project owner through authenticated REST APIs. Remote mutations are submitted as idempotent transactions. Offline edits remain local drafts or explicit Git commits until the owner accepts them. Rejected or conflicting changes retain their editable content and a durable failure reason.

A Pipeline is a project with one or more Apparat Task entrypoints. Pipeline identity is therefore the project identity, not a second independently owned object. Project entrypoints, Task definitions, trigger bindings, and authoritative run records live with the repository's owner device.

CRDT-based multi-writer editing is a long-term possibility, not an MVP requirement.

### Queues And Jobs

Direct-device queues and the current hash-service proof have one authoritative owner device. Requesters retain durable outbound submissions and authorized cached status or result snapshots, not a full mirrored authoritative queue.

Hash tasks accept up to 4,096 bytes of UTF-8 text. Workers through 0.2.112 can reject a valid input when JSON escaping expands it beyond the request limit. Update the queue owner and retry with the same task ID and unchanged text.

An unlocked Linux worker can finish an accepted local hash task while the requester is offline. Every five seconds outside maintenance, it tries one eligible queued task or one whose one-minute lease expired. On reconnect, check the original task ID before retrying. A lost reply leaves completion unknown.

For hash tasks, current clients and workers negotiate signed [queue updates](docs/api.md#pinned-worker-api). When a pool becomes inaccessible, applying the new permissions clears its local task history. If access returns, the client fetches a fresh copy. Older peers continue using the existing pinned connection.

For those owner-hosted queues, cross-device operations use authenticated REST requests to the queue owner:

1. A requester submits work to the owner with a stable job ID and idempotency key.
2. The owner authenticates and authorizes the requester, validates the schema, workload class, requirements, queue policy, limits, quota, and current state, then durably accepts or rejects the request.
3. Authorized inference devices assigned to the queue poll or long-poll the owner for work. The owner selects eligible work and returns a bounded lease; the owner does not push directly into worker memory or databases.
4. The worker executes only the leased task, reports progress or lease renewal as allowed, and posts a signed terminal result or failure back to the queue owner through REST.
5. The owner validates the worker, lease/fencing token, result schema, idempotency, and artifacts before recording authoritative completion. A worker's local completion is not the queue's authoritative result.

Delivery is at-least-once. Duplicate safety comes from stable message IDs, job IDs, correlation IDs, and idempotency keys.

Jobs record:

- Owner and requester devices.
- Project and workflow linkage.
- Required service, model, and capabilities.
- Workload class.
- Priority and any applicable workload deadline. Session inference has no job expiry.
- Attempt count and retry policy.
- Lease or assignment state.
- Cancellation and failure state.
- Result and artifact references.
- Retention policy.

In **Cluster → Devices**, ▶️ shows an enabled worker and ⏸️ shows a paused worker above **System resources**. The adjacent status explains whether it is serving or waiting to resume. Administrators can toggle the state there. A Pause device, Resume device or Cancel resume command opens the device for review. Activate the icon to make the change. If another administrator changed participation or you lost access while reviewing it, reopen the device and check its current state. Pause keeps its fingerprint, enrollment, keys, history and pool preferences. The console saves the signed choice even if the device is already offline. While **Pause pending** appears, the worker may still be serving other clients. Keep an administrator signed in so the console can retry. **Pending sync** clears once the target and the other active registered workers have acknowledged the change. Workers apply the resulting membership revision to replication and voting. Existing chats keep their home. Resume uses the saved pin and catches up inference receipts before the worker takes new calls. An unreachable returning worker stays in **Resume pending** and the console retries.

If a request reports that participation is paused or could not be verified, check the worker in **Cluster → Devices**. Ask an administrator to confirm its intended state. After an interrupted write, check the original request’s status before retrying.

Each pool’s **Devices** view starts with an inference eligibility control. ✅ permits new calls and ❌ disables them on that worker in that pool. A dash means the worker has yet to report support. The worker acknowledges edits through its signed administrator policy. If access, registration or participation changed during review, reopen the pool and check the current setting before acting again. Hash-service grants and pool execution eligibility are independent. A queued request stays available to another eligible executor, and a sealed attempt can finish.

Under **Authorized users → Pool settings**, an administrator can review **Synchronization** if another device still orders policy changes. The cluster owner decides whether to transfer that role to the worker. Opening the review leaves the ordering device unchanged. Enabling a worker in a pool is a separate operation.

When a client-owned job is waiting for confirmations, the planning checklist can show several workers for the same job. Check those workers in Cluster Status. After a restart, the executor inspects the agreed validators for an existing attempt and repeats the required votes before starting the provider. Missing responses or conflicting attempts can keep the job queued. Follow the original job ID and check its receipt before retrying.

For inference pools, every node can propose a claim from its local queue view. For worker-owned jobs the executor obtains the job owner’s durable grant and records its own receipt. When a worker runs its own job, it checks that a majority of the active roster agrees on membership before starting the provider. If it restarts after recording ownership, it repeats that check. Before confirming a recovered job, the owner also checks [peer claim history](docs/api.md#recovered-owner-claims). A missing peer or a conflicting receipt can keep the job pending. Preserve all copies during backup recovery. Leave the original job in place while the peers reconnect. For client-owned jobs it collects confirmations from the agreed voting roster. Each confirmation binds the job, attempt, executor, membership revision and immutable input digest. The validator atomically consults and reserves the job in memory. Duplicate requests reuse the same reservation. After restarting, it reports recovering until outstanding grants have been fenced or reconstructed. A reservation recheck never grants permission. When a signed participation change alters membership before a sealed attempt starts, the executor contacts the original voters at their current addresses. An unavailable or paused voter leaves the attempt pending. A new worker cannot take its place. Conflicting claims must be mutually exclusive across restarts and reordered delivery. Replicate the confirmed claim and terminal receipt so peers can validate them independently. An offline replica catches up after execution. An unavailable job owner leaves its claim pending. Membership changes must reconcile outstanding claims before a new roster can authorize execution. An uncertain provider invocation requires reconciliation before another attempt.

#### Comrade Queues

Comrade queues add resource-owner access policy to shared inference:

- The resource owner selects eligible devices or pools.
- The owner selects eligible comrades or groups.
- The owner defines allowed workload classes, service runtimes, models, priorities, schedules, quotas, concurrency, and retention.
- Personal work preempts or outranks comrade work by default.
- The resource owner controls admission and revocation. Executing an inference claim uses the pool claim rules above.
- Access can be paused or revoked without changing the comrade's social identity.
- Shared inference permission does not imply file, project, tool, secret, or administrative access.

### Compute Workload Classes

Apparat does not treat all inference as one interchangeable bucket. Every service, device, queue, route, and job declares one or more explicit workload classes.

The initial taxonomy is:

- `text_generation`
  - Chat completion, completion, reasoning, code generation, summarization, and related text-model work.
- `image_generation`
  - Text-to-image, image-to-image, editing, upscaling, and related image-model work.
- `video_generation`
  - Text-to-video, image-to-video, editing, interpolation, and related video-model work.
- `speech_to_text`
  - ASR/STT transcription, language detection, timestamps, and related audio-input work.
- `text_to_speech`
  - Speech synthesis, voice selection, streaming audio generation, and related audio-output work.
- `research_boinc`
  - Validated BOINC work units. This is schedulable research compute rather than model inference, but it uses the same capability, policy, queue, and resource-budget framework.

The taxonomy is versioned and extensible. Future classes such as embeddings, reranking, classification, vision analysis, audio generation, simulation, or compilation may be added without pretending they are text generation.

A device may advertise several independent capabilities. For example, one workstation may support text generation through llama.cpp, image generation through a diffusion service, speech-to-text through whisper.cpp, and BOINC work during an overnight schedule.

Each advertised capability records:

- Workload class and schema version.
- Service/runtime and stable logical service identity. Provider endpoints remain owner-local configuration and are not advertised.
- Supported models or BOINC projects.
- Input and output modalities and limits.
- Required hardware and available accelerators.
- Memory, storage, concurrency, and queue limits.
- Streaming, cancellation, progress, and artifact support.
- Health, availability, load, and last validation time.
- Privacy, authorization, power, schedule, and owner-policy constraints.

Every job declares its required workload class plus any model, modality, resource, privacy, and feature requirements. Routing excludes incompatible devices before applying queue priority or fallback order.

Queues may accept one workload class or an explicit allowlist. A queue containing heterogeneous devices may route only to members that satisfy the submitted job's requirements.

The first production text-generation adapter targets OpenAI-compatible HTTP APIs, followed by Ollama and llama.cpp. Image, video, STT, TTS, and BOINC adapters are developed and validated independently because they have different inputs, outputs, resource profiles, progress semantics, cancellation behavior, and artifacts.

Routing profiles may be attached to projects, chats, workflows, or individual task steps. Large outputs use artifact references and bounded transfers rather than oversized queue envelopes.

### Local Inference Service Instances

Every Apparat node may manage zero to many localhost-exposed inference services, including several instances of the same provider and several instances serving the same workload class. A headless or GUI node may therefore expose Ollama, llama.cpp, Automatic1111, ComfyUI, and other approved services simultaneously without collapsing them into one capability record.

The model keeps four identities separate:

- A workload class describes the requested operation, such as text or image generation.
- A driver kind identifies a provider protocol, such as `ollama`, `openai_compatible`, `llama_cpp`, `automatic1111`, or `comfyui`.
- A service instance is one configured local endpoint with a stable `ServiceID`, independent lifecycle, limits, policy, and health.
- A capability is a model, modality, format, feature, or limit currently discovered on one service instance and identified by a stable `CapabilityID`.

Provider plugins are statically compiled Go drivers registered explicitly at the application composition root. Apparat does not use Go dynamic `.so` plugins. Each driver supplies a factory; each configured endpoint creates an independently supervised instance; and typed executors preserve meaningful differences among workload classes. The manager is keyed primarily by `ServiceID`, never by provider name or workload class.

SQLite is authoritative for desired service configuration and the last safe observed state. Desired configuration, observed health/inventory, discovered capabilities, and derived advertisements are separate records. Provider credentials are stored through local secret references, and provider-local URLs, tokens, prompts, results, and raw failure bodies never enter cluster advertisements or normal logs.

Remote peers never connect directly to another device's localhost provider. They address logical device, service, capability, and model identities through the authenticated Apparat gateway. The gateway applies authorization, queue admission, routing, limits, audit, and artifact policy before invoking a local provider.

Service advertisements carry an owner-scoped monotonic revision, observation time, and expiration time. The default service-advertisement lifetime is 120 seconds and owners refresh by 60 seconds while a service remains eligible. Expired advertisements immediately become non-routable but may remain visible as stale diagnostics for up to 24 hours. A newer revision supersedes every older revision from the same owner; re-advertisement after expiry requires a fresh observation and revision.

### Automation

Every Task is an Apparat-executable entrypoint belonging to one project. A project with at least one Task is presented as a Pipeline. The project owner is also the authoritative owner for its Task definitions and run records during the MVP.

A Task may have zero or more trigger bindings. With no trigger it runs only when explicitly invoked in Apparat. Supported trigger bindings include intervals or cron-like schedules, authenticated webhooks, internal application events, and cluster device/service/queue events. A trigger creates a Task run; it is not itself the executable entrypoint.

Long-running workflows persist their current step, correlation IDs, idempotency keys, pending jobs, retries, timeouts, and resume points. Sensitive or destructive actions require explicit authorization and may require human approval.

Automatic scheduler election and failover are deferred.

### Research Computing

Research compute is a future owner-authorized workload class, separate from model inference and from personal and comrade queues.

BOINC projects may receive compute only after they pass the configured validation process. Owners explicitly select eligible devices, schedules, resource budgets, thermal limits, network limits, and priority.

Research work must be isolated from Apparat project data, identity secrets, personal inference queues, and comrade workloads. Work-unit provenance, BOINC project identity, resource usage, validation status, results, and failures must be auditable.

### Voice

ASR and TTS are separate service capabilities:

```text
L2 or right-Ctrl audio capture -> ASR queue -> transcribed text -> command or prompt
generated text -> TTS queue -> spoken playback
```

The GUI includes whisper.cpp and Whisper Tiny (English Only). Open a project document, place the caret or select text, then hold the PTT control and speak. Words appear at the selection as the local recognizer decodes them. Each revision updates the same passage. Release to finalize that edit. Escape cancels, and saving a document or sending a message is a separate action. Android asks for microphone permission on first use. Audio stays in memory on the device, in bounded chunks while the control is held.

On every HUD screen, drag PTT into the circle above it to lock recording. Slide it back down to finish. Drag left to open 🧠 Apparat Global Planning Agent and dictate into **Prompt**. The left circle stays green and locked after release. Slide it right to finish. Finishing an agent-mode utterance leaves the recognized words in the editable draft. Review the text and choose Send, or Steer if a turn is already running. Finishing the recording alone never submits it. Ordinary focused-field dictation stays editable. On Android, tap Prompt to type directly in the field with the on-screen keyboard. Dismissing the keyboard keeps your edits. 🔙 opens planning history, ➕ starts a new session, and ✏️ edits the current title. Opening the tab resumes its current view. If you switch sessions before sending your first prompt, look for **Unsent draft** in Session history. The time and short ID distinguish drafts without showing the prompt. These drafts stay in the current display until you submit or erase them, lock your personal identity or close the display. Entering via PTT from elsewhere starts a draft, while PTT inside a conversation continues it. The **Global Planning Agent** heading introduces its cluster-wide scope. New sessions open with an empty transcript above the fixed prompt. In global and project chat, Enter sends and Shift+Enter inserts a line break.  Any reachable authorized worker can durably receive the turn in Chat Pool. With all workers offline the originating device retains it and retries automatically. The same session home orders its transcript across worker joins. Retry uses the original turn identity. A conflicting concurrent prompt remains in the history with an explanation. **Send** saves the turn in the signed-in device’s durable outbox. The active checklist row names workers this device cannot reach. When a worker reports that it needs the job owner’s confirmation, the row identifies that owner. You can edit the next draft while waiting or resume an acknowledged session from another device. Spoken replies remain planned.

The model button shows the current selection below the chat editor. In short Global conversations, scroll the session toolbar to reach the model, permissions and terminal views. Open it to see left-aligned model names in alphabetical order, including any unavailable saved choice. **Save for this chat** changes this conversation. **Set as global default** and **Set as project default** also set the starting model for future chats in that scope. Global chat lists each exact model once across workers. Versions sharing a name show a digest prefix. An older selection without a digest upgrades when fresh inventory identifies one version. A saved tag alone can also route a turn. Only a current cluster administrator can change a default. Cancel returns to the conversation with its draft. If a model, available context limit or default changes during selection, reopen the chooser and review the current choices. After a terminal handoff, review Chat permissions again on the selected terminal. The Chat Pool device table compares the global default with the first catalog model used by projects without an override. Empty composers stay out of chat history until the first submitted message. An inherited choice stays attached to the session. When no default exists the first available model in name order is selected. If a chosen model goes offline its name remains visible and the picker offers the available replacements. While initial discovery is empty the prompt remains editable.

Projects and chat history show the rotating Apparat gear while loading. Project conversations read from the project owner. Global conversations check the local store and cluster workers for the latest revision. A completed empty search, a locked identity and a host that could not be checked each have their own message. Reopen Projects to refresh its catalog. An open global history or saved agent conversation checks again automatically.

Global model defaults are signed, revisioned records in SQLite. A signed-in app connected to multiple workers relays them through their authenticated APIs, including on reconnect. Members can relay an administrator’s exact signed choice. Each receiving worker verifies the cluster, signature, administrator role and device revocation. Concurrent edits from disconnected workers converge by revision and operation ID. Project defaults and workspace thread choices live on the project owner. Repository-backed harness sessions record their model in YAML and snapshot it in each submitted turn, so later choices cannot change queued work. Model selection does not dispatch inference.


### Voice commands and the command directory

Open **Settings → Voice Commands → Browse available commands** to browse navigation destinations or search by name or path. Select a result with a pointer, touch, keyboard or D-pad. Outside an editor, hold L2, right Ctrl or the on-screen **PTT** control, speak, then release. Double-tap the PTT button or L2 to lock listening. The first tap must be brief and the second press must follow within 350 ms. Tap either control once to finish the same recording, or press Escape to discard it. “What can I say?” opens the directory. In a focused text field, including action search, PTT inserts the words you say. “Open Projects” in a chat draft stays in the draft.

Opening a game from the gallery or by voice shows its command title at the top. Choose a board, level, or speed where available, or select Start. A saved game offers Resume and New game. You can back out of new-game setup before starting to keep your save.

Say “open Cluster” for the cluster management tab or “open Bubble Volley” for the bubble-matching game in STMPCK.

Try “switch to Settings,” “launch project Apparat,” “open Apparat project,” “show tasks for Apparat,” “open game Snake,” or “open chat Release planning.” “Open Apparat” opens a unique exact match. When names collide, the chooser shows numbered paths including the owning project for each thread. The chooser occupies the middle two-thirds of the screen in each dimension. Tap the dimmed area to dismiss it and return to the same page. Answer “the project,” “the second one” or “cancel,” or select a row. A partial or near match always asks before opening. With no match you can retry or cancel in place.

Whisper transcribes locally. Ordinary code interprets the final words using the same catalog as search. Registered checkouts and their conversations use local workspace data. **Enable spoken action choices** in **Voice Commands** reads the clarification aloud where local speech output is supported (an offline Android voice or installed Linux `espeak-ng` / `espeak`). Text choices are always available. Opening Tasks shows its existing controls. Running a task still uses its separate execution flow.

Open **Settings → Speech Recognition** to choose a dictation model. Tiny, Base, Small and Medium each offer English Only and Multilingual variants. Select a variant to inspect its size and languages. Confirm the displayed download size before installing an additional model. Settings shows whether the selected model is loaded in memory or will load on the next dictation. Apparat verifies each file in `<runtime-root>/data/whisper/` and saves the choice in SQLite after the decoder loads. Installed models work offline.

Initial TTS should use an OS-native or lightweight service-backed adapter. Qwen3-TTS is a future routed service because its reference implementation is Python/PyTorch and model-heavy.

## Connection Layer

### Required Apparat mesh

The next connectivity milestone is an authenticated application mesh across approved networks. Every authorized GUI must be able to discover and use the queues and resources permitted to its user and device. In 0.2.1 daemon instances with permission to forward traffic must automatically offer reachable paths to other authorized members. A request may cross several peers. Prefer healthy direct connections and recover through alternate paths without a permanent gateway or manual routing rules.

For example, a phone on separate Wi-Fi should reach LAN workers through a desktop connected to both Tailscale and the LAN. Only the desktop needs access to both networks. The mesh carries Apparat traffic within the cluster. Each destination verifies the original caller. Intermediaries gain no access to private payloads, queue ownership or additional service permissions. Preserve client-only defaults, explicit network grants and the [queue agreement rules](#queues-and-jobs).

On Linux open Settings → Network interfaces → Select network interfaces for Apparat to use. One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save. See the [setup and recovery guide](docs/cluster-overlay.md).

| Path | What happens |
| --- | --- |
| Local | The console reads its own state. |
| Direct | Console → pinned owner. Linux workers use port 44571 on approved addresses. |
| Routed | Console → authorized Linux peer(s) → pinned owner. Cluster Status shows the path after sign-in. The session home or project owner retains the queue, validators confirm claims and an eligible executor runs work. |
| Disconnected | Saved permissions and history persist. In-memory route hints expire. Recover by the original job ID once an authorized path returns. |

A global chat uses its session home. A project chat uses the checkout owner. Either can place work on a queue. For worker-owned work the owner and executor agree on the attempt. For client-owned work the required roster must confirm it. A relay carries the connection and has no vote merely by forwarding.

```text
Local         GUI → local runtime or attached daemon → local state
Direct        GUI → pinned session home or project owner
Routed        GUI → authorized bridge → pinned session home or project owner
Disconnected  GUI → last confirmed state → reconnect and query the original ID

Execution     queue owner → required confirmations → executor → sealed result
Return        session home or project owner → authorized GUI
```

**Automatic routing.** Each search tries up to four neighbors. When one accepts a connection but stops responding during setup, the search reserves time for the remaining neighbors. After a failed search, a retry within five minutes continues past the last attempted neighbor. For up to 30 seconds Apparat prefers recently working paths with fewer relays, then faster setup. Older peers can still forward traffic without reporting distance. A failed connection withdraws the observation. The final worker still checks your access. A fresh signed alternate survives restart until its 24-hour expiry. A delayed announcement cannot replace a newer one. A saved worker can be reached through a Linux peer with transit enabled. In the 0.2.11 test the Pixel 4a reached three LAN workers through one peer and recovered after that peer restarted. If a Linux transit listener fails, its streams close so the daemon can restart the listener on the next network check. Peer-to-peer model copies still need a direct source. See the [connection guide](docs/cluster-overlay.md) for setup and recovery. The [mesh acceptance plan](plans/current/2026-12-17-16-25-44_cluster-retirement-connectivity-and-inference.md#0-automatic-authenticated-apparat-mesh) records physical Files recovery through both peers on 0.2.19 and queued reply recovery when the only active relay returned. A live queue switch between peers remains unverified.

### Primary Transport

The primary online connection layer is a versioned, authenticated HTTPS REST API used over:

- Externally configured WireGuard.
- Trusted local networks.

HTTPS authentication remains mandatory on local networks. WireGuard provides private reachability and encrypted packet transport; it does not replace application authorization.

The MVP detects and uses existing WireGuard configuration but does not create or manage tunnels. App-managed WireGuard is deferred because Linux, Windows, Apple platforms, and Android require different integration approaches.

LAN discovery may suggest endpoints but never grants trust. If a candidate disappears during fingerprint review, reopen it from the current list and compare its key again. Switching Wi-Fi or resuming Android can replace a discovery result even when the device name stays the same. A manually entered worker address remains independent of this search.

### Identity And Enrollment

The planned Phase 10 setup creates one durable Ed25519 node identity per runtime root. New GUI nodes default to passphrase encryption and can opt out. New headless nodes default to owner-only unencrypted storage for unattended startup and can opt into encryption. Existing nodes keep their key and protection mode across GUI and daemon launches. Optional OS unlock lets a user unlock an encrypted node with a fingerprint on supported Android devices. Anyone who obtains an unencrypted private key can impersonate the node. See [node identity and platform unlock](docs/node-identity.md).

App identity remains separate from WireGuard identity.

The MVP uses one cluster-local X.509 root CA whose certificate fingerprint is part of the verified cluster identity. The currently authorized enrollment authority controls issuance under that root for the MVP; adding multiple concurrent issuers requires a later explicit hierarchy and conflict-resolution design.

Each device generates a TLS leaf key separately from its Apparat Ed25519 device-signing key. Enrollment binds the leaf public key, certificate serial and fingerprint, Apparat device signing key, WireGuard public key, roles, scopes, validity, and cluster identity in a signed device record. The device signs or proves possession for its certificate request, and peers require both successful mTLS validation to the cluster root and a current authorized device-record binding. Rotation issues a new serial and binding before the old certificate is retired; revocation and lost-device recovery invalidate the device record and certificate authorization.

Device authorization binds:

- The Apparat device identity.
- The HTTPS certificate fingerprint.
- The WireGuard public key.
- User or cluster authorization.
- Roles, permissions, and capabilities.

Enrollment is out-of-band through a short-lived QR code or invite containing the cluster fingerprint and a one-time token.

The connection layer uses TLS 1.3 mutual device authentication. Mutating requests do not use TLS 0-RTT. Certificate issuance, expiration, revocation, rotation, lost-device handling, and trust-store updates are first-class lifecycle operations.

### REST Resources

**Network interfaces.** Linux asks where to accept incoming connections during first identity setup. Reopen **Settings → Network interfaces → Select network interfaces for Apparat to use** to edit the local rules. Remote administrators can open the same page in **Worker settings**. Back discards unsaved edits. If you lose the connection while saving, the worker may have applied the change. Reconnect and choose **Reload interfaces** to check the saved selection before editing again. Saving an empty list stops inbound hosting and can close your current connection. Each LAN profile and Tailscale tunnel needs its own permission. GUI installations start client-only. For first-time Linux worker setup, choose interfaces at the terminal or repeat `--interface NAME` with the installer. Use `--interface none` for client-only operation. With no selection, an unconfigured unattended headless worker still chooses its first eligible physical LAN. Upgrades retain saved rules. See [API hosting policy](docs/node-identity.md#api-hosting-policy).

**Personal displays on Linux.** A daemon can accept up to four personal displays at once. A pending approval also uses a slot. If another display cannot connect, close an unused display or finish its pending approval and retry after it disconnects.

**Local diagnostics.** On a Linux desktop service or managed worker, explicitly allow loopback in Network interfaces. Run `apparatd api-address` as the account running the service to start the read-only listener and see its address. The device public key is available while locked. In a personal Linux display, open Settings → Network interfaces → Review local API access and confirm issuance on a private screen. Closing the last personal display revokes its token. Alternatively, a trusted local client can capture the secret output of `apparatd api-token`. Each token lasts five minutes and replaces the previous token. Keep it out of chat, logs and command arguments. Remove the loopback permission to close the listener. After restoring permission, request a new address and token. Repeat any pending approval. Terminal chat starts outbound-only. See [diagnostic access and errors](docs/api.md#current-loopback-operations).

In **Cluster → a pool → Tasks**, a row identifies the task type, ID and reporting worker. Choose the matching hash or inference record. A matching ID on another worker can refer to different work. When a participating worker is removed, paused or loses access, the combined pool view closes. Reopen it for a fresh authorized view.

Queue owners retain every transition by default. An administrator can opt into [per-pool history compaction](docs/api.md#queue-history-retention). The latest state of every task remains available to authorized devices. A large backlog can take several refreshes to appear. If many pools fail to synchronize together, update the reader first and refresh using the same worker. The [queue synchronization limits](docs/api.md#pinned-worker-api) apply over LAN and through relays. If a console has seen a later task revision than the worker now reports, preserve the original task ID and check which worker database is active. Keep the worker offline during a restore. Reconcile the latest receipts before resuming work. Never resubmit a task just to refresh its status.

The pinned worker supports [direct device jobs](docs/api.md#direct-device-jobs) for bounded text hashing. Signed pool policy must enroll the owner for hash-text and the executor for direct-hash-text in the same pool. Removing the owner's assignment expires all direct leases there. Removing the executor's assignment expires only its leases there. Re-enrollment requires a new claim. Repeated removal without a new claim leaves the task history unchanged. The owner records one job, issues a time-limited lease and verifies the signed result. When disconnected, a requester can inspect its last confirmed status and retry the original ID after reconnecting. This API is separate from chat inference.

The initial API surface is:

```text
GET  /v1/health
GET  /v1/device
GET  /v1/capabilities
GET  /v1/services
GET  /v1/services/{service_id}
GET  /v1/services/{service_id}/capabilities
GET  /v1/projects
GET  /v1/projects/{id}
GET  /v1/projects/{id}/tasks
POST /v1/projects/{id}/tasks/{task_id}/runs
POST /v1/jobs
GET  /v1/jobs/{id}
POST /v1/jobs/{id}/cancel
POST /v1/queues/{queue_id}/jobs
POST /v1/queues/{queue_id}/claims
POST /v1/queues/{queue_id}/leases/{lease_id}/heartbeat
POST /v1/queues/{queue_id}/leases/{lease_id}/complete
GET  /v1/events?after={cursor}&wait={duration}
POST /v1/project-transactions
POST /v1/artifacts
GET  /v1/artifacts/{artifact_id}
```

Mutating operations require an `Idempotency-Key`. Asynchronous job submission returns `202 Accepted`, a durable job ID, and a status resource location.

Cursor-based long polling comes before WebSockets. Requests enforce authentication, authorization, schema versions, content types, body limits, deadlines, and bounded concurrency.

`GET /v1/capabilities` returns the responding device's safe aggregate typed capability projection rather than one generic inference flag. The service resources expose authorization-filtered logical service and capability identities, safe health, inventory revision, availability, limits, and expiry without exposing provider-local endpoints or credentials. Jobs and routes refer to workload classes and optional `ServiceID`, `CapabilityID`, and model requirements by stable identifiers.

Each device's `GET /v1/projects` response is authoritative only for projects that device owns. A caller builds the cluster-wide Projects list from signed/cached project advertisements and owner responses; a non-owner does not re-publish a cached project as though it owns it. Project detail, Task discovery/execution, and project transactions are sent to the owning device.

Direct-device and hash-service queue requests are sent to the queue owner. Inference-pool claim proposals can originate on any node and require authenticated ownership before execution. Worker claims include worker identity and current capabilities; completion includes the lease/fencing token and signed result or artifact references.

The production API will be defined through OpenAPI before server and client implementation.

### Signed Envelope

Durable cross-device messages use a transport-independent signed envelope containing:

- Envelope version and message type.
- Message ID and idempotency key.
- Sender identity and recipient target.
- Created time, expiration, and correlation ID.
- Payload type, schema version, length, and hash.
- Inline payload or artifact reference.
- Signature algorithm and signature.

The MVP wire representation is UTF-8 JSON canonicalized with RFC 8785 JSON Canonicalization Scheme rules. Integer UTC millisecond timestamps are required. The payload hash is SHA-256 over the exact inline payload bytes or the canonical artifact metadata, and the sender signs the canonical envelope with the `signature` value omitted using its Apparat Ed25519 device key. Receivers validate the version, device-record key binding, signature, authorization, recipient, expiration, deadline, payload hash, size, replay state, idempotency, and schema compatibility before applying work.

HTTPS carries the envelope through JSON REST resources. Constrained transports may use compact binary encodings while preserving the same identity, authorization, correlation, expiration, hash, and signature semantics.

## Future Transports

The transport abstraction describes capabilities such as payload size, online or delayed delivery, direct or broadcast addressing, acknowledgements, fragmentation, store-and-forward support, attachment support, latency, and cost.

### Signal

Signal is a long-term gateway for notifications, approvals, compact commands, and selected human-mediated interactions. It is not assumed to be the cluster's general data plane or an official bot platform. Feasibility, account operation, identity mapping, and maintainability require dedicated research.

### Meshtastic

Meshtastic is a long-term constrained adapter for compact status, alerts, approvals, cancellation, and small task submissions.

Its payload limits, fragmentation, acknowledgements, routing, and store-and-forward behavior require a dedicated protocol and conformance test. Large prompts, artifacts, model data, and project files do not belong on this transport.

Additional transports must reuse the same durable queue, identity, project, task, and signed-envelope semantics rather than creating parallel application models.

## Design Lineage: Salvagecore

An older version of Apparat is available locally at `third_party/salvagecore` as an ignored, temporary reference checkout. It is not part of this repository, is not a tracked dependency, and is not required to build Apparat.

Salvagecore pursued the personal-cluster goal through an RPG-like interface and qTox/Tor networking. That direction remains interesting but is too complex for this MVP.

### Ideas To Retain

- Ports-and-adapters separation.
- Shared GUI and headless runtime.
- Typed command, event, reducer, and store boundaries.
- Thin Ebitengine adapter around domain state.
- Feature-module registration.
- SQLite lifecycle, forward migrations, ULID IDs, UTC millisecond timestamps, repositories, sync cursors, and read-only inspection.
- Device-owned project and queue authority.
- Durable outbox/inbox and idempotent change feeds.
- User identity separate from device identity.
- Go-native Ed25519 signatures.
- Argon2id and XChaCha20-Poly1305 encrypted private-key files.
- Device authorization and transport-key binding concepts.
- Identity diagnostics, repair, recovery, and archived reset.
- Append-only JSONL logging and sensitive-payload redaction.
- Runtime doctor diagnostics.
- Mock-data-first UI development.
- Reusable pane, list, detail, and layout primitives.

### Ideas Not To Inherit Automatically

- RPG framing or game-world simulation.
- qTox/Tor as the primary transport.
- Salvagecore's qTox/Tor-specific Comrades implementation and transport assumptions.
- Tox/Tor-specific identity assumptions.
- The old three-column layout as the only possible HUD.
- Mouse-first raw input handling.
- Its Ebitengine 2.10 alpha pin.
- Claims that non-host builds work before validation.
- Python OpenAI Whisper as the preferred embedded ASR source.
- Full identity-recovery UI as a prerequisite for the first HUD prototype.

Salvagecore's queue, project ownership, identity, persistence, logging, and runtime conclusions are architectural inputs to this project. Its transport and RPG-first product framing are not; Apparat may add selective gameplay mechanics later where they serve understandable validation, participation, and progress.

The [Salvagecore Reference Baseline](./ROADMAP.md#salvagecore-reference-baseline) records the complete inheritance contract: what the predecessor actually implemented, what remained design-only, how retained concepts map into Apparat, which assumptions are rejected, and how the temporary checkout can eventually be removed without losing project knowledge.

## Third-Party Source Strategy

Source submodules are added when Apparat needs a pinned source tree for audit, architecture work, local replacement, integration, or reproducible upstream study.

Normal Go dependencies remain pinned through `go.mod` and `go.sum`. Build tools are pinned through documented tool versions. A source submodule does not automatically become linked into the MVP binary.

### Governance Frameworks

| Path | Revision | Purpose and update policy |
| --- | --- | --- |
| `agentic-pipelines` | `51a17b0cff0bde9baf9473adacb1c0c11a50d4a7` | Selected shared agent-governance baseline and reusable pipeline tooling; update through a reviewed submodule synthesis |

The governance framework is not imported by the Apparat binary. Host build entrypoints invoke its canonical source checker before compilation; Apparat retains ownership of prerequisites, targets and artifact paths. Update its gitlink only after reviewing upstream instructions, host overrides, live path references, and local verification.

### Required Early Sources

| Path | Source | Purpose |
| --- | --- | --- |
| `third_party/game/ebiten` | `https://github.com/hajimehoshi/ebiten.git` | Cross-platform runtime, input, audio, rendering, and mobile binding tools |
| `third_party/game/ebitenui` | `https://github.com/ebitenui/ebitenui.git` | Retained-mode HUD controls and layouts |
| `third_party/game/debugui` | `https://github.com/ebitengine/debugui.git` | Developer diagnostics overlays |
| `third_party/database/modernc-sqlite` | `https://gitlab.com/cznic/sqlite` | Source reference for the cgo-free SQLite driver |
| `third_party/networking/wireguard-go` | `https://git.zx2c4.com/wireguard-go` | Official userspace WireGuard reference |
| `third_party/networking/wgctrl-go` | `https://github.com/WireGuard/wgctrl-go.git` | Go WireGuard control and inspection APIs |
| `third_party/networking/wireguard-tools` | `https://git.zx2c4.com/wireguard-tools` | Linux and Steam Deck configuration reference |
| `third_party/inference/llama.cpp` | `https://github.com/ggml-org/llama.cpp.git` | Future local LLM service adapter reference |
| `third_party/inference/pi` | `https://github.com/earendil-works/pi.git` | Multi-provider LLM API and agent-toolkit source reference; no runtime integration |
| `third_party/speech/whisper.cpp` | `https://github.com/ggml-org/whisper.cpp.git` | Portable local ASR reference |

Ebitengine uses an exact, validated stable release; the current selected baseline is v2.10.6. Upgrade when concrete fixes or capabilities justify it and Linux/Android regression evidence is recorded. A development revision requires an unmet need plus explicit compatibility evidence; the initial 2.9.x baseline is not a permanent minor-version restriction.

`debugui` remains a source-reference checkout; its update does not activate an application dependency.

Every grouping directory requires a README inventory. Every submodule addition requires an intentional revision, license review, purpose statement, update procedure, and declaration of whether it is a source reference or active build dependency.

The tracked [`third_party` inventory](./third_party/README.md) records the exact gitlink revisions, licenses, update procedure, and current build relationship for the admitted source set.

### Active Go Workspace

The root Go module is `github.com/cjtrowbridge/apparat`.

Phase 0 establishes:

- Go toolchain baseline: `1.26.12`.
- Ebitengine dependency: `github.com/hajimehoshi/ebiten/v2 v2.10.6`, replaced by the matching pinned source checkout.
- EbitenUI dependency: `github.com/ebitenui/ebitenui v0.7.4-0.20260422023258-b1c31d852489`.
- SQLite dependency: `modernc.org/sqlite v1.53.1-0.20260625155647-5d243466fa05`.
- Developer tool pins: `golangci-lint v2.12.2` and `govulncheck v1.5.0`.

`third_party/` is isolated from root Go package discovery by its own lightweight `go.mod`. This keeps reference checkouts, external tests, GPL reference trees, and temporary predecessor material out of application builds unless a later approved plan explicitly activates an adapter.

Use:

```bash
make tools
make verify
make build
```

`make tools` installs pinned developer tools into the ignored `.tools/bin` directory. `make verify` runs formatting, unit tests, build-pipeline tests, race tests, code-size checks, documentation-completeness checks, linting, and vulnerability scanning. On Linux it also runs the GUI navigation and action catalog regressions under Xvfb (`make test-hud-navigation`).

### Build Process

### Bootstrap and build governance

Before first setup, explicitly register the designated Apparat main checkout with
`python3 scripts/checkout_identity.py --register`. Build with `python3 scripts/build.py`.
On Linux this now opens the compiled GUI in Xvfb, exercises the headless executable,
and publishes the signed Android APK after automated package, ABI, signer and version checks. When the authorized Pixel 4a is available, it also installs and launches the APK and verifies the installed bytes and Projects screen. Otherwise the Android entry in `releases/verified.json` records device testing as pending.
Missing prerequisites or failed acceptance leave the verified outputs unchanged.
See the [build guide](scripts/README.md) for dependencies and recovery and the [platform matrix](docs/platform-matrix.md) for physical and emulated checks. Stage the source intended for release before building. The pipeline commits staged changes and qualified outputs together, pushes main, and verifies GitHub downloads using the authenticated GitHub CLI. Apparat is distributed through its public GitHub repository. The Android updater reads the published version and downloads an approved update without a GitHub login. Linux updates pin verification metadata and artifact bytes to one GitHub commit. An unchanged rerun verifies delivery without incrementing the version.

Run `python3 scripts/bootstrap.py --check` to inspect Go and hook prerequisites without changes. `python3 scripts/bootstrap.py` installs/checks the repository hook. Provision Go 1.26.12 on PATH or copy a verified existing distribution with `--go-source /path/to/go`; `--native-source /path/to/sysroot` copies an existing native development sysroot into ignored local tools. These copies are independent of the original project. On Linux amd64, `python3 scripts/bootstrap.py --install-android` installs checksum-verified API 35, build-tools 35.0.0, NDK 27.2.12479018 and Temurin 21 into `.tools`; `--check --android` validates them without installing. Existing `JAVA_HOME` or PATH JDKs must be OpenJDK 21. ADB is the system Debian package, shared across projects.

Every supported software-build entrypoint runs the read-only bootstrap probe, canonical source gate and physical-line check before compilation. `source-governance.yaml` declares first-party roots and language rules; local API configuration is unrelated. Build prerequisites fail visibly without automatic system installation. Use `python3 scripts/build_gate.py -- COMMAND` for direct compiler/test/tool commands and approved Git commits so the staged hook inherits the local Go path. Make targets already do this.

The VS Code task and primary launch action use Python on Linux/macOS and the existing native PowerShell wrapper on Windows, entering the same canonical build once. Windows/macOS integration is configured but requires independent host validation. `scripts/build_environment_sample.py` owns optional local environment defaults; the root sample preserves the established copy-to-`build_environment.py` interface.


After cloning, initialize Agentic Pipelines:

```bash
git submodule update --init --recursive agentic-pipelines third_party/stmpck
```

`agentic-pipelines/AGENTS.md` is the selected shared governance baseline. Apparat's build targets are the deterministic pipeline entities, and the existing no-flag `scripts/build.py` process remains the sole build engine. The current host-owned VS Code task and play action are Windows-local and enter `scripts/run_build_pipeline.ps1` before delegating to that build script. Linux and macOS retain their documented direct build commands until native VS Code entrypoints can be tested there.

Run build and verification commands from the repository root. Prefer Makefile targets because they apply repo-local Go cache settings and keep generated files out of source directories.

Prerequisites:

- Go `1.26.12` on `PATH`, or use the checked local toolchain path when present.
- Python 3 for repository scripts.
- Pinned developer tools installed with `make tools` before full verification.
- Network access the first time Go modules or vulnerability data must be downloaded.
- Linux GUI builds need native desktop development headers for Ebitengine/GLFW: `libx11-dev`, `libxcursor-dev`, `libxrandr-dev`, `libxinerama-dev`, `libxi-dev`, `libgl1-mesa-dev`, `libxxf86vm-dev`, and `libasound2-dev`.

Common commands:

```bash
make verify
make build
make run-built
make run-built-headless
python3 scripts/build.py
python3 scripts/build.py --help
```

To create a separate prompt-friendly research digest, run `python3 scripts/generate_gitingest.py`. It pins GitIngest 0.3.1 in the ignored `.tools/gitingest-venv`, stages its temporary digest under ignored `.tmp/` before recording provenance, writes the project-focused ignored `gitingest.txt`, and writes its ignored provenance sidecar `gitingest.manifest.json`. The default excludes recursive third-party source, release artifacts, and tool/cache directories while preserving Apparat-owned code, tests, documentation, plans, and build files. Use `--include-submodules` only when a review requires full third-party source bodies. This is intentionally separate from the build pipeline; its first run needs network access.

`make build` runs the Python build pipeline. The pipeline detects the current machine, reports possible and impossible targets with reasons, then builds every possible target. On a Linux host with desktop build prerequisites, it writes both latest local binaries to:

```text
releases/<goos>/<goarch>/apparat/latest[.exe]
releases/<goos>/<goarch>/apparatd/latest[.exe]
```

The Linux amd64 release host also cross-builds the desktop GUI and headless worker for Linux ARM64. Provision its Debian multiarch dependencies once with `python3 scripts/bootstrap.py --install-linux-arm64`. The ordinary build exercises both ARM64 executables under QEMU before publishing `releases/linux/arm64/apparat/latest` and `releases/linux/arm64/apparatd/latest`.

Check the host C library before deploying the Linux GUI. Both 0.2.134 GUI binaries require GLIBC_2.38 symbols. The ARM64 daemon is statically linked. On [Xavier with glibc 2.31](journal/2026-12-27.md#native-arm64-daemon-on-xavier) that daemon passed isolated startup and restart checks. The same host lacks the library version required by the GUI. A daemon check alone cannot establish desktop compatibility.

The path uses Go `GOOS` and `GOARCH` names such as `linux/amd64`, `linux/arm64`, `windows/amd64`, or `darwin/arm64`. Windows builds use `latest.exe`; other targets use `latest`. `apparat` is the GUI binary and `apparatd` is the headless worker/service binary. Latest artifacts under `releases/` are tracked in Git so other devices can pull the current known-good GUI, headless, and Android APK builds directly. Contributors should rebuild them intentionally when build inputs change.

Android Phase 5 builds the GUI APK only. The canonical Android artifact is:

```text
releases/android/arm64/apparat/latest.apk
```

Opening Settings on Linux compares the running version with the published Linux release and checks the executable digest. Select Download update to install an available build. The Linux update card shows bytes received and download percentage when available while staging the new executable. On Android, opening Settings checks the published version manifest. Choosing **Download update** starts the package transfer. Settings shows the connection, downloaded bytes and percentage when GitHub provides a total, file comparison, signature and version checks, and Android installer handoff.

The same no-flag build pass reports whether Android is possible and builds the APK when the prerequisites are present. The Android pipeline requires an OpenJDK 21 distribution (Eclipse Temurin preferred; Oracle JDK is not permitted), Android SDK platform `android-35`, build-tools `35.0.0`, NDK `27.2.12479018`, and Ebitengine's `github.com/ebitengine/gomobile` module. `JAVA_HOME` must expose `java`, `javac`, and `keytool`. Tools are discovered from `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_SDK_ROOT`, and `ANDROID_NDK_HOME`, with ignored repo-local `.tools/` fallbacks when present; `.tmp/` holds disposable patched-tool and exported engine source. If a machine needs custom local paths, copy `scripts/build_environment_sample.py` to ignored `build_environment.py` and update environment values there.

On Windows, `python -m scripts.build` is the directly usable no-flag invocation when `make` is unavailable. It supports Eclipse Temurin OpenJDK 21 and the ignored repo-local `.tools/android` SDK layout. Provision Android platform 35, build-tools 35.0.0, NDK 27.2.12479018, system-PATH ADB, and Go/Gomobile caches before the build; these large local dependencies and the retained certificate-pinned development keystore must remain untracked. A successful APK build is artifact evidence only—use a connected authorized device and ADB install/launch evidence before claiming Windows Android runtime support.

The pipeline binds `cmd/apparatmobile` with Ebitengine's generated Android mobile view classes, compiles the tracked wrapper in `android/apparat`, and writes a signed APK to the canonical release path. The wrapper is the current Android render path: on-device evidence shows it opens to the Phase 4 HUD and accepts touch tab selection. It generates an ignored patched local `gomobile-apparat` helper under `.tools/bin` because the pinned Ebitengine `gomobile` package scanner checks for `github.com/ebitengine/gomobile/app` while its regular expression only recognizes `golang.org/x` package symbols. This patch broadens the scanner, supports local Apparat/Ebitengine module replacement for AAR binding, and preserves modern Android SDK metadata (`minSdkVersion=23`, `targetSdkVersion=35`) while compiling/package-building against Android platform 35. Mobile preparation exports the pinned engine into ignored `.tmp/mobile-engine` and guards invalid display metrics there, leaving the submodule untouched. The helper is rebuilt from its pinned source and current patches on each preparation. It also signs the APK with a retained certificate-pinned development keystore and keeps the Android build independent from the ignored `third_party/salvagecore` checkout.

Android Settings checks the published version when opened, including when it is the startup tab. It reuses a recent check for one minute. A newer version enables **Download update**. Private Git delivery requires a host update when the release metadata is inaccessible. Linux Settings provides a single **Check for update** action. Windows and macOS retain manual update instructions.

On Android, if startup identity setup stays open for two seconds, the HUD pauses until setup finishes or you cancel. Native identity prompts remain active. After two seconds without input, the visible HUD draws about ten times per second. Touch, keyboard and controller events restore continuous drawing. Games and active keyboard editing keep continuous drawing. Pressing Home pauses automatic worker inventory checks, policy reconciliation and live model updates. Returning starts a fresh check. A saved observation may still be visible while the phone reconnects. Confirm a current receipt before retrying any operation. Leaving the screen does not cancel work already admitted by a worker.

The APK retains Android 6/API 23 as its minimum; targeting API 35 does not raise that minimum. Newer Android versions apply newer permission, background-execution and layout rules. The wrapper applies system-bar and camera-cutout insets on Android 15+ so HUD controls stay inside usable screen bounds. Reserved areas use the renderer's background color, with light navigation buttons; the current renderer has a fixed dark palette. Newer and older-device operation require separate validation; Pixel 4a Android 13 evidence alone cannot establish either. The current APK is arm64 only.

Android headless is intentionally out of scope for Phase 5: the build report marks `android/arm64/apparatd` impossible with a clear message. The [0.2.1 Android target](docs/lifecycle.md#l06--release-and-mobile-lifecycle) packages one managed runtime and the GUI together. It requires no separate daemon APK or Termux installation.

Use `make run-built` for the GUI artifact smoke test and `make run-built-headless` for the headless artifact smoke test.

`python3 build.py` at the repository root is a compatibility wrapper that delegates to `python3 scripts/build.py`. The canonical script location remains `scripts/build.py`; script inventory and troubleshooting details live in [`scripts/README.md`](./scripts/README.md).

Build troubleshooting:

- If Go tries to write under a read-only home cache, rerun through `make build` or set `GOCACHE` and `GOMODCACHE` to writable paths.
- If module downloads fail, allow network access or pre-populate the Go module cache.
- If the GUI artifact fails with `X11/Xlib.h` or similar missing headers, install the Linux GUI development packages listed above.
- If only the headless worker is needed, run `make build` first and then `make run-built-headless`.
- If Android preflight fails, install or point `JAVA_HOME`, `ANDROID_HOME`/`ANDROID_SDK_ROOT`, and `ANDROID_NDK_HOME` at the pinned toolchain versions, optionally through ignored `build_environment.py`, then rerun `make build`.
- If Android device validation fails, verify `adb devices` outside restricted sandboxes and capture `adb logcat` before treating the APK as launched.
- If documentation checks fail, add or update the closest relevant directory `README.md` and ensure new scripts are listed in `scripts/README.md`.

### Local Runtime

For a persistent Steam Deck installation, copy the qualified Linux amd64 GUI to
`/home/deck/.local/bin/apparat` and add it to Steam with the installed SteamOS
helper. Open **Library → Non-Steam → Apparat** in Gaming Mode. The
[Steam Deck installation playbook](playbooks/how_to_install_apparat_on_steam_deck_and_add_it_to_steam.md)
covers SSH setup, verified transfers, desktop registration, updates and rollback.
The binary, launcher and node state remain beneath the user's home directory;
the SteamOS system partition stays read-only.

On Linux, save your work and select **Settings → Updates → Check for update** once.
Apparat checks the public GitHub development channel. When an update is available,
it downloads, verifies, installs and restarts automatically. Progress and errors appear
below the button. An already-current build stays open and the button reads **Up to date**. The download must match the
published SHA-256 and native ELF target before atomic replacement; the previous
executable is retained at `<executable>.previous`. The executable directory must
be writable. Steam keeps the same launcher and settings/projects remain in the
node directory. Downloads cancel when Apparat closes. This development channel
uses HTTPS and the existing verification report; release signatures, downgrade
prevention and automatic database rollback remain Phase 17 work. Restore a
previous binary only with compatible node state or a verified offline backup.

In Steam Gaming Mode, Apparat opens fullscreen at the compositor's current display
size rather than stretching a saved desktop rectangle. Desktop sessions retain
normal resizing and saved placement. The embedded STMPCK gallery centers its
settings gear immediately after discovery. PTT outside an editable field accepts voice navigation commands.

On Linux, automatic node selection requires an absolute `XDG_DATA_HOME` when set, or an absolute `HOME` otherwise. If startup reports “no usable Linux data path”, restore the account environment or select the existing installation with `APPARAT_RUNTIME_DIR` or `--runtime-dir`. An empty directory argument is invalid. Apparat will not search temporary storage for a previous installation.

The following 0.1.x instructions describe Phase 8, which runs one embedded node behind either GUI or headless presentation. Both default to `~/.local/share/apparat/node` on Linux (respecting `XDG_DATA_HOME`); `APPARAT_RUNTIME_DIR` or `--runtime-dir` selects an independent root. An OS lock rejects competing ownership before writable SQLite, probes or REST start. PID metadata is diagnostic; never delete the lock file to defeat an active owner.

Stop older Apparat processes before first startup. Exactly one populated legacy `apparat` or `apparatd` root is renamed atomically to `node`; two populated roots, an existing destination, or a failed rename stop with recovery instructions. Nothing is merged. Choose a root explicitly to inspect a conflict, back up both roots, and make a deliberate offline selection. An interrupted atomic rename leaves the selected root at either its old or new location; inspect both before retrying. Older binaries do not honor the new lock and must remain stopped.

```bash
make build
releases/linux/amd64/apparatd/latest --runtime-dir /tmp/apparat-demo --demo-services --services
releases/linux/amd64/apparat/latest --runtime-dir /tmp/apparat-demo
# After stopping the GUI, run the same node headlessly:
releases/linux/amd64/apparatd/latest --runtime-dir /tmp/apparat-demo
```

`--demo-services` atomically seeds an empty store with two mock text instances and one mock image instance. Android seeds this demonstration on the first empty-store startup. Existing services are preserved, including deliberate removals. The Cluster tab's **Local services** detail shows live IDs, revisions and health; the adjacent discovery view shows live DNS-SD candidates. Probes run sequentially every five seconds, with one outstanding probe and a one-second cooperative deadline. A 15-second-old observation is stale. Provider routing and Task execution remain future work.

For an inference worker using standalone NVIDIA Docker Ollama, configure single-query scheduling and Q8 target and MTP draft caches with [the Ollama GPU setup script](scripts/setup_ollama.py). Its `--help` lists the image and port options for a fresh service. Docker must support NVIDIA CDI. Set `--api-url` to the intended client endpoint when using a proxy. Setup verifies a generation and full GPU placement on every run.

Install a worker from your Linux amd64 or arm64 Apparat workstation with `python3 scripts/install_worker.py HOST` using trusted SSH. With ssh-askpass on a graphical workstation, enter the SSH key passphrase in the OpenSSH desktop dialog. Headless installs use existing key access. The installer reserves your public identity before starting the service. Open Cluster → Add New Device, select the hostname and compare the fingerprint on the selected host page with the worker fingerprint printed by the installer. Select **I verified the fingerprint** there to connect, or **Keep disconnected** to decline. The result appears on the same page. Starting an unconfigured legacy Linux headless worker automatically advertises it in Cluster → Add New Device on its first active hardware LAN with a recognized default-route profile. It retries while networking starts. After a signed worker claim commits, the worker disappears from Add New Device. Saved clients can resolve its hostname directly and authenticate again after a restart. Worker claims use the saved user and device keys. The [device request alert](docs/node-identity.md#personal-device-pairing) covers encrypted identity transfers and [dedicated relay joins](docs/cluster-overlay.md#adding-and-testing-a-second-linux-bridge). An explicit disable or revocation survives restarts. GUI installations start client-only. Linux Settings → Network interfaces lets the owner select hosting grants. After first startup, Linux headless operators use `apparatd api-list`, `apparatd api-grant RULE`, `apparatd api-revoke RULE` and `apparatd api-disable` against the same node root. [Review active grants and transit separately](docs/cluster-overlay.md#changing-one-linux-listener). A single CLI grant enables incoming service on the named profile. After disable, only profiles explicitly granted again are enabled. On an approved LAN the worker listens on TCP 44571 and answers an unauthenticated GET /v1 with a JSON 401. Before claim, DNS-SD advertises the worker port. A managed worker uses existing grants only. Cluster → Add New Device browses on the selected Linux interface or the active Android 13+ Wi-Fi network. Legacy listen arguments are rejected. Only GET /v1 is exposed over plain HTTP. Pinned TLS on the worker port carries authorized operations. The [loopback diagnostics](docs/api.md#current-loopback-operations) require their own grant. A Linux attached GUI uses its private local channel.

Legacy Linux headless workers enable automatic self-updates by default. With API traffic, the first completed response when a check is due (including an anonymous 401) triggers a background check. A successful check is due again in 24 hours. A failed or interrupted attempt may retry after one hour. A quiet worker waits for a request, even when overdue. SQLite preserves the setting and schedule across restarts. Before accepting requests, a legacy worker clears its installation flag and restores any pending manual drain. If a submission returns a conflict, check the original job ID before retrying with the same ID. Assigned or running work and active [relay streams](docs/cluster-overlay.md) defer installation. Verify another path before taking an idle relay offline. The worker verifies its own Linux release, preserves the previous executable and restarts with the same node root and network grants.

Run `apparatd updates-status` to see the policy, last attempt, result and next due time. Use `apparatd updates-disable` or `apparatd updates-enable` to change the setting. `apparatd updates-check` queues an immediate owner-requested check and install, including when automatic checks are disabled. For a custom root, set `APPARAT_RUNTIME_DIR` to the service's root before running these commands. The legacy scheduler checks every pool before starting a check and again before installation. Queued or running hash tasks delay automatic checks. A manual check alone also waits for the queue. An explicit worker drain stops new hash submissions and leases, lets live leases finish and leaves queued work for the next start. An exact retry of an accepted submission still returns success.

Managed Linux installations use a separate [update procedure](internal/app/managed_update.go). A running hash task in any pool defers the switch. Queued hash tasks can remain queued while the worker blocks new submissions and leases. The next exclusive owner releases the managed installation marker. A legacy drain remains in effect across a managed resume.

If startup reports a migration version, name or checksum error, preserve the database and its SQLite recovery files. Check the [migration history and restore instructions](docs/database.md#migration-history-at-startup-and-restore) before trying another release.

`--services` prints safe JSON and exits; `--smoke-test` adds a diagnostic line with root/last-run paths. `--doctor` checks SQLite integrity and local identity status. `--backup /new/path.db` creates a consistent SQLite snapshot plus metadata. `--restore-backup /path.db --runtime-dir /new/root` verifies and restores into a previously absent database and exits. Choose a fresh path for either operation. If SQLite recovery files already exist at the destination, preserve them with their original database and choose a different directory. Identity keys and other runtime files are separate: preserve them in an offline root backup when planning full-node recovery. See [recovery procedures](docs/database.md).

To investigate a queue handoff, match the job ID and attempt in the executor’s [local transport events](docs/api.md#provider-traffic) in `logs/apparat.jsonl` and its rotated files. A request write alone cannot confirm model execution.

`last_run.log` is reset on each owning process start; append-only structured history remains in `logs/`. Startup failures unwind initialized resources; shutdown cancels and joins probes, drains REST, closes SQLite and releases ownership. No GUI dependency is loaded by `apparatd`. Source files retain the 400-physical-line gate.

Fast build/test tasks enter the same source gate and keep outputs under ignored `.tmp`; normal `scripts/build.py` remains the release orchestrator. Android eligibility inspection does not compile tools. Actual Android execution prepares the exact engine export and helper tools once before binding. Go 1.26.12 is required; `python3 scripts/bootstrap.py --install-go` installs a checksum-verified Linux amd64 copy locally.

Android GitHub updates require the retained signing key pinned by `android/apparat/signing-certificate.sha256` and an increasing manifest `versionCode`. The build fails if the key is missing or different. The canonical pipeline assigns the next version and checks the candidate against the signed APK on GitHub main. Keep the key private and securely backed up; do not regenerate it on another build machine. The old GitHub signer is a separate lineage; this channel now follows the currently installed Pixel builds.

Android APK downloads require an explicit download action. Downloads are bounded, cancel with Activity destruction and must match the installed package/signature with a strictly newer version before the system installer is offered. Public hash equality does not establish release authenticity. Production signed manifests, key custody and rollback remain Phase 17; no install permission is granted automatically.

Keep Apparat in the foreground until the system prompt opens. Leaving the app during an update download cancels the installer handoff. Wait for the cancelled transfer to close, then choose **Download update** again. Returning from the install permission screen also requires another explicit request. Android update downloads allow 60 seconds without incoming data and 15 minutes of total transfer time, capped at 128 MiB. Timeout, cancellation and oversized-download messages are distinct from package/signature rejection. A failed download or local save does not establish that GitHub is unreachable. Builds older than 0.1.2 retain the earlier restrictive limits until upgraded.

### Research Before Adding

- Qwen3-TTS.
- Meshtastic protobuf or client sources.
- A Signal gateway implementation.
- BOINC client, RPC, or manager sources selected by the Research integration design.
- Alternative inference, ASR, TTS, artifact, and transport runtimes.

### Excluded From The MVP Source Set

- qTox, TokTok qTox, and go-toxcore-c.
- Tor.
- WebRTC.
- curl.
- OpenSSL.
- libsodium.
- Qwen3-ASR.
- `golang/mobile` as a source checkout.
- termframe.

Go's standard TLS and HTTP libraries cover the initial API. The retained Go-native identity design covers the initial signature and encrypted-key requirements. OpenSSL does not provide PGP semantics, and adding OpenSSL or libsodium would create unnecessary cgo and cross-platform work.

Ebitengine supplies mobile runtime packages through the admitted Ebitengine source tree and the pinned `github.com/ebitengine/gomobile` module. Phase 5 uses an Apparat-owned Android wrapper because direct `GoNativeActivity` builds can initialize runtime state but remain on the Android splash/default icon instead of attaching Ebitengine's `EbitenView`. The wrapper path renders the current HUD through generated Ebitengine mobile view classes and tracked Apparat Java/manifest sources rather than depending on salvagecore's temporary `third_party/cicd/mobile` reference.

## Platform Sequence

1. Steam Deck/Linux GUI and controller input.
2. Debian/Linux GUI keyboard, mouse, optional-controller, and push-to-talk input.
3. Linux headless worker and service runtime.
4. Android GUI APK build pipeline for `releases/android/arm64/apparat/latest.apk`; no Android headless artifact in this phase.
5. Secure two-device WireGuard/LAN vertical slice.
6. Linux desktop packaging and service installation.
7. Windows desktop packaging and external-WireGuard validation.
8. macOS packaging, signing, notarization, and external-WireGuard validation.
9. Android release hardening beyond the first GUI APK.
10. Platform-specific app-managed WireGuard.

Cross-platform support is claimed only after target-specific builds and behavior have been validated.

## MVP Non-Goals

- RPG gameplay or world simulation.
- qTox/Tor transport.
- Active Comrades chat or shared-compute implementation beyond a HUD placeholder.
- Active Research/BOINC integration or validation gameplay beyond a HUD placeholder.
- Anonymous public networking.
- Embedded WireGuard provisioning.
- CRDT collaboration.
- Multi-owner authoritative queues.
- Automatic scheduler election.
- Dynamic workload routing optimization.
- Arbitrary remote shell or unrestricted tool execution.
- Full Signal or Meshtastic adapters.
- Bundled Qwen3-TTS.
- Android delivery in the first Steam Deck milestone.

## Planned Design Documents

Implementation phases will create:

- `docs/architecture.md`
- `docs/api.md` and an OpenAPI source
- `docs/security.md`
- `docs/database.md`
- `docs/transport-adapters.md`
- `docs/controller-map.md`
- `docs/platform-matrix.md`
- `docs/comrades.md`
- `docs/research.md`
- Third-party grouping inventories
- Build and release documentation

Open questions and implementation phases are tracked in [ROADMAP.md](./ROADMAP.md).

## Root source entrypoints

- `build.py`: Compatibility dispatcher to the canonical build script.
- `build_environment.sample.py`: Compatibility sample delegating local environment defaults to scripts/build_environment_sample.py.

Fresh installations open Projects. Responsive placement puts the tabs at the bottom in portrait and uses a left rail in landscape when space permits. Saved startup and placement choices take precedence. Body scrolling follows the drag distance and stops at each content edge.

Settings stores theme, UI scale, font size, startup tab and developer overlay preference in the node database. Select a setting to cycle its available values. Desktop also remembers the normal window rectangle and maximized state. Reset window placement centers the window on the current monitor.

Tab placement in Settings cycles through Top, Bottom, Left, Right and Responsive. Responsive uses a left rail when there is room for a desktop detail pane. Short windows use the horizontal strip so every tab stays reachable. SQLite remembers the selected mode across resizes and restarts.

### Using the local project workspace

Cluster administrators can use registered worker checkouts directly from their approved devices. The release pipeline verifies access through two direct worker APIs and a third through a relay before publishing. Foreground Files and terminal views share a watch per authenticated worker session. A slow view keeps only the latest update. If the owner restarts while Files or a remote terminal is visible, Apparat reconnects the watch and requests a fresh snapshot without replaying input. When the owner explicitly withdraws access on a live watch, Apparat clears the visible directory listing or terminal output. Every approved member can browse repositories and read files. Saving remote files requires the current cluster administrator role. Files reports the failed operation and any required permission. The worker operator can inspect and grant access as described in [Operating an owner-hosted workspace](docs/workspaces.md).

Tap a registered checkout to open Files. The folder is usable while Git checks the displayed directory in the background. The 🔙 button goes up one level or returns to Projects from the root. Select a UTF-8 file up to 64 KiB to view it in Apparat. Writers can choose Edit to change the document in place. On Linux, Edit externally opens a private working copy in the default text editor. Import external edits returns its text to the Apparat draft for review and explicit save. Changes are kept as local drafts. Save writes the reviewed file and returns to its containing directory with refreshed Git status. Tap a folder to enter it or `../` to go up. Clean filenames are white. Red names use `U` for new or untracked files, `C` for changed files and `D` for deletions. Staged changes stay marked until committed. A conflicting save preserves the draft and offers a comparison.

Changes lists staged and unstaged files. Select a path to review its diff, stage the intended file, and commit it with the local identity `Apparat <apparat@localhost>`. Tasks shows manual entrypoints and run history. Chat groups pending local messages by conversation.

In Projects, [Attach a run](docs/workspaces.md#attaching-a-run-to-project-chat) opens the current checkout’s run history from chat. Review the selection before sending. An owner denial removes the selection and displayed conversation rows while preserving the unsent message.

To run a project Task, select the entry and review the action and input before pressing Run. “Review task run” focuses that button. If the reply is lost, check Run history or retry while the same review is open. Leaving and reopening the task creates a new run ID. Updated owners can reject a changed task definition before starting it. See [project Tasks](docs/workspaces.md#reviewing-a-project-task).

For a local Task, place a versioned declaration in `.apparat/tasks.json`. For example:

```json
{"version":1,"tasks":[{"id":"readme","label":"Snapshot README","enabled":true,"action":"snapshot-text","path":"README.md"}]}
```

Select **Tasks**, open the named entrypoint, review its input and choose **Run**. The snapshot copies the named text file into local artifact storage and records its SHA-256 digest. Open a run's artifact to verify the stored bytes after restart. VS Code shell commands remain descriptive labels. The built-in `git-status` action captures the current checkout status as a text artifact. Tasks run with a 15-second default deadline, a maximum 60-second configured deadline and explicit confirmation. Unsupported actions and secret-dependent definitions cannot run on this executor. Artifacts are retained until explicit deletion or an optional `retainSeconds` deadline. For a local run, open **Output details**, then choose **Delete output** and **Confirm Delete output**. Remote output is read-only. If deletion is interrupted, reopen **Run history** before retrying. A deleted or expired run stays in history. The owner retries pending cleanup on normal startup, keeping bytes still used by another completed run. If `output_cleanup_pending` persists, check the owner’s artifact storage and permissions before restarting. Leave unexpected files in place for review. Pending chat messages are grouped by project thread and can reference the last opened run and artifact.

Global and project agents can list and read the bundled [Apparat knowledge handbook](internal/app/knowledge.md) without a terminal or approval, including in Read-Only mode. Worker setup begins at `knowledge/apparat/nodes/how-to-add-a-node`. The action directory describes the sending HUD at post time. Private global turns also carry that user's saved worker names and fingerprints. Project registrations retain their catalog scope and partial-coverage reports. These reads guide setup; installation and first-owner confirmation still use the existing workstation installer and Cluster claim flow.

In global chat, “No enabled Chat Pool worker” means the reporting hosts for that model version have opted out of the pool. Choose a version served by an enabled worker. Stop cancels the pending turn across its replicas. The decision table shows Installed until a decision runner is loaded, setup succeeds or a validated answer establishes readiness.

### Android chat playback

Tap a request or reply in project or global chat and choose **Play**. The control changes to **Stop** until playback ends. Playing another message replaces the first. Leaving the conversation, backgrounding the app or starting canvas PTT also stops reading. Sentences and separate lines are read individually with a brief pause. Speech uses the packaged English Pocket TTS 18M Alba voice locally and requires no voice download. If playback fails, try Play again and check media volume. First Android builds require the downloads described in scripts/README.md.
