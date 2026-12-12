# Round 1 checks (HEAD 91b0077)
| Command | Exit | Notes |
|---|---|---|
| make check | 0 | clean |
| make lint | 0 | 0 issues (depguard, buf lint/format, svelte-check, prettier) |
| make test | 0 | Go -race unit, api module, vitest, acceptance (AC-1..AC-4 green) |
| make build | 0 | bin/dayplan.app |
| make breaking BREAKING_BASE=main | 0 | run in slice 0 (additive RPCs only) |
| make bench | 0 | slice 2: BenchmarkPublishWithPendingWatcher ~380µs/op (complete+uncomplete, 10k tasks) |
Manual (installed app): badge label "10" verified via lsappinfo on the worktree bundle; quit via Apple Event leaves no process. Close/Cmd+W, Dock click restore, keyboard Cmd+Q not yet verified (need the human).
