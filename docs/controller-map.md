# Input And Focus Contract

The [UI requirements](ui/README.md) and [page hierarchy](ui/page-hierarchy.md) apply this input contract to the 0.2.1 migration.

All GUI targets dispatch the same application actions for tabs, focus, activation, cancellation, context, scrolling, text entry, and push-to-talk.

This is the target input contract. The live HUD implements directional navigation on all seven tabs. Phase 17 tracks broader device and accessibility qualification.

The canonical top-level tab order is Comrades, Projects, Cluster, Research, STMPCK, Apparat Global Planning Agent, Settings. Routing and Tasks are details within Cluster, not top-level tabs.

In agent chats, the focused Send button becomes Stop while a turn is pending. Typing guidance changes the same button to Steer. Activate it using touch, click, Enter or controller A. When available, Thinking opens a column-scoped picker immediately left of Context. Activate a level with Enter, controller A or touch. Close or Back preserves the current setting. The focusable context meter beside the permissions selector opens its token breakdown inside the conversation column. Close or Back returns to the chat.

## Steam Deck

- `L1`: previous top-level tab.
- `R1`: next top-level tab.
- D-pad or left stick: move focus.
- `A`: activate focused control.
- `B`: back or cancel.
- `X`: contextual actions.
- Menu: command palette.
- Right stick: scroll long views.
- `L2`: hold to talk; release submits.
- `Steam+X`: system on-screen keyboard for text fields.

Holding L2 highlights the on-screen PTT button exactly like pressing it with a
pointer; release restores idle. Right Ctrl uses the same feedback. With an
editing target, dictate exclusively. Otherwise use command mode when available. Controller loss
cancels a held capture rather than submitting it.

## Debian GUI

- `Ctrl+PageUp` / `Ctrl+PageDown`: previous/next top-level tab.
- `Alt+1` through `Alt+7`: Comrades, Projects, Cluster, Research, STMPCK, Apparat Global Planning Agent, Settings. Routing and Tasks are selected within Cluster. Project task outputs are under Projects → checkout → Tasks → Run history. In local Output details, use the shared focus route to reach Delete output. Activate once to review and again to confirm. Back cancels. Saying “open review output deletion” focuses the current button without activating it. Remote output has no deletion control.
- `Tab` / `Shift+Tab`: next/previous focusable control.
- Arrows: list, tree, grid, menu, and spatial focus movement.
- `Enter`: activate or submit.
- `Space`: button activation or toggle.
- `Escape`: close modal, leave scope, go back, cancel, or cancel held right-`Ctrl` recording.
- Menu or `Shift+F10`: context actions.
- `Ctrl+Shift+P`: command palette.
- `PageUp`, `PageDown`, `Home`, `End`: collection navigation.
- Right `Ctrl`: hold to talk; release submits unless `Escape` cancelled it.

Text fields support Ctrl+A/C/X/V. Drag or touch and hold text in a chat bubble to select a passage. Use Ctrl+C or activate Copy selection in the message controls. Copy message copies the whole original message. Global bindings use explicit modifiers so typing does not navigate the app.

## Mouse And Touch

- Left click/tap: focus and activate.
- Right click/long-press: contextual actions.
- Wheel/touchpad/drag scroll: scroll focused or pointed container.
- Mouse back: back or cancel.
- Drag: only for approved pane resize, sliders, text selection, and explicit reorder operations.

Every essential pointer operation must have keyboard and controller alternatives.

## Headless Debian

Headless mode has no HUD focus map and must not initialize Ebitengine. Control surfaces are CLI, authenticated HTTPS REST, service manager, health checks, `SIGINT`, and `SIGTERM`.

## Focus Rules

- Every focusable control has visible focus.
- Disabled controls are skipped or explain why unavailable.
- Modal surfaces trap focus and restore it on close.
- Scrolling has deterministic entry, movement, boundary, and exit behavior.
- Bindings are configurable; conflicts and platform-reserved shortcuts are surfaced in Settings.
- Push-to-talk renders recording, cancellation, queued, transcribing, failure, and completion states.


## Directional navigation

Arrow keys and the D-pad move the gold focus outline. Along the tab strip they
select the adjacent tab immediately, wrapping at the ends. Move toward the page
to enter its last focused control. On a top strip that means Down, on a bottom
strip Up, on a left rail Right, and on a right rail Left. At the page edge move
back toward the strip to return. Escape or B leaves the current edit, detail or
workspace scope first.

