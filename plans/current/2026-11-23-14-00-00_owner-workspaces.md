---
plan_id: 2026-11-23-14-00-00_owner-workspaces
title: Operate owner-hosted projects and capture workspace performance
summary: Deliver host-qualified project navigation, file-based performance captures, safe owner edits, live subscriptions, tasks and restricted terminals.
status: current
created_at: 2026-11-23-14-00-00
---

# Owner workspaces and performance capture

Key: `[ ]` pending task, `[x]` completed task, `[?]` needs validation, `[-]` closed task

[Phase 11C](../../ROADMAP.md#phase-11c-operate-a-workspace-on-its-owning-device) builds on Phase 9A and Phase 10. Keep local checkouts usable offline, preserve Changes and verified artifacts, and scope all remote operations by stable owner and registration ID. The chat destination operates on the selected owner under the linked chat terminal plan.

- [x] Show hostname-qualified project titles and five emoji destinations, including explicit availability. Exercise keyboard, controller and narrow layouts.
- [x] Measure bounded operations in memory. Export recent NDJSON and record capped diagnostic sessions off the request path. Provide historical inspection, Android export and correlated authorized peer capture. Exercise write failure, saturation and restart.
- [?] Serve paged directories, reads and conditional saves on the owner with operation-specific grants. Preserve private drafts and retry receipts. Exercise concurrent edits, lost acknowledgement and reconnect on Pixel and Linux.
- [x] Share one optional authenticated connection per active client/owner, replay from cursors, handle compaction, backpressure and revocation, and release idle subscriptions.
- [x] Group Apparat tasks, VS Code tasks and launch configurations. Report unsupported execution requirements and preserve verified artifacts. Page history and measure invocation and completion separately.
- [x] Qualify a restricted Linux PTY and VT emulator, screen checkpoints and chunked scrollback, explicit single-controller transfer and independent read/control permissions. Validate interactive and full-screen programs, slow consumers and restart.
- [?] Run the full canonical pipeline and record eligible platform and real-device acceptance. Use disposable working files in an authorized checkout for destructive test cases. Automated performance analysis and tuning remain deferred.

### Verification checkpoint

The race-enabled app and adapter suites passed on Linux, including the real isolated PTY, authenticated live socket, 2,100-entry directory, stale base, retry receipt, grant revocation and private capture failure tests. The current protocol recovers by snapshot on reconnect. Cross-connection event replay, wider catalog scale and hardware acceptance remain separate checks.

The first published checkpoint qualified all three host targets, including Pixel 4a installation and trashcan0 installation. A physical Pixel inspection verified the five workspace icons and identified a hostname fallback when the keys were locked. The follow-up uses the saved installation hostname. The selector pages registrations by owner, and the terminal list streams session directories. Keep acceptance on existing main checkouts. Hardware tests may use a temporary file inside an existing approved checkout.

### Physical acceptance on 0.1.75

Using the saved identity on the Pixel 4a and the existing main checkout on trashcan0, opened a temporary text file, saved a marker, and observed the editor return to Files with the untracked marker. Verified the saved contents independently on the worker. Started an isolated terminal from the Pixel and used it to read the marker back from that checkout. Removed the test file, revoked all four temporary scopes and verified the original zero-grant state. The narrow-screen heading clipped at the right edge. Previously displayed directory rows also remained visible on returning to Files after revocation. Immediate clearing of that stale display is unverified.

### Files list presentation and activation

Verify intact workspace tab icons, page-colored file rows, leading file or folder artwork, Git markers and one-activation navigation. Keep background refresh independent of foreground operations. Surface read failures above the listing and clear unavailable rows.

### Diagnose a denied workspace operation

For the owner-hosted Files, Editor, Tasks and Terminal milestone, distinguish an unavailable login, unconfirmed owner and unmatched checkout permission. Explain the failed action and the next step in the active pane. Verify that older workers remain diagnosable and that denial still clears protected content.

Verify full registered checkout access for approved cluster admins with zero explicit grants. Recheck the current role for every request, watched update and running terminal. Demoting an admin must restore the explicit grant requirements.

Correct Phase 11C file access across all registered repositories. Approved members browse and read. Current administrators save. Test legacy grant rows, demotion, blocking, live watches and read-only presentation.

Gate Phase 11C delivery on two independent owner APIs with paged registrations, signed role changes, persisted file contents and denial of all project routes to anonymous, expired and incorrectly bound sessions. Run the suite on every canonical build, including delivery retries.

### View-first workspace editor

Phase 9A and 11C require a selectable document in the Editor tab. Explicit Edit enables in-place input for writers. Save uses the existing scoped base-checked operation. Cancel restores the entry draft after confirmation. Offer an external working copy only where explicit import can safely bind its contents to the original checkout and revision.

### Phase 11C · December 19 routed verification

Pixel 4a on 0.2.11 read an approved temporary owner file over transit. The open editor retained its initial text for three seconds. Reopening showed the change and Files reflected deletion automatically. The pre-existing checkout status was preserved. TestMeshWorkspaceSaveRecovery verified isolated draft recovery, owner writes, replay, conflict and restoration. TestClusterWorkspaceRoleMatrix denied a demoted editor’s stale save and ended a blocked reader’s watch on the next change through a relay. GUI withdrawal and client restart remain open.

### December 20 · Files recovery

TestMeshWatchWorkerRestart passed under race detection after the watch began discarding failed sessions on retry. An isolated worker restarted at the same endpoint and the active subscription received a fresh snapshot and a later file event. Closing the view preserved the healthy session. Release 0.2.12 passed Pixel Projects qualification. GUI revocation and a client restart are separate outstanding cases.

### December 20 · Phase 11C and mesh Stage 0.5 visible withdrawal

Verify idle subscription withdrawal without a subsequent filesystem event. An authenticated loss of read or terminal view permission must clear protected rows or terminal output on the active surface, including a GUI attached to the local daemon. Keep ordinary session expiry, transport loss and user navigation separate. Verify rendered narrow and wide layouts, no replacement of unsaved editor content during a transport interruption and recovery across a client restart.

The idle watch stayed open after blocking a reader until the worker began periodic authorization checks. TestPinnedWorkerClaim passed twice after the fix. TestVisibleWorkspaceWithdrawal passed twice under Xvfb with race detection at 390 and 1280 pixels, covering Files, late responses, renewed access and terminal output. TestMeshWorkspaceSaveRecovery reopened the client database and restored the draft after a failed save. Physical write recovery and Phase 11C load measurements remain open.

### December 20 · Phase 11C load checks

Exercise paginated owner catalog access, changed-file detection in a large directory and simultaneous terminal subscriptions across bridge loss in disposable Linux fixtures. Measure observed times separately from the physical phone acceptance criteria.

Two Linux race runs paged 256 unique registrations in 568–572 ms. Directory status found the one modified file among 2,048 in 170–212 ms. Eight simultaneous terminal readers saw the same update after the owner issued it with both relays locked. Restoring only the backup delivered it to all eight in 579–634 ms from input. These samples include race instrumentation and loopback transport. They establish no deployment throughput or mobile latency target.

### December 20 · Authorized physical project trial

Use Phase 11C and mesh Stage 0.5 for the approved temporary project on trashcan0. The existing admin API clones private repositories and has no test checkout lifecycle. Add an owner-local workspace-access trial command for a unique private Git fixture, using the existing initialized store, membership and task controls. Accept no supplied path, target or grant. Remove only its unchanged registration and disposable tree at operator exit, disconnect or timeout. Verify isolation and cleanup before physical use. Preserve all other registrations.

WorkspaceTrial tests passed twice for cleanup and registration isolation. Physical save, project chat and shell remain pending.

On 0.2.17, the worker trial created one additional registration. Its initial marker digest matched. Enter removed the registration and generated directory. A second check confirmed the original count of one. Pixel save, chat and shell still require an unlocked client and a fresh trial.

### Pixel 4a workspace checks on 0.2.17

On separate Wi-Fi the Pixel opened a new disposable worker registration. The relay had seven established inbound connections during the save. Both the modified file and restored original matched the expected worker-side SHA-256 digests. The isolated shell printed one synthetic result and showed it once after reopening. Interrupt stopped a timed wait and returned the prompt. End session required confirmation and switched to retained output.

One Project Pool job finished with a claim and the expected synthetic answer. No pending project turns remained. Back opened history with one completed conversation. The Pixel reopened it and showed the answer after scrolling. On the narrow display, controls left only about one line visible for the transcript. Removing the registration and checkout restored the initial count of one and left no trial directory. Job history remains. This run did not interrupt a live route.

After worker cleanup the open Pixel Files view cleared the directory and reported that project access was withdrawn. The cached Projects list still included the trial on Back. Refresh removed it while retaining the original worker project.

### Phase 11C · Reading project replies after relay recovery

- [x] During the approved Stage 0.5 and 0.7 project chat test on 0.2.19 the narrow HUD reduced the conversation to one line and the keyboard pushed controls across the transcript. Meet the README fixed composer and project conversation requirements by scrolling workspace navigation with messages when space is limited. Preserve the message, Send, PTT, history, keyboard focus and the existing action handlers. Exercise narrow, keyboard-height and wide layouts, then qualify the release and check on the Pixel. Verified 0.2.20 (202) on the Pixel 4a after publication at d3808ef. An unsent project draft retained separate, visible Message, Send and PTT controls above the open keyboard. Dismissing the keyboard restored the full layout. Back returned to history and the device was left on Projects. The populated transcript check used rendered fixtures.

TestProjectChatViewport reproduced an overlapping editor at 390 × 462 before the fix. The test now passes under race detection while resizing between phone and desktop layouts. Inspected rendered 390 × 462, 390 × 844 and 1280 × 900 fixtures with an existing reply, populated context meter and draft. The small viewport keeps its latest message, composer, submit and PTT controls separate. Device acceptance remains pending.

### December 22 · Phase 11C and Stage 0.5 · Projects selector after withdrawal

- [x] On explicit Files withdrawal, recheck the Projects master list once. Discard a catalog reply already pending at withdrawal. On confirmed removal return to the list and drop stale project and workspace actions. Keep other projects available, preserve terminal-only withdrawal and avoid replaying any mutation. Render at 390 and 1280 pixels. Keep physical recheck separate.

TestWithdrawnProjectCatalog reproduced the late list on the narrow screen. A subsequent assertion caught Refresh list remaining available during the recheck. The final two rounds of 21 GUI tests under Xvfb passed. At 390 and 1280 pixels the registration and command disappeared, another registration remained, and no repeated refresh followed. TestVisibleWorkspaceWithdrawal kept terminal withdrawal distinct. Repeat on the Pixel with the owner unlocked.

### December 22 · Phase 11C · Attached save recovery

Repeat the routed offline save and conflict check through a Linux desktop client. Replace the local service and reopen its database while the edit is pending. Reject the original session before retrying with fresh consent. Verify the same draft and operation ID, an unchanged checkout before replay, conflict protection and restoration.

- [x] Verify [attached pending edits after a relay outage](../../journal/2026-12-22.md#policy-and-attached-recovery-after-0236) on isolated Linux stores. Physical registration removal and client load remain separate.

### December 22 · Phase 11C · Capture and concurrent load

Drive the existing owner read and save path from independent device sessions under concurrent load. Exercise the Performance page against a disposable authorized worker, match correlation IDs in both parts, verify the outage fallback and reopen recorded history. Check saturation, write failure and page boundaries with full-sized valid capture headers. Fix any missing records or invalid next-page state without broadening access or collecting payloads.

- [x] Check two independent clients, conflicting saves, paired capture, fallback, bounded pages and cancelled export [on disposable stores](../../journal/2026-12-22.md#concurrent-workspace-capture-and-linux-api-review). Physical device load and Android export remain open.

### December 22 · Phase 11C · Terminal screen and scrollback

Verify the restricted owner PTY with an interactive full-screen program, controller change, resizing, restart and history retrieval. Test that multi-byte UTF-8 survives both page and storage chunk boundaries and that byte cursors stay bounded. Preserve inert rendering and existing control authority.

### V03 · Routed edit bounds

Phase 10 and Stage 0.5. Test the largest allowed UTF-8 draft with JSON escaping through direct and attached display paths. Refuse one extra byte without replacing the pending operation or changing the checkout. Reopen the display and database after route loss, require fresh consent, and compare the restored draft, save, conflict and undo results.

Use the same attached daemon during a personal lock. Require the old display to lose access, deny an unapproved reconnection and restore the original draft on explicit reapproval. Distinguish lock-driven invalidation from the timed service lease.

Exercise the actual 30-minute personal display deadline without changing service timing. Use an opt-in isolated run so ordinary test invocations stay bounded. Recheck the old display, explicit consent, owner text and private draft after expiry.

- [x] [Maximum-size routed edits and lock recovery](../../journal/2026-12-22.md#v03--bounded-edits-and-personal-lock) passed direct and attached tests. The timed display lease is a separate check.

- [x] [Real display expiry during editing](../../journal/2026-12-22.md#v03--real-personal-display-expiry) retained the local draft and refused the original display after 30 minutes.

### Phase 11C · Task timing and retained results

Exercise a disposable task catalog and paged history through the shared owner API. Confirm the executor requirements for VS Code tasks and launches, unsupported Apparat actions and verified retained artifacts. Separate owner admission through durable reservation from execution through final recording. Keep end-to-end run timing, avoid duplicate execution measurements on replay and keep paths, labels, commands and results out of capture data. Verify direct owner and routed requests, failure recovery and stale approval.

- [x] Verify [task grouping, run paging and distinct timing](../../journal/2026-12-22.md#phase-11c--owner-task-timing-history-and-lost-replies) in direct and routed Linux fixtures. Keep the [PR-16 hardware checks](../../docs/ui/surface-register.md#pr-16runs--task-history-and-outputs) and physical load acceptance separate.

### Phase 11C · Shared foreground watches

Exercise the live subscription row through a routed owner with two views of one directory, another directory and a blocked reader. Verify a single upstream change per resource, bounded pending updates, scoped withdrawal, cancellation and last-reader teardown. Reconnect from the last delivered cursor, coalesce retained invalidations into the current snapshot and handle compaction or owner restart with a fresh reset. Preserve the existing worker API for older peers. Never replay writes, terminal input or historical screen contents.

[Shared watch evidence](../../journal/2026-12-22.md#phase-11c-and-stage-05--shared-workspace-watches) passed twice on isolated Linux workers. The authenticated watch replays retained invalidations as one fresh reset and falls back to the same reset after compaction. The separate cross-device load and Android export checks remain open.

[Deep directory verification](../../journal/2026-12-22.md#stage-05-and-06--process-loss-and-deep-directory-watches) covers the Phase 11C foreground reader limit, including reconnect cursors and legacy worker capacity. The physical checks remain open.

### V10 · Owner interruption after artifact creation

Use a disposable owner and a SQLite trigger to interrupt the run completion write after publishing the artifact. Exit the child without closing the database. Reopen through normal startup and verify run history, duplicate admission and artifact access, then run a new approved task with different content. Never interrupt an installed worker.

### V10 · Interrupted Git publication

Use an in-memory Git fixture for lost acknowledgements of index and branch publication. Verify a changed working file blocks stale staging, the reviewed index survives, and a duplicate commit cannot create a second entry after a lost branch acknowledgement.

[Owner task and Git write interruption](../../journal/2026-12-22.md#v10--owner-task-and-git-write-interruption) passed twice under the race detector in the isolated fixtures. Keep live host migration, scheduled tasks and physical permissions separate.

### Phase 11C and V20 · PR-16.delete

The workspace screen offers Delete output on remote runs even though the worker protocol excludes it. Check the rendered remote and local views at both widths. Keep deletion local, bind confirmation to the selected project and run and make the catalog review-only. Verify stale actions and Back without deleting user data.

[Rendered task controls](../../journal/2026-12-22.md#v20--local-output-deletion) passed at 390 and 1280 pixels. The local control binds confirmation to project and run. The remote API and its permissions are unchanged. Physical input remains open. See the later interrupted output recovery check below.

[0.2.52 qualification](../../journal/2026-12-22.md#0252-delivery-and-task-controls) includes local output review, Git acknowledgement loss and task interruption. Hardware control acceptance remains separate.

### Phase 11C and V20 · Packaged registration removal

Use the signed Linux personal display with two disposable local registrations, one unavailable. Verify removal needs confirmation, the other record survives and the registered files remain unchanged. Reopen the database after disconnect. Distinguish local removal from an owner withdrawing a remote registration while the Pixel is reading it.

0.2.56 retained confirmation after switching projects. Require a fresh review after navigation, editing or catalog replacement. Bind the rendered confirmation to the current local registration and reject deferred or repeated clicks. Provide a review-only command that focuses the button without initiating removal. Exercise both widths, action withdrawal and persistence using disposable registrations.

The [baseline and rendered checks](../../journal/2026-12-22.md#v20--registration-removal-review) reproduced and corrected stale local confirmation. Repeat against the published package and inspect both files and registration records.

[0.2.57 packaged confirmation](../../journal/2026-12-22.md#0257-delivery-and-registration-recovery) passed on missing and available local registrations. The selected row alone disappeared after confirmation. The marker survived and SQLite reopened cleanly. Verify remote withdrawal while the Pixel has the workspace open.

### December 24 · Phase 11C on the Pixel

[Owner withdrawal and export](../../journal/2026-12-24.md#live-withdrawal-and-android-export) passed on 0.2.58. The Pixel returned from Files automatically and dropped the removed worker registration. Both sides of the paired Android export had 1024 consecutive records with four shared correlation IDs. Physical multi-client load and remaining workspace operations stay open.

### Phase 11C · Repeated conflict during review

The two-display trial reproduced a stale comparison after the owner changed again. In the existing conditional save workflow, invalidate the old comparison on failed review or save, preserve edits made during comparison and require a fresh explicit review before rebasing. Check both direct and attached errors, the existing owner revision guard, narrow and wide layouts and the published app. Keep physical restart, acknowledgement loss and load acceptance separate.

[Pixel and Linux](../../journal/2026-12-24.md#physical-concurrent-edits-and-withdrawal) verified conflicting saves and explicit recovery on the live owner. [Repeated review checks](../../journal/2026-12-24.md#repeated-draft-review) cover the newly identified stale action in isolation. Repeat on the delivered build.

[0.2.60 packaged recovery](../../journal/2026-12-24.md#0260-delivery-and-packaged-conflict-recovery) passed on an attached Linux display. The [conflict checks](../../docs/ui/surface-register.md#pr-12conflict--repeated-changes-during-draft-review) distinguish the physical two-client check from the new package test. Keep repeated changes on the updated Pixel, sustained load and restart during save open.

### Phase 11C and Stage 0.5 · Role loss during comparison

Check demotion while reviewing a conflict through the existing two direct and one routed owner matrix. An unchanged file can still become read-only. Keep the private draft and its original revision, suppress save and review controls and show the role change. Require a fresh read after authority returns. Exercise both editor widths and keep production trust unchanged.

[Demotion and readmission](../../journal/2026-12-24.md#permission-changes-during-draft-review) passed in all three isolated registrations and both editor sizes. Keep the live permission boundary separate from the physical registration withdrawal test.

### December 24 · Phase 11C · Diagnostic target withdrawal

- [x] Confirm that a stale paired capture cannot follow a withdrawn grant, while relay loss preserves a local capture. Recheck the selected file, matching worker labels and replaced recordings. [Attached Linux sessions and rendered fixtures](../../journal/2026-12-24.md#stage-05-and-v21--diagnostic-targets-and-personal-sample-scope) passed. Live load remains open.

Phase 11C and Stage 0.4–0.7 · M0 / V20 PR-19. Check the live chat terminal control buttons and deferred requests while a terminal screen is pending. Bind input, resize, history, takeover and end to the displayed shell in both chat scopes. Reject stale controls after handoff and ensure navigation cannot send keys. Exercise retained output and clipboard boundaries separately from physical testing.

Phase 11A and 11C · PR-15 and PR-19. Check the separate Projects terminal for the same stale callback problem. Bind its draft sends, special keys, resize, paging and two-step control changes to the displayed project and run. Keep confirmation distinct from the first press, and exercise both screen widths with inert storage.

[Terminal handoffs](../../journal/2026-12-25.md#pr-19-terminal-handoffs) passed with inert recorders in both chat scopes and the Projects terminal. Physical handoffs remain open.

[0.2.77 delivery](../../journal/2026-12-25.md#0277-delivery) and [packaged global shell](../../journal/2026-12-25.md#packaged-linux-terminal-on-0277) passed. Both bridges reached all workers. The Pixel reached both relay ports while locked.

### Stage 0.5 and Phase 11C · Concurrent project owners

For V20 and the Projects catalog, compare two disposable owners whose saved names share a first label and whose registrations have identical names and IDs. Recheck display names in direct and attached paging, partial failure and recovery. Verify that commands and conditional saves still address the exact owner. Keep the physical two-owner check separate.

[Matching project owner labels](../../journal/2026-12-25.md#two-project-owners-with-the-same-display-name) passed on two isolated owner services, including recovery and a stale Files command. Keep physical two-owner coverage open.

### Stage 0.5 and Phase 11C · New Project owner selection

For M0 / V20 and PR-01 through PR-03, check duplicate device labels across personal and worker destinations. Verify host search, account options and clone commands at narrow and wide widths, including a change of destination or withdrawal of administrator access while setup is open. Preserve local setup and remote preview. Record device testing separately.

[New Project owner selection](../../journal/2026-12-25.md#new-project-owner-selection) passed on rendered fixtures. PR-01 now has separate list, refresh and entry records. Keep physical authorization changes, simultaneous owners and native input open.

[0.2.82 Android delivery](../../journal/2026-12-25.md#0282-delivery) verified local chooser focus and return. The [packaged Linux chooser](../../journal/2026-12-25.md#packaged-new-project-on-linux) reached the worker credential list in isolation. The Android remote case remains open.

### Phase 11C, Stage 0.1 and 0.5 · Project task review and retry

Trace Tasks through the owner reservation and artifact receipt. Exercise an uncertain run response and reopening the same task after cancellation. Keep a stable ID during retry, reject dismissed Run controls and changed definitions before admission, and preserve existing receipt lookup. Keep task review distinct from submission in the action catalog. Verify the rendered route at narrow and wide widths and use a private owner for the changed-file and interrupted response checks. Record compatibility with older peers.

[Task review and uncertain responses](../../journal/2026-12-25.md#task-review-and-uncertain-responses) covered owner admission and attached error propagation across a relay. Rendered retry, stale control and command tests passed three times. Keep legacy-owner and physical checks distinct.

PR-16.attach · [Direct and routed owner submissions](../../journal/2026-12-25.md#project-chat-run-references) passed with a seeded reference. Keep selection, withdrawal and physical recovery open.

[PR-16 attachment selection and withdrawal](../../journal/2026-12-25.md#pr-16-attachment-selection-and-withdrawal) covers the rendered picker, composer and separate routed owner rejection. Verify the complete hardware flow with a disposable project.

Phase 11C · [Packaged review, output and draft](../../journal/2026-12-25.md#packaged-task-and-composer) on 0.2.86 also exposed an overlap at keyboard height. Check wrapping and the right edge of run controls against the microphone throughout scrolling. Verify an isolated package after the correction.

[0.2.87 delivery](../../journal/2026-12-25.md#0287-delivery) and [packaged picker](../../journal/2026-12-25.md#packaged-picker-after-clearance-adjustment) verified PR-16.attach on an isolated Linux service at keyboard height. Live Android attachment and route-change evidence remain separate.

### PR-06 and PR-15 · Separate project drafts

Phase 11A and 11C, Stage 0.4–0.7. Verify that project chat drafts cannot become shell input or be lost when opening a terminal. Check that shell requests omit unrelated editor contents, previous keystrokes and conversation data. Exercise sends, refresh, denial and withdrawal with inert receivers at both widths. Keep live chat terminal paste behavior unchanged.

[Separate shell and chat drafts](../../journal/2026-12-25.md#separate-project-shell-and-chat-drafts) reproduced the input leak and verified the correction with an inert recorder. Live transition between controllers is still required.

[Chat return through the workspace tabs](../../journal/2026-12-25.md#chat-return-from-terminal) preserves draft text and selected runs on the same checkout. Keep cross-checkout and Android lifecycle checks separate.

### Phase 11C · Terminal withdrawal with a native field open

[Packaged workspace and chat shells](../../journal/2026-12-25.md#packaged-project-shells-on-0288) passed with a temporary systemd scope. For Stage 0.4–0.5 verify that denial during the native Terminal input prompt also discards its deferred completion. Test an accepted edit and a cancelled one as controls. A late field reply must never restore withdrawn input.

Phase 11C, V20 · [Native withdrawal and pane measurements](../../journal/2026-12-25.md#native-field-withdrawal-and-chat-bounds) reproduced the late input and clipping regressions and tested the fixes on a private display. [Packaged shells](../../journal/2026-12-25.md#packaged-project-shells-on-0288) verified the previous draft fix. Real Android terminal withdrawal is still open.

[Packaged Linux commit detail](../../journal/2026-12-25.md#packaged-commit-detail-on-0298) showed the selected first commit and its one added file. The isolated trial also exercised empty model selection and cancellation.

### Phase 11C · Scoped model selection

Under [Chats, transactions, drafts, and artifacts](../../ROADMAP.md#chats-transactions-drafts-and-artifacts), check PR-09 and PR-18 in Project and Global. Deliver delayed controls after changing the selected model, scope, current default or access. Require a new selection for a different target and retain the conversation on refusal. Verify both layouts, directory actions, retry and cancellation against the README chat model contract.

M0, V20 and Stage 0.5 · [Delayed chat settings](../../journal/2026-12-25.md#delayed-chat-settings) covers PR-09 and PR-18 at two widths. Keep physical permission changes and terminal handoff open.

### Phase 11C and Stage 0.5 · Missing selected registration

After [physical trial cleanup](../../journal/2026-12-25.md#physical-project-shell-and-command-approval-on-02100), returning to Projects showed only the title and PTT. Reproduce the missing selection on a refreshed catalog at phone and desktop widths. Return to the selector without opening another repository, preserve selection on reorder, and keep recoverable drafts separate from access withdrawal.

[Rendered disappearance test](../../journal/2026-12-25.md#screen-and-project-list-recovery) passed at both widths. Repeat removal while the phone shows another tab and verify the refreshed selector.

[Packaged project removal on 0.2.101](../../journal/2026-12-25.md#packaged-project-removal-on-02101) passed with a local trial. The phone still needs a refreshed owner catalog after remote removal.

Stage 0.4–0.8 · [Pixel Project recovery](../../journal/2026-12-25.md#physical-project-shell-and-approval-on-02102) restored the selector and Refresh after remote removal while viewing Cluster. The refreshed catalog excluded the trial.

Stage 0.4–0.8 · [Repeated Pixel conflict](../../journal/2026-12-25.md#pixel-repeated-draft-review-on-02102) passed with two successive owner changes. The open Editor holds a local snapshot until a new owner operation. The next Files check returned to the selector.

Stage 0.4–0.8 · [Six-minute Files watch](../../journal/2026-12-25.md#six-minute-files-watch-on-02102) covered 180 owner changes, a second directory page and automatic removal. Process totals include rendering. Concurrent client load and model transfer remain separate.

Stage 0.2–0.8 · [Two physical Files observers](../../journal/2026-12-25.md#two-physical-files-observers-and-withdrawal-on-02102) recorded matching revisions and concurrent registration withdrawal. The old Linux catalog needed Refresh.

### Phase 11C and Stage 0.5–0.7 · Task digest visibility

PR-16.runs and V20. The Pixel on 0.2.102 correctly rejected a changed definition, then recorded a reviewed snapshot once. Both the completion report and Output details cut off the SHA-256 digest. Use the existing bounded record layout for project task metadata and output. Keep the original ID, verified output, task definition, stored digest and available actions unchanged. Exercise long tokens at narrow and wide widths, test the packaged result and retain the remote deletion restriction.

[Pixel task review](../../journal/2026-12-25.md#project-task-review-and-clipped-digest) verified stale review rejection, one reservation and output reopening. Width checks reproduced the digest clipping and passed after the shared layout change. See the installed comparison below.

The 360-pixel packaged reproduction also clipped the checkout address above the task. Keep the owner and checkout identifiable in the workspace heading. Preserve the complete address when it fits in two lines and bound longer headings using the existing compact display. Keep the one-line conversation layout.

[0.2.103 delivery](../../journal/2026-12-25.md#02103-delivery) proved complete heading and digest visibility, including confirmed local output deletion and cancellation. Keep short values such as the byte count intact by breaking only long words in task metadata. Preserve literal output as recorded.

[0.2.104 packaged output](../../journal/2026-12-25.md#packaged-task-output-on-02104) passed the byte count, encoding, digest, keyboard and resize checks in a disposable Linux installation. [Pixel task output on 0.2.109](../../journal/2026-12-26.md#pixel-task-output-on-02109) verified the heading and full digest in both views. The report wrapped before the unit. Output details kept the size and unit together. Verified one run and complete trial cleanup.

Stage 0.4–0.7 · Phase 11C and V20 · [Global shell handoff](../../journal/2026-12-25.md#global-shell-handoff-on-02107) complements [Project approval](../../journal/2026-12-25.md#physical-project-shell-and-approval-on-02102). On the Pixel one pending approval crossed to Chromebase and produced one matching command receipt in each scope. Temporary Global access was revoked, denial observed, and the disposable project removed. Global clipboard on a live Pixel shell remains unverified.

### Phase 11C and Stage 0.5 · Recording limits

- [x] Check the session clock, saturation, segment and total byte limits, finalization, write failure and recovery on a fresh runtime. Combine with prior Android and peer evidence when evaluating the recording requirement.

[Recording limits](../../journal/2026-12-25.md#recording-limits-and-reopening) and [paired Android export](../../journal/2026-12-24.md#live-withdrawal-and-android-export) satisfy the capture requirement. The [two physical Files readers](../../journal/2026-12-25.md#two-physical-files-observers-and-withdrawal-on-02102) shared five revisions. A signed role change during a live terminal and Files watch remains separate.

### Phase 11C and Stage 0.5 · Slow terminal reader

- [x] Verify a live restricted PTY on a disposable owner with one blocked runtime consumer and one responsive attached Linux display sharing the same routed watch. Require each interactive update on the responsive display, only the newest pending screen on release, then live delivery to both. Use this alongside independent control, withdrawal, editor, scrollback, restart and relay tests to assess the Linux PTY row. Keep physical handoff separate.

[Slow terminal reader and attached display](../../journal/2026-12-26.md#slow-terminal-reader-and-attached-display) passed three times. Two runs of the 19 terminal and workspace cases passed without skips, including Vim, independent read and control withdrawal, takeover, resize, restart, Unicode scrollback and eight readers after bridge loss. These are Linux fixture results. Retain physical handoff and Pixel save acknowledgement loss as separate checks.

### Phase 11C, Stage 0.5 and V03 · Owner commit without a reply

- [x] Withhold the actual routed response on a synthetic checkout once a successful conditional save reaches disk. Check the durable pending ID and owner receipt, then replace the relay and display, change the file independently, retry explicitly and require the same receipt without another write. Cover both runtime and attached entry points. Keep physical Pixel acknowledgement loss separate.

[Lost save response](../../journal/2026-12-26.md#owner-committed-but-the-save-response-was-lost) passed twice through both Linux interfaces. The retry recovered the original receipt without overwriting a later edit. The separate Pixel check stays open.

### Phase 11C · PR-16.delete · V10 and V20 · Recovery of interrupted output removal

- [x] Interrupt a confirmed local task deletion after the history update and before file removal in a disposable owner. Restart with the same store. Keep the deleted history, remove only verified unreferenced bytes and preserve the checkout and any later completed run with identical output. Verify lost replies, repeated startup, expiration and failure before the history commit. Coordinate publication with cleanup without changing permissions, project UI or worker operations. Update recovery guidance and qualification evidence.

[Interrupted removal](../../journal/2026-12-26.md#interrupted-project-task-output-removal) reproduced a stranded output and passed three shuffled race runs after the fix. [0.2.114 candidate checks](../../journal/2026-12-26.md#packaged-output-cleanup-and-release-retry) passed for both Linux workers. [0.2.114 delivery](../../journal/2026-12-26.md#02114-delivery) passed. Physical deletion input remains open.

Phase 11C · V10 and V20 · [Workspace grants after the worker upgrades](../../journal/2026-12-26.md#workspace-grants-after-the-worker-upgrades) confirmed the temporary grant, trial and pending callbacks remained absent on 0.2.115.

Phase 11C · [Pixel Global clipboard and compact approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) verified grant withdrawal. [Pixel landscape keyboard reproduction](../../journal/2026-12-26.md#pixel-landscape-keyboard-reproduction) records final cleanup of all three disposable projects.

Phase 11C and V20 · The [PR-02 worker check](../../journal/2026-12-26.md#pr-02-private-checkout-prerequisite) reached the clone assertion on the designated worker. The saved GitHub login failed independently with HTTP 401. Both clone paths still need verification.

Phase 11C · [Two physical readers and a disposable owner](../../journal/2026-12-26.md#two-physical-readers-and-a-disposable-owner) verified rejected saves, retained read-only content, Project terminal watch withdrawal at demotion and file watch withdrawal at blocking on both Linux clients. The [Physical repeat](../../journal/2026-12-26.md#two-physical-readers-on-a-running-shell) confirmed command output on both clients before demotion. The isolated worker used pinned TLS over SSH. Production roles stayed unchanged.

Phase 11C · [Natural expiry with a running Project shell](../../journal/2026-12-26.md#natural-expiry-with-a-running-project-shell) restored subscriptions, the file digest and an active shell without replay. The streams ended with TLS read errors at expiry.

Phase 11C · V03 · Verify client draft isolation, pending operation retention, owner receipt replay after restart and a late acknowledgement after further editing on the Pixel and Linux using disposable SQLite stores. Keep this separate from authenticated UI and physical route interruption.

- [x] Phase 11C · V03 · [Android and Linux persistence](../../journal/2026-12-26.md#native-android-persistence-and-identity-on-02118-sources) preserved a pending save through restart, rejected mismatched replay and kept private drafts across a late acknowledgement. Verify the installed phone UI under actual reply loss separately.

### Phase 11C · V03 · Overlapping saves

- [x] Delay a routed acknowledgement until another edit returns to the same bytes and a second save conflicts. Verify that the second operation survives in the daemon and attached paths. Bind draft cleanup to the acknowledged operation if the first response removes the newer work. Check the durable store on Linux and Android.

Phase 11C, Stage 0.5 and V03 · [Overlapping saves](../../journal/2026-12-26.md#overlapping-save-replies-with-identical-text) preserved the newer operation in runtime and attached Linux tests. Android verified the database predicate separately. Physical phone reply loss remains open.

M1, V03, V14 and Phase 11C · Verify separate client and owner backup recovery across a lost save response. Check registration removal, replay and preservation of a private draft on Linux and Android. Document the observed boundary without introducing a receipt deletion policy.

Phase 11C and V14 · [Save receipt lifetime after restore](../../journal/2026-12-27.md#save-receipt-lifetime-after-restore) passed for independent editing and owner databases on Linux and Android. The registered checkout itself needs separate reconciliation.

Stage 0.2–0.7 · [Chromebase desktop and recovery checks](../../journal/2026-12-27.md#chromebase-desktop-and-recovery-checks) passed delayed and missing replies on the second Linux console.

V03 · [Real display expiry on 0.2.123](../../journal/2026-12-27.md#attached-controls-and-display-lifetime) preserved draft and base on the replacement display, required renewed consent and refused a stale save. The disposable checkout stayed unchanged.

### Phase 11C · V03 · Android runtime save through route loss

- [x] Move the real routed save checks out of the desktop-only test files. Preserve attached Linux coverage. On the Pixel, run the same private owner, relay and client stores through a maximum-size save, loss and restart, a dropped reply after commit with another edit and a delayed acknowledgement after a second conflicting operation. Keep the installed Activity and physical interruption separate.

- [x] Exercise a committed write with an intentionally dropped response between two physical processes. Use a dedicated private fixture socket with an independently exchanged pin. Reopen the editing database, recover the pending operation, then replay it after the owner makes a second edit. Require the original receipt, preservation of the second edit and a clean draft on the client. Run on the Android shell and both Linux devices. Do not infer GUI or automatic relay acceptance from a private forward.

[Lost workspace replies](../../journal/2026-12-27.md#lost-workspace-replies-on-three-devices) passed in the routed Android runtime and on three physical devices over private USB and SSH sockets. Keep the installed editor and automatic physical relay checks separate.

V03 · [0.2.126](../../journal/2026-12-27.md#02126-delivery-and-discovery-replay) passed delivery and locked Projects. The authenticated installed editor still needs a lost reply check.

V03, V10 and V20 · [Chromebase display history and terminal sandbox](../../journal/2026-12-27.md#chromebase-display-history-and-terminal-sandbox) passed seven isolated checks with the systemd user bus, including paged selection, draft recovery and both terminal scopes. Keep the live editor and Pixel keyboard checks separate.

### Phase 11C · V03 and V20 · Editor replacement during delayed input

Stage 0.5, README owner-qualified remote edits. Exercise clipboard, selection, undo and redo after an editor closes, the selected document changes or its display loses write access. Match the existing file review checks. Require stale controls to leave the clipboard, current selection and draft alone. Exercise current controls at narrow and wide widths with synthetic clipboard data.

- [x] [Document toolbar after editor replacement](../../journal/2026-12-27.md#document-toolbar-after-editor-replacement) reproduced a stale selection. The rendered controls passed at both widths, including same-file replacement, denied paste and closed editor checks.

Stage 0.2, 0.5 and 0.7 · [0.2.132 delivery and physical controls](../../journal/2026-12-27.md#02132-delivery-and-physical-controls) verified both listeners, worker continuity, the locked Pixel and five packaged handbooks. [Surface test execution on 0.2.132](../../journal/2026-12-27.md#surface-test-execution-on-02132) passed 288 of 289 named tests. Keep the authenticated editor, physical endpoint move and saved-account clone separate.

Phase 11C, M2 and V03 · Exercise the local owner's pending file save across SQLite restarts. Compare interruption before replacement, applied content, an independent edit and a newer draft. Require the matching receipt or safe conflict on retry and preserve newer edits. Use synthetic files only.

Phase 11C, M2 and V03 · [Local save recovery after two database reopens](../../journal/2026-12-27.md#local-save-recovery-after-two-database-reopens) verified interruption, conflict and later edits on Linux and Android with disposable data. Installed editor recovery remains open.

Phase 11C · M2 and V03 · After an attached Save loses its private reply, bind the next explicit attempt to the same owner, document, revision and contents. Keep a changed edit separate. No automatic replay, added write authorization or durable copy of the text. Exercise both widths, cancellation, review and explicit rejection.

Phase 11C, M2 and V03 · [Lost response between the daemon and editor](../../journal/2026-12-27.md#lost-response-between-the-daemon-and-editor) reproduced a new operation ID on retry. Repeated display and socket tests passed after preserving the ID for an explicit retry of an unchanged edit. Check the installed editor separately.

Stage 0.5–0.8 · V03 and V20 · [0.2.134 delivery and worker continuity](../../journal/2026-12-27.md#02134-delivery-and-worker-continuity) verified the release, Pixel local Projects, both relay listeners and three worker histories. Installed authenticated displays remain a separate check.

Phase 11C · V03 and V20 · [Native ARM64 daemon on Xavier](../../journal/2026-12-27.md#native-arm64-daemon-on-xavier) and [Terminal and access recovery on Xavier](../../journal/2026-12-27.md#terminal-and-access-recovery-on-xavier) verified lost responses, two project owners and draft recovery with private stores.

[Two physical project owners](../../journal/2026-12-27.md#two-physical-project-owners-on-02136) on 0.2.136. Phase 11C V03/V20 verified independent save receipts, stale revisions and mixed availability in packaged Linux trials. Show failed save guidance beside Save in compact and wide layouts, retaining the draft and existing explicit retry rules.

[0.2.137 delivery and two-owner recovery](../../journal/2026-12-27.md#02137-delivery-and-two-owner-recovery). Phase 11C covered compact and wide Linux outage, explicit comparison and owner-specific retry. Android and other child surfaces remain open.

Phase 11C, Stage 0.5–0.7 and V20 · [Two Project shells on 0.2.137](../../journal/2026-12-27.md#two-project-shells-on-02137) confirmed independent owners and ended-session recovery. Separate failed reads from terminal output, keep explicit retry and hide bracketed-paste mode switches across retained pages without changing stored bytes.

[0.2.138 delivery and retained terminal output](../../journal/2026-12-27.md#02138-delivery-and-retained-terminal-output). Phase 11C covered interrupted reads, retained text and uncertain input on packaged Linux. Android remains separate.

Stage 0.5–0.7, V03 and V04 · [Global receipt status and interrupted display retries](../../journal/2026-12-27.md#global-receipt-status-and-interrupted-display-retries) verified Project owner replay and Global outbox recovery across a registration rename. Both Linux windows on 0.2.139 displayed a false worker receipt for older duplicates. [0.2.140 delivery and offline receipt replay](../../journal/2026-12-27.md#02140-delivery-and-offline-receipt-replay) confirmed that both released displays wait for a worker receipt. The Pixel install and network checks passed. Authenticated phone recovery remains open.

### Phase 11C and V03 · Keep confirmed conflicts distinct from lost replies

[Published editor after a missing private reply](../../journal/2026-12-27.md#published-editor-after-a-missing-private-reply) verified explicit replay and preservation of a later edit in the Linux GUI. Fix the observed stale-save error by carrying the confirmed revision conflict across the private display boundary for both local and routed projects. Keep the existing HTTP 412, preserve the original draft, omit file contents from failed replies, check unchanged retry and fresh review after another edit, and verify both display sizes. Retain generic failures and separate lost reply and permission handling.

Phase 11C, Stage 0.5, V03 and V20 · [Confirmed revision conflicts](../../journal/2026-12-27.md#confirmed-revision-conflicts-in-attached-editors) verified repeated stale saves and a superseded review on both attached owner paths. The Pixel passed storage and routed fixtures in an Android shell. [0.2.141 delivery and competing editors](../../journal/2026-12-27.md#02141-delivery-and-competing-editors) verified two signed Linux clients, a superseded review and an explicit save against the newer revision. Mobile UI checks remain open.

Phase 11C, Stage 0.5 and V20 · [Project terminal availability on Linux hosts](../../journal/2026-12-27.md#project-terminal-availability-on-linux-hosts) verified early refusal on Xavier with Bubblewrap 0.4.0, Global recovery on ARM64, and both scopes with withdrawal and eight readers on Chromebase. Physical Android remains separate.
