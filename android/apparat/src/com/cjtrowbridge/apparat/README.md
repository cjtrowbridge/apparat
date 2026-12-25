# apparat

Host-owned source for android/apparat/src/com/cjtrowbridge/apparat.

## Source inventory

- `MainActivity.java`: Hosts the Android Ebitengine view inside modern system-bar/cutout safe bounds and provides bounded APK-update UI.
- `UpdateApkProvider.java`: Exposes the cached update APK to Android package installation via a content provider.

Android safe-area color comes from the GUI renderer through `BackgroundARGB` in the mobile bridge. The current fixed dark palette is authoritative; runtime theme switching is not implemented. The native parent and navigation background use that color, with light navigation icons and no automatic contrast scrim. Insets and touch bounds are unchanged. Verify matching background pixels and readable buttons in portrait/landscape on an authorized device; system/OEM styling on other devices requires separate evidence.

Updater rejection codes distinguish invalid package, mismatched signer and non-increasing version. The signer is checked before version messaging; none of these paths opens the installer or clears app data.

- `UpdateTransfer.java`: Copies APK bytes with a 15-minute monotonic duration bound, 128 MiB limit and lifecycle cancellation; transport allows 60-second idle reads. Typed timeout/size/cancellation failures retain byte count and elapsed-time evidence without content or URLs. Partial APKs are removed on failure. A process-wide Handoff tracks the resumed Activity and the current request. Pause and replacement cancel eligibility without freeing the shared file until the transfer thread finishes. Only a matching foreground completion can launch source settings or the installer. No installation follows automatically on resume.

Regression verification: compile this helper with `tests/UpdateTransferTest.java` through the build gate and run `com.cjtrowbridge.apparat.UpdateTransferTest`. Controlled streams exercise slow progress beyond the old two-minute cap, idle timeout, duration, size and cancellation. Actual mobile network acceptance remains a separate device check. The handoff test covers background starts, overlapping attempts, a paused writer, replacement, a delayed callback and one successful consumption. Verify permission denial and interruption separately on hardware.
- `ProjectDocuments.java`: owns the system folder picker, persisted grants, metadata reads and public clone export.
- `ApkHash.java`: Hashes update packages.

- `WorkspaceDocuments.java`: Resolves relative document names beneath the registered tree, queries children, and provides bounded-scope file descriptors and document operations. The host must support the requested operation.

- `DocumentEditor.java`: Implements dialog-based field prompts and the clipboard bridge. The Apparat Global Planning Agent prompt uses the activity’s canvas IME connection. Requests the system keyboard after the dialog shows and the input receives focus.

- `VoiceInput.java`: Holds, cancels and finalizes local dictation in the original Android editor selection. Requests microphone permission on the first press. Sliding up locks capture. Sliding left hands the utterance to the locked global prompt on release and preserves the open editor for return to its tab.

The document and input dialogs anchor the circular PTT control to the lower-right editing area above the keyboard. A listening indicator remains visible alongside partial text until submission. A double tap on PTT or L2 locks dictation in the original selection. A subsequent tap finishes it.
- `AndroidUpdater.java`: Reports the installed version and starts the user-requested signed APK download.

- `ActionVoice.java`: Activity-owned local speech feedback and canvas microphone permission bridge.

- `LanBrowser.java`: browses Apparat service names on the active Wi-Fi network via Android 13+ scoped NSD. Leaving the detail or pausing the Activity releases discovery.
- `NodeKeys.java`: Presents startup key recovery, creation, protected entry and Android document pickers.
- `AndroidKeyProtection.java`: Uses authenticated AES-GCM operations in Android Keystore on eligible Android 11+ devices.

Native speech revisions replace the selected range directly. Cancelling restores the draft.

- `PromptGameView.java`: Sizes the canvas above the Android keyboard and routes printable hardware keys into the focused global prompt. Physical clipboard chords go directly to the canvas editor once. Native dialog fields handle their own clipboard. Software-keyboard composition uses the engine IME. Verify rapid typing, keyboard dismissal and visibility of the prompt and PTT on the Pixel.

When testing the planning prompt, inspect the first frame that settles after the keyboard opens, before typing. The bottom of the HUD should meet the keyboard and the heading should remain visible. Repeat after typing and after dismissal and reopening. On Android 11 and newer the activity fits the canvas above the IME. Canvas editors use a top-edge vertical IME anchor so the engine keeps the resized surface stationary from the first frame. The editor draws its caret at the current selection.

