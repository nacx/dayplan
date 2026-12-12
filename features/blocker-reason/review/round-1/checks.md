# Round 1 checks
HEAD: 0adf7fb (merge of origin/main 2a69f65 into blocker-reason) · Diff range: 2a69f65...HEAD

These checks were run on 0adf7fb by the build's merge step, just before review. The tree was clean and is unchanged since.

| Command | Exit | Notes |
|---|---|---|
| `make check` | 0 | "make check: clean" on the clean tree after the merge commit |
| `make lint` | 0 | Go (depguard), buf lint/format, svelte-check, prettier |
| `make test` | 0 | Go unit tests (-race), the api module, vitest 1026/1026, and every acceptance package including `test/acceptance/blocker-reason` |
| `make build` | 0 | `bin/dayplan.app` |
| `make breaking` | 0 | clean against origin/main |
| `make test-e2e` | 2 | 351 passed and 2 failed: both `reorder-perf.spec.ts` @perf frame budgets (40 ms and 34 ms against 32.3 ms). Both passed (2/2) re-run alone. This is a known flake under load (learnings @perf); the feature doesn't touch drag code. The blocker-reason, priority-filter, show-completed, task-statuses and calendar-views specs passed in the full run |
