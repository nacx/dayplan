# Round 3 verdict: DONE
Round 2's FX-1 is resolved. Received and issued stamps now pass the same check, `domain.ValidStamp`. The store refuses a local write whose stamp would fail that check, with ErrPrecondition, before it changes anything (clock, register or outbox), and the transaction rolls back. So no replica can store or send a stamp that its peers' `checkWrite` rejects, and registers can't split across replicas. This is the approach the user settled in settled.md (r2 SEC-1). Both options in the round-2 brief turned out to be inconsistent: whatever the top accepted stamp is, a carry above it is rejected. The approach is covered by:
- a domain round-trip table that includes the refused case at the top;
- a core test that an issued stamp passes `checkWrite`;
- a store test that the refusal is atomic and that one step below the limit still works. Removing the store guard makes this test fail.

ADR 0033 and the doc comments changed in the same commit.

Security raised SEC-1 and I raised PRAC-1, and they are the same issue. I checked it in `internal/core/planner.go:1019-1028` and `internal/core/effective.go:327-340`: when `wouldLose` is true, the override flush writes every override. If one of them is a register planted at the year-9999 limit, an unrelated structural command fails. This is wider than the settled worst case ("the planted field can't be edited"). It is still minor: it needs a buggy or hostile paired device at the exact boundary plus a second, coinciding override. That is the same trust boundary the user already accepted. UX found nothing.

All 29 ACs are met (AC-27 in the reduced form deferred earlier). `make check`, `make lint` and the race tests are green.

**Condition on DONE:** `make test-e2e` is still pending. This round doesn't touch the UI, and checks.md says a final run follows at DONE. The conductor must confirm it is green before merging.

## Fix brief
None.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 / SEC-1 (r3, merged) | minor | A register planted at the limit can fail an unrelated structural command through the global override flush | Needs a hostile or buggy peer at the exact boundary and a coinciding override. Fix later in one of three ways: have `flush` skip overrides whose stored stamp is at the limit, have it flush only the overrides in conflict with the step, or state the wider worst case in ADR 0033 and settled.md. Add a test that plants an absent link with a limit stamp. |
| PRAC-2 (r3) | minor | The refusal message says "a time past year 9999" and "another device", but the stamp is within 9999 and may be this device's own | A wording fix in `internal/store/sqlite/sync.go:86`, for a corrupt-peer edge case. UX accepted the text. |
| TEST-1 (r1) | minor | AC-27 runs 12 histories in `make test`, not "a few hundred" | Unchanged. |
| PRAC-2 (r1) | minor | The follow-up flush after a lost own write swallows its store error | Unchanged. It now also swallows the limit refusal, and its only effect is that the overrides stay in effect. |
| TEST-2 (r1) | minor | The store merge rollback test doesn't fail the last statement | Unchanged. |
| SEC-2 (r1, part) | minor | Batch size is still unbounded | Belongs with the transport (feature 5+). |
| SEC-3 (r1) | minor | Decoder errors quote structural field content | No logger until feature 5. |

## Rejected
| ID | Reason |
|---|---|
| none | none |

## Learnings candidates
- **Bounded stamps:** no finite bound accepts every stamp issued above an accepted one.
  - Settle on one validity predicate, shared by the receive check and the issue path, and refuse issuing a stamp at the limit.
  - Then list every path that writes registers the user didn't target: override flushes, normalization write-outs, generation. The refusal reaches all of them and can fail an unrelated command.
  - Source: apply-remote r2 FX-1, r3 PRAC-1/SEC-1.
