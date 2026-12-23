## Reviewer: combined
## Scope checked
- I read the round-2 context pack, diff.patch (5 files, +42 −25), spec.md (I wrote the AC table from it first), the round-1 combined.md and verdict.md, implementation-notes.md and round-2 checks.md.
- Code I read beyond the diff: `TodayScreen.kt` `ViewSwitch`/`ViewSegment` and the `SWITCH_*` constants (lines 750-817), and the `TaskList` `itemsIndexed` item (985-1012).
- I grepped `android/` for `gapTopOf` and `gapAfter`. The only hits left are the unrelated `gapAfterRun` helper and its tests.
- I recomputed the thumb's geometry by hand. Box 96 dp, track 4..92 dp, thumb width 48 − 2×6 = 36 dp at x = 6 + thumbX (0 or 48). That gives Day 6..42 dp (centre 24) and Week 54..90 dp (centre 72). Both sit 2 dp inside the track and centred on their letter.
- I re-read checks.md at 17:35 and at 17:40. The "Full device suite at ff92829" section is still empty, and the `connectedDebugAndroidTest` gradle run (started 17:29) is still going. `make android-perf` is queued behind it.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | pass | Unchanged since r1. `UiTweaksTest.ac1` and the JVM `labelsFit` tests. |
| AC-2 | pass | Unchanged since r1. `ac2` at 393 dp (1.5, 2.0) and at 360 dp (every scale). |
| AC-3 | pass | Unchanged since r1. `ac3`. |
| AC-4 | pass | The two segments are still 48 dp `Role.Tab`, named "Day view" / "Week view". New `checkThumb` runs in both states: the thumb is ≥ 6 dp inside the 96 dp box at each end and within 1 dp of its segment's centre. It passed on the device (checks.md). |
| AC-5 | pass (code) | The switch is still 48 dp tall; nothing changed its height. Re-confirmed only once the full device suite (`PolishTest.ac1`, `ac5`) reports. |
| AC-6 | open (human) | The geometry is fixed (FX-2). The Nord4 check is still pending because the phone isn't connected. The thumb is now 36 dp, not the brief's 40 dp, which the user judges in that check. |
| AC-7 | pass | Unchanged since r1. `ac7` in light and dark. |
| AC-8 | pass (code) | Day items now wrap the divider and the row in one slid `Column(Modifier.gapSlid(...))`, as Week does. The new strip check in `ac8_day` passes, and the mutation check fails it when the divider is moved back out (checks.md). |
| AC-9 | pass | Only the unread `gapAfter` was removed. The subtask drag logic is otherwise unchanged. |
| AC-10 | unverified at HEAD | The full `make android-test-device` at ff92829 is still running, and `make android-perf` hasn't started. FX-1 changes the layout of every Day row (a new Column root), so the suite has to report before this AC holds. |

FX-1 to FX-6 from round 1:
- FX-1: resolved (`TodayScreen.kt:993-1009`, with its test).
- FX-2: resolved. The brief asked for a 40 dp thumb plus shifted letters; the code uses a 36 dp thumb centred on the letters. That meets the same constraints (inside the track, letter centred), and implementation-notes line 14 records it. I accept it.
- FX-3: not yet resolved (see PRAC-1).
- FX-4: resolved (`DragLayer.kt`, `SubtasksCard.kt`, and implementation-notes line 12).
- FX-5: resolved (implementation-notes line 13).
- FX-6: resolved (`UiTweaksTest.kt` class KDoc, the `subtaskBox` KDoc, and the README intro).

### PRAC-1 [major] FX-3 still open: no full device or perf results at the new HEAD
- **Where:** `review/round-2/checks.md`, section "Full device suite at ff92829", which is still empty.
- **Rule:** Round-1 FX-3, AC-10, and the approver's checks gate.
- **Evidence:**
  - ff92829 changes the root of every Day `LazyColumn` item (Box → Column wrapping the divider). Every Day-list suite reads that item: GesturesTest, PolishTest, the A11y suites, CalendarViewsTest.
  - Only `UiTweaksTest` ac4 and ac8_day ran on the device at this HEAD.
- **Fix:** Let the running `make android-test-device` finish, then run `make android-perf`, both at ff92829. Record the results per suite in checks.md.
  - Each failure must either match a pre-existing failure recorded in r1 and fail the same way on mobile 656161a, or be fixed.
  - If nothing new fails, no code change is needed.

### CONS-1 [minor] Day item content isn't indented inside the new Column
- **Where:** `TodayScreen.kt:996-1009`. The divider and the `Box` sit at the `Column`'s own indent level, and the closing `}` lines stack.
- **Evidence:** `make lint` passed, so the formatter doesn't catch it. It still reads as if the divider were outside the Column, which was the r1 bug.
- **Fix:** Indent the Column's body one level.

## Learnings candidates
- A fix brief's "re-run the full device suite" item is met when its results are recorded in checks.md, not when the run has started. A conductor that opens the review round before the suite ends forces a check-only round.
