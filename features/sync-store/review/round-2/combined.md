## Reviewer: combined
## Scope checked
- Round-2 range aa628b7..585774a, a single commit ("fix(sync-store): review round 1"). It touches `docs/adr/0032-sync-store-records.md`, `internal/domain/sync.go`, `internal/domain/sync_test.go` and `internal/store/sqlite/sync_test.go`.
- Checked each round-1 deferred item: PRAC-1/SEC-1 (HLC counter wrap), ARCH-1 (stale ADR 0032 text) and TEST-1 (failure after recording).
- Read `HLC.Tick` and `HLC.Receive` in full, `Store.Apply` (internal/store/sqlite/store.go:250-287) and `recorder.saveClock` (sync.go:99).
- Commands I ran:
  - `go test ./internal/domain/ ./internal/store/sqlite/ -run 'TestHLC|TestApplyFailureAfterRecording' -count=1`: both packages ok.
  - Grepped the ADRs, architecture.md and implementation-notes.md for leftover "fold" or "once more" wording and for the benchmark figures.
- checks.md is green at 585774a (check, lint, test). e2e, breaking and bench ran at aa628b7, which is reasonable because this diff touches only the HLC overflow branch, tests and ADR text.
- I left security in depth to the specialist.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1..AC-17, AC-19..AC-22, AC-25 | met (unchanged since round 1) | This round has no write-path, UI or proto change. Round 1 traced each of these ACs and found them met. |
| AC-18 Failed writes leave no trace | met, now proven at store level | `TestApplyFailureAfterRecording`: a trigger aborts `UPDATE sync_replica`, the statement `saveClock` issues as Apply's last step. The test asserts four things: the outbox is empty, `s.hlc` is unchanged, the title is unchanged and no new stamps were written. It reaches the mechanism: if `s.hlc = rec.clock` ran before the error check, the clock assertion would fail. |
| AC-23 Receive advances past remote | met, edge now covered | When `Last.Counter == MaxUint32`, `Tick` sets the wall to `last.Wall+1` and the counter to 0, so the stamp still moves forward. `TestHLCReceiveSpentCounter` would fail if that branch were removed: the counter would wrap to 0 at the same wall, which sorts before the remote stamp. |
| AC-24 Far-future clamp | met | Unchanged. |

Earlier items:
- **PRAC-1/SEC-1:** resolved as the round-1 verdict asked. Overflow carries into Wall, and unit tests cover the MaxUint32 edge, including a second Tick after the carry. `Receive` still adopts `remote.Counter` as is, which is now safe because `Tick` handles a spent counter.
- **ARCH-1:** resolved. ADR 0032 now describes the before/after reads. The cost line ("edit about 2×, 11-task cascade about 3×") matches the figures in implementation-notes.md (72 → ~152 µs, 257 → ~860 µs). No "fold" or "once more" wording is left.
- **TEST-1:** resolved by the new store test.

No new blocking, major or minor findings. The only blemish is cosmetic: one rewrapped ADR line runs past the file's usual width. It doesn't affect the rendered Markdown, so I haven't raised it.

## Learnings candidates
- A store-level failure test can inject a fault at the transaction's last statement with a SQLite `BEFORE UPDATE ... RAISE(ABORT)` trigger, here on `sync_replica`. That tests rollback of everything written before it without a fake database. Check first that the target statement really is an UPDATE: an `INSERT OR REPLACE` does not fire UPDATE triggers.
