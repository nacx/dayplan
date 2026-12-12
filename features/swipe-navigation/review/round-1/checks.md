# Round 1 checks (HEAD 9d448a8, base 0253546)

| Command | Exit | Notes |
|---|---|---|
| make build | 0 | bin/dayplan.app |
| make lint | 0 | svelte-check 0/0, prettier clean, golangci, buf |
| make test (unit + acceptance) | 0 | vitest 358 passed; Go ok; acceptance ok (no API change) |
| E2E_PORT=4897 make test-e2e | 0 | 157 passed (incl. swipe.spec.ts, swipe-perf.spec.ts @perf). An earlier run on the default port 4791 failed with ECONNREFUSED because another worktree's e2e server held/reused the shared port — environment, not code. |
| make check | 0 | "make check: clean" |

Not runnable by agents: real-trackpad checks on the installed app (plan "Real-app verification", human steps).
