# Round 2 verdict: FIX
Round 1's two code fixes hold. The lifted card now counts every subtask from the model, so AC-11 is met. On every autoscroll step, in both Day and Week, the month-cell rule runs after the list reading, so only one indicator shows (AC-8). Both have regression tests that checks.md records failing on the old code. The device-run gate is only half done. Run 2's failure has a cause, and that cause is pre-existing on base. Run 1's failure (EditingTest ac8, the sheet not closing) is waved off as "untouched by this feature". But the test opens the sheet with a stationary long-press, which goes through the drag path this feature rewrote. The fix is small: find its cause in the logcat, and either document it as pre-existing or fix it.

## Fix brief
### FX-3 (from TEST-1, carried over from r1 FX-3) Explain EditingTest.ac8's device failure
- **Where:** checks.md, the device run 1 row at 181058f.
  - Failure: `EditingTest.ac8_theSheetOpensFromTheRowAndClosesWithNothingWritten`, "the sheet closed: not within 15000 ms".
  - If it turns out to be feature-caused: `TodayScreen.kt` TaskList callbacks (`onLift`, `onRelease`) and `DragLayer.kt` `DragState.lift`/`release`.
- **Problem:** The failure has no recorded cause and no base reproduction. The test's last step opens the sheet with a stationary long-press, which runs this feature's lift/release path (probe, glide, haptics trace) before the sheet opens.
- **Expected outcome:**
  - Run 1's logcat around the failure is read, and its cause is written in checks.md.
  - If it is the known Espresso/Compose multithreaded harness issue, or reproduces on base mobile d046b2f, it is documented as pre-existing, to be fixed at its cause in a separate PR on mobile.
  - If a stationary long-press leaves drag state behind (for example a lifted drag that swallows the sheet's dismissal), it is fixed here, with a test that fails without the fix.
  - Only failures from these two pre-existing classes remain in a full `dev.nacx.dayplan.today` package run at the new HEAD: the multithreaded harness issue and anything shown to reproduce on base. Each one has its cause written in checks.md.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-2 | minor | The one-indicator autoscroll test covers Day only | Week's `readCell` call has the same shape as Day's. Optional. |
| TEST-3 | minor | ac8's release check accepts any outcome | The per-frame assertion carries the regression, and it is recorded failing on the r1 code. Optional hardening. |
| UX-1, UX-2, ARCH-1, PRAC-2, PRAC-3 | minor | (from r1) | Reasons unchanged from the round 1 verdict. |
| checks: android-perf drag-jank, CalendarPerfTest multithreaded, PolishTest.ac12 (run 2) | minor | Device-harness failures | Environmental or pre-existing on base d046b2f; fix at the cause in a separate PR on mobile. |

## Rejected
| ID | Reason |
|---|---|
| — | none |

## Learnings candidates
- A checks-gate item that asks for "base reproduction or root cause" is resolved per failure: each failing test in each run gets its own cause line in checks.md. "Untouched by this feature" is not a cause when the test's gesture goes through the feature's code.
- (Confirmed from r1) When the drag's read point moves, both the move and the autoscroll step call one per-view function that keeps a single indicator on screen. A rule that only `onDrag` enforces is undone by the autoscroll loop.
