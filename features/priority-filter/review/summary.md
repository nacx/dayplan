# Review summary: priority-filter

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|-------|-----------|----------|-------|-------|-------|----------|----------|---------|
| 1 | architecture, consistency, practices, security, tests, spec, api, ux, ui | 0 | 1 (TEST-1) | 8 | 4 + FX-5 (user-added: bar Esc clears both) | 5 | 0 | FIX (eff029d) |
| 2 | tests, consistency, practices, ux, spec (full range) | 0 | 1 (TEST-1) | 3 | 1 (FX-1 incl. PRAC-1) | 2 | 0 | FIX (4b54029) |
| 3 | tests, consistency, practices, spec (full range) | 0 | 0 | 0 | — | — | 0 | DONE |

## Deferred (minor)
- CONS-1 (r1): the "new task takes the active level" idiom repeats in 3 places. Optional `PriorityFilter.addPriority` getter.
- CONS-2 (r1): the digit-key/label tables are duplicated between PriorityCounter `LEVELS` and `PRIORITY_KEYS`.
- CONS-3 (r1): the priority aliases are copied into a second acceptance package. Move them to `harness` if a third copy appears.
- ARCH-1 (r1): ADR 0020's "one Grace and one Filter" wording is stale. Amend it in learn.
- TEST-2 (r1): swipe-preview tests had no tag (a comment was added in r1).
- CONS-1 (r2): the `3 2 1 0` hint literal appears in two views.
- TEST-2 (r2): the AC-7/12/14 e2e flows were adapted to the new Esc behaviour (traceability only).

## Final checks (4b54029)
make check, make lint, make test (vitest 804/804, Go -race, acceptance incl. AC-16), and the full e2e suite (289/289, @perf included): all green. buf breaking is clean.
