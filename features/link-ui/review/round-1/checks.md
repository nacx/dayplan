# Round 1 checks (HEAD 98ca091)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | svelte-check 0/0, prettier, buf |
| make test | 0 | Go -race, api module, vitest, acceptance |
| E2E_PORT=47321 make test-e2e E2E_ARGS='--grep-invert @perf' | 0 | 238 passed |
| make build | 0 | bin/dayplan.app |
| make check | 0 | clean tree |

@perf specs (reorder-perf, calendar-perf, swipe-perf) were run during slice 3 under load average 6–7: calendar-perf 40–43 ms / 50 ms on both this branch and the slice-2 baseline; reorder-perf flaky on both the branch and the baseline (load). A quiet-machine run is still pending (human step).
