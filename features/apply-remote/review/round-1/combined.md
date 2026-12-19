## Reviewer: combined
## Scope checked
I checked the full feature range 4c4b86b..89dabac (round 1, lean mode) against spec.md, settled.md, implementation-notes.md and design.md (read after the AC table). Code read: internal/core/{remote,effective,planner,links,tree,series}.go, internal/domain/{groups,normalize,validate,sync}.go, internal/store/sqlite/{merge,sync,store}.go, migration 0008, the apply-remote acceptance suite (with a focus on convergence_test.go), merge_test.go and the Makefile test targets. Commands: `git log` and `git diff` on test/acceptance/apply-remote since 534e9d4 (only the README wording for the amended ACs and propDefaultN 8→12 changed, so nothing was weakened); greps for FK references and indexes across migrations, for duplicate helpers (keys, mergeIDs, taskIDs: none elsewhere), and for the Makefile's -race targets. I didn't re-run the suites: checks.md is green (make check, lint, test, e2e, plus 1,000 AC-27 histories without -race).

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | merge.go `merge` (strictly newer replaces) → `write` → `putTask`; core/remote.go `commit` |
| AC-2 | met | merge.go:`w.Stamp.Compare(cur) <= 0` ignored; remote.go returns before `publish` when nothing visible changed |
| AC-3 | met | per-group registers in sync_stamps; `applyTaskGroup` sets one group on the row |
| AC-4 | met | LWW by stamp in `merger.merge` |
| AC-5 | met | per-write LWW and materialise sorted by ref; TestAC5 |
| AC-6 | met | `materialise` applies held groups, including `alive.created_at` (`applyTaskGroup`) |
| AC-7 | met | `requiredV1` (alive, position, title) + sync_held + `pending`; links stored without FKs (migration 0008) |
| AC-8 | met | `applyTaskGroup` alive false/true sets or clears deleted_at; `result` puts the task in Remove or Upsert |
| AC-9 | met | `result` puts it in LinkRemove/SeriesRemove; `commit` → `series.remove` |
| AC-10 | met | reminder upsert/remove in `result` → `commit` → `kickReminders` |
| AC-11 | met | Merge never touches sync_outbox |
| AC-12 | met | sync.go `record` uses `TickAbove(floor)`; Merge persists the clock to sync_replica |
| AC-13 | met | domain/sync.go `Receive`/`adopt` cap at now+MaxSkew while the stamp is stored as received; `TickAbove` |
| AC-14 | met | remote.go: one `publish` with `SyncClient(b.Source)` |
| AC-15 | met | ApplyRemote runs no cascade or generate and pushes no history |
| AC-16 | met | `checkWrite` runs over the whole batch before the lock; Merge is a single transaction |
| AC-17 | met | `checkWrite` accepts unknown kinds, groups and v>1 opaque; `hold`; `Registers` joins sync_held |
| AC-18 | met | domain `IgnoredParents` (position-stamp order); core `normalize` never writes |
| AC-19 | met | `IgnoredParents` checks `kept[p.ID] == ""` and `hasChild` |
| AC-20 | met | `IgnoredParents` ignores a parent that isn't live or is on another day |
| AC-21 (amended) | met | domain `AbsentLinks`; normalize keeps `e.absent` |
| AC-22 | met | (day, rank, ID) order; TestAC22 |
| AC-23 (narrowed) | met | tree.go `merged` in `checkChild`; series.go `openViolation` / never-blame skips |
| AC-24 | met | memory holds the effective task, so a command's Upsert stores ParentID "" |
| AC-25 | met | `New` → `loadEffective` + `normalize`, which writes nothing |
| AC-26 | met | series.go `reviveLinks` + `closesAfter` |
| AC-27 | met differently | the generator and invariants are complete, but `make test` runs 12 histories, not "a few hundred" (see TEST-1) |
| AC-28 | met | `merger.changed` → `RemoteResult.Changed` |
| AC-29 | met | checks.md: every suite green |

Edge cases are covered: empty batch (early return), echoed own writes (ignored by stamp), batches mixing replicas, atomic store failure (one tx; core returns before `commit`), far-past stamps.

