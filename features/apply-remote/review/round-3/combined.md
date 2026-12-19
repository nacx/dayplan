## Reviewer: combined
## Scope checked
- **Round-3 range** `52e000c..a92e2d0`: `internal/domain/sync.go` (`ValidStamp`), `internal/core/remote.go` (`checkWrite`), `internal/store/sqlite/sync.go` (`recorder.record` refusal), their tests, and ADR 0033's Clock bullet.
- **Background read:** the round-2 verdict (FX-1), settled.md (r2 SEC-1 is now a user decision: one validity rule, and a local write whose stamp would be invalid is refused with FAILED_PRECONDITION) and checks.md.
- **Every path that issues a stamp:**
  - `Store.Apply` is the only user of `recorder`.
  - `Merge` and `ApplyRemote` issue no local stamps, so a remote batch can't trip the refusal.
  - The seed0007 recorder uses the local clock.
  - The core `apply` returns the store error before `commit`, so memory, undo history and the clock stay unchanged. Undo and redo wrap the error with `%w`.
  - The follow-up flush after a lost own write swallows store errors, as already deferred in r1 PRAC-2.
  - The override flush before a structural step (`effective.go` `flush`/`wouldLose`) is covered under PRAC-1.
- **Docs:** grepped docs/ and the brain for stale "always fits" / "always wins" clock statements.
- **Ran:** `go test ./internal/domain/ ./internal/core/ ./internal/store/sqlite/ -run 'ValidStamp|IssuedStamp|RefusesStamp|CheckWrite|TickAbove' -count=1`, all ok.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1–AC-11 | met | unchanged since round 1 |
| AC-12 | met, as amended by settled r2 SEC-1 | `TickAbove` still issues a stamp strictly above its floor. `recorder.record` refuses a write whose issued stamp fails `ValidStamp`, so no invalid stamp reaches the register or the outbox. `TestApplyRefusesStampPastTheLimit` asserts the refusal leaves outbox, clock and title unchanged, and that a floor one step below the limit still gives a valid stamp above it |
| AC-13 | met | received stamps are still stored as received within 1..`MaxStampWall`, and the 24 h cap is unchanged |
| AC-14, AC-15 | met | unchanged |
| AC-16 | met | `checkWrite` now uses `domain.ValidStamp`, the same predicate the store applies to issued stamps, so the two can't drift apart |
| AC-17–AC-26 | met | unchanged |
| AC-27 | met differently | r1 TEST-1 stays deferred |
| AC-28 | met | unchanged |
| AC-29 | met (e2e pending) | `make check`, `make lint` and the race tests pass. checks.md has e2e as pending. This round doesn't touch the UI |

**r2 FX-1 is resolved.** The brief offered two bounds, and neither is consistent on its own: whatever top stamp is accepted, a carry above it is rejected. The fix adopts the user-settled alternative instead: one rule, and a local write is refused when its stamp would break it. Every stamp a replica can store or send now passes peers' `checkWrite`, so a register can't split across replicas. ADR 0033 and the `MaxStampWall` / `ValidStamp` doc comments were updated in the same commit. Tests:
- domain: a round-trip table, including the refused top case.
- core: an issued stamp passes `checkWrite`.
- store: the refusal is atomic, and one step below the limit succeeds.

Removing the store guard makes the store test fail, because `Apply` then succeeds.

### PRAC-1 [minor] The refusal can also fail an unrelated structural command through the override flush
- **Where:**
  - `internal/core/planner.go:1019-1028` (`wouldLose` → `flush` merged into the step's mutation).
  - `internal/store/sqlite/sync.go:83`.
- **Rule:** the settled worst case is "a field planted at the limit can't be edited". In fact, more can fail.
- **Evidence:**
  1. A parent register planted at `{MaxStampWall, MaxUint32}` that conflicts becomes an override, because it is newest, so it is ignored.
  2. A later structural step on another task, where `wouldLose` is true, appends `flush(...)`. That upserts the overridden task, which writes the frozen parent register.
  3. `record` refuses that write, so the user's whole command fails with ErrPrecondition and an error naming the other task.
  4. This needs a buggy or hostile peer at the exact year-9999 boundary, which the trust model of paired devices accepts.
- **Fix:** either skip registers that can't be written in `flush` (they already out-rank everything), or state this case in ADR 0033 next to the new sentence. Deferrable.

### PRAC-2 [minor] The refusal message says "a time past year 9999", but the stored stamp is within 9999, and the writer may be this device
- **Where:** `internal/store/sqlite/sync.go:86`.
- **Evidence:**
  - `ValidStamp` accepts walls up to the end of 9999, so the floor is at most 9999-12-31T23:59:59.999. Nothing "past year 9999" was stored.
  - After one local edit above a peer's `{Max, MaxUint32-1}`, the top stamp is this replica's own. "Written by another device" is then wrong too.
- **Fix:** reword, for example "was written at the latest time a change can carry; it can't be changed". The UX specialist owns the user-facing wording; this is noted only in passing.

## Learnings candidates
- When an input bound exists so that "+1 above the stored value" always fits, no finite bound accepts every stamp issued above an accepted one. Settle on one validity predicate shared by the receive check and the issue path, and refuse issuance at the limit. Then list every path that issues writes on a command's behalf (the override flushes, the follow-up writes), because the refusal reaches each of them (apply-remote r2 FX-1, r3 PRAC-1).