Within a page, move toward an adjacent button, field or checkbox. The outline
scrolls into view. Enter or A activates it, and Space activates buttons and
toggles checkboxes. Tab and Shift+Tab step through HUD controls in layout order.
Activate the pane divider to resize it with Left and Right. Enter, A, Escape or B finishes resizing. Activate a text field to edit. Its caret then owns the arrows. Escape or B
leaves the field with its draft intact.

In STMPCK the centered toolbar, intensity controls and three-column game grid
share directional focus. Enter or A opens the focused game or activates the
focused toolbar control. Embedded settings keep navigation inside the panel.
Gameplay receives the game's own inputs. Back returns to the gallery.

On a narrow screen, Android Back, Escape and D-pad Back return from a discovered host to the search and then to the Cluster list. The search stops when its page closes. On a wide screen the list stays visible. Discovery addresses expire with the selected announcement. After a network change, select the host again before reviewing its fingerprint. Editing a manual endpoint invalidates an earlier Check worker identity selection. Leaving a fingerprint review invalidates its choices even when the next review shows the same key. Opening a discovered worker exposes **Claim this host for your cluster**. Keyboard and D-pad activation authenticate the saved identity through the same claim action as a tap. Settings → Personal identity → Edit screen name opens local text input. The action catalog opens each dialog through the same handler.

The Cluster heading gear opens Cluster settings. Compare matching worker and member names by their public fingerprints. Verify line wrapping on the chooser, person details and confirmation. Reopen a review after a change in worker access. Escape, B, Android Back and the detail-page Back button return one level. Selecting a task opens its details. Cancellation and role changes have a separate confirmation. In Synchronization, Back cancels the current authority review. Reopening requires a new confirmation. TestClusterRecoveryConfirmation checks that delayed activations from the prior review cannot submit.

After reviewing Synchronization, Back reloads the original pool policy. Check the complete ID on each My tasks button. In a pool’s Tasks view, select a status and sort order before opening a result. Check that Back restores both choices. The command address distinguishes hash and inference tasks on the same worker. Verify that a filtered or withdrawn task cannot be opened by an older choice. Check every line of the result digest and the ordering device fingerprint at narrow width.

Cluster pool detail uses three focusable emoji tabs for Devices, Tasks and Authorized users. Directional navigation reaches task status and order, device rows and the administrator's add-user control. Opening a worker from Devices pushes its normal detail page. Back restores Devices for that pool.

In Projects, focus the pinned ➕ New Project and activate it to focus device search. For repeated names, compare the public fingerprint in the device label and command path. A nonempty search with one matching host selects it and puts focus on repository source. Choosing a source focuses the first template or import option. Choosing an option with additional fields focuses the first field. Tab and Shift+Tab follow the visible form order, and the D-pad moves to adjacent controls. Android focuses the search launcher and opens the system keyboard on activation. A confirmed worker also exposes Clone from GitHub. Local setup opens the workspace and worker setup opens its read-only checkout summary.

When worker access is withdrawn, remove its clone and account commands and clear the account selection. Never redirect an old control to a new destination. In New Project, Use no credentials, Use GitHub as @username, Refresh credential providers, host-specific account enrollment help and available install or add-account actions follow the same focus order on keyboard and D-pad. Worker identity review is a native modal that owns input. Dismissal keeps the worker disconnected.

New Project exposes the selected host’s provider choices, install, enroll, and remote clone with the normal button focus route. A pending remote operation owns its form; device authorization offers Copy code and open GitHub and Cancel. A completed worker clone opens its host-qualified workspace. Older projects and Newest projects use the normal selector focus route.


### Owner workspaces

In Files, open a document and choose Edit. Focus Select all, Copy selection, Paste, Undo and Redo using the shared keyboard or D-pad controls. After switching or reopening a file, use its current toolbar. A delayed click from a previous editor must leave the new selection, clipboard and draft unchanged. If write access changes, verify Paste stops before reading the clipboard.

Open Tasks and select an Apparat entry. “Review task run” must focus Run without dispatch. Verify the focused button with Tab, Shift+Tab, arrows and a D-pad. Back returns to Tasks. Reopening must invalidate the earlier button and command address. Test two quick activations and a lost reply against a disposable owner. Require one history entry. A VS Code definition cannot expose the command.

For matching host names, compare the public fingerprints in the project list and command paths. Select a host-qualified project, then navigate the five spaced text-and-icon buttons in order: Chat, Files, Editor, Terminal and Tasks. Files opens one directory at a time. Back returns to its parent. Save returns to Files after owner acknowledgement. Terminal input belongs to the text field until Send is activated. Take control transfers input between the same user's devices. Task history and retained terminal output each have explicit continuation controls.

