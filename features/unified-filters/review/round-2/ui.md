## Reviewer: UI
## Scope checked
I read the round-2 diff for `ui/` and `test/e2e`. That covers `CalendarGrid.svelte`, `TaskList.svelte`, `shortcuts.ts`, `shortcuts.test.ts`, `task-filters.svelte.ts`, `task-filters.test.ts` and `shortcut-help.spec.ts`. I also read the `TaskFilters.track` and `#changed` logic around the change. I ran no commands beyond `git diff` and reads.
## Findings
No findings. The round-2 changes to `ui/` and `test/e2e` are small and consistent:
- The two Svelte comments now say Esc clears the `/`, priority and status filters. The code beside them already calls `filter.clear()` and `filters.clear()`.
- The Esc shortcut label is "back, clear filters" in `shortcuts.ts`, `shortcuts.test.ts` and the e2e `VIEW_GROUP`, so all three agree.
- `TaskFilters.track` now keeps the baseline only while a filter is active. `#changed()` already resets the baseline when the selection changes, so a freshly activated filter seeds a new baseline on its next `track` call.
- The new test "keeps no baseline while no filter is on" covers this. From reading the code, an inactive baseline no longer leaks matches into a newly turned-on filter.
- The round-2 diff adds no new components, hard-coded styles or libraries.
## Learnings candidates
- none
