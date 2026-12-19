# Round 1 checks (worktree at aa628b7, run at the end of the build on this exact commit)

| Command | Exit | Notes |
|---|---|---|
| `make check` | 0 | clean tree after gen/license/format |
| `make lint` | 0 | 0 issues |
| `make test` (unit + acceptance, incl. test/acceptance/sync-store) | 0 | all packages ok |
| `make test-e2e E2E_ARGS='--grep-invert @perf'` | 0 | 401 passed (the 500s in the log are fault-injection specs) |
| `make breaking BREAKING_BASE=origin/mobile` | 0 | no proto change |
| `make bench` | 0 | BenchmarkApplyEdit ~152–160 µs/op (base 72 µs), BenchmarkApplyCascade ~860 µs/op (base 257 µs) |
