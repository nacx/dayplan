# Round 1 verdict: DONE
No reviewer raised a blocking or major finding. Security and UX found nothing. The combined review's only finding is a minor edge case, deferred below. All checks are green at e40ef31: `make lint`, `make test` (including the occurrence-ids acceptance tests AC-1 to AC-12) and e2e (401 passed). All 12 acceptance criteria are met.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | A revived occurrence's stored Blocks links can make generation fail with a cycle error (`internal/core/series.go` `generated` together with `internal/core/links.go` `checkCycles`) | It only happens if a second client links the generated occurrence between generation and the undo, and the link graph then closes a cycle. That is rare with one local writer today. The design already accepts that revived links come back, and feature 3's normalization owns cross-device effects of revived rows (ADR 0029). Add it to feature 3's design inputs, or add a line to ADR 0029 / the design's Risks section. |

## Rejected
None.

## Learnings candidates
- When a feature brings soft-deleted rows back under the same ID ("revive"), list every invariant check that treats "brought back" rows specially (`checkCycles`, `checkTree`, reminders). For each, decide whether the revive may fail the command. Hidden links and reminders kept for undo come back with the row.
