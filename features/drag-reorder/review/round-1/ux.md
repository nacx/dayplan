## Reviewer: UX
## Scope checked
I read the UI diff for `TaskList.svelte`, `TaskRow.svelte`, `dnd.ts` and the store's `move`, and compared it against the spec's Dragging, Keyboard and Hidden-rows behaviour and AC-12 to AC-19. I did not run the app, the e2e tests or any CLI. This is a read-only review, and no CLI or API surface changed apart from the new `MoveTask` RPC, so only the UI was reviewed.

## Findings
### UX-1 [minor] Keyboard moves are not announced to screen readers
- Where: `ui/src/lib/components/TaskList.svelte:263-275` (`moveSelected`)
- Rule: Web UI checklist, accessibility. Roving focus is meant to let screen readers follow the selection (`TaskRow.svelte` header comment).
- Evidence: After Alt+Up/Down the row is re-ordered and refocused (`TaskRow.svelte` effect on `task.rank`). Nothing announces the new position; the listbox has no live region or `aria-posinset`/`aria-setsize`. At a list end, or when the move is a no-op, `moveSelected` returns silently. Sighted users get the FLIP slide, but screen-reader users get no feedback. I did not run it with a screen reader. Checking how VoiceOver reads the refocused option after a move would confirm this.
- Fix: Optionally add a polite live region ("Moved to position 2 of 5"), or set `aria-posinset` and `aria-setsize` on the options. Not needed for the ACs.

I found no other issues:
- The drag mechanism, the Alt+Up/Down binding and the key-hints footer entry match the existing patterns and the spec.
- Dragging is blocked while editing or while a text field is focused, so text selection keeps working.
- The drop indicator shows only on rows other than the dragged one, and the carried-over glyph is labelled.
- A tied-rank move shows the existing quiet rollback notice instead of failing silently.
- Cancelling a drag with Esc or by releasing outside the list is handled by `monitorTasks`.

## Learnings candidates
- none
