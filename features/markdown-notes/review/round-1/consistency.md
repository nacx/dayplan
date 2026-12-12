## Reviewer: consistency & duplication (CONS)
## Scope checked
I listed the units the diff adds in `ui/src` and `test/e2e`: `markdown.ts`, `openurl.ts`, `NotesView.svelte`, the TaskRow changes, and the e2e helpers and locators. I grepped the codebase for same-purpose code under other names. I checked the diff against `conventions.md` (styling tokens, helpers shared by two or more specs, `getByRole` name rules, the Svelte 5 patterns) and against `abstractions.md`. I did not find any imitation of a "Do NOT imitate" pattern.

## Findings
### CONS-1 [major] Notes e2e helpers and locators are copied across specs instead of living in `fixtures.ts`
- Where: `test/e2e/markdown-notes.spec.ts:35-70`, `test/e2e/notes-glyph.spec.ts:26-56`, `test/e2e/notes.spec.ts:43,56,69,87`, `test/e2e/command.spec.ts:66`, `test/e2e/keyboard.spec.ts:115,118`, `test/e2e/markdown-notes-perf.spec.ts:116-127`
- Rule: `conventions.md` Testing → E2E practice: "A helper used by two or more specs lives in `fixtures.ts` (`notesSaved`, `answers`)". Also the "API seeding" rule (`rpc`/`seedTask`/`SEED` in `fixtures.ts`).
- Evidence:
  - `seedNotes` exists twice. `notes-glyph.spec.ts:27` was already there. `markdown-notes.spec.ts:40` is a new variant of it, built on a new `setNotes` that does the same `rpc(page, "UpdateTask", { clientId: SEED, task: { id, notes }, updateMask: "notes" })`.
  - The `disclosure(row)` locator (`getByRole("button", { name: "Notes", exact: true })`) is defined in both `notes-glyph.spec.ts:39` and `markdown-notes.spec.ts:68`. It is written inline in `notes.spec.ts:56,69`.
  - The rendered-notes locator `getByRole("group", { name: "Notes", exact: true })` has two named helpers, `renderedNotes` (`notes-glyph.spec.ts:54`) and `rendered` (`markdown-notes.spec.ts:58`). It is also written inline in `notes.spec.ts:43,87`, `command.spec.ts:66`, `keyboard.spec.ts:115,118` and `markdown-notes-perf.spec.ts:126`.
  - The perf spec also seeds notes by an inline `rpc("UpdateTask", …)` (line 117).
  - That makes 3 or more near-copies, and the design didn't extract them.
- Fix: add `seedNotes(page, title, notes, day?)` (including `setNotes`), `renderedNotes(scope)`, `notesField(scope)` and `disclosure(row)` to `test/e2e/fixtures.ts`, or to `calendar.ts` for the locators. Migrate the copies. Because the glyph's name "Show notes" contains the disclosure's name, centralising the exact-match locators also keeps that collision fixed in one place.

### CONS-2 [minor] The raw-field mono font size is a raw value and the `17px` check width is repeated
- Where: `ui/src/lib/components/TaskRow.svelte` `.field` (`font-size: 12px`) and `.notes` (`calc(17px + var(--space-3))`, `calc(17px + 6px)`, `calc((17px - var(--glyph-stroke)) / 2)`)
- Rule: `conventions.md` Styling: "use plain CSS with the tokens in `tokens.css`, never raw values".
- Evidence: the `17px` check width appears in the new `.notes` rules. I did not check whether TaskRow already has a token for the check column, so I can't say whether this repeats an existing value or is only a raw literal.
- Fix: if a token or a shared constant for the check column exists, use it. Otherwise add one, and add a `--text-xs` for 12px if that size is used elsewhere. `--font-mono` was extracted correctly and the `kbd` rule was migrated to it, which is the right pattern.

## Learnings candidates
- E2E helper sharing: add a note that when a feature rewrites assertions across several existing specs (here `notes.spec.ts`, `notes-glyph.spec.ts`, `keyboard.spec.ts`, `command.spec.ts`), the notes locators and `seedNotes` go to `fixtures.ts` in the same change.
- `abstractions.md` gaps: it has no entries for `markdown.ts` (`renderNotes`, `toggleTask`, `hasNotes`), `openurl.ts` (`linkTarget`, `setOpener`, `openExternal`, `UrlOpener`), `NotesView`, or the new `saveNotes(session?)` and "no session = its own undo step" rule. Add them in the learn phase.
