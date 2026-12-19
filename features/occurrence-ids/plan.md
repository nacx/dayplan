# Plan: Deterministic IDs for generated recurring occurrences
Branch: occurrence-ids · Worktree: /Users/nacx/src/git-worktrees/dayplan-occurrence-ids · Target: mobile

Green = `make lint` and `make test` (unit + acceptance). `make test-e2e` runs once before review: no UI
or API change is expected, so it should be unaffected.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: the exported contracts compile, with no behavior yet.
- Files:
  - create `internal/domain/occurrence.go`: `OccurrenceID(series, occurrence ID) ID` and
    `SubtaskOccurrenceID(successor, template ID) ID` with their frozen doc comments. They are stubs
    returning `""` (marked TODO for slice 1).
  - modify `internal/core/core.go`: add `Store.LoadDeleted(ctx) (map[domain.ID]time.Time, error)` with
    its doc.
  - modify `internal/store/sqlite/store.go` (`LoadDeleted` stub returning an empty map),
    `internal/core/planner_test.go` (`memStore.LoadDeleted`) and
    `internal/adapter/connectapi/bench_test.go` (`nopStore.LoadDeleted`).
- Done when: `make lint` and `make test` pass. Nothing calls the new functions yet.

## Slice 1 — Derived IDs in generation, with the live-clash fallback
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-9, AC-10, AC-11
- Files:
  - `internal/domain/occurrence.go`: the real UUIDv5 (`crypto/sha1`), with the unexported
    `occurrenceNamespace` = 1a98b967-57f6-4df1-b6b2-bd93aab4e351, the `occurrence/` and `subtask/` name
    prefixes, and the version 5 / RFC variant bits, in canonical lower-case form.
  - `internal/domain/occurrence_test.go`: golden values for fixed inputs (computed once with
    `uuid.NewSHA1`), the version and variant bits, and the two derivations differing for the same strings.
  - `internal/core/series.go`: `Service.occurrenceID(derived) (ID, bool, time.Time)`. In this slice it
    returns `derived`, or `s.newID()` when `s.tasks` holds `derived` live; revive is always false.
    `generate` uses it for the successor (`domain.OccurrenceID(ser.ID, t.ID)`) and for each subtask copy
    (`domain.SubtaskOccurrenceID(next.ID, c.ID)`).
  - `internal/core/series_test.go`: a cross-check that `domain.OccurrenceID` equals
    `uuid.NewSHA1(ns, name)` (the core may import google/uuid). Also: the successor and copies get
    derived IDs; a live clash falls back to `newID` for the successor and per subtask. Existing tests
    that override `s.newID` to predict generated IDs are updated to expect the derived IDs.
- Reuse: `domain.Task.Occurrence`, `Service.newID`, `s.tasks`.
- Acceptance tests to turn green: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-9, AC-10, AC-11.
- Done when: `make lint` and `make test` pass, and only AC-7, AC-8 and AC-12 are expected-failing.
- Depends on: 0

## Slice 2 — Revive a soft-deleted successor
- ACs: AC-7, AC-8
- Files:
  - `internal/store/sqlite/store.go`: the real `LoadDeleted`
    (`SELECT id, created_at FROM tasks WHERE deleted_at IS NOT NULL`), with a store test.
  - `internal/core/planner.go`:
    - `Service.deleted`, loaded in `New`.
    - `apply`'s record branch writes `st.revive` rows as Upsert.
    - After a successful store write, `apply` deletes the inserted or upserted IDs from `s.deleted` and
      adds removed IDs with their `before.CreatedAt`.
  - `internal/core/undo.go`: `step.revive`. `inverse()` drops it. Confirm that Complete and Delete
    steps never coalesce.
  - `internal/core/series.go`:
    - `occurrenceID` returns revive with the stored `created_at`.
    - `generate` sets `CreatedAt` and `st.revive`.
    - For copied links whose pair already has a stored link, `generate` records that link as
      `linksBefore` (ARCH-4).
  - `internal/core/planner_test.go`: `memStore` keeps soft-deleted rows (`Remove` marks them deleted,
    `Load` skips them, `Insert` conflicts with them) and implements `LoadDeleted`.
  - `internal/core/series_test.go`:
    - undo, then complete again, revives the successor (same ID, fresh content, original `created_at`);
    - a stale subtask stays deleted;
    - undo and redo of the revive step;
    - the index survives a restart (a new `Service` over the same store);
    - a stored link on a copied pair is restored by undo;
    - `AddTask` with a deleted ID is still a conflict.
- Acceptance tests to turn green: AC-7, AC-8.
- Done when: `make lint` and `make test` pass.
- Depends on: 1

## Slice 3 — Documentation
- ACs: AC-12
- Files:
  - `docs/adr/0029-sync-model.md`: amend "Generated IDs are deterministic". The seed is the series and
    the occurrence; record the namespace UUID, the name layout with its prefixes, revive with the
    original `created_at`, and the random fallback on a live clash; frozen.
  - `docs/adr/0022-recurring-series.md`: an amendment note that generated IDs are derived (ADR 0029).
  - `docs/adr/0009-in-memory-graph-write-through.md`: the deleted-task index loaded by `LoadDeleted`.
    The store still enforces uniqueness through `Insert`, and later write paths keep the index current.
  - `docs/architecture.md`: the runtime-model and ID notes, to match.
- Done when: `make lint` passes (prettier and markdown). AC-12's golden test is already green from
  slice 1.
- Depends on: 2

## Expected-failing tracker
All 12 acceptance tests green at e40ef31 (acceptance tests f954b15).

| AC | Turned green in slice |
|----|----------------------|
| AC-1 | 1 |
| AC-2 | 1 |
| AC-3 | 1 |
| AC-4 | 1 |
| AC-5 | 1 |
| AC-6 | 1 |
| AC-7 | 2 |
| AC-8 | 2 |
| AC-9 | 1 |
| AC-10 | 1 |
| AC-11 | 1 |
| AC-12 | 1 (golden test) + 3 (ADR text; ADR 0022 completed in e40ef31) |
