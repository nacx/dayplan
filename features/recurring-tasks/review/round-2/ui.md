## Reviewer: UI
## Scope checked
Diff e55ab9b..HEAD under ui/: RepeatPopover, TaskRow, TaskList, DayCell, CalendarGrid, tokens.css, dnd.ts, tree.ts and the store. I looked for component duplication, token use, and consistency between the list and calendar views. I read settled.md. I did not run the app or the tests. checks.md shows lint, vitest and build clean.

## Findings
No findings.

- The repeat rules now live in one place. The store's `ruleOf`, `mayRepeat` and `pinned` replace duplicated inline conditions in TaskList, CalendarGrid, DayCell, TaskRow and RepeatPopover.
- The popover and row styling now use tokens: the new `--text-2xs` and `--text-xs`, plus the `--space-*` and `--text-sm` tokens that already existed. No new component was added, and the popover reuses the existing `Popover.svelte`.
- The number field's `digits()` helper keeps the displayed value in step with the draft. A test covers it.

## Learnings candidates
- none
