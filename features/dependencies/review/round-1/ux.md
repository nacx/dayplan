## Reviewer: UX
## Scope checked
I read the link UI in the diff `b449b40..HEAD`: `LinkPopover.svelte`, `TaskLinks.svelte`, `Popover.svelte`, the `TaskRow` and `TaskList` changes, `links.ts`, and `searchCandidates` in the store. I compared them with spec.md and settled.md. I did not run the app or the e2e tests. This is a static review, and the CLI and API checks don't apply.

## Findings
### UX-1 [minor] Empty filter on an empty day shows "No matching tasks"
- Where: /Users/nacx/src/git-worktrees/dayplan-dependencies/ui/src/lib/components/LinkPopover.svelte:239
- Rule: spec "Edge cases": "No matches in the popover → a quiet 'No matching tasks' line". The line is meant for a filter that found nothing.
- Evidence: the condition is `answered && candidates.length === 0`. It does not look at `query`. On a day with no unfinished tasks, an empty filter shows "No matching tasks", although nothing was typed to match.
- Fix: when `query.trim()` is empty, show "No unfinished tasks on this day" instead. Alternatively, show the line only when the filter is non-empty.

### UX-2 [minor] A failed candidate search leaves the stale list with no sign
- Where: /Users/nacx/src/git-worktrees/dayplan-dependencies/ui/src/lib/stores/tasks.svelte.ts:427-433, LinkPopover.svelte:92-96
- Rule: spec "Until results arrive the previous list stays" (this covers the loading state). It says nothing about errors.
- Evidence: when the RPC fails, the store only logs `errors.warn` and returns null, and the popover keeps the old list. The user sees results that no longer match what they typed, with no cue. Enter can then link a task that doesn't match the filter.
- Fix: if this is the intended quiet failure, say so in `settled.md`. Otherwise show the existing quiet notice, or clear the list when a typed-query search fails.

### UX-3 [minor] The unlink glyph in the expanded row can't be reached by keyboard
- Where: /Users/nacx/src/git-worktrees/dayplan-dependencies/ui/src/lib/components/TaskLinks.svelte:92
- Rule: spec AC-20 requires a click. The Goals say the feature is "fully usable from the keyboard".
- Evidence: the button has `tabindex="-1"`, and no key on the row triggers it. Keyboard users can still unlink by picking the same kind in the popover (AC-18), so this is not a gap in function. The expanded row is a mouse-only unlink path, and the popover's "Blocked by" or "Depends on" note on a linked candidate is the only visible cue that picking it unlinks.
- Fix: no change needed if intentional, matching the disclosure and delete buttons, which also use `tabindex=-1` (not verified). Consider making the popover cue explicit for linked candidates, for example "Blocked by · Enter to unlink" on the highlighted one.

## Learnings candidates
- none
