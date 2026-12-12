# Round 1 checks (HEAD e55ab9b, 2026-12-06)
| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test | 0 | Go (-race), api, vitest 711+, acceptance incl. recurring-tasks all green |
| make build | 0 | bin/Dayplan.app |
| make breaking | 0 | vs origin/main |
| make test-e2e | 2 | 230/231: only `reorder-perf.spec.ts:120 dragging over 200 tasks keeps up with the frame rate @perf` (frame gap over budget). Flaky under machine load 5–8: main ca09ddf fails the same spec 2/3 runs in the same conditions; not a regression. recurring-tasks.spec.ts 8/8 green. |
| make check | 0 | clean |
| make bench | 0 (slice 5) | BenchmarkCompleteGeneratesRPC ~90µs, BenchmarkStopRecurrenceRPC ~4µs |
Real-app keyboard check (slice 9): r 1 → ↻ daily; x → next occurrence on 2026-12-07; Cmd+Z undoes. Click checks (↻ label, hover glyph) are a human step.
