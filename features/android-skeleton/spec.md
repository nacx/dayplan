# Android app skeleton (Go core AAR, bridge, Compose shell, build and CI)
Source: ADR 0028 (`docs/adr/0028-android-shell.md`), local branch `spike/android` (e96d83f, 5f12475), mobile roadmap feature 9 · Size: large · Format: full

## Problem
dayplan gets an Android app that runs the Go core on the phone (ADR 0028). A spike showed that the
pieces work: gomobile AAR, an in-process Connect transport, and connect-kotlin. But it predates eight
features of core changes. It is missing the HLC clock wiring (#66) and the sync client (#71/#73), and it
has no app shell, no build targets and no CI. Every later Android feature (10–16, and a new
`android-sync`) needs a foundation that stays in step with the Mac's composition. That foundation must
also be checked by CI, so later features change only Kotlin.

## Goals
- A `mobile/bridge` Go package. It is a composition root that wires the core like `main.go` does:
  the HLC clock, the store, the planner handler, and the sync client bound to the core. It exposes them
  to Kotlin as an in-process HTTP transport (unary calls and server streams), plus the sync client's
  controls. The bridge knows nothing about individual planner RPCs.
- An Android app (`android/`). The `Application` opens one core per process. A `BridgeHttpClient`
  drives the generated connect-kotlin client unchanged. A minimal Material 3 Compose shell shows today's
  date and the live pending count for today.
- A reproducible toolchain. Tools are pinned (gomobile/gobind in `tools/go.mod`, run with
  `go tool -modfile`; Gradle wrapper; AGP 9.5; KGP 2.4; NDK r30). `make` targets build the AAR,
  generate Kotlin/Java from `api/`, assemble the APK, and run the unit, host and instrumented tests.
- A required `android` CI job.

## Non-goals
- **Product screens.** No task list, no editing, and no reminders or alarms. Those are features 10–16:
  Today view (10), editing (11), alarms and notifications (12), gestures (13), calendar (14), details
  (15) and widget (16).
- **Android sync UX:** QR pairing scan, the `NsdManager` discoverer, the triggers (foreground, after a
  write, WorkManager) and a sync status screen. They belong to a **new roadmap feature `android-sync`**,
  placed after `android-today`. Here the sync client is wired, and stays idle while unpaired.
- Hub mode on the phone (`synchub`/`syncctl`). The phone is never a worker.
- The 3-option visual design prototype. The shell is a placeholder; the options start with feature 10.
- Battery measurement and real-device budgets: ADR 0028's open gate, since no device is available.
- 32-bit and x86 ABIs, release signing, and Play Store publishing.
- An optimistic overlay store in Kotlin (feature 11).

## Behavior

### Bridge (Go, `mobile/bridge`)
- **Open.** `Open(dbPath)` opens (or creates) the replica at `dbPath`. It wires the same stack as
  `main.go`:
  - the system clock, fed to the store's HLC;
  - the SQLite store;
  - the core, with a logger;
  - the planner Connect handler;
  - a sync client over the core and the store, bound to the core as its `Syncer` (ADR 0037).
  It returns a `Core`, or an error whose message says why it failed. Opening never touches the network.
- **Unary calls.** `Core.Call(method, path, headers, body)` serves one request through the planner
  handler in process. It returns the status, the response headers and the body. Headers cross in both
  directions as `Name: value` lines. Connect errors come back as Connect error responses, never as a Go
  panic or a gomobile exception.
- **Server streams.** `Core.StartStream(method, path, headers, body, listener)` returns a stream
  handle. The listener receives, in this order:
  1. the response headers once;
  2. each chunk of the body as it is written;
  3. exactly one end, with an error if the stream failed.
  `Cancel` ends the stream, and the listener then receives its end. A byte slice the caller passes is
  copied before the call returns ("copy what you keep").
- **Sync controls.** Kotlin can reach the sync client: start and stop its loop, run one pass now, read
  its status, pair from a pairing request, and unpair. Status covers the state (unpaired, syncing,
  offline, unauthorized), the last success, the last error and the pending count. While unpaired the
  client makes no network calls. Pairing state lives in the replica's database (ADR 0035). **Design
  decides the shape:** gomobile methods on the bridge, or the existing `SyncControlService` over the
  same transport. Both satisfy this spec.
- **Close.** `Core.Close()` does three things: it stops the sync client, ends every open stream (each
  listener gets its end), and closes the store. A call after `Close` gets an error response, not a
  crash.
- **Logs.** The core and the sync client log through `slog` to logcat under the tag `dayplan`.
  Nothing is written to a log file on Android.

### App (Kotlin, `android/`)
- **Identity.**
  - applicationId `dev.nacx.dayplan`; the debug build is `dev.nacx.dayplan.debug`, so both can be
    installed side by side.
  - Label "dayplan".
  - An adaptive launcher icon derived from the macOS icon.
  - Generated proto Java package prefix `dev.nacx.dayplan.proto`.
  - minSdk 26 and arm64-v8a only.
- **One core per process.** The `Application` opens the core once. The DB is at a fixed path in
  app-private storage that is excluded from cloud backup and device transfer, because it holds the sync
  device token and, later, the key. Activities share that core; WorkManager jobs and alarm receivers
  will too, in later features. Recreating an activity (rotation, theme change) does not reopen it.
  Opening the core never runs on the main thread.
- **Transport.** `BridgeHttpClient` implements connect-kotlin's `HTTPClientInterface` over the bridge.
  Kotlin calls the generated `PlannerService` client unchanged. A call never runs the core on the
  caller's thread. The streamed chunks are re-framed into one Connect envelope per message.
- **Shell screen.** It is a single screen.
  - *Ready:*
    - today's date, in the device's locale;
    - the **pending count**: `WatchPendingCount`, the same number as the Mac's Dock badge, meaning
      top-level tasks that are not done, planned today or carried over;
    - the count's caption pluralizes ("1 task today", "3 tasks today").
    The count follows every change, from this app or a merged sync, and the day rollover, without user
    action.
  - *Empty:* a count of 0 shows "No tasks today".
  - *Starting:* before the core is ready, the screen shows the date and no count. There is no spinner
    and no blocking (tenet: never wait).
  - *Core failed:* if the core can't open (unreadable or corrupt DB, or no space), the screen says
    "dayplan couldn't open its data" with the error's reason. Nothing else is shown except one line on how to retry ("Close and reopen dayplan to try again.", added in review r1) and the app does
    not crash. The user retries by reopening the app.
  - *Stream dropped:* if the count stream ends while the app is in the foreground, the app resubscribes
    and the screen keeps the last value meanwhile.
  - The date is recomputed whenever the screen resumes.
- **Theme.** A Material 3 color scheme mapped from `ui/src/styles/tokens.css` (accent, surfaces,
  text), for light and dark. It follows the system setting and uses no dynamic color. Edge-to-edge,
  with the system bars respected.

### Toolchain and CI
- **Make targets.** All of them run on macOS with Android Studio's JBR, the SDK and NDK r30:
  - build the AAR (`gomobile bind`, arm64 only);
  - generate the Kotlin/Java code from `api/` (buf, plugins pinned by version);
  - assemble the debug APK;
  - run the Android unit tests and the bridge's Go tests;
  - run the instrumented tests on a connected emulator or device (on demand, local only);
  - run the local performance check.
  The existing targets (`make build`, `test`, `lint`, `test-e2e`) need no Android toolchain.
- **Generated code.**
  - The generated Kotlin/Java is committed, and `make check` regenerates it: an API change without
    regenerated Android code fails `make check`.
  - The AAR and the Gradle outputs are built, never committed (git-ignored).
  - License headers cover the new Go and Kotlin sources.
- **CI.** An `android` job runs on pushes to `main`/`mobile` and on PRs. It sets up the JDK, the SDK
  and NDK r30, builds the AAR, assembles the APK, and runs the Android unit tests and the bridge's Go
  tests. It is required by `ci-checks`. Instrumented tests do not run in CI.
- **Lint.** `mobile/...` is linted by `make lint`, and the Go unit test target covers it.

## Acceptance criteria

Bridge, as host Go tests through the bridge's exported API:

- **AC-1** Open creates and reopens a replica
  - Given no file at `dbPath`, when `Open(dbPath)` is called and a task is added with `Call`
    (`AddTask`), then `Close` and `Open(dbPath)` again, then `GetSnapshot` for that day returns the task.
  - Given a path in a directory that doesn't exist or isn't writable, `Open` returns an error with a
    non-empty message, and no panic.
- **AC-2** Unary call round trip
  - Given an open core, when `Call` sends a Connect unary `AddTask` with proto or JSON encoding and the
    headers `Content-Type` and `Connect-Protocol-Version: 1`, then it returns status 200, a
    `Content-Type` response header, and a body that decodes to the added task.
- **AC-3** Connect errors cross as Connect errors
  - When `Call` sends an `AddTask` with an empty title, then the response is a Connect error with code
    `invalid_argument`.
  - When it calls an unknown path, the response is HTTP 404.
  - Neither case returns a Go error or panics.
- **AC-4** Headers cross as lines
  - Given request headers passed as `Name: value` lines (several lines, and a value containing `: `),
    the handler sees each header with its full value.
  - The response headers come back in the same form, one line per value.
  *(Amended at build: no handler reads a custom header, so end to end the lines are observed through
  Connect's own headers (encodings, content type, protocol version); a value containing `: ` is
  checked by the bridge's unit test.)*
- **AC-5** Server stream lifecycle
  - Given an open core, when `StartStream` opens `WatchChanges`, then the listener gets the headers,
    then the baseline message.
  - After a `Call` adds a task, the listener gets a message whose `upserted` contains that task.
  - After `Cancel`, the listener gets exactly one end, and no data after it.
- **AC-6** Copy what you keep
  - Given `StartStream` called with a request body slice, when the caller overwrites that slice right
    after `StartStream` returns, then the stream still serves the original request: the baseline
    arrives, and the stream does not fail with a decode error.
- **AC-7** Concurrent use
  - Given an open core, 8 goroutines each make 100 `Call`s while 4 streams are open and then cancelled.
  - Every call succeeds and every stream ends exactly once.
  - The test passes under `-race`.
- **AC-8** Writes are stamped by the replica's clock
  - Given an open core, when a task is added with `Call`, then the replica's outbox holds that task's
    writes, stamped with a hybrid-clock stamp whose wall time is the system clock's (±5 s) and whose
    replica is this replica's ID.
  - Observed through the sync path of AC-10, or the store, read in the test.
- **AC-9** Sync is idle while unpaired
  - Given a fresh replica opened by the bridge, when sync status is read, then the state is unpaired.
  - Starting the sync loop makes no network request.
  - Asking for one pass now returns a "not paired" error.
  *(Amended at build: a fresh replica knows no worker, so "no network request" is checked on a replica
  paired and then reset with `ResetSync`, over a quiet window.)*
- **AC-10** Pair and sync through the bridge
  - Given a sync worker running in the test (the real worker package, TLS) and a pairing code from it,
    when the bridge pairs with that worker's URL, fingerprint and code, and the sync loop is started,
    then a task added with `Call` reaches the worker within 5 s.
  - A task pushed to the worker by a second replica appears in the bridge's `GetSnapshot` within 5 s.
  - Sync status shows the syncing state, with a last success.
- **AC-11** The late-reminder hold is bound
  - Given a bridge replica paired with a worker that is unreachable, and a reminder already overdue
    when the core opens, when `WatchReminders` is streamed, then the overdue reminder is not delivered
    before the first sync attempt has ended.
  - Once that attempt fails, the reminder is delivered, marked late: the ADR 0037 hold, released.
    *(Amended at design: the hold applies where reminders are consumed, which is `WatchReminders`;
    `WatchNextReminder` never consumes.)*
- **AC-12** Close ends everything cleanly
  - Given an open core with 2 open streams and a started sync loop, when `Close` is called, then each
    listener gets exactly one end and the sync loop stops (no request after `Close` returns).
  - A `Call` after `Close` returns an error response or error, not a panic.
  - `Open(dbPath)` succeeds again.

App, as instrumented tests on the emulator unless marked:

- **AC-13** One core per process
  - Given the app launched, when the activity is recreated (configuration change), then the core is
    not opened again: one open logged per process.
  - The DB file is in app-private storage, at the same path across launches. Data added in one launch
    is there in the next.
  *(Amended at build: instrumented tests share one process, so "the next launch" is a second core
  opened on the app's private path, which sees the task the app's core added.)*
- **AC-14** Generated client over the bridge
  - Given the `Application`'s core, when the generated `PlannerService` client is called via
    `BridgeHttpClient` for a unary call (`AddTask`, then `GetSnapshot`), and for a server stream
    (`WatchChanges`: baseline, then a live change, then cancel), then each succeeds.
  - A Connect error (empty title) surfaces as a connect-kotlin `ConnectException` with code
    `INVALID_ARGUMENT`.
- **AC-15** Shell shows the live pending count
  - Given no tasks, when the app starts, then the screen shows today's date and "No tasks today".
  - When 3 tasks for today are added through the client, the screen shows "3 tasks today" within 1 s,
    with no user action.
  - After one of them is completed, it shows "2 tasks today".
  - A task added for tomorrow doesn't change the count.
  - A single task shows "1 task today".
- **AC-16** Core-failed state
  - Given the app's DB path holds a file that is not a SQLite database, when the app starts, then the
    screen shows "dayplan couldn't open its data" and a non-empty reason, and the process does not
    crash.
- **AC-17** Never blocks the main thread
  - Given a debug build with StrictMode's thread policy (disk and network, penalty death) on the main
    thread, when the app launches, shows the count and updates it after an added task, then no
    violation occurs.
- **AC-18** Theme follows the system
  - Given the system in dark mode, the shell's background and text use the dark scheme mapped from
    `tokens.css`; in light mode, the light one.
  - Switching the system setting while the app is open restyles it, keeping the count.
- **AC-19** Backup excludes the replica
  - (Manifest check, unit or build test.) The app's backup and data-extraction rules exclude the
    database and its `-wal`/`-shm` from both cloud backup and device transfer.
- **AC-20** Identity and ABI
  - (Build test or check on the assembled APK.) The debug APK has applicationId
    `dev.nacx.dayplan.debug`, label "dayplan", minSdk 26 and an adaptive icon. Its native libraries
    are only `arm64-v8a`.
  - The release variant's applicationId is `dev.nacx.dayplan`.
- **AC-21** Performance budgets (local, on the `dayplan-spike` AVD)
  - Given a replica with 10,000 tasks, the core opens and loads in ≤ 100 ms (median of 5).
  - The first 500-task `GetSnapshot` page through connect-kotlin takes ≤ 50 ms (median of 5).
  - Run by a dedicated make target, not by CI.

Toolchain:

- **AC-22** One-command builds
  - Given a clean checkout on macOS with Go, the Android SDK, NDK r30 and Android Studio's JBR, the
    make targets build the AAR, assemble the debug APK and run the Android unit and bridge tests, all
    succeeding, with no globally installed gomobile.
  - gomobile runs via `go tool -modfile`.
- **AC-23** `make check` guards the generated Android code
  - Given a proto change regenerated for Go/TS but not for Android, `make check` fails on the stale
    Android code. After `make gen`, it passes.
- **AC-24** Mac toolchain unaffected
  - On a machine with no JDK, SDK or NDK, `make lint`, `make test`, `make check` and `make build`
    behave as before.
  - `make check`'s Android codegen needs only buf, as `make gen` already does.
- **AC-25** CI job
  - `.github/workflows/ci.yml` has an `android` job: AAR, APK, unit and bridge tests.
  - `ci-checks` requires it, so a failing Android build fails `ci-checks`.

## Edge cases & errors
| Case | Behavior | AC |
|------|----------|----|
| DB dir missing or unwritable | `Open` returns an error with a reason | AC-1 |
| Corrupt DB at app start | core-failed screen, no crash | AC-16 |
| Empty or invalid request through the bridge | Connect error response | AC-3 |
| Unknown RPC path | HTTP 404 | AC-3 |
| Caller reuses the body buffer | stream unaffected | AC-6 |
| Concurrent calls and streams | all succeed, race-free | AC-7 |
| Call after Close | error, no panic | AC-12 |
| Unpaired replica | sync idle, no network | AC-9 |
| Worker unreachable while paired | hold released after the failed attempt | AC-11 |
| Count stream ends while foreground | resubscribe, keep the last value | Behavior (unit test in design) |
| Day rollover while open | the count updates (core stream); the date refreshes on resume | AC-15 (count); date: Behavior |
| Activity recreation | no second core | AC-13 |
| Low storage or disk full on open | core-failed screen | AC-16 (same path) |
| Process killed | the next launch reopens; SQLite WAL recovery is the store's | out of scope |

## Open questions
- **Sync control shape.** Bridge gomobile methods, or `SyncControlService` served over the same
  transport (it exists for the Mac panel, and includes hub commands the phone must refuse). Owner:
  design. The user picked "gomobile methods" in the interview, before this alternative was raised; the
  design gate confirms.
- **Roadmap entry for `android-sync`.** Owner: the conductor, at the learn phase. The brain is
  read-only during the feature, so it is recorded in the learnings inbox.

## Users & scenarios
- **Developer (now).** Builds and installs the app with make. Sees today's pending count, the same
  number as the Mac's badge for the same data. Adds tasks via the generated client in tests. Every
  later Android feature starts from this.
- **Later features.**
  - `android-today` adds screens over the same client.
  - `android-sync` drives the sync controls without touching Go.
  - `android-alarms` reuses the bound `Syncer` and `WatchNextReminder`.

## Rollout & migration
- **New code only.** `mobile/`, `android/`, Makefile targets, a CI job, `tools/go.mod` (gomobile,
  gobind), and `go.mod` (`golang.org/x/mobile`).
- **Module changes are regenerated, not cherry-picked.** The spike's `go.mod`, `go.sum`,
  `tools/go.mod` and `tools/go.sum` changes conflict with current `mobile`, so they are regenerated
  with `go get` / `go mod tidy`.
- **The Mac app is unaffected.** It has no schema change and no API change (`make breaking` is clean
  against `origin/mobile`).
- **Docs.**
  - `docs/architecture.md`: `main.go` stops being the only composition root, so the bridge is added.
    The intro still says "macOS desktop app"; it gains an Android line.
  - ADR 0028: the status line notes the `dev.nacx.dayplan` prefix. The ADR names `app.dayplan` only
    implicitly, through the spike's `buf.gen.yaml`.
  - The Makefile's "macOS only" header is updated.
- **After merge.** The main checkout runs `/factory:onboard refresh`, so the brain learns the
  Kotlin/Android conventions.

## Observability & success metrics
Each of these log lines is traced to a logger call in build and review, like an AC:
- **On open:** one line with the DB path and the open time in ms.
- **On a failed open:** one line with the error.
- **Sync client lines:** as on the desktop (ADR 0035: start, stop, first error, recovery), with
  `dayplan` as the logcat tag.
- **On close:** one line.
- **The Kotlin app:** on core-ready and on core-failed, one line each with the reason, under the same
  tag.
- **Success:** AC-21's budgets hold, and the `android` CI job is green on `mobile`.

## Security & privacy considerations
- **The DB is protected.**
  - The DB holds the sync device token (and, from feature 17, the key). It lives in app-private storage
    and is excluded from backup and device transfer (AC-19).
  - The store's `0600` on pair (ADR 0035) still applies.
- **No network surface.** The bridge opens no TCP port; its transport is in-process only (ADR 0028).
  The sync client's TLS pinning is unchanged.
- **Logs.** No task titles or notes in logs (ADR 0037's logging rule): IDs and counts only.
- **Supply chain.**
  - The new dependencies are pinned: gomobile/gobind (`tools/go.mod`), the Gradle wrapper (with its
    checksum), AGP, KGP, connect-kotlin, protobuf-javalite, coroutines and Compose versions, and the buf
    remote plugins by version.
  - CI downloads the SDK and NDK from Google's official sources.
