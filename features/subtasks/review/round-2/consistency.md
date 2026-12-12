## Reviewer: consistency & duplication (CONS)
## Scope checked
I read the round-2 diff (50315dc..HEAD): Go core (AddTask conflict ordering, new test), and the UI `tree.ts` (`mayNest`), `filter.svelte.ts`, `TaskList.svelte`, `dnd.ts` and their tests. I grepped for other copies of the nest, done-parent and match rules. I did not re-run the checks.
## Findings
### CONS-1 [minor] The "previous top-level task, not done" rule is still written twice in tree.ts
- Where: /Users/nacx/src/git-worktrees/dayplan-subtasks/ui/src/lib/tree.ts:84-86 and :124-127 (`parentAbove`, used by `lineNestTarget` at :108)
- Rule: duplication check. This is a near-copy, but not a clear case of an abstraction that already covers it.
- Evidence: `nestTarget` now finds the previous depth-0 row and applies the done-parent check through `mayNest`. `parentAbove` finds the previous row and checks `phase === DONE` on its own. `lineNestTarget` has no source task, so it can't call `mayNest` as is. Only two copies exist, so I'm not raising it as major.
- Fix: optional. Extract a small `prevOpenTop(rows, end)` helper that both use, or leave it as is. The round-2 changes already remove the other duplicates: `Filter.matches` now delegates to `tree.matches`, and the drag test helper and `TaskList.nestable` both use `mayNest`.
## Learnings candidates
- none
