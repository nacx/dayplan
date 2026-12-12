# Round 2 checks (HEAD eff029d, range a82f709..eff029d; spec reviewer full range 5d6fa8e..eff029d)

| Command | Exit | Notes |
|---------|------|-------|
| make check | 0 | clean tree (conductor run) |
| make lint | 0 | conductor run |
| make test | 0 | Go -race unit, vitest 804/804, acceptance incl. AC-16 (conductor run) |
| E2E_PORT=4797 make test-e2e (full) | 1 → rerun ok | fix implementer run: 287 passed, 1 failed, calendar-perf.spec.ts:73 @perf (52 ms vs 50 ms budget), which passed 1/1 when rerun alone |
| reorder-perf.spec.ts @perf (alone) | flaky | fails on some runs by 1–12 ms at load average 6–8, at the same rate on main (2/3 green on both); machine load, not this change |
