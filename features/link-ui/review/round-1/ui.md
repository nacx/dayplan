## Reviewer: UI
## Scope checked
I read the UI diff for ca09ddf..HEAD. That covers TaskRow, TaskList, CalendarGrid, DayCell, LinkPopover, Popover, linking.svelte.ts and tokens.css. I checked reuse against the existing components, token use, and the styling approach. I did not run the app, the tests or any linters.
## Findings
No findings.
- Reuse: no new duplicate components. The link glyph extends TaskRow, and the popover reuses the shared Popover and LinkPopover. `Linking` is a small state holder that replaces the inline state in TaskList and is shared with CalendarGrid.
- Design system: the new colours are the semantic tokens `--link-blocked` and `--link-linked`, with light and dark values in tokens.css. The `.quiet`, hover and padding rules are shared with the existing glyph styles, and the done-row dimming matches the priority dot.
- Convention: the glyph is a real `<button>` with an `aria-label` and `title`, and it keeps `tabindex=-1` like the sibling glyph buttons.
- Layout: week and month cells use the same TaskRow, so the glyph behaves the same there. Compact rows stay clean (calendar-views AC-6), and the glyph shows once a compact row is selected.
## Learnings candidates
- none
