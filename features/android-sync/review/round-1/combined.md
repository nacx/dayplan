## Reviewer: combined
## Scope checked
I read the full feature range 760e9e3..0eede0e: the Go changes (syncclient pass semaphore and SyncOnce takeover, bridge SyncNow/ParseLink/nsdAdapter, the synclink advert constants), every new or changed Kotlin main file under `sync/`, `core/`, `shell/MainActivity.kt` and `DayplanApp.kt`, the manifests, the acceptance README and the test inventory. I compared `SyncLabels` against `ui/src/lib/sync.ts`. I ran `git diff cd0e73e..HEAD -- test/acceptance/android-sync`: only the README changed, so no acceptance test was weakened. I ran `go test -race -count=3 ./internal/adapter/syncclient/ ./mobile/bridge/` and both passed. I did the spec pass before opening design.md. I left the security and UX areas to their specialists and noted only what I saw in passing.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `SyncViewModel.entry` → `MainActivity` `syncEntry` (shown only when Ready), `SyncEntry` opens `Screen.SYNC`; `statusLine(null)` gives "Set up sync" |
| AC-2 | met | `PasteLink` → `SyncViewModel.pair` → `JoinWorker`; the driver starts the loop when the status turns paired (`SyncDriver.follow`) |
| AC-3 | met | the Go client's first pass after Join; `TestAC3_PairingPushesThePhonesData` |
| AC-4 | met | `QrScanner` → `scanned` → `pair("scan")`; the mode goes to CHOICES, which releases the camera |
| AC-5 | met | `scanned` sets `scanNotice` and makes no join call (`SyncViewModel.kt` scanned) |
| AC-6 | met | `rememberLanAccess` camera launcher → `CameraDenied.DENIED/PERMANENTLY` → `QrScanner` shows the denied view with Paste (+ Settings) |
| AC-7 | partially met | the camera is bound only while `QrScanner` is composed, but a fast cancel can leave it bound (PRAC-2) |
| AC-8 | met | `MainActivity.take` → `fillFromLink` (waits for the core, uses `parseLink`, PASTE mode, `fromLink`); no join until Pair |
| AC-9 | met | `fillFromLink` / `pair` check `currentStatus` → `alreadyPairedNotice`, shown in `Paired` |
| AC-10 | met | bridge Join with a setup link; `TestAC10_…` |
| AC-11 | met | `pair` refuses non-links via `parseLink` without a call; `joinError` covers the codes; the text is kept on failure |
| AC-12 | met on API ≥ 34; partially met below | `nsdAdapter` → `NsdBrowser`; resolves on API < 34 aren't serialised (PRAC-3) |
| AC-13 | met | `matches()` compares the fingerprint case-insensitively; the pinned TLS covers every address |
| AC-14 | met | `PlatformBrowser.find` stops discovery in `finally` and the latch ends on a match; small leak race noted in PRAC-5 |
| AC-15 | met | Go session order; `TestAC15_AddressOrder` |
| AC-16 | met | `SyncDriver` combine(foreground, Ready) → `startSync` |
| AC-17 | met | the Go loop pushes local writes; instrumented `TriggersTest` |
| AC-18 | met, with a race | `collectLatest` with ready == null → `stopLive`; a cancel during `startSync` leaks the loop (PRAC-1) |
| AC-19 | met | `WorkManagerJobs` (15 min, CONNECTED, KEEP), `SyncWorker` → `syncNow(60 s)`, always `Result.success()` |
| AC-20 | met | the driver schedules/cancels on status; the worker cancels on `UNAUTHORIZED_MESSAGE` |
| AC-21 | met | `RUN_MS = 60_000`; bridge deadline → offline failure recorded; `success()` |
| AC-22 | met | the driver never starts the loop unpaired; `NsdBrowser` is only called from a pass |
| AC-23 | met | `statusLine` matches `ui/src/lib/sync.ts`; `minutes(clock)` ticker; live stream |
| AC-24 | met | `attention` comes from the core; the mark and the TalkBack text come from `entryDescription` |
| AC-25 | met | `Removed` state with Pair again; bridge `SyncNow` refuses unauthorized; the driver stops the loop and cancels the job |
| AC-26 | met | `syncingNow` CAS; the bridge joins the loop's pass through `Attempt` (which kicks it) |
| AC-27 | met | in-place confirm → `ResetSync`; the driver stops the loop and cancels the job |
| AC-28 | met (manual verification) | `rememberLanAccess.thenChoose` asks before Scan and Paste; `errorOffersAllow`; `LanHint`. A tapped link isn't asked (minor UX-1) |
| AC-29 | met | every core call runs off the main thread (driver on io/Default, VM on `calls`/`io`); StrictMode stays on; cold start measured by hand |
| AC-30 | met | the receiver and seed are deleted, the debug manifest no longer declares them, check-apk covers it |

