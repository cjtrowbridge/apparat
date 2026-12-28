# GUI Adapter

This package contains the Ebitengine and EbitenUI-facing HUD adapter.

The GUI adapter renders HUD view models, maps controller/keyboard/mouse/touch input to named HUD actions, and reports presentation diagnostics.

It must not own durable state transitions, SQL, network calls, queue policy, or project authorization.

## Ebitengine Boundary

Ebitengine owns the window, game loop, input polling, and final drawing surface. `Run` starts the Ebitengine loop when the binary is built with the `gui` tag.

Default non-GUI builds use the stub runner so headless validation can run on systems without native desktop headers.

The desktop window icon uses the embedded 512 px transparent [logo.png](logo.png). Regenerate it from [logo.svg](../../../logo.svg) at the repository root with `gdk-pixbuf-thumbnailer -s 512 logo.svg internal/adapters/gui/logo.png` on a system with the SVG loader installed. Check the white rim and transparent hub on a dark background. The Android vector and the rotating [wait asset](../../../wait.svg) use the same path. The wait SVG turns once every six seconds and stays still when the viewer requests reduced motion. Ebitengine applies the PNG through `SetWindowIcon` on supported desktops. An invalid embedded PNG fails at GUI startup.

## EbitenUI Boundary

EbitenUI is the active HUD widget and layout layer for standard GUI surfaces: panels, buttons, lists, forms, tab bars or rails, focusable controls, and scroll containers.

The GUI adapter builds an EbitenUI root container from `internal/hud` snapshots. The root uses an `AnchorLayout` with HUD margins and diagnostics clearance, then a one-column shell with a horizontally scrollable top tab strip and a stretched active-tab body. Tab buttons are ordinary EbitenUI buttons inside a `ScrollContainer`; pointer, wheel, touch, keyboard, and controller tab changes stay synchronized with `hud.Shell`, and non-pointer tab changes move the tab strip enough to keep the active tab visible.

Scrollable HUD regions that can contain viewport-wide or wider content must bound their reported preferred width before parent layout. This adapter uses local bounded preferred-size wrappers for the tab strip, Settings body, collapsed master/detail panes, and expanded master/detail panes because EbitenUI calculates parent layout from child preferred sizes before scroll clipping is applied. `StretchContentWidth()` can still be used for final placement, but it is not a substitute for preferred-width bounds.

HUD body text must wrap before preferred-size measurement. Use the local text helpers for summaries, section descriptions, titles, and row details so every `widget.Text` has a nonzero max width derived from the current viewport and owning pane. Do not add raw body text that can report a single-line width wider than the visible HUD area.

When all tab buttons fit in the viewport, the strip is always left-aligned. When they overflow, rebuilds preserve the user's `ScrollLeft`; pointer/touch selection does not reposition it. Keyboard, controller, resize, and other non-pointer selection paths may move it only enough to make a clipped selected tab fully visible—never by normalized-index centering. Tab hover uses a distinct background from selected/pressed state, so a pointer over an inactive tab cannot look like a second selected tab.

`tab_strip_interaction_test.go` covers drag arbitration and radio-group state; `tab_strip_scroll_test.go` covers fit/overflow position preservation, minimal reveal, and hover-versus-selected visuals. Keep these contracts separate so either interaction path can evolve without exceeding the code-file size limit.

EbitenUI `ScrollContainer` clips and renders from `ScrollTop`, but does not supply wheel or drag behavior itself. Register every rebuilt Settings, master-list, and detail scroll container with the GUI adapter. Wheel and vertical drags target only the innermost body viewport under the pointer/touch, use a threshold to suppress release-target activation, and never expand the viewport beneath the tab strip or diagnostics bar. A body drag snapshots and holds the tab strip's horizontal `ScrollLeft` through the deferred release-event window, so touch scrolling cannot select a release target, rebuild the body, or displace tabs horizontally.

Tab-strip drag and swipe gestures scroll only. They must not select a tab and must not leave the release target visually checked or pressed alongside the selected tab. EbitenUI defers button click and state-change events until `UI.Update()` drains its event queue, so drag cancellation must survive the release frame long enough to reject those deferred events. The tab buttons belong to an EbitenUI `RadioGroup` as a second invariant layer: exactly one button may be checked, and a rejected drag restores that selection from the authoritative `hud.Shell` snapshot.

`selector_panel_test.go` proves Cluster selector headings remain non-selectable text and that its Tasks selector owns the Tasks content panel. Keep it focused on selector/content-panel semantics; ordinary shell coverage remains in `ebiten_shell_test.go`.

`table.go` owns the reusable `borderedTable` routine for HUD data tables. Give it one header `tableRow` and same-width data rows; it applies one shared grid, a table perimeter, and a border around every header/data cell. All cells receive the shared window margin as internal padding. Pass plain text widgets directly. Do not recreate tables as independent header and row grids: each grid calculates columns independently and will misalign. Interactive header widgets remain ordinary EbitenUI controls supplied to the table routine.

If additional custom Ebitengine rendering is required for dense visualizations or platform diagnostics, document the reason here and keep authoritative state in HUD view models. Do not reintroduce custom coordinate layout loops for ordinary tab bodies or controls.

## Tab Body Layout

Tab bodies are rendered as EbitenUI widget trees. Do not draw new content as unconstrained text or floating overlays. Settings uses a scrollable vertical fieldset stack. Non-Settings tabs use an EbitenUI master-detail pattern while their durable data remains placeholder/mock content.

Settings renders each `internal/hud` section as a fieldset. The `Updates` section owns an EbitenUI-rendered `Check for update` button plus a wrapped status explanation. `update_status.go` maps stable update reason codes to safe short labels and actionable details; render only those mappings, never raw exceptions, response bodies, tokens, private paths, or unverified release data. Android reports codes through the mobile bridge. Linux uses the public qualified development channel through `selfupdate`: one activation checks, downloads, verifies, installs and restarts after graceful node shutdown. Production signed manifests and remote node updates remain Phase 17 work. Do not add a native Android overlay button for this path.

The Settings Diagnostics fieldset owns the Debug UI overlay toggle. The overlay is a development-only floating panel rendered by the Ebitengine game loop so it can report live screen size, FPS, UPS, runtime path, working directory, binary path, active tab, route, input, voice state, focus, and queue diagnostics. It is draggable by its title bar and must remain opt-in from Settings.

The floating circular **PTT** button is a global Ebitengine overlay near the bottom-right of the app, above diagnostics. A green fill indicates capture and a second ring indicates locked listening. Inside a clarification dialog, the button sits in the lower-right corner of the panel. It holds the same HUD voice-capture state as right Ctrl and controller L2 while pressed and releases capture when the pointer/touch is released or Escape cancels voice capture.

Comrades, Projects, and Cluster render responsive selector/content-panel bodies. Expanded layouts show a selector panel, a visible draggable divider, and only the selected content panel. The selector panel may include non-selectable, non-focusable headings that group selectable items; a heading may have a small, muted, wrapped description beneath its title. Narrow layouts collapse to one panel: the selector panel appears first, a selected section/thread switches to the content panel, and the content panel starts with an EbitenUI `<- Back` button. Cluster's Routing and Tasks selectors render grouped nested detail sections in that content panel. Research uses the pattern that matches its current placeholder/review state. Its mock contribution fieldset renders `Your Contribution` separately from a two-column friend table; a shared grid aligns all cells, with an outer border and borders around each cell. Both 44 px headers are clickable and select/toggle the numeric view-model sort without parsing displayed units. Future scrolling, tab overflow behavior, narrow-screen collapse, and adjustable dividers must preserve the same minimum-width and no-overlap rules, and must be validated with screenshots before release.

