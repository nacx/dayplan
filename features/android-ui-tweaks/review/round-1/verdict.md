# Round 1 verdict: FIX

## Rationale
- I re-checked the code for my three major findings and for UX's only finding, and all of them hold.
- PRAC-1 is a definite visual bug in the feature's main flow. Day dividers sit outside the slid Box (`TodayScreen.kt:988-990`), so each one draws over the slid row above it.
- PRAC-2 and UX-1 are the same thumb geometry bug, so I merged them. I classify it major because it is a definite geometric defect in a look the user picked. UX's suggested fix is wrong: a 44 dp thumb at `thumbX + 2.dp` would cover 2..46 dp in Day, past the track's left edge at 4 dp. The fix below uses the travel from the track's inner width instead.
- PRAC-3: the checks gate isn't met. 358cf1c changed the shared drag code after the last full device run, so AC-10 isn't shown at HEAD.
- The minor cleanups are cheap and go into this round since it's a FIX anyway.
- AC-6 is a human check: it stays open until the user checks the switch on the Nord4 after FX-2.

## Fix brief
- **FX-1 (PRAC-1, major):** in `TodayScreen.kt` `TaskList` `itemsIndexed`, move `HorizontalDivider` inside the `Box(Modifier.gapSlid(drag.slide, row.id))`, as `WeekAgenda.kt:289-291` does. Keep the 1 dp padding so the row layout doesn't change. The divider and its row then slide together.
  - Add a check to `UiTweaksTest.ac8_dayGapOpensWhereItLands`: while the gap is open, no divider sits inside a slid row. For example, read the slid row's top edge, or compare a pixel strip 36 dp above the slid row's bottom with the row's background.
- **FX-2 (PRAC-2, UX-1, major):** in `TodayScreen.kt` `ViewSwitch`, the thumb must sit 2 dp inside the track (4..92 dp) in both states.
  - Keep the 40 dp width (`SWITCH_SEGMENT − SWITCH_INSET_X − 4.dp`) and slide it by `SWITCH_SEGMENT − SWITCH_INSET_X`. That puts the thumb at 6..46 dp in Day and 50..90 dp in Week.
  - Also centre each letter on its thumb: give the segments' content the same offset, or centre the letters inside their thumb.
  - Fix the comment.
  - Add a device check that the thumb's bounds sit inside the track (2 dp in) in Day and in Week, for example with a test tag on the thumb.
- **FX-3 (PRAC-3, major):** after FX-1 and FX-2, run the full `make android-test-device` and `make android-perf` at the new HEAD, and record the results per suite in checks.md. The pre-existing failures may stay listed as pre-existing (see the defer items), but each must be shown to fail the same way on mobile 656161a.
- **FX-4 (CONS-1, minor):** remove `DragState.gapTopOf`, `DragState.gapAfter` and `SubtaskDrag.gapAfter`, which nothing reads; `gapTopOf` would be wrong in Week, where items are keyed `r:day/id`. Record the change against the design's contract in implementation-notes.md.
- **FX-5 (CONS-2, minor):** in implementation-notes.md, record that the guard is `gapTop + GAP_HEIGHT ≤ finger − GAP_THUMB_CLEAR` (= probe + 36 dp, 4 dp above the thumb zone). The design's "≤ probe + 4 dp" would reject almost every gap.
- **FX-6 (TEST-1, minor):** fix the wording "rows slid by the gap … include their graphics layer". The list rows now use a placement `offset`; only the subtasks use a layer. It appears in the `UiTweaksTest.kt` class KDoc, the `subtaskBox` KDoc, and the intro of `test/acceptance/android-ui-tweaks/README.md`.

## Deferred
- **PRAC-4 (minor):** slid subtask rows cover the unslid "Add a subtask" line, the gap after the last subtask draws over it, and for a done task the last slid row is cut by the card's clip. UX didn't raise it. Revisit after the user's Nord4 check.
- **Pre-existing failures:** PolishTest.ac6 and ac1 (the "multithreaded access to SnapshotStateObserver" harness race), CalendarViewsTest.ac17 (`waitForRow` timeout in the batch), GesturesPerfTest.ac30, CalendarPerfTest.ac24 and PolishPerfTest.ac17 (autoscroll drags that fail or hang on mobile 656161a too).
  - Per the user's rule, these are fixed at their cause in a separate PR on mobile, never by re-running.
  - Open a follow-up issue for them.

## Rejected
- UX-1's suggested fix (44 dp thumb at `thumbX + 2.dp`): it would cover 2..46 dp in Day, past the track's left edge at 4 dp. FX-2 replaces it.

## Still open (human)
- AC-6: the user checks the switch on the Nord4 against the approved prototype, in light and dark, after FX-2.

## Learnings candidates
- A per-row visual offset in a LazyColumn must wrap every root child of the item, dividers included. Each root child is its own placeable, and later items draw on top of earlier ones.
- A thumb sliding inside an inset track: compute its travel from the track's inner width (segment − inset), and assert that both end states sit inside the track's bounds.
- A slice that changes shared drag code after the last full device run re-runs the full device suite before review. A subset of suites doesn't prove an "existing suites still pass" AC.
