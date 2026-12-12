# Plan: Dependencies: blocked by (hard) and depends on (soft)
Branch: dependencies · Worktree: /Users/nacx/src/git-worktrees/dayplan-dependencies

Green = `make lint`, `make test` (unit + acceptance) and `make check` (clean tree after commit). UI slices add
`make test-e2e`; core slices that touch the write path or reads add `make bench`. A fresh worktree needs
`make ui-build` once before lint/build. Re-check the highest ADR (`docs/adr`) and migration numbers right
before writing them (scheduling also plans a `0002`).

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every type, signature and RPC from design.md › Interfaces & contracts and › API design exists and
  compiles; no behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`: `LinkTasks`, `UnlinkTasks`, `SearchLinkCandidates` (+ messages,
    `LinkKind`, `LinkRole`, `TaskLink`, `LinkCandidate`), `Task.links = 14`, `Task.blocked = 15`,
    `GetSnapshotResponse.related = 4`, doc updates (service header, Complete/Uncomplete/Delete/Undo/Redo/
    WatchChanges). `make gen`, commit generated Go/TS/OpenAPI.
  - `internal/domain/link.go`: `LinkKind`, `Link`, `Pair`, `PairOf`, `LinkRole`, `Role`, `Reaches`,
    `Blocked` declared, returning zero values until slice 1.
  - `internal/core/core.go`: `LinkTasks`, `UnlinkTasks`, `CandidateQuery`, `MaxCandidates`, `Candidate`,
    `LinkRef`, `Relations`; `Planner` gains the 3 methods; `Store.LoadLinks`; `Mutation.LinkUpsert/
    LinkRemove`; `Snapshot.Related/Relations`, `ChangeEvent.Relations`, `Result.Relations`;
    `ErrPrecondition` (identical to drag-reorder's).
  - `internal/core/planner.go`: the 3 methods return an exported `ErrNotImplemented` sentinel (removed in
    slice 4 once every method is real), which `toConnectError` maps to `Unimplemented`.
  - `internal/store/sqlite/store.go`: `LoadLinks` returning `nil, nil`. Core `memStore`, e2e `faultStore`
    and bench stores gain `LoadLinks`.
  - `internal/adapter/connectapi`: handler stubs → `CodeUnimplemented`; `toConnectError` maps
    `ErrPrecondition` → `FailedPrecondition`; `taskToProto(t, rel core.Relations)` signature change with
    every call site passing the zero value for now.
  - `docs/adr/0017-task-links.md` (number re-checked): ADR 0017 from design.md › Proposed ADRs, refines
    0011 and 0013. `docs/architecture.md:63,73,83` updated (step records link pairs; row direction
    from_id = prerequisite).
  - `test/acceptance/dependencies/README.md`: every AC (1–23), with where it is tested.
- Done when: `make gen`, `make lint`, `make test`, `make check` pass; `buf breaking` clean.

## Slice E1 — Extract shared acceptance helpers
- ACs: none (refactor)
- Goal: move add/complete/uncomplete/delete/undo/redo helpers, the paging snapshot reader and the
  baseline-skipping watch reader into `test/acceptance/harness` as exported functions taking a client.
- Existing call sites migrated: `test/acceptance/today-list/helpers_test.go` and the dock-badge private
  copies (conventions › Testing › Shared acceptance helpers).
- Done when: `make test` green with no behaviour change, `make lint`, `make check`.
- Depends on: 0

## Slice E2 — Extract TaskStore range loading
- ACs: none (refactor)
- Goal: one `#loadRange(range)` helper in `ui/src/lib/stores/tasks.svelte.ts` that pages `GetSnapshot`
  into `#base`; `start`, `cover` and `#resync` use it (they copy the paging today, `:162,:187,:259`).
  No `related` handling yet.
- Done when: existing vitest + e2e green, `make lint`, `make check`.
- Depends on: 0

## Slice 1 — Domain rules and link persistence
- ACs: none directly (unit level for AC-4/5/6)
- Files: `internal/domain/link.go` + `link_test.go` (table tests: `PairOf`, `Role` for all four roles,
  `Reaches` incl. long chains and diamonds, `Blocked` with done/undone prereqs);
  `internal/store/sqlite/migrations/0002_task_links_pair.sql` (pair unique index, self-link trigger);
  `store.go` `LoadLinks`, `Apply` link removes then upserts in the same tx; `store_test.go` round trip,
  replace on the same pair in the other direction, self-link rejected, links kept across a task soft
  delete.
- Reuse: `inTx`, `openTemp`, migrations by `user_version`.
- Done when: `make lint`, `make test`, `make check`.
- Depends on: 0

## Slice 2 — Link, unlink, undo and cycles in the core
- ACs: AC-1, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-11
- Files: `internal/core/links.go` (`linkGraph` with `set/remove/live/neighbours`, `Service.relations`,
  `checkCycles`), `undo.go` (`linkChange`, `inverse`/`mutation` over link maps), `planner.go` (`New` loads
  links; `LinkTasks`/`UnlinkTasks`; `apply` runs `checkCycles` on the virtual after-graph before
  `Store.Apply` and updates `links`; `Result.Relations` via `s.result(t)` in every command),
  `connectapi` handlers + `linkKindFromProto`, `taskToProto` fills `links`/`blocked`, responses carry
  both ends.
- Reuse: `apply`, `change`/`step`, `get`, `validClient`, canonical UUID check, `CompleteTask` no-op path,
  `ErrPrecondition`.
- Unit tests: core link/unlink/replace/no-op, cycle via link, via replace, via undo and via redo
  (step kept), undo/redo of link-replace-unlink; existing tests that build `step` maps or fake stores
  updated (list them in the commit).