Selector groups use the ordered HUD palette `#0032AB`, `#6028A7`, `#8C159F`, `#AF0093`, `#CB0084`, `#E10072`, `#F10060`, cycling only after the final entry. A group's heading text and every selector button share its palette color: headings use it as text and buttons use it as an outline, while hover and selected states stay visually distinct. Mock chat panels include an editable no-op reply field and Send button. Project and Pipeline panels include presentation-only Git/Chat controls; Pipelines also expose a no-op Run control.

Rows, list items, buttons, and input-like controls must remain large enough for touchscreens. Tab buttons, Back buttons, selectable selector items, and divider handles use the same 54 px touch scale unless a future plan changes the shared constant. Selector headings are text, not controls, and do not need a touch target. Selector items are left-aligned. Projects uses a 12 px inset for names, paths, and the branch and revision line. Keep minimum touch target constants named and covered by tests when changing tab body layout. Text blocks must remain inside their owning EbitenUI container; they must not draw over adjacent fieldsets or panels.

Phone-width layout fixes require rendered evidence before completion. Capture narrow screenshots that show bounded tab contents, swipeable tab overflow, and collapsed master-detail navigation behavior when those surfaces are touched.

## Native GUI Validation

GUI-specific validation must use:

```bash
go test -tags gui ./internal/adapters/gui
go test -c -tags gui -o /tmp/apparat-gui.test ./internal/adapters/gui
make build
make run-built
```

Linux GUI builds require native desktop development headers used by Ebitengine/GLFW, including X11, cursor, randr, xinerama, xi, OpenGL, xxf86vm, and ALSA development packages. Running GUI-tagged tests or the built GUI also requires a usable display server. If no display is available, use `go test -c -tags gui` as a compile gate, record the display limitation, and do not mark visual validation complete.

## Android Mobile Runner

Android GUI APKs use the `cmd/apparatmobile` binding package plus the tracked `android/apparat` wrapper. Direct `GoNativeActivity` paths can initialize Apparat runtime state but do not attach Ebitengine's `EbitenView` on the Pixel, so the wrapper activity owns Android view lifecycle and this adapter owns the shared HUD game model.

## Source inventory

- `app_icon.go`: Embeds the application icon for the GUI shell.
- `debug_overlay.go`: Renders developer diagnostics over the HUD.
- `dependencies.go`: Records the package dependency boundary.
- `ebiten_shell.go`: Updates and draws the Ebitengine HUD shell.
- `ebiten_shell_test.go`: Verifies updates and draws the Ebitengine HUD shell.
- `layout_bounds.go`: Computes bounded tab and content geometry. For Performance records, wrap the filename and literal lines to the measured width before the widget scans them. Preserve the unwrapped source for pagination and export. TestCaptureRecordLayout checks a record over 64 KiB and the original cursor. Policy pages split long identifiers before layout and leave ordinary words to the widget. TestPolicyWords covers the heading and instructions, while TestPoolIdentifierBounds checks long public values.
- `selector_list.go`: Keeps repository entry actions fixed above the scrollable checkout list in both selector layouts.
- `master_detail.go`: Builds selector and content-panel widgets.
- `research_contributions.go`: Builds and sorts local mock research contribution rows.
- `research_contributions_test.go`: Verifies builds and sorts local mock research contribution rows.
- `run_ebiten.go`: Starts the native Ebitengine GUI loop.
- `run_stub.go`: Reports the GUI-disabled build behavior.
- `selector_panel_test.go`: Verifies checks selector-panel geometry and selection behavior.
- `shell.go`: Coordinates tab selection and HUD shell state.
- `tab_strip_interaction_test.go`: Verifies checks tab-strip pointer and drag arbitration.
- `tab_strip_scroll_test.go`: Verifies checks bounded tab-strip scrolling.
- `table.go`: Builds retained HUD table widgets.
- `theme.go`: Loads fonts and defines GUI presentation defaults.
- `ui_builder.go`: Builds retained tab-body widget layouts.
- `update_status.go`: Maps updater outcomes to safe explanatory HUD status.
- `update_status_test.go`: Verifies maps updater outcomes to safe explanatory HUD status.
- `vertical_scroll.go`: Manages bounded vertical widget scrolling.
- `vertical_scroll_test.go`: Verifies manages bounded vertical widget scrolling.

- `settings_test.go`: Settings diagnostics and update callback/status regressions split from shell layout tests to retain the 400-line bound.

- `live_services.go`: Projects live agreement, queue and slot observations into the Cluster Status cards.

- `services.go`: Loads immutable service projections outside the render/update goroutine. Recheck inventory freshness and contact age on the existing watch cadence, publishing changes at readiness boundaries.

- `services_test.go`: Verifies direct query projection, freshness crossings, suppression of timestamp-only redraws and cancellation without a display or HTTP.

- `gesture.go`: Arbitrates one pointer owner across touch and mouse controls.

- `gesture_test.go`: Tests exclusive gesture capture and cancellation across pointer sources.

Phase 8 adds a live Local services detail under Cluster. One context-owned worker calls the core directly, serializes queries, coalesces snapshots and preserves a last-known projection on failure. There is no HTTP/SQL in Update/Draw. Timestamp-only observations do not rebuild widgets. A shared pointer owner arbitrates touch/mouse capture; geometry/focus cancellation cannot submit PTT. Native accessibility trees/screen-reader semantics remain unavailable in the canvas toolkit; names, visible state and keyboard shortcuts are retained, and Phase 17 owns the native accessibility acceptance gate. Real microphone/cancel semantics remain Phase 16.

Android safe-area color comes from the GUI renderer through `BackgroundARGB` in the mobile bridge. The current fixed dark palette is authoritative; runtime theme switching is not implemented. The native parent and navigation background use that color, with light navigation icons and no automatic contrast scrim. Insets and touch bounds are unchanged. Verify matching background pixels and readable buttons in portrait/landscape on an authorized device; system/OEM styling on other devices requires separate evidence.

`tab_icons.go` owns the four embedded Twemoji images in `emoji/`, decoded/scaled once on the GUI thread. Tab buttons are up to 54x54 (width shrinks to 44 before overflow scrolling) with 28px symbols: ☭ 🔨 🖧 🧪 ⚙️. All five fit at 320 logical pixels; smaller windows retain overflow scrolling. Tab buttons have no tooltips; the active page heading supplies the visible name. Descriptor accessibility labels and navigation actions remain. Test phone fit and narrow overflow with the tab-strip GUI tests and rendered Pixel 4a screenshots. This does not add a native accessibility tree.

- `tab_icons.go`: Loads fixed tab artwork and supplies icon-only button contents.

Icon tab buttons set their complete style explicitly and isolate it from the global text-button theme. Otherwise EbitenUI adds an empty text child and spacing beside the graphic, shifting icons off center. Keep screenshot checks alongside width/input tests.

The shell grid contains icon navigation, a fixed 28px page heading derived from `ActiveTab().Title()`, and the remaining scrollable body. The title uses one face per Game and stays visible in collapsed detail and expanded master/detail views. Its measured height reduces the body viewport through grid layout; it does not overlay content. GUI tests and Pixel 4a portrait/landscape screenshots verify titles and scroll bounds.

Updater status text now distinguishes an invalid package, incompatible signing key, and no newer published version. Status tests require safe explanatory text; unknown codes remain redacted.

- `arcade.go`: Lazily initializes the embedded STMPCK gallery, translates the viewport, routes Back and saves when the game is suspended.

The Updates card uses platform-specific HUD copy. Its button and status exist when the Linux runner or Android bridge supplies an updater callback.

The desktop master-detail divider captures the mouse through the shared pointer owner. Resizing preserves both panes' scroll positions while the layout rebuilds.

