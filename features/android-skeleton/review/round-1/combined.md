## Reviewer: combined
## Scope checked
- Read `context.md`, `checks.md`, `spec.md` (the AC table below was written before I opened `design.md`), `settled.md`, `implementation-notes.md`, and the parts of `design.md` on sync shape, lifecycle and tests.
- Code read in full: everything that isn't generated (`mobile/bridge/*`, every Kotlin source under `android/app/src/main`, the Gradle files, the manifest, resources, `check-apk.sh`, the Makefile, `ci.yml`, `.golangci.yml`, the ADR and architecture changes).
- Tests skimmed: the JVM unit tests, the instrumented tests and the acceptance tests.
- Compared the bridge's wiring with `main.go:88-138` and `syncwiring.go`, and checked `internal/core/pending.go`: watchers get the latest value and are never blocked.
- `android/app/gen/**` is checked only for being current, which `make check` already did (exit 0).
- **connect-kotlin 0.10.0:** I decompiled `ProtocolClient.stream` with javap. Stream results go into `Channel(1)` through `channel.send`. `receiveClose` runs `cancelStream`, which calls `Channel.close`.
- **Commands run:** I copied `android/` (no build outputs) to the scratchpad. There I added the probe test `HangProbeTest.kt` and ran `./gradlew --offline :app:testDebugUnitTest`.
  - At HEAD the probe fails: the producer is still blocked in `onData` 3 s after `receiveClose`.
  - With the fix sketched in PRAC-1, all 15 JVM tests pass, the probe included.
  - Nothing in the worktree was modified.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | pass | `bridge.go` `Open`; `TestAC1_OpenCreatesAndReopensAReplica`; `make test` green |
| AC-2 | pass | `serveUnary`; `TestAC2_UnaryCallRoundTrip` (proto and JSON) |
| AC-3 | pass | the mux answers 404 for an unknown path; Connect errors come back as response bodies; `TestAC3_…` |
| AC-4 | pass (as amended) | `encodeHeaders`/`decodeHeaders` (cut at the first `:`); `TestAC4_…`, unit `TestHeaders` |
| AC-5 | pass | `serveStream` and `writer.end` (one end only); `TestAC5_…` |
| AC-6 | pass | `StartStream` copies the body; `TestAC6_…` |
| AC-7 | pass | the `enter`/`inflight` gate; `TestAC7_…` under `-race` |
| AC-8 | pass | `sqlite.WithClock(clock)`; `TestAC8_…` |
| AC-9 | pass (as amended) | `SyncOnce` maps `ErrNotPaired`; `TestAC9_…` |
| AC-10 | pass | syncctl served on the bridge mux; `TestAC10_…` against a real worker |
| AC-11 | pass | `planner.UseSyncer(syncer)`; `TestAC11_…` |
| AC-12 | pass | `Close`: cancel, then `shutdown` (syncer.Stop, control.Close), then wait, then close the store; `TestAC12_…` |
| AC-13 | pass (as amended) | `CoreHolder.ensureOpen` is idempotent; `OneCoreTest` (device run in checks.md) |
| AC-14 | pass | `BridgeHttpClient` and `Framer`; `GeneratedClientTest` (see PRAC-1 for cancelling while a message is pending) |
| AC-15 | pass | `ShellViewModel` follows `WatchPendingCount`; plurals resource; `ShellTest.ac15` |
| AC-16 | pass | `ShellScreen` shows only the failure text and reason; `ShellTest.ac16` |
| AC-17 | pass | debug StrictMode with penalty death; `flowOn(calls)`; `ShellTest.ac17` |
| AC-18 | pass | `DayplanTheme` (system dark setting, no dynamic color); `ThemeTest` |
| AC-19 | pass | manifest and both rules files; `check-apk.sh` |
| AC-20 | pass | `build.gradle.kts`, abiFilters, adaptive icon; `check-apk.sh` (release id checked by grep, noted) |
| AC-21 | pass | `CorePerfTest`: 59 ms and 26 ms medians (checks.md) |
| AC-22 | pass | `GOMOBILE` via `go tool -modfile`, gobind built into `bin/tools`; `make clean && make android-test` exit 0 |
| AC-23 | pass | `make gen` runs the Android template; `make check` fails on a dirty tree; the probe is recorded in the notes (manual, the mechanism is structural) |
| AC-24 | pass | lint, test and check run with JAVA_HOME, ANDROID_HOME and ANDROID_NDK_HOME unset, exit 0 (checks.md) |
| AC-25 | pass (pending its first CI run) | the `android` job is listed in `ci-checks` `needs` and in the cancelled check |

