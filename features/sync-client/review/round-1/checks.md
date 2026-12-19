# Round 1 checks (head 483fb8f)

Run in the worktree on 2026-12-19, at the round's head commit.

| Command | Exit | Notes |
|---------|------|-------|
| `make check` (gen + license + format, clean tree) | 0 | |
| `make lint` | 0 | |
| `make test` (unit -race, api module, vitest, acceptance) | 0 | test/acceptance/sync-client ≈ 80 s under -race; all 26 ACs pass |
| `make test-e2e E2E_ARGS='--grep-invert @perf'` | 0 | 401 passed (4.0 m) |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | sync.proto value max_len relaxed (compatible) |
| Real-app check (`make build`, local dayplan-sync, `dayplan sync pair` on stdin, app launched on scratch DB) | ok | synced within 1 s; unpair picked up in 2 s; clean SIGTERM exit; no token/code in logs |
