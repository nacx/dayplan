# Plan: Sync-capable store (replica clock, group stamps, outbox, tombstones)
Branch: sync-store · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-sync-store

Green for every slice = `make check`, `make lint`, `make test` (unit + acceptance; acceptance tests of
not-yet-built ACs may fail but must compile, tracked below). `make test-e2e` runs in slices 2, 4 and 5
(the slices that change what the running app stores). A fresh worktree runs `make ui-build` once first.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type and signature from design.md "Interfaces & contracts" compiles; no behaviour.
- Files:
  - create `internal/domain/sync.go`: `Stamp` (+ `Compare`), `MaxSkew`, `HLC` (`NewHLC`, `Last`, `Tick`, `Receive`: stubs that panic "not implemented"), `Entity`/`Group` constants, `PairID`.
  - create `internal/domain/groups.go`: `TaskGroupsV1`, `LinkGroupsV1`, `SeriesGroupsV1`, `ReminderGroupsV1` (stubs returning nil), `GroupSchemaV1`, the value schema table as doc comment.
  - modify `internal/core/core.go`: `GroupWrite`; `Store.Outbox`, `Store.AckOutbox`; the doc updates listed in design (Store type doc, Load*, *Remove = tombstones, one serialised writer).
  - modify `internal/store/sqlite/store.go`: `Option`, `WithClock`, `Open(ctx, path, opts...)`, `Outbox`/`AckOutbox` returning a "not implemented" error.
  - modify doubles: `memStore` (`internal/core/planner_test.go`), `nopStore` (`internal/adapter/connectapi/bench_test.go`): no-op methods.
  - modify wiring: `main.go`, `test/e2e/server/server.go`, `test/acceptance/harness/harness.go` pass `sqlite.WithClock(clock)`; `Stack.Store() *sqlite.Store`.
  - modify `test/acceptance/harness/helpers.go`: `Outbox(t, s core.Store) []core.GroupWrite`, `AckAll(t, s)`, `GroupValue(t, w) map[string]any`.
  - create `docs/adr/0032-sync-store-records.md`; ADR 0029 status line "refined by 0032".
- Done when: `make check`, `make lint`, `make test` pass (no behaviour changed).

## Slice 1 — Domain clock and group codec
- ACs: AC-23, AC-24
- Files: `internal/domain/sync.go`, `groups.go`, `sync_test.go`, `groups_test.go`.
- Reuse: `domain.Pair`/`PairOf`, `Day.String`.
- Unit tests to add: HLC table tests (tick monotonic, wall backwards, counter reset, receive past remote, clamp > 24 h, exactly 24 h not clamped); `Stamp.Compare`; `PairID` orientation-independent; golden bytes for every group's V1 value (incl. `alive` with `created_at`, zero `completed_at`, empty parent/series) and byte inequality on each field change.
- Acceptance tests to turn green: none (unit-level ACs).
- Done when: green.
- Depends on: 0

## Slice 2 — Schema, replica and migration seed
- ACs: AC-20, AC-21
- Files: create `internal/store/sqlite/migrations/0007_sync.sql`, `internal/store/sqlite/seed0007.go`, `internal/store/sqlite/sync.go` (replica load, `recorder` writes used by the seed); modify `store.go` (`migrate` runs `seeds`, `Store.hlc`/`mu` loaded at Open, `Load*` filter `present = 1`), `store_test.go` (`openAtVersion` runs seeds; migration tests).
- Reuse: `inTx`, `openAtVersion`, `openTemp`, frozen `domain.…GroupsV1`.
- Unit tests to add: AC-20 over a v6 DB (live + soft-deleted tasks, links, series, reminder): same `Load*` results, one outbox row per group (soft-deleted as `alive=false`), one replica; reopen adds nothing, same replica. AC-21: pre-create `sync_outbox` at v6 → Open fails, `user_version = 6`, data intact; drop it → Open succeeds. A new empty DB gets a replica and an empty outbox. `Outbox`/`AckOutbox` implemented here (reads the seeded rows): limit ≤ 0 → `ErrInvalid`.
- Acceptance tests to turn green: none (AC-20/21 are store integration tests).
- Done when: green incl. `make test-e2e`.
- Depends on: 1

## Slice 3 — Recording task writes
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-15, AC-16, AC-17, AC-18, AC-19
- Files: `internal/store/sqlite/store.go` (`Apply`: net fold per kind, old task row read with `deleted_at`, record changed task groups, persist clock, adopt after commit), `sync.go` (recorder: tick, `sync_stamps` upsert, `INSERT OR REPLACE sync_outbox`, `sync_replica` update), `store_test.go`.
- Reuse: `scanTask`, `taskArgs`, `inTx`, `isPrimaryKeyViolation`.
- Unit tests to add: insert records all groups with distinct increasing stamps; no-op upsert records nothing; remove-then-upsert unchanged records nothing; soft-delete → alive=false, upsert of deleted → alive=true; Insert conflict rolls back (no outbox, `hlc` unchanged); clock persists across reopen with a clock set earlier; ack semantics (replace after read survives).
- Acceptance tests to turn green: AC-1, 2, 3, 4, 5, 6, 7, 8, 15, 16, 17, 18, 19.
- Done when: green.
- Depends on: 2

## Slice 4 — Tombstones and side entities
- ACs: AC-9, AC-10, AC-11, AC-12, AC-13, AC-14
- Files: `internal/store/sqlite/store.go` (links: in-place pair update with `present`, remove → `present=0`; reminders and series: upsert sets `present=1`, remove → `present=0` keeping values; old-row reads; record their groups), `store_test.go`.
- Reuse: `linkKindColumn`, `domain.PairID`, `scanSeries`, the recorder.
- Unit tests to add: relink of a tombstoned pair in the opposite orientation updates the row (AC-11's reversed case); remove of an absent or already tombstoned link/reminder/series records nothing; remove-then-upsert in one mutation ends as one entry; existing `TestLinkUpsertReplacesPair`, `TestSeriesUpsertReplacesAndRemove`, reminder tests stay green.
- Acceptance tests to turn green: AC-9, 10, 11, 12, 13, 14.
- Done when: green incl. `make test-e2e`.
- Depends on: 3

## Slice 5 — Write cost and docs
- ACs: AC-22, AC-25
- Files: create `internal/store/sqlite/bench_test.go` (`BenchmarkApplyEdit`, `BenchmarkApplyCascade`; numbers before (on `mobile`'s store) and after in the slice report); modify `docs/architecture.md` (store section: stamps, outbox, tombstones, seeds), `test/acceptance/sync-store/README.md` final check.
- Done when: `make check`, `make lint`, `make test`, `make test-e2e`, `make breaking` (BREAKING_BASE=origin/mobile, no proto change) and `make bench` pass; `BenchmarkApplyEdit` < 1 ms/op.
- Depends on: 4

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 3 |
| AC-2 – AC-8 | 3 |
| AC-9 – AC-14 | 4 |
| AC-18 | 4 (its fixture links tasks; store-level part green in 3) |
| AC-15 – AC-17, AC-19 | 3 |
| AC-20, AC-21 | 2 (store integration) |
| AC-22 | every slice (existing suites); confirmed in 5 |
| AC-23, AC-24 | 1 (domain unit) |
| AC-25 | 5 |

Existing tests a change may break: `store_test.go` migration tests (`openAtVersion` now runs seeds:
slice 2); link/series/reminder round-trip tests (slice 4); every `core.Store` double (slice 0).
