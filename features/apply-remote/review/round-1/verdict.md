# Round 1 verdict: FIX
One finding has to be fixed. A remote stamp at the int64 limit makes local writes overflow to a lower stamp. That leaves a register split across replicas for good, with nothing telling the user, which breaks the spec's guarantee that untrusted remote input can't do this. All 29 ACs are met (AC-27 in a reduced form). Checks are green and the UX review found nothing.

## Fix brief
### FX-1 (from SEC-1, PRAC-1) Bound received stamps, and keep `TickAbove` from wrapping
- **Where:**
  - `internal/core/remote.go`, `checkWrite`: it checks a stamp's replica but never its Wall or Counter.
  - `internal/domain/sync.go`, `TickAbove`: the carry branch `st.Wall, st.Counter = floor.Wall+1, 0` when `floor.Counter == math.MaxUint32`.
  - `internal/core/effective.go`: the sentinel `newest = {Wall: math.MaxInt64}` that `wouldLose` relies on.
- **Problem:**
  1. `ApplyRemote` accepts a write stamped `{Wall: MaxInt64, Counter: MaxUint32}`, and `Merge` stores it as received.
  2. On the next local edit of that group, `TickAbove` takes the carry branch and `floor.Wall+1` wraps to MinInt64.
  3. `recorder.record` then replaces the register's stamp with this lower one and queues it in the outbox.
  4. Every other replica ignores the edit as older. This replica shows the user's value and every other one keeps the planted value.
  - Separately, any stored Wall of MaxInt64 ties the `newest` sentinel in `wouldLose`.
- **Expected outcome:**
  - `checkWrite` rejects a write whose stamp Wall is outside a sane range (positive, and at most a fixed far-future bound well below MaxInt64, such as the end of `domain.LastDay` in ms). The rejection follows AC-16: the whole batch fails with `ErrInvalid` and nothing changes. The error names the rule, not the value.
  - `TickAbove` never returns a stamp lower than or equal to its floor. With the input bound in place this can't happen, but a floor at the limit must saturate or fail, never wrap.
  - Tests:
    - a `TickAbove` unit test with the floor at `(MaxInt64, MaxUint32)` and at the new bound;
    - an AC-16-style test of the core `ApplyRemote` path where a batch with an out-of-range stamp is rejected whole: tasks, registers, clock, revision and outbox all unchanged.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-1 | minor | AC-27 runs 12 histories in `make test`, not "a few hundred" | The approved design (Risks) planned to tune N under -race from a measurement. 1,000 histories passed without race. Worth doing later as a second, non-race run with N≈300. |
| PRAC-2 | minor | The follow-up flush after a lost own write swallows its store error | Recorded in implementation-notes. It needs a far-future override and a store failure at once, and memory stays consistent. |
| TEST-2 | minor | Store merge rollback test doesn't fail the last statement or check the persisted clock and `sync_held` | Rows written before the failure are already proven rolled back. Adding a trigger case later would harden it. |
| CONS-1 | minor | `seriesActive` duplicates the `active` closure in `checkSeries` | Cosmetic. |
| SEC-2 | minor | Unknown entity and group names have no length limit, and batch size is unbounded | Peers are the user's own paired devices (ADR 0030). Better handled with the transport and batch limits (feature 5+), though the cap is cheap if FX-1 is touching `checkWrite` anyway. |
| SEC-3 | minor | Decoder errors quote structural field content (rank, kind, rule) | No logger exists until feature 5, and no title or notes text leaks. Fix the `checkWrite` doc claim or strip the quoted values when the sync worker starts logging. |

## Rejected
| ID | Reason |
|---|---|
| — | none |

## Learnings candidates
- Validate untrusted HLC stamps at the boundary: their Wall and Counter, not only the replica ID. A "+1" carry into a wider field, or a MaxInt sentinel, must handle that field's own limit (apply-remote r1 SEC-1 / PRAC-1).
- When a spec sets an iteration budget for a property test ("a few hundred histories in about 10 s"), it should say whether that assumes the race detector. Under `-race` it runs about 20× slower and the build quietly cuts the count (apply-remote r1 TEST-1).
