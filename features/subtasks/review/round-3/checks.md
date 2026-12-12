# Round 3 checks — HEAD beffc40 (fix commit beffc40 on 8e71318)
| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | incl. buf lint/format |
| make test | 0 | Go, acceptance, vitest |
| make check | 0 | clean |
| make breaking | 0 | (fix implementer run) |
| E2E_PORT=4882 make test-e2e | 0 | 223 passed incl. @perf (fix implementer run) |
