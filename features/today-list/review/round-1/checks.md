# Round 1 checks (HEAD c00cde2, base a297123)
| Command | Exit | Notes |
|---------|------|-------|
| make lint | 0 | golangci 0 issues, buf lint (STANDARD+COMMENTS), svelte-check, prettier (ui, test/e2e) |
| make test | 0 | Go unit -race, api module, vitest 24/24, acceptance (scaffold + today-list AC-1..12, AC-25) |
| make test-e2e | 0 | e2e server Go tests + Playwright WebKit 33/33, no fixme/skip |
| make breaking | 0 | buf breaking vs main: clean |
| make build | 0 | bin/dayplan.app |
| make check | 0 | gen + license + format: clean tree |
