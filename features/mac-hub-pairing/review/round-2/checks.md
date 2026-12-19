# Round 2 checks (head 83af15e)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | incl. depguard, buf, svelte-check, prettier, plist-check |
| `GOOS=linux CGO_ENABLED=0 go vet -tags purego ./...` | 0 | |
| `make test` | 0 | Go -race unit + vitest + all acceptance folders (mac-hub-pairing 28, sync-client, sync-service) |
| `go test ./internal/adapter/mdns/` (darwin, real responder) | 0 | new `TestDiscoverUnderTheClientsDeadline` passes; it fails on 4bf79fa (Discover returned [] after 3.01 s) |
| `E2E_PORT=4863 E2E_ARGS="sync-panel.spec.ts" make test-e2e` | 0 | 6 passed (the full suite passed 407/407 at 4bf79fa; this round touches no UI) |
| `make check` | 0 | clean |
