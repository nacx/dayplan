## Reviewer: UI
## Scope checked
Read Popover, LinkPopover, TaskLinks, the TaskRow diff and the tokens.css diff. Grepped the UI tree for hard-coded colors, kbd styling, z-index and the 11.5px size. Did not run the tests or the app.
## Findings
### UI-1 [minor] Duplicated day-label helper and kbd styling
- Where: /Users/nacx/src/git-worktrees/dayplan-dependencies/ui/src/lib/components/LinkPopover.svelte:136 (`dayOf`) and TaskLinks.svelte (`dayOf`); LinkPopover.svelte:283 (`kbd`) and TaskList.svelte:586 (`kbd`)
- Rule: component and helper reuse (UI check 1 and 2)
- Evidence: `dayOf(t)` is byte-for-byte the same in both components, including the "viewed day shows nothing" rule. The `kbd` style is hand-written again in LinkPopover; TaskList already has one.
- Fix: Move the day-label logic into `lib/day.ts`, for example `otherDayLabel(t, viewed)`. Reuse a shared kbd style, or add a token for it.
### UI-2 [minor] Hard-coded sizes next to existing tokens
- Where: LinkPopover.svelte:347 and TaskLinks.svelte:123 (`font-size: 11.5px`); LinkPopover.svelte:340 (`width: 340px`, `max-height: 280px`)
- Rule: design tokens over literals
- Evidence: the rest of the diff uses `--text-sm`, `--text-md` and `--space-*`. This size is used in two files without a token.
- Fix: Add a `--text-xs` token, or reuse `--text-sm`.
Otherwise the work follows the existing patterns. The shared `Popover` is a new primitive, and no other overlay exists in the tree. It has a narrow-width `max-width` and places itself above the anchor when there is no room below. The empty state ("No matching tasks") and the stale-list behaviour while a search is pending are covered. A failed search keeps the previous list, so there is no error display; that is acceptable for a type-ahead.
## Learnings candidates
- none
