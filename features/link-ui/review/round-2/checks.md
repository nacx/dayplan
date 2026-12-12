# Round 2 checks (HEAD cb1e46b)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test | 0 | |
| E2E_PORT=47321 make test-e2e E2E_ARGS='--grep-invert @perf' | 2 | 239 passed, 1 failed: links.spec.ts:236 "Cmd+Z undoes a link…" (`b.blocked` not visible at :250 after typing "order" + Enter). Not reproduced on re-run: 8/8 alone (`--repeat-each 8`), 120/120 for links + link-click + notes-glyph ×3 with the configured 1 worker. Treated as a flake (likely a type-ahead race in the pre-existing test). make build/check were not reached in this chain; HEAD cb1e46b passed make check in the fix implementer's run. |
| make build | – | not reached in this chain (green at 98ca091; cb1e46b changes only e2e specs) |
| make check | 0 | clean (fix implementer, after cb1e46b) |