Selector buttons wrap their labels to the pane's inner width as the divider moves. Projects rows reserve space for the configured-action icon, and wrapped buttons grow vertically within the scrollable list. Project paths use the smaller muted description face and wrap within the same selectable button.

- `preferences.go`: Loads preferences before layout, saves asynchronously, and applies confirmed changes.
- `window_state.go`: Restores desktop placement and coalesces geometry writes until shutdown. On a placement conflict, settlePlacement reads the current revision for the next change. A failed read leaves the placement unresolved. The open window keeps its geometry.
- `window_state_test.go`: TestPlacementConflict models stale writes from two attached displays. Under Xvfb check the winning placement, the next deliberate resize and shutdown using a disposable revisioned store.

Tab rails share the same buttons and selection handlers as the top strip. The side gutter narrows the available content area, including STMPCK gallery rendering and hit testing. An active game uses the full viewport.

- `projects.go`: shows SQLite registrations, empty and unavailable states, GitHub clone preview and account selection. The Linux folder button uses Zenity with portal preference and supports typed paths. Git and storage work run off the frame loop. The selected account applies to a single transfer.

workspace.go renders Files, Git, Tasks and Chat for the selected registration. Open a text file to edit individual lines, keep a draft, and explicitly apply it. Pending writes and commits require confirmation.

- `workspace.go`: Presents the local workspace through the Projects detail pane.

- `workspace_controller.go`: Routes arrow keys and the D-pad to the same directional actions across tabs. Owns key repeat, activation, Back and text-edit input precedence. Publishes Android Back availability and consumes the request on the HUD thread through the shared navigator.

- `workspace_layout.go`: Keeps the active file's text input attached across layout rebuilds so its focus, caret and selection survive a window resize. The detail viewport retains its proportional scroll position within the same workspace view.
- `workspace_layout_test.go`: Exercises the split and single-pane layouts with a selected draft and a conflict report, and checks that a different file starts with fresh presentation state.

- `document.go`: Builds labeled project fields and platform prompt controls.
- `workspace_screens.go`: Renders Files, Changes, Tasks and Chat and maps Back to each screen’s parent.

- `workspace_directory.go`: Shows one folder at a time, combines its files with Git status, and opens missing tracked files in deletion review.

Workspace Files publishes folder entries first. A cancellable background check decorates the current directory. Navigating discards obsolete results, and a failed check leaves filenames accessible with an error message.

- `dictation.go`: Owns workspace PTT sessions, targeted text insertion and device-local model selection in Settings.
- `project_creation.go`: Defines the pinned New Project entry, folder and account controls, clone destination preview and registration editing.
- `update_discovery.go`: Checks the Android release manifest on Settings entry, coalesces checks and separates discovery from installation.

- `desktop_updates.go`: Owns one cancellable Linux update worker, candidate cleanup, UI status and restart intent. No network I/O runs on the frame thread.
- `desktop_updates_test.go`: Tests check/install/restart and up-to-date states with a disposable executable, untargeted PTT and native-aspect layout.
- `gamescope.go`: Uses the active monitor geometry and fullscreen under Gamescope while ordinary desktops retain saved placement.
- `ptt_overlay.go`: Draws and captures the existing PTT overlay, split from the shell to preserve its 400-line limit. Pressing PTT without an editable target is silent.
- `ptt_overlay_test.go`: Verifies matching pointer, L2 and keyboard pressed appearance, trigger release, the binding contract and cancellation on controller loss.

The PTT button uses one pressed fill while pointer, L2 or right Ctrl is held.
A held trigger also keeps the button visible inside a workspace even without a
focused text input; this indicates the press and does not imply a microphone
session without an editing target. Releasing L2 returns to idle unless another
source remains held. Losing the standard controller cancels its capture and
clears its visual state. R2 is no longer a PTT binding.

Linux updates use the existing Settings card. The **Check for update** button shows **Up to date** after a matching build is confirmed. It can be selected again to recheck. Progress and errors wrap beneath it. One click downloads and verifies a newer artifact, atomically replaces the executable, keeps `.previous`, and closes GUI/core state before restarting. Steam continues tracking the same process and path. Failures keep installed bytes and show safe retry text. Closing cancels and joins the worker and deletes staged candidates.

The embedded gallery starts with one 48-unit toolbar containing STMPCK, the star, friends, discovery and settings. Side and bottom tab placements release the full top edge to the gallery. Top tabs reserve only the navigation strip and gap. The renderer, pointer and directional focus use the same toolbar rectangles, and tile layout and scroll bounds use the compact header height. The host tab order is unchanged and the pinned standalone game source remains untouched.

- `directional_focus.go`: resolves live widget geometry, viewport reveal and per-tab focus restoration.
- `arcade_focus.go`: maps the same cursor onto embedded gallery controls and settings.
- `directional_focus_test.go`: exercises the rendered tabs, scroll reveal, edit ownership and gallery handoff.

- `action_screen.go`: Fullscreen search, clarification, local spoken prompts and input focus. Performance commands use the worker and cluster, file name or recording revision. Older attached services get independent page-scoped choices. Keep the visible ID suffix on wrapped labels. Builds the Cluster option buttons and rechecks the exact option before dispatch, including after the stack reuses a cancelled review slot.

- `action_catalog.go`: Enumerates current navigation targets and revalidates the stable address before activation.

- `game_setup_test.go`: Exercises all game entries, fresh setup and saved-session recovery through voice and pointer controls.
- `action_catalog_test.go`: Tests tab coverage, project and thread identity, stale choices, dictation ownership and responsive action browsing.

- `ptt_lock.go`: Shared double-tap timing, capture ownership, lock and single submission for canvas and native dictation.

- `action_dialog.go`: Centers the scrollable voice chooser, reserves its PTT space, and dismisses an outside click or tap on the dimmed page.

- `lan.go`: connects Cluster's Add New Device detail to interface-scoped discovery. Linux users select an adapter and Android uses the active Wi-Fi network. Candidates and pending trust questions expire when their announcement is withdrawn or replaced. Manual endpoints are independent. TestDiscoverySessionReplacement and TestMobileDiscovery check stale actions and identity changes on the same interface.

- `cluster_pages.go`: Renders the gear and cluster detail navigation. TestClusterRecoveryConfirmation verifies that a deferred submission still belongs to the open form after navigation or permission changes.
- `cluster_pages_test.go`: Verifies settings navigation and Back on wide and narrow layouts. TestClusterRoleWithdrawal renders a demotion while a policy, remote network or download confirmation is open. It checks stale command rejection, detached replies and reentry at 390 and 1280 pixels. TestDiscoveryDeviceBack checks the selected host, search, list and single browser shutdown. TestClusterConnectionStates checks inference freshness and both workload capabilities independently of successful transport.
- `cluster_review_test.go`: TestDeviceReviewLifetime checks same-name request paths, expiration, late polls and reader changes during clarification. TestClusterReviewReplacement renders inert worker removal reviews, cancels and reopens them and checks that only the current confirmation reaches its recorder. TestDeviceNameReviewWithdrawal checks the notice and draft for a local save before publication, Save position and delayed input after demotion on both name forms. Run with the HUD tests. No worker or real policy command is involved.
- `device_directory.go`: projects synchronized GUI peers above workers, resolves device pool menus against the worker that owns the policy and lists assigned devices on routing pages. On service updates it dismisses stale worker pages and forms after a role, identity or membership change. The owner still decides requests already sent.

- `pool_tabs.go`: renders Devices, Tasks and Authorized users below the pool heading. It keeps filters and sort direction on the navigation frame. Task and device details use the existing detail stack and authorization paths. Discovery compares advertised hostnames with the saved worker and personal-device directory before offering navigation, pairing or claiming.

