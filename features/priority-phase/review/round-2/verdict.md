# Round 2 verdict: DONE
All checks pass: lint, test (Go unit, acceptance, vitest 37/37), e2e 48/48, build and check. FX-1 through FX-7 from round 1 are all applied. I confirmed this in the diff `fc24da0..HEAD` and in `server.go:145-164`, and the architecture, practices, spec and ux reviewers each confirmed their parts. The spec review still has all 15 ACs met over the full range.

The only major finding is TEST-1, which asks to restore the adapter unit test that round 1 had removed (FX-5) to follow ADR 0010. Fixing it would undo that change, so I deferred it rather than start a loop. Nothing is left to fix or to ask the human.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 (+CONS-2) | major | The nil-priority guard in the `SetPriority` handler and the unknown-value branch of `priorityFromProto` have no test that reaches them | **Verified.** AC-7's "priority omitted" and out-of-enum cases (`test/acceptance/priority/errors_test.go:55-57`) are rejected by protovalidate before they reach the handler. So the guard at `server.go:146-149` and the `ErrInvalid` branch at `convert.go:65` never run in a test.<br><br>**Why not fix now.** The requested fix is to restore `convert_test.go` or add a handler unit test. Either one reverses round-1 FX-5, and FX-5 was required by a confirmed convention (conventions.md:80, ADR 0010: adapter mapping is tested only through acceptance, never by adapter unit tests). Doing it would be oscillation.<br><br>**Why it can wait.** In production the interceptor is always wired, so these branches are defence in depth. If they regressed, a user would not see it.<br><br>**For the final report.** This is a gap in the convention, not a defect in the feature. If the human wants these guards covered, they should either allow a narrow ADR 0010 exception for handler guards that the validator shadows, or add an acceptance harness variant without the validator. |
| CONS-1 | minor | Harness `SetNotes` builds an `UpdateTask` field-mask request beside today-list's `updateReq`/`setTitle` | The reviewer agrees it is not yet a real duplicate. Move it into the harness if a third mask-based update helper appears. |
| TEST-2 | minor | No e2e check that the dot on a completed row is dimmed | Purely cosmetic. The CSS is verified (`TaskRow.svelte:508`, `.row.done .priority:not(.quiet) circle { opacity: 0.5 }`). |
| PRAC-1 (round 1) | minor | A priority run that wraps back to its start priority leaves an undo step that does nothing | Carried over from round 1 unchanged. It follows the spec. A possible follow-up. |

## Rejected
None. Every finding checked out. TEST-1 is real and is deferred for the convention reason above.

## Re-review scope for next round
None. The feature is done.

## Learnings candidates
- **Guards behind the validator, and ADR 0010.** When the protovalidate interceptor sits in front of a handler, acceptance tests can't reach the handler's own defence-in-depth checks (nil optional fields, unknown enum values). ADR 0010 rules out adapter unit tests, so these branches stay uncovered. Decide on one way to cover them: either a narrow exception for direct handler tests, or an acceptance harness option that runs without the validator. (TEST, CONS)
- **Brain drift on shared helpers (from round 1, still open).**
  - conventions.md:78 and abstractions.md:54 list harness helpers marked "migrated in drag-reorder round 1", including `Stop`. That branch isn't merged, so mark these entries as pending until it is.
  - Add `SetNotes`, which this feature introduced into `harness/helpers.go`, to both lists.
  - abstractions.md's "per-feature helpers | today-list/helpers_test.go" row is stale. (ARCH)
- **Undo coalescing (from round 1, still open).** The "Prediction mirrors" convention and the ADR 0013 pointer should describe kind-based merging (`stepKind` + `merges` + `sealed`), mirrored in `UndoMirror.#merges`. They currently describe session-only coalescing.
- **A design rule that kept the fix brief from oscillating.** When a fix brief removes a test to comply with a convention, say which coverage gap that leaves. Then the next round's test reviewer can see it was deliberate. (approver)

Paths:
- Round 2 reviews and checks: /Users/nacx/src/dayplan/.factory/features/priority-phase/review/round-2/
- Round 1 verdict: /Users/nacx/src/dayplan/.factory/features/priority-phase/review/round-1/verdict.md
- Handler guard: /Users/nacx/src/git-worktrees/dayplan-priority-phase/internal/adapter/connectapi/server.go
- Shared helpers: /Users/nacx/src/git-worktrees/dayplan-priority-phase/test/acceptance/harness/helpers.go
