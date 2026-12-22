## Reviewer: combined
## Scope checked
Full feature range d046b2f..6e45bbc. I read the spec first, then the main-source diff (DragLayer, DropTarget, Drops, Landing, DateLadder, Calendar, MonthGrid, TodayScreen, WeekAgenda, HapticTrace, strings), then design.md, settled.md, implementation-notes.md and checks.md. I also read TodayRows.kt and TodayUiState.kt to see how the lifted block is built, and listed the acceptance tests, the README map, and the git history of the tests after 8235a5e. Commands: `git diff` / `git log` on the range and greps across `android/`, `docs/`, `test/` and the brain. I ran no builds; I relied on checks.md. Security, API, UX and UI were not reviewed in depth because the ux specialist runs this round.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | DateLadder.kt `dateForms`; TodayScreen.kt Header picks the ladder form and steps the context line down during composition; DateRow keeps date and controls on one row |
| AC-2 | met | DateRow gives the date `width − controls`; forms use `softWrap=false`, never ellipsized; TodayButton, ViewSegment and DayButton are 48 dp; the done toggle has a 48 dp minimum |
| AC-3 | met | `TodayButton` → `actions.goToday`, label "Go to today" (TodayScreen.kt ~1205) |
| AC-4 | met | the date button's contentDescription is `"$context, $label"` with `label = dayDate(...)`, not the short form; stateDescription is Show/Hide month |
| AC-5 | met | `snapTargetAt` + `DragState.retarget` + `fits` (line + 4 dp ≤ probe = finger − 32 dp); card bottom = min(finger − 40 dp, indicatorTop − 6 dp) |
| AC-6 | met | CHILD candidate on E (wholly above the probe); tint and pill drawn inside the target row (DragLayer.kt) |
| AC-7 | met | `retargetWeek` with HEADING/ADD items, `endOfDay`, DayHeading `drop` highlight |
| AC-8 | partially met | `cellAbove` at the probe works, but during autoscroll a list line shows together with the highlighted cell (PRAC-1) |
| AC-9 | met | e<0 → TOP of the first row; trailing → BOTTOM of the last; autoscroll calls retarget |
| AC-10 | met | `dropInPlace` gate in both retargets; null target → `release()` returns null |
| AC-11 | partially met | the "+N subtasks" count is 0 for a collapsed parent (SPEC-1) |
| AC-12 | met | every haptic site goes through `HapticTrace.perform`; no new haptic calls |
| AC-13 | met | `ViewSwitch` on the context line, `actions.showMode` |
| AC-14 | met | no gesture added |
| AC-15 | met | Role.Tab segments "Day view"/"Week view"; card `invisibleToUser`; move actions untouched |
| AC-16 | met | glide Animatable starts at 1f when animators are off; switch and heading have no animation |
| AC-17 | met differently / unverified on AVD | Day↔Week and drop budgets met; the AVD drag-jank test can't run (environmental, see checks) |

