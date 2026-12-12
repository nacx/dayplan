# Round 2 checks (HEAD c931e07)
| Command | Exit | Notes |
|---|---|---|
| make check | 0 | clean |
| make lint | 0 | 0 issues (new dockbadge depguard rule) |
| make test | 0 | Go -race unit, api, vitest, acceptance AC-1..AC-4 |
| make build | 0 | |
| make breaking BREAKING_BASE=main | 0 | (implementer) |
| go test -race -count=5 ./internal/core -run Pending | 0 | |
Manual installed-app checks (AC-6..AC-9) pending with the human.
