# Round 1 checks (head 4bf79fa)

All run in the worktree on the feature branch; the commits after the code runs are docs only
(4bf79fa: ADRs, architecture.md, design.md, acceptance README).

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | golangci-lint (depguard incl. the new syncctl/synchub/synclink/mdns blocks), buf lint + format, svelte-check, prettier, e2e typecheck, plist-check |
| `GOOS=linux CGO_ENABLED=0 go vet -tags purego ./...` | 0 | Linux CI build without cgo (mdns stub) |
| `make test` | 0 | Go `-race` unit + api module + vitest (1126 tests) + all acceptance folders incl. `test/acceptance/mac-hub-pairing` (28 tests) and the updated `sync-service` |
| `E2E_PORT=4863 E2E_ARGS="--grep-invert @perf" make test-e2e` | 0 | 407 passed, incl. `sync-panel.spec.ts` (6) |
| `make check` | 0 | clean tree after gen + license + format |
| `make build` + launch `bin/Dayplan.app` on a scratch DB | — | "ui ready"; no TCP listener and no UDP socket while sync is off (AC-30) |
| `go test ./internal/adapter/mdns/` (darwin) | 0 | real dns_sd round trip (AC-26) |
