# Round 2 checks (HEAD cc73643d3e067bf265f37fac7efb031a48768b79; fixes since 6adb42f0bd287751a05455e98ca0791cab3c5292)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test | 0 | vitest 448 tests; Go unit + acceptance |
| make build | 0 | |
| make check | 0 | clean |
| E2E_PORT=4835 make test-e2e (whole suite) | 1 | 166 passed, 1 failed: reorder-perf.spec.ts:104 @perf (36 ms vs 32.3 ms; load avg ~7–12). Pre-existing and load-induced, rejected in round 1. notes-glyph, notes, command, keyboard, markdown-notes, markdown-notes-perf all pass. |
| reorder-perf.spec.ts alone | 1 | 92 ms gap, load avg 7.5–8.3 (for the record) |
