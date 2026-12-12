# Round 2 checks (HEAD a536ac6, run 2026-12-12 in the worktree)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | incl. svelte-check, prettier, e2e typecheck |
| `make test` | 0 | 1072 vitest + Go unit + acceptance |
| `make test-e2e E2E_ARGS='--grep-invert @perf'` | 0 | every spec passes (incl. shortcut-help 9/9); `@perf` not re-run (round 1: load noise, same on main) |
| `make check` | 0 | clean tree |
