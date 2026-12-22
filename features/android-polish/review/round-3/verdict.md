# Round 3 verdict: DONE
Round 2's only fix item (FX-3) is resolved. EditingTest.ac8's failure has a written cause backed by logcat. It is a race in the existing `tapOutsideSheet` helper, on a tap-opened sheet, before the long-press step that uses this feature's drag path. It is documented as pre-existing, to be fixed in a separate PR on mobile. The checks gate now has a full green device run of the `dev.nacx.dayplan.today` package at HEAD 486e74c (123/0). The round's one change, the `sawCell` guard, closes deferred TEST-3 without regressing anything. FX-1 and FX-2 still hold, and every AC in the spec is met. Nothing is left open.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-2 | minor | The one-indicator autoscroll test covers Day only | Week's `readCell` call has the same shape as Day's. Optional. |
| UX-1, UX-2, ARCH-1, PRAC-2, PRAC-3 | minor | (from r1) | Reasons unchanged from the round 1 verdict. |
| checks: EditingTest.ac8 outside-tap race | minor | `tapOutsideSheet` injects before the dialog window takes input | Pre-existing test-helper race. Fix it at its cause on mobile in a separate PR: wait for the dialog's window focus. |
| checks: android-perf drag-jank, CalendarPerfTest multithreaded, PolishTest.ac12 Espresso off-main-thread draw | minor | Device-harness failures | Environmental or reproduced on base d046b2f. Fix at the cause in a separate PR on mobile. |

## Rejected
| ID | Reason |
|---|---|
| — | none |

## Learnings candidates
- A checks-gate item that asks for "base reproduction or root cause" is resolved per failure, with a logcat timeline that ties the failure to a specific test step. Show that the step doesn't run the feature's code by citing the test line it fails on.
- Helpers that inject shell input (`input tap`) into a just-opened dialog wait for its window to have input focus, not only for its semantics node: an early tap is silently dropped.
