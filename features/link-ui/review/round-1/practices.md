## Reviewer: PRAC (correctness & best practices)
## Scope checked
Diff ca09ddf..HEAD (98ca091) in /Users/nacx/src/git-worktrees/dayplan-link-ui: `ui/src/lib/linking.svelte.ts`, `Popover.svelte`, `LinkPopover.svelte`, `TaskRow.svelte`, `TaskList.svelte`, `CalendarGrid.svelte`, `DayCell.svelte`, `tokens.css`, the unit tests, and the e2e fixtures/spec changes. To judge them I also read `stores/tasks.svelte.ts` (`remove`, `#intent`, `#push`, `linksOf`, `blocked`), `view.svelte.ts` (`focusDay`, `periodOf`) and `day.ts` (`monthGrid`). I checked the diff against the typescript stack Review checklist and `settled.md`. I ran these read-only in the worktree: `ui: npm run check` (svelte-check: 560 files, 0 errors, 0 warnings), `ui: npm run format:check` (clean), `test/e2e: npm run check` and `format:check` (clean). I did not rerun Go lint or buf, because the diff doesn't touch Go or protobuf.

These are the bug scenarios I checked and found safe:
- **Deleting a blank title by clicking during an edit.** Clicking the glyph or the notes glyph while the title is blank deletes the task. That path now depends on `known()` instead of the row's old `blank` check. It holds because `store.remove` goes through `#intent` → `#push` → `#render`, which updates `store.tasks` synchronously. By the time `linkFromRow` or `expand` runs, the task is already gone.
- **A period change closing a just-opened popover.** In month view, `linkFromRow` calls `focusDay`, which could change the period and make the `$effect.pre` close the popover right after it opens. This can't happen: the glyph only renders on a selected compact row, and the selected row is always in the focused cell. The focused cell is always in the shown month and can't be a dimmed cell. In week view, `focusDay` within the week leaves the period unchanged.
- **Pressing a glyph while the popover is open.** On the popover's own row, `inside` claims the pointerdown and the click then toggles the popover closed. On another row's glyph, the pointerdown closes the popover and the click toggle then opens it on that row. Both behave as intended.
- **Finding the anchor in CalendarGrid.** `openLink` takes `li[aria-selected="true"]` from the live page. Only one rendering can match, because DayCell's `selected` is `focused && task.id === selectedId` and only one cell is focused.
- **Esc while the popover is open in CalendarGrid.** Popover's keydown stops propagation, and CalendarGrid's window handler skips text fields and events whose default was prevented. An expanded week doesn't also collapse.
- **The new `$effect.pre` blocks.** `linking.close()` only writes state and never reads it, so they can't loop.

## Findings
### PRAC-1 [minor] `known()` is checked twice on CalendarGrid's ID entry points
- Where: /Users/nacx/src/git-worktrees/dayplan-link-ui/ui/src/lib/components/CalendarGrid.svelte:101-127 (`edit`, `expand`, `linkFromRow`)
- Rule: Check 5, simplification (needless complexity)
- Evidence: `select(day, id)` already returns early on `!known(id)`. `edit`, `expand` and `linkFromRow` each check `if (!known(id)) return;` themselves and then call `select`, so the store is looked up twice. The behavior is correct, because each caller has to stop before its own side effect (`editingId`, `expandedId`, `linking.toggle`), but the guard is duplicated.
- Fix: Have `select` return a boolean, e.g. `function select(day, id): boolean { if (!known(id)) return false; …; return true; }`, and make the callers `if (!select(day, id)) return;`. Or leave it as is and accept the extra lookup.

### PRAC-2 [minor] Over-long lines in the header comments that prettier won't re-wrap
- Where: /Users/nacx/src/git-worktrees/dayplan-link-ui/ui/src/lib/components/TaskList.svelte:27 (diff line "for the bar, then clears the bar) so a few presses always end at the empty bar, Cmd+Backspace deletes, and Alt+↑/↓ move the selected task up or down past the next") and /Users/nacx/src/git-worktrees/dayplan-link-ui/ui/src/lib/components/TaskRow.svelte:22 ("the link popover on the row), a notes glyph when it has notes (a button, named \"Show notes\", that expands or collapses the row")
- Rule: Project formatting (100-column prose in the surrounding header comments)
- Evidence: Both edited lines run well past the width that the neighbouring lines of the same comment keep. prettier doesn't reflow HTML comments in `.svelte` files, so `format:check` passes anyway.
- Fix: Re-wrap both comment paragraphs to the surrounding width.

### PRAC-3 [minor] The attribute spread is roundabout for a static attribute
- Where: /Users/nacx/src/git-worktrees/dayplan-link-ui/ui/src/lib/components/TaskRow.svelte (link button, `{...{ [LINK_TOGGLE]: "" }}`)
- Rule: Check 5, simplification
- Evidence: The spread builds an object on every render only so the constant can be reused. Writing `data-link-toggle` directly would also work. The real coupling to keep is between the constant and `isLinkToggle`/the tests, and the spread does keep that single source of truth.
- Fix: Optional. Either keep it as is, or write `data-link-toggle` literally with a comment pointing at `LINK_TOGGLE`. Polish only.

No blocking or major findings.

## Learnings candidates
- none
