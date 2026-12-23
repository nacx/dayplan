## Reviewer: UI
## Scope checked
Read the Svelte diffs: FilterStrip, StatusCounter, StatusCheck, PriorityCounter, StatusMenu, App.svelte, TaskList and CalendarGrid. Compared them against the abstractions.md UI components catalogue and the typescript stack checklist. Grepped for hard-coded colours and overflow handling. I ran no tests or builds.

## Findings
### UI-1 [minor] StatusCounter duplicates PriorityCounter's button styling
- Where: /Users/nacx/src/git-worktrees/dayplan-unified-filters/ui/src/lib/components/StatusCounter.svelte:57-103, with /Users/nacx/src/git-worktrees/dayplan-unified-filters/ui/src/lib/components/PriorityCounter.svelte (its `<style>` block)
- Rule: Component reuse (UI review check 1).
- Evidence: StatusCounter's `.statuses` and `.status` rules (hover, focus-visible, faded-unselected, pressed pill) repeat PriorityCounter's `.priorities` and `.level` rules. A comment in StatusCounter says "PriorityCounter's level idiom". Nothing shared holds these rules, so the two filter controls must be edited together to stay in step.
- Fix: Optional. Extract a small shared toggle-group style or a `FilterToggle` wrapper if a third filter control appears. It does not block the merge. The new StatusCheck extraction from StatusMenu was done properly, with the inline duplicate removed.

### UI-2 [minor] FilterStrip layout at narrow widths, and the filtered-to-nothing state, are unverified
- Where: /Users/nacx/src/git-worktrees/dayplan-unified-filters/ui/src/lib/components/FilterStrip.svelte:48-70
- Rule: Layout and responsiveness, visual states (UI review checks 3 and 5).
- Evidence: The strip uses `flex-wrap`, which is good. At narrow widths, though, `Clear` (`margin-left:auto`) can wrap onto its own line, and the 1px `.sep` can sit at the start or end of a wrapped line. When a filter matches no rows, I could not see an empty-state message distinct from an empty day. TaskList renders `{@render empty(dayName)}` at line 1087. Confirm it says "no matches" rather than "nothing planned". I did not trace it.
- Fix: Check the strip at the minimum window width. Confirm the empty message handles an active filter. Hide `.sep` when the strip wraps, or accept the current behaviour.

## Learnings candidates
- abstractions.md → UI components is stale. `PriorityCounter` is still described with the old `active: Priority|null` prop and "mounted once in App.svelte:281". It now takes `active: ReadonlySet<Priority>` and is mounted inside `FilterStrip`. The new `FilterStrip`, `StatusCounter` and `StatusCheck` components, and `TaskFilters` (replacing `PriorityFilter`), are not catalogued.
- Overall the UI follows the existing theme tokens (`--space-*`, `--text-*`, `--separator`, `--surface-*`), with no hard-coded colours. It adds no new libraries. Filter state follows the existing store and class pattern. I found no blocking or major UI issues.
