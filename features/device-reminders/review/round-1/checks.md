# Round 1 checks (HEAD 334eb00)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make test` (unit -race + acceptance) | 2 then 0 | Only failure: `test/acceptance/sync-client` `TestAC19_BackoffWhileOffline` ("last error recorded at N different times"). Reproduced on base 0001521 under parallel load (3/4 runs fail): the cut proxy reports "unexpected EOF" or "connection reset by peer", a pre-existing flake. The package passes alone on HEAD (`go test -race ./test/acceptance/sync-client/` → ok, 81.8 s). `test/acceptance/device-reminders`: 22/22 pass. |
| `make check` | 0 | clean tree after gen + license + format |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | |
| `make build` | 0 | `bin/dayplan.app` |
| `E2E_PORT=4837 make test-e2e` | 2 | 410 passed; 3 failed, all `@perf` (calendar-perf, 2× reorder-perf), excluded in CI, under load; no UI change in this feature |
| app launch (fresh DAYPLAN_DB/LOG) | — | log: `ui ready`, no errors |
