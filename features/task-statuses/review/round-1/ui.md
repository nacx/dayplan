## Reviewer: UI
## Scope checked
I read the UI diff `ca09ddf..HEAD` in `/Users/nacx/src/git-worktrees/dayplan-task-statuses/ui`. That covers StatusMenu, StatusGlyph, the Popover and TaskRow changes, and the picker wiring in TaskList and CalendarGrid. I compared these against `abstractions.md` → UI components and `settled.md`. I did not run lint, tests or the app.

## Findings
### UI-1 [minor] StatusMenu re-declares the row check's CSS
- Where: `ui/src/lib/components/StatusMenu.svelte:112-145`. The original is in `TaskRow.svelte`, around lines 869-905.
- Rule: `abstractions.md` → UI components: TaskRow is the single renderer of the check glyph. The design system says to use tokens, not copied values.
- Evidence: The menu has an inert `.check` that copies the row check's look. It repeats the 17px size, the 5px radius, the 1.75px "doing" border, the dashed muted waiting style and the done fill. The row and the menu now have to be kept in step by hand. StatusGlyph already holds the shared SVG, but the border and box styling is still duplicated.
- Fix: Move the check box styling into one place, for example a `StatusCheck` presentational component or shared `:global` rules. TaskRow and StatusMenu would both use it. It can wait for a later cleanup, since nothing is wrong today.

### UI-2 [minor] Picker open and close wiring is copied between TaskList and CalendarGrid
- Where: `ui/src/lib/components/TaskList.svelte` and `ui/src/lib/components/CalendarGrid.svelte`.
- Rule: TypeScript stack checklist: reuse existing components, and don't copy logic between containers.
- Evidence: Both files have the same `statusing` state, the same `pressedOn` capture trick, the same `$effect.pre` that closes the picker, the same `statusTask` derivation and the same `<StatusMenu … actions.setPhase>` block. Only the lookup of the row and anchor differs.
- Fix: If a third caller appears, pull this into a small helper or a `StatusPicker` wrapper. It is acceptable now, because each container owns its own selection model.

### UI-3 [minor] Hard-coded sizes in the new styles
- Where: `ui/src/lib/components/StatusMenu.svelte:105` (`padding: 5px … 8px`), `StatusMenu.svelte:115-123` (17px, 5px, 1.75px), `Popover.svelte` (menu `border-radius: 10px`).
- Rule: Design tokens in `ui/src/styles/tokens.css`: space, radius and glyph values come from there.
- Evidence: These px values sit next to `--space-*`, `--radius` and `--glyph-stroke`. The 17px, 5px and 1.75px values mirror TaskRow, which already hard-codes them, so this is consistent with the existing code. I did not check `tokens.css` for a matching token.
- Fix: Use tokens where a matching one exists. Otherwise leave as is.

## Learnings candidates
- `abstractions.md` → UI components has no entries for `StatusMenu` or `StatusGlyph`. Popover also now takes `role: "dialog" | "menu"` and `restore`, and it follows an anchor through ancestor transitions. Add all of this to the catalogue.
