# Pixel 4a regression records

Use the [field definitions](README.md) and [page hierarchy](page-hierarchy.md). P4-A is the 0.1.181 physical run on 2026-12-17 at 1080 × 2340 in portrait. The operator unlocked the existing installation. The tester used touch input through ADB. No install or reset. Only fields explicitly marked observed are evidence. All other fields are acceptance requirements for the client migration. Each column is an independent record.

| Field | Project repository list | Cluster device status | Local network card |
| --- | --- | --- | --- |
| 1 | PR-01.list r1 | CL-02.devices r1 | SE-03.card r1 |
| 2 | Projects 🔨, Project Repos | Cluster Status, Devices | Settings ⚙, Network Interfaces |
| 3 | Projects root, depth 0 | Cluster → Cluster Status, depth 1 | Settings root, depth 0 |
| 4 | Projects tab or open action, return from detail by checkout ID | Cluster Status button, Back to Cluster | Settings tab or open action, return from selector to card |
| 5 | Choose an existing working tree on its actual host | Distinguish registered hosts from live connectivity | Explain local hosting capability separately from outbound access |
| 6 | Observed Android list populated during load | Observed Android grid and separate connection values | Observed Android client-only message |
| 7 | Unlocked installation, remote host checks access on read | Local installation with known devices, gate remote fields by membership | Local account, require scoped binding support before editing |
| 8 | Projects and ProjectPage by host and cursor, stamp each read generation | ClusterPage by route, timestamp evidence per device | NetworkInterfaces for this device, refresh capabilities on entry |
| 9 | List reads only, creation goes to PR-02 | Read only, horizontal movement is local | No writes on entry, selector owns grant changes |
| 10 | On registration or reconnect reconcile by checkout ID, discard late reads | Replace stale snapshots after route changes, never duplicate by address | Recheck after resume or grant changes, discard stale interface IDs |
| 11 | Host, checkout, path, branch and revision, preserve source ordering | Device and Connection first, remaining CL-02 columns scroll together by device | Description, current mode, available selector |
| 12 | New Project and Refresh, eligible repository rows | Back, settings, previous and next columns bounded by table edges | Selector only on supported devices, never preselect new adapters |
| 13 | PR-02 wizard or PR-05 detail | Shared settings and adjacent CL-01 and CL-03 sections | SE-03 selector child, no native configuration popup |
| 14 | Recheck row existence before opening | Stale data cannot authorize a write | Revalidate grants, explain loss of paths before saving |
| 15 | Observed progress with local rows already visible | Show partial reports as they arrive | Resolve support before offering changes |
| 16 | Distinguish zero matches from incomplete hosts | Preserve hardware totals with missing report count | Explain unsupported scope and no eligible interfaces separately |
| 17 | Keep successful hosts and retry failed ones | Observed three retrying workers, Steam Machine unknown | Report inbound capability independently of Tailscale reachability |
| 18 | Hide revoked registration, keep independent local rows | Retired hosts excluded from live routing, retain history | No wildcard fallback on denial or unsupported platform |
| 19 | Selection by host and immutable checkout ID, no editor here | Preserve viewport by device, no editing | No draft on unsupported platform, cancel preserves grants |
| 20 | Refresh or pull at top, keep anchor through paging | Refresh reports, isolate horizontal column scrolling | Recheck on resume, no whole Settings pull gesture |
| 21 | Tab through creation, refresh and rows, Enter opens | Back first, then settings and column controls | Skip unavailable controls, continue to Voice Commands |
| 22 | D-pad moves by row, Back returns to parent | D-pad selects controls, Back restores Cluster Status button | D-pad skips static text, Back exits child first |
| 23 | Tap rows, vertical pan, thresholded pull at top | Observed vertical pan to Devices, column pan must retain tab | Tap only an available selector, scroll through static card |
| 24 | Open Projects, disambiguate matching checkouts | Resolve Cluster Status, prevent implicit device actions | Open Settings, exclude unavailable selector from commands |
| 25 | Wrap paths, keep final item clear of PTT | Keep row/header alignment at first, middle and last columns | Wrap mode text, keep selector reachable at large scale |
| 26 | Do not log paths or private project names | Read status as text, redact addresses and identity data | Explain incoming scope in text, redact interface details |
| 27 | P4-A.1, TestLocalProjectTabIncludesOnlyRegisteredCheckouts, TestRefreshGesture | P4-A.2, TestClusterStatusCards | P4-A.3, supported selector automation pending |
| 28 | Projects owner, V19–22 pending changed remote checkout | Cluster owner, V05 and V19–22 pending relay restart and fresh result | Platform owner, V17 and V19–22 pending capability transition |

## Repeat P4-A

1. From Comrades open Projects. While the remote read runs, verify local rows remain visible. Repeat after a permitted remote change and inspect the final host result. Only the first part was observed.
2. Open Cluster, then Cluster Status. Scroll past hardware to Devices. Compare each status with an independently checked live path. The baseline showed both R720s and trashcan0 retrying while no Apparat listener was running on Steam Machine. No successful routed read was observed.
3. Open Settings. Compare installed and published versions, network scope and visible navigation. Both versions read 0.1.181. Network Interfaces reported client only. This observation cannot establish public port exposure or prove route availability.

