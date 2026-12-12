# Round 3 verdict: DONE
Round-2 FX-1 is fixed, and I checked it in the code. On an expanded row whose title edit is blank, the glyph now commits with `"none"` and skips `onexpand()`. Nothing re-selects the deleted task, because TaskList and CalendarGrid `commit` call `leave(id)` and return early when the title is blank. The non-blank expanded path still commits and collapses. The collapsed path still uses `end("notes")`, and the parent stops early on a blank title there too. A unit test now covers the expanded-and-blank case. All 7 ACs are met (spec reviewer, full range). The two remaining findings are minor, and `make lint`, `make test` and `make check` all pass. The only e2e failure is the reorder-perf @perf budget, which settled.md already records as a pre-existing flake.

## Fix brief
(none)

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | TaskRow repeats the parent's blank-title-deletes rule (`TaskRow.svelte:415-417`) | It is correct today, and the reviewer found no failure. Moving the decision to the parent (a `"collapse"` value for `then`, or making `expand`/`select` ignore IDs not in the store) would be a cleaner fix, but it changes three components and the drift risk is small. Do it later together with the guard noted under Learnings candidates. |
| TEST-1 (r3) | minor | No unit test for a blank title committed from a collapsed row | The behaviour is correct: the parent `commit` stops early on a blank title before the `"notes"` branch (TaskList.svelte:174-176). The test would only lock in existing behaviour. |
| PRAC-2 (r2) | minor | The `notesSaved` name is imprecise | Round 3 updated its doc comment, and it is correct for the specs that use it. |
| SPEC-1 (r2) | minor | The glyph has no drag-then-click suppression | Every row button behaves the same way, so this is not a regression (see round-2 verdict). |
| CONS-2, CONS-3, TEST-1 (r1) | minor | Carried over from round 1 | Same reasons as in the round-1 verdict. |
| (consistency note) | minor | `test/e2e/complete.spec.ts:27` has its own copy of `answers()`, which `fixtures.ts` already provides | This duplication predates the feature and is outside this diff. Clean it up separately. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Re-review scope for next round
None, the feature is DONE.

## Learnings candidates
- **Row/parent callbacks (from rounds 2 and 3):** if a commit runs first, a parent toggle or select in the same tick may target a task that was just deleted for having a blank title. `expand(id)` and `select(id)` in TaskList and CalendarGrid should ignore IDs that are no longer in `store.tasks`. Then rows would not need their own copy of the blank-title rule (PRAC-1). Worth adding to the brain's conventions as a follow-up refactor.
- **Approver self-lesson (carried over):** check every suggested approach in a fix brief against the parent's early-return paths. The round-1 suggestion caused the round-2 bug.

## Files
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.test.ts
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskList.svelte
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/CalendarGrid.svelte