The Projects Editor opens in view mode. Focus Edit to enable text input in the same pane. Within the document, arrow keys move the caret and Shift extends the selection. Tab leaves the document for its controls. Save and Cancel are available to writers.

On the HUD, drag the PTT circle up to lock recording. Drag the locked circle down to finish. Drag left from the resting circle to open Apparat Global Planning Agent and lock listening there. Text appears directly in Prompt. Slide the locked circle right to finish the utterance and stage it in the planning session. Review the editable draft and activate Send or Steer separately. An empty draft on a pending turn shows Stop. Tap Prompt on Android to type with the on-screen keyboard. Keyboard and controller users can open the brain tab, focus Prompt and hold right Ctrl or L2. Back opens history. The adjacent plus starts a session, and the pencil edits its title. Outside the editor, Page Up/Down and the vertical right stick scroll the transcript.

In a planning or project conversation, activate the model name above the editor to open the model picker. Navigate its text buttons with Tab, Shift+Tab or the D-pad. Choose a model, then Save for this chat or the administrator-only scope default action. Cancel, Back or Escape restores the chat. Selection and the saved scope default have separate labels.

When two devices share a name, use the fingerprint under the device name to select one with the D-pad. Saying the shared name in an open command presents separate paths. Verify selection survives a directory reorder and that a removed device cannot open through an earlier choice.

Pause device, Resume device and Cancel resume open the selected worker through the command directory or voice. Move to the participation icon above System resources and use A, Enter or a tap to change it. A stale action must never perform the opposite operation. Before confirmation, check for Pause pending in Status and waiting for confirmation in Devices. TestParticipationNavigation exercises both layouts.

Cluster Status occupies the former Local Services selector. Select it with normal Cluster navigation to inspect hardware, devices and recent worker performance. Select Text Generation under Inference Types for per-host hardware and benchmark tables. Live refresh preserves the current list and detail scroll positions. Pool task filters, keyboard and D-pad activation open the same inference input and output details as touch. Global and project conversation refreshes preserve the compose draft.

Read the worker connection, inference availability, route and age separately. **Connected** means the worker reported within 120 seconds. **Connected** with **Incompatible** requires checking both versions before inference. **Retrying** or **Stale** can retain a previous route. **Access denied** hides route and age. **Paused** hides the route. A dash alone cannot identify a path. On a narrow display use the column arrows or swipe horizontally to compare the same host. On a wide display keep the host name in view. Follow [route recovery](cluster-overlay.md#reading-cluster-status) before resubmitting any task.

In planning history, select an Unsent draft by time and ID suffix with the D-pad and confirm. The matching composer opens without sending. Check the same route on the compact history page and in the desktop sidebar. A project page change invalidates Older sessions for the old cursor. After switching sessions, choose the title control again.

On Android, when the landscape keyboard leaves a short strip above it, the focused chat editor uses that strip. Copy and Paste stay beside the live shell. The draft keeps its current Send, Steer or Stop button. Hide the keyboard to restore the tabs and other panes.

In a narrow split chat, open Terminal sessions and move down through the wrapped choices. Check the complete ID and status before activating a row. The focused row should scroll into view within the terminal column. Move focus through the independently scrolling terminal controls to reach Paste. Project Chat opens the message composer directly and returns to a draft with unsent text or an attachment in the same checkout. Back from the conversation opens its session list. New conversation opens another empty composer. Unsent draft rows appear above saved conversations in the available session list. Use Tab or D-pad to choose the timestamp and short ID, then activate to resume without sending. The command directory offers the same destinations while the list is open. Saved sessions restore unsent text by session ID. These drafts last only in the open workspace and clear on personal lock. A saved repository session exposes the pencil for title edits. When an isolated Project terminal cannot start, check the host requirement on the first view and in Terminal sessions. Reading that explanation must preserve the selection and permissions.

With the global or project message editor focused, Enter or keypad Enter invokes Send. Shift+Enter inserts a newline. A pending turn keeps the next draft editable.

Activate a conversation bubble to reveal Copy, Message information and, on Android, Play. Play changes to Stop until completion, interruption or cancellation. Use Stop to silence the message. The same row appears on hover. Navigate its buttons with Tab or D-pad. Back from Message information reopens the same message controls when the message is still present. With keyboard or controller navigation active, focus returns to Message information. A redraw keeps the selected row available. A removed message or another thread cannot inherit the selection. In the three-pane layout the measurement table wraps inside the center column.

The gear beside Cluster Status opens the same Cluster settings page as the Cluster tab gear. Back returns to the selected status view. OpenAI and Cerebras are disabled placeholders.

In compact Project Chat, move focus through the project controls and terminal toolbar separately. Focus reveals offscreen controls within their own pane. Swipe vertically over either toolbar to reveal more options. The shell remains available below. With the keyboard open, model and attachment controls scroll with project navigation.

Select terminal output by dragging with a mouse or holding a word and dragging on touch. Activate the terminal’s Copy or Copy selection button with the shared keyboard or D-pad route, or use Ctrl+Shift+C. In live chat terminals the Paste button and Ctrl+Shift+V send clipboard text. Ctrl+C sends an interrupt and Ctrl+] returns focus to navigation. The Projects terminal input keeps pasted text as a draft until Send.