### P4-A input follow-up

Observed all seven top-level titles on the installed 0.1.181 Pixel 4a and returned to Projects. In one automated pass six of seven zero-duration injected taps failed to produce the intended transition. A stationary 220 ms contact made the tab changes observable except for one Settings timing check. A 270 ms contact and four seconds of settling showed Settings and then Projects. These timings describe this run only. There is no minimum hold requirement for navigation. A synthetic tap missed between frames and a delayed page render are possible explanations. Separate the input event, selected-tab state and first rendered frame in the next hardware run. Test a real short touch, long press, drag and swipe independently. The current evidence cannot certify candidate input, PTT or cellular routing.

### P4-B timed navigation and offline tables, 2026-12-18

The authorized Pixel 4a still ran 0.1.181, code 182. Seven stationary contacts alternated Projects and Cluster at 65, 65, 100, 100, 180, 180 and 270 ms. All seven expected headings appeared after two seconds each. This separates ordinary short contacts from the earlier zero-duration injections. It does not establish a minimum tap duration or latency percentile.

- CL-01 and CL-02 showed the hardware summary and individual rows. The right arrow moved from Device and Connection to Inference and Route. The left arrow returned to the initial columns. Device labels went offscreen on horizontal travel. All three workers were retrying. The cached hardware summary alone could not establish freshness.
- CL-12.decision showed the checkmark on Cluster. One contact opened Models by Host. A vertical scroll exposed Prefill TPS and Eval TPS. Clef, Laya and Nemotron 3.5 Decision were distinct rows. Unknown inventory did not offer downloads. No qualifying measurements appeared. Back returned to the previous list position.
- The floating microphone covered part of the last Eval TPS row at the bottom scroll limit. The narrow desktop reproduction put the final table edge at y=718 while PTT began at y=648. TestMatrixClearance failed before the correction and passed afterward for top and bottom tabs. A physical candidate recheck is pending.
- The phone returned to Projects. The local list was visible while the remote read ran. No model operation, setup change, credential prompt or recording was requested.

## Follow-up on the upgraded Pixel 4a

The 0.1.181 records above describe the original installation. Use these later results for the individual checks they cover. They span different builds and sessions.

| Surface | Later physical evidence | Remaining comparison |
| --- | --- | --- |
| Projects and Files | [Concurrent editing](../../journal/2026-12-24.md#physical-concurrent-edits-and-withdrawal) preserved the reviewed draft and verified owner bytes. The [six-minute watch](../../journal/2026-12-25.md#six-minute-files-watch-on-02102) sampled 180 owner changes. [Two displays](../../journal/2026-12-25.md#two-physical-files-observers-and-withdrawal-on-02102) removed the listing on registration withdrawal. | Distinguish a registration being removed from a signed user-role change during an active watch. |
| Cluster | [One Research result](../../journal/2026-12-25.md#same-research-result-across-physical-networks) retained its ID and digest across direct and routed access. [Two refreshes](../../journal/2026-12-26.md#pixel-cluster-refresh-traffic) increased traffic on all three worker paths. | Repeat after the worker itself changes endpoint. Aggregate socket counts cannot identify each request. |
| Models by Host | [Restart and cancellation](../../journal/2026-12-25.md#physical-transfer-restart-and-cancellation-on-02107) reached both displays. The [Pixel counters](../../journal/2026-12-26.md#signed-pixel-transfer-counters) matched the recorded source and partial byte counts. | Measure simultaneous client and server cost during transfer. A retained cancellation cannot supply that measurement. |
| Settings | [Command directory](../../journal/2026-12-25.md#pixel-cluster-gears-and-command-directory) showed matching installed and published versions on 0.2.83 and navigated to Projects. [0.2.113](../../journal/2026-12-26.md#02113-delivery) passed installed digest and launch checks. | Repeat capability changes on a fresh installation with separate authorization. Preserve the existing phone data. |
| Discovery | [Six returns](../../journal/2026-12-26.md#pixel-discovery-across-repeated-background-transitions) reopened discovery on 0.2.112. [Screen sleep](../../journal/2026-12-26.md#pixel-screen-sleep-and-locked-wake) withdrew discovery through locked wake on 0.2.113. | Check the listener after foreground unlock and compare authenticated background traffic separately. |
| Chat terminals | [Pixel Global approval](../../journal/2026-12-26.md#pixel-global-clipboard-and-compact-approval) confirmed Copy, Paste and a single landscape approval. [Pixel Project retries](../../journal/2026-12-26.md#pixel-relay-retries-on-02115) required manual reopening during packet loss. | Repeat keyboard visibility after [0.2.116 delivery](../../journal/2026-12-26.md#02116-delivery) in both scopes. |