- `new_project.go`: Builds the host-first New Project form and runs local checkout setup with progress, registration refresh and workspace selection. Confirmed workers can clone from GitHub. Other remote setup methods and the unpublished starter remain previews.

- `form_labels.go`: Project form headings and field labels use the bold face. Descriptions use the italic face. Inline inputs and native prompts share a wrapping, right-aligned label column with a four-unit gap before the field. Device search uses a single-line editor sized to the selected font.

- `new_project_test.go`: Checks search entry focus, one-match selection, source and template traversal, and the native search control on the shared HUD navigation path. TestProjectSetupOwners checks duplicate device names, selected worker identity, permission changes, stale actions and clone retry continuity at both widths.

- `provider_jobs.go`: Polls host setup jobs, presents device codes, and selects registered remote checkouts.

- `workspace_terminal.go`: Routes terminal lifecycle, controller handoff and bounded input via workspace operations. Failed reads display recovery guidance outside the copyable transcript. TestWorkspaceTerminalFailure checks draft retention and fresh output after retry.

- `workspace_tasks.go`: Presents project tasks, artifacts and local chat in the workspace detail pane. acknowledgePost consumes only the submitted text and matching attachment after a successful agent-post or post. TestProjectDraftDuringPost in chat_context_picker_test.go simulates a timeout and a later reply with and without new edits. Only verified local run details offer deletion. The review action focuses the button without approving deletion. TestTaskOutputControls covers the two layouts and stale requests.

In workspace_tasks.go, taskMetadata wraps only oversized words before laying out task labels, completion reports and details. This preserves short byte counts and encodings. Verified output uses recordText in layout_bounds.go to preserve literal spacing and bound unbroken records. The review in workspace_tasks.go allocates one run ID when a Task is selected. workspace.go submits that ID and the catalog revision on retry. A replacement review invalidates old requests. TestTaskRunRetry in file_document_test.go uses an inert recorder at 390 and 1280 pixels to check focus, stale controls, duplicate activation, lost replies and explicit new runs.

- `workspace_live.go`: Releases directory watches when the Projects view loses focus or changes owner.

- `project_pages.go`: Keeps one registry page per host and exposes continuations through the selector.

- `file_document.go`: Local and remote conflicts offer comparison beside Save. TestDocumentSaveFailurePlacement verifies both at narrow and wide sizes. Owns view, edit, cancel and save controls for the selected document. Errors appear once beside Save while editing. Document retry tests check message placement, owner conflicts and retry identity. Toolbar actions check the current project, path, revision and editor instance. Paste checks edit access before reading the clipboard. On an unconfirmed save, workspace.go retains the operation ID bound to this document, revision and text digest until an explicit retry, definitive answer or editor reset.
- `document_surface.go`: Renders multiline UTF-8 text, selection and caret and receives keyboard, touch and IME edits inside the workspace. A replaced file editor cannot write a draft to its successor.
- `document_exchange.go`: Exchanges text with the clipboard and imports optional Linux external working copies as scoped drafts.
- `file_document_test.go`: Verifies view-first opening, draft cancellation and undo, checkout-bound saves and external text validation. TestDocumentReviewRetry checks that failed saves and rebases restore comparison, delayed replies cannot select a different file and a fresh review preserves live edits. TestDocumentReviewDemotion checks read-only transition and withdrawal of edit controls during review at both widths. Its output recorder also verifies exactly one request for a confirmed local run without touching real artifacts.

- `global_session.go`: Anchors the global prompt, retains the in-memory draft and focuses its editor during a PTT handoff. Manual entry uses the canvas editor and its platform IME connection. Voice entry keeps the keyboard dismissed until the user taps or activates Prompt.
- `ptt_drag.go`: Captures mouse and touch before HUD or arcade input and handles the lock and global destinations.

- `inline_dictation.go`: Maintains one provisional edit at the captured selection. Cancellation during capture restores the draft. Stopping retains displayed prompt text if recognition finishes empty or is interrupted, while a nonempty final can refine the same selection.
- `multiline_field.go`: Places a persistent label above a full-width composer and connects editable forms to the shared multiline canvas editor or Android prompt.
- `inventory.go`: renders device capacity, five inference sections, Ollama model state and discovery controls. The device badge and workload selectors use the same fresh observation.

- `inventory_test.go`: renders a worker fixture on wide and phone layouts and checks fresh badges, model rows, expiry and administrator controls. Include device-review for duplicate incoming requests or device-review-choices for the command chooser. Include hardware-samples in APPARAT_INVENTORY_PNG for populated measurements, hardware-samples-last for the right edge, diagnostics for duplicate worker controls or diagnostics-records for the saved record viewer. Add narrow to check wrapping. To capture the device detail, run only TestCaptureInventoryDevice in a fresh process on a display for each image. Its game loop shuts down Ebiten, so later tests in that process cannot create images. Use the exact test filter `-run ^TestCaptureInventoryDevice$` with `-count=1` and set APPARAT_INVENTORY_PNG to a writable PNG path. Include “narrow” in its name for the phone layout. Use hardware-stale in the capture filename to show a retrying report. TestClusterStatusCards checks newer saved and observed lifetime counters, including a reported zero.

- `planning.go`: owns planning drafts, stable submission IDs, session navigation and the HUD projection of replicated history.
- `planning_view.go`: renders the responsive planning conversation, scrollable history, title editor and rotating Apparat wait indicator.
- `planning_test.go`: verifies toolbar spacing and session behavior at two widths. Set APPARAT_PLANNING_PNG for the optional screenshot fixture, using “phone” in its filename for the narrow layout.

- `model_picker.go`: Drives one asynchronous, scope-addressed model picker on the HUD thread.

Project conversation pages share the global chat bubble and gear renderer. The workspace owns navigation, model selection, run attachments, title edits and pending state. Repo sessions can be refreshed from the owner. Capture narrow and wide examples with the planning screenshot fixture using a filename containing `project-chat`.

- `planning_sync.go`: The session in planning.go retains a failed prompt’s turn ID while its text and parent stay unchanged. Match the returned ID and input before clearing the submitted draft. TestPlanningLostConfirmation in session_history_test.go checks attached history refresh, edited drafts and retry at 390 and 1280 pixels. Saves private planning commands and merges worker session revisions while keeping the active draft.

- `cluster_hardware.go`: Builds the leading Cluster Status hardware scorecard and responsive metric grid. Totals include last known capacity. Mark saved, stale or retrying contributions while keeping devices with no measurements in a separate count. Devices and hardware share the same per-device reports.

- `chat_details.go`: implements selected and hovered bubble actions, exact-source clipboard copy and per-step metric tables for global and project conversations. Each chat scope holds its own measurements and scroll position while Message information is open. On Back the next transcript resolves the original message ID and restores the row, including directional focus on its information button. Further redraws preserve the returned message ID until the row disappears, the user changes or dismisses the selection, or the user toggles progress. TestMessageInformationWidth constrains both empty explanations and metric cells to the desktop planning column, including the minimum divider setting. Missing provider counters are omitted. Prefill throughput excludes cached prompt tokens when Ollama supplies that count.

- `chat_preview.go`: Follows only the open global or project chat and updates preview text above its progress gear.

- `markdown.go`: maps parsed CommonMark and GitHub Flavored Markdown into headings, paragraphs, lists, quotes, tables and styled text. Links are display-only, image references use alt text and raw HTML is suppressed by the parser.
- `markdown_layout.go`: measures styled runs against the bubble width and paints completed messages and streaming previews with the same native layout.
- `markdown_test.go`: verifies visible layout semantics, wrapping and literal code on phone and desktop surfaces. Run `make test-gui-deps` for the native tests, the pinned parser’s CommonMark specification corpus and its GFM extension tests.

