## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md and implementation-notes.md. I checked each AC against the diff range 9f42b7d..HEAD, with extra attention to the round-2 commit beffc40. That commit only touched docs, proto text, `core.AddTask` and `planner.go` comments, and tests. I ran `go test ./test/acceptance/... ./internal/core/...` and it passed. I confirmed that acceptance tests exist for AC-1 to AC-21 (`test/acceptance/subtasks/*`, README rows included). I confirmed that e2e tests exist for AC-22 to AC-32 (`test/e2e/subtasks.spec.ts`). I did not re-run e2e; I relied on the round-3 checks.md, which reports 223 passed.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `NestTask` in `internal/core/planner.go`; acceptance `TestAC1_NestUnderThePreviousTask` |
| AC-2 | met | `UnnestTask` ranks between the parent and the next top-level task; `TestAC2_UnnestLandsAfterTheParent` |
| AC-3 | met | `checkParent` in `tree.go` (subtask parent or task with subtasks gives `ErrPrecondition`); `TestAC3_OneLevelOnly`, `TestAC3_StaleUndoAndRedoKeepOneLevel` |
| AC-4 | met | `checkParent`/`NestTask`: self gives `ErrInvalid`, unknown parent gives `ErrPrecondition`, unknown id gives `ErrNotFound`; `TestAC4_InvalidNestTargets` |
| AC-5 | met | done-parent rule in `checkParent`, `moveTarget` and `NestTask`; `TestAC5_*` |
| AC-6 | met | `AddTask` with `Parent`/`After` and `newRank`; `TestAC6_CreateASiblingSubtask` |
| AC-7 | met | same path; `TestAC7_CreateAFirstSubtask` |
| AC-8 | met | nest, unnest and move are recorded steps; `TestAC8_NestUnnestAndReparentAreUndoable` |
| AC-9 | met | `tree()` day carry in `apply`; `TestAC9_*` |
| AC-10 | met | `NestUnder` adopts the parent's day, `Unnest` keeps it; `TestAC10_*` |
| AC-11 | met | `MoveTask` with sibling neighbours; `TestAC11_*` |
| AC-12 | met | `MoveTask` with an explicit parent or `""`; `TestAC12_*` |
| AC-13 | met | `checkParent` rejects a task that has subtasks; `TestAC13_*` |
| AC-14 to AC-17 | met | `tree()` complete/reopen rules; `completed_with_parent`; acceptance `complete_test` |
| AC-18, AC-19 | met | delete cascade in `tree()`; `delete_test.go` |
| AC-20 | met | `SetCollapsed` with `keepView`, not an undo step; `TestAC20_*` |
| AC-21 | met | dock-badge count stays top-level; `TestAC21_*` |
| AC-22 to AC-24 | met | e2e `subtasks.spec.ts:133,150,166,201,226`; `tree.ts` `rows`/`progress` |
| AC-25, AC-26 | met | `nestTarget`/`mayNest`, nudge, expand on nest; e2e `:254,311` |
| AC-27, AC-32 | met | `line`/`blockEnd`/`lineNestTarget`, Tab and Shift+Tab in editors; e2e `:371,412,470,541,584` |
| AC-28 | met | grace handling of a parent's block; e2e `:878,923` |
| AC-29 | met | `keyboardDrop` `siblingDrop`; e2e `:622` (the nudge at sibling edges is settled r1) |
| AC-30 | met | `dnd.ts` child zone, `dragDrop`, `mayNest`, block drag preview; e2e `:715,767,808` (a human drag check is noted in implementation-notes slice 11) |
| AC-31 | met | `rows` context parent and `matches`; e2e `:952` |

Edge cases are all covered: no previous task, a done previous task, carried-over parents, a collapsed parent that receives a nest and expands, stale undo and redo, and a parent moved to another day.

Non-goals: none were implemented. Calendar cells show top-level tasks only, and the dock badge stays top-level.

Scope creep and deviations: everything beyond the spec is covered by settled.md. That covers the `⇥ nest` and `c subtasks` hints, `completed_with_parent`, Alt+arrow nudges at sibling edges, Tab on the bar, the collapsed-parent filter behaviour, and the calendar merge decisions. Two notes on this:
- `SetCollapsed` not stamping `UpdatedAt` is in settled.md.
- The docs/design.md Subtasks section is documentation of settled behaviour, not new behaviour.

## Findings
None.

## Learnings candidates
- none
