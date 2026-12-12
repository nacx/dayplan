## Reviewer: UI
## Scope checked
I read the diff range for the `ui/` tree: `RepeatPopover`, `TaskRow`, `TaskList`, `CalendarGrid` and `DayCell`. I compared them against the `abstractions.md` UI components table, `conventions.md` (Styling, Popover keys), `tokens.css`, `Popover.svelte` and `LinkPopover.svelte`. I did not run the build, lint or tests. The generated `gen/` files, the store and `recurrence.ts` were not reviewed for UI concerns.

## Findings
### UI-1 [major] New sub-13px font-size literals added although the convention says to add a token first
- Where: `/Users/nacx/src/git-worktrees/dayplan-recurring-tasks/ui/src/lib/components/RepeatPopover.svelte` (`.head` 11px, `.now` 11.5px, `.days button` 11px, `.step button` 13px); `/Users/nacx/src/git-worktrees/dayplan-recurring-tasks/ui/src/lib/components/TaskRow.svelte` (`.cadence` `font-size: 11.5px`)
- Rule: `conventions.md` → Styling says "There is no token yet for sub-13px font sizes (11.5/12px literals in four components, reminders UI-2): add one before using more." It also says "never raw values".
- Evidence: this change adds literals in two more components. `tokens.css` still defines only `--text-sm` (13px) and larger. Spacing literals (`4px`, `6px`, `22px`, `5px`) also sit next to the `--space-*` uses.
- Fix: add a small-text token (for example `--text-xs`) in `tokens.css` and use it in the new code. Ideally migrate the existing literals in the same change.

### UI-2 [minor] Repeat glyph SVG and its stroke styling are duplicated
- Where: `RepeatPopover.svelte` (the `.now` svg and the `svg {}` rule); `TaskRow.svelte` (the `repeatGlyph` snippet and the `.cadence svg` rule)
- Rule: Component reuse (checklist item 1). `TaskRow` is "the single task renderer" in `abstractions.md`.
- Evidence: the same two `<path>` strings and the same stroke CSS appear in both components.
- Fix: extract a small `RepeatGlyph.svelte`, or export one shared snippet, so the two copies can't drift. Low urgency.

### UI-3 [minor] Tab cycling in the popover is hand-rolled and untested for one case
- Where: `RepeatPopover.svelte` (`cycle` and `keydown`)
- Rule: `conventions.md` → Popover keys says a popover whose focus sits on non-text elements must stop key propagation itself. The code does this, so there is no violation.
- Evidence: `Popover` is reused correctly. `cycle` filters on `c.tabIndex >= 0`, so the `tabindex="-1"` steppers are skipped. Whether Tab works from a roving radio when `kind` is null is unconfirmed. A manual check or a test of that case would confirm it.
- Fix: none required. Share the helper if a similar one exists elsewhere (for example in `ReminderPopover`).

## Learnings candidates
- The `abstractions.md` UI components table has no entry for `RepeatPopover` or for the `TaskRow` `repeat` and `onrepeat` props. Add them. Note that the popover reuses `Popover`, and that `TaskList` and `CalendarGrid` each own an `openRepeat`.
