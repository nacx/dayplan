# Round 1 verdict: FIX
Two problems hold up when checked against the code. First, clicking the glyph while the title is being edited on a row that is already expanded leaves the row open. The spec says the glyph toggles "exactly like the disclosure", so this is a spec gap. Second, an e2e helper is copied word for word into a second spec. Checks pass apart from one e2e failure in priority.spec.ts, which settled.md already records as a known flake (settled item 9) and which passes when run alone. That failure does not block the round.

## Fix brief

### FX-1 (from PRAC-1) The glyph does not close an expanded row while the title is being edited
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte`, in the notes glyph's `onclick` (about line 405): `if (editing) end("notes"); else onexpand();`
- **Problem:** A row can be expanded and have its title in edit mode at the same time. `TaskList.edit` (TaskList.svelte:164) and `CalendarGrid.edit` (CalendarGrid.svelte:210) set `editingId` but never clear `expandedId`. In that state, a glyph click calls `end("notes")`. The parent's `commit(..., "notes")` then sets `expandedId = task.id`, so the row stays open even though the glyph showed `aria-expanded="true"`. The disclosure behaves differently in the same state: it blurs, commits the title, then collapses the row. The two targets disagree, which breaks the spec's "toggles exactly like the disclosure" and AC-2/AC-5.
- **Expected outcome:**
  - On an expanded row in title edit, a glyph click commits the title and collapses the row. The notes save through the existing notes field path.
  - On a collapsed row in title edit, it still commits the title and opens the notes with the caret in them. This is the current behaviour, settled in settled.md [build].
  - Keep the `mousedown` `preventDefault` while editing.
  - Suggested approach: when `editing && expanded`, call `end("none")` and then `onexpand()`. Otherwise keep the current paths.
  - Add a unit case in `TaskRow.test.ts`: with `editing` and `expanded` both true, a click calls `oncommit(draft, "none")` and `onexpand` exactly once.
  - Preferably also add an e2e step in `test/e2e/notes-glyph.spec.ts` next to the title-edit edge case: expanded row, then edit the title, then click the glyph. The row should be collapsed and the title saved.

### FX-2 (from CONS-1) `notesSaved` is copied into two e2e specs
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/notes-glyph.spec.ts:52-64` and `/Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/notes.spec.ts:22-33`
- **Problem:** The two copies are identical; the only difference is a doc comment. conventions.md says e2e helpers shared by several specs belong in `fixtures.ts`.
- **Expected outcome:** Export `notesSaved` (with its doc comment) once from `test/e2e/fixtures.ts`, import it in both specs, and delete both local copies. Do not change the AC assertions in notes-glyph.spec.ts; only replace the helper import. This keeps the acceptance tests intact.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-2 | minor | Unit props factory and the e2e `writes` counter might duplicate existing helpers | The reviewer did not confirm the overlap, and `writes` counts something different from `answers`. Revisit if another spec needs `writes`. |
| CONS-3 | minor | Header doc comment in TaskRow.svelte has an orphan short line (lines 21-24) | Cosmetic only, and prettier/lint pass. The implementer may reflow it while editing the file for FX-1. |
| TEST-1 | minor | `mousedown` preventDefault while editing has no unit test | The e2e edge-case test already covers it; a unit test would only give faster feedback. |

## Rejected
| ID | Reason |
|---|---|
| (none) | |

## Re-review scope for next round
practices (PRAC-1), consistency (CONS-1), and test, because FX-1 adds unit and e2e coverage.

## Learnings candidates
- **TaskRow state:** a row can be in title edit and expanded at the same time, because `edit()` does not collapse the row. The Shift+Enter commit path (`end("notes")`) can only open the row, never close it. Any control that toggles the row during an edit must handle the expanded case. This belongs in the brain's TaskRow/abstractions notes. (PRAC)
- **E2E practice:** a polling or helper function used by two or more specs lives in `test/e2e/fixtures.ts`. (CONS)
- **Testing convention:** Playwright and testing-library name filters match substrings by default. A new accessible name that contains an existing one (here "Show notes" contains "Notes") breaks the old locators, so use `exact: true` for short names. (CONS, TEST)

## Files
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.svelte
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/ui/src/lib/components/TaskRow.test.ts
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/notes-glyph.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/notes.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-notes-icon-opens/test/e2e/fixtures.ts