### PRAC-1 [major] Backgrounding while `startSync` is in flight leaves the live loop running in the background
- Where: `android/app/src/main/java/dev/nacx/dayplan/sync/SyncDriver.kt` `follow()` (`withContext(io) { ready.handle.startSync() }; live = ready.handle`)
- Rule: AC-18, spec Triggers ("When the app leaves the foreground, the live loop and its Watch stream stop"), ADR 0028 battery.
- Evidence: `withContext` cancels promptly. If `collectLatest` cancels the block because foreground became false while `startSync()` runs on IO, the Go `Start` still completes. `withContext` then throws `CancellationException` on return, so `live` is never set. The next block calls `stopLive()`, finds `live == null` and returns. The Go loop and its Watch stream keep running in the background until the process dies or the app returns to the foreground (where the idempotent `Start` and `live =` heal it). The window is small: startSync plus two dispatches, hit when the user backgrounds just as the first paired status arrives. The leak is unbounded when it happens.
- Fix: record the handle before the call (`live = ready.handle` first), or run the start under `NonCancellable`, so `stopLive` always sees a loop that may have started. Add a `SyncDriverTest` case: a fake `startSync` that blocks until the foreground flips to false, then assert that `stop` is called.

### PRAC-2 [major] The camera can stay bound after the viewfinder closes, when it closes before CameraX finishes initializing
- Where: `android/app/src/main/java/dev/nacx/dayplan/sync/CameraQrSource.kt` `codes()` (`future.addListener { provider = … bindToLifecycle(owner, …) }` vs `awaitClose { …execute { provider?.unbind(shown, analysis) } }`)
- Rule: AC-7 ("after the viewfinder is cancelled … the camera is not in use"), spec Security ("the camera runs only while the viewfinder is shown").
- Evidence: on the first Scan in a process, `ProcessCameraProvider.getInstance` is not complete yet. If the user presses Cancel or Back before it completes, `awaitClose` runs first and posts an unbind with `provider == null`, which does nothing. The future then completes and its listener binds the camera to the activity's lifecycle (`LocalLifecycleOwner`). The camera stays active, with the privacy indicator lit, on the sync page and on Today, until the activity stops. `ScanTest.ac7` uses a fake `QrSource`, so it can't catch this.
- Fix: keep a main-thread `closed` flag set in `awaitClose`, and skip the bind in the listener when it is set (or unbind right after binding). Both run on the main executor, so no lock is needed.