- `chat_terminal.go`: Keeps terminal selection, input and asynchronous screen requests separate for each active agent chat. The Chat, Split and Terminal controls select which content appears under the chat toolbar. Terminal input is sent by the user to the workspace owner. Linux hosting uses the workspace PTY prerequisites.
- `chat_terminal_approval.go`: Presents per-chat permissions and a persistent purple command approval panel immediately above the composer. The buttons recheck the chat, target and request after refresh. Reads, decisions and completion receipts update the associated turn.
- `chat_terminal_layout.go`: Lays out the resizable chat split with independent mouse and touch ownership and restores the permissions page's parent.

- `chat_terminal_surface.go`: Renders the live terminal grid and forwards focused keyboard, paste and input-method events to the selected session. When a Project sandbox start fails without a recognized denial, cancellation or interrupted transport, requestTerminalView uses the remaining request time for one read of the same chat’s terminal list. Only a successful, nonempty availability report can replace the error. It never retries the start or selects another terminal.
- `chat_terminal_recovery_test.go`: Exercises temporary route errors and bounded screen recovery with an inert terminal recorder in both chat scopes. Run TestTerminalRouteRecovery with the rendered GUI tests.

- `clipboard.go`: routes focused field shortcuts, validates clipboard text and reports failed transfers without exposing its contents. The pinned widget keeps its selection coordinates private. The adapter reads those two rune indexes and writes through the validated public text setter.
- `clipboard_desktop.go`: retries system clipboard transfers on Windows and macOS when the native call returns no data.
- `clipboard_android.go`: handles an unavailable Android bridge. The foreground Activity supplies native text clipboard operations.
- `bubble_selection.go`: arbitrates mouse drag, stationary touch hold and swipe-to-scroll in completed chat messages. Tap Copy selection after a long press or use Ctrl+C.
- `markdown_selection.go`: maps rendered positions to UTF-8 offsets and highlights ranges. Wrapping does not insert line breaks in copied text.
- `clipboard_test.go`: verifies field edits, selection boundaries, failure recovery and Markdown copying. TestDocumentControlLifetime uses a synthetic clipboard and verifies the active toolbar at two widths, delayed events, reopening and write withdrawal.

- `terminal_output.go`: Displays literal screen and history text, freezes the selected revision during updates and routes explicitly activated clipboard operations to the current terminal. The shared gesture owner handles drag, long press and scrolling. Copy uses displayed UTF-8 ranges and live paste enters the existing session queue.
- `terminal_output_test.go`: Checks selection freeze, exact text, shortcut ownership, session changes, rendered clipboard controls and the live input queue.

- `clipboard_linux.go`: Uses wl-clipboard when available and the bundled GTK helper for the desktop session. Copy helpers serve the selection until replaced.
- `clipboard_linux.py`: Negotiates clipboard text targets, acquires a focused Wayland window when needed, and signals empty, unsupported, and undelivered selections separately.

- `model_labels.go`: formats global model versions for the picker and action directory. Hosts remain available in cluster inventory.

- `model_labels_test.go`: Verifies narrow and wide global model controls, voice paths, and same-name versions. TestModelPendingWithdrawal checks late replies after a role, worker or cluster change.

- `read_status.go`: Renders the Apparat gear during a project or session read and explains empty results, incomplete host coverage, access failures and retry behavior. Schedules read-only Projects retries with a one-minute maximum delay while the list is active.
- `read_status_test.go`: Checks read outcomes and gear visibility at phone and desktop widths. TestProjectCatalogRecovery covers retry timing, edit protection and successful recovery.

- `planning_checklist.go`: Groups per-turn milestones in a labeled Current Request Status box with the shared spinning gear, a green check, outlined square, or red cross. Successful turns expose a Show progress action.
- `planning_progress.go`: Derives active-voice rows from the durable turn, worker observations and current preview. A retry keeps an active row. A stop removes future work.
- `planning_progress_test.go`: Checks receipt versus admission, model and tool waits, failure, completion and the progress toggle.

- `session_history_test.go`: checks the local update timestamp format and recovery notes across model steps.
- `session_history_row.go`: places last-turn status to the left of the session button, reserves one em below its timestamp and refreshes the regular-weight local timestamp and relative age below it.
- `session_name_settings.go`: shows the model selector and automatic download preference.

- `chat_transcript_controls.go`: overlays Jump to bottom on a scrolled chat, presents literal tool requests in a green monospace block with the saved takeaway below the arguments and places the rectangular Send button beside the global and project chat inputs.

- `chat_terminal_decision.go`: Renders the approval buttons and right-aligned terminal decision cards. A session-local pending decision tracks delivery independently of screen refreshes. The transcript step supplies the acknowledged decision when the session is reopened.

- `chat_fork.go`: Submits Fork here from an assistant bubble, retains its destination ID across delivery failures, and opens the new conversation when its owner acknowledges creation.

- `chat_knowledge.go`: snapshots available HUD action paths for a private global turn and anonymous action kinds for a shared project turn.

- `planning_desktop.go`: desktop global chat columns, proportional widths and resize bounds.
- `tool_fork_card.go`: shows child answers, verified source excerpts, parent grades and expandable private result/attempt details.

- `chat_context_meter.go`: shows Context until a response reports usage, then displays that measurement alongside the draft estimate and reply reserve. Its details and overflow dialog fill the conversation column.
- `chat_composer_control.go`: binds Send, Stop and Steer to the active turn, preserves drafts when delivery fails and refreshes the owner transcript after acknowledgement.
- `chat_thinking.go`: opens the column-scoped thinking picker for global and project chat and captures the selected model's setting at submission.

- `worker_benchmarks.go`: Displays responsive device and performance tables using authenticated executor measurements.

- `context_breakdown.go`: Expanded context meter with a labeled token breakdown inside the chat column.
- `thinking_settings.go`: Shared system thinking choices, settings navigation and standalone fallback.

- `scrollbar.go`: Draws overflow tracks from each vertical viewport's current content bounds and captures thumb drags in a separate gutter. Terminal history uses the ordinary pane path. The live PTY renders its host-sized screen and owns its keyboard. The scrollbar regression in `vertical_scroll_test.go` exercises touch dragging, track paging, and overflow visibility at narrow and wide sizes.

Chat terminal scroll panes restore their position and active drag on HUD refresh. The viewport belongs to the displayed host, session and page, including the history cursor. Opening a different page starts it at the top. The interactive PTY uses its own live screen.

- `lan_claim.go`: Presents the discovered worker’s fingerprint, decisions and connection result inline. Back cancels pending reviews. Manual command targets depend on the trimmed endpoint. Each decision also carries the probe sequence so that two identical questions stay distinct. The worker connection uses the verified pin. Rendered claim tests exercise decisions and cancellation.
- `lan_claim_test.go`: TestClaimAddressLifetime checks that editing a manual endpoint or reopening identical trust text expires old command choices at both widths. It uses a synthetic host and performs no enrollment.

- `chat_context_picker.go`: Shows supported context limits and saves chat overrides or scoped defaults.
- `chat_context_picker_test.go`: Exercises scope selection, inheritance and bounded rendered context dialogs at phone and desktop widths.
- `network_interfaces.go`: Renders a full network page at first setup and from local and worker settings. Back discards edits. Save checks the revision. Settings and command search share a single pending personal diagnostic review. Failed requests allow retry.
- `pull_refresh.go`: Captures top-edge drags on remote lists and shares read handlers with Refresh buttons. Test short lists, reversals and excluded conversation panes.
- `model_matrix.go`: Renders Models by Host and confirmation routes from fresh worker reports. The control and command address capture the attempt and request digest. TestModelProgressRecovery checks narrow and wide layouts, stale cancellation and download confirmations.
- `model_matrix_test.go`: Checks matching host names, stale source and setup data, and unsupported types in narrow and wide GUI fixtures. Run TestMatrixIdentity and TestMatrixAccessLoss with the GUI test target.
- `pull_refresh_test.go`: Exercises gesture exclusions, network modal and model verification display on two layouts.

