# Plan: Android gestures (drag to reorder, swipe actions, day navigation)
Branch: android-gestures · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-gestures

**Green** means all of these pass:
- `make lint`, `make test` and `make check` (clean tree).
- `make breaking BREAKING_BASE=origin/mobile` (from slice 0 on).
- `make android-test`: bridge Go tests, JVM unit tests and APK checks, which is what CI's `android` job runs.

Other commands:
- Device slices also run their new instrumented tests on the AVD with `make android-test-device` (not in CI). Run one class with `-Pandroid.testInstrumentationRunnerArguments.class=…`.
- `@Perf` tests run with `make android-perf`.
- A fresh worktree needs `make ui-build` once.
- Before pushing, also lint for Linux (`GOOS=linux -tags=purego`).
- Every new platform call above minSdk 26 gets an `SDK_INT` guard; run `:app:lintDebug` on the Android slices.

Acceptance homes:
- **Go, API level:** `test/acceptance/android-gestures/`. Its README lists every AC with its home, and each test carries an `// AC-n:` comment.
- **JVM:** `android/app/src/test/.../today/GesturesAcceptanceTest.kt`. It drives the VM over the real generated client with `FakeTransport`.
- **Device:** `android/app/src/androidTest/.../today/GesturesTest.kt`, `GesturesA11yTest.kt` and `GesturesPerfTest.kt` (`@Perf`).

**Shared drop fixtures.** `test/fixtures/drops.json` is one list of cases: a view, a task and a `Drop`, with the expected result (a `MoveTarget` or null) and, for reading cases, the expected `Drop`/`DropLine`. Three test suites read it:
- `ui/src/lib/order.test.ts`: `planMove`, `dragDrop`, `keyboardDrop`.
- `internal/core/drop_test.go`: `resolveDrop`.
- The Kotlin `DropsTest.kt`: `dragDrop`, `keyboardDrop`, `mayNest`, `rowMoves`. The JVM test reads the file by its repo path.

The `order.test.ts` cases that already exist move into the file unchanged.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every signature in design → Interfaces & contracts compiles, and nothing behaves yet.
- Files:
  - **Proto.** `api/dayplan/v1/planner.proto`: the design's full contract (the `DropTask` RPC and messages, `WatchDayRequest.day`, and the rewritten WatchDay, WatchDayResponse and DayTask comments), copied from the scratch copy the critique checked. Then `buf format -w` and `make gen` (Go, TS, Kotlin `android/app/gen`).
  - **Core.**
    - `internal/core/core.go`: the `DropTask` command and `Planner.DropTask` with its doc; `WatchDay(ctx, day domain.Day)`.
    - `internal/core/drop.go`: `Service.DropTask` returns `ErrPrecondition` ("not implemented").
    - `dayview.go`: takes `day` but still serves today.
    - Every `WatchDay` caller and test passes `domain.Day{}`.
  - **Domain.** `internal/domain/task.go`: `ShownOn`, which returns `InRange(day, day)` for now.
  - **Adapter.** `internal/adapter/connectapi/server.go`: the `DropTask` handler maps the request and calls the core, using `dayFromProtoStrict`. `WatchDay` parses the day strictly and passes it on.
  - **Android `today/`.**
    - `Drops.kt`: `DropRow`, `Drop`, `Edge`, `DropLine`, `LineEdge`, `RowMoves`; `dragDrop`/`keyboardDrop` return null, `mayNest` returns false, and `rowMoves` returns none.
    - `DropTarget.kt`: `ItemSpan` and `rowTargetAt` (returns null).
    - `Pending.kt`: `Edit.Move`, plus `day` on `Edit.Delete`/`Edit.Restore`, with callers updated.
    - `Predict.kt`: `predictDrop` returns the view unchanged.
    - `Labels.kt`: `dayLabel` returns the old heading format.
    - `TodayUiState.kt`: `Notice.MoveRefused`, `Ready.today`, `Ready.away`, and `RowUi` gains `day`, `done` and `pinned` (or a `DropRow` beside it).
    - `TodayViewModel`: `go`, `goToday`, `onForeground`, `drop`, `nest`, `unnest` and `toggleDone` as no-ops.
    - `EditActions` grows to match.
    - `RowGestures.kt` and `DragLayer.kt`: composables and modifiers with their final parameters, doing nothing and not yet placed.
  - **Test tags** in `TodayTags`: `PREV_DAY`, `NEXT_DAY`, `TODAY_PILL`, `DAY_ROW` (the swipeable date row), `DROP_LINE`, `DROP_CHIP`, `DRAG_FLOAT`, `SWIPE_DONE`, `SWIPE_DELETE`.
  - **androidTest callers** still compile.
