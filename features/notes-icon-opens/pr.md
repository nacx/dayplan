## Summary

A task row with notes shows a notes icon next to its title, but clicking it only selected the row. The notes opened only from the disclosure chevron or Shift+Enter. Now the icon does what it looks like it does: a click opens the notes in place, and a second click closes them. This works in the day list and in the week and month views.

**How:**
- `TaskRow.svelte`: the notes icon is now a button (`aria-label="Show notes"`, `aria-expanded`, tooltip "Notes (⇧↩)", not a Tab stop). It reuses the disclosure's `onexpand` callback, so selecting the row, keeping a single row expanded, focusing the notes and saving them behave as before, and `TaskList`, `CalendarGrid` and `DayCell` don't change.
- Quiet styling: the icon keeps its faint colour at rest and gets the same hover pad as the priority dot. It follows the existing clickable-glyph pattern.
- Clicking the icon during a title edit saves the title, then opens the notes (or closes them if they were open). A blank title still deletes the task, and the selection stays on the neighbouring row.
- e2e: `notesSaved` moved into `fixtures.ts`. The disclosure locators now use `exact: true`, because "Show notes" would otherwise also match the name "Notes".

Closes #31

## Review

3 review rounds; 10 findings raised, 4 fixed, 6 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Architecture | Opus 5.5 | 1 | The change stays in TaskRow, reuses `onexpand`, and adds no new seam or backend call | 0 / 0 / 0 |
| Consistency | Sonnet 5.5 | 1, 2, 3 | The glyph button idiom, shared CSS and duplicated e2e helpers | 2 / 1 / 0 |
| Practices | Opus 5.5 | 1, 2, 3 | Click paths through the parents' `commit`/`expand`, including title edit and blank-title delete | 2 / 2 / 0 |
| Security | Opus 5.5 | 1 | New input or network surface (none) | 0 / 0 / 0 |
| Tests | Sonnet 5.5 | 1, 2, 3 | AC coverage, assertion strength, flakiness, and integrity of the acceptance tests | 0 / 2 / 0 |
| Spec | Sonnet 5.5 | 1, 2, 3 | Each AC and edge case traced through the code; scope creep and non-goals | 0 / 1 / 0 |
| UX | Sonnet 5.5 | 1 | Naming, expanded state, keyboard parity and rest/hover states | 0 / 0 / 0 |
| UI | Sonnet 5.5 | 1 | Token use, reuse of the glyph pattern, and the hit area | 0 / 0 / 0 |

### Approver verdict: **DONE** (round 3, Opus 5.5)

> The blank-title fix is in place: on an expanded row with a blank title edit, a glyph click commits and skips the toggle, so nothing re-selects the deleted task. All 7 ACs are met, the remaining findings are minor, and lint, unit tests and the clean-tree check pass. The only e2e failure is the pre-existing reorder-perf budget flake.

<details><summary>Deferred items (6)</summary>

| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 (r3) | minor | TaskRow repeats the parent's blank-title-deletes rule | Correct today. The cleaner fix (`expand`/`select` ignore IDs that are no longer in the store) touches three components; do it as a follow-up |
| TEST-1 (r3) | minor | No unit test for a blank title committed from a collapsed row | The parent's `commit` returns early on a blank title; the test would only pin existing behaviour |
| PRAC-2 (r2) | minor | The `notesSaved` name is imprecise | The doc comment now says it waits for every UpdateTask; it is correct for its callers |
| SPEC-1 (r2) | minor | Drag-then-click suppression isn't applied to the glyph | All row buttons behave the same way; not a regression |
| CONS-2 (r1) | minor | Unit props builder and the e2e `writes` counter might overlap existing helpers | Overlap not confirmed; `writes` counts something different from `answers` |
| TEST-1 (r1) | minor | No unit test for `preventDefault` on mousedown while editing | Covered by the e2e title-edit tests |

</details>

## Acceptance tests

| AC | Test | What it checks |
|---|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L73) | `a click on the notes glyph opens the notes` | The row is selected and expanded, the notes show, and the caret is in them |
| [AC-2](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L90) | `a second click on the notes glyph closes and saves the notes` | A second click collapses the row and the typed notes survive a reload |
| [AC-3](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L114) | `a click on another row's notes glyph moves the expansion there` | Only one row stays expanded |
| [AC-4](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L136) | `a click on the notes glyph doesn't edit the task` | No title edit and no write request; title, status, priority and day are unchanged after a reload |
| [AC-5](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L161) | `the notes glyph is a named button reporting its expanded state` | The button is named "Show notes" (not "Notes") and `aria-expanded` goes false → true |
| [AC-6](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L181) | `the notes glyph toggles the notes in the week and month views` | The same toggle works in the wide week column and on a selected month row |
| [AC-7](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L217) | `the disclosure and Shift+Enter still open the notes` | The existing ways in still expand and collapse the row |

Edge cases: [title edit on a collapsed row](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L241) and [title edit on an expanded row](https://github.com/nacx/dayplan/blob/7a0f8de6d7df014343ed8373c2fd762c8fd08cc8/test/e2e/notes-glyph.spec.ts#L270), plus TaskRow unit tests for the click wiring and the blank-title case.

---
🤖 Generated with [Claude Code](https://claude.com/claude-code)
