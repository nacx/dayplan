# Plan: Android app skeleton (Go core AAR, bridge, Compose shell, build and CI)
Branch: android-skeleton · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-skeleton · Target: mobile

Green = what `project.md` → Toolchain lists: `make lint`, `make test`, `make check` (a clean tree),
`make breaking BREAKING_BASE=origin/mobile`. From slice 1 on, also `make android-test`, which needs the
local JDK/SDK/NDK. Run `make ui-build` once in the fresh worktree before lint/build. Long targets go to a
scratch log, never re-run while one is still going (learnings).

**Environment:**
- `JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"`
- `ANDROID_HOME=~/Library/Android/sdk`
- `ANDROID_NDK_HOME=$ANDROID_HOME/ndk/30.0.16248370`
- The AVD is `dayplan-spike`. Start it with `emulator -avd dayplan-spike -no-snapshot-save &` and wait
  for `adb wait-for-device`.

**Porting:** take the spike files with `git show spike/android:<path>`. Never cherry-pick
`go.mod`/`go.sum`/`tools/go.mod`; regenerate them with `go get` and tidy.

## Slice 0 — Contracts
- ACs: (none; contracts only)
- Goal: everything the test writer compiles against, with no behavior.
- Files:
  - `mobile/bridge/bridge.go`:
    - exported `LogSink`, `StreamListener`, `Response`, `Stream`, `Core`;
    - `Open(dbPath, deviceName string, log LogSink)`, `Call`, `StartStream`, `Cancel`, `StartSync`,
      `StopSync`, `SyncOnce`, `Close`;
    - the `Err*Message` consts.
    Each function returns `errors.New("not implemented")` or does nothing.
  - `mobile/bridge/tools.go` (`//go:build tools`, `_ "golang.org/x/mobile/bind"`).
  - `go.mod`/`go.sum`: `go get golang.org/x/mobile@v0.0.0-20261210021432-8278c22f72ca` (the version
    already in the module cache), then tidy.
  - `tools/go.mod`: `go get -tool -modfile=tools/go.mod golang.org/x/mobile/cmd/gomobile
    golang.org/x/mobile/cmd/gobind` at the same version.
  - `.golangci.yml`: a `mobile` depguard block (`files: ["**/mobile/**"]`) that denies Wails,
    `internal/adapter/{mdns,dockbadge,notify,apphttp}`, `internal/synchub` and `internal/syncworker`.
  - The `android/` Gradle project, ported from the spike:
    - wrapper with `distributionSha256Sum`;
    - `settings.gradle.kts`, root and app `build.gradle.kts` with Compose plugin/BOM/material3/
      activity-compose/lifecycle, JUnit and Compose ui-test deps, `namespace`/applicationId
      `dev.nacx.dayplan`, the debug `applicationIdSuffix ".debug"`, arm64 only, minSdk 26;
    - `gradle.properties`, an anchored `.gitignore` (no `app/gen` ignore; `.kotlin/` added);
    - a minimal manifest.
  - `android/buf.gen.yaml`: remote plugins pinned by version and revision; prefix
    `dev.nacx.dayplan.proto`; managed `java_multiple_files`; out `../android/app/gen`.
  - The `Makefile`:
    - `gen` gains the Android template;
    - `LICENSE_IGNORE` gains `android/app/gen/**`, `android/**/build/**`, `android/.gradle/**`,
      `android/.kotlin/**` and `android/app/libs/**`;
    - `test-unit` gains `./mobile/...`;
    - `GOMOBILE`/`GOBIND` vars.
  - The generated `android/app/gen/**`, committed.
  - Kotlin contracts in `android/app/src/main/java/dev/nacx/dayplan/`, with method bodies `TODO()`:
    - `core/`: `Transport.kt` (`Transport`, `TransportResponse`, `TransportListener`, `StreamHandle`),
      `CoreHandle.kt` (`CoreHandle`, `Opened`), `CoreState.kt`, `CoreHolder.kt`, `BridgeHttpClient.kt`,
      `GoTransport.kt`, `GoCore.kt`, `LogcatSink.kt`;
    - `shell/`: `ShellUiState`/`ShellViewModel.kt`, `ShellScreen.kt` (an empty composable),
      `MainActivity.kt`;
    - `ui/theme/Theme.kt` (`DayplanTheme`);
    - `DayplanApp.kt`.
    They compile against the AAR classes, so the AAR is built in this slice too (by hand, or with the
    slice 1 target if convenient).
  - `test/acceptance/android-skeleton/README.md` listing AC-1 to AC-25 and where each is tested.
