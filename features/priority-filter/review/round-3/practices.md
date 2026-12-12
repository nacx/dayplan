## Reviewer: PRAC
## Scope checked
I reviewed the diff eff029d..4b54029. It touches two files: `/Users/nacx/src/git-worktrees/dayplan-priority-filter/ui/src/lib/components/CommandBar.svelte` (`onclear` is now a required prop) and `/Users/nacx/src/git-worktrees/dayplan-priority-filter/test/e2e/priority-filter.spec.ts` (a new AC-13 e2e test for the week view). I searched the UI for every place that renders `<CommandBar` and every `onclear` reference, and I checked the helpers the new test uses (`seedMix`, `ALL`, `only`, `LOW`). I did not run lint or vet again myself. They come from the round-3 `checks.md`, which records `make check`, `make lint`, `make test` and the full e2e suite all exiting 0 at HEAD.

## Findings
No findings.
- Making `onclear` required is safe. Only two components render the bar, `TaskList.svelte:846` and `CalendarGrid.svelte:638`, and both pass `onclear={() => prio.clear()}`. No unit test renders `CommandBar` without the prop.
- With the prop required, the optional-chaining call is gone. `CommandBar.svelte:108` now calls `onclear()` directly, and the type check enforces that every caller passes it.
- The new e2e test covers the settled review-round-1 rule for the week view. One Esc leaves the selected row for the bar. A second Esc clears both the `/` text filter and the priority filter. Esc on a new task's text clears only the text, and the priority level stays.

## Learnings candidates
- none
