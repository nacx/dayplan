## Reviewer: API
## Scope checked
Round 3 diff 8e71318..HEAD (beffc40). It only changes docs and tests: the AddTask contract doc in `/Users/nacx/src/git-worktrees/dayplan-subtasks/api/dayplan/v1/planner.proto` and the regenerated connect, OpenAPI and TS output, the comments on `core.AddTask` and `Service.AddTask`, and `TestAddSubtaskFails` and `TestAddSubtaskRetry` in `internal/core/planner_test.go`. I traced the AddTask handler order in `/Users/nacx/src/git-worktrees/dayplan-subtasks/internal/core/planner.go:151-221` against the new doc text.

Commands run read-only in `api/` through `go tool -modfile=tools/go.mod buf`:
- `buf lint`: exit 0
- `buf format --diff --exit-code`: exit 0
- `buf breaking --against '../.git#ref=8e71318,subdir=api'`: exit 0
- `buf breaking --against '../.git#ref=origin/main,subdir=api'`: exit 0

## Findings
None. The revised AddTask error-order doc matches the code:
- **Argument checks first:** task_id/parent/after are validated before taking the lock, so any of them equal to each other gets INVALID_ARGUMENT. The new "parent equal to a live task id" test confirms INVALID_ARGUMENT wins over ALREADY_EXISTS.
- **Live task_id:** checked against `s.tasks` before `checkParent` and the day check (planner.go:185-190), so a retry gets ALREADY_EXISTS while the task is live, whatever happened to its parent.
- **Deleted task_id:** only the store's insert in `apply` catches it (planner.go:216-218). That runs after `checkParent` and `newRank`, so a retry can get FAILED_PRECONDITION (parent gone) or NOT_FOUND (after_task_id gone), as the doc now says. The new "parent deleted" retry case covers it.

The generated artifacts carry the same doc text (OpenAPI, connect, `planner_pb.ts`). No wire changes.

## Learnings candidates
- none
