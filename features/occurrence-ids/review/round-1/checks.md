# Round 1 checks (at e40ef31)

| Command | Exit | Notes |
|---------|------|-------|
| `make lint` | 0 | golangci-lint 0 issues, buf, svelte-check, prettier |
| `make test` (unit -race + acceptance + vitest) | 0 | includes test/acceptance/occurrence-ids (AC-1..AC-12) |
| `make test-e2e E2E_ARGS='--grep-invert @perf'` | 0 | 401 passed |
