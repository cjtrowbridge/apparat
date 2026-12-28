# `apparatmobile`

`cmd/apparatmobile` is the Go package bound into the Android GUI APK through Ebitengine's mobile view pipeline.

It is not a standalone command. During Android app startup, package initialization loads Apparat GUI configuration, initializes the shared `internal/app` runtime, creates the fresh Android `last_run.log`, and registers the HUD game with `mobile.SetGame`.

The Android wrapper activity owns the Java view lifecycle. This package owns only the Go runtime/HUD registration boundary, so Android can render the same HUD model as Debian without depending on the temporary `third_party/salvagecore` reference checkout.

## Source inventory

- `doc.go`: Documents the cmd/apparatmobile package boundary.
- `mobile.go`: Exposes the Android game and updater bridge.

Android safe-area color comes from the GUI renderer through `BackgroundARGB` in the mobile bridge. The current fixed dark palette is authoritative; runtime theme switching is not implemented. The native parent and navigation background use that color, with light navigation icons and no automatic contrast scrim. Insets and touch bounds are unchanged. Verify matching background pixels and readable buttons in portrait/landscape on an authorized device; system/OEM styling on other devices requires separate evidence.
- `projects.go`: bridges user-granted document trees, Git metadata reads and staged public clones into the Android provider.

- `workspace.go`: A mismatched base or changed document during staging returns the shared editor conflict. Verify a competing provider edit separately from permission loss. Opens, lists and updates bounded text documents under an existing persisted grant and supplies the tree to the Git adapter. A failed provider replacement retains the previous document or identifies its recovery file.
- `workspace_fs.go`: Adapts Android document operations and seekable file descriptors to go-git's filesystem interface. Provider errors propagate to the selected project.

- `document.go`: Connects Android field prompts and system clipboard operations to Apparat.
- `identity.go`: Bridges the local node identity workflow to private Android prompts and locks the signing session when the current Activity finishes.

The Activity supplies its current Android user's files directory before the Go runtime registers the game. Recreating the Activity within one process reuses the same initialized runtime. Each Android profile has its own device identity, database and private storage.
The ActionSpeech bridge also starts and stops local message reading and reports activity for the HUD toggle. Verify on Pixel with TestChatSpeech and actual chat playback. A missing host reports idle.

The process owner starts with personal peer observations paused. MainActivity calls SetDisplayActive when the current binding enters or leaves active rendering. A prolonged startup prompt pauses the HUD after two seconds. Finishing setup while on Home keeps it paused until return. Only finishing the current Activity requests LockKeys. Home stops recurring remote inventory, policy reads and model watches. Returning starts a fresh check. Verify Home and return on the authorized Pixel and run TestPackagedForeground for cancellation and reconnect. A lost path may leave the last saved observation until contact returns.
