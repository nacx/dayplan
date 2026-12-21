# Plan: Android editing (add, status, priority, delete)
Branch: android-editing · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-android-editing

**Green** means: `make lint`, `make test`, `make check` (clean tree), `make breaking BREAKING_BASE=origin/mobile`
(slice 0 on), and `make android-test` (bridge Go tests, JVM unit tests, APK checks: what CI's `android` job runs).
Device slices also run their new instrumented tests on the AVD with `make android-test-device` (not in CI). Run
one class with `-Pandroid.testInstrumentationRunnerArguments.class=…`. `@Perf` runs with `make android-perf`. A
fresh worktree needs `make ui-build` once. Before pushing, lint for Linux as well (learnings: CI lints with
`GOOS=linux -tags=purego`).

Acceptance homes:
- Go API-level: `test/acceptance/android-editing/` (README lists every AC with its home; `// AC-n:` comments).
- JVM: `android/app/src/test/.../today/EditingAcceptanceTest.kt` (VM over the real generated client with
  `FakeTransport`, held answers by latch).
- Device: `android/app/src/androidTest/.../today/EditingTest.kt`, `EditingA11yTest.kt`, `EditingPerfTest.kt`
  (`@Perf`). AC-20 goes in `sync/` (`EditSyncTest.kt`) with `make android-peer`.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every signature from design → Interfaces & contracts compiles, and nothing behaves yet.
- Files:
  - `api/dayplan/v1/planner.proto`: `UndoRequest.step_revision` (field 2, `optional uint64`, `gt: 0`) with the
    design's comment, and the rewritten `Undo` RPC comment. Then `make gen` (Go, TS, Kotlin `android/app/gen`).
  - `internal/core/core.go`: `Planner.UndoAt` doc + signature. `internal/core/planner.go`: `Service.UndoAt`
    returns `ErrPrecondition` ("not implemented") for now. `internal/core/undo.go`: `step.revision` field
    (unused).
  - `internal/adapter/connectapi/server.go`: `Undo` routes to `UndoAt` when `step_revision` is set.
  - Android `core/EditWriter.kt`: class + `submit` signature, which runs nothing yet (TODO body that
    calls `onDone(Result.failure(NotImplementedError()))`). `CoreHolder.writer` property.
  - Android `today/Pending.kt` (`Edit`, `Pending` with stub methods), `today/Predict.kt` (`predict` returns the
    view unchanged, `predictedNote` returns `note`), `Notice` in `TodayUiState.kt`, `Ready.notice`,
    `Ready.graceIds`, `RowUi.parentId`/`reopenStatus` with defaults.
  - `TodayViewModel`: public intent methods as no-ops (`add` returns false), `restoreTitle` as an empty flow.
  - `today/EntryBar.kt`, `today/TaskSheet.kt`: composables with their final parameter lists, rendering nothing
    (not yet placed on the screen).
  - Test tags in `TodayTags`: `ENTRY`, `SEND`, `SHEET`, `SHEET_STATUS_<s>`, `SHEET_PRIORITY_<p>`, `SHEET_DELETE`,
    `NOTE_FIELD`, `NOTE_SET`, `SNACKBAR`, `UNDO`, `CHECK_<id>` (or a check tag on each row). The test writer and
    the device tests find nodes by these.
  - androidTest callers still compile (learnings: slice 0 reaches androidTest).
- Done when: green, and `./gradlew compileDebugAndroidTestKotlin` passes.

## Slice 1 — Targeted undo in the core
- ACs: AC-12 (core part), AC-13 (core part)
- Files: `internal/core/undo.go` (stamp, merge re-stamp), `planner.go` (`apply` stamps after `announce`; `Redo`
  re-stamps; `Undo`/`UndoAt` share a private `undo(ctx, client, guard *uint64)`), `undo_test.go`/`planner_test.go`
  (table: matching revision undoes; mismatch, empty history, later command, coalesced priority run (newest
  revision), redo re-stamp, dropped-by-remote → ErrPrecondition and the step stays), docs: `docs/adr/0041-android-editing-and-targeted-undo.md`,
  plus the amendment notes on 0005, 0013 and 0039.
- Reuse: `history`, `histories.drop`, `apply`.
- Acceptance tests to turn green: `test/acceptance/android-editing` AC-12 (delete → other command → guarded undo
  of the delete fails; delete → guarded undo restores the task and its subtasks, and an earlier completion stays)
  and AC-13 (delete, then a winning remote write via the `Replica` harness → FAILED_PRECONDITION, nothing changed).
- Done when: green (+ `make breaking BREAKING_BASE=origin/mobile`).
- Depends on: 0

## Slice 2 — Pending overlay, predictions and the serial writer (move collapse onto it)
- ACs: AC-17, AC-18, AC-23 (and android-today's collapse ACs stay green)
- Files: `core/EditWriter.kt` (Channel drain in CoreHolder's process scope), `CoreHolder.kt`, `today/Pending.kt`,
  `today/Predict.kt` (`predict` for every `Edit`, `predictedNote`), `TodayRows.rows()` takes the predicted view,
  `TodayViewModel` (collapse via `Pending` + writer, silent on failure; `received` on each view).
- Unit tests: `PredictTest.kt` (table per edit, including the note rules, Uncomplete → reopen/TODO, Delete removes
  subtasks, Restore at its index, Add appended), `PendingTest.kt` (settle before/after view, stale tokens, drop),
  `EditWriterTest.kt` (order, failure isolation, survives the submitter's scope cancel).
- Acceptance tests to turn green: JVM AC-17, AC-18 (once slice 3's tap exists, AC-18 is exercised through
  `tapCheck`; here via `setPriority` twice if the test writer chose it) and AC-23 (recording client decorator).
  The existing `TodayAcceptanceTest`/`TodayViewModelTest` stay green.
- Depends on: 0
- Risk: highest (the overlay is shared by every later slice). Built early.

## Slice 3 — Status check tap, grace period, failure notice
- ACs: AC-5, AC-6, AC-7, AC-19 (edit part)
- Files: `TodayViewModel` (`tapCheck` mapping, grace ids with 2 s jobs, `Notice.Failed` from a `ConnectException`),
  `TodayRows` (keep grace ids while hidden), `TodayScreen` (clickable 48 dp `StatusCheck` with `onClickLabel`
  Start/Complete/Reopen, `SnackbarHost` + dark snackbar for notices), `MainActivity` (a `TodayActions` object),
  strings.
- Unit tests: VM grace with a test dispatcher (virtual time), the tap mapping table.
- Acceptance tests to turn green: JVM AC-5, AC-7, AC-19 (edit); device AC-5, AC-6, AC-7, AC-19 (edit).
- Depends on: 2

## Slice 4 — Action sheet: status, note and priority
- ACs: AC-8, AC-9, AC-10, AC-11, AC-16
- Files: `today/TaskSheet.kt` (option A: title, 7 status rows with `StatusCheck` and tick, inline note field under
  a waiting status or Blocked with Set, `SingleChoiceSegmentedButtonRow` priority for top-level tasks, red Delete row
  wired in slice 5), `TodayScreen` (row click "Edit task" → sheet host by `rememberSaveable` id; the sheet closes
  when the id leaves the predicted view; IME insets), `TodayViewModel.setStatus/setPriority`, strings.
- Acceptance tests to turn green: JVM AC-9, AC-10, AC-11; device AC-8, AC-9, AC-10, AC-11, AC-16.
- Depends on: 3

## Slice 5 — Delete with Undo
- ACs: AC-12, AC-13, AC-14, AC-15
- Files: `TodayViewModel` (`delete`, `DeleteUndo`, `undoDelete` with `step_revision`, `Notice.Deleted`/`CantUndo`,
  8 s timeout, cleared by any other intent edit (not collapse), `onBackground`), `TaskSheet` Delete row,
  `TodayScreen` (Undo action, `LifecycleEventEffect(ON_STOP)`), strings ("Deleted “X” and N subtasks").
- Acceptance tests to turn green: JVM AC-12, AC-13 (FAILED_PRECONDITION → CantUndo), AC-14 (virtual time), AC-15;
  device AC-12, AC-14.
- Depends on: 1, 4

## Slice 6 — Entry bar (add)
- ACs: AC-1, AC-2, AC-3, AC-4, AC-19 (add part)
- Files: `today/EntryBar.kt` (option A docked bar: faint +, `BasicTextField` with a 1,000-char input
  transformation, `ImeAction.Done` adds and keeps focus, send arrow when non-blank), `TodayScreen` (bar at the
  bottom with `imePadding`, the snackbar above it, scroll to the new row), `TodayViewModel.add` (UUID `task_id`,
  today's local date, `restoreTitle` on failure), strings.
- Acceptance tests to turn green: JVM AC-1, AC-2, AC-4, AC-19 (add); device AC-1, AC-2, AC-3, AC-4.
- Depends on: 2 (independent of 3–5, but built after them to keep TodayScreen edits serial)

## Slice 7 — TalkBack, sync check and performance
- ACs: AC-20, AC-21, AC-22
- Files: semantics polish across the check, row ("Edit task" custom action/click label), sheet (selected states,
  focus in and back), entry ("New task", the "Added X" polite live region), snackbar (announced; Indefinite
  while TalkBack is on, recommended a11y timeout); `EditingA11yTest.kt`, `EditSyncTest.kt` (peer), `EditingPerfTest.kt`
  (`@Perf`: tap→frame ≤ 16 ms with the perf data), plus a re-run of `TodayPerfTest`.
- Acceptance tests to turn green: device AC-20, AC-21, AC-22 (perf local only, reported).
- Depends on: 3–6

## Slice 8 — Docs and wrap-up
- ACs: none new (traceability)
- Files: `docs/design.md` (an Android editing section: entry bar, check, sheet, delete Undo), `docs/architecture.md`
  if it describes the Android overlay, `test/acceptance/android-editing/README.md` final AC → test map, and a
  check that every AC has its `// AC-n:` home.
- Done when: green, plus a full `make android-test-device` run (all Today/sync/editing classes) reported.
- Depends on: 7

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 6 |
| AC-2 | 6 |
| AC-3 | 6 |
| AC-4 | 6 |
| AC-5 | 3 |
| AC-6 | 3 |
| AC-7 | 3 |
| AC-8 | 4 (subtask priority: 88acff8) |
| AC-9 | 4 |
| AC-10 | 4 |
| AC-11 | 4 |
| AC-12 | 1 (core), 5 (phone) |
| AC-13 | 1 (core), 5 (phone) |
| AC-14 | 5 |
| AC-15 | 5 |
| AC-16 | 4 |
| AC-17 | 2 |
| AC-18 | 2 (or 3, through the tap) |
| AC-19 | 3 (edit), 6 (add) |
| AC-20 | 7 |
| AC-21 | 7 |
| AC-22 | 7 (guard 100 ms; frame budget human check, settled) |
| AC-23 | 2 |


Build record: slices 5 and 6 were committed together (183ce99). All 23 ACs green as of a179776 (device 79/79, perf 7/7).
