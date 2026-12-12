# Review summary: drag-reorder

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui | 2 (PRAC-1 carried-block neighbours; ARCH-1/CONS-1 duplicated acceptance helpers) | 1 (ARCH-2 ADR 0016 collision) | 9 | 5 briefs (FX-1..FX-5, covering 7 findings) | 6 (CONS-2, CONS-3, TEST-1, TEST-2, UI-1, UX-1) | 0 | ESCALATE → human chose to merge origin/main → FIX |
| 2 | architecture, consistency, practices, test, api, spec | 0 | 0 | 7 | 0 | 6 (PRAC-1, PRAC-2, API-1, API-2, TEST-1, SPEC-2) | 1 (SPEC-1, settled) | DONE |

Commits in review: merge of origin/main `88b2d72`, fixes `57eb783`.

## Deferred
- r2 PRAC-1: earlier-day full order loaded only at start/resync; a carried task arriving later via a change event (second client) still breaks moves in its block until restart. Likely one-line fix.
- r2 PRAC-2: old days load one request at a time on the shared load chain.
- r2 API-1: MoveTask doc comment line is 134 columns.
- r2 API-2: design.md MoveTask snippet/table missing the subtask INVALID_ARGUMENT (private text; fixed in learn).
- r2 TEST-1 / r1 TEST-1: load-sensitive @perf spec and a 2 ms wall-clock unit bound.
- r2 SPEC-2: carried-over glyph not in spec (approved at design).
- r1 CONS-2, CONS-3: tie predicate and rollback notice duplicated in the store.
- r1 TEST-2: no e2e drag of a today task into the carried block (unit + acceptance cover it).
- r1 UI-1: hard-coded .dragging opacity.
- r1 UX-1: keyboard moves not announced to screen readers.

## Final checks (HEAD 57eb783)
make lint 0 · make test 0 · make test-e2e 62/62 · make build 0 · make check clean.
Not verified: dragging a row in the real built app (pending the human).
