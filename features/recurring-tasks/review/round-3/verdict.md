# Round 3 verdict: DONE
Both round-2 fixes check out. FX-1 (the member scan when a series becomes active again) and FX-2 (the doc rewraps) were confirmed by architecture, practices and consistency. Every check in checks.md is green. e2e was not rerun, which is fine: the round-2 fix only touched the core and comments, and the round-2 e2e result stands (the one failure is the `@perf` flake that also fails on main). Nothing new is blocking or major once verified. There's no oscillation: this round's only real finding (the extra scan on a first set) is a side effect of round-2 FX-1, not a fix being redone.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| ARCH-1, PRAC-1 (merged) | minor | `checkMembers` also runs on every first `SetRecurrence`, and its doc says it doesn't | Verified at `internal/core/series.go:347-351`. The guard `!s.series.active(id)` is also true for a brand-new id, so a first set walks all of `s.tasks`. The scan can never find anything there, because `isUsed` was already checked at :158. It is correct and costs microseconds (about 62µs against a 16ms budget). The suggested change (`&& s.series.isUsed(id)`) depends on what `used` holds across an undo and redo of a first set, so it needs its own care and a test. It's not worth another round. For later: skip the scan for ids that were never used, or add a member index, and correct the `checkMembers` doc comment (:359-361) to match. |
| CONS-1 (carried from round 2) | major (downgraded) | Private acceptance-helper copies in the subtasks and dependencies packages | Unchanged from round 2: settle it when the reminders branch merges (`Snapshot.Get` vs `Snapshot.Task`). |

## Rejected
| ID | Reason |
|---|---|
| ARCH-2 | Already fixed. The conductor amended design.md:394 to describe the member scan on reactivation, so the doc no longer contradicts itself. |
| SPEC-1 | Not a deviation. settled.md:18 and :23 say the label sits after the title "like the In progress tag". That tag also hides while editing (`doing && !editing && full`, `TaskRow.svelte:599`, unchanged since main), and the title becomes an input during an edit. Optionally add a one-line note to settled.md for the record; no code change. |
| SPEC-2 | The reviewer asks for no fix. Anchoring on the selected echo row matches AC-20 ("anchored to that row"), and an e2e test covers it. |

## Re-review scope for next round
None (DONE).

## Learnings candidates
- **Key a reactivation guard on "seen before" (ARCH-1, PRAC-1).** A guard meant only for a row coming back (an undo of a stop, a redo of a first set) should check "this id was used before" (`used`/`lastOpen`), not "this id isn't active now". Otherwise brand-new rows take the slow path too, and the doc comment ends up wrong.
- **Carried from round 2, still unrecorded:**
  - Rows that many tasks depend on: list the paths that bring them back and how the invariant is re-checked on each.
  - Guards against becoming something should compare `before` with `after`.
  - Implementation drift from the design contract goes to the build gate as a question, not into the ADR.
  - Computed days stay within year 1..9999 (`domain.LastDay`).
  - The abstractions.md harness row additions.

Relevant paths:
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/internal/core/series.go (lines 303-380)
- /Users/nacx/src/git-worktrees/dayplan-recurring-tasks/ui/src/lib/components/TaskRow.svelte (or wherever TaskRow.svelte lives; lines 599-602)
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/settled.md
- /Users/nacx/src/dayplan/.factory/features/recurring-tasks/review/round-3/
