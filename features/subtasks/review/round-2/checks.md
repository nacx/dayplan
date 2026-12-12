# Round 2 checks — HEAD 8e71318 (fix commit 8e71318 on 50315dc)
| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | incl. buf lint/format |
| make test | 0 | Go, acceptance, vitest |
| make check | 0 | clean |
| make breaking | 0 | (fix implementer run) |
| make build | 0 | (fix implementer run) |
| E2E_PORT=4882 make test-e2e | 0 | 223 passed incl. @perf (fix implementer run) |
