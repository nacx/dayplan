## Reviewer: API
## Scope checked
I reviewed round 2, diff `50315dc..HEAD` (fix commit 8e71318). That covers the `api/dayplan/v1/planner.proto` doc changes (the AddTask and MoveTask RPC comments and the `MoveTaskRequest.day` field doc), the regenerated Go, connect, TS and OpenAPI files, and the core changes in `internal/core/core.go`, `internal/core/planner.go:151-200` and `internal/core/planner_test.go` (TestAddSubtaskRetry). I checked them against my round-1 findings API-1, API-2 and API-3, the fixes FX-3 and FX-4 in round-1 `verdict.md`, and `settled.md`.

Commands run read-only in `/Users/nacx/src/git-worktrees/dayplan-subtasks/api` through `go tool -modfile=<worktree>/tools/go.mod buf`:
- `buf lint`: exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '../.git#ref=50315dc,subdir=api'`: exit 0
- `buf breaking` against the merge-base with origin/main: exit 0

Changes in this diff are doc comments only. No field numbers, types or names changed.

Verified:
- **API-2 is fixed.** The `MoveTaskRequest.day` doc (planner.proto ~682) now says that unset means the parent's day under a parent, and that a different day under a parent is FAILED_PRECONDITION. That matches `moveTarget`.
- **API-1 has its doc half done, as settled.** The AddTask and MoveTask RPC comments now say they don't change the parent's collapsed flag and that only NestTask expands. That is consistent with the `Task.collapsed` doc and with the `AddTask.Parent` doc in `core.go`. The behaviour change stays deferred, as `settled.md` records.
- **API-3 is fixed.** The in-memory `task_id` conflict check now runs under the lock before `checkParent` and the day check (`planner.go:183-190`). The proto doc spells out that ordering.
- **INVALID_ARGUMENT for task_id equal to parent is kept.** With the conflict check moved first, an existing parent ID reused as `task_id` would otherwise hit ALREADY_EXISTS. The new early `cmd.ID == cmd.Parent` check (`planner.go:171-173`) keeps INVALID_ARGUMENT, which matches the doc and the protovalidate rule `add_task.parent_not_self`. On the wire, protovalidate rejects this case before it reaches the core.
- TestAddSubtaskRetry covers the retry scenario in two cases (parent completed; the task un-nested and given subtasks) and asserts that the revision is unchanged.
- The generated outputs match the proto changes, and `make check` is clean according to `checks.md`.

## Findings
None.

(A non-blocking note for TEST: the core case "parent equal to the task id" in `TestAddSubtaskFails` (`planner_test.go:1274`) uses an unknown ID. So it doesn't cover the order-sensitive case where task_id equals an existing parent, which is the one the new early check exists for. On the wire, protovalidate covers that case.)

## Learnings candidates
- none
