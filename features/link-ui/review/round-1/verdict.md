# Round 1 verdict: FIX
All checks are green. No reviewer raised a blocking finding, and of the two major findings only one holds up when checked against the code. TEST-1 is real: slice E1 removed TaskRow's blank-title guard on the notes glyph and moved the protection into the views' `known()` guards. The design and implementation-notes (slice E1, note 19) say an existing e2e test, `notes-glyph.spec.ts`'s "blank-title case", covers this. That test does not exist. I grepped `notes-glyph.spec.ts` and `link-click.spec.ts` for blank, `fill("")` and deletes, and found nothing. So you could delete either view's guard and every test would still pass. CONS-1 is rejected as a major and kept as a merge-time defer (see the tables below).

## Fix brief
### FX-1 (from TEST-1) Add e2e coverage for clicking a glyph on a row whose title was blanked during an edit
- **Where:** `test/e2e/link-click.spec.ts` (add a notes-glyph case there or in `test/e2e/notes-glyph.spec.ts`). The behaviour under test is the `known(id)` guards in `ui/src/lib/components/TaskList.svelte` (`linkFromRow`, `expand`) and `ui/src/lib/components/CalendarGrid.svelte` (`linkFromRow`, `expand`, `select`).
- **Problem:** The row-side blank-title guard was removed on the strength of an e2e case that doesn't exist. The flow it protected has no test at any level: edit a title, blank it, click that row's glyph. The commit deletes the task, and the view's handler then has to ignore the now-unknown id. Implementation-notes slice 2 says this was checked only with a throwaway, uncommitted e2e.
- **Expected outcome:** Committed e2e tests that would fail if a view's `known` guard were removed:
  1. Day list, link glyph: edit a title, clear it, click the same row's link glyph. Assert the task is deleted, no link popover opens, and there are no page errors. Collect `pageerror` and assert the list is empty.
  2. Notes glyph, ideally in the week view so CalendarGrid's `expand` guard is also exercised: same flow. Assert the task is deleted, nothing expands, and there are no page errors.
- Also fix the false claim in implementation-notes (slice E1 note) and the design's test-map/risk line (design.md around line 383) so they point at the new tests.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| CONS-1, ARCH-2, PRAC-1 | major→minor | Unknown-ID guard has several spellings (`known()` per view, inline `store.tasks.has` in `commit()`, and the reminders branch's inline checks); CalendarGrid checks twice through `select` | The design (design.md:20-26, 315) explicitly chose per-view guards at the ID entry points. `known()` is a one-line alias over the store's own `Map.has`, not duplicated logic, and the pre-existing `commit()` checks are outside this diff. A `TaskStore.has` refactor now would clash with the reminders branch, which already did the same duty inline. Pick one form when the second of the two branches merges, then drop the conventions.md "Do NOT imitate" row. |
| ARCH-1 | minor | Two different ways of handling "click the trigger again closes" (`Popover inside?` + `Linking` here vs `pressedOn` capture on task-statuses) | Approved in settled.md for this feature, and it works. Reconcile when the later branch merges, or extract the shared row-anchored popover controller, and record the choice in abstractions.md. |
| CONS-2 | minor | Similar link-popover wiring in TaskList and CalendarGrid | Thin and partly view-specific. Extract (e.g. `linking.sync(selectedTask)`) only if a third view needs it. |
| CONS-3 | minor | `seedComplete`, `row` and `writes` e2e helpers duplicated across specs | Test-helper tidy-up. Move `seedComplete`/`seedPriority` into `fixtures.ts` when convenient; the implementer can do it alongside FX-1 if they're touching those files anyway. |
| PRAC-2 | minor | Two header-comment lines run past the surrounding 100-column width (TaskList.svelte:27, TaskRow.svelte:22) | Cosmetic only. Re-wrap them opportunistically while in those files. |
| TEST-2 | minor | AC-3/AC-4 names asserted only in the day list | Same component, already unit-tested. Optionally assert the glyph name in the AC-13 week test. |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 | AC-17 contrast is verified: `link-click.spec.ts:431-464` computes WCAG ratios ≥3:1 over the window, row, selected and hover backgrounds in both themes. |
| UX-1 | The design deliberately has no `aria-expanded`/`aria-haspopup` (design.md:239-240): calendar-views finds "+N more" by `button[aria-expanded]`, and nothing else uses `aria-haspopup`. A unit test pins this (TaskRow.test.ts:467-468). The name states the state and the tooltip names the action, as the spec asks. |
| UX-2 | It depends on UX-1, and the names follow AC-4's required "Blocked…/Linked…" wording. No spec gap. |
| PRAC-3 | Optional polish. The spread keeps `LINK_TOGGLE` as the single source of truth, which the reviewer also acknowledges. |

## Re-review scope for next round
test (TEST-1), consistency, practices.

## Learnings candidates
- **Verify named guard tests (from TEST-1).** When a design or implementation note says an existing test guards behaviour that is being moved or removed, the design gate or the implementer should grep for that test before relying on it. Here `notes-glyph.spec.ts` had no blank-title case, so the removal went untested.
- **Reconcile with in-flight branches (from ARCH-1/ARCH-2).** When a feature takes on a "Do NOT imitate" duty or adds a cross-view recipe, design should check the in-flight branches the brain names (`branch: …` annotations). Here two branches did the same duty, and two branches invented different ways to make a second trigger click close a popover.
- **Brain update for abstractions.md (from ARCH).** The `Popover` props entry should gain `inside?` ("a press the predicate claims is not outside; used for the anchor's own toggle"). Add `Linking` / `LINK_TOGGLE` / `isLinkToggle` (`ui/src/lib/linking.svelte.ts`) as the per-view link-popover holder, and note that it competes with the task-statuses `pressedOn` recipe until one is chosen.
- **Shared seed helpers (from CONS-3).** The e2e conventions should say shared seed helpers (`seedLink`, `seedComplete`, `seedPriority`) live in `test/e2e/fixtures.ts`.
