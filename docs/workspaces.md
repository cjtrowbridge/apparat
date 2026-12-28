# Operating an owner-hosted workspace

For 0.2.1 preserve the [Projects page contract](ui/page-hierarchy.md#2--projects) and [owner and recovery checks](verification/daemon-migration.md).

A project keeps its stable registration ID when its display name changes. The selector and heading show `hostname://repository`. Android can use the system device name for a local project title before an Apparat hostname has been saved. Local work stays usable offline. For a registered worker checkout, Files, Editor, Tasks and Terminal use the confirmed owner's scoped TLS API. Open Chat in the selected worker project to start a conversation there. You can visit Files, Editor, Terminal or Tasks and return through Chat to unsent text or an attached run. A saved conversation reloads its history. A new draft stays local until submission. Use New conversation to replace the current draft. The terminal icon inside Chat opens the project shell. Choose Split to see both panes. On a small screen, scroll the terminal controls to reach End terminal.

## Access

Every approved cluster member using an enrolled device can browse registered repositories and open files. Only a current cluster administrator can save files on another node. File permissions follow the cluster role across checkouts, including existing ones. Pending or blocked users and revoked devices cannot use the workspace API.

On the owning worker, the service account can inspect effective permissions with `apparatd workspace-access status PROJECT_ID USER_FINGERPRINT`. For a missing repository, check its registration and the user’s admission. For a denied save, check the current administrator role. Reopen Files after correcting the registration or membership.

Task execution and terminal use have separate permissions for ordinary members. Grant or revoke `tasks`, `terminal-view` or `terminal-control` with `apparatd workspace-access grant|revoke PROJECT_ID USER_FINGERPRINT SCOPE`. Terminal control also requires terminal view. Global chat uses a real host-account shell. On a bound worker, run `apparatd workspace-access grant PROJECT_ID USER_FINGERPRINT host-account` to authorize access as the worker service’s OS account. This grant is required even for cluster administrators. Revoking it blocks new access and terminates the active shell on the next admission check.

## Files, tasks and sessions

The selector loads up to 32 registrations per host, newest first. Refresh follows the selected project by ID when the list changes order. If the project drops out of the list, the phone returns to the selector. Check the owner and select Refresh before reopening it. Older projects and Newest projects replace the visible page on that host. Members see the same registered repositories as administrators. Opening a file as a member shows a read-only view. Directory browsing remains independent of catalog size. Directories stream in pages of 64 raw entries. Continue before the cursor expires after one minute, or reopen the directory. The worker retains up to 64 directory handles. Text and task definition files have a 64 KiB limit. Conditional reads can reuse recent client cache entries after authorization. A remote save carries its base SHA-256 and stable request ID. Leave the draft intact after a disconnect and retry. If another edit wins, compare against the current owner file before rebasing and saving. External tools writing a file concurrently do not participate in Apparat's save lock.

Tasks lists built-in Apparat actions and definitions from VS Code JSONC tasks.json and launch.json. Built-in actions can be run and their text artifacts checked against SHA-256. VS Code definitions show their executor requirements. Task choices page by 32 and run history by 30. Only a local project offers **Delete output** under **Output details**. It requires a second activation on **Confirm Delete output**. Back cancels the confirmation. A retained run with the same digest keeps its copy. After an interruption, reopen Run history before deciding whether to start another task.

### Reviewing a project Task

Open Projects → checkout → Tasks, select an Apparat entry and check the action and input path. Press Run to authorize one attempt. The command “Review task run” only focuses the button. A VS Code definition has no Run control.

Long identifiers, output and SHA-256 digests can wrap across lines on narrow screens. Read the digest continuously across those lines. The stored output and its checksum stay unchanged.

If a reply is lost, use Run again from that same review. The owner checks the original ID first and can return its verified output even if the input file or task definition has changed since completion. When the run is already pending, failed or expired, check Run history. Leaving the review and selecting the entry again prepares a different run. Check history first to avoid doing the work twice.

When both ends support task revision checks, an edit anywhere in .apparat/tasks.json after selection requires a new review before the owner reserves the ID. That includes edits elsewhere in the file. The input file itself is read at execution. Older clients omit this check and older owners can ignore it. Reopen Tasks before approving a run against an older installation.

### Attaching a run to project chat

Open a conversation in the checkout that owns the run. Choose **Attach a run** near Message or in the scrolling header when the keyboard leaves little height. The same voice command opens history when you are outside a text editor. Use Older runs to page, Back to keep composing, or select a row to return with its label. Check the draft and conversation before pressing Send. Selecting a row neither starts a task nor sends a message. Agent chat references the run ID. It does not copy artifact bytes into the message.

A change of conversation clears the selection. A timeout keeps the draft and selection. Check the original turn before retrying. An owner denial clears the displayed history and attachment. Reopen Projects and verify the registration and permissions before selecting again. An older attached service can report a generic failure. Do not infer current permission from a cached label.

### Terminals and subscriptions

In **Projects → Terminal**, a failed screen read or history request clears the copy selection. Choose **Refresh screen** to check the session. For a history error, go back and reopen **Retained output**. If input delivery is uncertain, check what ran before sending anything again. Updated owners omit Bash bracketed-paste mode switches from retained text while keeping the original stored bytes.

An isolated Linux terminal host needs Bubblewrap with user namespaces, prlimit and a working systemd user manager. Its shell sees the checkout read-only, private temporary storage and a separate network namespace. Only one device controls a session. Other devices belonging to that user can view it and explicitly take control. Android can operate a Linux terminal. Reopening a running terminal resumes its screen. After the process ends, the owner retains the last screen and up to 8 MiB of recent output per session. History reads backward in pages of up to 4 KiB of source data. Valid UTF-8 characters stay together across pages and storage chunks. History filters control characters except tabs and newlines. Use the screen view for full-screen programs. Retiring old session directories is an operator responsibility.

With updated peers, workers recheck access every two seconds even during idle periods. An explicit denial clears the watched directory or terminal and discards a pending reply. After access returns, reopen the directory or session. A connection failure alone does not signal revocation. Older workers may only close the connection.

Foreground Files and terminal views on the same authenticated worker session share one pinned WebSocket. Up to 16 readers subscribe at once. Additional readers retry with backoff. Deep paths can reach the connection’s size limit before the sixteenth reader. Older workers accept 8 KiB per selection list and workers advertising `watch64K` accept 64 KiB. Close an unused view to free space. Existing views stay connected if a new one has to wait. Identical selections share an upstream notification. Each reader keeps only its latest pending update. Changing the set of views replaces the subscription and closing the last view releases it.

Updated peers resume from the last delivered cursor and fold missed invalidations into a fresh listing or current screen. A compacted cursor or restarted owner also triggers a snapshot. The owner holds only cursor history for this purpose. A missing folder retries separately. If a terminal grant is withdrawn, Files can continue under its own authorization. An older worker may close or deny the entire selection. If the worker restarts, the open view drops its failed session, signs in again and requests a fresh snapshot. Retries back off from one to thirty seconds. Reconnecting the watch never resends a shell command or save. Leaving the view releases its watch while other views can keep using the same healthy session. Reads, saves and manual refreshes also work through the JSON API.

## Capturing performance

Open Cluster, select this device and open Performance. Save recent telemetry writes private NDJSON under `<node-root>/telemetry/`. A diagnostic session records bounded snapshots for up to 15 minutes or 4 MiB, rotating completed segments at 1 MiB. An administrator can request a combined capture from a confirmed worker. If the worker is unavailable the local capture remains available. Open a completed file to inspect pages of up to 24 records or 512 KiB each. Next appears only when more data remains. A cursor inside a record, incomplete record or oversized record fails to open. Reopen the completed capture from the list or save a fresh capture. Android offers the system document picker to export a copy.

Records include operation class, time, latency, measured bytes, row counts, outcome and an optional correlation ID. The transport measurements count application payload bytes, excluding TLS framing. Each node retains 1,024 recent events in memory and reports overwritten events in the capture header. No project names, filenames, file contents, typed commands or terminal output belong in these measurements. Recording and export perform file I/O off the request path. Captures support manual investigation. They do not change routing, pool policy or request limits.

### Reading Task timings

Filter the owner’s capture by correlation ID. Each newly reserved built-in Task has two measurements in microseconds. The original run measurement still covers the entire workspace call, so adding it to the two owner durations would count the same work twice.

| Operation | Interval |
| --- | --- |
| `task-admission` | From entry into the owner’s task handler through definition lookup, approval checks, checkout inspection and successful reservation of the run ID. |
| `task-completion` | From reservation through execution, artifact publication and the attempt to record the final state. A failed or cancelled run or failed final write sets failed. |
| `run` | Total call time on the observing client or owner. The remote client measurement also includes connection and transport time. |

A rejected request or replay can produce a run measurement without another admission. The bounded ring can overwrite either event and a crash can interrupt recording. Use Run history and verified artifacts to establish the actual outcome. A missing completion alone does not justify another submission. Only owner versions that record both phases provide this breakdown.

## Verification

The owner tests exercise denied grants, base conflicts, retry after a lost acknowledgement, revocation and a directory with thousands of entries. The isolated Linux terminal test checks actual command output, controller transfer and resize. The telemetry tests exercise overflow, file permissions and failed writes. Release qualification uses the repository-wide build pipeline. A physical device acceptance check should include a separate editor, an external change and loss of the live connection.

In Files, each row starts with 📁 or 📄, followed by its Git marker when available and its name. Select anywhere on the row to enter the folder or open the file in the editor. An owner read failure appears above the listing.

Release acceptance exercises both roles against two direct worker APIs and a routed worker in isolation, including signed changes on existing sessions, paged catalogs, nested file reads, legacy write grants and file bytes after a save or denial. A separate handler test verifies the exact anonymous JSON response across catalog, file operations and subscription requests with absent, expired and incorrectly bound credentials.

### Viewing and editing a file

Selecting a file opens a selectable document in the Editor tab. Writers can choose Edit to modify it in place. Cancel returns to viewing and asks for confirmation when the draft has changed. Save checks the opening revision on the owning node and returns to Files after success. A failed save retains the draft. Choose **Compare with saved file** and scroll below the editor to read the owner’s current contents. Merge any changes you want to keep into the draft. **Keep draft against reviewed revision** updates the draft’s base. Choose Save separately to write the file. If another edit arrives before the review or save succeeds, repeat the comparison. The draft remains editable while you have write access. If the owner reports read-only access during review, you can still copy the private draft. Reopen the file to see the saved contents. After write access returns, reopen it again to recover your draft at its original revision.

**The saved file changed** means the owner rejected the save because the file changed since you opened it. Your draft stays in the editor. Choose **Compare with saved file**, read the current checkout contents below the editing tools and incorporate the changes you need. Choose **Keep draft against reviewed revision** and then **Save**. Another change before either step requires another comparison. An older Linux daemon may report a generic failure. Compare before retrying.

If the editor cannot confirm a remote save, keep the draft open. Check access to the owner and choose **Compare with saved file** before retrying. The message appears beside Save.

If the attached Linux display loses the daemon’s reply, **Save unconfirmed** means the owner may already have saved the file. The editor waits for you. Compare first. A retry in that editor uses the same operation ID for identical text, project, path and opening revision. A receipt confirms the original save, even if someone has changed the file since then. Reopen to check the current version. Changing the text or accepting a reviewed revision starts a new request. Cancel, reopening and a definitive answer end the in-memory retry. After restarting the display, review the file and any recovered draft before saving again.

On Linux with xdg-open, Edit externally opens a private UTF-8 working copy. Save that copy in the external application, then choose Import external edits in Apparat. Inspect the draft and save it to the original host. Temporary copies are removed after import or an orderly Apparat exit. Android supports the in-app workflow with the system keyboard.

## Disposable worker project

Run `apparatd workspace-access trial` as the worker service account with Git available and the same runtime directory as the running worker. Keep stdin connected. Refresh Projects on another authorized device and match the printed Apparat-trial name before using marker.txt, project chat or a project shell. Existing membership rules apply. Use synthetic data only. Stop the shell and finish pending work first.

The first input byte, EOF, hangup, interrupt, termination or 30-minute timeout triggers removal of the matching registration and generated checkout. This does not purge activity history. After a crash or cleanup error, check the catalog and workspace-trial directories under the runtime cache. Verify the original generated path and registration before cleaning up any residue. Preserve reassigned entries and unrelated projects.
