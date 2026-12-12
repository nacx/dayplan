## Reviewer: UX
## Scope checked
Read spec.md and settled.md. Read NotesView.svelte and the TaskRow.svelte, App.svelte and actions.ts diffs. Read the docs/design.md notes section and grepped markdown.ts and the focus styles. I did not run the app or any CLI. This is a Web UI review, so I judged the code against the existing row and notes behaviour and against the spec.

## Findings
### UX-1 [minor] Rendered notes show no visible keyboard focus cue
- Where: ui/src/lib/components/NotesView.svelte:164 (`outline: none`); ui/src/lib/components/TaskRow.svelte (`.notes.editing::before` is the only rule-colour change)
- Rule: AC-1 (rendered notes hold keyboard focus after Shift+Enter); docs/design.md:17 ("No focus rings ... the caret is the cue").
- Evidence: The "caret is the cue" rationale holds for the raw textarea, which has a caret. The rendered view has no caret, and its outline is removed. The margin rule turns accent only while editing. After Shift+Enter, a keyboard user has no sign that Enter will now edit or that Esc will collapse the row. The row's own selection highlight stays the same, so the user can't tell whether focus is on the row or in the notes.
- Fix: Tint the margin rule on `.notes:focus-within::before` (for example a muted accent, or `--text-faint`). That keeps the no-rings design and gives a cue. Alternatively, confirm that the row's selected state visibly changes when focus moves into the notes. I could not run the app to check this.

### UX-2 [minor] Every task checkbox is named "Done"
- Where: ui/src/lib/markdown.ts:281
- Rule: Web UI accessibility checklist (labels).
- Evidence: Each `input.tick` gets `aria-label="Done"` whatever the item text. A screen reader browsing the rendered notes hears a list of identical "Done" checkboxes. Because they are `tabindex=-1` (settled), they are reachable only through the virtual cursor, where the missing item name matters most. The name "Done" is also the same whether the box is checked or not.
- Fix: Use the item text as the label, for example `aria-labelledby` pointing at the item's span, or `aria-label` set to the item text. Keep the checked state in `checked`.

## Learnings candidates
- none
