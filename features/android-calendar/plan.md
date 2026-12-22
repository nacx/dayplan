# Plan: Android calendar (week agenda, month grid, move to another day)
Branch: android-calendar · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-calendar

**Green** means all of these pass:
- `make lint`, `make test` and `make check` (clean tree).
- `make breaking BREAKING_BASE=origin/mobile` (from slice 0 on).
- `make android-test`: the bridge's Go tests, the JVM unit tests and the APK checks (CI's `android` job).

Other commands:
- Device slices also run their new instrumented tests on the AVD with `make android-test-device`. Run a single
  class with `-Pandroid.testInstrumentationRunnerArguments.class=…`. Before a device slice is done, run every
  test the test writer added for its ACs.
- `@Perf` tests run with `make android-perf` (slice 7).
- A fresh worktree needs `make ui-build` once.
- Go acceptance tests live in `test/acceptance/android-calendar/`: one README row per AC, and an `// AC-n:`
  comment on each test.

Visual reference: `design-chosen.html` v2 (https://claude.ai/artifact/XMHGfJQhyHry8dNQ4yjLfk). design.md → "Visual
design" wins where the two differ (the nesting tab, "N open").

## Slice 0 — Contracts
- ACs: none (contracts for all)
- Goal: every type, RPC and signature the acceptance tests and later slices compile against, with no
  behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`: apply `FEATURE/proto.diff` as is. That adds `WatchDays` and
    `WatchDayCounts` with their messages, removes the `drop_task.point` rule, and rewrites the DropTask doc.
    Then run `make gen`, which regenerates `api/gen`, `ui/src/gen` and `android/app/gen`.
  - `internal/core/core.go`: `MaxDaysViewDays`, `MaxDayCountsDays`, `DaysView`, `DayCountsView`, and the
    `WatchDays`/`WatchDayCounts` methods on `Planner`. Rewrite the `DropTask` doc to match the proto.
  - `internal/core/dayview.go`: stub `WatchDays`/`WatchDayCounts` that return a "not implemented" error
    (wrapping `ErrInvalid` is wrong, so use a plain error the adapter maps to INTERNAL; slice 1 replaces it).
  - `internal/adapter/connectapi/server.go`: handlers that return `connect.CodeUnimplemented`.
  - Every other `core.Planner` implementation and test fake gets the two methods (grep `WatchDay(` in
    `_test.go` and test helpers).
  - `test/acceptance/harness/helpers.go`: `WatchDays`/`WatchDayCounts` helpers, next to `WatchDay`
    (`helpers.go:770`).
  - Android:
    - `prefs/LocalPrefs.kt`: `ViewMode`, `view`, `setView`. Implement them in `SharedLocalPrefs`; the key is
      `view` and the default DAY. Add them to the test fakes too.
    - `today/Calendar.kt`: signatures that `TODO()`.
    - `today/TodayUiState.kt`: `DaySection`, `MonthCell`, `MonthUi`, plus the new `TodayUiState` fields with
      defaults.
    - `EditActions`: the new methods as no-ops, and `add(title, day)` with every caller updated.
    - `strings.xml`: the new strings.
- Done when: green, and `./gradlew compileDebugAndroidTestKotlin` passes. Generated code is committed.
- Depends on: —

## Slice E1 — Extract watchView
- ACs: none (refactor)
- Goal: `watchView[V]` in `internal/core/watch.go`, with `viewSubs` (`viewWatcher`) replacing `daySubs`.
  `WatchDay`, `notifyDay` and `stopIdleDayWatcher` (`pending.go:91`) move onto it. Behaviour doesn't change.
- Files: `internal/core/watch.go` (new), `dayview.go`, `pending.go`, `planner.go` (struct field and init).
- Existing call sites migrated: `WatchDay`.
- Done when: green. Every `dayview_test.go` test passes unchanged: follows changes, latest only, rollover,
  fixed day, one watcher for both streams. `BenchmarkDayView` shows no regression.
- Depends on: 0

## Slice E2 — Extract LocalDate.toProtoDate
- ACs: none (refactor)
- Goal: `LocalDate.toProtoDate()` beside `Date.toLocalDate()` in `today/TodayRows.kt`. The 3 inline
  conversions in `TodayViewModel` (`dayViews`, `add`, `drop`) use it.
- Done when: green (`make android-test`), and the existing JVM tests pass unchanged.
- Depends on: 0

## Slice 1 — Period views in the core (WatchDays, WatchDayCounts)
- ACs: AC-2 (core), AC-11 (core liveness), AC-14 (core counts)
- Files:
  - `internal/core/dayview.go`:
    - `daysView(from, n, today)` makes one pass over `s.tasks`. Each top-level task is bucketed into its own
      day, its completion day, and today when carried, whichever fall in range. Each day then gets
      `sortTasks`, the cap, `dayTask` and series, as `dayView` does.
    - The period `Counts` counts each top-level task once. Inner revisions equal the outer one.
    - `daysCounts` does the same pass but only counts.
    - `WatchDays` and `WatchDayCounts` run on `watchView`. A `same` func zeroes every revision before
      comparing.
    - The input checks: zero `from`, `n` out of range, or a last day after 9999-12-31 → ErrInvalid.
  - `connectapi`: handlers copied from `WatchDay`, `from` parsed with `dayFromProtoStrict`, plus
    `daysViewToProto` and `dayCountsViewToProto` in `convert.go`.
  - `validate_test.go`: cases for `watch_days.from.valid`, `watch_day_counts.from.valid` and the count
    bounds.
- Reuse: `ShownOn`, `sortTasks`, `dayTask`, `DayCounts.add`, `watchView`.
- Unit tests to add (`dayview_test.go`):
  - A property test: for random tasks and any `from`/`n`, `daysView` equals `n × dayView` (and the counts
    equal each day's counts).
  - A test that the period counts count a carried task once.
  - Liveness: a commit on day 3 sends one `DaysView`, and a change outside the range sends nothing.
  - The rollover rebuilds.
  - Errors.
  - `BenchmarkDaysView` (7 days) and `BenchmarkDayCounts` (42 days), both at 10k tasks with ~500 in today.
- Acceptance tests to turn green: `test/acceptance/android-calendar` for the stream content (AC-2), live
  updates (AC-11, AC-14) and counts of open + in progress (AC-14).
- Done when: green. `make bench` shows the new benchmarks, and `BenchmarkDayView` has no regression.
- Depends on: E1

## Slice 2 — Cross-day and end-of-day drops in the core
- ACs: AC-6, AC-7, AC-8, AC-9, AC-17, AC-18 (core parts)
- Files:
  - `internal/core/drop.go`:
    - `validDrop` accepts no row and no parent.
    - `resolveDrop` dispatches in this order: a parent → `underParent`, where a completed task not shown in
      the view is refused; no rows → `appendDrop`; shown → the existing `planMove` path; anything else →
      `cellDrop`.
    - `cellDrop` is a literal port of `order.ts planCellDrop`.
    - `appendDrop` is a port of `planAppend`, plus a done guard: `day != old.Day` for a completed task →
      ErrPrecondition.
  - `test/fixtures/drops.json`:
    - Cases gain a view day (`"day"`, default 0), and `about` lists each section's readers.
    - New `planCellDrop` and `planAppend` sections. A cell source is never shown on the cell day. The
      done-guard and cross-day nest cases are `coreOnly`.
    - Cover every case the spec names: an open task into another day (between own rows, among carried rows,
      among completed-on rows), an empty day, a subtask un-nesting, carrying its subtasks, a completed task
      refused (including on its completion day's heading), and "already last" as a no-op.
  - `ui/src/lib/order.test.ts`: reads the new sections and the view day, and asserts the cell precondition.
  - `internal/core/drop_test.go`: reads the new sections and passes `Day: today.AddDays(c.Day)`.
  - `test/acceptance/android-gestures/errors_test.go`: the three inverted cases (:45, :70, :74) are removed
    and replaced by "a completed task dropped in another day's view" → FAILED_PRECONDITION. Update
    android-gestures' acceptance README rows to match.
  - `test/acceptance/android-calendar`: positive cases for a cross-day drop at a position, a drop at the end
    of the day, subtasks carried along, un-nesting, and a refused completed task.
  - `docs/adr/0044-android-calendar-period-views.md`: written now, covering the period views and the drop
    dispatch. Add "amended by 0044" to the status lines of 0039 and 0043.
- Unit tests to add: the fixture cases above (Go and TS), and `BenchmarkDropTask` on the cell path.
- Done when: green (including `make test-unit` for `order.test.ts`), plus
  `make breaking BREAKING_BASE=origin/mobile`.
- Depends on: 0
- Risk: **highest**. It changes a shared rule with three readers and inverts earlier contracts.

## Slice 3 — Header: two-line date, Day · Week tabs, no day swipe
- ACs: AC-19, AC-20 (Day states); the header part of AC-1, AC-4
- Files: `today/TodayScreen.kt` `Header`:
  - Delete the date-row swipe `pointerInput` and `DAY_SWIPE_DP`/`DAY_FOLLOW`.
  - Build option C's layout:
    - a small context line with the sync glyph at its right, laid out with no `offset`;
    - the big label + ▾ as a button;
    - the Today pill and ‹ › in a row that wraps below the label when it doesn't fit (`FlowRow` or a custom
      layout; the label is never ellipsized and wraps only at spaces).
  - Add option B's tabs line: "Day · Week" with the counts right-aligned, wrapping at large text.
  - Add the caret and grid glyphs to `Glyphs.kt`.
  - Context labels: "Today · Tuesday", the weekday, "This week" / "Next week" (+ year).
  - In `GesturesTest`, invert AC-4 (header swipe) into this feature's AC-19 and update android-gestures' README.
  - In `Calendar.kt`, implement `longDay` and `weekLabel`/`monthLabel` (JVM tests ported from the
    `day.test.ts` cases).
- Unit tests to add: JVM tests for `Calendar.kt` labels and `weekStart`/`weekDays`/`monthGrid` (Monday-first,
  4–6 weeks, leap February, a cross-year week).
- Acceptance tests to turn green: device AC-19, and AC-20 at 360 dp and font scale 1.5 in Day states.
- Done when: green, and the device classes for AC-19/20 pass on the AVD.
- Depends on: 0, E2

## Slice 4 — Week agenda (read and edit)
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-10, AC-11, AC-20 (Week states)
- Files:
  - `TodayViewModel`:
    - `mode` comes from `LocalPrefs.view`.
    - The view stream is `flatMapLatest` on (mode, day): Day uses `WatchDay`, Week uses
      `WatchDays(weekStart, 7)`, and only one is open.
    - `step` moves a day or a week. `showMode` keeps `shownDay`.
    - `onForeground` keeps the mode and resets to today. `revealTask` works in Week.
    - Each edit predicts through `predictWeek` (it calls `predict` on each section; moves come in slice 5).
    - `add(title, day)` per section.
  - `TodayRows.kt`: builds `DaySection`s from `WatchDaysResponse` with `rows()`. In Week, the counts come
    from the response's period `counts`.
  - `today/WeekAgenda.kt`: one card per day in the `LazyColumn`, with:
    - a heading item (weekday, date, Today chip, "N open" counting open + in progress);
    - the rows (the same `TaskRow`, swipes, sheet, TalkBack actions);
    - the "+ Add to Thu" row, which turns into an inline New task line.

    It scrolls to the shown day's section on open and on step.
  - `TodayScreen.kt`: renders Day or Week.
- Reuse: `rows()`, `TaskRow`, `RowGestures`, `TaskSheet`, `keptStream`, `Pending`.
- Unit tests to add: VM JVM tests for mode persistence, step by week, one stream per mode (only one path open
  on the fake transport), foreground, and section building.
- Acceptance tests to turn green: the JVM acceptance tests (fake core) for AC-1/2/3/4/5/11, and device tests
  for AC-1/3/4/5/10, AC-20 (Week) and AC-11 (sync).
- Done when: green, and the new device classes pass.
- Depends on: 1, 3

## Slice 5 — Drag across days in Week, and the nesting tab
- ACs: AC-6, AC-7, AC-8, AC-9, AC-12, AC-21
- Files:
  - `DragLayer.kt`:
    - Hit-test section items (`h:<date>`, `add:<date>`/empty) and row items of any section; `Lifted` carries
      the target day.
    - Autoscroll works across sections.
    - Draw the option A nesting tab after the float: "→ Subtask of X", at the float's lower-right edge,
      flipping above it near the list's bottom.
  - `DropTarget.kt` and `Drops.kt`: `dragDrop` per section. A heading or add row means the end of the day. A
    completed row gets no target in another day.
  - `test/fixtures/drops.json`: a new `sectionDrop` section read only by `DropsTest.kt`.
  - `Predict.kt`:
    - `predictWeek` handles a cross-day `Edit.Move`: it removes the task from the sections it leaves (a
      prediction mirror of `ShownOn`) and inserts it into the target.
    - A `Drop` with no row means the end of the day.
  - `TodayViewModel.dropIn` sends `DropTask` with the section's day. Failures go through the existing
    `moveFailure`.
- Unit tests to add:
  - `DropsTest` `sectionDrop` cases.
  - `PredictTest` cross-day cases: a target in the future, a target in the past (the carried copy stays), a
    subtask un-nesting, the end of a day.
- Acceptance tests to turn green: device AC-6/7/8/9 and AC-21 (bounds checked on every frame while held, in
  Day and Week); JVM AC-12.
- Done when: green, and the new device classes plus every `GesturesTest` drag test pass.
- Depends on: 2, 4

## Slice 6 — Month grid: unfold, page, pick, drop on a day, Move to day…
- ACs: AC-13, AC-14, AC-15, AC-16, AC-17, AC-18
- Files:
  - `today/MonthGrid.kt`:
    - cells with 1–3 dots (1 / 2–3 / 4+ unfinished), today in accent, the shown day ringed, neighbouring
      months faint;
    - a pager swipe of one month per gesture;
    - cell semantics.
  - `TodayViewModel`:
    - `toggleMonth`, `pageMonth`, `pick`, and `pickerMonth`.
    - The counts stream (`WatchDayCounts` over the grid's 42 days) stays open while a grid is visible.
    - `moveToDay` sends `DropTask` with no rows. Own-day guards: no target on the shown day's cell, and
      nothing is sent for the task's own day.
  - Header: the label button toggles the grid ("Show month" / "Hide month"), and ‹ › page the month while it
    is open.
  - `DragLayer`: cell targets come from the bounds `MonthGrid` registers, with the hovered cell highlighted.
    Over the grid the float shrinks to a chip above the finger.
  - `TaskSheet`: a "Move to day…" row, hidden for Done tasks, that swaps the sheet body for a `MonthGrid`.
- Unit tests to add: VM JVM tests for grid state, paging, the counts stream's open/close, the own-day guards,
  and pick in Day vs Week.
- Acceptance tests to turn green: JVM AC-13/14/15/16, the guard parts of AC-17/18, and device
  AC-13/15/16/17/18.
- Done when: green, and the new device classes pass.
- Depends on: 1, 2, 4, 5

## Slice 7 — TalkBack, reduced motion, performance
- ACs: AC-22, AC-23, AC-24
- Files:
  - Semantics:
    - tabs: "Day view" / "Week view" with their state;
    - the date button: "Show month" / "Hide month";
    - ‹ ›: "Previous/Next week" and "Previous/Next month" labels;
    - week headings: marked as headings, read with "today" and the count;
    - cells: e.g. "Wednesday 23 December, 2 unfinished tasks", plus "today" or "selected";
    - polite announcements of the period;
    - a "Move to day…" custom row action.
  - Reduced motion: `areAnimatorsEnabled` gates the grid's unfold, the week and month steps, and the mode
    switch.
  - `@Perf` device tests (in `GesturesPerfTest` style, benchmark build) for:
    - switching Day ↔ Week, stepping a week, opening the grid, paging a month, picking a day: ≤ 100 ms end
      to end;
    - a cross-day drop: ≤ 16.7 ms in-app (`EditTiming`);
    - dragging through ~500 rows: ≤ 3 % janky frames.
- Acceptance tests to turn green: device AC-22/23, and AC-24 via `make android-perf`.
- Done when: green, plus `make android-perf` passes. The Nord 4's ≤ 1 % janky frames is listed as a human
  check.
- Depends on: 6

## Slice 8 — Docs and wrap-up
- ACs: none (closing)
- Files:
  - `test/acceptance/android-calendar/README.md`: every AC, with where it is tested.
  - `docs/architecture.md`: the period views and the drop dispatch.
  - android-gestures' README: the retired AC-4 and the inverted error cases (confirm).
  - Remove leftover TODO stubs.
- Done when: green, plus a full `make android-test-device` run (every Today, sync, editing, gestures and
  calendar class) is reported, and the app is launched on the AVD and checked through the accessibility tree
  (Week, the grid, Move to day…).
- Depends on: 7

## Expected-failing tracker
All green at the end of build (2026-12-22), except as noted.

| AC | Turned green in slice |
|---|---|
| AC-1 | 4 |
| AC-2 | 1 (core), 4 (phone) |
| AC-3 | 4 |
| AC-4 | 4 |
| AC-5 | 4 |
| AC-6 | 2 (core), 5 (phone) |
| AC-7 | 2 (core), 5 (phone) |
| AC-8 | 2 (core), 5 (phone) |
| AC-9 | 2 (core), 5 (phone) |
| AC-10 | 4 |
| AC-11 | 1 (core), 4 (phone) |
| AC-12 | 5 |
| AC-13 | 6 |
| AC-14 | 1 (core), 6 (phone) |
| AC-15 | 6 |
| AC-16 | 6 |
| AC-17 | 2 (core), 6 (phone) |
| AC-18 | 2 (core), 6 (phone) |
| AC-19 | 3 |
| AC-20 | 3 (Day), 4 (Week) |
| AC-21 | 5 |
| AC-22 | 7 |
| AC-23 | 7 |
| AC-24 | 1 (Go bench), 7 (device; the week-drag jank run is blocked by an AVD touch-injection problem that fails origin/mobile's GesturesPerfTest.ac30 too — human check on the Nord 4) |
