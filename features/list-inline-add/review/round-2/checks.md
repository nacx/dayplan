# Round 2 checks (HEAD 01a3f53)

| Command | Exit | Notes |
|---|---|---|
| `make lint` | 0 | |
| `make test` | 0 | |
| `make check` | 0 | clean tree |
| `make test-e2e E2E_ARGS="list-inline-add.spec.ts calendar-views.spec.ts add.spec.ts edit.spec.ts subtasks.spec.ts"` | 0 | 86 passed (feature spec 22/22) |
| mutation: DayCell without `fit`, run the new "too short" test | 2 | fails as expected, so the test reaches the container query; DayCell restored |
| full `make test-e2e` at 475e6c2 (round 1) | 2 | only @perf specs failed; main worse under same load. This round changed only a test and two CSS comments. |
