# Round 1 checks (HEAD 832926d, worktree /Users/nacx/src/git-worktrees/dayplan-priority-marker)

| Command | Exit | Result |
|---------|------|--------|
| make lint | 0 | pass |
| make test (unit + acceptance) | 0 | pass |
| E2E_PORT=4878 make test-e2e | 0 | 147 passed (incl. @perf calendar-perf, reorder-perf) |
| make check | 0 | clean tree |
| make build | 0 | bin/Dayplan.app built |

Notes: reorder-perf (@perf) was seen flaking under high machine load during the build on base and branch alike; it passed in this run.
