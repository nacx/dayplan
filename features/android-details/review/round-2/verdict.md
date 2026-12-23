# Round 2 verdict: DONE
All seven round-1 fix items are resolved, and I checked each one against the code:
- **Snackbars:** they now dock on the open page, and a real-touch test shows Undo can be reached.
- **Titles:** they carry their task id and are flushed per id when the page is left, with a device test.
- **Stack changes:** `held` keeps the page during a stack change, so follow pushes, Back pops, and Back stays handled.
- **Background streams:** the detail stream is `WhileSubscribed(5 s)`, and the in-band `deleted` still pops the page on resume.
- **Permission log:** the granted/denied line is logged.
- **Notes links:** they open through an explicit browsable intent that catches ActivityNotFoundException.
- **Checks gate:** recorded.

No blocking or major issue remains. The only new findings are narrow minors.

On the checks gate: `make lint` and `make test` exit 0, the JVM today tests pass, and the affected device tests pass 30/30 on the rerun. The first run's three failures were test-setup gaps (the permission prompt, the monitor filter's category) and one layout issue the docking fixed. The remaining failures are pre-existing or intermittent on the base: `ReminderSyncTest` fails on the base too, and `CalendarA11yTest ac22` is intermittent. They are out of scope, and the user's rule sends them to a separate PR that fixes their root cause.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | A blank-reverted title leaves a stale entry that a later flush sends | Needs blank-and-leave plus a concurrent remote rename; one-line fix the next time the title field is touched |
| PRAC-2 | minor | The notes autosave can commit a half-typed title | Needs typing in the title within 300 ms of the last notes keystroke; split `flush` when it is next touched |
| TEST-1 | minor | No test for the subtask rename flush; misleading assertion messages; no direct push/pop assertion | Behaviour verified by reading; add when the detail tests are next touched |
| UX-ish | minor | Two snackbars during a page slide | Cosmetic, about 300 ms |
| r1 deferrals | minor | PRAC-3, PRAC-4, CONS-1, API-1, UX-1, UX-2, combined polish | Carried over from round 1, unchanged |
| flakes | — | `ReminderSyncTest` (fails on the base) and `CalendarA11yTest ac22` (intermittent) | Pre-existing; a separate PR fixes the root cause, per the user's rule |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Learnings candidates
- **Overlays and notices** (from r1, confirmed by r2): a full-page overlay hosts the app-wide notices itself. Its test clicks with real touch coordinates (`onRoot().performTouchInput`), not semantics actions.
- **Uncommitted field buffers:** they are keyed by target id and flushed only on navigation. Each revert path clears its entry; a periodic autosave for another field does not flush them.
- **Stack-keyed UI state:** hold the last value across a stack/view mismatch. Push/pop direction then comes for free from the depth comparison.
- **Docked notices:** a notice docked inside AnimatedContent renders once per page that is visible mid-transition: host single-instance UI outside the animated content.
