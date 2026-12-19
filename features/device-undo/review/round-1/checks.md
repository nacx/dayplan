# Round 1 checks (HEAD 673f283)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | 0 issues (golangci-lint, buf, svelte-check, prettier, plist-check) |
| `make test` (unit -race + api + vitest + acceptance) | 0 | vitest 50 files / 1113 tests passed; Go unit and acceptance all ok, incl. test/acceptance/device-undo and apply-remote |
| `make check` | 0 | clean tree |
| `make test-e2e` | 2 | 404 passed, 3 failed, all `@perf` (calendar-perf.spec.ts:73, reorder-perf.spec.ts:120 and :180). Re-run alone at load average 5–6: the base UI (e775f16's tasks.svelte.ts) fails calendar-perf:73 and reorder-perf:180 the same way; reorder-perf:120 passed 2 of 3 alone on the feature UI. CI runs e2e with `--grep-invert @perf`. Judged load flakes, not regressions (see settled.md). |