- Done when:
  - `make lint`, `make test` and `make check` pass (the bridge stub compiles; the Kotlin gen is
    committed and current);
  - `./gradlew :app:compileDebugKotlin` succeeds with a hand-built AAR;
  - `make breaking BREAKING_BASE=origin/mobile` is clean.

## Slice 1 — Toolchain: AAR and APK from make
- ACs: AC-22 (partial), AC-24
- Goal: the riskiest plumbing first, proven on the stub bridge (CGO env leak, gobind on PATH, x/mobile
  in the module).
- Files:
  - `Makefile`, new `##@ Android` section:
    - a `$(GOBIND)` file rule building `bin/tools/gobind`;
    - `android-aar` (`PATH=bin/tools:$PATH env -u CGO_CFLAGS -u CGO_LDFLAGS -u MACOSX_DEPLOYMENT_TARGET
      gomobile bind …`);
    - `android-apk`;
    - `android-test` (`go test -race ./mobile/...`, `gradlew testDebugUnitTest`, `android-apk`; the
      `check-apk.sh` hook comes in slice 5);
    - `android-test-device`, which excludes `@Perf`.
  - `clean` gains the Android outputs as plain `rm`.
  - The header comment drops "macOS only".
  - The Android targets check for `JAVA_HOME`/`ANDROID_HOME`/`ANDROID_NDK_HOME` and fail with a clear
    message if they're missing.
- Unit tests to add: none (plumbing).
- Done when:
  - `make android-apk` produces `android/app/build/outputs/apk/debug/app-debug.apk` from a clean tree
    with no global gomobile/gobind;
  - a shell with `JAVA_HOME`, `ANDROID_HOME` and `ANDROID_NDK_HOME` unset still passes
    `make lint test check` (AC-24);
  - `make check` is clean.
- Depends on: 0

## Slice 2 — Bridge transport and lifecycle
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-12 (streams, calls, store part)
- Files:
  - `mobile/bridge/bridge.go`:
    - `Open`: `sqlite.Open(WithClock)` → `core.New(WithLogger)` → `connectapi.NewHandler` → mux,
      `OpenMillis`;
    - the closed gate: core ctx, a WaitGroup and the stream registry;
    - `Close` order per the design.
  - `mobile/bridge/transport.go`:
    - `writer`, `newRequest` (ctx from the core ctx) and the header lines, from the spike;
    - panic recovery in `Call` (a 500 Connect internal error response) and in the stream goroutine;
    - `Cancel` non-blocking and idempotent; `OnEnd` exactly once.
  - `mobile/bridge/log.go`: `sinkHandler`, a nil sink means discard, and the open/failed/close log
    lines (Observability).
- Reuse: connectapi and the core as-is; the spike's transport.
- Unit tests to add (`mobile/bridge/*_test.go`):
  - header encode/decode, including a value with `: `;
  - `OnEnd` exactly once under Cancel+Close races;
  - panic recovery in `Call`;
  - `sinkHandler` levels and attributes.
- Acceptance tests to turn green: AC-1 to AC-8 and AC-12's stream and call parts.
- Done when: `make lint test check` pass and `make android-test` passes.
- Depends on: 0, 1

