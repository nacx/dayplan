## Reviewer: UI
## Scope checked
Diff d0e8f45..HEAD in ui/src: PriorityCounter.svelte, the TaskRow.svelte diff, and the App, CalendarGrid and TaskList header wiring. I also checked the .head layout and tokens.css. I did not run the build, tests or the app.
## Findings
No findings.

- Reuse: `PriorityCounter` is new, but nothing in the UI tree duplicates it. It is a small display-only component, which settled.md asks for so priority-filter can build on it. The row dot reuses the existing `.glyph` and `.priority` button.
- Tokens: colours come from `--priority-high`, `--priority-med` and `--priority-low`, and the text size from `--text-sm` and `--text-muted`. The 7px dot, the 9px and 4px gaps and the row slot geometry are fixed px values, in line with the existing glyph styling. Dark mode is covered through the tokens.
- Layout: `.head` already has `flex-wrap`, so the counter wraps at narrow widths. Compact rows reserve the slot, and the notes padding is recalculated from `--glyph`.
- States: the counter is hidden when all three counts are 0, as the spec's defaults say. The empty ring is always visible, as the design decision says. While the title is edited, an inert slot of the same box size keeps the title from moving.
- Accessibility: the counter group and each level have aria-labels, and the pluralisation is right. The SVGs keep `pointer-events:none`, as settled.
## Learnings candidates
- none
