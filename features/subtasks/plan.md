# Plan: Subtasks
Branch: subtasks · Worktree: /Users/nacx/src/git-worktrees/dayplan-subtasks

Green = `make check` (clean tree, run after committing), `make lint`, `make test`; UI slices also
`make test-e2e`. A fresh worktree needs `make ui-build` once before `make lint` / `go build`.
Acceptance tests live in `test/acceptance/subtasks/` (`package subtasks_test`, a README listing AC-1..32
and where each is tested, `// AC-n:` comments). E2E in `test/e2e/subtasks*.spec.ts` (`// AC-n:`).
Before writing the migration and the ADR, re-check the highest numbers on `main` and on
`origin/dependencies` and the `scheduling` branch (`git ls-tree`); the design assumes 0003 / 0019 and
Task fields 16/17.

## Slice 0 — Contracts
- ACs: none (contracts only; the protovalidate rules may turn AC-4's self-parent case green early)
- Goal: everything the test writer and later slices compile against; no behaviour.
- Files:
  - `api/dayplan/v1/planner.proto`: exactly design.md → API design: `NestTask`, `UnnestTask`,
    `SetCollapsed` (requests, responses, bindings, CEL), `Task.collapsed = 16`,
    `Task.completed_with_parent = 17`, `AddTaskRequest.parent_task_id = 6` + its two message rules,
    `optional string MoveTaskRequest.parent_task_id = 7` + its three rules, `upserted = 3` on
    Complete/Uncomplete/Start/Stop/Move responses, `DeleteTaskResponse.removed_ids = 2`, the MoveTask
    and service doc changes. Full doc comments, ~100 columns, no ADR numbers. `make gen`, commit Go,
    OpenAPI and `ui/src/gen`. `buf breaking` must be clean.
  - `internal/domain/task.go`: `Collapsed`, `CompletedWithParent` fields; `NestUnder`, `Unnest`
    implemented (a few lines each) with doc comments; their unit tests land in slice 4.
  - `internal/core/core.go`: `AddTask.Parent`, `MoveTask.Parent *domain.ID`, `NestTask`, `UnnestTask`,
    `SetCollapsed` structs, `Result.Change ChangeEvent`, three `Planner` methods.
  - `internal/core/planner.go`: `NestTask`/`UnnestTask`/`SetCollapsed` stubs returning
    `fmt.Errorf("%w: not implemented", ErrPrecondition)`, with **unused params named `_`**.
  - `internal/core/tree.go`: `children`, `checkParent`, `tree`, `checkTree` declared with their doc
    comments; `tree` returns `st` unchanged, `checkTree` returns nil (`_` params).
  - `internal/adapter/connectapi/server.go`: the three handlers returning `connect.CodeUnimplemented`;
    the new request fields are ignored for now.
  - `ui/src/lib/tree.ts`, `ui/src/lib/subtasks.ts`: types and signatures throwing
    `Error("not implemented")`. `order.ts`: `Drop.parent`, `MoveTarget.parent` (planMove passes
    `parent: ""` for now). `dnd.ts`: `edge: "child"` in the type only.
  - `ui/src/lib/stores/tasks.svelte.ts`: `Op` variants `nest`/`unnest`/`setCollapsed`; public stubs
    `childrenOf`, `rows`, `nest`, `unnest`, `setCollapsed` (throw); `add(…, parent?)` signature.
  - `docs/adr/0019-subtasks.md` (copy the HTML header from a recent ADR); "Refined by 0019" line in
    ADR 0017 and an amendment note in ADR 0013.
  - Every fake implementing `core.Planner` (if any) gains the three methods.
- Done when: `make check`, `make lint`, `make test` pass.

## Slice 1 — Collapsed flag: storage, SetCollapsed, undo keeps view state
- ACs: AC-20, AC-21
- Files: `internal/store/sqlite/migrations/0003_subtasks.sql` (both columns), `store.go`
  (`taskColumns`, args, `scanTask`, upsert `SET`), `store_test.go` (round-trip both columns);
  `planner.go` (`SetCollapsed`: no-op on same value, `apply(…, record=false)`, never seals;
  `keepView` in `Undo`/`Redo`); `convert.go` (`collapsed`, `completed_with_parent` in `taskToProto`);
  `server.go` (`SetCollapsed` handler); `harness/helpers.go` (append generic `SetCollapsed`).
- Reuse: `Service.apply` record=false (as Undo/Redo), `get`, `validClient`, `canonicalUUID`.
- Unit tests: `TestSetCollapsed` (no-op revision, published event, no undo step, doesn't break a
  move-session run, `keepView` after undo of a nest-like step).
- Acceptance tests to turn green: AC-20 (`Stack.Restart`, on a top-level task with no children is
  enough to prove persistence). AC-21 needs an API-created subtask, so it turns green in slice 4.
- Done when: `make check lint test`.
- Depends on: 0

## Slice 2 — The tree write path: apply runs tree + checkTree; delete cascade
- ACs: AC-18, AC-19
- Goal: the riskiest core change first. `apply` becomes `record ? tree(st) : st` → `checkTree` →
  `Store.Apply` → memory → history → publish; `Result.Change` filled by every command;
  `DeleteTask` cascade (via `tree`); `removed_ids` and `upserted` in responses; `history.push` merge
  becomes the union of before/after maps.
- Files: `tree.go` (`children` over `siblings`, `tree` delete + day rules, `checkTree` all rules),
  `planner.go` (`apply`; every command sets `Result.Change`), `undo.go` (`push` union; ADR 0013 note
  already in slice 0), `server.go`/`convert.go` (`upserted` via `tasksToProto`, `removed_ids`).
- Unit tests: `TestTreeDelete`; `TestCheckTree` table (the four cross-client interleavings from the
  design's Risks, each → ErrPrecondition, undo keeps its step); `TestHistoryPushUnion`; seeded
  subtasks through `memStore`.
- Existing tests that may break: `TestHistoryPushCoalescesSessions` (union semantics must keep its
  expectations), `TestUndoRedoEachIntent` (results now carry `Change`), any test asserting a
  response has no `upserted`; planner tests seeding subtasks on a different day than their parent
  (`planner_test.go:240`, `:608-611`, `pending_test.go:36-37`) now fail `checkTree` — fix the seeds.
- Acceptance tests to turn green: none yet: acceptance tests create subtasks through the API
  (black box), which arrives in slice 4. This slice is proven by its core unit tests.
- Done when: `make check lint test`; `make bench` within budget (apply now walks children).
- Depends on: 1

## Slice 3 — Complete / reopen cascades
- ACs: AC-14, AC-15, AC-16, AC-17
- Files: `tree.go` (complete/reopen rules, `CompletedWithParent`), `domain/task.go`
  (`Complete`/`Start`/`Reopen` clear the flag; tests), `planner_test.go`.
- Unit tests: `TestTreeComplete` table (open/done children, reopen parent reopens only flagged ones,
  reopen subtask reopens parent only, Start on a subtask leaves the parent, idempotence).
- Acceptance tests to turn green: none yet (they need slice 4's subtask creation); core unit tests
  prove the rules. AC-14..17 turn green in slice 4.
- Done when: `make check lint test`.
- Depends on: 2

## Slice 4 — Nest, Unnest and AddTask with a parent
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8 (nest/unnest), AC-10
- Files: `planner.go` (`NestTask`, `UnnestTask`, AddTask parent checks incl. "after is a subtask with
  no parent", `newRank(day, parent, after)`), `tree.go` (`checkParent`), `domain/task_test.go`
  (`NestUnder`/`Unnest`), `server.go`/`convert.go` (handlers, `parent_task_id`),
  `harness/helpers.go` (append `Nest`, `Unnest`, `AddSub`).
- Reuse: `lastRank`/`nextRank`/`siblings` with a parent, `stepOther`, `checkParent`.
- Unit tests: `TestNestTask`/`TestUnnestTask`/`TestAddSubtask` tables incl. every failure code.
- Existing tests that may break: AddTask tests around `newRank` (signature change).
- Acceptance tests to turn green: AC-1..8 (nest/unnest parts), AC-10, plus AC-14..19 and AC-21,
  whose behaviour landed in slices 2–3 and only waited for API-created subtasks.
- Done when: `make check lint test`.
- Depends on: 2

## Slice 5 — MoveTask with parents and the day carry
- ACs: AC-8 (re-parent move), AC-9, AC-11, AC-12, AC-13
- Files: `planner.go` (`MoveTask`: drop the subtask rejection, target parent from `*Parent` or
  `old.ParentID`, neighbours from `siblings(day, p, id)`, no-op compares the parent, stateless
  neighbour == parent → ErrInvalid), `tree.go` (day carry), `server.go` (`optional` parent mapping),
  `bench_test.go` (a move of a parent with 5 subtasks).
- Unit tests: `TestMoveTask` rows (sibling reorder, re-parent, un-nest by move, the ARCH-6 no-op
  case, a parent with children into a subtask slot → ErrPrecondition, a merged Alt+arrow run of a
  parent across a day boundary undoes as one step).
- Existing tests that may break: `TestMoveTaskFails` rows expecting INVALID_ARGUMENT/FAILED_PRECONDITION
  for subtasks (now allowed); drag-reorder acceptance `errors_test.go` subtask cases (update them;
  record the change in the drag-reorder README).
- Acceptance tests to turn green: AC-8 (move part), AC-9, AC-11, AC-12, AC-13.
- Done when: `make check lint test`; `make bench`.
- Depends on: 4

## Slice 6 — Store: multi-task steps, cascade mirror and new ops (no UI yet)
- ACs: none directly (prediction for AC-22..32)
- Files: `ui/src/lib/subtasks.ts` (`cascade`, mirror of `Service.tree`), `subtasks.test.ts` (the same
  table as `TestTreeComplete`/`TestTreeDelete`, cross-checked), `tasks.svelte.ts` (multi-task `Step`,
  `UndoMirror` union merge + `#merges` unchanged predicate, confirmed from `upserted`/`removed_ids`,
  `#predict` for complete/uncomplete/start/stop/delete/move via `cascade`, ops `nest`/`unnest`/
  `setCollapsed` (never recorded, doesn't seal), `add(…, parent)`, `childrenOf`; `!t.parentId`
  filters kept in `dayOrder`/`dayTasks`, removed from rank helpers that need a parent),
  `tasks.test.ts` (`fakeCore` gains nest/unnest/setCollapsed and cascades).
- Done when: `make check lint test` (vitest).
- Depends on: 5

## Slice 7 — Render the tree: rows, count, chevron, collapse, notes above
- ACs: AC-22, AC-23, AC-24
- Files: `ui/src/lib/tree.ts` (`rows`, `progress`) + tests (every group shape: no children, all done,
  collapsed, carried parent, hidden completed, grace `keep`); store `rows(...)`; `TaskList.svelte`
  (rows instead of `forDay` + filter, header counts stay top-level, `c` key, selection moves to the
  parent on collapse); `TaskRow.svelte` (`depth` indent, `progress` tag "N of M subtasks done",
  the Outline count+chevron button (design.md → Chosen visual option), `oncollapse`, focus effect reads `parentId`);
  `flip.ts` (`reordered` also fires on depth change); `test/e2e/fixtures.ts` (move `rpc`/`seedTask`
  from `links.spec.ts`, add `seedSubtask`); `test/e2e/subtasks.spec.ts`.
- Reuse: `.glyph`, `.quiet`, `.tag`, motion tokens, `createFlip`.
- E2E: AC-22, AC-23 (incl. reload), AC-24.
- Done when: `make check lint test test-e2e`.
- Depends on: 6

## Slice 8 — Tab / Shift+Tab on a selected row, with the nudge
- ACs: AC-25, AC-26
- Files: `tree.ts` (`nestTarget`) + tests; `TaskList.svelte` (Tab/Shift+Tab in the key switch,
  `preventDefault`); `TaskRow.svelte` (`nudging` prop, `nudge` keyframes on transform,
  `--motion`, none at reduced motion).
- E2E: AC-25, AC-26 (undo history unchanged after a nudge).
- Done when: `make check lint test test-e2e`.
- Depends on: 7

## Slice 9 — Typing flows: Tab in editors, Enter on subtasks and parents
- ACs: AC-27, AC-32
- Files: `TaskRow.svelte` (title editor Tab/Shift+Tab → `onindent`/`onoutdent`, stays focused);
  `TaskList.svelte` (new-task line carries a pending parent; Tab/Shift+Tab in `lineKeydown`; Enter on
  a subtask opens a sibling line; Enter on a parent opens the line below its block and creates a
  top-level task after the block; `submitBelow` passes `parent`).
- E2E: AC-27, AC-32.
- Done when: `make check lint test test-e2e`.
- Depends on: 8

## Slice 10 — Alt+arrows within a parent and parent blocks
- ACs: AC-29
- Files: `order.ts` (`keyboardDrop` on `Row[]`: siblings only for subtasks, whole blocks for
  parents; `planMove` with `parent` and `childrenOf`) + table tests for every group shape;
  `TaskList.svelte` (`moveSelected`, sends `parent_task_id` unset for reorders).
- Existing tests that may break: `order.test.ts`, `reorder-keyboard.spec.ts` (signatures).
- E2E: AC-29.
- Done when: `make check lint test test-e2e`.
- Depends on: 7

## Slice 11 — Drag to nest and un-nest
- ACs: AC-30
- Files: `dnd.ts` (`child` edge on depth-0 rows past the indent threshold, `canDrop` rules, depth-1
  edges = sibling gaps, a dragged parent gets neither); `TaskList.svelte` (`dropTask` → `store.move`
  with parent, parent block preview while dragging); `TaskRow.svelte` (child drop indicator);
  `reorder-perf.spec.ts` (a parent block drag stays at 60 fps, `@perf`).
- E2E: AC-30. **Human step:** drag to nest/un-nest in the real app (agents can't drag in Wails).
- Done when: `make check lint test test-e2e`.
- Depends on: 10

## Slice 12 — Filter with parent context, and completing by keys
- ACs: AC-28, AC-31
- Files: `tree.ts` (`rows` query handling: dimmed context parents) + tests; `TaskRow.svelte`
  (`context` style, dimmed via tokens); `TaskList.svelte` (grace for a parent's block when the
  parent completes: the block leaves together).
- E2E: AC-28, AC-31.
- Done when: `make check lint test test-e2e`; `make build`, launch the worktree's bundle against a
  scratch DB and check the keyboard flows (Tab/Shift+Tab/Enter/c/x); real-app drag stays the human step.
- Depends on: 9, 11

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1, 2, 3, 5, 6, 7, 10 | 4 |
| AC-4 | 0 (self-parent CEL) / 4 (rest) |
| AC-8 | 4 (nest/unnest) + 5 (move) |
| AC-9, 11, 12, 13 | 5 |
| AC-14, 15, 16, 17 | 4 (behaviour in 3, unit-tested there) |
| AC-18, 19 | 4 (behaviour in 2, unit-tested there) |
| AC-20 | 1 (top-level persistence + errors); TestAC20_CollapsedParent in 4 |
| AC-21 | 4 |
| AC-22, 23, 24 | 7 |
| AC-25, 26 | 8 |
| AC-27, 32 | 9 |
| AC-29 | 10 |
| AC-30 | 11 (+ human real-app drag) |
| AC-28, 31 | 12 |
