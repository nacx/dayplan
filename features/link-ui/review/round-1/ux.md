## Reviewer: UX
## Scope checked
Read spec.md, settled.md and the diff for TaskRow, CalendarGrid, Popover and tokens.css. I compared the link glyph with the existing row glyph buttons (priority dot, notes glyph, disclosure). I did not run the app or the tests, and I did not measure contrast. #e11d48 and #fb7185 look adequate for AC-17, but I only judged that by eye.
## Findings
### UX-1 [minor] Link glyph does not tell assistive tech that it opens a popover
- Where: ui/src/lib/components/TaskRow.svelte:597-606
- Rule: spec "Its accessible name and tooltip say its state and that it links". The row's other toggle buttons set `aria-expanded` (TaskRow.svelte:571, 639, 669).
- Evidence: `aria-label={linkName}` gives only the state ("Blocked by 2 tasks", "Linked to 1 task"). Only the tooltip adds "· link (l)", and screen readers may not announce it. The button has no `aria-haspopup="dialog"` and no `aria-expanded`. A VoiceOver user can't tell that activating it opens the link popover, or that a second click closes it. I haven't confirmed whether the popover's own `aria-expanded="true"` at LinkPopover.svelte:194 covers this.
- Fix: add `aria-haspopup="dialog"`. Optionally add `aria-expanded` bound to whether the popover is open on this row. Keep the "Blocked…" and "Linked…" label prefixes, since AC-4 depends on them.

### UX-2 [minor] Blocked and linked names don't mention linking
- Where: ui/src/lib/components/TaskRow.svelte:224-229
- Rule: spec Behavior > Click entry point.
- Evidence: the empty state is named "Link task", but the blocked and linked names say only the state. The "link" action appears only in the tooltip. This is inconsistent across the three states.
- Fix: no change needed if UX-1's `aria-haspopup` is added. Otherwise append ", opens links" to the accessible name, but only if the AC-4 tests still match "Blocked…" and "Linked…".

## Learnings candidates
- none
