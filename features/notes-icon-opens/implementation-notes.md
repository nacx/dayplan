# Implementation notes: notes-icon-opens

## Slice 0 — Contracts
- The notes glyph in `TaskRow.svelte` is now `<button type="button" class="glyph notes-glyph" aria-label="Show notes" aria-expanded={expanded} title="Notes (⇧↩)" tabindex="-1">`, no `onclick` yet (a click bubbles to the row and selects it). The component's `button { all: unset; flex: none; cursor: default; }` reset keeps the layout the same as the old span. No hit-area/hover CSS yet: that is slice 1 (option A).
- Header comment and the `onexpand` doc comment updated per design.
- e2e locators moved: glyph → `getByRole("button", { name: "Show notes" })` in notes/keyboard/command specs; disclosure locators in `notes.spec.ts` use `{ name: "Notes", exact: true }`. New specs must use `exact: true` for the disclosure.
- `TaskRow.test.ts` needed no change (it never queried the glyph; testing-library names match exactly).
- `test/acceptance/notes-icon-opens/README.md` maps AC-1..AC-7 to `test/e2e/notes-glyph.spec.ts` (+ unit in `TaskRow.test.ts` for AC-1, AC-4, AC-5). README only, no Go package in that folder.
- Note for slice 1: the calendar specs locate a month cell's "+N more" with `button[aria-expanded]` scoped to a cell; a selected compact row with notes now has two more `aria-expanded` buttons (disclosure already had one), so those specs rely on no row being selected in the cells they query.
- Gotcha: run e2e as `E2E_PORT=<free port> make test-e2e` when other worktrees may be running e2e; the default port 4791 is shared via `reuseExistingServer`.
- [slice 0] e2e verified on a private port; the only failure, `reorder-perf.spec.ts` @perf, also fails on the parent commit under concurrent load (no notes in its dataset, so the glyph isn't rendered there).

## Slice 1 — Click the glyph to toggle the notes
- The glyph's `onclick` stops propagation and calls `onexpand` (option A CSS: `.notes-glyph` joins the `.quiet, .priority` hit-area rule and the hover background/text-colour rules).
- [slice 1] Title-edit edge case (design → Risks) failed in WebKit as predicted: the mousedown blurs the title, the commit re-renders the priority dot before the glyph, the glyph moves out from under the pointer and the click lands on the row. Fix kept inside TaskRow: while `editing`, the glyph's `onmousedown` calls `preventDefault()` (the input keeps focus), and the click calls `end("notes")` (the Shift+Enter path: commit, select, open) instead of `onexpand()`. Outside editing it is plain `onexpand()`.
- Unit tests in `TaskRow.test.ts` ("TaskRow notes glyph"): button name + `aria-expanded`, click → `onexpand` only, click while editing → `oncommit(draft, "notes")` only, no glyph without notes.
- Gotcha: running playwright directly (`npx playwright test` in test/e2e) serves `ui/dist`; run `make ui-build` first or you test stale UI. `make test-e2e` does it for you.
- [slice 1] Full e2e on port 4872: 133/133 passed (the @perf flake didn't trigger this run; on the first run it failed at 48ms vs 32ms, the known settled flake).

## Review round 1 (fix)
- FX-1: the glyph's click while editing now branches on `expanded`: expanded → `end("none")` then `onexpand()` (commit, then collapse like the disclosure); collapsed → `end("notes")` (as before). Outside editing → `onexpand()`. Mousedown `preventDefault` while editing kept. Unit case added (editing + expanded → `oncommit(draft, "none")` and `onexpand` once); e2e test added in `notes-glyph.spec.ts` (expand via glyph, click the title to edit, type, click glyph → collapsed, title saved after reload). Existing AC assertions untouched.
- FX-2: `notesSaved(page)` now exported once from `test/e2e/fixtures.ts`; both `notes.spec.ts` and `notes-glyph.spec.ts` import it (local copies deleted; `notes.spec.ts` lost its now-unused `Page` import).
- CONS-3: TaskRow header comment reflowed.
- Checks: lint pass, test pass (282 UI unit), e2e 133 passed / 1 failed (`reorder-perf` @perf, the settled flake), make check clean.

## Review round 2 (fix)
- FX-1: in the glyph's editing+expanded branch, `onexpand()` is skipped when the draft is blank (`const blank = !draft.trim(); end("none"); if (!blank) onexpand();`). The blank commit deletes the task and the parent's `leave` moves the selection; a toggle would have re-selected the deleted ID. Kept in TaskRow, so TaskList and CalendarGrid needed no change. Unit case added (editing + expanded, title input set to "  ", click → `oncommit("  ", "none")`, `onexpand` not called).
- PRAC-2: `notesSaved` doc comment in fixtures.ts now says it waits on every UpdateTask, not only notes saves.
- Checks: lint pass, test pass (283 UI unit), e2e 133 passed / 1 failed (`reorder-perf` @perf, the settled flake), make check clean.
