## Reviewer: correctness & best-practices
## Scope checked
I reviewed diff 0253546..HEAD in /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens. I read all of `ui/src/lib/components/TaskRow.svelte` (glyph markup, `end`, `click`, the focus and drag wiring), `TaskRow.test.ts`, the new `test/e2e/notes-glyph.spec.ts`, the changed locators in the notes, keyboard and command specs, and how the parents handle a commit and a toggle (`TaskList.svelte` commit/edit/expand at :164-187 and :319, `CalendarGrid.svelte` commit at :240). I checked the change against the Review checklist in `stacks/typescript.md`, and against `spec.md`, `design.md` and `settled.md`. I ran `make lint` in the worktree: exit 0, no violations (golangci, buf, svelte-check and prettier for the UI, tsc and prettier for the e2e specs). The tree is still clean afterwards.

## Findings
### PRAC-1 [major] A glyph click during a title edit on an already-expanded row doesn't collapse the row
- Where: `/Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte:411-414` (`if (editing) end("notes"); else onexpand();`)
- Rule: spec.md, Behaviour: "A click on the notes glyph does exactly what a click on the disclosure does: it selects the row and toggles its expansion". AC-5: the glyph reports its expanded state, so it is a toggle.
- Evidence: Starting an edit doesn't collapse the row. `TaskList.edit` (`TaskList.svelte:164-168`) only sets `editingId`, so a row can be expanded and in title edit at the same time.
  - Failure scenario: click the glyph so the notes open. Click the title, which calls `onedit` and leaves the row expanded. Click the glyph again.
  - While editing, `mousedown` is prevented and the click calls `end("notes")`. `commit(…, "notes")` then sets `expandedId = task.id` (`TaskList.svelte:178-181`; `CalendarGrid.svelte:248-250` does the same).
  - Result: the row stays expanded, even though the button said `aria-expanded="true"` and the user clicked it to close. The notes textarea doesn't take focus either: `notesEl` doesn't change, so the focus effect doesn't run again, and the roving-focus effect focuses the row.
  - The disclosure behaves differently in the same state: its mousedown blurs the input (`onblur` → `end("none")`), then its click toggles the row closed. So the two targets disagree.
  - `settled.md` settles routing the edit case through the Shift+Enter path. Its reason (the layout shift on blur) is about the collapsed case and doesn't cover this one. The e2e edge-case test (`notes-glyph.spec.ts:254`) only covers a collapsed row.
- Fix: keep the `mousedown` prevention and choose the path from `expanded`:
  ```ts
  if (editing) {
    if (expanded) { end("none"); onexpand(); } else end("notes");
  } else onexpand();
  ```
  `end("none")` commits the title and `onexpand()` then toggles the row closed. The notes field unmounts and saves through `notesField`. Add a unit case (`editing` and `expanded` true: expect `oncommit(draft, "none")` and `onexpand` once). Optionally add an e2e step: expanded row → edit title → glyph click → collapsed, title saved.

## Learnings candidates
- A row can be in title edit and expanded at the same time (`edit()` doesn't collapse). Any control that "toggles" the row while editing has to handle the expanded case, not only the Shift+Enter "open" path. This is worth recording in the brain's TaskRow/abstractions notes, because the Shift+Enter commit path can only open the row, never close it.
