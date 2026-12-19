# Plan: Per-device undo that drops steps touched by remote changes
Branch: device-undo · Worktree: /Users/nacx/src/git-worktrees/dayplan-device-undo · Target: mobile

Green = `make lint`, `make test` (unit + acceptance), `make check` clean tree; `make test-e2e` at the end (AC-13).
A fresh worktree needs `make ui-build` once before lint/go build.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: the design's signatures exist, compile and are wired, with no behavior yet.
- Files:
  - `internal/core/undo.go`: `func (s step) refs() []EntityRef`, `func (h *history) drop(changed map[EntityRef]bool) bool` and `func (hs *histories) drop(changed []EntityRef)`, with doc comments from design.md. The bodies are no-ops (`refs` returns nil, `drop` returns false).
  - `internal/core/remote.go`: call `s.history.drop(merged.Changed)` after `s.commit`, before the early return. The doc comment is updated (no-op for now).
  - `ui/src/lib/stores/tasks.svelte.ts`: `SYNC_ORIGIN_PREFIX` constant (twin comment → `core.SyncClient`), `UndoMirror.dropSynced(tasks, series)` no-op, and `#applyEvent` calling it for sync-origin events before the revision check.
  - `api/dayplan/v1/planner.proto:1137`: the `origin_client_id` comment documents `sync:<replica>` (ADR 0029). Run `make gen`.
- Done when: `make lint`, `make test`, `make check` pass.

(Then the test writer adds `test/acceptance/device-undo/` (README with AC-1..13, doc.go, helpers_test.go, one `TestACn_…` per AC-1..11), compiling and failing where expected.)

## Slice 1 — Core drop and ADR
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-10, AC-11
- Files: `internal/core/undo.go`, `internal/core/undo_test.go`, `internal/core/remote.go` (if the comment needs tuning), `docs/adr/0013-undo-steps.md`, `docs/adr/0029-sync-model.md`
- Implement:
  - `refs`: every key of the four before/after map pairs → `EntityRef`, with `domain.PairID` for links and each ref listed once.
  - `history.drop`: grow the set from each dropped step's refs until a fixed point, over undo and redo, keeping order with `slices.DeleteFunc`. Seal when anything was dropped.
  - `histories.drop`: give each client its own copy of the set, and never touch `used`/`clock`.
- Reuse: `EntityRef`, `domain.PairID`, `Merged.Changed`, `history.seal`, `slices.DeleteFunc`.
- Unit tests to add (table-driven, `undo_test.go`):
  - `refs` per kind, both maps
  - `drop`: direct match, the fixed point across both stacks, unrelated steps kept in order, seal only when dropped, an empty set as a no-op
  - `histories.drop`: every client, LRU unchanged
- ADR: 0013's status line gets "amended by [0029](0029-sync-model.md) (undo stays per device); amended (2026-12-19) for remote drops by kind and shared entity", plus a "Remote changes" paragraph. 0029 gets a one-line italic pointer at "Undo stays per device".
- Acceptance tests to turn green: AC-1..AC-11. AC-13 check: re-run apply-remote (AC-15, AC-27) and name any expectation change.
- Done when: `make lint`, `make test`, `make check` pass.
- Depends on: 0

## Slice 2 — UI mirror drops synced steps
- ACs: AC-12
- Files: `ui/src/lib/stores/tasks.svelte.ts`, `ui/src/lib/stores/tasks.test.ts`
- Implement `dropSynced`:
  - Drop steps whose `before`/`after`/`seriesBefore`/`seriesAfter` keys hit the set, up to the fixed point, over `#undo`/`#redo`.
  - Add each dropped step to `#dropped: WeakSet<Step>`, then bump `#version` and seal when anything was dropped.
  - In `record`'s `back`, filter the saved `redo` through `#dropped` before restoring it.
- Reuse: the module's `drop(list, step)` helper, and `fakeCore`/`startedStore` in tests.
- Unit tests to add (vitest, "TaskStore undo and redo"):
  - A sync-origin event listing T: the next undo predicts U's step.
  - A non-sync origin drops nothing.
  - The shared-entity fixed point.
  - A series ID listed.
  - A sync event during an in-flight op whose answer is `unchanged`: the dropped redo step doesn't come back.
  - A sync event older than the current revision still drops.
- Done when: `make lint`, `make test`, `make check` pass, then `make test-e2e` (AC-13).
- Depends on: 0 (independent of 1)

## Expected-failing tracker
| AC | Turned green in slice |
|----|----|
| AC-1 … AC-11 | 1 ✓ 9b75d1d (AC-4/AC-7 scenarios amended) |
| AC-12 | 2 ✓ 673f283 |
| AC-13 | 2 (final full run: `make test`, `make test-e2e`) |
