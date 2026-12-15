# Round 1 checks (HEAD 475e6c2)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make test` (unit + acceptance) | 0 | |
| `make check` | 0 | clean tree after commit |
| `make test-e2e` (full) | 2 | 402 passed; 4 failed, all `@perf` (calendar-perf view switch 51 ms vs 50; reorder-perf ×2 36/44 vs 32.3; swipe-perf). CI runs with `--grep-invert @perf`. |
| `make test-e2e E2E_ARGS="reorder-perf.spec.ts swipe-perf.spec.ts calendar-perf.spec.ts"` on main f49bbf0 (scratch worktree, same load ~10) | 2 | 4 failed: 53, 46, 168, 104 ms — main is worse under the same load, so not a regression (learnings: @perf flakes under load). |
| `make test-e2e E2E_ARGS=list-inline-add.spec.ts` | 0 | 21 passed |
| real app: `make build`, launch bin/Dayplan.app with fresh DAYPLAN_DB/LOG | — | log: "ui ready", no "ui error" |