### TEST-1 [minor] AC-27 runs 12 histories in `make test`; the spec says "a few hundred"
- Where: test/acceptance/apply-remote/convergence_test.go:40 (`propDefaultN = 12`); Makefile:121 (`go test -race ./test/acceptance/...`)
- Rule: spec AC-27 and settled [spec] "a few hundred random histories … ≤ ~10 s in make test".
- Evidence: under -race each history takes ~0.6 s, so the default is 12. Without race, 1,000 histories took 30 s (checks.md), so about 300 would fit in ~9 s. The design's Risks section ("default number of histories is picked at build time from a measurement" under -race) did anticipate tuning, which is why this is minor and not major. Still, CI's coverage is about 25× below what the spec asked for.
- Fix: run TestAC27 a second time without -race in `make test-acceptance` with DAYPLAN_PROP_N≈300, or lower N only under the `race` build tag.

### PRAC-1 [minor] Extreme received stamps aren't bounded, so `TickAbove` can overflow
- Where: core/remote.go `checkWrite` (no bound on Stamp.Wall or Counter); domain/sync.go `TickAbove` (`floor.Wall+1` when `floor.Counter == MaxUint32`); core/effective.go `newest = {Wall: MaxInt64}`
- Rule: spec Security, "validated with the same domain rules as local writes… can't inject invalid state". Practices: overflow.
- Evidence: a peer sends a title write stamped {Wall: MaxInt64, Counter: MaxUint32}. It is stored as received. The next local rename gets `TickAbove` → Wall overflows to MinInt64, so its stamp is *lower* than the floor. `record` still overwrites the register's stamp with that lower one. Other replicas ignore the rename, and re-receiving the peer's write flips this replica back, so registers diverge. A Wall of MaxInt64 also ties the `newest` sentinel in `wouldLose`. Only a buggy or hostile peer can trigger this.
- Fix: reject stamps in `checkWrite` whose Wall is above a sane bound (e.g. domain.LastDay's end, or below MaxInt64 by a margin), or make `TickAbove` saturate. Add a test case to AC-16's table. (The security specialist may own this; merge it with theirs.)

### PRAC-2 [minor] The follow-up flush after a lost own write swallows its store error
- Where: core/planner.go `apply`, the `if s.lost(o)` branch (`if stamps, err := s.store.Apply(ctx, f); err == nil`)
- Rule: spec "Own writes stay effective". Design: error return. The deviation is recorded in implementation-notes [slice 7].
- Evidence: if the second Apply fails, the command still succeeds but its own parent or link write is shown overridden, with no signal to the caller. Memory stays consistent, and this needs both a far-future override and a store failure.
- Fix: none needed now. Defer, or add a comment in ADR 0033 saying a failed flush leaves the override in effect.

### TEST-2 [minor] The store merge rollback test doesn't fail the last statement or check the persisted clock and sync_held
- Where: internal/store/sqlite/merge_test.go:200 `TestMergeIsAllOrNothing`
- Rule: learning "store rollback via a trigger: fail its last statement".
- Evidence: the failure is a decode error on the last write, so rows written earlier are proven rolled back. The `UPDATE sync_replica` clock write and the sync_held rows aren't covered by a failure after them, and the persisted clock row isn't asserted (only `LastStamp()` in memory is).
- Fix: add a test-only `BEFORE UPDATE ON sync_replica … RAISE(ABORT)` case that asserts tasks, sync_stamps, sync_held and the sync_replica row are unchanged.

### CONS-1 [minor] `seriesActive` duplicates the local `active` closure in `checkSeries`
- Where: internal/core/series.go, the new `seriesActive` helper next to the existing `active := func(id) …` closure in `checkSeries`
- Evidence: both wrap `s.series.active(id)` and return only `ok`.
- Fix: use one of them.

No architecture findings. Dependencies stay in direction (domain imports only stdlib), Store port additions match the design, ADRs 0009/0018/0019/0022/0029/0032 are amended and 0033 is added, and the implementation-notes deviations (Merge also materialises; the flush error is swallowed) are architecturally sound.

## Learnings candidates
- Validators for untrusted stamps (HLC) should bound Wall and Counter so that "+1" arithmetic and MaxInt sentinels can't overflow or tie (PRAC-1).
- A spec iteration budget ("a few hundred histories in ~10 s") should name the race-detector mode it assumes. Under -race it is ~20× slower, and the build silently cuts the count (TEST-1).
