# Round 1 checks — HEAD 50315dc, range 9f42b7d..HEAD (merge-base with origin/main)
| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test (Go unit -race, api, vitest, acceptance) | 0 | all acceptance packages incl. subtasks green |
| make build | 0 | |
| make bench | 0 | (merge agent run on 50315dc) |
| make check | 0 | clean |
| E2E_PORT=4881 make test-e2e | 1 | 220 passed, 2 failed: reorder-perf.spec.ts "dragging over 200 tasks…" and "dragging a parent block over 200 rows…" (@perf frame gaps 40–53 ms vs 32 ms on a loaded machine, load ~8). main 9f42b7d misses the same budget under the same load (38–47 ms). CI runs e2e with --grep-invert @perf. Settled: quiet-machine perf check is a human step. |
