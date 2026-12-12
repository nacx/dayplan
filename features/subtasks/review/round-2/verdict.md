# Round 2 verdict: FIX
All the round-1 fixes (FX-1 to FX-7) check out, and every check is green, including e2e (223 passed, @perf included). One major finding is left, and I confirmed it in the code. The new AddTask contract doc says a retried add always gets ALREADY_EXISTS, but when the parent and the task have been deleted, the retry actually gets FAILED_PRECONDITION. Correcting the doc is a small change, so this round should be short. There are no ask items and no problems with the design or spec.

## Fix brief

### FX-1 (from PRAC-1, plus the API reviewer's test note) Make the AddTask retry/ALREADY_EXISTS doc match what the code does
- **Where:**
  - `api/dayplan/v1/planner.proto:61-62`, the AddTask "Errors" comment: "checked before the parent, so a retry of an add that went through gets it whatever happened to the parent since".
  - `internal/core/core.go:180-181`, the `AddTask.ID` doc: "checked before Parent, so a retried add that went through always gets it".
  - The comment at `internal/core/planner.go:183-184`.
- **Problem:** the early conflict check at `planner.go:186-190` only looks at `s.tasks`, which holds live tasks only. A deleted task's ID is only recognised later, by the store's `Insert`, and that runs after `checkParent`. I checked this myself. Here is how it goes wrong:
  1. `AddTask{ID: X, Parent: P}` succeeds.
  2. P is deleted, and the delete cascades to X.
  3. The client retries the same add. It gets FAILED_PRECONDITION ("parent unknown or deleted"), not the ALREADY_EXISTS the doc promises.
- **Expected outcome:**
  - The proto, core.go and planner.go comments narrow the guarantee. A retry gets ALREADY_EXISTS whenever the task is still live, whatever has happened to its parent. If the task has been deleted (for example together with its parent), the parent checks run first, so the retry can get FAILED_PRECONDITION (or NOT_FOUND for a deleted after_task_id).
  - Don't change the behaviour. Making the core aware of deleted IDs is out of scope.
  - Add a case to `TestAddSubtaskRetry`: add X under P, delete P, retry, and expect ErrPrecondition. This pins down the documented behaviour.
  - Optionally add a case where `task_id` equals an existing live task that is passed as `parent_task_id`, and expect ErrInvalid. That tests the order-sensitive early `ID == Parent` check at `planner.go:171-173`. The current "parent equal to the task id" row uses an unknown ID.
  - Regenerate the code. `buf lint`/`format`/`breaking` and `make check` must stay clean.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1 | minor | The "previous open top-level task" rule appears in both `tree.ts` `nestTarget` (via `mayNest`) and `parentAbove` | There are only two copies, both in the same file, and `lineNestTarget` has no source task to pass to `mayNest`. An optional `prevOpenTop` helper can come later. |
| UX-1 | minor | Hint `⇥ ⇧⇥ nest` gives one label to opposite keys | This matches the existing hint pattern for paired opposites (`←→ day`, `⌥↑↓ move`), and the Keys section in docs/design.md (FX-7 in round 1) spells out un-nest. Relabel later if hint-bar wording is revisited. |
| (carried) | minor | Round-1 deferrals: API-1 behaviour, ARCH-1 (partly fixed by `mayNest`), ARCH-2, CONS-2, CONS-3, UI-1, UX-3, SPEC-1/2 | Unchanged, they stay in the final report. |

## Rejected
None.

## Oscillation check
No round-1 fix item came back. The new finding comes from FX-4's doc wording, not from a reversal of FX-4, which converged as intended.

## Re-review scope for next round
- **practices:** PRAC-1, the source of FX-1.
- **api:** FX-1 is a proto contract doc change.
- **consistency:** always included.

The test reviewer is optional: the new test case is small and practices can check it.

## Learnings candidates
- **Core invariant (abstractions.md/conventions.md):** `Service.tasks` holds live tasks only. The core can't tell that an ID was used by a deleted task until the store's `Insert`. Any contract or check about IDs that were "ever used" and that runs before the store has to account for this. (PRAC)
- **Convention (API docs):** when a fix moves where a check happens, the doc has to say exactly which cases the new order guarantees, and there must be a test for the case it doesn't cover. Promising "always" or "whatever happened" here was more than the code did. (PRAC-1, from FX-4)
- The round-1 candidates still apply. These are the abstractions.md refresh (now including `mayNest` as the shared nest/reorder gate and `matches` as the single filter predicate), the ADR 0019 runtime-model note, the "change the Keys doc and the HINTS together" checklist, and the week/month cell test checklist.

## Files
- Round-1 verdict: /Users/nacx/src/dayplan/.factory/features/subtasks/review/round-1/verdict.md
- Round-2 reports: /Users/nacx/src/dayplan/.factory/features/subtasks/review/round-2/
- Code to change: /Users/nacx/src/git-worktrees/dayplan-subtasks/api/dayplan/v1/planner.proto, /Users/nacx/src/git-worktrees/dayplan-subtasks/internal/core/core.go, /Users/nacx/src/git-worktrees/dayplan-subtasks/internal/core/planner.go, /Users/nacx/src/git-worktrees/dayplan-subtasks/internal/core/planner_test.go
