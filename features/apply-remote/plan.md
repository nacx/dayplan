# Plan: Merge remote group writes (ApplyRemote) and normalize invariants on read
Branch: apply-remote · Target: mobile · Worktree: /Users/nacx/src/git-worktrees/dayplan-apply-remote

Green = `make check`, `make lint`, `make test` (unit + acceptance). `make test-e2e` runs at slices
0, 2 and the last slice (core write-path and schema changes), and is otherwise not needed (no UI
change). A fresh worktree needs `make ui-build` once first.
Numbers: **ADR 0033**, **migration 0008** (nothing in flight claims either; re-check at slice 0
and slice 2 with `git ls-tree` on `origin/mobile` and every local branch).
Contract stubs name unused parameters `_`. An unexported stub with no caller gets
`//nolint:unused // contract stub`, removed when it's wired.

## Slice 0 — Contracts
- ACs: none (compiles the acceptance tests)
- Goal: every type and signature from design → Interfaces & contracts, with no behaviour, and the
  `Store.Apply` signature change done mechanically everywhere.
- Files:
  - `internal/domain/groups.go`: decoder signatures (`DecodeAliveV1`, `ApplyTaskGroupV1`,
    `DecodeLinkV1`, `ApplySeriesGroupV1`, `DecodePresentV1`, `DecodeReminderV1`, `KnownGroup`),
    `MaxGroupValue` and `ErrInvalidGroup`. Stubs return `ErrInvalidGroup`.
  - `internal/domain/normalize.go`: `IgnoredParents` and `AbsentLinks` stubs, returning empty maps.
  - `internal/domain/sync.go`: a `TickAbove` stub (returns `Tick`). `Receive`'s signature changes
    in slice 1.
  - `internal/core/core.go`: `GroupKey`, `Stamps`, `Merged`, and the port's `Apply` returning
    `(Stamps, error)`, `LoadStamps` and `Merge`.
  - `internal/core/remote.go`: `EntityRef`, `RemoteBatch`, `RemoteResult`, `SyncClient`, and an
    `ApplyRemote` stub returning an error wrapping `errors.ErrUnsupported`.
  - Implementers:
    - `internal/store/sqlite/store.go`: `Apply` returns `nil` stamps for now.
    - `internal/store/sqlite/merge.go`: `Merge` and `LoadStamps` stubs, `Registers` and
      `LastStamp`.
    - `internal/core/planner_test.go` memStore, failingStore, `insertLog`
      (`series_test.go:794`), `connectapi/bench_test.go` nopStore, `test/e2e/server/server.go`
      faultStore.
  - `Apply` callers: `sqlite/*_test.go` (incl. `bench_test.go`),
    `test/acceptance/occurrence-ids/upgrade_test.go` and core `apply`.
  - `test/acceptance/harness`: `Stack.Planner()` (a `planner` field set in `open`, kept across
    `Restart`), `Replica`/`NewReplica`, `Exchange`, `Registers`.
  - `test/acceptance/apply-remote/{README.md,doc.go}`: the AC list (AC-1..AC-29, where each is
    tested).
  - `docs/adr/0033-remote-merge-and-effective-state.md` (accepted, from design → Proposed ADRs),
    plus "amended by 0033" on the status lines of 0009, 0018, 0019, 0022, 0029 and 0032. Body text
    of the amended ADRs changes in the slices that change each mechanism.
- Done when: green, plus `make test-e2e`. The new acceptance tests compile and fail.

## Slice E1 — Extract domain value validation
- ACs: none (no behaviour change)
- Goal: `domain.CheckTask(Task) error` and an exported `domain.ValidRank`, plus the link kind
  inverse map in domain, next to `linkKindV1`.
- Existing call sites migrated:
  - `core.validTitle`, `validStatusNote` and the notes check (`planner.go:292`) call the domain
    pieces. They still trim the input first.
  - `sqlite.scanTask`/`scanSeries` range checks use `domain.Phase.Valid`/`Priority.Valid`/
    `Rule.Valid` (range checks only, no `CheckTask` at load).
  - `sqlite.linkKinds` uses the domain map.
- Unit tests: a `CheckTask` table, including `ParentID == ID`, an empty rank, a non-canonical
  title, reopen phase Done and day > `LastDay`.
- Done when: green; no existing test changes.

## Slice E2 — Extract commit/announce, putStamp, replica helpers
- ACs: none (no behaviour change)
- Goal:
  - `Service.apply` is split into `commit(m Mutation, stamps Stamps)` and
    `announce(origin, touched, rel0, removed, seriesChanged)`, with `apply` calling both.
  - `sqlite.putStamp` is extracted from `recorder.record`.
  - `occurrence-ids/helpers_test.go` moves to `harness.NewReplica`/`Replica`, and its local
    replica helpers are deleted.
- Done when: green; no existing test changes except the occurrence-ids helper imports.
- Depends on: 0