- Acceptance tests to turn green: AC-1, 3, 4, 5, 6, 7, 8, 9, 11.
- Done when: `make lint`, `make test`, `make bench` (no regression), `make check`.
- Depends on: 1, E1

## Slice 3 — Live links, propagation and the change stream
- ACs: AC-2, AC-10, AC-12, AC-13, AC-15
- Files: `planner.go` `apply` widening (touched tasks + `neighbours`, `rel0` vs after, sorted
  `Upserted`, `ChangeEvent.Relations`); live rule (deleted ends hidden) in `relations`; `Snapshot`
  `Related`/`Relations` after paging; `connectapi` snapshot `related`, Undo/Redo/WatchChanges map
  relations.
- Unit tests: completing/uncompleting a blocker streams the dependent; delete hides links and unblocks;
  undoing the delete streams the dependent blocked again; editing notes doesn't widen; snapshot related
  is deduped and excludes in-page tasks.
- Benchmarks: `BenchmarkCompleteWithDependents`, `BenchmarkSnapshot` with 10k tasks / 5k links.
- Acceptance tests to turn green: AC-2, 10, 12, 13, 15.
- Done when: `make lint`, `make test`, `make bench`, `make check`.
- Depends on: 2

## Slice 4 — Candidate search
- ACs: AC-14
- Files: `planner.go`/`links.go` `SearchLinkCandidates` (filters, case-insensitive contains, empty query =
  the day with carry-over, distance ordering, clamp, `Relations`, `Cycle` as if the pair link were
  replaced); `connectapi` handler (blank `notes`, strict day conversion, `page_size` clamp).
- Unit tests: ordering by distance, limit/clamp, excludes self/done/deleted/subtasks, cycle flag incl.
  replace case. `BenchmarkSearchLinkCandidates` at 10k tasks.
- Acceptance tests to turn green: AC-14.
- Done when: `make lint`, `make test`, `make bench`, `make check`.
- Depends on: 2

## Slice 5 — UI store: link ops, related tasks, prediction mirror
- ACs: none directly (vitest); enables AC-16…AC-23
- Files: `ui/src/lib/links.ts` + tests (`isBlocked` cross-checked against Go `domain.Blocked` cases,
  `predictLink`/`predictUnlink`); `tasks.svelte.ts`: `link`/`unlink` ops through the overlay,
  `#intentMany`, `UndoMirror.Step.also`, `restore`/`stateIn` over every id, `related` folded in
  `#loadRange`, `searchCandidates` (latest wins), `blocked(id)`, `linksOf(id)`; `tasks.test.ts` fakeCore
  links (cycle → FailedPrecondition, multi-task steps, dependents on complete/delete).
- Tests: optimistic link + rollback notice, replace, undo/redo of a link, resync keeps related tasks,
  optimistic delete of a blocker unblocks in the view.
- Done when: `make lint`, `make test`, `make check`.
- Depends on: 3, 4, E2

## Slice 6 — Row glyphs and the links section
- ACs: AC-20, AC-22
- Files: `TaskRow.svelte` (`blocked`/`linked` glyphs after the in-progress tag, tooltips, `TaskLinks`
  under the notes when expanded, `onunlink`), `TaskLinks.svelte` (four groups, day when not the viewed
  day, dimmed done, unlink glyph), `TaskList.svelte` wiring; `test/e2e/links.spec.ts` (seeding links via
  the generated client from the test if no UI exists yet, else via `l`).
- Done when: `make lint`, `make test`, `make test-e2e`, `make check`.
- Depends on: 5

## Slice 7 — Link popover and the `l` key
- ACs: AC-16, AC-17, AC-18, AC-19, AC-21, AC-23
- Files: `Popover.svelte` (shared: anchor, flip, Esc/click-outside, focus restore, tokens),
  `tokens.css` (`--popover-shadow`, `--z-popover`), `LinkPopover.svelte` (kind switch with Tab, combobox
  filter, listbox, disabled cycle rows, linked state + toggle-unlink, stays open, "No matching tasks"),
  `TaskList.svelte` (`l`, close on day/selection change, refocus row, footer hint), e2e specs.
- Done when: `make lint`, `make test`, `make test-e2e`, `make check`, `make build`; then launch the
  worktree's own `bin/dayplan.app` with a scratch `DAYPLAN_DB` (learnings › Verifying shell features) and
  link/unlink/undo by hand once; anything not automatable is listed for the human.
- Depends on: 6

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1 | 2 ✓ ccadc2a |
| AC-2 | 2 ✓ ccadc2a (planned 3) |
| AC-3 | 2 ✓ ccadc2a |
| AC-4 | 0 (proto validation; green since tests 8fa5d13) |
| AC-5 | 2 ✓ ccadc2a |
| AC-6 | 2 ✓ ccadc2a |
| AC-7 | 2 ✓ ccadc2a |
| AC-8 | 2 ✓ ccadc2a |
| AC-9 | 2 ✓ ccadc2a |
| AC-10 | 2 ✓ ccadc2a (planned 3) |
| AC-11 | 2 ✓ ccadc2a |
| AC-12 | 3 ✓ 6268ef1 |
| AC-13 | 3 ✓ 6268ef1 |
| AC-14 | 4 ✓ 2d9a2d0 |
| AC-15 | 2 ✓ ccadc2a (planned 3) |
| AC-16 | 7 ✓ 05b6a01 |
| AC-17 | 7 ✓ 05b6a01 |
| AC-18 | 7 ✓ 05b6a01 |
| AC-19 | 7 ✓ 05b6a01 |
| AC-20 | 6 ✓ 060f12c |
| AC-21 | 7 ✓ 05b6a01 |
| AC-22 | 6 ✓ 060f12c |
| AC-23 | 7 ✓ 05b6a01 |
