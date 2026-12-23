## Reviewer: combined
## Scope checked
- I read the context pack, spec.md (and wrote the AC table before opening design.md), design.md, settled.md, implementation-notes.md and checks.md, and the full diff.patch (16 files).
- I read beyond the diff: `TodayScreen.kt` TaskList items (lines 980-1015), `WeekAgenda.kt` `cardPart`/DayHeading, `SubtasksCard.kt` drag and `AddSubtaskLine`, `TaskDetail.kt` page, Card and DetailCard insets, the theme colours in `Color.kt`, and the last two commits (`git show 358cf1c`, `d64a2e3`).
- I grepped for every use of `gapTopOf`, `gapAfter`, and the removed `LINE_DOT_REACH`, `lineExtent`, `LIFTED_ALPHA` and `Glyphs.DayView`/`WeekView`. Nothing removed is still referenced. `gapTopOf` and both `gapAfter`s are never read.
- UX was a specialist this round, so I didn't review the look in depth. The visual defects below are geometry bugs I could check in the code.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | pass | `PriorityChoice` measures the four full labels against `(window − 56 dp)/4`, which matches the real cell content width (page 16×2, inset 4×2, label pad 2×8). Tested by `UiTweaksTest.ac1` (text layout: 1 line, not ellipsized, in full, inside the cell) and the JVM `labelsFit` tests. |
| AC-2 | pass | Short form "Med" when any full label doesn't fit. The full name is the cell's `contentDescription` (a merged selectable, Role.RadioButton). Tested by `ac2` at 393/1.5, 393/2.0 and 360 at every scale. |
| AC-3 | pass | `selectable(onClick = onPriority)`. `ac3` taps by the full name and checks the stored priority, the selection and the row. |
| AC-4 | pass | Two 48 dp `Role.Tab` segments named "Day view"/"Week view", with the letters excluded from semantics. Tested by `ac4`. |
| AC-5 | pass | The switch stays 48 dp tall. Tested by `ac5` and `PolishTest.ac1` (run at d64a2e3). |
| AC-6 | partial | The human check on the Nord4 is still pending (checks.md). The thumb geometry is wrong (PRAC-2). |
| AC-7 | pass | 11 sp text, 14 sp trimmed line height, `RoundedCornerShape(50)`, `pillFill`, only on today's heading. `ac7` checks light and dark from a capture. |
| AC-8 | partial | The gap, chip, guard and slide are implemented and well tested. In Day, though, the dividers don't slide with their rows, so a hairline crosses every slid row (PRAC-1). |
| AC-9 | pass | `SubtaskDrag` uses `snapTargetAt`, the shared `LiftedChip`/`LandingGap` and the drawn-gap guard. Tested by `ac9_*` and the reduced-motion test. A look nit is in PRAC-4. |
| AC-10 | unverified at HEAD | The full `make android-test-device` ran at d64a2e3 minus the last two fixes. 358cf1c then changed the drag's slid-set logic (`DragLayer.show`/`shiftedFor`, `GapSlide.follow`, and all three lists' LaunchedEffect), and only UiTweaksTest, PolishTest, DetailsTest and CalendarViewsTest ran after it. GesturesTest, the A11y suites and the rest were not re-run (PRAC-3). |

