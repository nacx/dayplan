## Reviewer: UI
## Scope checked
I reviewed the UI diff 5d6fa8e..HEAD, mainly PriorityCounter.svelte, plus the TaskList, CalendarGrid and App diffs. I checked them against the abstractions.md UI components table and the tokens. I confirmed that every CSS token the counter uses exists in tokens.css. I did not run the app, lint or tests.
## Findings
No findings. Notes on what I checked:
- **Reuse:** the change extends the existing `PriorityCounter` and adds no new duplicate component. The key hints go through the existing `Hints` items, as the abstractions table requires.
- **Design system:** the counter's CSS uses only theme tokens. The raw px values are the dot size and padding, which the "App header-button idiom" comment already covers.
- **States:** the "No matches." empty state covers an active priority filter. The counter stays visible while a filter is active, even when every count is 0 (settled).
- **Accessibility:** each level is a real `button` with `aria-pressed` and `aria-label`, inside a `role=group`.
## Learnings candidates
- abstractions.md → UI components, `PriorityCounter` row is stale. It still says "Display-only … three role=img levels … hidden when all are 0". It is now a filter control: four `button` levels with `aria-pressed`, props `{counts, active, ontoggle}`, and it stays visible while a level is active. The row also needs to mention `PriorityFilter` (`ui/src/lib/priority-filter.svelte.ts`).