### PRAC-3 [major] On Android below 14, NSD resolves are started concurrently, so a second service's resolve fails and the paired hub can be missed
- Where: `android/app/src/main/java/dev/nacx/dayplan/sync/NsdBrowser.kt` `PlatformBrowser.resolve` (the `else` branch: `nsd.resolveService(info, …)` called from each `onServiceFound`). The class KDoc itself says "one at a time below Android 14", but the code doesn't serialise.
- Rule: spec Discovery and the edge case "Another worker on the LAN | ignored by fingerprint" (AC-12/AC-13); minSdk is 26.
- Evidence: before Android 14, the platform NsdService accepts one resolve per client at a time and answers a concurrent one with `FAILURE_ALREADY_ACTIVE`. `onResolveFailed` is `Unit` and nothing retries. With two `_dayplan-sync._tcp` services on the LAN (a Mac hub and a home-server worker, both in the spec's scenarios), worker B may be found first. A's resolve then fails while B's is in flight, nothing matches, and the attempt goes offline although the hub is on the network. No test exercises `PlatformBrowser`.
- Fix: below API 34, queue the found services and resolve one at a time, starting the next from `onServiceResolved`/`onResolveFailed`, until the deadline or a match.

### PRAC-4 [minor] The "pairing succeeded" log line has no device ID
- Where: `SyncViewModel.pair` (`"pairing succeeded ($via)"`)
- Rule: spec Observability ("pairing … succeeded (device ID)"); learning "Observability lines are traced like ACs".
- Evidence: every other listed line is present (live started/stopped, NSD started/matched/no match/stopped/no access, job scheduled/cancelled/run result, unpaired, sync now / background outcome). This one lacks the device ID, which is in the JoinWorker response or the status.
- Fix: log the device ID from the JoinWorker response.

### PRAC-5 [minor] A late `onServiceFound` can register a ServiceInfoCallback that is never unregistered
- Where: `NsdBrowser.kt` `PlatformBrowser.find` `finally` / `resolve` (API ≥ 34)
- Evidence: `onServiceFound` runs on NsdManager's thread. A SERVICE_FOUND delivered after the `finally` has unregistered `callbacks` (stop is asynchronous) adds and registers a new callback that nothing removes, so it keeps resolving while idle (AC-14). The race window is narrow.
- Fix: set a `stopped` flag in `finally` under the same lock, and skip or immediately unregister callbacks registered after it.

### UX-1 [minor] A tapped link opens the paste field without asking for local network access (Android 17+)
- Where: `SyncViewModel.fillFromLink` / `MainActivity` `LaunchedEffect(link)`
- Rule: spec Pairing ("requested when pairing starts … before any join call"). AC-28 names only the Scan and Paste taps.
- Evidence: an opened link goes straight to PASTE mode. Without the permission, Pair fails as unreachable and then offers Allow (`errorOffersAllow`), so the user can recover. This is left to the UX specialist to weigh.
- Fix: request it through `lan.thenChoose`-style logic before the first join from a link (for example, on Pair when `fromLink`).

### UX-2 [minor] A link opened while removed gives no feedback; edited link text keeps showing the old link's addresses
- Where: `SyncViewModel.fillFromLink` (sets `alreadyPairedNotice`, which `SyncUiState.Removed` never renders); `setText` keeps `link` when `fromLink` even after the text changes.
- Fix: show the notice (or the pairing choices) in Removed, and re-parse or drop `link` when the text changes.

### SEC-1 [minor] The test peer's control API listens on every interface (in passing; security owns this)
- Where: `test/androidpeer/main.go:83,93` (`:%d` for the worker and control ports)
- Evidence: an unauthenticated HTTP control API (`/link`, `/add`, `/revoke`) is reachable from the LAN while `make android-peer` runs. The emulator's 10.0.2.2 maps to the host's loopback, so binding 127.0.0.1 is enough.
- Fix: bind both listeners to 127.0.0.1 by default.

### TEST-1 [minor] AC-29's perf run with the phone paired to a hanging peer isn't recorded as done
- Where: `checks.md` (android-perf 5/5, pairing state not stated); `implementation-notes.md` slice 7 ("left for the final toolchain"); the README says "at review".
- Evidence: only the manual cold-start comparison (~885 vs ~930 ms) is recorded. The off-main-thread design and StrictMode make a regression unlikely.
- Fix: record one `make android-perf` run with the phone paired to the `/hang` peer in checks.md.

No ARCH or CONS findings. The bridge only imports leaf `synclink` (depguard holds). Product rules stay in Go (ParseLink, attention, discovery order). `Discovery` keeps gomobile out of `sync/`. The `keptStream`/`minutes` extraction removes the Today copy. The design's deviations are listed in `implementation-notes.md` and are sound. `SyncLabels` mirrors `ui/src/lib/sync.ts`; that duplication across stacks can't be avoided. The sync page's local button composables have no existing equivalent in `today/`.

## Learnings candidates
- A coroutine that starts a long-lived resource inside `withContext(...)` and records the handle afterwards loses the handle on cancellation (prompt cancellation discards the result). Record before the call, or start under `NonCancellable`, whenever a later step must stop it.
- Async platform callbacks (CameraX `ProcessCameraProvider` future, NsdManager listeners) can fire after the consumer's teardown. Each adapter needs a closed/stopped flag checked on the callback's thread, and a fake-only test cannot catch these races.
- NsdManager before Android 14 resolves one service per client at a time (`FAILURE_ALREADY_ACTIVE`), so a browser that may see several services must serialise its resolves.