### SPEC-1 [blocking] A collapsed parent's lifted card doesn't say its subtasks move
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/DragLayer.kt` (`val subtasks = l.block.size - 1`); `DragState.lift` builds `block` from the shown rows only.
- **Rule:** spec "Drag landing": "If subtasks are collapsed, it also shows how many move along." AC-11. design.md says to show a "+N subtasks" chip when the task has subtasks.
- **Evidence:** TodayRows.kt:52 (`if (!expanded) continue`) leaves a collapsed parent's subtasks out of `rows`. So `l.block = {T}`, `subtasks = 0`, and no chip shows, although T1 and T2 move with T. The count is also low when completed subtasks are hidden (`showCompleted` off, TodayRows.kt:54): all subtasks move, but only the shown ones are counted.
- **Fix:** take the count from the parent's `RowUi.progress?.total` (every subtask, hidden ones included), not from the shown block.

### PRAC-1 [blocking] With the grid open, autoscroll shows a list line next to the hovered cell, and the drop goes to the cell
- **Where:** `TodayScreen.kt` TaskList autoscroll `LaunchedEffect` (`drag.retarget(...)`; `publishLanding()`); `WeekAgenda.kt` same block (`drag.retargetWeek(...)`); `onRelease` (`cell != null` wins over `point`).
- **Rule:** spec "What you see is what you get". design.md: "A non-null `cellAbove` clears the list target: no line."
- **Evidence:** the hover is set and the list target cleared only in `onDrag`. The autoscroll loop calls `retarget` every frame and sets `drag.target` again without reading the hover. Scenario:
  1. Grid open, list scrolled down, the task is dragged up to the list's top edge (finger < 48 dp, so autoscroll runs).
  2. The probe (finger − 32 dp) is within `GRID_SLACK` of the grid, so `cellAbove` hovers a cell.
  3. Each autoscroll frame redraws an insertion line in the list while the cell stays highlighted, and the card is placed `belowFinger`.
  4. On release, `onRelease` sends `moveToDay(id, cell)`: the task moves to another day while a line in the list showed a reorder.

  This is new: before this feature the hover needed the finger itself in a cell, and a finger inside the list's autoscroll zone never was.
- **Fix:**
  - In both lists, the autoscroll step must keep the cell/list exclusivity: re-read `cellAbove` at the probe and clear the list target when a cell hovers, or skip the retarget while `hover != null`.
  - Add a device or JVM case: grid open, list scrolled, finger held at the top edge. It should show one indicator, and the release should match it.

### TEST-1 [major] AC-11's collapsed case and the grid+autoscroll case are untested
- **Where:** `androidTest/.../PolishTest.kt` `ac11_theLiftedCardSaysWhatMoves` (only expanded parents); no test drags at the list's top with the grid open.
- **Rule:** checklist §3.1. Every Behavior line and AC path has a test.
- **Evidence:** both bugs above pass the current suite.
- **Fix:** add the collapsed-parent card check to ac11, and the PRAC-1 regression case.

### CONS-1 [minor] The android-gestures acceptance README still names the removed `rowTargetAt`
- **Where:** `test/acceptance/android-gestures/README.md:29`
- **Evidence:** `rowTargetAt` and `ItemSpan` were deleted; `snapTargetAt` supersedes them. GesturesAcceptanceTest's doc comment was updated, the README wasn't.
- **Fix:** name `snapTargetAt` (since android-polish).

### ARCH-1 [minor] The snap band differs from design when nothing follows E
- **Where:** `DropTarget.kt` `liftedBand`
- **Evidence:** design's table says "the lifted space, or 48 dp when there is none". The code uses E's own height, and implementation-notes [slice 3] doesn't call it a deviation. This only affects the CHILD zone size below the last row.
- **Fix:** use 48 dp (in px), or record the choice as a deviation.

### PRAC-2 [minor] The header width ignores the horizontal safe-drawing insets
- **Where:** `TodayScreen.kt` Header (`LocalWindowInfo.current.containerSize.width`)
- **Evidence:** the screen Column applies `windowInsetsPadding(WindowInsets.safeDrawing)`, so with side insets (3-button nav in landscape, side cutouts) the header is narrower than the window. The ladder could then pick a form that doesn't fit, and the label wraps. Landscape is not a target, so this is best effort.
- **Fix:** subtract the horizontal safeDrawing insets from the window width.

### PRAC-3 [minor] During the 140 ms glide after the lift, the card can overlap a line
- **Where:** `DragLayer.kt` card offset (`from + (top - from) * glide.value`)
- **Evidence:** the card starts under the finger (`finger − grabDy`) and reaches its place only after `CARD_GLIDE_MS`. A very fast move to another gap inside those frames can draw a line under the card. AC-5 says "every frame", but the tests hold 10 frames after the lift. It is unlikely in real use.
- **Fix:** optionally, while `glide` runs, base the indicator clearance on the card's final position, or snap the glide when a target appears.

## Learnings candidates
- When a read point moves (probe above the finger), every path that recomputes targets (move, autoscroll step, cell hover) must apply the same exclusivity rule. A rule enforced only in `onDrag` is undone by the autoscroll loop. Put the "one indicator at a time" check in one function that both paths call.
- "How many move along" counts come from the model (`progress.total`), never from what is laid out: collapsed and hidden-completed rows are absent from `rows`.
