## Reviewer: combined
## Scope checked
- The round-2 diff (6e45bbc..181058f): DragLayer.kt (the card's subtask count), TodayScreen.kt and WeekAgenda.kt (`readCell` on drag moves and on autoscroll steps), the new tests in PolishTest.kt (ac11 collapsed parent, ac8_oneIndicatorWhileAutoscrollingUnderTheGrid), and the android-gestures README.
- Against round-1 FX-1..FX-3 and checks.md.
- Code read:
  - TodayRows.kt: `Progress.total = subtasksCount`, taken from the model whether the parent is collapsed or completed subtasks are hidden.
  - WeekAgenda.kt: `liftedRows` passed to DragLayer carry `progress`.
  - MonthGrid.kt: `cellAbove` and `hover`.
  - DragLayer.kt: `clearTarget`, `retarget`, `retargetWeek`.
  - TodayScreen.kt: the callbacks' `remember(drag)` and the autoscroll `LaunchedEffect(lifted?.taskId)` capture, including stale-closure checks on `day`, `shownDay` and the `rememberUpdatedState` delegates.
  - EditingTest.kt ac8.
  - learnings.md on known device flakes.
- Commands: sed/grep on the worktree; `git diff --stat` over the full feature range.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | unchanged since r1: `dateForms` ladder, one-row DateRow |
| AC-2 | met | unchanged since r1 |
| AC-3 | met | unchanged since r1 |
| AC-4 | met | unchanged since r1 |
| AC-5 | met | unchanged since r1: `snapTargetAt`, `retarget`, card clearance |
| AC-6 | met | unchanged since r1 |
| AC-7 | met | unchanged since r1 |
| AC-8 | met | `readCell()` now runs after `drag.move`/`moveInWeek` and after `retarget`/`retargetWeek` on each autoscroll step (TodayScreen.kt ~817/847/911; WeekAgenda.kt ~183/205/267). A hovered cell clears the list target, so only one indicator shows and the release follows `hover` |
| AC-9 | met | unchanged since r1 |
| AC-10 | met | unchanged since r1 |
| AC-11 | met | DragLayer.kt:389 `if (task?.depth == 0) task.progress?.total ?: 0 else 0`. `total` is the model's `subtasksCount` (TodayRows.kt:46-47), so the count is right whether the parent is collapsed or completed subtasks are hidden |
| AC-12 | met | unchanged since r1 |
| AC-13 | met | unchanged since r1 |
| AC-14 | met | unchanged since r1 |
| AC-15 | met | unchanged since r1 |
| AC-16 | met | unchanged since r1 |
| AC-17 | met differently / unverified on AVD | unchanged since r1: budgets met; AVD drag-jank is environmental (deferred in r1) |

### TEST-1 [major] FX-3 is not fully resolved: EditingTest.ac8's device failure is unexplained
- **Where:** checks.md, the row for device run 1 at 181058f.
- **Rule:** r1 FX-3 says a failure in the full-package runs is either shown on base mobile d046b2f (documented as pre-existing) or root-caused and fixed here, never re-run until it passes. The user's standing rule is to fix flakes at their cause.
- **Evidence:**
  - Run 2's PolishTest.ac12 failure is root-caused: logcat shows Espresso `onIdle` driving the main looper's draw from the instrumentation thread, the same "multithreaded access" crash reproduced on base in CalendarPerfTest. That matches how r1 treated the same class.
  - Run 1's `EditingTest.ac8_theSheetOpensFromTheRowAndClosesWithNothingWritten` ("the sheet closed: not within 15000 ms") only has "the action sheet is untouched by this feature; passed in 4 earlier runs". That is neither a base reproduction nor a cause.
  - The feature's code is on that test's path. Its last step is `openSheet(longPress = true)`: a long-press released without moving goes through the drag detector's lift and release (`onLift` → `drag.lift`, haptics trace, glide → `onRelease(!moved)` → `currentOpen`), and this feature rewrote that path (probe, card glide, HapticTrace).
- **Fix:** Read run 1's logcat around the failure and record the cause in checks.md.
  - If it is the same Espresso/Compose multithreaded harness exception (or another cause also reproducible on base d046b2f), document it as pre-existing, to be fixed in a separate PR on mobile.
  - If the drag path leaves state behind after a stationary long-press, for example a drag still lifted so the sheet's dismissal is swallowed, fix it here with a test.

### TEST-2 [minor] The one-indicator regression test covers Day only
- **Where:** PolishTest.kt `ac8_oneIndicatorWhileAutoscrollingUnderTheGrid`.
- **Evidence:** WeekAgenda.kt got the same `readCell` in its autoscroll lambda, but no Week case exercises it. The code has the same shape as Day's, so the risk is low.
- **Fix:** Optional: a Week variant of the same test.

### TEST-3 [minor] ac8's release check accepts any outcome
- **Where:** PolishTest.kt, the `when { lastCell / lastLine / else }` after the drag.
- **Evidence:** The per-frame assertion carries the regression; checks.md records it failing on the r1 code at frame 58. The release branch, though, only checks that the result agrees with the last frame. It never forces a frame where the cell is hovered, so "release does what the cell showed" could go unexercised if the timing changes.
- **Fix:** Optional: assert that at least one frame showed a cell (`lastCell` or a seen-cell flag) before the release.

Status of the round-1 fix items:
- **FX-1:** resolved. The count comes from the model, and a regression test fails on the old code (checks.md).
- **FX-2:** resolved. The cell rule runs on moves and on autoscroll steps, in both Day and Week, and a regression test fails on the old code.
- **FX-3:** partially resolved. See TEST-1.

No new ARCH, CONS or PRAC findings:
- The two `readCell` helpers are deliberate per-view twins: Day reads `current`, Week reads `currentSections` and `liftedDone`. They mirror the existing `publishLanding` pair.
- The README rename closes r1 CONS-1.
- The captured `day` and `shownDay` behave as before the change.

## Learnings candidates
- A checks-gate item that asks for "base reproduction or root cause" is resolved per failure: each failing test in each run gets its own cause line in checks.md. "Untouched by this feature" is not a cause, especially when the test's gesture goes through the feature's code (a stationary long-press goes through the drag detector).
