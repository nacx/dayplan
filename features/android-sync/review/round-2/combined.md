## Reviewer: combined
## Scope checked
- Round 2 range `0eede0e..c91dba4` (one commit, `fix(android-sync): review round 1`): all 10 changed files in `/Users/nacx/src/dayplan/.factory/features/android-sync/review/round-2/diff.patch`. I checked each fix against the round-1 fix items FX-1 to FX-4.
- Code I read beyond the diff:
  - `SyncDriver.kt` in full: `follow`, `stopLive`, and how `collectLatest` cancels then joins.
  - `SyncScreen.kt` `Unpaired`/`Paired`.
  - `SyncViewModel.kt`: every place that sets or clears `errorOffersAllow`.
  - `MainActivity.kt` pairing wiring.
  - `NsdBrowser.kt` in full.
  - Everything that uses the androidpeer ports: `Peer.kt` (`10.0.2.2:7544`) and the Makefile `android-peer` target.
- AC table: I re-checked the four ACs the fixes touch and carried the rest from round 1. Nothing outside the fixed code changed.
- Commands I ran:
  - `make android-test` (with JAVA_HOME, ANDROID_HOME and ANDROID_NDK_HOME set) → exit 0. Gradle reported `testDebugUnitTest` UP-TO-DATE at this HEAD, and `check-apk` returned ok.
  - `./gradlew :app:compileDebugAndroidTestKotlin` → exit 0, so the new `SyncScreenTest` case compiles.
  - `go build ./test/androidpeer` → ok.
- Not run by me: the device tests (`make android-test-device`) and `make test`/`lint`. The round-2 `checks.md` does not exist yet.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1–AC-6, AC-8–AC-11, AC-15–AC-17, AC-19–AC-27, AC-29, AC-30 | met (unchanged since round 1) | round-1 combined.md table; no code behind them changed this round |
| AC-7 | met | FX-2 resolved. `CameraQrSource`: a `closed` flag is set inside the main-executor runnable that `awaitClose` posts, and the provider listener (also on the main executor) returns early when the flag is set. If the listener runs first, `provider` is already set, so the later unbind releases the camera. If the close runs first, the bind is skipped. Both orders release the camera. No automated test, which is acceptable for a CameraX future race. |
| AC-12 | met | FX-3 resolved. Below API 34, `Search` queues found services, keeps one resolve in flight (`resolving`), and starts the next from both `onServiceResolved` and `onResolveFailed`, all under `lock` and checking `stopped`. `resolveService` is asynchronous, so holding `lock` while calling it cannot deadlock, and `offer` runs outside the lock. |
| AC-13 | met | `matches()` unchanged |
| AC-14 | met | `stop()` sets `stopped` under `lock`, so a late `onServiceFound` registers no callback. This also resolves the deferred PRAC-5 leak. |
| AC-18 | met | FX-1 resolved. `live = ready.handle` is now set before `withContext(io + NonCancellable) { startSync() }`. When the app leaves the foreground, `collectLatest` cancels the old block and waits for it to finish. Because of `NonCancellable`, that happens only after `startSync` returns; the `ready == null` branch then calls `stopLive()`, which sees `live` and calls `stopSync`. `SyncDriverTest.backgroundDuringStartStillStops` would fail on the old code: `live` stayed null and no "stop" was recorded. |
| AC-28 | met | FX-4 resolved. The CHOICES branch of `Unpaired` shows Allow (`SyncTags.ALLOW` → `actions.allowLan`) when `error != null && errorOffersAllow`. Scan failures reach CHOICES with `errorOffersAllow` set at `SyncViewModel.kt:193`. PASTE mode returns before this branch, so Allow is never shown twice. The new case `SyncScreenTest.ac28_allowAfterAFailedScan` covers it; it compiles, but I did not run it on a device. |

None of the four fix items needs to be raised again. I found no blocking or major problems in the fixes. Two folded-in deferred items are also handled:
- SEC-1 (androidpeer listening on every interface): both listeners now bind to `127.0.0.1`. The emulator reaches the host's loopback at `10.0.2.2`, which is the address `Peer.kt` uses.
- SEC-2 (keyboard on the paste field), partly: `KeyboardOptions(autoCorrectEnabled = false, KeyboardType.Uri, no capitalization)`.

### PRAC-1 [minor] Below API 14, a resolve still running at the deadline can make the next search's first resolve fail
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/sync/NsdBrowser.kt`, `Search.stop()` and `resolveNext()`.
- **Rule:** clean up per-client platform resources when a search stops.
- **Evidence:** `stop()` clears the queue but does not cancel a resolve already in flight. `stopServiceResolution` exists only on API 34+. Before Android 14 the platform allows one resolve per NsdManager client, and every search goes through the same `nsd` instance. So if the deadline passes mid-resolve and the core calls `discover` again before that resolve ends, the new search's first resolve fails with FAILURE_ALREADY_ACTIVE. `onResolveFailed` then drops that service without retrying, so the paired hub can be missed for that one attempt. This needs a resolve that takes about as long as the whole deadline, followed immediately by another discovery. That is rare, and the next trigger recovers.
- **Fix (optional):** in `onResolveFailed`, re-queue the service once when the code is `FAILURE_ALREADY_ACTIVE`. Otherwise, defer.

### TEST-1 [minor] The round-2 checks have not been recorded
- **Where:** `/Users/nacx/src/dayplan/.factory/features/android-sync/review/round-2/checks.md` does not exist.
- **Evidence:** I confirmed only the JVM unit tests and APK check (`make android-test`, exit 0), the instrumented-test compile, and the androidpeer build. The new `SyncScreenTest` case and the androidpeer change (loopback only, used by the instrumented sync tests) have not been run on the AVD.
- **Fix:** before DONE, record `make android-test-device` with `make android-peer` running, plus `make lint` and `make test`.

## Learnings candidates
- **Record a handle before starting it, under NonCancellable:** record the handle of a long-lived resource before the start call, and make the start non-cancellable. Then the teardown that `collectLatest` runs after joining the cancelled block always finds the handle. The test pattern: a fake start blocks, the trigger flips, the fake is released, then assert that stop was called.
- **NsdManager before Android 14:** one resolve per client, and there is no API to cancel one. Serialise resolves within a search, and remember that a resolve running at the deadline can collide with the next search's first resolve.

I have not given a verdict yet: the UX specialist is reviewing in parallel, and I'll give it once I have their report.