## Slice 3 — Bridge sync wiring
- ACs: AC-9, AC-10, AC-11, AC-12 (sync part)
- Files:
  - `mobile/bridge/wiring.go`: `noHub` (a wrapped `syncctl.ErrRole`), `noRemove` (nil), `noBrowser`,
    and `phone` Network (`syncclient.DeviceName(name, "Android phone")`).
  - `bridge.go`:
    - `syncclient.New(planner, store, WithLogger, WithClock)` and `planner.UseSyncer`;
    - `syncctl.New(...)` with `NewClientPort` and `WithLogger`/`WithClock`;
    - `syncctl.NewHandler` mounted on the mux;
    - `StartSync`/`StopSync`/`SyncOnce` behind the gate, mapping `ErrNotPaired`/`ErrRunning` to the
      message consts;
    - `Close` calls `syncer.Stop()` and `control.Close()`.
- Reuse: syncclient, syncctl, `syncwiring.go`'s pattern.
- Unit tests to add:
  - `BecomeHub` over `Call` answers `failed_precondition`;
  - `CreatePairingLink` is refused;
  - a blank device name gives "Android phone" (via `Pair` against `harness.NewSyncStack`, checking the
    worker's device list);
  - `SyncOnce` after `Close` returns `ErrClosedMessage`;
  - `StartSync` after `Close` is a no-op.
- Acceptance tests to turn green: AC-9, AC-10, AC-11, and AC-12 in full.
- Done when: `make lint test check` pass and `make android-test` passes.
- Depends on: 2

## Slice 4 — Kotlin core: transport, holder, application
- ACs: AC-13, AC-14, AC-17 (launch part)
- Files (`android/app/src/main/java/dev/nacx/dayplan/`):
  - `core/BridgeHttpClient.kt`, ported from the spike onto `Transport`:
    - the core executor;
    - envelope re-framing;
    - `Err*Message`/exceptions mapped to `ConnectException` (closed → `UNAVAILABLE`).
  - `core/GoTransport.kt`, `GoCore.kt`, `LogcatSink.kt` (slog level → `Log` priority, tag `dayplan`).
  - `core/CoreHolder.kt`:
    - `ensureOpen` (idempotent; reopens from `Failed`), IO dispatcher, `opens`;
    - the core-ready and core-failed log lines;
    - builds the generated `PlannerServiceClient`/`SyncControlServiceClient` over
      `ProtocolClient(BridgeHttpClient, ProtocolClientConfig(host = "http://dayplan.local",
      GoogleJavaLiteProtobufStrategy(), NetworkProtocol.CONNECT))`.
  - `DayplanApp.kt`: debug StrictMode first, `noBackupFilesDir` resolved in IO, `ensureOpen`.
  - The manifest's `android:name=".DayplanApp"` and `INTERNET`.
- Unit tests to add (`src/test`, JVM, with `FakeTransport`/fake `CoreHandle`):
  - re-framing across split and merged chunks;
  - header encode/decode;
  - error mapping;
  - `CoreHolder` (idempotent, reopen from `Failed`, `Failed(reason)` on a throwing `open`).
- Acceptance tests to turn green: instrumented AC-13 and AC-14 (`make android-test-device` on the AVD).
- Done when: `make android-test` passes, the AC-13/14 device tests pass, and `make lint check` pass.
- Depends on: 3

## Slice 5 — Shell screen, theme and packaging
- ACs: AC-15, AC-16, AC-17, AC-18, AC-19, AC-20
- Files:
  - `ui/theme/Color.kt` (the tokens mapping, with source lines in the header) and `Theme.kt`.
  - `shell/ShellViewModel.kt`:
    - `watchPendingCount` with resubscribe (1 s), `WhileSubscribed(5_000)`;
    - the date from an injected `Clock`, refreshed in `onResume`;
    - follows `CoreHolder.state`.
  - `shell/ShellScreen.kt`: the ready, empty, starting and failed renderings.
  - `shell/MainActivity.kt`: `enableEdgeToEdge`, `ensureOpen`, `collectAsStateWithLifecycle`.
  - `res/values/strings.xml`: the `tasks_today` plural, `no_tasks_today` and `core_failed`.
  - `res/xml/backup_rules.xml` and `data_extraction_rules.xml` (exclude everything); manifest
    `allowBackup=false`, label and icon.
  - Adaptive icon: `mipmap-anydpi-v26/ic_launcher{,_round}.xml` and vector
    `drawable/ic_launcher_{background,foreground,monochrome}.xml`, from `build/appicon.svg` (foreground
    scaled ~0.8 into the 66 dp safe zone).
  - `android/scripts/check-apk.sh` (`apkanalyzer` + `unzip -l`), hooked into `android-test`.
- Unit tests to add (JVM):
  - `ShellViewModel` (counts → state, resubscribe on end, date on resume, `Failed` → failure) with a
    fake `PlannerServiceClientInterface`.
- Acceptance tests to turn green: instrumented AC-15 to AC-18; AC-19 and AC-20 via `check-apk.sh`.
- Done when:
  - `make android-test` passes, the device tests pass, and `make lint check` pass;
  - the installed app (`adb install`) is launched on the AVD and the screen checked in both light and
    dark, as a real launch rather than only tests (user memory: verify the real app launch).
- Depends on: 4

## Slice 6 — Performance budgets
- ACs: AC-21
- Files:
  - `android/app/src/androidTest/.../Perf.kt` (the annotation);
  - `CorePerfTest.kt`: seed 10k tasks through `Core.call` `AddTask` into a temp DB, close, then 5×
    (`Open` → `OpenMillis`; first `GetSnapshot` page of 500 through the generated client), assert the
    medians ≤ 100 ms / ≤ 50 ms, and log the numbers;
  - `Makefile`: `android-perf`.
- Done when: `make android-perf` passes on the `dayplan-spike` AVD, with the numbers recorded in
  implementation-notes. `make android-test-device` excludes it.
- Depends on: 5

## Slice 7 — CI job
- ACs: AC-25, AC-22
- Files:
  - `.github/workflows/ci.yml`: an `android` job on ubuntu-latest:
    - checkout, the setup action with `node: "false"`;
    - `actions/setup-java@v4` (temurin 21, cache gradle);
    - `sdkmanager --install "ndk;30.0.16248370" "platforms;android-37" "build-tools;37.0.0"` with
      `ANDROID_NDK_HOME` exported;
    - `make android-test`.
    `ci-checks` gains `android` in `needs` and its cancelled check.
  - `.github/actions/setup/action.yml`: cache `~/.cache/buf`.
- Done when:
  - the YAML is validated (`actionlint` if available, else a careful read);
  - the job runs green on the branch's PR CI. Pushing needs the user, so it is verified after the PR
    opens; locally, `make android-test` in a clean clone is the proxy.
- Depends on: 5

## Slice 8 — Docs and ADR
- ACs: AC-23 (verification), plus Rollout lines
- Files:
  - `docs/adr/0038-android-composition-and-build.md`;
  - the status lines of ADRs 0028, 0036 and 0012 ("amended by 0038: …");
  - `docs/architecture.md`: the intro, the composition row with `mobile/bridge`, and the
    SyncControlService row ("local UI, in process on Android");
  - `android/README.md`: prerequisites, targets, AVD, the retry note.
  - The roadmap note for `android-sync` stays in the learnings inbox, not here.
- Verification for AC-23: edit a proto comment, run `make gen` without committing → `make check` fails
  on `android/app/gen`; revert. Record it in checks.
- Done when: `make lint test check` pass and the docs are consistent with the design.
- Depends on: 7

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 to AC-8 | 2 (bf5f82b), verified with the acceptance tests d8a6de1 |
| AC-9, AC-10, AC-11 | 3 (191e414) |
| AC-12 | 2 + 3 |
| AC-13, AC-14 | 4 (63b9531), on the AVD |
| AC-15, AC-17, AC-18 | 5 (a449ad3), on the AVD |
| AC-16 | 5 + fix 32a3048 |
| AC-19, AC-20 | 5 (check-apk.sh) |
| AC-21 | 6 (779d5fe), `make android-perf`: 59 ms / 26 ms |
| AC-22 | 1 (local); CI run on the PR |
| AC-23 | 8 (scripted probe, implementation-notes) |
| AC-24 | 1, re-checked at the end of build |
| AC-25 | 7 (c9cf4e5); CI run on the PR |
