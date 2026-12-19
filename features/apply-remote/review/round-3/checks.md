# Round 3 checks (at a92e2d0)

| Command | Exit | Notes |
|---|---|---|
| `make check` | 0 | clean tree |
| `make lint` | 0 | |
| `go test -race ./internal/... ./test/acceptance/...` | 0 | incl. new ValidStamp round-trip tests (domain, core, store) |
| `make test-e2e` | pending | the round-2 run (at 52e000c) is still running; a final run follows at DONE |
| `make test-e2e` (at a92e2d0, final) | 0 | 401 passed |