One selection per interface enables incoming connections and authenticated Apparat transit when saved. Keep only the networks you intend to use. Clearing all networks selects client-only operation. Upgrading preserves existing grants until an explicit save. Run discovery_test.py to check stale writes.
- `cluster_tables.go`: Preserves cell borders and column widths on narrow screens. Horizontal drags and arrow controls move columns. Verify vertical scrolling, focus recovery and touch release in the rendered Cluster views.

TestSlideLockSurvivesReleaseUntilDraggedHome holds the pointer on the overlapping boundary before overshooting Lock. Use absolute press coordinates for return motion. TestDisabledPoolModelLabel checks the global model picker warning for a version with no enabled worker.
- `attached_linux_test.go`: Linux GUI build contract for personal client method coverage including optional directory, catalog and history readers. TestDisplayOnlyCapabilities checks each exported method on the display and enrollment clients against their separate allowlists. TestDiagnosticReviewSettings exercises focus, activation, retry and stale command selection at two widths.

The narrow Cluster and Projects lists and Cluster detail panes include trailing space for the floating microphone. Scroll the last row clear before selecting its rightmost control. TestMatrixClearance draws both top and bottom placements. Keep fixed action toolbars and chat anchoring independent of list clearance.

TestRecommendedMatrix exercises recommended tags, Copy and Download confirmation, progress and attempt-specific cancellation at the grid boundary.
- `model_actions.go`: Sends direct peer and cancellation requests asynchronously. The current cluster, worker and tag own the pending state. Offline reports and permission changes take precedence. Test stale actions and repeated clicks in the matrix fixture.

chat_speech.go binds the Android message player to the selected bubble, retains its ID across rebuilds, and clears it on platform completion, removal or PTT. chat_speech_test.go checks the shared controls with a fake host at phone and desktop widths. Run TestChatSpeech with the GUI tests. Missing hosts omit playback.
- `chat_speech.go`: Message speech actions and completion.
- `chat_speech_test.go`: TestProjectBubbleControls verifies project copy, speech during a pending job, return focus, draft retention and stale commands after a thread change. TestChatSpeech covers replacement, completion and removal in global chat. Use the gui tag and a virtual display. The clipboard and audio callbacks are simulated.

`workspace_live.go` prioritizes explicit withdrawal over queued updates. `projects.go` drops an outstanding reply and `workspace.go` resumes watching after a successful reload. Run `TestVisibleWorkspaceWithdrawal` in `workspace_layout_test.go` under Xvfb to check narrow and wide views.
- `device_alerts.go`: renders incoming requests on Cluster with a tab badge and explicit decisions. Stale actions cannot approve a replacement request. Reader changes discard the old inbox and its outstanding reads. A choice list containing a withdrawn request closes to avoid renumbering spoken choices.
- `device_alerts_test.go`: renders narrow and wide Cluster requests, checks all three choices and stale navigation. TestPerformanceCommandTargets rejects replaced workers and export files. TestTextBenchmarkLifetimeAndModelRows separates lifetime usage from reported rates. TestClusterHardwareFreshness also covers retry, missing and historical capacity at both widths.

In compact project conversations, workspace_layout.go places navigation and bubbles in one scrolling viewport. At short heights it also scrolls the options from chat_terminal_layout.go and reserves a fixed PTT slot beside the composer. The existing button callbacks and action addresses are shared with the regular layout. TestProjectChatViewport in workspace_layout_test.go exercises focus, draft retention and non-overlap at phone and desktop sizes. For an isolated screenshot run that test alone under Xvfb with APPARAT_PROJECT_CHAT_PNG set to a writable PNG path and APPARAT_PROJECT_CHAT_HEIGHT set to 462, 844 or 900. A focused rerun with screenshots disabled checks the complete resize sequence.

TestClusterConnectionStates renders Cluster Status at 390 and 1280 pixels. It checks last authenticated path and age separately from inference compatibility, synchronization, retry and access denial. Guidance is deduplicated and clears when the observation recovers.

In chat_terminal_approval.go the decision callback and chat_terminal_layout.go action provider share the same check against the displayed wait, live permission, shell and host. A pending decision, changed request or transition to the denial editor disables stale actions. TestTerminalRuleScope checks both layouts and scopes. chat_terminal_decision.go checks controller and shell identity before applying saved exact commands. The host independently verifies the rule. Compare the pane environment in both scopes and copy global ChatBindings and TerminalHost when rendering. Even if the host and command stay unchanged, switching a checkout or remote terminal requires a fresh review. TestTerminalPermissionRefresh in terminal_output_test.go uses a recording store at both widths in both scopes. No shell command runs.
- `chat_terminal_focus_test.go`: Exercises both scopes at two widths through the shared directional route with inert terminal input. Check the draft, touch target and focus after the permission overlay closes. TestProjectTerminalViewport checks terminal height, focus reveal, draft retention and PTT clearance in both project terminal views. For an isolated capture set APPARAT_PROJECT_TERMINAL_PNG to a writable PNG path, APPARAT_PROJECT_TERMINAL_VIEW to terminal or split and APPARAT_PROJECT_TERMINAL_HEIGHT to 796, 462, 520, 844 or 900. Run the test alone under Xvfb.

TestWithdrawnProjectCatalog checks a stale catalog arriving after Files access ends. workspace_live.go invalidates the affected command addresses and schedules a new read. projects.go discards a late registration list, and pull_refresh.go closes the detail page if the fresh list omits that project. TestVisibleWorkspaceWithdrawal covers terminal-only loss. Run both under the rendered navigation suite.

TestDiscoverySelectorRoutes verifies the first Cluster Devices action through five input routes at two widths. TestNetworkSelectionRecovery uses a synthetic Linux owner to verify draft discard, inbound-only grants, pending controls, hiding stale profiles after failed saves and reloads and explicit client-only submission. Both use the GUI race test harness and make no real membership or network changes.

live_services.go displays the last approved sign-in time and relay count beside Last contact in the Devices table. TestClusterConnectionStates covers missing samples and access changes. Set APPARAT_INVENTORY_PNG to a temporary path ending in hardware-sign-in-narrow.png or hardware-sign-in-wide.png for TestCaptureInventoryDevice to show the scrolled columns with synthetic values.

TestDeviceColumnsNavigation in directional_focus_test.go follows the arrow focus route, alternates keyboard and controller activation until both sign-in and both lifetime usage columns are visible, then checks synthetic horizontal and vertical drag ownership and refresh at both widths.

services.go checks the directory owner before and after a refresh. On a lock or reader change it drops worker, peer and personal labels from that response. A failed read may retain rows only for the same identified user and local device. live_services.go shows the reason on Cluster Status and the Cluster Devices heading. TestDirectoryReadBoundary in services_test.go covers withdrawal, recovery and retained results. TestClusterDirectoryGuidance in device_alerts_test.go renders both layouts. TestAttachedDisplayCatalog in desktop_updates_test.go verifies that a display-only client explains how to access the directory.

TestChatTerminalHandoff uses synthetic input and a recording clipboard in both chat scopes at 390 and 1280 pixels. A host or environment change invalidates the old surface and clipboard action address, even for an unchanged terminal ID. chat_terminal_surface.go checks the current input target and chat_terminal.go discards mismatched bytes before dispatch. Recheck TestTerminalOutputClipboard for split view, copy, paste, interrupt, history and session changes.

