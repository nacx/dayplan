# Round 1 checks (HEAD ebeaf11)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | golangci-lint (depguard incl. new syncworker/sqlitedb rules), buf lint/format, svelte-check, prettier |
| make test | 0 | unit -race (./internal/... ./cmd/... .), api module, vitest, acceptance -race (all 31 sync-service ACs pass) |
| make check | 0 | clean tree after gen/license/format |
| make breaking BREAKING_BASE=origin/mobile | 0 | additions only |
| make build-sync | 0 | bin/dayplan-sync |
| make build | 0 | bin/Dayplan.app |
| E2E_PORT=4871 make test-e2e E2E_ARGS='--grep-invert @perf' | 0 | 401 passed |
| manual | ok | bin/dayplan-sync smoke (setup code pair over curl, push, unauthenticated pull refused, devices, revoke while serving, fingerprint); bin/Dayplan.app launched on a temp DB (migrated to 8, files 0600, ui ready) |