Wide desktop Global Planning keeps the session directory, conversation and terminal visible. Activate a session to select its conversation and terminal. Focus either divider, activate it, and use Left/Right to resize the adjacent panes. Activate or press Back to finish resizing. Narrow windows and mobile keep the existing session-history page.

Thinking and Context open within the conversation column. Use the standard focus route to select a level, restore the global default, or close the panel. Settings → Default thinking level opens the system choices with Back first.

On a cluster device, the current-state emoji (▶️ or ⏸️) and its serving status appear above system resources. Activate with touch, Enter or controller confirm. Each pool’s Devices rows begin with the eligibility control, followed by the device detail button. The command directory exposes the same administrator actions for the selected worker and pool. After eligibility changes, an older Enable or Disable command must expire. Verify both directions with TestPoolCommandDirection. In Pool settings, the Synchronization link opens the current ordering review. Use Back to return without transferring authority. TestPoolOrderingNavigation checks the link expires after leaving the page.

Overflowing vertical panes display a proportional scrollbar. Drag the thumb with a mouse or touch, or press the track above or below it to move one viewport. Wheel, swipe, keyboard and D-pad focus reveal share the same pane position. The live terminal accepts shell input directly. Open its history to scroll recorded output.

## Pull to refresh

This is a UI requirement for independently changing lists. Start at offset zero with a primary pointer or one finger. Release at 76 logical pixels after the release prompt. A reversal beyond 18 pixels, horizontal drift beyond 42 pixels, another touch or loss of focus cancels the pull. Use the focusable Refresh action for the same read. Apply it to the list that owns the gesture, including short and empty results. A list can update automatically and still benefit from an explicit read.

| Surface | Refresh scope and boundary |
| --- | --- |
| Projects selector | Reread the combined local and worker catalog, including availability and defaults. Keep the active workspace open. Reuse readProjectCatalog and its partial-result notice. |
| Workspace directories, branches, changes and task lists | Read the current directory, ref, working status or task filter. Coalesce with workspace_live.go watch events. Never fetch Git objects, checkout, stage, or overwrite an editor. |
| Global and project session histories | Refresh the newest list page, merge by session ID, retain loaded history. Opening a conversation ends this gesture's scope. |
| Cluster Status, saved devices and discovery | Request current authenticated inventory or rescan candidates as appropriate. Retain stale reports with their age. Never pair, approve or change a grant. |
| Inference types, benchmarks and Models by Host | Recheck the selected type across authorized hosts. Never pull a model, run a benchmark or start inference. |
| Pool devices, queue status, task results and performance samples | Use the same read as Refresh in cluster_pages.go and pool_tabs.go where applicable. Preserve filters, sort, drafts and pagination. Never retry a task or start a capture. |
| Remote resource pickers and provider lists | Reload only the displayed choices. Keep stable selections and flag a removed choice. Never apply changes. |

Exclude chat transcripts, terminal screens, streaming logs, text editors, static settings, local command indexes, games, charts with pan gestures and reorderable or drag-owned surfaces. Keep upward history loading and bottom follow behavior intact.

A single downward touch drag or primary-pointer drag starting at scroll offset zero in the owning pane shows **Pull to refresh**, then **Release to refresh** at the platform threshold. Releasing below threshold, reversing below it, losing focus, a second pointer, Back or changing pages cancels. A scroll reaching the top from mid-list requires a fresh gesture. Respect horizontal movement, text selection, divider drags, nested scroll ownership and modal capture. Consume the release after a drag so it cannot open a row.

