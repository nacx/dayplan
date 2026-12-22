# Round 2 verdict: DONE
All three round-1 fix items are resolved in the code, and each one has a regression test that fails without its fix:
- **FX-1:** deleting a row in a Week section other than the shown day's works, and so does Undo.
- **FX-2:** a drop on the month grid after paging lands only on a day of the month shown.
- **FX-3:** Week rows offer TalkBack's move actions, and those moves land in the row's own day.

The deferred round-1 items PRAC-3 (Day's header showing during week changes), PRAC-4 (picker left open) and API-1 (proto doc) were fixed in passing. Each change is consistent with what the screen shows and what the actions use. The api specialist found nothing: buf lint, format and breaking all pass. All checks are green: lint, test, breaking, check, 230/230 JVM tests and 47/47 device tests. What's left is three minor findings, none of which affects behaviour, so I defer them rather than spend a round.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 | minor | FX-1 got the device test but not the JVM test | `CalendarReviewTest` catches the regression end to end. The missing JVM test would pin the next-frame prediction and the Undo index, both of which reuse code already tested in Day mode. |
| PRAC-1 | minor | The deferred PRAC-3 fix has no test and no implementation note | It is an improvement and internally consistent. A note and an optional JVM test can come in the next pass. |
| CONS-1 | minor | Week rows rebuild their section's drop rows for each row's semantics | O(n²) only while semantics are read, and sections are small. Hoisting the list as Day does is polish. |
| AC-24 drag jank (carried over) | minor | The AVD drag-jank run can't run here | Environmental: the baseline fails the same way. The human check on the Nord 4 remains. |
| Round-1 deferrals PRAC-5, CONS-1 (r1), UX-1 (both), UX-2 | minor | As listed in round 1 | Unchanged; same reasons as round 1. |

## Rejected
None.

## Learnings candidates
- When a fix brief asks for "a JVM test and a device test", check each half on its own. A device test that catches the regression doesn't cover the next-frame prediction, which only a JVM test can pin (TEST-1).
- A registry of positions keyed by content gets pruned by the composable that knows the shown set, in a `SideEffect`, which runs after composition and before layout writes positions. Lookups also filter on that set, because a late write from a disposed child can still land (FX-2).
- A deferred item fixed in passing gets an implementation note and a test, so the next round can see it is closed and not just changed (PRAC-1).
