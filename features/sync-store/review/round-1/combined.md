## Reviewer: combined
## Scope checked
I reviewed the full feature range 186dc01..aa628b7 (30 files). I read context.md, spec.md (the AC table was written before I opened design.md), design.md (components, contracts, data model, risks, ADR), settled.md, implementation-notes.md and checks.md. Code read in full: `internal/domain/{sync,groups}.go`, `internal/store/sqlite/{sync,seed0007,store}.go`, `migrations/0007_sync.sql`, the `core.Store` and `GroupWrite` docs, `main.go`, the e2e server, the harness, the sqlite migration and failure tests, and the acceptance README. I also read `docs/adr/0032`, the `docs/architecture.md` diff and the earlier migrations (0001, 0002, 0004, 0005: the pair unique index and the PKs).

Commands run:
- `go test -race -count=1 ./internal/domain/ ./internal/store/sqlite/ ./test/acceptance/sync-store/` passed.
- `git log` / `git diff c919baf..HEAD -- test/acceptance/` shows the acceptance tests were not weakened after they were written. Only the README changed (test locations).
- A grep of every read of `task_links`, `reminders` and `series` found no unfiltered read outside the seed and the recorder.

Security and UX are left to the specialists. Nothing in the diff reaches a user: no proto, UI or log changes.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `seed0007.go:41` creates the replica (`uuid.NewString`) once, at migration; `sync.go:34` loads it on every Open. `TestNewDatabaseReplica` and `TestAC1` cover it. |
| AC-2 | met | `store.go` Apply: `before` is nil for an Insert, so `recorder.changed` (`sync.go:61`) records all 8 groups, and every `Tick` is distinct. |
| AC-3 | met | `sync.go:63` compares the canonical bytes of each group; only `title` differs. |
| AC-4 | met | Equal bytes are skipped. `updated_at` is not in any group (`groups.go`). |
| AC-5 | met | Undo and redo are whole-task Upserts, diffed against the stored row. |
| AC-6 | met | Each ID in `m.Remove` is its own `entityRef` (`sync.go:178`). A soft delete flips `alive` to false, and an Upsert sets `deleted_at = NULL`, so `alive` returns to true. |
| AC-7 | met | The `position` group holds day, parent, rank and postpone count (`groups.go`). |
| AC-8 | met | The `status` group holds phase, `completed_at`, `completed_with_parent`, reopen and note. |
| AC-9 | met | `write` sets `present = 0`; `LoadLinks` filters `present = 1` (`store.go:167`). |
| AC-10 | met | A relink updates the pair's row in place (from, to, kind, `present = 1`); the value carries `prereq`. |
| AC-11 | met | The entity ID is `domain.PairID(Lo/Hi)`; the outbox key `(entity, entity_id, grp)` is UNIQUE. |
| AC-12 | met | A stop sets series `present = 0` and `LoadSeries` filters it. Undo is a SeriesUpsert with `present = 1`. |
| AC-13 | met | A generated successor is inserted (all groups); the old occurrence's `status` and the series' `open` are diffed. |
| AC-14 | met | A consumed or cleared reminder becomes `present = 0`; a set or snooze upserts `present = 1`; `LoadReminders` filters (`store.go:190`). |
| AC-15 | met | `INSERT OR REPLACE` with AUTOINCREMENT gives one pending entry per group, with a new higher `seq` (`sync.go:85`). |
| AC-16 | met | AUTOINCREMENT never reuses a `seq`, and `DELETE … seq <= ?` leaves the replacement (`sync.go:143`). |
| AC-17 | met | `ORDER BY seq LIMIT ?`; a limit ≤ 0 returns ErrInvalid (`sync.go:107`). |
| AC-18 | met | Recording runs inside `inTx`, and `s.hlc` is adopted only on a nil error (`store.go` Apply). Rule rejections in the core never reach Apply. |
| AC-19 | met | `saveClock` persists the last stamp in the same transaction; `Tick` uses `max(now, last)` (`sync.go` in domain). |
| AC-20 | met | `seed0007` covers tasks, including soft-deleted ones as `alive = false`, plus links, series and reminders. `TestMigrationSeedsOutbox` checks values and reopening. |
| AC-21 | met | The SQL and the seed run in one tx before `user_version` (`store.go` migrate). `TestMigrationIsAllOrNothing` covers the failure and the retry. |
| AC-22 | met | checks.md: `make test` and e2e (401) pass, `make breaking` reports no proto change. Existing acceptance tests are untouched apart from additive harness hooks. |
| AC-23 | met | `HLC.Receive` moves (Wall, Counter) past the remote stamp; the next Tick is greater. |
| AC-24 | met | Clamps when `remote.Wall > now + 24h`, and returns the clamped stamp. |
| AC-25 | met | checks.md: `make bench` exits 0. New store benchmarks: edit about 155 µs/op (design target under 1 ms), cascade about 860 µs/op. |

