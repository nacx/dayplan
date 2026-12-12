## Reviewer: practices (PRAC)
## Scope checked
Diff 50315dc..HEAD (fix commit 8e71318) in /Users/nacx/src/git-worktrees/dayplan-subtasks, focused on FX-2 (`mayNest` in `ui/src/lib/tree.ts`, `nestable` in `TaskList.svelte`, how `order.ts` `dragDrop` and `dnd.ts` `canDrop` use it) and FX-4 (`AddTask` ordering in `internal/core/planner.go`, `checkParent`/index in `internal/core/tree.go`, store conflict path). I also checked FX-1 (`Filter.matches` delegating to `tree.matches`, no import cycle), the `nestTarget` rewrite, the e2e clock change (the fixture installs the fake clock, so `page.clock.runFor` is valid) and the regenerated code. `go vet ./internal/...` is clean. checks.md records `make lint`/`make test`/`make check` at exit 0 for this HEAD, and I found no new violations in the changed files.

FX-2 is correct. `mayNest` allows a reorder when `source.parentId === parent.id`, even under a done parent, and still refuses nesting a new task, or a subtask of another parent, into a done parent. `nestTarget` behaves as before, because a depth-0 source never takes the "already its child" branch. FX-1 is correct.

## Findings
### PRAC-1 [major] The new AddTask doc says a retry always gets ALREADY_EXISTS "whatever happened to the parent since", but a deleted parent still gives FAILED_PRECONDITION
- Where: `api/dayplan/v1/planner.proto:63-66` (AddTask Errors), `internal/core/core.go:180-181`, `internal/core/planner.go:183-195`
- Rule: AddTask contract (ALREADY_EXISTS for any task_id ever used, even by a deleted task); FX-4's goal (the dedup signal on retry)
- Evidence: the moved conflict check is `s.tasks[id]`, and `s.tasks` holds only live tasks (`remove` in `tree.go:68-73` deletes from it). An ID used by a deleted task is only caught later, in the store's `Insert` (`internal/store/sqlite/store.go:178`), and that runs after `checkParent`. Failure scenario:
  1. `AddTask{ID: X, Parent: P}` succeeds, but the response is lost.
  2. P is deleted, which cascades and deletes X.
  3. The client retries `AddTask{ID: X, Parent: P}`. `s.tasks[X]` is absent, so the conflict check passes. `checkParent(X, P)` then returns `ErrPrecondition` ("parent is unknown or deleted").

  The client gets FAILED_PRECONDITION, not the ALREADY_EXISTS that the new doc promises. The same happens without a parent when `after_task_id` was deleted (NOT_FOUND from `newRank`), though the doc doesn't make that claim. The live-task cases in `TestAddSubtaskRetry` pass. The deleted-task case has no test.
- Fix: either narrow the doc ("…so a retry gets it whatever happened to the parent since, unless the task was deleted with it, which is FAILED_PRECONDITION"), or make the core know every ID ever used before the parent checks, for example a store lookup or an in-memory set of soft-deleted IDs loaded in `New`. Then add the "parent deleted" case to `TestAddSubtaskRetry`. The doc change is enough unless retried adds need exact dedup after a delete.

## Learnings candidates
- Core rule worth recording in abstractions.md or conventions.md: `Service.tasks` holds live tasks only, and the core cannot tell that an ID was used by a deleted task until the store's `Insert`. Any doc or check about "ever used" IDs that runs before the store has to account for this.
