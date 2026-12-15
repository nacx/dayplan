## Reviewer: UI
## Scope checked
Read the diff for AddArea, DayCell, NewTaskLine, TaskList and focus.ts. Compared AddArea with NewTaskLine's markup and styles, the `--line` token in `ui/src/styles/tokens.css`, and the `fill` props on ScrollRegion and PageTrack. Checked `settled.md`. I ran no builds and no e2e (review is read-only). The e2e spec was read only for state coverage.

## Findings
### UI-1 [minor] The new-task line's plus glyph and row shape are copied into AddArea
- Where: `/Users/nacx/src/git-worktrees/dayplan-list-inline-add/ui/src/lib/components/AddArea.svelte:66-70` and `:94-110`, against `ui/src/lib/components/NewTaskLine.svelte:80-84` and `:101-132`
- Rule: `conventions.md` (TypeScript/frontend), component reuse and no duplication. I read this from the context pack and did not open the file.
- Evidence: the plus SVG markup and the `.plus` and `svg` CSS (17px width, `--glyph` height, the margin-right calc, stroke settings) appear in both components. The row padding and line-height are copied too (`padding: 8px var(--space-3)`, `--line`), as are the magic numbers 16px and 1.45em. The comment says this is intentional so the hint and the line sit at the same pixel. The e2e checks that alignment to within 1px, so a change to NewTaskLine alone would make the hint drift until that test failed. In `@container (min-height: calc(16px + 1.45em))`, `--line` cannot be used inside a container query, so 1.45 is hard-coded and has to be kept in step with `tokens.css:30`.
- Fix: optional. Extract a small `AddGlyph` (plus SVG and its sizing) or a shared CSS class that both components use. Otherwise add a comment in NewTaskLine's `.row` and `.plus` rules pointing at AddArea. Do the same for the 1.45em next to `--line`.

Checked and fine:
- No component duplicates AddArea. It replaces DayCell's `.space` div and is reused by the list and the grid.
- It uses tokens for colors, spacing and motion (`--accent`, `--text-faint`, `--space-*`, `--motion-fast`, `--ease`).
- Hover-only hints sit under `@media (hover: hover)`, so touch devices get none.
- Narrow widths are handled. The hint is hidden when the container is too short, and the area is a flex fill with a minimum height.
- Visual states are covered: the empty-day message is hidden while the line is open, the hint is hidden while filtering or while the line is open, and the `open=null` area does nothing.
- `open` is a required prop, so a missing wiring cannot become a silent no-op.

## Learnings candidates
- none
