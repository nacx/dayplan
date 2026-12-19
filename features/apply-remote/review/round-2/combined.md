## Reviewer: combined
## Scope checked
Round 2 (lean). I read the round's range 89dabac..52e000c (diff.patch, 7 files, +56 −13) against round 1's verdict (FX-1) and the deferred items. The AC table is carried over from round 1 on the full feature range (4c4b86b..52e000c). This round's commit only touches stamp and name validation, `TickAbove` and a cosmetic `seriesActive` inline, so I re-checked only the ACs it affects (AC-12, AC-13, AC-16, AC-29).

Code read:
- `internal/core/remote.go`: `checkWrite` and the `ApplyRemote` error wrap.
- `internal/domain/sync.go`: `MaxStampWall` and `TickAbove`.
- `internal/domain/day.go`: `LastDay` is 9999-12-31.
- `internal/core/effective.go`: the `newest` sentinel.
- `internal/core/series.go`.
- The AC-16 table and its assertions in `test/acceptance/apply-remote/merge_test.go`.
- The new unit tests in `internal/core/remote_test.go` and `internal/domain/sync_test.go`.

Commands run:
- I grepped for `checkWrite` and `.Merge(` callers. `ApplyRemote` is the only path into `store.Merge`, and it validates the whole batch before the merge.
- I grepped for `LastDay`, `newest` and `MaxInt64`.

I didn't re-run the suites. checks.md shows `make check`, `make lint` and `make test` green, including the new AC-16 case; e2e was still pending when this round started.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1–AC-11 | met | unchanged since round 1 (table in round-1/combined.md) |
| AC-12 | met | `TickAbove` still returns a stamp strictly above its floor. Its only remaining saturation is at (MaxInt64, MaxUint32), which a bounded input can't reach. `TestHLCTickAboveNeverWraps` checks a floor at `MaxStampWall` |
| AC-13 | met | received stamps are still stored as received, now only within 1..`MaxStampWall`. The 24 h clock cap is unchanged |
| AC-14, AC-15 | met | unchanged |
| AC-16 | met | `checkWrite` rejects Wall ≤ 0 or > `MaxStampWall`, and entity or group names longer than 64 bytes. The new acceptance row "stamp at the int64 limit" asserts tasks, registers, clock, revision and outbox are unchanged, after the fixture guards (a stored register and a non-empty outbox) |
| AC-17–AC-26 | met | unchanged. 64 bytes is far above every known entity or group name |
| AC-27 | met differently | TEST-1 deferred in round 1, unchanged |
| AC-28 | met | unchanged |
| AC-29 | met | checks green (e2e pending) |

**FX-1: resolved.**
- `checkWrite` now bounds Wall to 1..`MaxStampWall` (the end of 9999-12-31 in ms, about 2.5e14, far below MaxInt64), so the `newest` sentinel `{Wall: MaxInt64}` can no longer tie a stored stamp.
- `TickAbove` saturates at the top of the range instead of wrapping.
- The error names the rule, not the value.
- The tests the brief asked for are all present: `TickAbove` at both the top of the range and the new bound, the core `checkWrite` table rows, and the AC-16 acceptance row with every state asserted unchanged.
- The ADR 0033 Clock paragraph was updated in the same commit, as the learning requires.

Side effects of the fix, both fine:
- SEC-2 is partly addressed: names are capped at 64 bytes, and the error wrap truncates each quoted field with `%.64s`/`%.256s`. Batch size is still unbounded, which stays deferred.
- CONS-1 is fixed: `seriesActive` is inlined into `checkSeries`.

No new blocking, major or minor findings. One nit, which I'm not raising as a finding: the `checkWrite` doc comment lists its rules but doesn't mention the stamp wall bound or the name length limit.

## Learnings candidates
- none new. Round 1's candidate ("validate untrusted HLC stamps at the boundary: Wall and Counter, not only the replica; a +1 carry must handle its own field's limit") is confirmed by this fix.
