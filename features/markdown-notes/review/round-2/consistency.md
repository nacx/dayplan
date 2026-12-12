## Reviewer: consistency & duplication (CONS)
## Scope checked
I read the round-2 diff (6adb42f..HEAD): fixtures.ts, NotesView.svelte and its test, the e2e specs and the ADR 0001 amendment. I grepped test/e2e and ui/src for notes locators, UpdateTask seeding helpers and contextmenu handling. I did not re-raise anything in settled.md.
## Findings
### CONS-1 [minor] Notes locators are duplicated across e2e specs, not all moved to the new fixtures
- Where: test/e2e/notes.spec.ts:30,70; test/e2e/keyboard.spec.ts:110; test/e2e/command.spec.ts:59,89; test/e2e/notes-glyph.spec.ts:36-38
- Rule: shared e2e helpers live in fixtures.ts (header comment, test/e2e/fixtures.ts:17-19).
- Evidence: this round adds `notesField`, `renderedNotes` and `disclosure` to fixtures.ts. Four other specs still build `getByRole("textbox", { name: "Notes" })` inline, and these calls are not exact-match. The glyph locator `getByRole("button", { name: "Show notes" })` is a local helper in notes-glyph.spec.ts but is written inline in notes.spec.ts, command.spec.ts and keyboard.spec.ts. That makes about 5 copies of the textbox locator and 6 or more of the glyph locator.
- Fix: this is optional. Either switch those specs to `notesField(page)`, or move `glyph(row)` into fixtures.ts as well. Neither is needed for this change.
### No other findings
- The new `contextmenu` handler in NotesView.svelte is the only context-menu handling in ui/src, so it duplicates nothing.
- Its naming matches the neighbouring `click`, `auxclick` and `keydown` handlers.
- `setNotes` and `seedNotes` reuse `rpc` and `seedTask`. Their `UpdateTask` call is the only direct `UpdateTask` RPC in test/e2e that sets notes.
- No existing abstraction is bypassed, and the ADR 0001 amendment is consistent with the ADR format.
## Learnings candidates
- none
