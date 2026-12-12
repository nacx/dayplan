# Round 2 checks (HEAD e4664e0, worktree /Users/nacx/src/git-worktrees/dayplan-priority-marker)

| Command | Exit | Result |
|---------|------|--------|
| make lint | 0 | pass |
| make test (unit + acceptance) | 0 | pass |
| E2E_PORT=4879 make test-e2e | 0 | 147 passed (full suite incl. @perf) |
| make check | 0 | clean tree |
| make build | 0 | bin/Dayplan.app built |
