# Round 1 checks (HEAD 6adb42f, merge of origin/main d0e8f45)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | svelte-check 0 warnings, prettier, Go linters |
| make test | 0 | vitest 449 tests; Go unit + acceptance |
| make build | 0 | bin/Dayplan.app |
| make check | 0 | clean tree |
| E2E_PORT=4835 make test-e2e (affected: notes-glyph, notes, command, keyboard, markdown-notes) | 0 | 56/56 |
| E2E_PORT=4835 make test-e2e (full) | 1 | 166 passed, 1 failed: `reorder-perf.spec.ts:104` @perf "dragging over 200 tasks keeps up with the frame rate" (longest gap 34–71 ms vs 32.3 ms) under load average 7–28 from parallel worktrees; also fails on an origin/main-only checkout under the same load (1 of 3). @perf specs are skipped in CI (test/e2e/README.md). markdown-notes-perf.spec.ts (AC-20) passes. |

Real-app: the worktree bundle launches with a seeded scratch DB; log has no WARN/ERROR. Clicks (links, ticks, selection) are a pending human step.
