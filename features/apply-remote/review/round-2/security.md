## Reviewer: security (SEC)
## Scope checked
I reviewed the round-2 diff 89dabac..52e000c against round-1 FX-1, SEC-2 and SEC-3, the spec's security section and settled.md. I read internal/domain/sync.go (Tick, TickAbove, adopt, MaxStampWall), internal/core/remote.go checkWrite, and the call sites in internal/store/sqlite/{sync.go:83, merge.go:94}. Everything was read from source; I ran no tests.

The FX-1 fix works for the int64 wrap: walls are now bounded to 1..MaxStampWall and TickAbove saturates. SEC-2 (name length caps) is addressed. The error now cuts Entity, ID and Group to their length limits. One boundary case is still open.

## Findings
### SEC-1 [blocking] A remote stamp at (MaxStampWall, MaxUint32) makes the next local stamp fail the peers' own checkWrite, so the edit never propagates
- Where: /Users/nacx/src/git-worktrees/dayplan-apply-remote/internal/core/remote.go:178, /Users/nacx/src/git-worktrees/dayplan-apply-remote/internal/domain/sync.go:100-107, /Users/nacx/src/git-worktrees/dayplan-apply-remote/docs/adr/0033-remote-merge-and-effective-state.md:52-53
- Rule: round-1 FX-1 expected outcome ("a local stamp above any stored one always fits"; untrusted remote input can't leave a register split across replicas). Spec, Security & privacy considerations (AC-16). The new ADR 0033 sentence "so a local stamp above any stored one always fits".
- Evidence:
  - `checkWrite` accepts `Wall == domain.MaxStampWall` with any Counter, including `math.MaxUint32`. The new unit test "stamp wall at MaxStampWall" expects this to be accepted.
  - A buggy or hostile peer sends a title write stamped `{Wall: MaxStampWall, Counter: MaxUint32}`. It passes validation and `Merge` stores it as received.
  - The user then edits that title locally. `TickAbove` (sqlite/sync.go:83) takes the carry branch and issues `{Wall: MaxStampWall+1, Counter: 0}`. `adopt` caps only the clock, not the issued stamp, so this stamp goes into the register and the outbox.
  - Every later local edit of that group stays at Wall MaxStampWall+1, because the floor is now that stamp and only the counter moves.
  - Every other replica runs the same `checkWrite` and rejects that write as malformed. Under AC-16 it rejects the whole batch the write travels in.
  - Result: this replica shows the user's value and every peer keeps the planted value. That is the round-1 divergence again, one millisecond lower. Depending on how feature 5 batches and retries, it can also block every other write in the same outgoing batch.
  - `TestHLCTickAboveNeverWraps` checks only that the result is above `bound`, not that it still passes `checkWrite`. That is why the tests don't catch it.
- Fix: make the accepted range leave room for one carry, so any stamp `TickAbove` can issue above an accepted stamp is itself accepted. Either of these works:
  - reject `Wall >= MaxStampWall` in checkWrite (accept 1..MaxStampWall-1);
  - or reject `Wall == MaxStampWall && Counter == MaxUint32`.

  Then extend the test: `TickAbove` at the highest accepted floor gives a stamp that `checkWrite` accepts. A round trip that sends the local write's stamp back through `checkWrite` proves it. Update the ADR sentence and the `MaxStampWall` doc to match.

## Learnings candidates
- When an input bound exists so that a local "+1 above the stored value" always fits, the bound has to leave room for the carry. Test it with a round trip: the stamp issued above the highest accepted input must itself pass the same input validation that peers apply (apply-remote r2 SEC-1).