## Slice 1 — Clock cap and per-group floor
- ACs: AC-12, AC-13 (clock parts, unit level; acceptance in slice 4)
- Goal:
  - `HLC.Receive(remote, now) HLC` caps the clock at (now+`MaxSkew`, 0) and returns no stamp.
  - `TickAbove` is implemented, and the clock adopts its stamp only up to the cap.
  - `recorder.record` reads `stampOf` (new, `sync.go`) and stamps with `TickAbove`.
  - `Store.Apply` returns the recorded `Stamps`.
  - `write` uses the store clock for `deleted_at` (not `time.Now()`).
  - ADR 0029 and 0032 clock sentences are rewritten.
- Unit tests:
  - `domain/sync_test.go`: replace `TestHLCReceiveClampsFarFuture` and update the other
    `TestHLCReceive*` tests.
  - `TickAbove` table: below, equal and above floor; spent counter; floor beyond the cap.
  - Store: a local write to a group whose stored stamp is far ahead gets a stamp above it, and
    `Apply` returns it.
- Done when: green.
- Depends on: 0

## Slice 2 — Migration 0008
- ACs: none directly (enables AC-7, AC-17, AC-20)
- Goal: `0008_sync_merge.sql` rebuilds `tasks`, `task_links` and `reminders` without
  `REFERENCES`, using explicit column lists and keeping every CHECK, DEFAULT and STRICT. It
  recreates `tasks_live_day`, `task_links_pair` and `task_links_no_self`, and creates `sync_held`.
- Unit tests (`store_test.go`/`sync_test.go`):
  - `openAtVersion(t, path, 7)`, seeded with tasks (incl. deleted and subtasks), links, reminders,
    series and outbox, then open: every row and column is preserved, the indexes and trigger exist
    (`sqlite_master`), and `PRAGMA foreign_key_list` is empty.
  - A self-link is still refused.
- Done when: green, plus `make test-e2e`.
- Depends on: 0

## Slice 3 — Group decoders
- ACs: AC-16 (domain part)
- Goal: the V1 decoders, with the encoder structs lifted into named unexported types (same tags
  and order, goldens untouched). Decoding is strict (`DisallowUnknownFields`, re-encode equals
  input), runs `CheckTask` on a zero task carrying the ID, and uses `KnownGroup`.
- Unit tests:
  - round trip of every group over the golden values;
  - a malformed-value table: unknown field, non-canonical key order or spacing, bad day, empty
    rank, title over the limit, self-parent, link prereq not an end, unknown kind;
  - fuzz-free: table only.
- Done when: green.
- Depends on: E1

## Slice 4 — Merge known groups into materialised entities, ApplyRemote end to end
- ACs: AC-1, AC-2, AC-3, AC-4, AC-6, AC-8, AC-9, AC-10, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-28
- Goal:
  - **Store side.** `Store.Merge` merges per write: `stampOf`, compare, `putStamp`, then a row
    upsert per entity kind via merge.go statements reusing `taskArgs`/`linkKindColumn`.
    - A winning `alive` writes `created_at`/`deleted_at`. A task arriving complete in one batch
      is inserted.
    - The clock receives every stamp, capped, and `saveClock` stores it.
    - `Merged` carries the mutation, the deleted tasks, the stamps (including the
      position/link-stamp rule) and the counts.
    - `LoadStamps` is implemented, and `Registers` reads from the rows.
  - **Core side.** `checkWrite`, then `ApplyRemote`: lock, `rel0`, `Merge`, `commit`,
    `kickReminders`, then `announce` with the publish-only-if-visible rule and `SyncClient(Source)`.
    It returns the counts. There is no normalization yet (slice 6).
  - **memStore** keeps `Merge` → `ErrUnsupported`.
  - **ADR 0009** gets its second-entry sentence.
- Unit tests:
  - store: merge compare (newer, older, equal); no outbox rows; clock saved; created_at from
    alive; deleted-then-undeleted.
  - core: `checkWrite` table; reminders via `WatchReminders` with a settable clock (AC-10).
- Acceptance tests to turn green: listed under ACs. AC-5 is partly green (one batch vs several),
  and the order cases wait for slice 5.
- Done when: green.
- Depends on: 1, 2, 3, E2

## Slice 5 — Held writes and materialisation
- ACs: AC-5, AC-7, AC-17
- Goal:
  - `sync_held` paths: unknown entity, group or version > 1 is held (the row keeps its last v1);
    a known v1 group of a non-materialised entity is held.
  - Materialisation is driven by the required groups (task alive+position+title; series
    present+rule) and applies **every** held v1 row of the entity, then deletes it.
  - A local write drops the held row for its key.
  - `Registers` gives precedence to held rows, and `Restart` keeps them.
- Unit tests (store): groups before alive (notes, status, priority) end on the row; a v2 title is
  held, then a newer local v1 write replaces it; a required group at v2 leaves the task
  unmaterialised (documented limit).
- Done when: green.
- Depends on: 4