On a failed live screen, input or resize, failedRequest retires the input surface for that session. Reopen from Terminal sessions to recover fresh state. TestChatTerminalHandoff checks that neither a retained callback nor buffered text survives the failed request and that a fresh paste succeeds after recovery.

- `project_removal_test.go`: Exercises TestRegistrationRemoval at narrow and wide widths with a recording project store. Checks navigation, command focus, stale widgets and duplicate activation without touching a checkout.
- `project_removal.go`: Resolves the selected local registration and resets its review on navigation, editing and catalog replacement. Review project removal only focuses the current control. TestRegistrationRemoval verifies that the original click cannot confirm a later deletion.

In compact Project Chat, workspace_layout.go bounds the project toolbar and wraps the displayed host and project name. chat_terminal_layout.go gives the live toolbar an independent scroll position. chat_terminal.go stacks controls when a split column cannot fit a full row. Both use the shared scroll and focus path. The terminal retains live input and the fixed composer owns its draft. Check the controls after a host change, keyboard resize and a return to Chat. A truncated terminal or a hidden focused button fails TestProjectTerminalViewport.

Device reports and Text Generation usage omit paused, denied and incompatible workers. Read access survives loss of the admin role. The port control and command additionally require an administrator on remote workers. TestProviderControlWithdrawal checks cached measurements, stale command invocation, editor dismissal and recovery on both layouts. TestInterruptedWorkerPresentation separately preserves last contact during a transient outage.

ServiceProjection.deviceNames builds one set of display labels per Cluster render from the local device, personal peers, rosters and worker registrations. Only colliding names need fingerprint suffixes. Names never deduplicate provider usage. TestDistinctDeviceReports verifies separate reports, path resolution and updates. For TestCaptureInventoryDevice include same-name in APPARAT_INVENTORY_PNG for the device list, choices for voice clarification and narrow for phone width. Use synthetic identities only.

- `participation_test.go`: Uses a recording ClusterPage source to distinguish command navigation from signed worker participation edits. TestParticipationNavigation exercises stale Pause, Resume and Cancel resume choices, role changes, and explicit submission at two widths without accessing the network. TestPolicyChooserTargets checks matching administrator destinations and long identifiers on narrow and wide displays.

TestClusterConnectionStates checks that live_services.go reports Pause pending while inventory.go shows the unconfirmed choice. A locally saved pause alone cannot establish remote service state.

TestPoolCommandDirection checks the pool enrollment command at 390 and 1280 pixels. The address includes the original eligibility state so a command for a previous direction expires when the row changes.

TestPoolOrderingNavigation checks the existing cluster-page action for Synchronization, including Back and stale selection. In pool_tabs.go each Chat Pool model caption wraps independently so the two defaults remain distinguishable on a narrow display.

TestPoolOverviewWithdrawal checks device_directory.go for loss of one worker or pool while a combined page loads. TestPoolTaskAddresses checks matching task IDs across queue types and same-name hosts in pool_tabs.go. TestPoolIdentifierBounds checks that layout_bounds.go preserves source data and bounds long digests and device keys in the synchronization, hash and inference views.

- `terminal_controls_test.go`: Exercises TestTerminalControlTarget on both chat layouts. Synthetic controls must not send a delayed interrupt or another operation to a different terminal. The recorder requires no shell or live cluster.

Terminal tasks in terminal_output.go and workspace_terminal.go supply buttons and command directory entries from the same target. Compare the current pane and shell before dispatch and check the page cursor for retained output. The standalone workspace binds confirmation to the project and run. The chat queue checks the shell again after a screen poll. TestTerminalControlTarget and TestWorkspaceTerminalTarget use inert recorders at 390 and 1280 pixels. TestProjectTerminalClipboardViews checks detached clipboard callbacks and TestTerminalHitTestPreservesRows in terminal_controls_test.go checks literal selection offsets.

TestCachedModelReports in model_matrix_test.go checks Worker performance, text benchmark details, active model names and independent speed cells at 390 and 1280 pixels. model_matrix.go and worker_benchmarks.go require a fresh provider report before showing model measurements. Historical receipts, hardware freshness and last observed transfer progress remain separate. TestDeniedDirectoryProjection in services_test.go checks that a denial hides cached fields without removing a saved registration. A simultaneous peer read failure preserves the prior peer list for that reader and shows a retry notice.

TestMatrixSetupRetry checks stable Copy and Download IDs in model_matrix.go at narrow and wide widths. A new source or newly observed destination attempt changes the ID. Cancel continues to target the displayed attempt.

TestProjectOwnerChoices in read_status_test.go exercises identical project names with colliding worker labels and fingerprint prefixes. It verifies ambiguous command choices, separate paging controls and invalidation of a stale Files selection on narrow and wide displays.

TestDisconnectedTransferOutcome checks that model_matrix.go shows historical interruption and cancellation during retry or disconnection, without offering actions or cached readiness. Denial still clears the displayed report.

TestRunAttachmentSelection checks deferred selection against thread, current page and access at two widths. TestRunAttachmentComposer checks the narrow header and ordinary composer, command discovery, stale activation, explicit Send, transient loss and denied access. Attachment labels use the same lifetime as the selection. A denial discards pending chat reads before they can restore old owner rows.

Task catalogs, run history and the project attachment picker keep a microphone diameter clear on the right. TestRunAttachmentComposer checks the selectable edge against the floating microphone at keyboard, phone and desktop heights.

Agent-mode PTT transfers capture into the planning editor. The canvas polls the same speech session after an Android handoff. Finishing the capture commits only the editor change. The existing composer action independently resolves Send or Steer against the current session and pending turn. TestPlanningVoiceStagesOnly uses a synthetic final speech result with a ready model at 390 and 1280 pixels. Require no post or chat control until the user clicks, then require precisely the intended operation.

workspace_screens.go routes the Chat button and its workspace catalog entry back to a nonempty composer for the selected checkout. TestWorkspaceChatReturn distinguishes an unposted draft from a saved thread and checks explicit New conversation. Projects terminal isolation is covered by TestWorkspaceTerminalIsolation and TestVisibleWorkspaceWithdrawal. workspace_terminal.go builds each shell request from the checkout, action, session and any required input or cursor. workspace.go routes these requests before assembling editor and conversation fields. Each action consumes its argument once. A successful send clears a matching shell draft. Denied reads and live withdrawal release the terminal view and draft. Denied writes leave the session available for a fresh read. Use an inert recorder to inspect field presence without logging any contents.

Chat terminal headings, notices and state labels use terminalPaneWidth in workspace_layout.go. The desktop planning terminal occupies its own third column. Compact splits deduct the transcript and divider before wrapping. A narrow toolbar scrolls independently of live input. chatPaneWidth in markdown_layout.go supplies the transcript width to read_status.go and the bubble layout. TestChatTerminalLabelBounds checks both scopes at 360, 390 and 1280 pixels and follows focus through compact toolbars. TestNativeTerminalWithdrawal checks that projects.go discards a queued native field completion when a live withdrawal has invalidated the pending reply. Accept and cancel are separate controls. No real terminal receives those test drafts.

- `workspace_drafts.go`: Keeps unsent message text and selection in the current workspace panel by thread ID and conversation type. A new display or replaced workspace starts empty. Unposted drafts appear only in the open project's available history and action list. No message content enters the title. Recheck the project and draft at activation, omit duplicates after owner confirmation and clear protected run metadata on denial. A personal identity change clears the cache. document_surface.go and multiline_field.go check the active composer before reusing the editor or accepting late input. TestProjectDraftLock, TestProjectDraftHistory and TestUnpostedProjectDrafts in chat_context_picker_test.go use an isolated recorder and rendered phone and desktop layouts. Verify no request on resume and no action after leaving history.

