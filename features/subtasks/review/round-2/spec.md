## Reviewer: spec
## Scope checked
I re-checked the round-1 fix commit 8e71318 (`git diff 50315dc..HEAD`) against spec.md, settled.md and implementation-notes.md. I also checked the full-range AC state from the implementation notes and the round-2 checks.md. Checks.md reports lint, test, check, breaking, build and e2e (223 passed) all exit 0. I did not re-run any commands. I read the diffs for tree.ts (`mayNest`, `nestTarget`), filter.svelte.ts, TaskList.svelte (`nestable`, hints), dnd.ts and planner.go (AddTask ordering).

## AC table
| AC | verdict | evidence |
|---|---|---|
| AC-1..7 | met | Core Nest/Unnest/AddTask with a parent: `checkParent`, `newRank` and `NestTask` in tree.go and planner.go. AC-4 unknown-parent code is FAILED_PRECONDITION, as amended in settled.md. Acceptance tests are green (notes slice 4). |
| AC-8 | met | Nest, un-nest and move subtests each undo and redo (slices 4-5, acceptance green). |
| AC-9, AC-10 | met | `tree` day carry in `apply`. The `TestTreeMoveCarriesChildren` and AC-9 acceptance tests are green. The FX-5 e2e test covers the calendar-cell path. |
| AC-11, AC-12, AC-13 | met | `moveTarget` with `parent_task_id` presence (slice 5). The settled.md "done-parent only when the parent changes" rule is applied in `moveTarget`. |
| AC-14..17 | met | `tree` complete/reopen rules, with the `completed_with_parent` flag and the subtask-reopens-parent pass. |
| AC-18, AC-19 | met | Delete cascade in `tree`. `DeleteTaskResponse.removed_ids` is set. |
| AC-20 | met | `SetCollapsed` does not stamp UpdatedAt and is not recorded as a step. `keepView` is applied on undo and redo. |
| AC-21 | met | Dock badge is unchanged and counts top-level only (acceptance test, slice 4). |
| AC-22..24 | met | `rows` and `progress` in tree.ts, plus TaskRow count/chevron. Notes sit above the subtasks (e2e). |
| AC-25, AC-26 | met | `nestTarget` now goes through `mayNest` (tree.ts, FX-2). Rejections are unchanged: depth 1, has subtasks, no previous top-level task, or previous task done. |
| AC-27, AC-32 | met | `indentLine`, `blockEnd` and `lineNestTarget` (slice 9). Tab on the bar is the settled slice-9 interpretation. |
| AC-28 | met | Grace handling and the cascade complete (slice 12 e2e). |
| AC-29 | met | `keyboardDrop` `siblingDrop`. The nudge at a sibling edge is accepted in settled.md. |
| AC-30 | met | `dragDrop`, `inChildZone` and `nestable` (now `mayNest`). A task with subtasks gets no zone or gap. A target parent that is done gets no zone either, except for reordering its own subtasks, which matches the core rule in settled.md. |
| AC-31 | met | Context rows in `rows`. FX-1 makes `Filter.matches` and the list share the single `matches` predicate. |

## Edge cases, non-goals, deviations
- **Edge cases:** all are covered by the ACs above. A collapsed parent expands on nest (core `NestTask`, UI `expandFor`).
- **Non-goals:** none were implemented. There is no auto-complete of the parent, no recurrence behaviour, no deeper nesting, and the dock badge is unchanged. Week and month cells show top-level tasks only, which is a settled merge decision.
- **Deviations:** none of the implementation-notes deviations that change user-visible behaviour lacks a settled.md entry. These all have one:
  - the nudge at a sibling edge
  - the `⇥ nest` and `c subtasks` hints
  - Tab on the bar
  - the filter's collapsed-parent context
  - calendar cells showing top-level tasks only
- **Round-1 fix changes:**
  - FX-2 `mayNest` allows a reorder among the siblings of a done parent, as settled.md item 25 says. It is consistent with AC-5, which only concerns nesting.
  - The hint `⇧⇥` is a label tweak to the already accepted hint.
  - FX-4 (AddTask conflict-before-parent order) and FX-3 (doc updates) change no AC behaviour.
  - No new options or behaviour appear in the fix diff.

## Findings
No findings. No AC is partially met, not met or met differently. No unsettled user-visible deviation and no scope creep.

## Learnings candidates
- none