Edge cases:
- Acking past the highest pending `seq` and acking twice: met; `AckOutbox` clamps above MaxInt64 and the DELETE is a no-op when nothing matches.
- Remove of an absent link, reminder or series: met; the `after == nil` skip writes nothing.
- Remove followed by re-add in one mutation: met; `write` keeps the remove-then-upsert order and the net diff records it.
- Scope: no non-goal is implemented and nothing is user-visible.

No blocking or major findings. The design deviation (reading each entity before and after the write instead of folding the mutation in memory) is recorded in implementation-notes.md. It does not change behaviour and makes the diff exact.

### PRAC-1 [minor] An HLC counter overflow lets a Tick go backwards
- Where: `internal/domain/sync.go` `Tick`: `next.Counter = c.last.Counter+1`
- Rule: spec "Replica and clock": every local stamp is strictly greater than every stamp issued or received.
- Evidence: `Counter` is a `uint32`. If `Receive` adopts a remote stamp with `Counter = MaxUint32` (sent by a buggy or hostile peer once feature 3 calls `Receive`), the next Tick in the same millisecond wraps to `Counter = 0`. That stamp is lower than the received one, so the local write loses LWW to a stamp it should beat. There is no production caller of `Receive` yet, and local ticks cannot reach the limit in practice.
- Fix: on overflow, carry into Wall (`Wall+1, Counter 0`), or clamp the counter in `Receive`. Add a unit case.

### ARCH-1 [minor] ADR 0032 describes the fold-in-memory mechanism, which the build replaced
- Where: `docs/adr/0032-sync-store-records.md`, Decision bullet 1 ("folds the mutation into one final state per entity, reads each entity's stored row") and Consequences ("Every write reads each written row once more").
- Rule: the committed ADR should describe the shipped mechanism. `docs/architecture.md` already describes it correctly ("reads every entity it touches before and after writing").
- Evidence: Apply reads each touched entity twice, before and after `write` (`internal/store/sqlite/store.go` Apply). implementation-notes.md, slice 3, records this deviation.
- Fix: reword the two ADR sentences to say "reads each touched entity before and after writing it, in the transaction" and "two extra PK reads per touched entity".

### TEST-1 [minor] The store failure test never reaches the path where recording has already happened
- Where: `internal/store/sqlite/sync_test.go` `TestApplyFailureRecordsNothing`
- Rule: checklist §3, strength. AC-18 says a rolled-back write changes no stamp.
- Evidence: the forced failure (an Insert conflict) happens in `write`, before any `record` call. The rollback of stamps and outbox rows, and the "clock not adopted" guard after `rec.clock` has moved, are therefore only reached by the e2e fault specs. The code is correct by inspection: `s.hlc = rec.clock` runs only on a nil error.
- Fix (optional): add a case that fails after recording, such as a cancelled context or a trigger on `sync_replica`, and assert that `s.hlc` and `sync_stamps` are unchanged.

## Learnings candidates
- When a build deviation changes the mechanism an ADR states (here, in-memory fold changed to before/after reads), the slice that makes the deviation also updates the committed ADR text, not only architecture.md and the notes.

(Specialists this round: security, ux. The verdict follows once I have their reports.)
