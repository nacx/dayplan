# Plan: Drag-and-drop ordering within a day
Branch: drag-reorder · Worktree: /Users/nacx/src/git-worktrees/dayplan-drag-reorder

Green = `make check` (clean tree), `make lint`, `make test`; UI slices also `make test-e2e`. A fresh
worktree needs `make ui-build` once before `make lint` / `go build`.
Acceptance tests live in `test/acceptance/drag-reorder/` (README listing AC-1..20 and where each is
tested; `// AC-n:` comments). E2E in `test/e2e/` (`// AC-n:` comments).

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: everything the test writer and later slices compile against; no behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`: `MoveTask` RPC, `MoveTaskRequest` (with the CEL rules), `MoveTaskResponse`, exactly as in design.md → API design; `make gen` (commit Go, OpenAPI, `ui/src/gen`).
  - `internal/core/core.go`: `MoveTask` command struct, `Planner.MoveTask`, `ErrPrecondition`.
  - `internal/core/planner.go`: `Service.MoveTask` stub returning `fmt.Errorf("%w: MoveTask not implemented", ErrPrecondition)`.
  - `internal/domain/task.go`: `Task.MoveTo` signature + doc (may be implemented: it's 4 lines; its unit test in slice 1).
  - `internal/adapter/connectapi/server.go`: `MoveTask` handler returning `connect.CodeUnimplemented`; `toConnectError` case `ErrPrecondition` → `FailedPrecondition`.
  - `ui/src/lib/order.ts`: `Drop`, `MoveTarget`, `planMove`, `keyboardDrop` signatures throwing `Error("not implemented")`.
  - `ui/src/lib/dnd.ts`: `DragData`, `DropData`, `DropTarget` types and function signatures (stubs).
  - `ui/src/lib/stores/tasks.svelte.ts`: `Op` `move` variant, `dayOrder` and `move` stubs (`move` throws).
  - `docs/adr/0017-explicit-neighbour-moves.md` (re-check the highest number first); amend ADR 0013 (move sessions coalesce, kind in key) and ADR 0007 (Svelte 5 attachments, typed `DropTarget`).
  - Any test fake implementing `core.Planner` gains a `MoveTask` method.
- Done when: `make check`, `make lint`, `make test` pass.

## Slice E1 — Extract motion.ts
- ACs: none (refactor)
- Goal: `ui/src/lib/motion.ts` with `cssMs(name, fallback)` (ms and s units) and `cssVar(name, fallback)`, plus unit tests; `TaskList.graceMs` replaced by `cssMs("--grace", GRACE_FALLBACK_MS)`.
- Existing call sites migrated: `TaskList.svelte:211-216`.
- Done when: existing tests green (grace-period store/component tests and `complete.spec.ts` e2e), no behaviour change; `make check lint test`.
- Depends on: 0

## Slice 1 — MoveTask in the core and API
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5 (API part), AC-6 (API part), AC-7 (API part), AC-9, AC-10, AC-11
- Files: `internal/domain/task.go` (+test), `internal/core/planner.go` (`Service.MoveTask`, `siblings`), `internal/core/planner_test.go`, `internal/adapter/connectapi/server.go` (real handler), `convert.go` (`dayFromProtoStrict`), `bench_test.go` (`BenchmarkMoveTaskRPC`, alternating two positions).
- Reuse: `Service.get`, `validClient`, `maxSessionLen`, `change`, `Service.apply`, `domain.RankBetween`, `toConnectError`; exemplars `CompleteTask` (no-op path) and `AddTask` (anchor).
- Unit tests to add: `TestMoveTo` (keeps CreatedAt/CompletedAt/Phase); `TestMoveTask` table (between, first, last, adopt day, same-day carried reorder, done task, no-op returns same revision and records no step, publishes one task); `TestMoveTaskFails` (stateless → ErrInvalid; neighbour unknown/deleted/subtask/other day, not adjacent, equal ranks → ErrPrecondition; unknown task → ErrNotFound; store error leaves state).
- Acceptance tests to turn green: AC-1, 2, 3, 4, 5, 6, 7, 9, 10 (each code, impossible date, snapshot unchanged), 11.
- Existing tests that may break: none expected (additive). The bench seeds must keep ranks not ending in `0`.
- Done when: `make check lint test`, `make bench` runs `BenchmarkMoveTaskRPC` within the command budget (`docs/architecture.md`).
- Depends on: 0

## Slice 2 — Move undo and keyboard-run coalescing (core)
- ACs: AC-8, AC-16 (API part)
- Files: `internal/core/undo.go` (`step.kind`, `stepUpdate`/`stepMove`, `push` key includes kind; comment at :35), `planner.go` (UpdateTask sets `stepUpdate`, MoveTask sets `stepMove` + `session`; `maxSessionLen` comment), `undo_test.go`, `planner_test.go` (add a move row to `TestUndoRedoEachIntent`; `TestUndoMoveSessionIsOneStep`; edit + move with the same session string stay two steps).
- Reuse: `history.push`, `inverse`.
- Existing tests that may break: `TestHistoryPushCoalescesSessions` (steps built by hand need `kind`), `TestUndoNotesSessionIsOneStep` (must stay green).
- Acceptance tests to turn green: AC-8; AC-16's API part (consecutive moves with one `move_session`, then Undo → original order).
- Done when: `make check lint test`.
- Depends on: 1

## Slice 3 — Landing rule and optimistic move in the store
- ACs: AC-5 (rule), AC-6 (rule), AC-17, AC-18 (store part)
- Files: `ui/src/lib/order.ts` (+ `order.test.ts`), `ui/src/lib/stores/tasks.svelte.ts` (`dayOrder`, `forDay` = `dayOrder` filtered, `move`, `#predict`/`#call` cases, `UndoMirror` key gains the op kind + doc), `tasks.test.ts` (`fakeCore.moveTask`, mirroring coalescing by kind).
- Reuse: `rankBetween`, `#intent`, `#push`/`#send` rollback + `ROLLBACK_NOTICE`, `UndoMirror`, `dayKey`/`inDay`.
- Unit tests to add: `order.test.ts` table for every bullet of design.md's landing rule (incl. X1 dropped at the carried/own boundary, own task into a foreign block above → first and below → last, foreign task keeps its day/nearest end, hidden rows, no-op → null, rank tie → null) and `keyboardDrop` (ends, boundary crossings for AC-15); a `planMove` budget test over 1000 rows (AC-20 part). Store tests: move shows in the same tick (AC-17), rollback + notice (AC-17), predicted rank equals the fake core's, hidden-row moves (AC-18), a keyboard run is one mirror step (AC-16), rank tie sets the notice.
- Existing tests that may break: `forDay` tests (must stay green after the `dayOrder` refactor); `fakeCore` session merge test (add kind).
- Done when: `make check lint test`.
- Depends on: 2

