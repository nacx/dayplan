# Review summary: priority-phase

| Round | Reviewers | Blocking | Major | Minor | Fixed | Deferred | Rejected | Verdict |
|---|---|---|---|---|---|---|---|---|
| 1 | architecture, consistency, practices, security, test, spec, api, ux, ui | 1 (ARCH-1 = CONS-1, helper copies) | 0 | 10 | 7 fix items (FX-1..FX-7), covering ARCH-1/2/3, CONS-1/2/3, SPEC-1, UX-1, UI-1, PRAC-2, TEST-1; PRAC-3 folded into FX-3 | PRAC-1 | 0 | FIX → a2d3cdc |
| 2 | architecture, consistency, practices, test, ux, spec (full range) | 0 | 1 (TEST-1) | 3 | 0 | TEST-1, CONS-1, TEST-2, PRAC-1 (carried) | 0 | DONE |

## Deferred
- **TEST-1 (major):** the SetPriority handler's nil-priority guard and the unknown-value branch of `priorityFromProto` can't be reached by any test, because protovalidate rejects those requests first and ADR 0010 forbids adapter unit tests. This is defence in depth; production always wires the validator. A follow-up should either add a narrow ADR 0010 exception or add a harness option without the validator.
- **PRAC-1 (minor):** a priority run that wraps back to its starting priority leaves an undo step that changes nothing visible. This follows the spec. A possible follow-up is to drop such a step in both `history.merges` and `UndoMirror`.
- **CONS-1 (minor):** `SetNotes` and today-list's `updateReq`/`setTitle` both build a mask request. Move them into the harness if a third helper appears.
- **TEST-2 (minor):** no e2e check that the dot is dimmed on done rows (CSS verified).

## Final checks (HEAD a2d3cdc)
`make lint`, `make test` (Go unit + acceptance, vitest 37/37), `make test-e2e` (48/48), `make build`, `make check` (clean): all exit 0.
