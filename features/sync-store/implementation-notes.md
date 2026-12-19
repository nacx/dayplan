# Implementation notes: sync-store

- [slice 0] Harness: `Stack.Store() *sqlite.Store`; `harness.Outbox(t, store)`, `AckAll(t, store)`, `GroupValue(t, w)` in `harness/helpers.go` (Outbox fails the test if ≥1000 pending: tests read small outboxes).
- [slice 0] Wiring: `sqlite.Open(ctx, path, sqlite.WithClock(clock))` in main.go, the harness (stack clock) and the e2e server (clock Set before Open, so seeds stamp at NOW, not the zero time).
- [slice 0] Stubs: domain HLC methods panic, `…GroupsV1` return nil, store `Outbox`/`AckOutbox` return an error, until slices 1–2.
- [slice 1] V1 encoders use anonymous structs of plain string/int/bool (never domain types), so adding a method to a domain type can never change the bytes; goldens in groups_test.go.
- [slice 1] HLC.Receive moves only (Wall, Counter) past the remote stamp and keeps this replica ID, so the next Tick beats the remote whatever the replica IDs.
- [slice 2] Migration Go steps: `seeds map[int]func(ctx, *sql.Tx, now time.Time) error` in store.go, run after the version's SQL in its tx with `s.clock.Now()`; `openAtVersion` runs them too.
- [slice 2] `seed0007` writes its own INSERTs (not the recorder) as well as its own reads — frozen against later schema changes of sync_stamps/sync_outbox too (ARCH-1 applied to writes).
- [slice 2] Migration tests live in `internal/store/sqlite/sync_test.go` (sync store tests), not store_test.go as the README says; AC-21 forces the failure with a pre-created `sync_outbox` table.
- [slice 2] The recorder and `Store.mu` moved to slice 3 (unused code fails lint).
- [slice 3] Deviation (minor): instead of folding the mutation in memory, Apply reads each touched entity's groups **before and after** the unchanged write SQL (`write`), in the tx, and records the differences. Same net-effect semantics as the design, exact by construction (the DB applies the mutation's own order), at one extra PK read per row.
- [slice 3] `scanTask(rows, extra...)` scans extra trailing columns (`deleted_at`). `touchedTasks` sorts IDs so stamps follow (entity, ID, group) order.
- [slice 3] AC-18's acceptance fixture links two tasks, so it goes green in slice 4 (tracker updated).
- [slice 4] `touched(m)` returns `entityRef`s (entity, id, groups reader) for tasks, links, series, reminders in that order, sorted by ID; Apply diffs them generically. `deletePairLink` is gone; `pairIs` is the pair WHERE clause.
- [slice 4] Link upsert: UPDATE the pair's row (from, to, kind, present=1), INSERT only when no row exists. Reminder/series removes set present=0 and keep their last values.
- [slice 5] Apply cost (BenchmarkApplyEdit / Cascade, 500 tasks, M-series Mac): edit 72 → ~152 µs/op, 11-task delete/restore 257 → ~860 µs/op (before = same bench on origin/mobile). Well inside the 1 ms edit target and tenet 9's 16 ms.
- [build] Real-database check (spec success metric): a `.backup` copy of the author's DB (v6, 71 tasks incl. 15 deleted, 2 links, 1 series) opened with this build → v7, one replica, 573 outbox entries (71×8 + 2 + 3), and tasks/links/reminders/series rows byte-identical (sha of ordered dumps). The copy was deleted afterwards; the real DB was only read.
