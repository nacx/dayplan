## Reviewer: UI
## Scope checked
I read the UI diff for ca09ddf..HEAD: ReminderPopover, MiniCalendar, and the reminder parts of TaskRow, TaskList, CalendarGrid, DayCell and App. I compared them with the brain's UI components catalogue and the frontend conventions, and with tokens.css and the sibling components (LinkPopover, TaskLinks). Review only, no commands run beyond reading and grep, and I did not run the app or the tests.

## Findings
### UI-1 [minor] Bell SVG markup is copied into two components
- Where: ui/src/lib/components/TaskRow.svelte (`{#snippet bell()}`), ui/src/lib/components/ReminderPopover.svelte (`{#snippet bell()}`)
- Rule: Component reuse (checklist 1); abstractions.md → UI components lists no shared icon component.
- Evidence: Both files define the same two-path 14×14 bell glyph. The two copies can drift apart. MiniCalendar's chevrons and TaskRow's other glyphs are also inline, so this is a small, consistent-with-the-project duplication and not a blocker.
- Fix: Optionally extract a tiny `BellGlyph.svelte`, or leave it. If it stays, catalogue the reminder components.

### UI-2 [minor] Literal sizes and radii in the new styles instead of tokens
- Where: ui/src/lib/components/ReminderPopover.svelte (`border-radius: 7px` and `5px`, font sizes `12px`, `12.5px` and `11.5px`, `width: 250px`), ui/src/lib/components/MiniCalendar.svelte (`border-radius: 5px`, cells `26px`/`24px`/`20px`, font sizes `10px`, `11.5px` and `12px`)
- Rule: conventions.md → TypeScript/frontend → Styling: "plain CSS with the tokens in tokens.css, never raw values".
- Evidence: Colours, spacing and glyph sizes use tokens, and the new tokens `--chip` and `--surface-selected` are used correctly. The raw literals are mostly font sizes (`11.5px`, `12px`) and small radii. `11.5px` already appears in TaskRow, TaskLinks and LinkPopover, so the project already tolerates it, and `--text-sm` is 13px with no smaller token. I would raise it only if you want strict adherence.
- Fix: Optionally add `--text-xs` and a small-radius token and use them across these components. Otherwise leave as is.

## Learnings candidates
- abstractions.md → UI components is stale for this feature. It has no entries for `ReminderPopover`, `MiniCalendar`, the `ShellBridge` seam (`ui/src/lib/shell.ts`), `Minute` (`minute.svelte.ts`) or the reminder chip/bell in `TaskRow`. Add them in the learn phase.
- The brain has no token for the sub-13px font sizes (`11.5px` and `12px` appear in four components).

I found no blocking issues. The reminder picker reuses the shared `Popover`, `Hints` and the `kbd` style, and it follows the `LinkPopover` interaction pattern. Controls are keyboard reachable and carry accessible names (the option roles are on the chips and the controls have `aria-label`s), and the picker has `max-width: 100%`. Empty and error states are covered: a missing reminder shows "Add reminder" or a bell, and notifications being off shows the hint. No loading state is needed, which matches the "never show a loading state" tenet. I did not check narrow-window overflow by running the app. The only reason to suspect it is the fixed 7-column calendar grid at 26px per cell, inside a picker capped at `max-width: 100%`.
