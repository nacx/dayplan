# Round 1 verdict: FIX
The fix brief has four verified items. Two are races that break what the spec promises: the live loop can keep running in the background (AC-18), and the camera can stay on after Cancel (AC-7). The third is a discovery bug on Android below 14 (AC-12/13). The fourth comes from the UX specialist: after a failed scan, the error says local network access is off but offers no Allow button (AC-28). Every check is green except one device-test failure that also fails on the base commit. All other findings are minor and deferred.

## Fix brief
### FX-1 (from PRAC-1) Backgrounding during `startSync` leaves the live loop running
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/sync/SyncDriver.kt`, `follow()`.
- **Problem:** `withContext(io) { ready.handle.startSync() }` runs before `live = ready.handle`. If the app leaves the foreground during that call, `collectLatest` cancels the block. Go's `Start` still completes, but `withContext` then throws `CancellationException`, so `live` is never set. `stopLive()` sees `live == null` and does nothing. The loop and its Watch stream keep running in the background until the next foreground.
- **Expected outcome:** once `startSync` has been called, a later stop always reaches `stopSync`. Either set `live` before the call, or run the start-and-record step under `NonCancellable`.
- **Test:** add a `SyncDriverTest` case. A fake `startSync` blocks until foreground becomes false; assert that `stopSync` is called afterwards.

### FX-2 (from PRAC-2) Camera stays bound if the viewfinder closes before CameraX finishes initialising
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/sync/CameraQrSource.kt`, `codes()`.
- **Problem:** on the first scan in a process, `ProcessCameraProvider.getInstance` may not have completed yet. If the user cancels before it does, `awaitClose` posts an unbind that does nothing (`provider` is still null). The future's listener then binds the camera to the activity lifecycle. The camera stays on, on the sync page and on Today, until the activity stops.
- **Expected outcome:** once the flow has closed, the camera is never left bound. For example, keep a `closed` flag on the main thread, set it in `awaitClose`, and skip the bind in the listener when it is set (or unbind right after binding).

### FX-3 (from PRAC-3) NSD resolves aren't serialised below Android 14
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/sync/NsdBrowser.kt`, the `PlatformBrowser.resolve` branch for API < 34.
- **Problem:** `resolveService` is called for every `onServiceFound`. Before Android 14 the platform allows one resolve per client at a time and fails a concurrent one with `FAILURE_ALREADY_ACTIVE`. Nothing retries a failed resolve. With two `_dayplan-sync._tcp` services on the LAN, the paired hub's resolve can fail while the other worker's is in flight, and the attempt reports offline.
- **Expected outcome:** on API < 34, found services are queued and resolved one at a time. The next resolve starts from `onServiceResolved` or `onResolveFailed`, until there is a match or the deadline passes. The class KDoc already promises this.

### FX-4 (from ux UX-1) A failed scan's error offers no Allow button
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/sync/SyncScreen.kt`, the CHOICES branch of `Unpaired` (around line 137).
- **Problem:** after a failed scan the screen returns to CHOICES. With local network access denied on Android 17+, an unreachable hub gives `errorOffersAllow = true` and the error says local network access is off. The CHOICES branch only renders `ErrorText` and never shows the Allow button, which is rendered only in `PasteLink`.
- **Expected outcome:** when `pairing.errorOffersAllow` is set, the CHOICES branch renders the Allow `TextButton` wired to `actions.allowLan`, as `PasteLink` does.
- **Test:** add a UI test (a `SyncScreenTest` case) for this state.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-4 | minor | The "pairing succeeded" log line has no device ID | Observability polish; worth folding in while touching `SyncViewModel` |
| PRAC-5 | minor | A late `onServiceFound` can leak a ServiceInfoCallback (API ≥ 34) | Narrow race; can share FX-3's stopped flag if convenient |
| combined UX-1 | minor | A tapped link doesn't ask for local network access first | Recoverable: the join failure offers Allow; AC-28 names only Scan and Paste |
| combined UX-2 | minor | No feedback for a link opened while removed; edited text keeps the old link's addresses | Edge polish |
| SEC-1 (both) | minor | androidpeer control API and worker listen on every interface | Dev-only binary with throwaway data; binding to 127.0.0.1 is a one-line change worth doing |
| SEC-2 | minor | Paste field leaves keyboard learning and autocorrect on | Defense in depth; the link already passes through the clipboard |
| ux UX-2 | minor | Choices stay tappable while a scanned link joins | Unconfirmed; existing guards cover part of it |
| ux UX-3 | minor | Unpair confirmation isn't announced to TalkBack | Accessibility polish |
| ux UX-4 | minor | Viewfinder has no TalkBack description | Optional |
| TEST-1 | minor | AC-29 perf run paired to a hanging peer isn't recorded | Off-main-thread design plus StrictMode cover the risk; record one run |

## Rejected
None.

## Learnings candidates
- **Cancelled `withContext` loses the handle:** a coroutine that starts a long-lived resource inside `withContext` and records its handle afterwards loses the handle on cancellation (the result is discarded). Record the handle first, or start under `NonCancellable`.
- **Platform callbacks after teardown:** async callbacks (the CameraX provider future, NsdManager listeners) can fire after the consumer has torn down. Guard each with a closed flag checked on the callback's thread; tests with fakes can't catch these races.
- **NsdManager below Android 14:** it resolves one service per client at a time, so resolves must be serialised.
- **Error actions on every screen:** an error that offers an action ("with Allow") must render that action on every screen that can show it. Scan shares the join path but shows its failure on the choices screen.
- **Dev peers bind to loopback:** dev or test peers that serve secrets or mutating endpoints bind to 127.0.0.1. The emulator reaches the host's loopback through 10.0.2.2.
- **Kotlin stack pack:** none exists yet. It should carry a Security section (IME flags on fields holding secrets, exported intent filters, permissions requested only from user actions, debug-only network config).
