## Reviewer: combined
## Scope checked
- Read `context.md`, the full `diff.patch` (24 files), `spec.md` (I did the spec pass before reading `design.md`), then `design.md`, `settled.md`, `implementation-notes.md` and `checks.md`. `make lint`, `make test` and e2e are all exit 0 at e40ef31.
- Code read beyond the diff:
  - `internal/core/planner.go` `apply` (lines 974-1045)
  - `internal/core/links.go` `checkCycles` (lines 286-365)
  - `internal/core/tree.go` `checkTree`/`checkChild`
  - `internal/store/sqlite/store.go` Insert/Upsert SQL (lines 317-343: the upsert keeps `created_at` and sets `deleted_at = NULL`)
  - `docs/adr/0014`
- Searches: every write to `s.tasks` (only `put`/`remove` in `tree.go`, so the `deleted` index can't drift), every `core.Store` implementation (sqlite, memStore, nopStore; all implement `LoadDeleted`), and any existing UUID/SHA-1/hex helper in `internal/domain` (none, so no duplicate).
- Specialists this round: security, ux. SHA-1 is used only as the UUIDv5 hash and the feature has no user-facing output; I left both to them.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `series.go` generate uses `domain.OccurrenceID(ser.ID, t.ID)` / `SubtaskOccurrenceID(next.ID, c.ID)`; `replicas_test.go` TestAC1 (two SQLite stacks) |
| AC-2 | met | SetPhase Done shares `complete` → `generate`; TestAC2 |
| AC-3 | met | DeleteTask → `generate`; TestAC3 |
| AC-4 | met | `uuidV5` sets the version-5 and variant bits and writes lower-case hex; TestAC4 checks the response and the change event; domain `TestOccurrenceIDShape` |
| AC-5 | met | TestAC5; `TestUndoRedoChecksSeries` chains `next2 = OccurrenceID(series, next1)` |
| AC-6 | met | the series is in the seed; TestAC6 asserts `occurrenceID(r2, idX)` and that S is unchanged |
| AC-7 | met | `Service.generated` takes `CreatedAt` from `s.deleted` and marks `st.revive`; `apply` upserts; TestAC7 (complete and delete), core `TestGenerateRevivesAfterUndo` (index survives a restart; a copy with no template counterpart stays deleted) |
| AC-8 | met | before is still nil, so undo removes and redo upserts; TestAC8 checks the removed/upserted IDs and the open pointer |
| AC-9 | met | `occurrenceID` falls back to `newID` on a live clash; TestAC9 (via AddTask.task_id), core TestGenerateFallsBackOnLiveClash/occurrence |
| AC-10 | met | per-ID fallback; TestAC10, core subtest "subtask" |
| AC-11 | met | `upgrade_test.go` writes the legacy state to the store, restarts, completes O; derived successor, existing IDs kept |
| AC-12 | met | ADR 0029 and 0022 state the namespace, both seed layouts, revive, fallback and "frozen"; golden values in `internal/domain/occurrence_test.go` (computed with Python uuid5), the acceptance `golden_test.go`, and a google/uuid cross-check in core |

No blocking or major findings.

### PRAC-1 [minor] A revived occurrence's stored Blocks links can make generation fail with a cycle error
- **Where:** `internal/core/series.go` `generated` (revive path), together with `internal/core/links.go` `checkCycles` (lines 356-364, which checks the links of tasks the step brings back).
- **Rule:** spec Goals: "Generation stays a single command that always succeeds as it does today, including when the derived ID was used before."
- **Evidence:** A revived S is a task the step brings back (before nil, after set). So `checkCycles` treats every Blocks link still stored on S as becoming live again.
  - Failure scenario (needs two clients): c1 completes X, creating S. c2 links "S blocks Y" and later "Y blocks Z", and Z blocks X. c1 undoes the completion: S is soft-deleted and its link is kept but hidden. c1 completes or skips X again. generate copies "Z blocks S" and revives "S blocks Y", which closes the cycle S→Y→Z→S. `apply` returns ErrPrecondition and the completion fails.
  - The design's Risks section accepts that revived links come back, but not that the command can fail.
  - It needs a second client writing to S between generation and undo, plus a specific link graph, so it is rare today. Sync (feature 3) makes a second writer normal.
- **Fix:** defer to feature 3 (ADR 0029 normalization owns cross-device effects of revived rows). Alternatively, in `generate` drop or replace stored Blocks links of a revived task that would close a cycle. If deferred, add a line to the design's Risks / ADR 0029 that a revive can bring back a link that blocks generation.

## Learnings candidates
- When a feature brings soft-deleted rows back under the same ID ("revive"), list every invariant check that treats "brought back" rows specially (`checkCycles`, `checkTree`, reminders) and decide, for each, whether the revive may fail the command. Hidden links and reminders kept for undo come back with the row.