Provide a visible focusable Refresh action through the same handler for keyboard, D-pad, pointer and command discovery. Show progress in the pane. Coalesce repeated requests and background reads. Ignore late results for an old user, route, filter or owner. Preserve existing rows on failure with a stale indication and retry. Distinguish a successful empty response from a failed read. Preserve focus, selection and scroll anchor by stable identity, with a nearby fallback when removed. Never discard edits.

Verify on narrow and wide layouts with touch, mouse, keyboard and controller. Cover short, empty, long, filtered, partial, offline and reconnecting lists. Check one read per release, no writes, no accidental activation, no focus loss, cancellation during navigation and no gesture on excluded surfaces.


### List verification status

Projects uses the catalog read and matches selection by project ID. The workspace reuses list, threads, terminal-list, tasks, runs, branches, history and changes reads. The global history schedules its existing synchronizer. Cluster requests a sync and reloads an open read page. Discovery restarts browsing only outside claim review. Pool assignment forms and confirmations cannot be submitted by a pull. Run TestRefreshGesture and the HUD navigation suite. Physical touch, every remote picker, retained pagination, partial results and cancellation during user changes still require individual acceptance.

### Network transit

On a personal Linux display, Review local API access follows the interface selector in Settings. Tab and Shift+Tab move between controls. Enter or controller confirm requests review. In the native window Cancel comes first. Tab to Issue read token and press Enter to approve, or press Escape to cancel. Escape closes the private result. While a review is open the action is unavailable in both Settings and command search.

Open the network page from Settings, Worker settings or initial setup. Back discards the draft. Use shared focus order and Enter, controller confirm or tap to toggle. After a conflict or failed request only Back and Reload interfaces remain. Confirm Reload interfaces to get current rules before making a new selection. One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save.

Open **Cluster → an inference type** for three tables with the same host columns and model rows. When names match, compare the public fingerprint beside each name before choosing a worker. Loss of access hides its cached progress, rates and copy offers. Read the source and completed bytes in the destination cell. Last seen marks a previous report. A busy worker can still show the outcome of an earlier attempt. Models by Host offers Download for missing approved tags on compatible workers you administer. Prefill TPS and Eval TPS show measured rates. A dash means no qualifying measurement. Swipe sideways or use the column arrows on smaller displays. Cluster Status shows connection, availability, resources and performance. Device details include installed and loaded context sizes. Tab and D-pad should bring focused actions into view. Vertical drags scroll the page. A horizontal drag cannot submit a download. Project destinations show text before the icon and have separate hit targets. Test PTT from the edge of the circle, drag up through Lock, release, grab the locked control and drag down to finish. Repeat in the Android editor. Cancel before changing focus to discard input.

At the end of a Cluster detail pane, scroll until the final row is completely above the floating PTT control. Check this with both top and bottom tab placements. On a narrow screen also check the last device, inference destination and project selector. The additional space belongs inside the scrolling list. Fixed action rows keep their height. A chat still anchors new messages at the bottom. See [physical observations](ui/pixel-baseline.md) and TestMatrixClearance.

In Models by Host, navigate to Copy, Download or Cancel setup by keyboard or D-pad. Copy and Cancel setup run in place on activation. Keep the table open with inline progress or a safe error. Download alone opens cost confirmation with Back. Discovery follows the same rules. Exercise narrow and wide layouts and check stale actions after a status change. Keep the original Cancel setup control and command address during a simulated retry. Neither may cancel the replacement attempt. A registry confirmation opened before the worker or source changed must require a fresh selection. TestModelProgressRecovery checks both layouts.

## Device requests

The Cluster tab shows a dot without moving focus. Open the Cluster list or use Review request in command search to inspect the device details. Move through Deny, Approve and Block device with Tab or the D-pad and activate the selected button with the normal accept key. Review commands only navigate. Check both the narrow list and wide left pane with TestClusterDeviceAlerts. Expired or already handled controls must have no effect. If a listed request disappears, ask again before selecting a number. Review paths use full device keys when short prefixes collide. TestDeviceReviewLifetime covers both widths, including a locked or changed identity while choosing a request.

### Project conversation on small screens

In the bubbles view, scroll up to reach workspace navigation when the display is narrow. At keyboard height the model controls and Attach a run move into the same scroll area. The draft, submit control and microphone stay fixed. Back still opens history. Use the existing directional navigation for offscreen controls. Check that resizing preserves the editor and caret and that Jump to bottom returns to the last reply.

