# Round 1 verdict: FIX
Two bugs need fixing. A collapsed parent's lifted card doesn't say its subtasks move, which the spec requires (AC-11). With the month grid open, the autoscroll step draws a list line beside the hovered cell, and the release then moves the task to the cell's day. Neither has a test. The device run also wasn't green at HEAD: its last full runs used an older commit, and only some tests were re-run after the fixes. The UX findings are minor and deferred.

## Fix brief
### FX-1 (from SPEC-1, TEST-1) The lifted card counts every subtask that moves
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/DragLayer.kt`, in `DragLayer`, the line `val subtasks = l.block.size - 1`.
- **Problem:** the count comes from the shown block. A collapsed parent's subtasks are not in `rows` (TodayRows.kt:52), so the card shows no "+N subtasks" although they all move. When completed subtasks are hidden, the count is too low.
- **Expected outcome:**
  - The card shows "+N subtasks" with N equal to all the parent's subtasks (`progress.total`), whether the parent is collapsed or expanded and whether completed subtasks are shown or hidden.
  - `PolishTest.ac11` gets a collapsed-parent case: the card says "2 subtasks", and T1 and T2 move with T. The case fails without the fix.

### FX-2 (from PRAC-1, TEST-1) One indicator at a time while autoscrolling with the grid open
- **Where:**
  - `TodayScreen.kt`, TaskList's autoscroll `LaunchedEffect`.
  - `WeekAgenda.kt`, the same block.
  - These interact with the `onDrag` cell hover and with `onRelease`, where the cell wins.
- **Problem:** only `onDrag` sets the month-cell hover and clears the list target. Each autoscroll frame calls `retarget`/`retargetWeek`, which sets the list target again. With the grid open and the finger at the list's top edge, the probe sits within `GRID_SLACK` of the grid, so a cell is highlighted and an insertion line is drawn at the same time. The release then moves the task to the cell's day.
- **Expected outcome:**
  - In Day and in Week, the cell rule and the list rule are applied the same way on drag moves and on autoscroll steps. One option is a single helper that reads `cellAbove` at the probe, sets the hover, and clears the list target when a cell hovers.
  - Only one indicator is ever shown, and the release does what that indicator showed.
  - A regression test covers it: grid open, list scrolled, finger held at the top edge. It fails without the fix.

### FX-3 (checks gate) A green device run at HEAD
- **Where:** checks.md. The device `connectedDebugAndroidTest` row (exit 1) is from runs at 4ee0fe4; at 6e45bbc only some tests were re-run.
- **Problem:** there is no full green run of the `dev.nacx.dayplan.today` package (not @Perf) at the branch head. The batch-only wait timeouts (CalendarViewsTest ac17 "Kilo", ac22 "Hide month", PolishTest.ac2) were not seen in the base-mobile comparison runs.
- **Expected outcome:**
  - After FX-1 and FX-2, run the full package twice and record both results in checks.md.
  - A failure that also happens on base mobile d046b2f is documented as pre-existing, to be fixed at its cause in a separate PR on mobile.
  - A failure that happens only on this branch is root-caused and fixed here, not re-run until it passes.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| UX-1 | minor | The landing label's polite live region rewrites on every target change | TalkBack users move tasks with the move actions, not by touch drags. Worth confirming on the AVD, but nothing shows it misbehaving. |
| UX-2 | minor | The landing label's ellipsis can cut the moved title | The spec doesn't require the label (settled: the words label is a design choice). Polish only. |
| CONS-1 | minor | The android-gestures README still names `rowTargetAt` | Documentation only. Can be fixed alongside FX-1/FX-2 at no cost. |
| ARCH-1 | minor | The snap band when nothing follows E uses E's height, not 48 dp | Only changes the size of the CHILD zone under the last row. No spec impact. |
| PRAC-2 | minor | The header width ignores the horizontal safe-drawing insets | Only matters with side insets (landscape), which the spec doesn't target. |
| PRAC-3 | minor | The 140 ms glide after the lift can overlap a line | Needs a full-row move within 140 ms of the lift. The user approved the glide in the design. |
| checks: android-perf (3 drag-jank tests) | minor | The AVD autoscroll drag-jank tests can't lift rows | Environmental and pre-existing: UiAutomation-injected touches don't lift rows on this AVD, base fails the same way (learnings.md:346), and android-calendar r1 handled it the same way. The Nord 4 ≤ 1 % janky check stays a human check. |
| checks: CalendarPerfTest "multithreaded access" | minor | Busy-poll race in the test | Reproduced on base d046b2f. Fix it at its cause in a separate PR on mobile. |

## Rejected
| ID | Reason |
|---|---|
| — | none |

## Learnings candidates
- When a drag's read point moves (a probe above the finger), every path that recomputes targets (the move, the autoscroll step, the cell hover) goes through one function that enforces "one indicator at a time". A rule that only `onDrag` enforces is undone by the autoscroll loop.
- Counts of "what moves along" come from the model (`progress.total`), never from the laid-out rows: collapsed and hidden-completed rows are not in `rows`.
