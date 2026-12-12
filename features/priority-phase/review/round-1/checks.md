# Round 1 checks (HEAD fc24da0, worktree /Users/nacx/src/git-worktrees/dayplan-priority-phase)
| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test | 0 | Go unit + acceptance (incl. test/acceptance/priority) ok; vitest 37/37 |
| make test-e2e | 0 | 48/48 passed (ERROR log lines are intentional fault injection in failure tests) |
| make build | 0 | |
| make check | 0 | clean |
