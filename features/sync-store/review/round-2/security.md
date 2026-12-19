## Reviewer: security
## Scope checked
Round-2 diff aa628b7..585774a (`/Users/nacx/src/dayplan/.factory/features/sync-store/review/round-2/diff.patch`): the HLC overflow fix in `/Users/nacx/src/git-worktrees/dayplan-sync-store/internal/domain/sync.go` (Tick and Receive read in full), its unit test, the new store rollback test in `internal/store/sqlite/sync_test.go`, and the ADR 0032 wording changes. I also read the round-1 verdict, settled.md and checks.md. Nothing was executed; this review worked from the source only.

## Findings
No findings.

- The round-1 SEC-1 issue is fixed: a remote stamp can set the counter to `math.MaxUint32`, and the next `Tick` now carries into the wall time (`next.Wall = c.last.Wall + 1`, counter 0) instead of wrapping to 0. The next stamp is still greater than the remote one. `TestHLCReceiveSpentCounter` checks both the first and second Tick after such a remote stamp.
- A hostile peer still can't push the clock far ahead. `Receive` clamps any remote wall time more than `MaxSkew` (24h) ahead, and each spent counter adds only 1 ms to the wall time. That rules out an int64 wall overflow from a remote stamp. The trust boundary is unchanged: the remote stamp input is reached only once feature 3 calls `Receive`.
- The new store test creates an aborting trigger on a test database only. It confirms that a failed Apply rolls back its stamps, outbox rows and task row, and leaves the in-memory clock unchanged. No production code path is affected.
- The ADR edits only change wording and have no security impact. The diff adds no new dependencies.

## Learnings candidates
- none (round 1 already proposed the remote-settable counter overflow rule)
