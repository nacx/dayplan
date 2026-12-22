## Reviewer: combined
## Scope checked
- Round-2 range `5cade95..175b2e4` (one commit, "review round 1"). I read the whole `diff.patch` and checked each round-1 fix item (FX-1, FX-2, FX-3) against the code at HEAD.
- Code read: `TodayViewModel.kt` (the `views` flow, `received`, `viewWith`, `shownTask`, `locate`, `delete`, `undoDelete`, `nest`/`unnest`, `dropIn`), `Predict.kt` (`predict`, the `Edit.day` scoping, `predictWeek`/`moveInWeek`, `predictTask`), `Drops.kt` (`rowMoves`), `MonthGrid.kt` (`MonthTargets`, the `SideEffect`, `Cell`), `TodayScreen.kt` (the Day `TaskList` row wiring, `monthTargets`, the sheet's `gone` effect), `WeekAgenda.kt` (the row wiring), and the new tests `CalendarReviewTest.kt` and `MonthTargetsTest.kt`.
- Searched for how `MonthTargets` is used: only the header grid passes `targets`, the picker sheet doesn't. Searched for every write of `lastWeek`/`lastView`. Read round-1 `verdict.md` and `combined.md`, `checks.md` and `implementation-notes.md`.
- I ran no commands of my own. `checks.md` is all green: lint, test, breaking, check, 230/230 JVM tests, and 47/47 device tests including `CalendarReviewTest`.
- The api specialist owns the proto doc change (API-1), so I didn't review it in depth. I only confirmed that the generated Go, TS, Java and OpenAPI files are regenerated to match it.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 – AC-9 | met | Unchanged since round 1 (see round-1 table). The `views` WEEK branch now skips the null `onStart`, but it still streams the same `weekViews(from)` |
| AC-10 | met | `delete()` now uses `viewWith(id)`, which finds the task's own section. `Edit.Delete` has `day == null` in `Predict.kt`'s `Edit.day` (only Add/Restore/Move are day-scoped), so the predicted delete removes every copy in the week. `DeleteUndo` and `Edit.Delete` use that section's day. `CalendarReviewTest.aRowOfAnotherDaysSectionDeletesWithUndo` swipe-deletes a row in another section of next week and taps Undo. Without the fix `delete` returned early, so `stored(v) == null` never held and the test would have failed |
| AC-11, AC-12 | met | unchanged |
| AC-13 – AC-16 | met | unchanged |
| AC-17 | met | `MonthTargets.show(days)` is called from a `SideEffect` keyed on `ui.month`. It runs after composition and before layout's `onGloballyPositioned` writes, prunes stale keys, and `dayAt` filters on `shown`. `MonthTargetsTest` plants stale December bounds after paging to January and asserts every January slot. The filter in `dayAt` is what makes it pass, because the stale writes happen after `show` |
| AC-18 | met | unchanged. The picker now also closes when its sheet closes because the task left (round-1 PRAC-4, fixed in passing) |
| AC-19 – AC-21 | met | unchanged |
| AC-22 | met | Week rows now pass `moves = rowMoves(section's dropRows, id, s.day)`, a `titleOf` over the section, and `moveDay = s.day`. `moveActions` routes Move up/down to `dropIn(id, day, d)`, Make subtask of to `nestIn` and Move out of to `unnestIn`. `unnest(id, day)` reads the next row from that day's section. `CalendarReviewTest.aRowOfAnotherDaysSectionOffersTalkBackMoves` asserts that the actions exist and runs Move up |
| AC-23 | met | unchanged |
| AC-24 | met (the AVD drag-jank run is still unverified, for environmental reasons) | unchanged from round 1 |

Round-1 fix items:
- **FX-1:** resolved. The JVM half of the requested tests is missing (TEST-1, minor).
- **FX-2:** resolved, with a JVM test.
- **FX-3:** resolved. The device test runs Move up. Nest and unnest in Week are only checked as offered labels or not exercised at all, which is acceptable because they reuse the Day path with an explicit day.

### TEST-1 [minor] FX-1 got only the device test; there is no JVM test for deleting and undoing in a non-shown Week section
- **Where:** `android/app/src/test/java/dev/nacx/dayplan/today/`. No test there calls `delete`/`undoDelete` in Week mode on a section other than the shown day's.
- **Rule:** The round-1 FX-1 brief asked for "a JVM test and a device test".
- **Evidence:**
  - `grep` finds `delete(`/`undoDelete` only in `EditingAcceptanceTest.kt`, which runs in Day mode.
  - The device test does catch the regression: without the fix, `delete` returns early.
  - The JVM level doesn't cover two things:
    - the prediction: every copy of a carried task disappears in the next frame;
    - the Undo index and day, which come from the task's own section.
- **Fix:** Add a JVM test in `CalendarAcceptanceTest`: in Week, delete a task in another day's section, assert it is gone from every section of the next state, then `undoDelete` and assert it is back at its index in that section. Not blocking: the device test covers the behaviour end to end.

### PRAC-1 [minor] Deferred round-1 PRAC-3 was changed in passing, with no test and no note
- **Where:** `TodayViewModel.kt:202-209`. The WEEK branch now emits `lastWeek` only when it matches, and never null.
- **Rule:** Every behaviour change gets a test. The implementation notes record deviations from the brief.
- **Evidence:**
  - After this change, `state` keeps its last value until the new week's first view arrives (about 70 ms):
    - Day→Week shows the Day list, with Day's tab selected;
    - a week step shows the old week.
  - The earlier behaviour was a `Starting` header in Day chrome. The new one is better and is internally consistent: actions read `lastView`/`lastWeek`, which match what is on screen.
  - No test pins it, and `implementation-notes.md` doesn't mention it.
- **Fix:** Add a line to the implementation notes. Optionally add a JVM test asserting that no `Starting` state is emitted during a Day→Week switch.

### CONS-1 [minor] Week rows rebuild their section's drop rows for each row's semantics
- **Where:** `WeekAgenda.kt:259`, `moves = { rowMoves(s.rows.map { it.dropRow(s.day) }, row.id, s.day) }`.
- **Rule:** Day computes `dropRows` once and passes the same list to every row (`TodayScreen.kt:821`).
- **Evidence:** Each row's semantics block maps the whole section, so a section costs O(n²). The cost only appears when semantics are read (TalkBack or tests), and sections are small.
- **Fix:** Hoist `val dropRows = s.rows.map { it.dropRow(s.day) }` and a `titles` map per section, as Day does.

## Learnings candidates
- A fix brief that asks for "a JVM test and a device test" is checked half by half. A device test that catches the regression end to end doesn't cover the frame-by-frame prediction, which only a JVM test can pin (TEST-1).
- A registry of positions keyed by content is pruned by the composable that knows the shown set, in a `SideEffect` (it runs after composition and before layout's position writes). Lookups also filter on that set, because a late write from a disposed child can still land (FX-2).
