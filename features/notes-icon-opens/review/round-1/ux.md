## Reviewer: UX
## Scope checked
I read the spec, design and settled.md. I read the TaskRow.svelte diff (markup, handlers, CSS) and compared the new glyph with the existing disclosure, priority dot and delete button in the same file. I did not run the app or the CLI. This is a web UI change with no CLI or API surface, so the review is static.
## Findings
No findings.
- Naming and states: the glyph is named "Show notes" and the disclosure keeps "Notes", so AC-5 holds. Both buttons carry `aria-expanded`. The tooltip "Notes (⇧↩)" follows the delete button's "Delete (⌘⌫)" convention.
- Keyboard and rest state: `tabindex="-1"` matches the other row glyphs and the settled decision. Rest colour is unchanged (`--text-faint`). Hover adds the shared pad and text colour, reusing the `.quiet` and `.priority` pattern.
- Click handling: `stopPropagation` and `onexpand` mirror the disclosure handler. The title-edit edge case is handled through `mousedown` `preventDefault` and `end("notes")`, as settled.
## Learnings candidates
- none
