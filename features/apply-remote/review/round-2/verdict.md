# Round 2 verdict: FIX
Round 1's FX-1 is resolved for the int64 wrap. Received stamp walls are now bounded to 1..`MaxStampWall`, `TickAbove` saturates at the top of int64, and the tests and ADR were updated in the same commit.

The security specialist found one case left, and I confirmed it in the code, so the round is FIX.
- **The gap:** a remote stamp exactly at `{MaxStampWall, MaxUint32}` passes `checkWrite`. The next local edit then gets a stamp of `MaxStampWall+1`, which every peer's own `checkWrite` rejects as malformed.
- **Why it matters:** the register stays split across replicas, which is the divergence FX-1 was meant to rule out. It also breaks the sentence in ADR 0033 that says "a local stamp above any stored one always fits".
- **Why I missed it:** my own review checked only that the result sits above the floor, not that peers accept it.
- **Severity:** it needs a buggy or hostile peer that knows the exact boundary. But it falls short of the stated guarantee, and the fix is a one-line change plus a test.

UX found nothing. All 29 ACs are still met (AC-27 in the reduced form already deferred). `make check`, `make lint` and `make test` are green. `make test-e2e` was still pending when the round started. This round doesn't touch the UI, but the conductor should confirm e2e is green with the fix.

## Fix brief
### FX-1 (from SEC-1, reopens r1 FX-1) Leave room for one carry above the highest accepted stamp
- **Where:**
  - `internal/core/remote.go:178`, `checkWrite` (`w.Stamp.Wall > domain.MaxStampWall`).
  - `internal/domain/sync.go`: the `MaxStampWall` doc and the carry branch of `TickAbove`.
  - `docs/adr/0033-remote-merge-and-effective-state.md:52-53`.
- **Problem:**
  1. A peer sends a write stamped `{Wall: MaxStampWall, Counter: MaxUint32}`, and `checkWrite` accepts it (the unit-test row "stamp wall at MaxStampWall" expects this).
  2. `Merge` stores it as received.
  3. The next local edit of that group goes through `recorder.record` → `TickAbove`. The carry branch issues `{MaxStampWall+1, 0}`. `adopt` caps only the clock, not the stamp, so that stamp goes into the register and the outbox.
  4. Every peer runs the same `checkWrite` on it. It's out of range, so the peer rejects the write, together with the whole batch it travels in (AC-16).
  5. The result: this replica shows the user's value, and every peer keeps the planted one.
- **Expected outcome:**
  - Every stamp that `TickAbove` can issue above an accepted stamp is itself accepted by `checkWrite`. For example, accept walls 1..`MaxStampWall-1` only, or reject `Wall == MaxStampWall && Counter == MaxUint32`. Either works; pick one and state it.
  - Update the `MaxStampWall` doc comment and the ADR 0033 Clock sentence to say the bound leaves room for one carry.
  - Tests:
    - A round-trip test: take the highest stamp `checkWrite` accepts as the floor, call `TickAbove` on it, and assert the issued stamp is above the floor **and** passes `checkWrite`. Build a `GroupWrite` with that stamp and check it.
    - Adjust the `TestCheckWrite` boundary rows so they match the new rule: the highest accepted stamp, and the first rejected one.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 (r1) | minor | AC-27 runs 12 histories in `make test`, not "a few hundred" | Unchanged since round 1. A later non-race run with N≈300 would fix it. |
| PRAC-2 (r1) | minor | The follow-up flush after a lost own write swallows its store error | Unchanged since round 1. It's recorded in implementation-notes, and memory stays consistent. |
| TEST-2 (r1) | minor | The store merge rollback test doesn't fail the last statement | Unchanged since round 1. |
| SEC-2 (r1, part) | minor | Batch size is still unbounded | The name caps landed this round. The batch limit belongs with the transport (feature 5+). |
| SEC-3 (r1) | minor | Decoder errors quote structural field content | Unchanged. No logger exists until feature 5. Truncating the quoted fields this round reduces the problem. |

## Rejected
| ID | Reason |
|---|---|
| — | none |

## Learnings candidates
- An input bound that exists so a local "+1 above the stored value" always fits must leave room for that carry. Prove it with a round-trip test: the stamp issued above the highest accepted input must itself pass the same validation peers apply. Checking only that the result is "above the floor" misses this (apply-remote r2 SEC-1, which reopened r1 FX-1).
