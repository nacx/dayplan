# Round 1 checks (HEAD a82f709, range 5d6fa8e..a82f709)

| Command | Exit | Notes |
|---------|------|-------|
| make check | 0 | clean tree after gen + license + format |
| make lint | 0 | Go (depguard), buf lint/format, svelte-check, prettier |
| make test | 0 | Go -race unit, api module, vitest 804/804, acceptance incl. test/acceptance/priority-filter (AC-16) |
| make build | 0 | bin/Dayplan.app |
| E2E_PORT=4797 make test-e2e (full) | 0 | 286 passed (slice 4 run) and conductor re-run at a82f709: see below |
| calendar-perf.spec.ts @perf | 0 | 1/1 |
| make breaking (vs origin/main) | 0 | clean (slice 1) |

Conductor full e2e re-run at a82f709:   2 failed   284 passed (3.3m) 