Observability:
- Traced to logger calls: "core open" (path, ms), the failed-open lines "open database" / "load core", "core closed", Kotlin's "core ready" / "core failed: reason", and the sync client lines (`syncclient.WithLogger`).
- No titles are logged.

### PRAC-1 [major] Cancelling a stream while a message is pending blocks the Go stream forever, so `Core.Close` then hangs
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/core/BridgeHttpClient.kt`, `Framer.onData`/`onHeaders`/`onEnd` (`runBlocking { onResult(...) }`) and `stream(...).onReceiveClose`.
- **Rule:** a cancelled stream must end, and its end must reach the listener (spec Behavior, "Server streams" and "Close"). A blocking callback must never be left without a way to be released.
- **Evidence:**
  - connect-kotlin 0.10 delivers stream results through a `Channel(1)` with a suspending `send`. `receiveClose` runs `cancelStream`, which only calls `Channel.close`.
  - kotlinx's documented rule is that closing a channel does not abort a send that is already suspended.
  - Failure scenario:
    1. The core flushes two envelopes while the consumer hasn't taken the first. The second `send` suspends inside `runBlocking`, on the Go goroutine's `OnData` callback, which holds `writer.mu`.
    2. The collector is cancelled. For example, `WhileSubscribed(5_000)` stops after the app goes to the background, or a later screen leaves. The `finally` calls `receiveClose()`, and `h.cancel()` cancels the Go context.
    3. Cancelling the context can't unblock a goroutine that is stuck inside the Kotlin callback. The goroutine never returns, and its `inflight` entry never ends.
    4. The next `Core.Close()` waits on `inflight.Wait()` forever. The goroutine and a `dayplan-core` thread also leak.
  - Reproduced on the JVM with the real generated client and a `FakeTransport` that sends three envelopes and then calls `receiveClose()`: the producer is still blocked after 3 s.
  - `WatchPendingCount` sends few messages, so the shell rarely hits this. But this transport is the foundation for `WatchChanges` in features 10–16, where bursts are normal.
- **Fix:**
  - Give each stream a `kotlinx.coroutines.Job`. `onReceiveClose` cancels it (under `lock`, before `h?.cancel()`).
  - `Framer` takes that job. It runs each delivery as `runBlocking(job) { if (job.isActive) onResult(r) }` and catches `CancellationException`, so nothing is thrown back into the gomobile callback.
  - Verified in the scratch copy: with this change, all existing JVM tests and the probe pass.
  - Add the probe as a unit test in `BridgeHttpClientTest`: a fake transport sends more envelopes than the channel holds, `receiveClose()` is called, and `onData` must return within a timeout. Confirm it fails without the job cancel.

### PRAC-2 [minor] The CI `check` job now pulls buf's remote plugins on every run (noted in passing; the infra specialist owns this)
- **Where:** `Makefile` `gen` (second `buf generate --template ../android/buf.gen.yaml`) and `.github/actions/setup/action.yml` (the cache only covers the `api/buf.lock` modules).
- **Evidence:** `make check` in CI now needs the BSR remote plugin service, which rate-limits unauthenticated callers. This is a flakiness risk, not a correctness bug. The user picked remote plugins at design (settled).
- **Fix:** none required now. If CI flakes, add a `BUF_TOKEN` secret.

## Learnings candidates
- **A blocking callback bridged into a Kotlin channel needs a cancellable delivery.** This applies to any in-process transport that delivers stream data from a blocking foreign callback (gomobile, JNI) into a coroutine channel with `runBlocking { channel.send }`.
  - `Channel.close`, which connect-kotlin's `receiveClose` uses, does not abort a send that is already suspended. The producer thread blocks forever, and on the Go side `Close`'s in-flight wait hangs.
  - Bind each delivery to a per-stream `Job` that is cancelled on receive-close, and swallow the `CancellationException` before it reaches the foreign callback.
  - Test it with a consumer that stops reading while two or more messages are pending.
  - Source: android-skeleton r1 PRAC-1.

(Specialists this round: security, ux, infra. The verdict follows once their reports are in.)
