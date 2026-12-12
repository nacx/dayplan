## Reviewer: PRAC
## Scope checked
I reviewed the round-3 diff 8e71318..HEAD (beffc40). It changes only docs and tests: the AddTask comments in planner.proto, the regenerated connect/openapi/TS files, core.go and planner.go, plus new cases in TestAddSubtaskFails and TestAddSubtaskRetry. I checked each comment against the order of checks in AddTask (internal/core/planner.go:151-225). I ran `go vet ./internal/core/` (clean) and `go test ./internal/core/ -run TestAddSubtask -count=1` (passes). The round-3 checks.md already shows `make lint`, `make test`, `make check` and `make breaking` all exiting 0.
## Findings
No findings.

- The new doc says a live task_id is checked before the parent, and a deleted one is caught after it. The code matches. The in-memory `s.tasks[id]` check at planner.go:187-190 runs before `checkParent`. A deleted ID is only rejected by the store insert inside `apply`, which runs after `checkParent` and `newRank`.
- The phrase "a retry can get FAILED_PRECONDITION or NOT_FOUND" is accurate. Suppose the parent is still live and only the task itself was deleted. Then the parent checks pass and the store returns ALREADY_EXISTS. "Can" covers that case.
- The new test case "parent equal to a live task id" is correct: ErrInvalid wins. The self-parent rule at planner.go:171-173 runs before the lock is taken and the conflict check.
- The new TestAddSubtaskRetry case "parent deleted" returns ErrPrecondition, as expected. The parameterised `want` field and the check that the revision doesn't change are both sound.
- No behaviour change, and nothing re-raises anything in settled.md.
## Learnings candidates
- none
