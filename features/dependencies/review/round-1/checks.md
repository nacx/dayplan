# Round 1 checks (HEAD 05b6a01, range b449b40..HEAD)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test (Go -race unit, api module, vitest 77, acceptance incl. dependencies AC-1..15) | 0 | |
| make build | 0 | bin/Dayplan.app |
| make test-e2e | 0 | 50 passed, 0 skipped (AC-16..23 included). Log shows `ERROR api call failed path=…/SearchLinkCandidates status=499` lines from aborted type-ahead requests (client cancels superseded searches) |
| make check | 0 | clean |
| make bench | 0 (slices 2–4) | see implementation-notes.md for numbers |
