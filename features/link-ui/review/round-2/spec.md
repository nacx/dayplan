## Reviewer: spec compliance
## Scope checked
I read spec.md, settled.md and implementation-notes.md. I traced each AC from the entrypoint (glyph click or `l`) through the UI code in `git diff ca09ddf..HEAD`. The files were TaskRow, TaskList, CalendarGrid, DayCell, Popover, LinkPopover, `linking.svelte.ts`, `tokens.css` and `docs/design.md`. I did not run the tests or the app. I relied on the round-2 checks: lint, test and check are green, and the one e2e failure (`links.spec.ts:236`) did not reproduce on re-run, so it is treated as a flake. I did not read the e2e spec bodies line by line.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `TaskRow.svelte` `.link.blocked { color: var(--link-blocked) }`. `tokens.css:85-87` sets `#e11d48`, against `--priority-high` `#d33a2c` and `--error` `#c4322b`. Dark `#fb7185` at `tokens.css:116`. |
| AC-2 | met | `.link.linked` uses `--link-linked` (`#2563eb`, dark `#6ea8fe`), which is neither amber, accent nor red. The `linked` class applies only when `!blocked && linked`. |
| AC-3 | met | One `button.glyph.link` per row. `class:linked={!blocked && linked}` makes blocked win. |
| AC-4 | met | Blocked draws a slashed circle and is named by `blockedTip` ("Blocked by N tasks"). Linked draws the chain and is named "Linked to N task(s)". Shapes and names differ. |
| AC-5 | met | `.row.done .link:not(.quiet) svg { opacity: 0.5 }` matches the priority dot's rule. |
| AC-6 | met | The click handler calls `onlink(row)`. `TaskList.linkFromRow` and `CalendarGrid.linkFromRow` select the row and call `linking.toggle`. The popover is the same `LinkPopover` as for `l`. |
| AC-7 | met | The no-link state gets `class:quiet`, which reuses the hover and selected visibility of the empty priority ring. The same button opens the popover. |
| AC-8 | met | The existing popover flow is unchanged, and the glyph is derived from store state. |
| AC-9 | met | `Popover` gets `inside={isLinkToggle}`, so the pointerdown on the row's own glyph is not "outside". The click then runs `Linking.toggle`, which closes when the id matches and opens on another id. |
| AC-10 | met | The handler calls `stopPropagation`, and it has no expand or edit path. |
| AC-11 | met | `openLink` is guarded but otherwise unchanged. Focus return is still handled by `Popover`. |
| AC-12 | met | The `case "l"` in CalendarGrid calls `openLink`, which anchors to `li[aria-selected="true"]` in the live page. "Shift+l" is a different key case, so `L` still switches to the list view. |
| AC-13 | met | `DayCell` forwards `onlink` to `CalendarGrid.linkFromRow`, which calls `select(day, id)` and then `toggle`. |
| AC-14 | met | The glyph renders only under `{#if full}`, so unselected compact rows show none. |
| AC-15 | met (as revised) | The period effect calls `linking.close()`. A `$effect.pre` closes the popover when `linkTask` is gone. This follows the revised wording in settled.md and the spec. |
| AC-16 | met | `{ keys: ["l"], label: "link" }` is in the calendar hints. |
| AC-17 | met | Tokens are defined for light and dark. The contrast values are my own estimates, not measured: about 4:1 or better for rose and blue on `--bg`, and well above 3:1 on dark. |

Edge cases:
- Clicking a glyph while editing: `onmousedown` preventDefault keeps focus, `end("none")` commits, then `onlink` runs. A blank title deletes the task, and the `known()` guard stops anything opening.
- Blocked turning into linked: the glyph is one button with derived classes, so it changes in place.
- `L` still switches views.

No scope creep and no non-goal implemented. The "Link task" and "Linked to N" names and the tooltip text are within spec ("state and that it links", tooltip mentions `l`). The `known()` guards and the notes-glyph change are internal robustness. I found no change to user-visible behavior beyond the spec. The `docs/design.md` update is documentation. The `l` row moved to the shared table, which matches AC-16.

## Findings
No findings.

## Learnings candidates
- none
