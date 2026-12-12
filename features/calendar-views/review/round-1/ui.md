## Reviewer: UI
## Scope checked
I read the UI diff (`f81452d..HEAD`, `ui/src`), the component catalogue in `abstractions.md`, and `settled.md`. I grepped the new components for hard-coded values, repeated styling and view states, and read the `kbd` and hints blocks in `TaskList`, `CalendarGrid`, `CommandBar` and `LinkPopover`. I did not run the app or any tests.

## Findings
### UI-1 [major] Key-cap (`kbd`) style and hints footer copied into new components instead of shared
- Where: `/Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte:588` and `CalendarGrid.svelte:572-585`, `/Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CommandBar.svelte:181`
- Rule: `abstractions.md` → UI components and the component-reuse check. Duplicating an existing UI primitive is flagged, and the project styles through shared tokens in one place.
- Evidence: the identical 14-line `kbd` rule (min-width 18px, padding 2px 5px, `ui-monospace` font, `--separator` border) now appears in three components. `TaskList.svelte:506` already had it. `CalendarGrid.svelte:588` and `CommandBar.svelte:181` are new, the latter probably extracted from `TaskList`. `LinkPopover.svelte:284` has a near-copy that already existed. The `.hints` footer markup and its CSS are also duplicated between `TaskList` and `CalendarGrid`. The next hint change needs edits in several places, and the copies have already diverged. The grid footer omits `s` start, `⇧↵` notes and `l` link, which the list footer has.
- Fix: add a small `KeyCap.svelte` or `Hints.svelte` component, or a global `kbd` rule in the shared styles. It would take a list of `{ keys, label }` items and be used by `TaskList`, `CalendarGrid` and `CommandBar`. Register it in `abstractions.md`.

### UI-2 [minor] Raw px values where spacing and size tokens exist
- Where: `/Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/DayCell.svelte:250-375`, `/Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte:607-662`
- Rule: `docs/design.md` and `tokens.css`: use the space and type tokens.
- Evidence: many paddings and gaps are literal 1, 2, 3, 5, 6, 7, 8 and 12px values, and font sizes are 10 and 11px. The sizes are mixed with `var(--space-*)` in the same rules. `--grid-gap` was added for the 6px card gap, but `DayCell.svelte:250` still repeats 6px in its padding. The new tokens (`--card-shadow`, `--surface-weekend`) are defined for both themes, which is good.
- Fix: replace the literals with the nearest space token where the spacing is not a deliberate density choice. Use `--grid-gap` for the cell padding.

## Learnings candidates
- The UI components table in `abstractions.md` has no entries for the new components (`CalendarGrid`, `DayCell`, `ViewTabs`, `CommandBar`, `NewTaskLine`). It should also record that `kbd` and hints markup should be a shared piece.
