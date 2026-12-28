# Owner terminal sessions

Global chats open and recover Linux host-account PTYs under a separate device-scoped storage root. Project terminals default to an isolated PTY with a read-only project, private temporary storage and no network. A worker requires explicit per-project terminal grants. One device controls each running session. Private history retains the last screen and up to 256 output chunks of 32 KiB each per session. An ended process can be inspected after restart.

- `pty_linux.go`: Starts isolated Project shells in a private Linux namespace with a read-only checkout. Project lists and new isolated sessions check Bash, prlimit, systemd-run and the required Bubblewrap options. A one-second help probe caches recognized options or incompatibility until the executable changes. A failed probe can retry. An available executable does not guarantee a running user manager or permission to create namespaces. An explicit host-account session has its own authorization and does not need Bubblewrap.

- `pty_other.go`: Offers remote terminal clients on targets without qualified local PTY isolation.

- `terminal.go`: Owns restricted interactive processes and their independent controller leases.

- `terminal_linux_test.go`: Exercises the isolated PTY through the same session actions used by the GUI.

- `history.go`: Persists terminal bytes in numbered chunks under the session's private directory. Retained text omits Bash bracketed-paste mode switches even across page and chunk boundaries. TestTerminalPasteHistory checks the raw byte cursors and literal lookalikes.

Chat-scoped workspace actions use the `chat-terminal-` prefix and require a canonical chat session ID in `Thread`. The host stores these sessions under the user and project terminal directory in `chats/<thread>/<terminal>`. The original project terminal actions retain their existing directories. Each scope has independent paging, live control and retained screens.

- `chat_policy.go`: Stores the chat's private permission setting and binds a tracked command to its exact bytes and deadline. The job ID names a receipt under the chat’s jobs directory and binds the command to its selected terminal. An interrupted process with no saved exit status has an unknown outcome.
- `shared_shell.go`: Binds a tracked job to the selected interactive shell and records its completion for reconnecting clients. The host checks the current mode on each dispatch. Always Ask accepts a one-time decision or a saved digest of the terminal ID and exact command bytes in the chat’s private device-specific approval directory.
- `host_account_linux_test.go`: Checks local host-account shell grants, peer denial, Yolo auto-dispatch, Always Ask approval, persisted selection and one-time command delivery using a disposable checkout.

Shared command completion uses a private terminal title marker containing the job ID after the evaluated output. A numeric exit file alone can race the PTY reader. Capture the persisted result only after the terminal parser reaches that marker. A busy or expired command has no output marker. Exercise `TestApprovedChatCommand` repeatedly with the race detector and verify the recovered shell result includes the expected working directory.

- `maintenance.go`: Refuse updates during a live terminal and prevent new shells while stopping.

- `command_deadline_linux_test.go`: Runs an approved, bounded Bash read in a disposable Bubblewrap session. Requires Linux PTYs and user namespaces. Distinguishes a deadline from process termination and verifies duplicate delivery, stop and reopening from persisted receipts. No network or user checkout is required. TestProjectSandboxAvailability compares Project and chat eligibility with the installed tools. TestSandboxProbeReplacement uses temporary executables to check missing flags, lookalike names and in-place package upgrades.

- `scrollback_linux_test.go`: Exercises UTF-8 page and chunk boundaries, invalid cursors and inert control filtering against temporary terminal storage. Run TestTerminalHistoryBoundaries and TestTerminalHistoryLimits under the race detector. TestTerminalFullScreen also requires Vim as vi, Bubblewrap, user namespaces and the systemd user manager. It checks takeover, resize, return to the shell and reopening the final checkpoint against a temporary read-only checkout. Check for skips on hosts without prerequisites.
