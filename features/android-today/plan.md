# Plan: Android Today view (read-only)
Branch: android-today · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-today · Mode: lean

**Green** means all of these pass:
- `make lint`
- `make test`, which includes `test/acceptance/android-today`
- `make check`
- `make breaking BREAKING_BASE=origin/mobile`
- `make android-test`: the bridge's Go tests, the JVM unit tests and `check-apk`.

UI slices also need `make android-test-device` on the `dayplan-spike` AVD, plus a launch of the installed APK in light and dark (learnings: real launches catch what fakes don't). `make android-perf` runs locally, in slice 7. A fresh worktree runs `make ui-build` once first.

Test layout:
- Go acceptance tests: `test/acceptance/android-today/`, with a `README.md` listing every AC and where it is tested. They use `harness.NewClientWith` and a settable clock, and each test function has a `// AC-n:` comment.
- Instrumented tests: `android/app/src/androidTest/java/dev/nacx/dayplan/today/`, named `acN_…`.
- JVM tests: next to the code under `android/app/src/test/…/today/`.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type, RPC and seam from design.md → Interfaces & contracts compiles, with no behavior.
- Files:
  - `api/dayplan/v1/planner.proto`:
    - `rpc WatchDay` and the `WatchDayRequest`, `WatchDayResponse`, `DayTask` and `DayCounts` messages, exactly as in design.md;
    - add WatchDayResponse to the carriers in the `Task.series_id` doc.
    - Then `make gen` regenerates the Go, TS, OpenAPI and `android/app/gen` code.
  - `internal/core/dayview.go`:
    - `DayView`, `DayTask`, `DayCounts`, `MaxDayViewTasks`;
    - a `(*Service).WatchDay` stub that returns a closed channel.
  - `internal/core/core.go`: `WatchDay` on `Planner`.
  - `internal/adapter/connectapi`: a `WatchDay` handler that answers `CodeUnimplemented`; a `dayViewToProto` stub.
  - `mobile/bridge/bridge.go`:
    - `Open(dbPath, deviceName, zone string, log LogSink)`;
    - a `setZone(zone, log)` stub (no-op, unused params named `_`);
    - update the callers in the bridge tests and `test/acceptance/android-skeleton`.
  - `android/.../core/CoreHolder.kt` and `GoCore.kt`: the open seam becomes `(dbPath, name, zone)`, passing `ZoneId.systemDefault().id`. Update `CoreHolderTest` and `ShellViewModelTest` fakes.
  - New Kotlin files:
    - `prefs/LocalPrefs.kt`: the interface only;
    - `today/TodayUiState.kt`: `TodayUiState`, `Counts`, `RowUi`, `Progress`, `ReminderUi`, `Status`, `Priority`;
    - `today/TodayRows.kt` and `today/Labels.kt`: signatures that throw `NotImplementedError`;
    - `today/TodayViewModel.kt`: the class with its public API, `state` emitting `Starting`;
    - `test/.../today/FakePrefs.kt`.
  - `test/acceptance/harness`:
    - `WatchDay(t, c)` opens the stream and returns a reader with `Next(t) *dayplanv1.WatchDayResponse` (a real client helper, modelled on `Watch`);
    - instrumented `TestSupport.kt` gains the helpers named in the design's reuse table: `addSub`, `setPhase`, `link`, `setReminder`, `setRecurrence`, `setCollapsed`, `setNotes`, `setStatusNote`, and `watchDayFirst`. These are client wrappers, implemented in this slice.
- Notes: contract stubs name unused params `_`, and an unexported stub with no caller gets `//nolint:unused // contract stub` (learnings).
- Done when: green (the existing suites unchanged); `buf breaking` against `origin/mobile` is clean.
- Depends on: —

## Slice 1 — Bridge sets the device time zone
- ACs: none directly (rollout fix; it underpins AC-2, AC-11, AC-14 and AC-19 on non-UTC devices)
- Files:
  - `mobile/bridge/bridge.go`:
    - `setZone`: `sync.Once`, `time.LoadLocation`, then `time.Local = loc`, before `sqlite.Open`; Warn on an empty or unknown zone;
    - `import _ "time/tzdata"`.
  - `mobile/bridge/zone/zone_test.go`: its own test binary (package `zone_test` in a subdirectory, or `-run` isolation through a separate package that imports the bridge), so no other core runs in that process.
    - `setZone("Asia/Tokyo")` sets `time.Local`;
    - an unknown zone keeps UTC and logs.
  - `android/.../core/GoCore.kt`: passes the zone. This was already wired in slice 0, so the slice only verifies it.
  - Instrumented `today/ZoneTest.kt`: the first `WatchDay` message's `day` equals `LocalDate.now()`. It stays expected-failing until slice 2, because WatchDay is unimplemented.
- Unit tests: the zone test above.
- Done when: green; `make android-test` passes.
- Depends on: 0

## Slice 2 — Core day view (one value)
- ACs: AC-1, AC-2, AC-5, AC-11, AC-12, AC-24 (core parts)
- Files:
  - `internal/core/dayview.go`: `dayView(day)`:
    - top-level tasks filtered by `InRange(day, day)`, then `sortTasks`;
    - every live subtask by (rank, id);
    - `CarriedOver`, `BlockedByPrerequisite` (`domain.Blocked`) and `HasNotes`;
    - `Series` from `s.seriesOf` for the top-level tasks;
    - `Counts` over all top-level tasks;
    - the cap, which keeps whole entries and fills `Omitted`.
  - `WatchDay`, primed only for now: it sends the current view, then holds until ctx is done.
  - `internal/adapter/connectapi`: `dayViewToProto` (`taskToProto` with `notes` cleared, `seriesToProto`, `dayToProto`) and the streaming handler copied from `WatchPendingCount`.
- Reuse: `InRange`, `sortTasks`, `s.relations`, `domain.Blocked`, `s.seriesOf`, `taskToProto`, `seriesToProto`.
- Unit tests: `internal/core/dayview_test.go`, table-driven over:
  - carried over from several days;
  - completed today but planned for tomorrow;
  - done yesterday (absent);
  - a done subtask of a carried parent (included);
  - a parent completed today with subtasks done earlier;
  - phase-blocked vs prerequisite-blocked vs both;
  - a prerequisite on another day;
  - stopped series vs live series;
  - counts per phase;
  - the cap: whole entries kept, `Omitted`, counts over all;
  - an empty day.
- Acceptance tests to turn green: AC-1 (counts), AC-2, AC-5 (progress source), AC-11, AC-12, AC-13 (static glyph state), AC-24 (core), and the zone instrumented test.
- Done when: green.
- Depends on: 0, 1

## Slice 3 — Core live updates and rollover
- ACs: AC-13 (live), AC-15, AC-19 (core)
- Files:
  - `internal/core/dayview.go`:
    - per-watcher `dirty` (cap 1) and a goroutine that builds, compares with the last sent view apart from `Revision`, and replaces the unread value;
    - `notifyDay()`.
  - `internal/core/planner.go`: `publish` calls `notifyDay()`.
  - `internal/core/pending.go`:
    - `watchedDay`, which `watchDay` owns and updates on every rollover notify;
    - the day watcher starts on the first pending **or** day watcher and stops when both sets are empty;
    - `notifyPending` no longer owns the day check.
- Unit tests:
  - each kind of change reaches the view: add, rename, phase, complete, move away, delete, add subtask, link and unlink, a prerequisite completed (the dependent's glyph changes), and `ApplyRemote`;
  - a commit that doesn't change the view (a task next month) sends nothing;
  - a slow reader gets the latest view;
  - a rollover with only day watchers notifies once per day: settable clock, `WithDayCheck`;
  - the existing `pending_test.go` stays green, and a new case covers pending and day watchers together;
  - `-race`.
- Benchmark: `BenchmarkDayView` with 10k tasks, ~500 in today, notes of 10k chars on 100 tasks and 200 links. It reports the build time and the encoded size.
- Acceptance tests to turn green: AC-13 (live part), AC-15, AC-19 (Go).
- Done when: green; the benchmark is recorded in `checks.md`.
- Depends on: 2

## Slice 4 — Kotlin rows and labels (pure)
- ACs: AC-3, AC-5, AC-6, AC-9, AC-12, AC-14 (formatting parts)
- Files:
  - `today/TodayRows.kt`, `rows(...)`:
    - show-completed filtering, top-level and subtasks;
    - collapse from `task.collapsed` or an override;
    - `Progress` over every subtask;
    - `linked` vs `blockedByPrerequisite`;
    - cadence only for top-level tasks whose `series_id` is in `series`;
    - `ReminderUi`.
  - `today/Labels.kt`:
    - `cadenceText`, ported from `recurrence.ts` (daily, weekdays, "Mon Thu", every Nd, every Nw, monthly D);
    - `reminderLabel` (HH:MM today; "Tue 09:00" within 6 days; "Dec 8, 09:00" otherwise; 24-hour);
    - `isSoon` (0 < Δ ≤ 1 h);
    - the status names and tags table (`status.ts`), with Android strings.
- Unit tests: JVM table tests, `TodayRowsTest` and `LabelsTest`. They mirror the cases in `ui/src/lib/recurrence.test.ts`, `time.test.ts` and `tree.test.ts`.
- Done when: green.
- Depends on: 0

## Slice 5 — TodayViewModel and preferences
- ACs: AC-4, AC-8, AC-14 (ticker), AC-16, AC-19 (client), AC-24 (state)
- Files:
  - `prefs/SharedLocalPrefs.kt`: SharedPreferences on `Dispatchers.IO`, key `showCompleted`.
  - `today/TodayViewModel.kt`:
    - `holder.state.flatMapLatest` → the `watchDay` loop with exponential backoff (500 ms ×2 up to 30 s, reset on a message) and logs: "today stream dropped" with the reason, once per run, and "today stream recovered";
    - `combine` with the pref, the overrides and a minute ticker driven by the injected `Clock` → `TodayUiState`;
    - `toggleCollapsed` runs `setCollapsed` on `calls`; on OK it records `revision`, on an error it drops the override and logs `Log.w` with the task ID and code;
    - `toggleShowCompleted`;
    - `flowOn(calls)` and `stateIn(WhileSubscribed(5_000))`.
- Unit tests in `TodayViewModelTest` (FakeTransport, `setMain` single thread, cancel the VMs before `resetMain`):
  - the stream ends or errors, then recovers to the core's state, with the backoff sequence;
  - the collapse override: OK, NOT_FOUND, a stale lower-revision view after the answer keeps the override;
  - the pref toggle;
  - the minute ticker flips `soon`;
  - a new `day` re-renders;
  - Failed and Starting states.
- Done when: green.
- Depends on: 4

## Slice 6 — Today screen (option A)
- ACs: AC-1, AC-3, AC-5, AC-6, AC-7, AC-9, AC-10, AC-11, AC-12, AC-13, AC-14, AC-15, AC-17, AC-18, AC-23, AC-24 (UI)
- Files:
  - `ui/theme/Color.kt`: `DayplanColors` CompositionLocal with done-check, priority low/med/high, link-blocked, link-linked, chip and faint, light and dark from `tokens.css`; provided in `Theme.kt`.
  - `today/Glyphs.kt`: `ImageVector`s from the desktop 14×14 paths: tick, feedback, review, followup, blocked, linked, notes, carried, chevron, bell.
  - `today/TodayScreen.kt`, option A:
    - a header with the date and the counts line, where "K done" is a toggle;
    - one surface card holding a `LazyColumn` keyed by ID;
    - rows: check, dot, title, an optional meta line (tag, note, cadence, reminder chip), trailing carried/notes/link glyphs and progress + chevron (48 dp target);
    - the empty text;
    - the "N more tasks not shown" line;
    - the core-failed state moved over from `ShellScreen`, unchanged.
  - `MainActivity` and `DayplanApp`: wire `TodayViewModel(app.core, SharedLocalPrefs(app))`.
  - Delete `shell/ShellViewModel.kt` and `shell/ShellScreen.kt`. Move or retire their tests: ShellTest ac15 is replaced by the Today ACs, and ac16/ac17 keep their assertions on the new screen.
  - `res/values/strings.xml` and plurals.
- Instrumented tests to turn green: `today/TodayTest` for AC-1, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15 and 17, and AC-18 in the ac17 pattern. `ThemeTest` is extended for AC-23, sampling a priority dot and the done check.
- Done when: green, `make android-test-device` passes, and the installed APK has been launched on the AVD in light and dark.
- Depends on: 3, 5

## Slice 7 — Accessibility
- ACs: AC-20
- Files: `today/TodayScreen.kt` semantics:
  - each row is one merged node whose content description holds title, status, priority, carried over, blocked, "n of m subtasks done", cadence, notes and reminder;
  - the chevron is a separate node with expand/collapse `stateDescription` and action;
  - the counts line uses `liveRegion = Polite`;
  - the done count is `toggleableState`.
  Add the strings.
- Instrumented tests to turn green: AC-20 (semantics tree).
- Done when: green on the device; TalkBack checked on the AVD by hand.
- Depends on: 6

## Slice 8 — Debug seed
- ACs: AC-21
- Files:
  - `android/app/src/debug/AndroidManifest.xml`: `SeedReceiver`, exported, `android:permission="android.permission.DUMP"`.
  - `src/debug/java/dev/nacx/dayplan/debug/SeedReceiver.kt`: `goAsync`, writes on `Dispatchers.IO` through `app.core`'s planner client.
  - `debug/Seed.kt`:
    - the sample day: carried tasks (via an earlier `day`), a parent with done and open subtasks (one collapsed), each status, each priority, a status note, notes, blocked and linked tasks, a daily series, reminders at now+30 min and later, and a task completed today;
    - it skips with a log line when the core has any task.
  - `android/scripts/check-apk.sh`: the release APK must not contain `SeedReceiver`.
  - `android/README.md`: the adb command.
- Instrumented tests (debug): AC-21. Run the seed, check that Today shows the signals, run it again and check it skipped. The release check runs in `check-apk.sh`.
- Done when: green on the device; the `adb` command checked by hand.
- Depends on: 6

## Slice 9 — Performance budgets
- ACs: AC-22
- Files:
  - `androidTest/.../today/TodayPerfTest.kt` (`@Perf`):
    - seed 10k tasks with ~500 in today, long notes and links;
    - the first rows are visible ≤ 100 ms after the core is ready;
    - a full scroll drops ≤ 1% of frames at 60 Hz (FrameMetrics / `JankStats`);
    - a remote change is visible ≤ 100 ms after commit;
    - medians of 5.
  - Tune as needed: `LazyColumn` keys and `contentType`, stable `RowUi`, and the cost of the VM's `rows()` on `Default`.
- Done when: `make android-perf` passes on the AVD; the results are recorded in `checks.md`.
- Depends on: 6, 7

## Slice 10 — Docs and ADR 0039
- ACs: none (rollout)
- Files:
  - `docs/adr/0039-android-day-views-and-zone.md`.
  - Amendment lines in 0011, 0014, 0028 and 0038.
  - `docs/architecture.md`: the read model, the zone, the day watcher.
  - `android/README.md`.
  - The `test/acceptance/android-today/README.md` AC table, checked complete.
- Before writing: recheck that 0039 is still free on `origin/mobile`, on every branch and worktree, and in sibling plans.
- Done when: green.
- Depends on: 9

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 2 (Go) · 6 (UI) |
| AC-2 | 2 |
| AC-3 | 4 (rows) · 6 (UI) |
| AC-4 | 5 (pref) · 6 (device) |
| AC-5 | 2 (Go) · 6 (UI) |
| AC-6 | 4 · 6 |
| AC-7 | 6 |
| AC-8 | 5 (JVM) · 6 (device) |
| AC-9 | 4 · 6 |
| AC-10 | 6 |
| AC-11 | 2 · 6 |
| AC-12 | 2 · 4 · 6 |
| AC-13 | 2 (static) · 3 (live) · 6 (UI) |
| AC-14 | 4 (labels) · 5 (ticker) · 6 (UI) |
| AC-15 | 3 (Go) · 6 (UI) |
| AC-16 | 5 |
| AC-17 | 6 |
| AC-18 | 6 |
| AC-19 | 3 (Go) · 5 (JVM) |
| AC-20 | 7 |
| AC-21 | 8 |
| AC-22 | 9 |
| AC-23 | 6 (ThemeTest) + human check |
| AC-24 | 2 (Go) · 5 (state) · 6 (UI) |
| zone (rollout) | 1 (Go) · 2 (instrumented) |

Riskiest: slice 3 (core concurrency: coalescing, send-on-change, and the shared day watcher touching `pending.go`) and slice 9 (frame budget on the AVD). Slice 1 is small but process-global.

Human checks, at the review gate: launch the app in light and dark (AC-23), TalkBack on the AVD (AC-20), the adb seed command (AC-21).
