## Reviewer: combined
## Scope checked
I reviewed the full feature range b9c807a..5cade95, round 1, in lean mode with the api and ux specialists running in parallel. Files read:
- Core: `internal/core/{dayview,watch,drop,core}.go`, `internal/adapter/connectapi/{server,convert,validate_test}.go`
- Android: `TodayViewModel.kt`, `TodayUiState.kt`, `Predict.kt`, `Drops.kt`, `DragLayer.kt`, `WeekAgenda.kt`, `MonthGrid.kt`, `TaskSheet.kt`, `TodayScreen.kt`, `Calendar.kt`, `Pending.kt`, the prefs and `MainActivity.kt`
- Tests: `CalendarAcceptanceTest.kt` (AC-10, AC-12), `CalendarViewsTest.kt` (AC-10, AC-17, AC-18)
- Factory files: spec, settled, implementation-notes and checks; I grepped design.md for TalkBack.

Commands: `git diff`/`git show` on the range, and `git log` on the acceptance tests to check for weakening. Commit 40fca61 only stabilises how the AC-9 test reads its drag points; nothing was weakened. Checks are green apart from one AC-24 perf run that is environmental; origin/mobile fails identically.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `TodayViewModel.kt` `views` WEEK → `weekViews(from = weekStart)`; `WeekAgenda.kt` DayHeading with today marker; `Calendar.kt` `weekLabel` |
| AC-2 | met | `dayview.go` `daysView`/`shownDays` (each day = `viewOf`, carried into today); `TodayViewModel.kt` sections built from `w.daysList` |
| AC-3 | met | `go()`/`showMode` keep `shownDay`; `WeekAgenda` LaunchedEffect(first, shownDay) scrolls to `h:<day>` |
| AC-4 | met | `go()` steps 7×delta in Week; `Header` `away = start != today.weekStart()` |
| AC-5 | met | `prefs.view` read at init; `onForeground` folds month and picker, resets `shownDay` |
| AC-6 | met | `WeekAgenda` onRelease → `dropIn(id, targetDay, point)`; core `cellDrop`/`land`; `predictWeek`/`moveInWeek` |
| AC-7 | met | `weekDrop` on a heading or add row → `Drop()`; core `appendDrop` |
| AC-8 | met | `land` sets Parent "" (subtask leaves); the move path carries subtasks |
| AC-9 | met | `resolveDrop` refuses a completed non-shown task; `weekDrop` returns null for a done task on another day |
| AC-10 | **partially met** | delete is a no-op outside the shown day's section (PRAC-1) |
| AC-11 | met | WatchDays rebuilt on commit (`watchView`) |
| AC-12 | met | `moveFailure` → `Notice.MoveRefused`; JVM test ac12 |
| AC-13 | met | `toggleMonth`, `MonthGrid`, `monthGrid()` Monday-first |
| AC-14 | met | `daysCounts` with `shownDays` (carried tasks counted into today); `monthUi` open = open + inProgress |
| AC-15 | met | `pageMonth`; grid swipe pages ±1; `goToday` pages back without folding |
| AC-16 | met | `pick()` folds the grid and sets `shownDay` |
| AC-17 | **partially met** | works on the first month shown; after paging the grid, drops can land on the wrong day (PRAC-2) |
| AC-18 | met | `TaskSheet` picker → `moveToDay` → `dropIn(Drop())`; DONE has no action |
| AC-19 | met | header `detectHorizontalDragGestures` removed |
| AC-20 | met | `DateRow` custom Layout wraps the controls below; label `IntrinsicSize.Max` |
| AC-21 | met | `DragLayer` `HintTab` sits outside the float, flips above near the bottom |
| AC-22 | partially met | the listed items are present; Week rows lack the Day rows' TalkBack move/nest actions (SPEC-1) |
| AC-23 | met | `ValueAnimator.areAnimatorsEnabled()` → `EnterTransition.None`/`ExitTransition.None` |
| AC-24 | met (drag jank on the AVD unverified, environmental) | checks.md: 5/6 measured within budget; the drag-jank run can't lift a row on this AVD, as on baseline |

### PRAC-1 [blocking] Deleting a task from any Week section other than the shown day's does nothing
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayViewModel.kt:651-656` (`delete`); `received(w: WatchDaysResponse)` at ~775-780.
- **Rule:** AC-10 ("Week rows are fully editable", swipe left and Undo); spec Week agenda "Rows are the same rows as in Day, with every action".
- **Evidence:** In Week, `received(w)` sets `lastView` to the shown day's section only. `delete(id)` then calls `locate(lastView-predicted, id)` and returns silently when the task isn't there.
  - Failure scenario: Week on the current week (shown day = today, Tuesday). The user swipes Thursday's row left, or taps Delete in its sheet, or uses TalkBack's Delete. Nothing happens: no pending edit, no snackbar, no core call.
  - `toggleDone` and `setStatus` work because they go through `shownTask` → `viewWith`; delete wasn't ported.
  - Also, `Edit.Delete(day = today)` hides a carried task only in today's section; its copy under its own day stays until the core confirms.
  - Untested: JVM and device AC-10 delete only rows in today's section (`CalendarViewsTest.kt:490`).
- **Fix:**
  - In Week, find the task's own section's view, as `viewWith` does, and use that view's day for `DeleteUndo` and `Edit.Delete`. Make sure the predicted delete also removes a carried task's other copy (e.g. `day = null` in Week).
  - Add a JVM test and a device test that delete and undo a row in a section other than the shown day's.

### PRAC-2 [blocking] Month-cell drop targets keep stale cells after paging, so a drop can land on the wrong day
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/MonthGrid.kt` (`MonthTargets.cells`, `Cell` → `onGloballyPositioned { targets.cells[c.day] = … }`, `dayAt` = `cells.entries.firstOrNull { contains }`); `TodayScreen.kt` (`cells.clear()` only when the grid folds).
- **Rule:** AC-17 and spec "Drop on a day" ("The task moves to the end of that day").
- **Evidence:** `cells` is keyed by date and never pruned while the grid stays open.
  - After paging (or reopening the grid on another month), the previous month's dates keep their rects, which sit exactly where the new month's cells are.
  - `dayAt` returns the first matching entry in ConcurrentHashMap's arbitrary order. A row dropped on the 7 Jan cell after paging Dec → Jan can therefore resolve to a December date in the same slot, and `moveToDay` moves the task there.
  - In that case no cell highlights, since `hover` names a date that isn't in the grid.
  - Untested: the device AC-17 test drops only on the initially shown month.