## Slice 4 — Drag and drop
- ACs: AC-7 (UI), AC-12, AC-13, AC-18 (drag e2e)
- Files: `ui/package.json` (+lock: `@atlaskit/pragmatic-drag-and-drop@4.0.0`, `@atlaskit/pragmatic-drag-and-drop-hitbox@3.0.0`, exact pins), `ui/src/lib/dnd.ts` (attachments + `monitorTasks`), `TaskRow.svelte` (attach draggable/drop target; `canDrag` false while editing or a text field is focused; no `onedit` after a drag; dragging + drop-indicator styles from tokens), `TaskList.svelte` (monitor → `planMove` → `store.move`; indicator state), `test/e2e/reorder.spec.ts`.
- **Spike first** (riskiest part): confirm Playwright WebKit mouse drag (`page.mouse.down/move/up` with steps, or `dragTo` with `targetPosition`) reaches pdnd; fallback is dispatching drag events with a shared `DataTransfer`. Report the method used in the commit message. Cancel is tested as release outside the list; Esc where emulation allows.
- Reuse: `isTextField`, `selectedId`, `Notice`.
- E2E: drag C between A and B → A, C, B and after reload (AC-12); cancel → unchanged, Undo has nothing (AC-13); drag a done task with show completed on (AC-7); drag with the `/` filter active (AC-18).
- Verify in the real app (`make build`, launch `bin/dayplan.app`): a row drag doesn't start a window drag and drops work in the Wails webview.
- Done when: `make check lint test test-e2e`.
- Depends on: 3

## Slice 5 — Keyboard moves and the carried-over glyph
- ACs: AC-14, AC-15, AC-16 (UI), AC-18 (keyboard e2e)
- Files: `TaskList.svelte` (Alt+Up/Down before the `altKey` return; `run = {id, session}` cleared by any other key, pointer action or selection change; footer hint; header key-table comment), `TaskRow.svelte` (quiet carried-over glyph when the task's day is before the viewed day, with an accessible label), `test/e2e/reorder-keyboard.spec.ts`.
- Reuse: `keyboardDrop` + `planMove`, `isTextField`, `selectedId`.
- E2E: AC-14 (moves, ends no-op, ignored in a text field), AC-15 (carried X Alt+Down → first today, glyph gone, stays selected; Alt+Up on first own task → no change), AC-16 (three Alt+Down then Cmd+Z → original; drag then keyboard move → Cmd+Z undoes only the keyboard move), AC-18 (filter shows A and D; Alt+Up on D → after clearing D, A, B, C; hidden completed case).
- Done when: `make check lint test test-e2e`.
- Depends on: 4

## Slice 6 — FLIP motion
- ACs: AC-19
- Files: `ui/src/lib/flip.ts` (+ unit test with stubbed `animate`/rects), `TaskList.svelte` (`before()` ahead of order changes, `play()` after; covers local, undo and remote reorders; `data-id` on rows), `test/e2e/reorder-motion.spec.ts`.
- Reuse: `motion.ts` (`cssMs("--motion")`, `cssVar("--ease")`); duration 0 → skip (reduced motion).
- E2E: after a keyboard move the moved rows have a running transform animation (`getAnimations()`), none with `emulateMedia({ reducedMotion: "reduce" })`; also after Cmd+Z.
- Done when: `make check lint test test-e2e`.
- Depends on: 5

## Slice 7 — Drag performance budget
- ACs: AC-20
- Files: `test/e2e/reorder-perf.spec.ts` (seeds 200 tasks through the API with `page.request`, opts out of the fake clock, samples rAF gaps in-page over a 60-step drag: no gap > 32 ms; drop applied within one frame), README note on how it runs on CI.
- Reuse: e2e fixtures; the `planMove` budget test from slice 3; `BenchmarkMoveTaskRPC` from slice 1.
- Done when: `make check lint test test-e2e`; the perf spec passes 3 runs in a row locally.
- Depends on: 6

## Expected-failing tracker
| AC | Turned green in slice |
|----|-----------------------|
| AC-1, AC-2, AC-3, AC-4, AC-9, AC-10, AC-11 | 1 |
| AC-5, AC-6, AC-7 | 1 (API), 3 (rule), 4 (AC-7 UI) |
| AC-8 | 2 (already green in 1: whole-task undo step) |
| AC-16 | 2 (API), 3 (store), 5 (e2e) |
| AC-17 | 3 |
| AC-18 | 3 (store), 4 (drag e2e), 5 (keyboard e2e) |
| AC-12, AC-13 | 4 |
| AC-14, AC-15 | 5 |
| AC-19 | 6 |
| AC-20 | 3 (planMove budget), 7 (e2e) |