### PRAC-1 [major] Day list: row dividers don't slide with the gap, so a hairline crosses each slid row
- **Where:** `android/app/src/main/java/dev/nacx/dayplan/today/TodayScreen.kt:988-990` (`itemsIndexed` content).
- **Rule:** AC-8. The rows after the gap slide down as a unit; "minimal + polished".
- **Evidence:**
  - In each Day item, `if (i > 0) HorizontalDivider(...)` is a sibling of `Box(Modifier.gapSlid(drag.slide, row.id))`, so only the Box gets the offset.
  - A LazyColumn item with several root children stacks them as separate placeables, so the divider of row k+1 stays at its laid-out y, which is row k's old bottom.
  - Row k is drawn 36 dp lower, and item k+1 (its divider included) draws after item k. So a 1 dp outline-variant line is drawn on top of slid row k, 36 dp above its bottom: through the title area of a ~52 dp row.
  - Failure scenario: Day with A, B, C, D. Lift D over the gap above B. B and C slide down, and the divider of C cuts through the slid B (the divider of B sits on the gap's top edge).
  - Week is unaffected: its divider is inside the slid `Box(...gapSlid...cardPart)` (`WeekAgenda.kt:289-290`).
- **Fix:** Put the divider inside the slid Box, as Week does, or wrap the item's divider and row in one slid container.

### PRAC-2 [major] Day/Week switch: the thumb sits 2 dp right of its slot and overflows the track in Week
- **Where:** `TodayScreen.kt` `ViewSwitch`: the thumb `offset` and `size`, with `thumbX = if (week) SWITCH_SEGMENT else 0.dp`.
- **Rule:** AC-6 (the chosen W-E look). Design: "inset 2 dp" inside a fully rounded track.
- **Evidence:**
  - The Box is 96 dp wide (two 48 dp segments). The track is drawn from x 4 to 92 dp.
  - The thumb is 48 − 4 − 4 = 40 dp wide at x = thumbX + 4 + 2. Day: 6..46 dp. Week: 54..94 dp.
  - So in Week the thumb sticks 2 dp past the track's rounded right end, onto the header background. In both states it is centred 2 dp right of its letter (thumb centres 26 and 74 dp, letter centres 24 and 72 dp).
- **Fix:** Slide the thumb by `SWITCH_SEGMENT − SWITCH_INSET_X` (Week thumb at 50..90 dp), or centre a thumb of width `SWITCH_SEGMENT − SWITCH_INSET_X − 4.dp` in each segment. Check both states against the track bounds.

### PRAC-3 [major] Checks gate: the full device suite wasn't run at HEAD after the last drag change
- **Where:** `review/round-1/checks.md`. Commit 358cf1c.
- **Rule:** AC-10. The approver's checks gate.
- **Evidence:** The full `android-test-device` run is "at d64a2e3 minus the last two fixes". 358cf1c changed what slides during every drag (the slid set over the whole list, `GapSlide.follow` from one `LaunchedEffect(drag)` in TaskList, WeekAgenda and SubtasksCard). After it, only four suites ran, and two of them failed in the batch.
- **Fix:** After PRAC-1 and PRAC-2, run the full `make android-test-device` at the new HEAD and record the results per suite. Keep the pre-existing perf and flake failures as recorded (see defer items).

### PRAC-4 [minor] Subtask gap: slid rows cover "Add a subtask", and the end gap draws over it
- **Where:** `SubtasksCard.kt`. `AddSubtaskLine` is not slid, and `DetailCard` clips to its rounded bounds.
- **Evidence:**
  - With the gap between subtasks, the last subtask slides 36 dp over the 48 dp add line.
  - A gap after the last subtask is drawn on top of the add line's text.
  - For a done task (no add line), the last slid row is cut by the card's clip.
- **Fix:** Optional. Slide the add line with the rows (or reserve the gap's height while a drag is on). UX may weigh this.

### CONS-1 [minor] Dead contract members: `DragState.gapTopOf`, and `gapAfter` on both drag states
- **Where:** `DragLayer.kt:100-104` and `:80`; `SubtasksCard.kt:381`.
- **Evidence:**
  - Nothing reads them; the guard uses `gapSpot` and `gapFits` directly.
  - `gapTopOf` would be wrong in Week: it passes task ids (`lifted.block`) where the items are keyed `r:day/id`.
  - `gapAfter` is snapshot state written on every move.
- **Fix:** Remove them, or use them. Note the change against the design's contract in implementation-notes.

### CONS-2 [minor] The guard formula differs from design.md, and no note records it
- **Where:** `DragLayer.gapFits` and the `SubtaskDrag.move` guard.
- **Evidence:**
  - Design: "kept only when gapTop + GAP_HEIGHT ≤ probe + 4 dp".
  - Code: `top + gapPx ≤ finger − GAP_THUMB_CLEAR` (= probe + 36 dp), which leaves 4 dp above the thumb zone.
  - The code matches the design's stated intent ("ends above the thumb zone"). The design's formula would reject almost every gap.
- **Fix:** One line in implementation-notes.

### TEST-1 [minor] Stale wording: rows "slid by the gap … include their graphics layer"
- **Where:** `UiTweaksTest.kt` class KDoc and `subtaskBox` KDoc; `test/acceptance/android-ui-tweaks/README.md` (intro paragraph).
- **Evidence:** d64a2e3 moved the list rows to a placement `offset`. Only the subtasks still use a layer.
- **Fix:** Reword.

## Learnings candidates
- A per-row visual offset in a LazyColumn must wrap every root child of the item (dividers included). Each root child is its own placeable, and later items draw on top of earlier ones.
- A thumb sliding inside an inset track: compute the travel from the track's inner width (segment − inset), not from the segment width. Then assert that both end states sit inside the track's bounds.
- A slice that changes shared drag code after the last full device run re-runs the full device suite before review. A subset doesn't satisfy AC-10-style "existing suites pass" ACs.

Verdict deferred until I'm continued with the specialists' reports (ux). Planned classification:
- **Fix:** PRAC-1, PRAC-2, PRAC-3, plus CONS-1, CONS-2 and TEST-1 (cheap cleanup).
- **Defer:** PRAC-4 (pending UX's view).
- **Defer to a separate PR on mobile, fixed at the cause per the user's rule:** the pre-existing flakes and perf failures (PolishTest.ac6 SnapshotStateObserver race, CalendarViewsTest.ac17, GesturesPerfTest.ac30, CalendarPerfTest.ac24, PolishPerfTest.ac17).
- **Still open:** the AC-6 human check on the Nord4.
