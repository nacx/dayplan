## Reviewer: consistency & duplication
## Scope checked
I read the full diff 0253546..HEAD (TaskRow.svelte and its test, the e2e specs, the acceptance README) against conventions.md. I grepped the TaskRow buttons and the e2e helpers (`notesSaved`, `seedNotes`, `writes`, `saved`) across `test/e2e`, and searched for stale "Has notes" references. I did not run the test suite.

## Findings
### CONS-1 [major] `notesSaved` is copied verbatim into a second e2e spec
- Where: /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/notes-glyph.spec.ts:52-64 (original at test/e2e/notes.spec.ts:22-33)
- Rule: Duplication threshold (two or more near-copies means extract). conventions.md, E2E practice: shared e2e helpers belong in `fixtures.ts`.
- Evidence: The 12-line `notesSaved(page)` helper is identical in both files. It counts UpdateTask requests and responses and polls until they match. `fixtures.ts` already holds comparable shared helpers (`answers`, `rpc`, `seedTask`), and `edit.spec.ts:22` has a similar `saved`.
- Fix: Export `notesSaved` from `test/e2e/fixtures.ts` and import it in both specs, deleting both local copies. `notes.spec.ts` is already touched in this diff.

### CONS-2 [minor] Unit-test props factory, and an e2e write counter that duplicates `answers`
- Where: /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.test.ts:101-129 and /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/notes-glyph.spec.ts:66-80
- Rule: The helper-extraction guideline: share helpers within a stack where they are generic.
- Evidence: `glyphRow` builds the full props object. `TaskRow.test.ts` has an earlier describe block that probably builds similar props. I did not confirm how much they overlap. `writes()` counts requests across a list of write RPCs in this spec only, and `fixtures.ts` has `answers(page, rpc)`, which counts answered calls to a single RPC. The two count different things, so this is not a clear duplicate.
- Fix: If the earlier describe block has a props builder, reuse it. If `writes` is needed by another spec later, move it to `fixtures.ts`.

### CONS-3 [minor] Doc comment line wrap in `TaskRow.svelte`
- Where: /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte:21-24
- Rule: Prettier, print width 100 (conventions.md, Tooling).
- Evidence: The edited header comment ends with a short orphan line ("button. It is an option of the"), which suggests it was not reflowed after the edit.
- Fix: Reflow the paragraph.

Checked with no problem found: The new glyph button follows the same pattern as the sibling controls (`tabindex="-1"`, the shared `.quiet`/`.priority` padding and hover CSS, token-only styling). It calls `end("notes")` and `onexpand` rather than adding new logic. The "Has notes" locators are all migrated.

## Learnings candidates
- Add "an e2e polling helper used by two or more specs lives in `fixtures.ts`" to the E2E practice section. `notesSaved` shows the gap.
- The existing note that a new ARIA name must be checked against existing locators held here. "Show notes" is a substring match for "Notes", and the author switched the existing disclosure locators to `exact: true`.
