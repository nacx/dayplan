# Plan: Android sync (QR pairing, NSD discovery, sync triggers, status)
Branch: android-sync · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-sync · Target: `mobile`

**Green** = `make lint`, `make test`, `make check` (clean tree), and for any slice touching `android/` or
`mobile/`: `make android-test` (bridge Go tests, JVM unit tests, APK checks). Slices with instrumented tests
also run `make android-test-device` on the `dayplan-spike` AVD (local only, like android-today). Run one
feature's e2e/acceptance by package path, never a bare slug (learnings). `make breaking
BREAKING_BASE=origin/mobile` stays clean (no proto change). Commits by explicit pathspec only (the test
writer shares the worktree).

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every new type and signature compiles, behaviour stubbed.
- Files:
  - `mobile/bridge/bridge.go`: `NsdDiscoverer` interface; `Open(dbPath, deviceName, zone, log, nsd NsdDiscoverer)`
    (nsd ignored for now); `Core.SyncNow(timeoutMs int64) error` returning `"not implemented"`;
    `LinkInfo` struct, `ParseLink(text) (*LinkInfo, error)` stub; constants `ErrUnauthorizedMessage`,
    `ErrSyncTimeoutMessage`, `ErrNotALinkMessage`, `NsdServiceType = "_dayplan-sync._tcp"`,
    `NsdTXTFingerprint = "fp"` (re-pointed to `synclink` in E1); update `Open` callers
    (`mobile/bridge/*_test.go`, `test/acceptance/android-skeleton/helpers_test.go`) to pass `nil`.
  - `android/…/core/CoreHandle.kt` (+ `syncNow`, `parseLink`), `core/LinkInfo.kt`, `GoCore.kt`
    (`openGo(…, nsd: NsdDiscoverer?)`, forwarding `syncNow`/`parseLink` to the AAR), `CoreHolder` open
    seam type unchanged (DayplanApp passes a lambda).
  - `android/…/sync/`: `ForegroundSource`, `SyncJobs`, `QrSource` interfaces; `SyncUiState`/`Pairing`
    types; `SyncLabels.kt` signatures (`SyncTone`, `StatusLine`, `statusLine`, `relativeTime`, `joinError`)
    returning `TODO()`-free placeholders (empty strings) so JVM tests compile and fail.
  - Test fakes: `core/Fakes.kt` `FakeHandle.syncNow/parseLink` (recorded, scriptable).
  - `test/acceptance/android-sync/doc.go` + `README.md` listing AC-1…AC-30 with where each is tested.
- Done when: green (`make android-test` included).

## Slice E1 — Extract advertisement names to synclink
- ACs: none (refactor)
- Goal: `synclink.ServiceType`, `TXTVersion`, `TXTWorkerID`, `TXTFingerprint`; `internal/synchub/hub.go`
  uses them (keeps its exported names as aliases if anything imports them); bridge constants point at them.
  `internal/adapter/mdns` keeps its own constant (stdlib-only leaf) with a comment naming synclink.
- Existing call sites migrated: `synchub/hub.go:39-47` and its tests.
- Done when: existing tests green, no behaviour change; green.
- Depends on: 0

## Slice 1 — Serialised passes and SyncNow
- ACs: AC-21, AC-25, AC-26
- Files: `internal/adapter/syncclient/{client,loop}.go` (pass semaphore `chan struct{}`, ctx-aware on both
  paths; `SyncOnce` records its cancel, `Start` cancels it), `mobile/bridge/bridge.go` (`SyncNow`: state
  check → `SyncOnce(ctx deadline)` → on `ErrRunning` wait `Attempt`/deadline/Close; error mapping incl.
  `ErrUnauthorizedMessage` for `SyncOnce` too).
- Reuse: `syncclient.SyncOnce(ctx)`, `Attempt`, `ErrRunning`/`ErrUnauthorized`/`ErrNotPaired`.
- Unit tests to add: syncclient — two concurrent `SyncOnce` never overlap (store call trace); `Start`
  during a hanging `SyncOnce` → loop pass begins ≤ ~1 s; `Stop` while the loop waits for the semaphore
  returns ≤ ~1 s; `SyncOnce` waiting on the semaphore honours its deadline. Bridge — `SyncNow` clamps,
  maps not paired/unauthorized/timeout/closed.
- Acceptance tests to turn green: AC-21 (SyncNow ends ≤ deadline against a hanging proxy, status records
  the failure), AC-25 (revoked → `ErrUnauthorizedMessage`, then no request from SyncNow/StartSync), AC-26
  (Go part: SyncNow while the loop runs joins a pass and returns nil; the new task reaches the replica).
- Done when: green (`go test -race` on syncclient and the bridge).
- Depends on: 0

## Slice 2 — NSD discovery seam and ParseLink
- ACs: AC-3, AC-8, AC-10, AC-11, AC-12, AC-13, AC-14, AC-15
- Files: `mobile/bridge/nsd.go` (`nsdAdapter`: timeout from `ctx.Deadline()`, goroutine + `select`,
  `host:port` lines → `https://` URLs via `net.JoinHostPort`, junk dropped), `bridge.go` (`Open` passes
  `syncclient.WithDiscovery` when nsd ≠ nil; `ParseLink` via `synclink.Parse`, addresses as the client
  will try them, no code/key).
- Reuse: `syncclient` session order and `LastURL`; `synclink.Parse`/`URLs`; `syncfake.Bus.Discover`;
  `harness.NewMac`/`NewSyncStack`; android-skeleton acceptance helpers (`open`, `join`, `pairingLink`,
  `setupLink`, `workerCalls`).
- Unit tests to add: nsdAdapter — IPv4/IPv6/junk lines, ctx cancel returns at once and drops the late
  result, deadline → `timeoutMs`; ParseLink — pair/setup/whitespace/oversize/not a link.
- Acceptance tests to turn green (Go, `test/acceptance/android-sync/` with a fake `NsdDiscoverer` over
  `syncfake.Bus`): AC-3 (phone data + desktop data merge), AC-8 (Go part: ParseLink addresses), AC-10
  (setup link → first device, key held), AC-11 (Go part: JoinWorker codes for the four failures), AC-12
  (moved hub found by NSD, next attempt uses it first), AC-13 (other worker's fp ignored, no token sent),
  AC-14 (Discover called only during failing attempts, each ≤ 3 s, never while unpaired), AC-15 (order).
- Done when: green.
- Depends on: E1, 1

## Slice 3 — Status wording, glyph and colors
- ACs: AC-23, AC-24
- Files: `sync/SyncLabels.kt` (port of `ui/src/lib/sync.ts statusLine`, `time.ts relativeTime`, phone
  variants, `joinError`), `res/values/strings.xml` ("Sync" group, plurals), `today/Glyphs.kt` (`Sync`,
  16 viewport), `ui/theme/Color.kt` (`extras.syncOk`, `extras.errorBg`, both themes).
- Reuse: `today/Labels.kt` precedent and `LabelsTest`.
- Unit tests to add: `SyncLabelsTest` table (every row of design's wording table, plural boundaries,
  relative time edges, tones).
- Acceptance tests to turn green: AC-23/AC-24 wording parts (JVM).
- Done when: green.
- Depends on: 0

## Slice 4 — Sync screen shell, header entry, Today ⇄ Sync
- ACs: AC-1, AC-23, AC-24, AC-25, AC-26, AC-27
- Files: `sync/SyncViewModel.kt` (WatchSyncStatus with resubscribe/backoff, minute ticker, Sync now with
  in-progress dedupe, unpair confirm → `ResetSync`, Pair again), `sync/SyncScreen.kt` (option A: app bar +
  back, status block, grouped rows, `InlineConfirm`, unpaired choices, removed state), `sync/SyncEntry.kt`
  (tone tint, attention dot, TalkBack label), `today/TodayScreen.kt` (`syncEntry` slot in Ready only),
  `shell/MainActivity.kt` (`rememberSaveable` screen, `BackHandler`).
- Reuse: `TodayViewModel` stream/ticker patterns, `TodayAcceptanceTest` FakeCore, `CoreHolder.clientConfig()`.
- Unit tests to add: `SyncViewModelTest` (FakeCore: status states → UI state, Sync now dedupe AC-26,
  unpair confirm/cancel AC-27, removed → Pair again AC-25).
- Acceptance tests to turn green: AC-1 (instrumented: entry, opens unpaired page), AC-23/24 (instrumented
  header + page, attention mark announced), AC-25/26/27 (JVM VM).
- Done when: green; `make android-test-device` for the new instrumented specs.
- Depends on: 3

## Slice 5 — Host test peer
- ACs: none (test infra for 6–8)
- Files: `test/androidpeer/main.go` (worker on `0.0.0.0:<port>` via `syncworker`, a seeded desktop
  replica as first device, HTTP control on another port: `GET /link` fresh pairing link with address
  `10.0.2.2:<port>`, `GET /tasks`, `POST /add`, `POST /revoke`, `POST /hang`), `Makefile` (`android-peer`
  target; `android-test-device` documents it), `android/app/src/androidTest/.../sync/Peer.kt` client.
- Reuse: `test/acceptance/harness` (`NewSyncStack`, `Desktop`), `syncworker`, `synclink`.
- Unit tests to add: peer smoke test (Go) — link pairs a bridge replica and `/add` reaches it.
- Done when: green; `make android-peer` runs and answers `/link`.
- Depends on: 2

## Slice 6 — Pairing by paste and by tapped link
- ACs: AC-2, AC-8, AC-9, AC-11
- Files: `SyncViewModel` (paste text, `parseLink`, `JoinWorker`, error mapping, already-paired notice,
  `fillFromLink`), `SyncScreen` paste mode (field, addresses, in-place error, Pair progress),
  `AndroidManifest.xml` (VIEW BROWSABLE `dayplan://pair|setup`, `singleTop`), `MainActivity`
  (`onCreate`/`onNewIntent` → Sync screen + `fillFromLink`), LAN-permission request hook stubbed (slice 9).
- Unit tests to add: VM paste/join outcomes, link while paired, text kept on failure, cleared on success.
- Acceptance tests to turn green: AC-2 (instrumented with the peer, first pass on pairing via a
  temporary `startSync` call from the VM after join; replaced by the driver in 7), AC-8 (instrumented VIEW
  intent, no join until Pair), AC-9, AC-11 (wording, JVM).
- Done when: green; instrumented specs pass with `make android-peer` running.
- Depends on: 4, 5

## Slice 7 — SyncDriver: foreground live loop
- ACs: AC-16, AC-17, AC-18, AC-22, AC-29
- Files: `sync/SyncDriver.kt`, `sync/ProcessForeground.kt` (ProcessLifecycleOwner), `DayplanApp.kt`
  (composition: driver start), `app/build.gradle.kts` (`lifecycle-process`); remove slice 6's temporary
  `startSync`.
- Unit tests to add: `SyncDriverTest` (fake foreground/holder/jobs/status: paired+foreground → start +
  schedule; background → stop, unsubscribe, keep job; unpaired/unauthorized → stop + cancel; no stream
  in background; idempotent; core calls off main).
- Acceptance tests to turn green: AC-16/17 (instrumented with the peer), AC-18 (JVM driver + Go: no Watch
  after StopSync), AC-22 (JVM driver + Go calls = 0), AC-29 (StrictMode run + `make android-perf` paired
  to a hanging peer: first screen budget unchanged).
- Done when: green.
- Depends on: 6

## Slice 8 — Background job
- ACs: AC-19, AC-20, AC-21
- Files: `sync/SyncWorker.kt`, `sync/WorkManagerJobs.kt` (unique periodic `dayplan-sync`, 15 min,
  CONNECTED, KEEP), `DayplanApp` wiring, `build.gradle.kts` (`work-runtime-ktx`, `work-testing` for
  androidTest), backup rules checked for the WorkManager DB.
- Unit tests to add: worker decision logic behind a small pure function (Ready/Failed/foreground/
  unauthorized → action) on the JVM.
- Acceptance tests to turn green: AC-19/20 (instrumented `TestDriver`: forced run pulls from the peer;
  scheduled after restart; cancelled on unpair/revoke; rescheduled on pair), AC-21 (instrumented: peer
  `/hang` → run ends ≤ 60 s, `Result.success`, status failure recorded).
- Done when: green.
- Depends on: 1, 7

## Slice 9 — NsdBrowser and local network access
- ACs: AC-12, AC-14, AC-28
- Files: `sync/NsdBrowser.kt` (NsdManager discover/resolve, `matches()` pure, IPv4 first, bounded,
  stops in `finally`, no-op without ACCESS_LOCAL_NETWORK on 37+), `DayplanApp` (`openGo(…, nsd)`),
  manifest (`ACCESS_LOCAL_NETWORK`), `SyncScreen`/VM (request on Scan/Paste on 37+, Allow in the join
  error and the paired hint, `lanDenied` fact).
- Unit tests to add: `NsdBrowserTest` (matching TXT fp case-insensitively, other fp ignored, IPv4
  preference, timeout returns "" — NsdManager behind a tiny internal seam).
- Acceptance tests to turn green: AC-28 (instrumented on an API 37 AVD: requested on Scan/Paste, deny →
  Allow message; nothing requested on API ≤ 36), AC-12/14 Kotlin parts (JVM). Real NSD discovery with
  the Mac hub: **human check** on the user's phone.
- Done when: green.
- Depends on: 2, 6

## Slice 10 — QR scanning
- ACs: AC-4, AC-5, AC-6, AC-7
- Files: `sync/QrScanner.kt` (CameraX Preview + ImageAnalysis, ZXing `QRCodeReader`, bound only while
  composed), `sync/CameraQrSource.kt`, `SyncScreen` scan mode (viewfinder, notice, camera-denied state +
  settings link), manifest (`CAMERA`, `uses-feature camera required=false`), `build.gradle.kts` (CameraX,
  `com.google.zxing:core`), `android/scripts/check-apk.sh` (assert no `com/google/android/gms` classes).
- Unit tests to add: VM scan outcomes (dayplan link → join + scanner closed; other content → notice,
  keeps scanning); ZXing decode of a generated QR bitmap (JVM).
- Acceptance tests to turn green: AC-4/5 (instrumented with `FakeQrSource`), AC-6 (instrumented, deny via
  UiAutomator/`pm revoke`), AC-7 (instrumented: source subscribed only while the viewfinder shows; never
  a camera request without Scan). Real camera scan of the Mac QR: **human check**.
- Done when: green; APK check passes.
- Depends on: 6

## Slice 11 — Seed removal, ADR and docs
- ACs: AC-30
- Files: delete `android/app/src/debug/**` seed (receiver, `Seed.kt`, debug manifest entry),
  `androidTest/.../today/SeedTest.kt`; `android/README.md` (seed section → pairing with a Mac / the peer;
  NSD/camera human checks), `android/scripts/check-apk.sh` (seed assertions removed),
  `test/acceptance/android-today/README.md` (AC-21 struck through; AC-23 human check reworded without the
  seed); `docs/adr/0040-android-sync-triggers-and-discovery.md` (+ "amended by 0040" on 0038 and 0030's
  status lines); `docs/architecture.md` bridge/Android lines if they list the bridge API.
- Acceptance tests to turn green: AC-30 (APK check: no seed receiver; README).
- Done when: green; `make check` clean.
- Depends on: 10

## Expected-failing tracker
All Go acceptance tests (test/acceptance/android-sync, cd0e73e) were green at HEAD when they landed
(slices 1–3 already in); Kotlin JVM/instrumented tests landed with their slices.

| AC | Turned green in slice |
|---|---|
| AC-1 | 4 |
| AC-2 | 6 (VM) · 6 (instrumented, peer) |
| AC-3 | before (pre-existing behaviour; Go acceptance) |
| AC-4 | 10 |
| AC-5 | 10 |
| AC-6 | 10 (UI states; real denial manual) |
| AC-7 | 10 |
| AC-8 | 2 (Go) · 6 (UI) |
| AC-9 | 6 |
| AC-10 | 2 |
| AC-11 | before (codes) · 6 (wording) |
| AC-12 | 2 (Go) · 9 (Kotlin; real NSD human) |
| AC-13 | 2 |
| AC-14 | 2 (Go) · 9 (Kotlin) |
| AC-15 | 2 |
| AC-16 | 7 |
| AC-17 | 7 |
| AC-18 | 1 (Go) · 7 |
| AC-19 | 8 |
| AC-20 | 8 |
| AC-21 | 1 (Go) · 8 |
| AC-22 | 7 |
| AC-23 | 3 · 4 |
| AC-24 | 3 · 4 |
| AC-25 | 1 (Go) · 4 |
| AC-26 | 1 (Go) · 4 |
| AC-27 | 4 |
| AC-28 | 9 (manual on AVD API 37) |
| AC-29 | StrictMode throughout; perf at the final toolchain |
| AC-30 | 11 |
