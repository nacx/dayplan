# Round 2 checks (HEAD 79ebe60; round-2 diff c00cde2..HEAD; full range a297123..HEAD)
| Command | Exit | Notes |
|---------|------|-------|
| make lint | 0 | |
| make test | 0 | Go unit -race, vitest, acceptance incl. new TestAC11_LimitsCountCharacters |
| make test-e2e | 0 | Playwright WebKit 33/33 |
| make breaking | 0 | |
| make build | 0 | |
| make check | 0 | clean tree |
