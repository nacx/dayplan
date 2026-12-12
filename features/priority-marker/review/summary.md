# Review summary: priority-marker

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|-------|-----------|---------:|------:|------:|------:|---------:|---------:|---------|
| 1 | architecture, consistency, practices, security, tests, spec, ux, ui | 0 | 2 (PRAC-1 counter a11y names; CONS-1 copied e2e helpers) | 7 | 3 (FX-1 role="img" + computed-name tests; FX-2 helpers in fixtures.ts; FX-3 comment wrap) | 3 | 2 | FIX |
| 2 | practices, consistency, tests, spec (full range) | 0 | 0 | 2 | — | 1 (repeat) | 1 (repeat) | DONE |

## Deferred
- Inline `CompleteTask` rpc calls in calendar-drag/reorder/reorder-keyboard specs → use `seedComplete` next time those specs change (pre-existing).
- `links.ts:54` inline `Phase.DONE` → `isDone` from `lib/phase.ts` next time links.ts changes (pre-existing).
- TaskList/CalendarGrid header snippet shapes differ → one object argument if a third argument is added.

## Final checks (HEAD e4664e0)
make lint ✓ · make test ✓ · make test-e2e 147/147 ✓ · make check ✓ · make build ✓