## Slice 6 — Effective state (normalize on read)
- ACs: AC-18, AC-19, AC-20, AC-21, AC-22, AC-25
- Goal:
  - `domain.IgnoredParents`/`AbsentLinks` (greedy, oldest `(stamp, ID)` first; Blocks only;
    defensive self-parent).
  - `core/effective.go` holds the cache:
    - position and link stamps fed by `New` (`LoadStamps`), `Apply`'s returned stamps and
      `Merged.Stamps`;
    - the `parents`/`absent` overrides;
    - `normalize`, returning the old effective task and relations per changed ID.
  - `s.tasks`/`subtasks`/`linkGraph` hold effective values.
  - `normalize` runs after remote writes, when overrides exist, or when a task came back.
  - `New` normalizes once.
  - ADR 0018/0019 effective-state sentences.
- Unit tests:
  - domain tables: 2-cycle, 3-cycle, second level both orders, parent dead / other day /
    missing, overlapping link cycles, stamp ties broken by ID;
  - core: a normalize fixture via memStore seeded with conflicting stored values and stamps.
- Done when: green, and `BenchmarkNormalize` (1,000 tasks, 1,000 links) < 2 ms.
- Depends on: 4

## Slice 7 — Local commands on the effective state
- ACs: AC-23, AC-24
- Goal:
  - Never-blame per instance, before = in-memory effective state:
    - `checkChild`'s done-parent branch, keyed by (parent, child);
    - `checkSeries`' member-is-subtask rule, keyed by task, and its open-pointer rules, keyed by
      series.
  - The flush in `apply`:
    - It runs for structural steps while overrides exist: greedy over stored view + step (the step
      taken as newest). If any of the step's own writes would lose, every current override is
      appended to the `Mutation` only, and the step's own entities win.
    - A post-commit check runs a follow-up `Store.Apply` if a far-future stamp still out-ranks
      the step.
  - ADR 0019/0022 never-blame sentences.
- Unit tests (core):
  - AC-23 cases including the two new ones (move a done parent to another day passes; nest under
    a different done parent fails);
  - the ARCH-1 scenarios (nest A under C with B→A ignored; relink with an absent C→A): the step's
    writes are effective, and history holds no flush entry;
  - undo after a flush doesn't touch flushed tasks.
- Done when: green, plus `BenchmarkApply*` within 10% of slice 6.
- Depends on: 6

## Slice 8 — Generation revive on a link cycle
- ACs: AC-26
- Goal: a final pass at the end of `generate`. For revived tasks (in pair order), each stored link
  not in `st.linksAfter` is added to a working graph, or written `present = false` when it closes a
  Blocks cycle. ADR 0018 gets the sentence that undo of a delete still fails on a cycle.
- Unit tests (`series_test.go`): the occurrence-ids PRAC-1 scenario; a cycle only through a copied
  link; undo of the completion.
- Done when: green.
- Depends on: 6

## Slice 9 — Convergence property test
- ACs: AC-27, AC-5
- Goal: `test/acceptance/apply-remote/convergence_test.go`.
  - **Setup:** 2–3 `harness.Replica`s, each with its own settable clock (skewed, including a
    far-future case).
  - **History:** random `core.Planner` commands from a seeded `math/rand/v2` PCG: add, rename, edit
    notes, move day, reorder, nest/unnest, link/unlink, complete/reopen (incl. recurring
    occurrences and the same occurrence on two replicas), delete, undo/redo, set/clear reminder,
    set/stop recurrence.
  - **Exchange:** outboxes exchanged in random partitions, orders and duplicates until quiescent.
  - **Assertions:**
    - identical `Registers` on every replica;
    - identical effective state (snapshot without `updated_at`);
    - the invariants hold;
    - after each local command, its own parent and link writes are effective.
  - **Knobs:** `DAYPLAN_PROP_N` and `DAYPLAN_PROP_SEED`. On failure, print the seed and history.
    The default N is set from a measurement so the test runs in ≤ 10 s under `make test` (`-race`).
  - **Benchmark:** `BenchmarkApplyRemote` (a 100-write batch).
- Done when: green. Any bug the property test finds is fixed in this slice (or split out if large).
- Depends on: 5, 7, 8

## Slice 10 — Docs and final checks
- ACs: AC-29
- Goal:
  - `docs/architecture.md`: ApplyRemote, the effective state, `sync_held`, no foreign keys.
  - The ADR 0033 text matches what was built (including the ARCH-12/19 mixed-version note).
  - `docs/design.md` only if anything user-visible changed (nothing expected).
- Done when: `make check`, `make lint`, `make test` and `make test-e2e` all pass.
- Depends on: 9

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1, AC-2, AC-3, AC-4, AC-6, AC-8, AC-9, AC-10, AC-11, AC-12, AC-13, AC-14, AC-15, AC-16, AC-28 | 4 (3ef816f) |
| AC-5, AC-7, AC-17 | 4 (merge implemented holding/materialisation); slice 5 added the local-write unhold and store tests |
| AC-22 | already green (reads sort by (day, rank, ID)) |
| AC-18, AC-19, AC-20, AC-21, AC-24, AC-25, AC-27 (default N) | 6 (4811c5c) |
| AC-23 | 7 (4ae7313) |
| AC-26 | 8 (475ead0) |
| AC-27 (tuned, 1,000 seeds stress) | 9 (ab6753f) |
| AC-29 | every slice; final toolchain at 89dabac (check, lint, test, e2e 401 passed) |
