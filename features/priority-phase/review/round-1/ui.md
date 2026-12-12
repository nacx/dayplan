## Reviewer: UI
## Scope checked
Diff b449b40..HEAD under ui/: TaskRow.svelte, TaskList.svelte, priority.ts, tokens.css. I compared them with the existing glyph, quiet and delete styling and the token set. No commands were run beyond reading the code.
## Findings
### UI-1 [minor] Priority dot has no hover or focus affordance
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/ui/src/lib/components/TaskRow.svelte:484-505
- Rule: consistency with sibling controls (the `.quiet:hover` rule at line 477 gives the disclosure and delete buttons a `--surface-hover` background).
- Evidence: `.priority` copies the padding, margin and radius of `.quiet`. A set dot (low, medium or high) is not `.quiet`, so it gets no hover background. The empty ring is `.quiet` and does get the hover background, but its stroke is fixed to `--text-faint`, so the `color` change on hover has no effect. A set dot therefore looks non-interactive although a click cycles it.
- Fix: add `.priority:hover { background: var(--surface-hover); }`. Optionally raise the ring's stroke to `--text-muted` on hover.
## Learnings candidates
- none. The change reuses the existing `.glyph` and `.quiet` patterns. It adds no new components or libraries, and its colours come from new `--priority-*` tokens defined for both light and dark.
