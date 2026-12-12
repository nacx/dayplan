# Round 2 checks (HEAD eae4df3, 2026-12-06)
| Command | Exit | Notes |
|---|---|---|
| make gen / format / lint | 0 | |
| make test | 0 | Go unit, vitest 718, all acceptance packages incl. recurring-tasks |
| make build | 0 | |
| make test-e2e | 2 | 231 passed, 1 failed: only the known-flaky `reorder-perf.spec.ts:120 @perf`. New e2e "Tab on a repeating task nudges it and sends no nest" passes. |
| reorder-perf.spec.ts alone ×3 (feature) | — | pass, pass, fail |
| reorder-perf.spec.ts alone ×3 (main ca09ddf baseline, same machine, load 5–8, run 2026-12-06 17:15) | — | fail, fail, pass — same flake on main; not a regression |
| make check | 0 | clean |