LanBrowser resolves saved worker service names directly on the foreground Wi-Fi network. This allows pinned connections to resume after a worker has withdrawn from the new-device browser.

- `ClipboardTransfer.java`: Reads or writes through the focused Activity, retries transient access loss, and reports empty, unsupported and denied transfers without recording clipboard contents.

ChatPlayer.java serializes message playback on a worker and cancels buffered AudioTrack output on replacement, Stop or pause. PocketModel.java tokenizes English, restores Alba and runs the pinned Pocket TTS graphs offline. Check Play, Stop, replay, natural completion and switching messages on the Pixel 4a. A failed load or synthesis shows a retry notice and resets Play. ApparatSpeech reports timing and underruns without contents.
- `ChatPlayer.java`: Owns streaming playback and lifecycle cancellation.
- `PocketModel.java`: Runs local speech synthesis with ONNX Runtime.
- `SpeechPhrases.java`: Groups English text by sentence and line, then splits long clauses. PocketModel resets state and inserts 100 ms of silence between phrases. Flattening paragraphs into fixed-width input can rush or garble later speech. Run tests/SpeechPhrasesTest.java with this class through the build gate, then play a multi-paragraph message, interrupt during the second sentence and replay on Pixel.

- `LanRecords.java`: holds up to 128 validated names per Wi-Fi discovery session and invalidates old lookups on loss, pause or network replacement. LanBrowser discards callbacks from retired listeners and backs off five seconds after a start failure. Run LanRecordsTest and check browsing after switching Wi-Fi on a device.

MainActivity owns the current visibility binding. Home pauses recurring personal peer observations through setDisplayActive(false). Resume rechecks current workers without creating a second node. Verify rotation, Home and return on the test phone. An older Activity must never pause the replacement or finish its identity session.

The main launcher uses singleTop. When the current task already has MainActivity on top, a launcher intent reuses that Activity. To check, launch the packaged component, press Home and send MAIN with the LAUNCHER category to the same component. Compare process and Activity identity, including when the initial launch had no category. A second Activity in that task previously preceded a process exit and repeated unlock. A cold start still requires normal identity checks.

- `StartupDisplay.java`: Reconciles native key setup and Activity visibility on the UI thread. After a two-second startup grace period, unfinished setup suspends rendering, LAN browsing and recurring display observations. Completion or cancellation resumes only the current foreground Activity. Home and destruction prevent delayed callbacks from restarting the HUD. Test with StartupDisplayTest, then compare process CPU at the Pixel password prompt, after Home and after return. Confirm Projects still opens after cancellation.

On root Back, PromptGameView asks Ebitengine to save its graphics resources before the Activity finishes. It polls on the UI thread for up to 1.5 seconds without blocking input. If saving stalls, closing still finishes and a later launch may need a cold start. Verify by opening the packaged Projects view, pressing Back and launching again twice. Check process continuity and the native identity prompt after each finish. Home continues to preserve the existing task.

- `HudFrames.java`: Chooses periodic idle rendering after two seconds on a visible, non-game HUD. PromptGameView requests a frame every 100 ms in this state and returns to continuous draws on input, editing, gameplay, resume and atlas save. Holding touch prevents idle. The timer stops on pause or detach. If no GLSurfaceView child exists, keep normal rendering. Run StartupDisplayTest and verify Projects, game entry, Home, Back and relaunch on the Pixel. Compare CPU time in equal windows and keep protected setup measurements separate.

- `UpdateEligibility.java`: Checks the package name, single installed signer and strictly increasing long version code. AndroidUpdater uses the same decision on both sides of the install permission flow. Empty signer lists, missing entries and extra signers fail closed. Run UpdateEligibilityTest on synthetic metadata. Android retains final installation control.

- `KeyDocuments.java`: Gives each identity import or export one request number and one originating answer queue. Activity state retains only the next number. A replaced Activity, deferred result, duplicate callback or unrelated document request cannot authorize another picker. Numbers above the 16-bit Activity limit fail closed. NodeKeys cancels pending exports on interruption and clears the temporary output after handling a result. Test with KeyDocumentsTest and a disposable document provider. Check cancellation, rotation, delayed return and the existing Projects picker separately.