- Done when: green, and `./gradlew compileDebugAndroidTestKotlin` passes.

## Slice 1 — Day views in the core
- ACs: AC-6, AC-7 (core and API parts)
- Files:
  - `internal/domain/task.go`: `ShownOn`, with a table test in `task_test.go` covering: today with carried, completed-today-from-earlier, and future-open tasks; a past day with its own open tasks, completed on that day, and completed later; a future day.
  - `internal/core/dayview.go`:
    - The builder takes the requested day. A zero day means today, recomputed on each build; a fixed day stays fixed.
    - Tasks are selected with `ShownOn(day, today)`.
    - `CarriedOver` is set only in today's view; its meaning is unchanged on today.
    - A fixed day is still rebuilt at midnight.
  - `dayview_test.go`: other-day views, midnight with a fixed day and with the zero day, and a sync merge into a fixed-day view.
  - Benchmark: `BenchmarkDayView` gains a "tomorrow" case with 10k tasks.
- Reuse: `dayView`, `startDayWatcher`, `notifyDay`.
- Acceptance tests to turn green (`test/acceptance/android-gestures`):
  - AC-6: yesterday's open task is absent from tomorrow, carried on today, and its own on yesterday.
  - AC-7: another client's AddTask for tomorrow streams on a tomorrow WatchDay.
  - Also: an impossible date → INVALID_ARGUMENT, and an unset day = today (android-today's acceptance tests stay green).
- Done when: green, and `make bench` reports no regression on the today case.
- Depends on: 0

## Slice 2 — DropTask in the core (landing rule port)
- ACs: AC-11 to AC-21 (core and API parts)
- Files:
  - `internal/core/planner.go`: `MoveTask` split into validation and `moveLocked(old, cmd)`, with no behaviour change (the MoveTask tests stay green).
  - `internal/core/drop.go`:
    - Validation exactly as design rule 1: task in the view, named rows in the drop's list, parent top-level in the view.
    - `resolveDrop`, a literal port of `planMove`/`land`/`underParent`/`between`, over the `order` built from `ShownOn`.
    - A no-op returns OK with no step.
  - `test/fixtures/drops.json`: the existing `order.test.ts` `planMove` cases, plus new ones for:
    - the boundary step
    - carried days
    - hidden completed tasks
    - a stale parent or sibling → precondition
    - nesting refused: has subtasks, repeats, parent done
    - a parent's first-subtask gap
    - a tie
  - `ui/src/lib/order.test.ts`: reads the shared fixtures, so the TS behaviour is unchanged.
  - `drop_test.go`: the Go table over the same fixtures, plus core-only cases (undo is one step with kind `move`; a no-op keeps the revision).
  - Docs:
    - `docs/adr/0043-android-gestures-drops-and-day-views.md`, written from design → Proposed ADRs.
    - Amendment notes on ADRs 0017, 0039 and 0041.
    - `docs/architecture.md`, if it describes moves or day views.
- Reuse: `moveLocked`, `siblings`, `checkParent`, `checkSeries`, `apply`.
- Acceptance tests to turn green: one test per AC.
  - AC-11, AC-12, AC-14, AC-15, AC-16, AC-17, AC-18 and AC-19, each through `DropTask` with the drop the phone would send.
  - AC-13: the refused nestings → FAILED_PRECONDITION, nothing changed.
  - AC-20: a drop where it already is → same revision.
  - AC-21: a sibling moved by another client → FAILED_PRECONDITION.
  - Also: an unknown task → NOT_FOUND; a row from the wrong list → FAILED_PRECONDITION; `row_not_parent` → INVALID_ARGUMENT.
- Done when: green, plus `make breaking BREAKING_BASE=origin/mobile`.
- Depends on: 0
- Risk: high. Every drag and TalkBack move lands through it, and it must match the Mac case for case.

## Slice 3 — Day navigation on the phone
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-8, AC-9
- Files:
  - `TodayViewModel`:
    - `shown` flow → `flatMapLatest { dayViews(day) }`, where `WatchDayRequest.day` is set only when away.
    - `lastView` is replayed only for the same day.
    - `go`, `goToday`; `onForeground` (ON_START → today).
    - `add` targets the shown day.
    - Reveal waits for today's Ready before `revealIndex`.
  - `Predict.kt`: `predict` applies Add, Restore and Move only when the edit's day equals `view.day`.
  - `Labels.kt`: `dayLabel`, using the locale skeleton `EEEdMMM`.
  - `TodayScreen`:
    - The `Header` of option A: label, Today pill, ‹ › (48 dp, labelled), and the sync glyph kept at the end.
    - A date-row swipe: one day per gesture, 56 dp threshold, axis-locked.
    - The list slides 48 dp with a fade; instant when animations are off.
    - The polite live region announces the day.
    - `LifecycleEventEffect(ON_START)`.
  - `TodayUiState`: `today` and `away`.
- Unit tests:
  - `LabelsTest` (`dayLabel`, including a non-English locale).
  - `TodayViewModelTest`: day switch with no stale rows, foreground reset, add day, reveal after `goToday`.
  - `PredictTest`: day guards.
- Acceptance tests to turn green:
  - JVM AC-2, AC-3, AC-8 and AC-9 (VM).
  - Device AC-1, AC-2, AC-3, AC-4 and AC-5 (`GesturesTest`: header swipe with `swipeLeft` on `DAY_ROW`, list swipe does nothing) and AC-9.
- Depends on: 1

## Slice 4 — Drops on the phone: row reading, prediction, TalkBack moves
- ACs: AC-27 (moves), AC-21 (phone)
- Files:
  - `Drops.kt`: ports of `dragDrop`, `keyboardDrop`/`siblingDrop` and `mayNest`; `rowMoves` with the named Move-up heuristic.
  - `TodayRows.rows()` builds `DropRow` (day, done, pinned = has subtasks or repeats).
  - `Predict.kt`: `predictDrop`.
  - `TodayViewModel`:
    - `drop` → `DropTask` via `EditWriter` as `Edit.Move`.
    - `nest` → NestTask and `unnest` → UnnestTask, both predicted as `Edit.Move`.
    - `Notice.MoveRefused` on FAILED_PRECONDITION; NOT_FOUND is silent.
  - `TaskRow` `customActions`: Move up, Move down, Make subtask of "…", Move out of "…". Each is shown only when it applies.
- Unit tests:
  - `DropsTest` (shared fixtures).
  - `PredictTest` (drop prediction: adopt, first-of-own, under parent, block move).
  - `TodayViewModelTest` (refused → notice; NOT_FOUND → silent; pending cleared on the view).
- Acceptance tests to turn green:
  - JVM AC-21.
  - Device AC-27 for the move actions (`GesturesA11yTest` via `performSemanticsAction(CustomActions)`).
- Depends on: 2, 3

## Slice 5 — Drag (long-press, insertion line, nest chip, autoscroll)
- ACs: AC-10, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-17, AC-18, AC-19, AC-20
- Files:
  - `RowGestures.kt`: one `awaitEachGesture`:
    - A tap opens the sheet; the check keeps its own click.
    - Long-press (400 ms) → lift, with `HapticFeedbackType.LongPress`.
    - Moving drags. Releasing without moving opens the sheet.
    - Vertical slop before the long-press releases the gesture to the LazyColumn.
  - `DropTarget.kt`: `rowTargetAt` over `listState.layoutInfo`.
  - `DragLayer.kt`:
    - A floating copy of the block, with elevation.
    - The 2 dp accent line with a dot, indented for a subtask.
    - The "Subtask of …" chip and tint, and the dimmed source row.
    - Autoscroll loop.
    - Release → `vm.drop`; outside or no target → nothing.
  - `TodayScreen`: `TaskRow` uses `rowGestures` instead of `combinedClickable`, and the list sits in a `Box` with the layer.
- Unit tests: `DropTargetTest` (hit zones: CHILD band, edges, subtask indent, outside → null).
- Acceptance tests to turn green: device AC-10, AC-11, AC-12, AC-14 and AC-20 by real drags (`performTouchInput { down; advanceEventTime(500); moveTo; up }`) on the test clock. The other drag ACs are covered at API level (slice 2) and through `dragDrop` fixtures (slice 4).
- Depends on: 4
- Risk: highest on the device. Gesture conflicts between tap, long-press, the check, LazyColumn scroll and the sheet must be tried on the AVD and the Nord 4 (human check, below).

## Slice 6 — Swipes (Done, Delete with Undo)
- ACs: AC-22, AC-23, AC-24, AC-25, AC-26, AC-27 (Mark done / Mark not done, Delete)
- Files:
  - `RowGestures.kt`: horizontal swipe with an `Animatable` offset, a ⅓-width threshold and `GestureThresholdActivate` haptics. On release, a commit animates out (delete) or back (done); a short swipe snaps back.
  - `TodayScreen`: `SwipeBackground` (option A: full-width `sync-ok`/`error` layer with icon and label, the icon popping 1.25× at the threshold), plus the Mark done/not done and Delete custom actions.
  - `TodayViewModel.toggleDone`: Done with `startGrace` (cascade from the core), or Done → To do. Left → `delete` (the existing snackbar and Undo).
- Unit tests: `TodayViewModelTest` (`toggleDone`: grace, reopen, failure notice).
- Acceptance tests to turn green: JVM AC-22 and AC-23; device AC-22, AC-24, AC-25 and AC-26, plus AC-27's status and delete actions.
- Depends on: 5 (shares the detector)

## Slice 7 — Accessibility, motion and performance
- ACs: AC-28, AC-29, AC-30
- Files:
  - Header semantics: names, Today only when away, and the polite day announcement.
  - Animations-off check: every new animation goes through Compose's duration scale.
  - `GesturesA11yTest` (AC-28).
  - AC-29 device test with animations disabled via `UiAutomation` settings, asserting the final state at the next frame.
  - `GesturesPerfTest` (`@Perf`, benchmark build):
    - Day switch → first rows within 100 ms (in-app timing).
    - Drop or committed swipe → composed within 16 ms (in-app timing on the benchmark AVD).
    - A ~500-row drag with autoscroll: at most 3% janky frames (gfxinfo legacy janky count).
  - A re-run of `TodayPerfTest`/`EditingPerfTest`.
- Acceptance tests to turn green: device AC-28 and AC-29; AC-30 reported (local only).
- Human checks (review gate): the same drag on the Nord 4 at ≤ 1% janky; gestures and back-edge swipes on the phone; Remove animations on the phone.
- Depends on: 3, 5, 6

## Slice 8 — Docs and wrap-up
- ACs: none new (traceability)
- Files:
  - `docs/design.md`: an Android gestures section (drag line, swipes, day header).
  - `test/acceptance/android-gestures/README.md`: the final AC → test map.
  - Check that every AC has its `// AC-n:` home.
- Done when: green, plus a full `make android-test-device` run (every Today/sync/editing/gestures class) reported.
- Depends on: 7

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 3 |
| AC-2 | 3 |
| AC-3 | 3 |
| AC-4 | 3 |
| AC-5 | 3 (fixtures fixed, settled) |
| AC-6 | 1 |
| AC-7 | 1 |
| AC-8 | 3 |
| AC-9 | 3 |
| AC-10 | 5 |
| AC-11 | 2 (API), 5 (device) |
| AC-12 | 2 (API), 5 (device) |
| AC-13 | 2 (API), 4 (fixtures) |
| AC-14 | 2 (API), 5 (device) |
| AC-15 | 2 (API), 4 (fixtures) |
| AC-16 | 2 (API), 4 (fixtures) |
| AC-17 | 2 (API), 4 (fixtures) |
| AC-18 | 2 (API), 4 (fixtures) |
| AC-19 | 2 (API), 4 (fixtures) |
| AC-20 | 2 (API), 5 (device) |
| AC-21 | 2 (API), 4 (JVM) |
| AC-22 | 6 |
| AC-23 | 6 |
| AC-24 | 6 |
| AC-25 | 6 |
| AC-26 | 6 |
| AC-27 | 4 (moves), 6 (status, delete; device green at 6) |
| AC-28 | 7 |
| AC-29 | 7 |
| AC-30 | 7 (in-app ≤ 16.7 ms amended; drop guard 150 ms; Nord 4 human check) |


All slices built: 0 786c6d5, tests 3b83133, 1 1b9e8aa, 2 49617c6, 3 5d7ec68, 4 15c8d01, 5 74e63d4, 6 595b08f, 7 92282f6, 8 04cc4a1. rowTargetAt landed in slice 4 (JVM tests needed it).
