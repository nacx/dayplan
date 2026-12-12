## Reviewer: spec compliance
## Scope checked
I checked every AC and edge case against the diff range `9f42b7d..HEAD`. I traced the acceptance packages (`test/acceptance/subtasks/*.go`), the e2e spec (`test/e2e/subtasks.spec.ts`) and `implementation-notes.md`. I did not run any commands myself and relied on `checks.md`: lint, test, build, bench and check are green. e2e has only the two `@perf` frame-gap failures, which are settled as a human step.

| AC | verdict | evidence |
|----|---------|----------|
| AC-1 | met | `TestAC1_NestUnderThePreviousTask` (nest_test.go); core `NestTask` puts the task last under the parent with the parent's day |
| AC-2 | met | `TestAC2_UnnestLandsAfterTheParent`; `UnnestTask` rank is between the parent's rank and the next one |
| AC-3 | met | `TestAC3_OneLevelOnly` and `TestAC3_StaleUndoAndRedoKeepOneLevel`; `checkParent` and `checkTree` |
| AC-4 | met | `TestAC4_InvalidNestTargets`; self gives INVALID_ARGUMENT, unknown parent gives FAILED_PRECONDITION, unknown id gives NOT_FOUND (amended in settled.md) |
| AC-5 | met | `TestAC5_*`; `checkParent` rejects a done parent. The reorder-under-a-done-parent exception is settled (line 25). |
| AC-6 | met | `TestAC6_CreateASiblingSubtask`; `newRank(day, parent, after)` |
| AC-7 | met | `TestAC7_CreateAFirstSubtask` |
| AC-8 | met | `TestAC8_NestUnnestAndReparentAreUndoable`; nest, unnest and move are recorded steps |
| AC-9 | met | `TestAC9_*`; the `tree()` day carry in `apply` (tree.go) |
| AC-10 | met | `TestAC10_*`; `NestUnder` adopts the parent's day and `Unnest` keeps it |
| AC-11 | met | `TestAC11_*`; `MoveTask` with a parent uses `siblings(day, parent)` |
| AC-12 | met | `TestAC12_*`; `moveTarget`, `NestUnder` and `Unnest` in one step |
| AC-13 | met | `TestAC13_*`; `checkParent` rejects a task that has subtasks |
| AC-14 | met | `TestAC14_*`; the `tree()` cascade sets `CompletedWithParent`, undo restores the maps |
| AC-15 | met | `TestAC15_*`; reopening a parent reopens only the flagged children |
| AC-16 | met | `TestAC16_*` |
| AC-17 | met | `TestAC17_*`; the second pass in `tree()` reopens the parent, and the `subtaskReopened` guard keeps the siblings done |
| AC-18 | met | `TestAC18_*`; delete cascade in `tree()`, `removed_ids` in the response |
| AC-19 | met | `TestAC19_*` |
| AC-20 | met | `TestAC20_*` (3 tests); `SetCollapsed` is not recorded and `keepView` runs on undo and redo |
| AC-21 | met | `TestAC21_DockBadgeCountsTopLevelOnly` |
| AC-22 | met | e2e "subtasks show indented under their parent with a done count" and "a completed subtask shows dimmed in place"; `tree.ts` `rows`/`progress` |
| AC-23 | met | e2e `c` and chevron tests include a reload; the `collapse()` handler in TaskList moves selection to the parent |
| AC-24 | met | e2e "a parent's notes open between it and its subtasks" (updated for #39) |
| AC-25 | met | e2e "Tab nests the selected task and Shift+Tab moves it out" (expand, selection kept, two Cmd+Z, reload) |
| AC-26 | met | e2e "Tab and Shift+Tab nudge where they can't act" covers five no-op cases and asserts no Nest/Unnest request is sent |
| AC-27 | met | e2e ×3 covering the bar, the line and the title editor |
| AC-28 | met | e2e "x completes a subtask, then the parent with its block" and the grace-period test |
| AC-29 | met | e2e Alt+arrows test: nothing moves at the edges, swap works, a parent moves with its block |
| AC-30 | met | e2e drag tests: nest, un-nest, no child zone for a parent. A human step remains for the native drag preview (impl-notes line 132). |
| AC-31 | met | e2e filter test; a context row is dimmed |
| AC-32 | met | e2e "Enter on a parent adds a top-level task after its block" |

Edge cases: all are covered by the ACs above.
- Hidden done tasks are skipped as Tab targets because `nestTarget` works on shown rows.
- A collapsed parent expands on nest, both in core `NestTask` and in the UI `expandFor`.
- A stale undo or redo is rejected by `checkTree`.
- Recurrence is untouched.

Non-goals: none were implemented. There is no second nesting level, no auto-complete of the parent, no change to the dock badge, no links UI, and no recurrence logic.

Deviations in `implementation-notes.md`: every user-visible one is covered by `settled.md`.
- Tab on the bar: settled line 26.
- Filter showing a collapsed parent's matches: settled line 27.
- Week/month cells and drags in them: settled line 29.
- The `SetCollapsed` `UpdatedAt` choice: settled line 21.
- Reorder under a done parent: settled line 25.

## Findings
### SPEC-1 [minor] Alt+Up/Down at a sibling edge plays a nudge the spec does not ask for
- Where: `ui/src/lib/components/TaskList.svelte` `moveSelected`, which calls `nudge(id)` when a subtask's Alt+arrow moves nothing. The impl-notes record it at line 118. The e2e test is "Alt+arrows keep a subtask in its parent…".
- Rule: spec Behavior, Moves ("stops at the first/last sibling (no nudge-crossing…)") and AC-29 ("Alt+↑, Then nothing moves"). The spec names a nudge explicitly for Tab/Shift+Tab/`c` no-ops but not for Alt+arrows.
- Evidence: the subtask edge shake is user-visible behavior the spec did not request. Top-level ends stay silent, so the two levels now differ.
- Fix: either drop the edge nudge for subtasks, or add one line to the spec and `settled.md` blessing it. The shake does not change state, so this is not blocking.

### SPEC-2 [minor] Footer hints `⇥ nest` and `c subtasks`, and the `completed_with_parent` proto field, are not in the spec
- Where: the TaskList hint bar (impl-notes lines 89 and 94), and `Task.completed_with_parent = 17` in the proto (line 7).
- Rule: spec says nothing on hints. The API section lists only "parent and collapsed flag" as new fields on reads.
- Evidence: the new hints are small UI additions. `completed_with_parent` is a public API field that clients can read and the spec never mentions. It is additive and `buf breaking` is clean, but a client now sees internal cascade bookkeeping.
- Fix: acknowledge both in `settled.md` (or the spec), or mark the proto field as informational. The field is needed for the undo/reopen semantics, so this is only a documentation gap.

## Learnings candidates
- none
