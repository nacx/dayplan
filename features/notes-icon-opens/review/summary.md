# Review summary: notes-icon-opens

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, tests, spec, ux, ui | 0 | 2 (PRAC-1, CONS-1) | 3 (CONS-2, CONS-3, TEST-1) | 2 + CONS-3 | 3 | 0 | FIX |
| 2 | practices, consistency, tests, spec (full range) | 0 | 1 (PRAC-1: blank title re-selects the deleted task) | 2 (PRAC-2, SPEC-1) | 1 + PRAC-2 doc | 2 | 0 | FIX |
| 3 | practices, consistency, tests, spec (full range) | 0 | 0 | 2 (PRAC-1 duplicated blank rule, TEST-1 collapsed blank case) | 0 | 2 | 0 | DONE |

## Deferred
- PRAC-1 (r3): TaskRow repeats the parent's "blank title deletes" rule. Follow-up: make expand/select ignore IDs that are no longer in the store.
- TEST-1 (r3): no unit test for a blank title committed from a collapsed row. The parent returns early.
- PRAC-2 (r2): the `notesSaved` name is imprecise. Its doc comment is fixed.
- SPEC-1 (r2): row buttons bypass the drag-then-click guard. The behaviour is the same for all row buttons and predates this feature.
- CONS-2, TEST-1 (r1): props factory and `writes` overlap; no unit test for the mousedown preventDefault.
- The duplicate `answers()` in complete.spec.ts predates this feature.

## Final checks (HEAD 8fb4819)
make lint 0 · make test 0 (283 UI unit tests) · make check clean · e2e 133/134. The one failure is the reorder-perf @perf budget, a settled pre-existing flake.
