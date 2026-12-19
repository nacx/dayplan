# Round 1 checks (at 89dabac, the round's head)

| Command | Exit | Notes |
|---|---|---|
| `make check` | 0 | gen + license + format, clean tree |
| `make lint` | 0 | golangci-lint (depguard incl.), buf, svelte-check, prettier, plist-check |
| `make test` | 0 | Go unit (-race) + api + vitest + acceptance (-race), incl. test/acceptance/apply-remote AC-1..AC-28 (AC-27 with 12 histories) |
| `make test-e2e E2E_ARGS='--grep-invert @perf'` | 0 | 401 passed |
| `DAYPLAN_PROP_N=1000 DAYPLAN_PROP_SEED=100000 go test ./test/acceptance/apply-remote -run TestAC27` | 0 | 1,000 histories, no race detector, 30 s |
