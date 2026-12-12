## Reviewer: spec compliance (SPEC)
## Scope checked
I read spec.md, settled.md, implementation-notes.md and checks.md. I read the full non-test diff for ca09ddf..HEAD (TaskRow, TaskList, CalendarGrid, DayCell, Popover, LinkPopover, linking.svelte.ts, tokens.css, design.md) and the unit tests. I traced each AC through the code. I did not run the suites. checks.md reports lint, test, e2e (238 passed) and build as green. The e2e spec file link-click.spec.ts (845 lines) was only sized, not read.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | TaskRow.svelte `.link.blocked { color: var(--link-blocked) }`; the token is #e11d48 light and #fb7185 dark in tokens.css, distinct from priority-high and error |
| AC-2 | met | `.link.linked` uses `--link-linked` (#2563eb / #6ea8fe); it is neither the blocked, priority nor accent colour |
| AC-3 | met | One button; `class:linked={!blocked && linked}`; name is `blockedTip` when blocked; TaskRow.test "shows only the blocked glyph…" |
| AC-4 | met | The blocked glyph is the slashed circle and the others are the chain. Names are "Blocked by N task(s)" and "Linked to N task(s)". TaskRow.test checks both the shape and the names. |
| AC-5 | met | `.row.done .link:not(.quiet) svg { opacity: .5 }` matches the priority dot's `.row.done .priority:not(.quiet) circle { opacity: .5 }` |
| AC-6 | met | The glyph click calls `onlink(row)`. TaskList `linkFromRow` does `closeBelow()`, sets `selectedId` and calls `linking.toggle`. CalendarGrid `linkFromRow` calls `select(day, id)` then toggle. |
| AC-7 | met | The glyph renders whenever `full`. With no links it gets `.quiet`, which the existing `.row:hover/.selected .quiet` rule shows. It is not rendered on unselected compact rows. |
| AC-8 | met | It reuses the existing LinkPopover and optimistic flow, which are unchanged. There is e2e coverage in link-click.spec. |
| AC-9 | met | `Linking.toggle` closes when the id matches. `Popover` `inside={isLinkToggle(t, anchor)}` stops the pointerdown from closing and reopening it. Clicking another row's glyph moves the popover. linking.test.ts and Popover/LinkPopover tests cover it. |
| AC-10 | met | The click handler calls `stopPropagation` and does not call onselect, onexpand or onedit. TaskRow.test covers it. |
| AC-11 | met | `l` goes through `openLink`, which only gained the `known` guard. links.spec.ts was adjusted. |
| AC-12 | met | CalendarGrid.svelte `case "l"` calls `openLink`, which anchors to the selected row's `li`. It renders `<LinkPopover day={view.focused}>`. |
| AC-13 | met | DayCell forwards `onlink`, and CalendarGrid passes `linkFromRow(c.date, …)` to live cells. The peek cell keeps NOOP, so there is no link glyph interaction there. |
| AC-14 | met | `full` is false for unselected compact rows, so the glyph does not render. It does render when selected. |
| AC-15 | met (as revised) | The `$effect.pre` closes the popover when `linkTask` goes away. The `shownPeriod` effect calls `linking.close()`. |
| AC-16 | met | `{ keys: ["l"], label: "link" }` was added to the calendar hints. |
| AC-17 | met | Both tokens are defined in `:root` and in the dark block. I did not measure the contrast ratios. #e11d48 on white is about 4.7:1 and #6ea8fe and #fb7185 on dark are well above 3:1, but the selected and hover backgrounds are unchecked. |

Edge cases: all are handled. Clicking a glyph while editing runs `end("none")`, then `onlink`, with `preventDefault` on mousedown. A blank title deletes the task and the `known` guard makes `onlink` a no-op. `L` is untouched.

Non-goals: none implemented. The link model, API and popover contents are unchanged, there is no third glyph state, no "Add link" control and no glyph on compact rows. Priority dot colours and the Dock badge are unchanged.

Scope creep: none user-visible. The one addition is the accessible name "Linked to N task(s)" and the empty-state "Link task". The spec requires a name that states the state ("Linked…") and the `l` key in the tooltip, and the tooltip does that ("<name> · link (l)"). The `Popover` `inside` prop, `Linking` and `known()` are internal seams. docs/design.md was updated to match.

Deviations in implementation-notes:
- Slice E1 removed the TaskRow blank-title guard on the notes glyph and moved it into the view's `known` check. Behaviour is unchanged, and the notes-glyph e2e blank-title case still covers it. It is not a user-visible change.
- The AC-15 revision is recorded in settled.md.
- Nothing else changes user-visible behaviour.

## Findings
### SPEC-1 [minor] AC-17 contrast against selected-row and hover backgrounds was not verified
- Where: /Users/nacx/src/git-worktrees/dayplan-link-ui/ui/src/styles/tokens.css:85-86,116-117
- Rule: spec AC-17 (at least 3:1 against the row, selected-row and hover backgrounds, in both themes)
- Evidence: the tokens are defined for both themes, but I found no test or note that computes the ratios. The e2e tests I sampled check token usage, not contrast.
- Fix: confirm by computing the ratios of #e11d48 and #2563eb against the light selected and hover backgrounds, and of #fb7185 and #6ea8fe against the dark ones. If any is under 3:1, adjust the token.

## Learnings candidates
- none