- **Fix:** Keep exactly the shown month's cells. Clear or replace the map when `ui.month` changes, or check that `dayAt` results are in `ui.cells`. Add a test that drops after paging the grid.

### PRAC-3 [major] Each week step and each Day→Week switch shows the header in Day mode for several frames
- **Where:** `TodayViewModel.kt` `views` WEEK branch: `.onStart { emit(lastWeek?.takeIf { it.from == from }) }`. `lastWeek` is null after Day, and doesn't match after a step, so this emits null → `TodayUiState.Starting`. `TodayScreen.kt` renders Starting as `Header(HeaderUi(state.day, state.today), …)`, with mode defaulting to DAY.
- **Rule:** Spec Views and switching ("the header names what is shown"; switching "needs no new screen"); tenets (in place, minimal and polished).
- **Evidence:** Between the tap and the first WatchDays value (measured at 70 ms for Day↔Week and 77 ms for a week step in checks.md, so several frames):
  - the list disappears;
  - the tabs show "Day" selected;
  - the big label shows a single date ("29 December") with a weekday context line instead of the week range;
  - then the screen flips back to Week.

  Week→Day doesn't flicker, because `lastView` is reused.
- **Fix:** Keep the previous Ready state until the new week's first value arrives, or at least carry `mode` into `Starting` and render the Week header (range, context and tabs). Add a check that the header never shows Day mode during a week step.

### SPEC-1 [major] Week rows lack Day's TalkBack move actions (Move up/down, Make subtask of, Move out of)
- **Where:** `WeekAgenda.kt` calls `TaskRow(row, onToggleCollapsed, actions, onOpen, flash, dimmed, modifier)` with no `moves` or `titleOf`, so `RowMoves(null, null, null, false)` applies. Compare `TodayScreen.kt:813` (`moves = { rowMoves(dropRows, row.id, day) }`).
- **Rule:** Spec Goals ("Same … TalkBack support as Today") and Week agenda ("Rows are the same rows as in Day, with every action … drag to reorder, nest and un-nest within a day"); design component table ("The same TaskRow, swipes, sheet and TalkBack actions as Day"). Neither settled.md nor implementation-notes records this deviation.
- **Evidence:** With TalkBack, a Week row offers only Mark done, Delete and Move to day…. Reordering and nesting within a day are impossible in Week without drag.
- **Fix:**
  - Pass `moves` and `titleOf` per section: `rowMoves(section dropRows, id, s.day)`, with the move actions calling `dropIn(id, s.day, d)` rather than `drop` (which uses the shown day).
  - Make `nest`/`unnest` predict against the row's own section.
  - Extend the a11y test to a Week row.

### PRAC-4 [minor] A sheet closed by its task leaving keeps the "Move to day…" grid open for the next sheet
- **Where:** `TodayScreen.kt` `LaunchedEffect(gone) { if (gone) sheetFor = null }`.
- **Evidence:** Only `close()` calls `pickerMonth(null)`. If the task is deleted or moved by a sync while its picker is showing, `picker` stays set: the counts stream keeps running, and the next sheet opens straight on the grid instead of its actions.
- **Fix:** Also call `actions.pickerMonth(null)` when `gone`.

### PRAC-5 [minor] In Week, a month-cell drop or "Move to day…" to a day outside the shown week isn't predicted
- **Where:** `Predict.kt` `moveInWeek`: `if (t < 0) return days`.
- **Evidence:** The row stays in its section until the core's WatchDays value arrives. Day removes it at once (`predict` handles `Drop()` for another day).
- **Fix:** When the target day isn't in the week and `drop == Drop()`, remove the task from every section.

### CONS-1 [minor] Screen code reads the system clock and default locale instead of the VM's clock and the configuration locale
- **Where:**
  - `TodayScreen.kt` sheet `onMoveToDay` and `moveToDayAction`: `LocalDate.now()`
  - `TodayViewModel.kt`: `java.util.Locale.getDefault()` for `longDay`/`monthLabel`, while the header uses `LocalConfiguration.current.locales[0]`
- **Fix:** Use the injected clock and one locale source.

### UX-1 [minor] Noted in passing, for the ux specialist
- A task added from a Week section's add line isn't announced: the "Added …" live region is fed only by the bottom entry bar.
- The picker grid's selected ring marks the shown day, not the task's own day.

## Learnings candidates
- When a screen shows several days at once (the week agenda), every action that used to read a single "last view" must find the view of the task's own day. List each VM action that touches `lastView` and port each one; test one action per row on a day other than the shown one.
- A position registry keyed by content (cell → bounds) must be rebuilt when the content changes (paging), not only when its container goes away. Stale keys with overlapping bounds silently pick the wrong target.
- A view switch that reopens a stream must not pass through a loading state that renders the other mode's chrome; keep the last state, or carry the mode into the loading state.
