## Reviewer: UX
## Scope checked
Read spec.md, settled.md and checks.md. Read the web UI parts of the diff: ViewTabs.svelte, NewTaskLine.svelte, DayCell.svelte, the CalendarGrid.svelte template and footer, and the App.svelte header. Compared against the list view's footer hints and header. I did not launch the app or run e2e; I relied on checks.md (116/116 e2e passed).

## Findings
### UX-1 [major] Footer key hints don't list the new view keys (`w`/`m`/`L`) or `t`
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte:573-585 and /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/TaskList.svelte:492-502
- Rule: spec.md "Rollout & migration": "The key hints in the footer list `w`/`m`/`L`." Tenet 10 (keyboard discoverability).
- Evidence: Neither the list footer nor the grid footer mentions `w`, `m`, `L` or `t`. The grid footer has ⇧←→ day, ⇧↑↓ week, n new and ←→ week/month. A grep of `<kbd>` in TaskList.svelte and App.svelte finds no view key. The tab tooltips are the only place the keys appear. The keys can't be discovered from the keyboard-first surface.
- Fix: Add `<span><kbd>w</kbd><kbd>m</kbd><kbd>L</kbd> view</span>` to both footers. Optionally add `<kbd>t</kbd> today` to the grid footer.

### UX-2 [minor] Week and month views have no heading element
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/App.svelte:178-189
- Rule: Accessibility, "ARIA only where needed". The list uses `<h1>`, and the grid views switch it for `<span class="period" aria-live>`.
- Evidence: The page has an `h1` only in the list. In week and month the period title ("December 2026") is a span, so there is no page landmark or heading for screen-reader navigation.
- Fix: Render the period label as `<h1 class="period ...">` in the grid views too. This is a styling-only change.

### UX-3 [minor] The view selector uses `role="tablist"` and `role="tab"` without tabpanel or arrow-key semantics
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/ViewTabs.svelte:34-43
- Rule: Accessibility (ARIA only where needed). The settled design asked for tablist, so this is only a mild concern.
- Evidence: There is no `aria-controls`, and tabs don't use roving tabindex or arrow keys. Arrow keys are also globally bound to stepping periods, so they can't be used for tab navigation here. Each button is a plain Tab stop.
- Fix: Use `role="group"` with `aria-pressed` buttons (toggle semantics) instead of tab roles. If keeping tabs, add `aria-controls` to the grid or list region.

### UX-4 [minor] The "empty area adds a task" target has no hover or cursor affordance
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/DayCell.svelte:237-238
- Rule: Discoverability of in-place add (AC-16). The `n` key is the keyboard alternative.
- Evidence: The `.space` div has a click handler and the svelte a11y warnings are ignored. I found no hover or cursor styling for it in the file (grep of `.space` shows no `:hover` rule). A user can't tell that clicking an empty area adds a task. The footer hint `n new` partly covers this. This is unconfirmed, so I'm marking it minor. A quick visual check of an empty cell on hover would confirm it.
- Fix: Show a faint "+" or a hover tint on the empty area of the focused cell.

## Learnings candidates
- A spec's rollout line ("footer lists X") has no acceptance test, so it was missed. Add a checklist item that new global keys appear in every footer hint set.
