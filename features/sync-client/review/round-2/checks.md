# Round 2 checks (head 3313bbc)

| Command | Exit | Notes |
|---------|------|-------|
| `make check` | 0 | clean tree after commit |
| `make lint` | 0 | |
| `make test` | 0 | unit -race + acceptance (sync-client 26 ACs, sync-service incl. the TLS test adapted to the https-only wrapper) |
| `make test-e2e` | not rerun | no UI or main.go change since round 1 (401 passed at 483fb8f) |
