## Reviewer: UX
## Scope checked
I read the spec and settled.md, plus the diff for TaskList.svelte, TaskRow.svelte, priority.ts and tokens.css. I compared the new dot against the existing quiet controls (disclosure and delete) and the key-hints footer. I did not launch the app or run commands. This is a static review of the Web UI only. The API change is a thin RPC, and I didn't examine its error shape.

## Findings
### UX-1 [minor] Priority dot is not dimmed on completed rows
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-phase/ui/src/lib/components/TaskRow.svelte:356-358 (`.row.done .title` only), 484-505 (`.priority` rules)
- Rule: spec Behavior, "Completed tasks keep their priority. They show the dot when visible (dimmed, like the rest of the row)."
- Evidence: the done style greys only the title colour. The `.priority[data-priority=...] circle` fills are unchanged for `.row.done`. A done task therefore shows a full-strength red or amber dot beside a muted title, so the dot is not dimmed.
- Fix: add `.row.done .priority:not(.quiet) { opacity: 0.5; }`, or use a tuned token. Check that it doesn't clash with the `.quiet` hover opacity rules. Alternatively, record in settled.md that "dimmed" means only the greyed title.

## Learnings candidates
- none. Everything else matches the baseline:
  - The new control reuses the existing quiet-control pattern: hidden until hover or selection, tabindex -1, and stopPropagation on click.
  - The footer lists `p`.
  - The accessible name and tooltip are both "Priority: <level>".
  - The dot is the same size at every level.
  - Colour tokens exist for light and dark.
  - The dot is hidden while the title is being edited.