Terminal command review in global and project chat follows the same eligibility checks for directional activation, touch and command discovery. Review pending command and Review exact command approval focus the current button. In both scopes change the shell, controlling device or command text. A saved rule for the previous target must leave manual review available. Open Deny with message… and verify a delayed approval from the preceding view has no effect. A stale selection cannot submit an approval. Reopen the current request after a change to permissions, terminal, host, shell mode, global checkout or command. Review moves focus only. Activate the fresh button separately to submit.

When an owner withdraws Files access, the Projects selector requests a new catalog. The affected project’s commands disappear during the check. A registration missing from the new list closes its detail pane. Terminal-only withdrawal returns to the terminal list. Back, Refresh and the other project destinations retain their existing input routes.

In Cluster Status → Devices use the Columns arrows to reach Via (relays) and Sign-in ms after Last contact. Use the normal focus and activation keys or D-pad and confirm. A horizontal drag moves the table. A vertical drag scrolls the details. These cells are read-only and add no focus stops.

Live chat terminals bind input to the displayed conversation, host, session and shell environment. Change one during a pending paste and verify that keyboard input, deferred Paste and the previous directory selection cannot reach the new shell. A refreshed control should accept a fresh paste once. Verify both chat scopes. Read-only history retains its separate Copy operation. Interrupt the relay during a screen refresh. While reconnecting, confirm that the old keyboard target and Paste action are unavailable. Verify a new screen for the same host and shell before resuming input. If the selected project disappears on refresh, verify that the project list and Refresh control are reachable on a phone.

The local project registration offers **Review project removal** through command discovery. Resolve it for the selected local project only. Voice and search focus the button without activating it. Use deliberate separate activations of **Remove from list** and **Confirm removal of project records**. On narrow screens Back returns to the list. Verify that Back, switching projects or tabs, editing and catalog replacement discard the review. A stale control must leave all registrations unchanged.

In a project conversation, move focus to Attach a run or open it from the command directory. With limited height, scroll the header into view. Activate a history row to return with its reference. Back returns without selecting. Use Send separately. Editing Message keeps dictation in the draft.

### Diagnostic capture choices

Open Cluster → Cluster Devices → this device → Performance. Use the same directional focus and activation as other Cluster child pages. Back returns to the device. For matching worker names, compare the device ID suffix on the wrapped buttons or choose the corresponding command path. Older Linux services may supply only a label. The command directory shows option position for those pages. Refresh invalidates those choices.

Check at phone and desktop widths with TestPerformanceCommandTargets and the diagnostics capture in TestCaptureInventoryDevice. Verify that a changed worker or file cannot receive a previous selection and that a pending request hides the commands. TestAttachedCaptureWithdrawal checks worker denial and Stop after a new session starts. If the page changes, refresh and select again.

Use the D-pad or Tab to reach Interrupt, the arrow buttons and the size choices under Terminal controls. Check the highlighted shell before activation. Select a different shell during a screen update and verify that earlier input and resize requests stay with the original target or are dropped. In retained output, change pages and activate an old Older output button. The new page must remain selected. In Projects → Terminal press End session twice on the original control. Only activation of the newly rendered Confirm End session on that same terminal can submit the request. Repeat with Take control. A voice command to open Interrupt must never send a key.

In Projects, use Review file deletion, Review draft removal, Review edit cancellation, Review branch switch and Review conflict resolution to focus the current control. Verify focus by keyboard and D-pad before acting. On a changed document, Cancel becomes Discard changes? after the first activation. For the other operations, wait for the Confirm label. Back or a changed selection invalidates the prior control. Verify two events on the first button never perform the operation. Test controls with a disposable checkout or an inert owner only.

In Projects → Changes, open History or Branches. Use the shared directional route to choose a wrapped row. Matching eight-character commit prefixes expand to full IDs. The command directory offers those same rows while their list is open. Back from commit detail returns to History. Enter on a branch opens review and cannot perform the switch.

In the Comrades preview the reply field fills the space beside Send. Enter and Send do not post a message. Leave the editor before moving between conversations with the D-pad.

In short Global Planning windows the selected tab and session bar replace the page heading. Scroll the session bar for Chat, Split, Terminal and model options. Scroll the shell toolbar independently for sessions, controls and Paste. The draft, Send and PTT stay together at the bottom. A pending command puts the shell and session controls in the upper scroll area and the review above the draft. Read the entire command before selecting Approve once. Moving focus to a decision or resizing must leave the command pending.
