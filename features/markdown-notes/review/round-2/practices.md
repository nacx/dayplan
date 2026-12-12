## Reviewer: correctness & best-practices (PRAC)
## Scope checked
I reviewed `6adb42f..HEAD` (cc73643) in /Users/nacx/src/git-worktrees/dayplan-markdown-notes. That covers NotesView.svelte (the contextmenu handler and the Space-on-link fix), the NotesView.test.ts additions, the new e2e fixture helpers (setNotes, seedNotes, renderedNotes, notesField, disclosure) and the specs that now use them, and the amendment note in ADR 0001. I checked them against the typescript stack review checklist, settled.md and the round-1 verdict (FX-3). I also checked the Wails v3.1.0 runtime file `contextmenu.ts` in the module cache to confirm the fix works with it. I ran `make lint` in the worktree: it exits 0 and the tree is still clean.

## Findings
### PRAC-1 [minor] The new notes locators are only partly adopted in the specs this diff touches
- Where: test/e2e/notes.spec.ts:30, test/e2e/notes.spec.ts:70, test/e2e/command.spec.ts:59, test/e2e/command.spec.ts:89, test/e2e/keyboard.spec.ts:110
- Rule: Principle 5 of the brief (simplification: code an existing helper already provides). The comment on the helpers in test/e2e/fixtures.ts says role names match substrings, so the "Notes" names must match exactly.
- Evidence: The diff adds `notesField(scope)`, which looks up `getByRole("textbox", { name: "Notes", exact: true })`, and switches notes-glyph.spec.ts to it. The other three specs edited in the same diff still build `page.getByRole("textbox", { name: "Notes" })` without `exact`, which is the substring match the fixture comment warns about. Nothing fails today, because no other textbox has a name containing "Notes". But once one does, those locators would match two elements and Playwright would raise a strict-mode error.
- Fix: Replace those five locators with `notesField(page)`.

Other things I checked that came out correct:
- **Space on a focused link (FX-3, problem 2):** Space now gets `preventDefault` and `stopPropagation`, so it does nothing visible and TaskList's Space doesn't run. Enter still activates the link natively and reaches the click path. The comment now matches the behaviour. The unit test checks both return values and that `onopen` isn't called.
- **Context menu over a link (FX-3, problem 1):** `contextmenu` runs on the notes root in the bubble phase, before Wails' window-level listener (`contextmenu.ts:19`). Wails' `auto` mode only ever calls `preventDefault` and never undoes it, so suppressing the menu on links holds in release builds. Text outside links keeps the native menu, so copying still works. `linkOf` limits the check to links inside the root.
- **`seedNotes`:** it now skips `setNotes` when the notes are empty. Every call site passes non-empty notes, so nothing behaves differently.
- **Test assertion:** the non-null `!` in NotesView.test.ts:163 follows the existing test pattern (TaskRow.test.ts:252,267 and links.test.ts:36).

## Learnings candidates
- none
