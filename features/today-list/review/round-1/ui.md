## Reviewer: UI
## Scope checked
I read the diff for `ui/` (a2971237..HEAD) in full for `TaskRow.svelte`, `Notice.svelte`, `TaskList.svelte`, `App.svelte` and `tokens.css`. I compared them with the brain's TypeScript conventions and UI catalogue, `settled.md`, and the reduced-motion handling in `ui/src/styles/tokens.css`. I did not run the build or the tests.
## Findings
### UI-1 [minor] Row and new-task-line styles are duplicated between TaskList and TaskRow
- Where: `/Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/components/TaskList.svelte:~300` (`.row`) and `/Users/nacx/src/git-worktrees/dayplan-today-list/ui/src/lib/components/TaskRow.svelte:259` (`.row`)
- Rule: Brain conventions, "Styling: component-scoped `<style>`, tokens only". This is polish, not a violation.
- Evidence: Both files declare the same `.row` padding, radius and line-height. The new-task `<li>` is built by hand twice in TaskList, once for the line below a row and once for the line at the end. Each copy repeats the same input markup, and the two `<form>` handlers differ only in how they submit. The row's glyph indent (`var(--glyph) + var(--space-3)`) is also recomputed in TaskList for `.new`. If the row layout changes, the two stay aligned only by hand.
- Fix: Extract a small `NewTaskLine` component, or a shared row-padding token, so the two copies can't drift. This can wait.
## Learnings candidates
- `abstractions.md` → UI components is stale. It still says `TaskList` "will grow into TaskRow". `TaskRow.svelte` and `Notice.svelte` now exist, and `keys.ts`, `prefs.ts` and `today.svelte.ts` are not catalogued. The new tokens (`--glyph`, `--grace`, `--dim`, `--focus`, `--notice`, `--surface-selected`) are covered by the existing "Design tokens" row.

Everything else I checked is fine.
- **Components:** no duplicate components were added. `TaskRow` is the single task renderer the catalogue planned.
- **Styling:** colours and sizes come from tokens, with light and dark values for the new ones. Component-scoped CSS is used throughout.
- **Motion:** only opacity and transform are animated, with the tokenised 120–160 ms durations. Reduced motion zeroes `--motion` and `--motion-fast`.
- **Accessibility:** the listbox and option roles are present, `aria-pressed` and `aria-expanded` are used, and the live region is always present.
- **UX:** there are no modals and no loading state. A rolled-back change shows the inline notice.
- **Narrow widths:** titles use `overflow-wrap: anywhere` and the notes field wraps.
- **Dependencies:** no new libraries were added.
