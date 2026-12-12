## Reviewer: spec compliance
## Scope checked
I checked the diff 0253546..HEAD against spec.md, settled.md and implementation-notes.md. I read the TaskRow.svelte changes in full and the notes-glyph e2e and unit test list. I read checks.md from round 3 but did not re-run any commands.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `TaskRow.svelte:407-420` glyph `onclick` calls `onexpand()` outside editing. It is the same handler path as the disclosure (`:433-446`), so the row is selected, expanded, and the caret goes to the notes. |
| AC-2 | met | The second click calls `onexpand()` again, which collapses the row through the same path as the disclosure. The notes save through the existing autosave. e2e coverage is in `test/e2e/notes-glyph.spec.ts`. |
| AC-3 | met | The parent owns the single expanded ID and the glyph reuses `onexpand`, so only one row stays expanded. |
| AC-4 | met | `stopPropagation` keeps the click from reaching the row's `click` handler, which starts a title edit. No field is changed. |
| AC-5 | met | `:407-414` renders `<button aria-label="Show notes" aria-expanded={expanded} title="Notes (⇧↩)">`. The name differs from the disclosure's "Notes". |
| AC-6 | met | The glyph renders when `full = !compact \|\| selected` (`:145`). That covers the wide week column and a selected compact row, and the toggle path is the same. |
| AC-7 | met | The disclosure, Shift+Enter and Esc code is untouched. The e2e locators were only retargeted to the new names. |

Edge cases:
- **Title being edited:** this is met. Collapsed, the click calls `end("notes")`, which commits and opens like Shift+Enter. Expanded, it commits and then collapses. A blank title skips the toggle, because the commit deletes the task. This matches settled item 8.
- **Click right after a drag:** this is met by parity. The disclosure and the other glyphs also call `stopPropagation` without checking `dragged`, so behaviour is unchanged.
- **Rows without notes, and compact unselected rows:** these are met. The `{#if task.notes && full}` condition is unchanged.

Non-goals: none were implemented. The glyph has `tabindex="-1"`, so it is not a Tab stop. The disclosure and the glyph's display conditions are unchanged. No "add notes" affordance was added.

Scope creep: none. The hover pad, the text colour and the tooltip are the design-chosen option A (settled item 6). The `notesSaved` export in `fixtures.ts` is test-only.

Deviations in implementation-notes.md: the blank-draft branch and the editing-while-expanded branch follow the spec's edge case and are consistent with settled item 8. None changes user-visible behaviour without a settled decision.

## Findings
No findings.

## Learnings candidates
- none
