# Round 1 verdict: DONE
Every one of the 25 ACs and the spec's edge cases is met in the code. All checks are green: check, lint, test, e2e (401 passed), breaking and bench. Neither my pass nor the specialists' found anything blocking or major: security raised one minor, which duplicates my PRAC-1, and UX had nothing to review. The remaining items are minor and deferred, so there is nothing to fix.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1, SEC-1 | minor | The HLC counter wraps at MaxUint32: a remote stamp with that counter makes the next local Tick lower than it (`internal/domain/sync.go` Tick/Receive) | Confirmed. `Tick` computes `c.last.Counter+1` on a uint32 with no overflow check, and `Receive` adopts `remote.Counter` as is. Nothing in production calls `Receive` yet, and local ticks cannot reach the limit. Feature 3 (ApplyRemote), which first calls `Receive`, must fix it: on overflow, carry into Wall (or clamp or reject the remote counter), with unit tests at the MaxUint32 edge. |
| ARCH-1 | minor | ADR 0032 still describes the in-memory fold and "reads each written row once more" | The ADR wording is stale; `docs/architecture.md` and `implementation-notes.md` describe the shipped before/after reads correctly. Fix the two sentences in the next change that touches ADR 0032, or at merge. |
| TEST-1 | minor | No store test fails a write after recording has started | The code is correct by inspection: `s.hlc` is adopted only after the transaction commits without error, and the rollback discards the stamp and outbox rows. The e2e fault specs reach this path. An optional extra case would make it explicit. |

## Rejected
None.

## Learnings candidates
- When a build changes the mechanism that a committed ADR describes (here, the in-memory fold became before/after reads), the same slice updates the ADR text, not only architecture.md and the notes.
- HLC and other counters that a remote peer can set need overflow handling at the type's limit, with tests at that edge. Raised independently by PRAC-1 and SEC-1; feature 3 should carry it as a requirement.
