## Reviewer: UX
## Scope checked
I read the diff for `PriorityCounter.svelte`, `priority-filter.svelte.ts`, the `App.svelte` key handling, the `actions.ts` re-prioritise grace, the `TaskList` hints and "No matches." copy, and `docs/design.md`. I compared them against the spec (AC-1..AC-15, Keys, Accessibility). I did not launch the app, and I did not re-run the checks. I relied on `checks.md`, which shows green, including the e2e run.
## Findings
### UX-1 [minor] Two footer hints share the label "priority"
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/TaskList.svelte:55-71
- Rule: spec "Keys" (digit keys appear in the key-hint footers). Copy should be consistent and unambiguous.
- Evidence: the footer shows `p` "priority" and then `3 2 1 0` "priority". Both read the same, but one cycles the selected row's priority and the other filters the view. Also, `CalendarGrid.svelte:799` renders `<Hints items={hints} />`. I did not confirm that those hints include the digits, so the week and month footers may be missing them. The spec requires "the views' key-hint footers".
- Fix: label the digit hint "filter priority", or "by priority". Check that the grid `hints` array also lists `3 2 1 0`.
## Learnings candidates
- none
