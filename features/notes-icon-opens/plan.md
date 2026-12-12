# Plan: Open notes by clicking the notes icon
Branch: notes-icon-opens · Worktree: /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens

Green = `make ui-build` (fresh worktree, once) then `make lint`, `make test`, `make test-e2e`, and `make check` with a clean tree (project.md → Toolchain).

## Slice 0 — Contracts
- Goal: the glyph's markup contract from design.md → "Interfaces & contracts", with **no click behaviour yet**. The glyph becomes `<button type="button" class="glyph notes-glyph" aria-label="Show notes" aria-expanded={expanded} title="Notes (⇧↩)" tabindex="-1">`. It has no `onclick` yet, so a click still bubbles to the row and selects it, as today. Existing tests move to the new contract so the suite stays green.
- ACs: none (contract only)
- Files:
  - modify `ui/src/lib/components/TaskRow.svelte`: the glyph markup, the header comment (~line 21) and the `onexpand` doc comment
  - modify `test/e2e/notes.spec.ts`: glyph locators `img "Has notes"` → `button "Show notes"` (:44, :63, :86, :90); disclosure locators gain `exact: true` (:64, :75)
  - modify `test/e2e/keyboard.spec.ts:114` and `test/e2e/command.spec.ts:64`: glyph locator → `button "Show notes"`
  - modify `ui/src/lib/components/TaskRow.test.ts` only if it queries the glyph as `img`
  - create `test/acceptance/notes-icon-opens/README.md`: AC-1 to AC-7, each tested in e2e (`test/e2e/notes-glyph.spec.ts`)
- Done when: lint, unit tests and e2e pass; `make check` is clean.

## Slice 1 — Click the glyph to toggle the notes
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7
- Files: modify `ui/src/lib/components/TaskRow.svelte`:
  - the glyph's `onclick={(e) => { e.stopPropagation(); onexpand(); }}`
  - option A CSS: `.notes-glyph` joins the 3px padding / −3px margin / radius hit-area rule, and `.notes-glyph:hover { background: var(--surface-hover); color: var(--text); }`
  - modify `ui/src/lib/components/TaskRow.test.ts`
- Reuse: `onexpand` → `TaskList.expand` / `CalendarGrid.expand`; the priority-dot button idiom and hit-area CSS; the `notesField` save on unmount.
- Unit tests to add (TaskRow.test.ts):
  - The glyph is a button named "Show notes" with `aria-expanded` following `expanded`.
  - A click calls `onexpand` once, and calls neither `onselect` nor `onedit`.
  - There is no glyph when the task has no notes.
- Acceptance tests to turn green: e2e `test/e2e/notes-glyph.spec.ts` (written by the test writer after slice 0), AC-1 to AC-7.
  - If the title-editing edge case (design → Risks) fails in WebKit, commit the title explicitly before toggling. Keep it inside TaskRow.
- Done when: lint, unit tests and e2e pass; `make check` is clean. Launch the installed app (`make build`, open `bin/dayplan.app`), click a notes glyph, and see it toggle.
- Depends on: 0

## Expected-failing tracker
All ACs green at 9947ad3.
| AC | Turned green in slice |
|---|---|
| AC-1 | 1 |
| AC-2 | 1 |
| AC-3 | 1 |
| AC-4 | 1 |
| AC-5 | 1 (the name is from slice 0; the expanded state after a click needs slice 1) |
| AC-6 | 1 |
| AC-7 | 0 (already holds; a regression guard) — green since 36e4f8d |