- `workspace_history_test.go`: Delays UI selections across history page changes, failed reads and project withdrawal. Run TestProjectHistorySelection under Xvfb to detect an unintended owner request or navigation. It uses synthetic owner rows.

Project history buttons in workspace_tasks.go recheck project availability and session or cursor through workspace_drafts.go. The title editor checks its target before applying text or saving. The workspace action targets include the session or page cursor in action_catalog.go. TestProjectTitleSelection exercises both valid and stale commands. A failed history read cannot restore actions from the project summary.

planning.go retains detached, nonempty first prompts in planningUI.unsent. planning_view.go shows them by time and ID suffix and rechecks the selected row. Local draft actions resolve by ID. A first submission promotes the draft once. Changing the planning reader resets the entire display state. TestPlanningUnsentHistory in session_history_test.go checks both display widths with an inert outbox, refresh, delayed editor input and lock. No draft is shared between displays.

- `workspace_review.go`: Shares checkout review controls between workspace_screens.go and action_catalog.go. Navigation focuses the matching operation. The first activation displays confirmation. Only that new button can act on the selected project, path, revision and branch. A stale page or withdrawn project prevents dispatch. file_document.go separately guards the editor and pending discard. TestWorkspaceConfirmationTarget and TestDocumentCancelConfirmation in workspace_history_test.go use synthetic owners and an inert request recorder to check repeated clicks and target changes.

workspace_review.go also parses the current local history and branch lists for workspace_screens.go and the action directory. An eight-character prefix is presentation only. Duplicate prefixes expand to full commit IDs. Match the selected project, page and complete row again on activation, then request commit-detail by full ID or open branch review. TestWorkspaceGitSelection in workspace_history_test.go checks collisions, notice rows, stale activation and the branch confirmation boundary at both widths.

- `model_picker_target_test.go`: Holds model controls across selection changes, cancellation, role withdrawal and default revisions. TestModelPickerTarget uses a private write recorder in both chat scopes at compact and desktop widths. A stale write or a missing valid save fails the test.

- `chat_permission_target_test.go`: TestPermissionTarget holds a permission choice across a terminal handoff, modal dismissal and pending read. Both chat scopes use an inert terminal store. A request for a replacement terminal fails the test. TestChatSandboxReport and TestChatSandboxReportScope check the first failure at 390 and 1280 pixels, the scope of the extra read and preservation of errors when a diagnostic fails.

model_labels.go and model_picker.go share the displayed selection for delayed Save actions. A scope default also binds the reviewed default. A retry after changing scope or the expected default gets a separate operation. chat_context_picker.go checks the model, default and latest window limit. chat_thinking.go checks the current model version and fresh levels. TestContextTarget and TestThinkingTarget simulate withdrawn options in both scopes.

chat_terminal_approval.go ties a choice to its open permission review. chat_terminal_layout.go releases that review on dismissal. chat_terminal.go checks the chat, terminal, host, environment, prior permission and Global ownership again after a pending read. Reopen Chat permissions after a change.

master_detail.go stretches the local Comrades preview composer within the detail card. TestComradesPreviewBounds in selector_panel_test.go checks every current entry at 390 and 1280 pixels for a usable field and a separate Send button. TestSettingsContentIncludesAllSections also checks the development checkout requirement in Diagnostics.

After a temporary terminal outage, chat_terminal_surface.go delays up to four screen reads. The delay doubles from one to eight seconds. A screen selection can write a device preference, so only ordinary reads are eligible. Denial and retry exhaustion require explicit recovery. Verify with TestTerminalRouteRecovery, including changed shell, host, lost acknowledgement and late input. TestProjectDisappearsDuringChat in project_removal_test.go checks that replaceProjects in pull_refresh.go follows IDs after reorder and restores the list after disappearance. It leaves explicit withdrawal handling and draft storage separate. Direct and attached clients use the same domain classification. An unknown private failure stops recovery.

- `task_digest_test.go`: TestProjectTaskHeading checks the two-line workspace address and compact fallback in chat_terminal_layout.go. TestProjectTaskDigestBounds measures review, completion, output and metadata labels across phone and desktop widths and checks that the selected run and source text stay intact.

In model_matrix.go the same inventory decision determines which attempt and controls may appear. model_labels.go resolves the recorded source against visible workers in the same cluster, separately from the next Copy candidate. TestMatrixAttemptDetails checks withdrawn access, mismatched digests, invalid counts and a busy destination with a previous cancellation. Run TestCaptureMatrixAttempt alone with APPARAT_ATTEMPT_PNG pointing to a writable PNG path to inspect synthetic progress. Include narrow in the filename for 390 × 844. Otherwise the capture uses 1280 × 800.

Short Global conversations use planning.go and planning_view.go to remember the session toolbar and current review separately. ui_builder.go omits the extra heading only on the compact conversation. workspace_layout.go shares the composer row with Project Chat. chat_terminal_layout.go bounds the shell toolbar. chat_terminal_approval.go uses chat_transcript_controls.go to keep exact command text and decisions in the same scroll area during compact Global review.

In chat_terminal_recovery_test.go run TestGlobalTerminalViewport and TestCompactCommandReview for resize, draft, target, focus and approval bounds. To inspect an actual frame, run one test per process with APPARAT_GLOBAL_TERMINAL_PNG and APPARAT_GLOBAL_TERMINAL_VIEW set to terminal or split, or with APPARAT_GLOBAL_REVIEW_PNG for the focused decision. Use a writable PNG path and the gated GUI test environment. These captures use inert shells.

On Android a landscape keyboard can leave only 102 logical pixels. A terminal IME anchor below that area can leave the display black. chat_terminal_surface.go anchors at the top on resizing hosts and follows the caret when the five-row minimum exceeds the view. bubble_selection.go accounts for the same offset when selecting text. ui_builder.go calls fitChatKeyboard in workspace_layout.go after resolving the current chat controls. Below 280 logical pixels in landscape it retains the focused editor, its controls and PTT. Dismissing the keyboard restores the ordinary layout.

Run TestLandscapeChatKeyboard in chat_terminal_recovery_test.go with the gated GUI tests. To capture a synthetic keyboard-height frame set APPARAT_IME_PNG to a writable PNG path, APPARAT_IME_SCOPE to p for Project or empty for Global and APPARAT_IME_SHELL to true for shell or false for draft. Run once per image. On Android rotate with a draft and a separate pending shell line, focus each editor and hide the keyboard. Check the visible last row, isolated clipboard target, unchanged draft and restored tabs.

- `document_retry_test.go`: Checks an explicit retry after a lost attached save response at two widths. TestDocumentSaveRetry verifies same-edit operation identity, independent documents, changed text and revision, rebase, cancellation and definitive rejection with an inert store.

Split chat controls use chatPaneButton in projects.go to wrap the displayed caption within the current column. chat_terminal.go uses the terminal width for session, host, history and control choices. workspace_tasks.go uses the conversation width for Refresh conversation. Focus keeps the full label and activation keeps the original target. chat_terminal_layout.go measures the themed toolbar before deciding whether context usage fits beside PTT.

Run TestChatTerminalPicker in chat_terminal_recovery_test.go to check 360, 390, 720 and 1280 pixel widths, focused choices, single activation, tab drag and adjacent controls. For one rendered frame per process set APPARAT_PICKER_PNG to a writable image path and APPARAT_PICKER_CASE to width, project and host flag separated by hyphens. Use 360--false for Global sessions, 360--true for the scrolled strip and worker picker or 390-p-false for Project sessions. Check that the file was created. Unmatched case names skip capture.
