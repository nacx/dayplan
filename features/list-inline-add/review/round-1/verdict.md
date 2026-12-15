# Round 1 verdict: FIX
One major test gap needs fixing: the spec's "area too short for the hint → no hint" edge case only has a test for the "+N more" path, not for the `fit` container query. Everything else holds up. All 14 ACs are implemented and tested, the acceptance tests were not weakened, and the checks are green (the only e2e failures are `@perf` specs, and main is slower than this branch on them under the same load). The UX reviewer had no findings. UI's one finding is minor and is the same issue as my ARCH-1.

## Fix brief
### FX-1 (from TEST-1) Test the cell's hint when the empty area is too short
- **Where:**
  - `test/e2e/list-inline-add.spec.ts`, next to "AC-14: month cards show the hover hint where it fits".
  - The code under test is `ui/src/lib/components/AddArea.svelte`: the `.fit` size container and `@container (min-height: calc(16px + 1.45em))`.
- **Problem:**
  - Spec edge case (part of AC-14): "A month card or busy week column whose empty area is shorter than the hint → no hint; the click still works as before".
  - The only negative cell test is Friday's "+2 more" card, and DayCell hides that hint with `hint={!adding && !over}`, so the container query is never involved.
  - A cell with no "+N more" toggle but less room than one hint row is never tested. If the `fit` query broke, the hint would spill out of or be clipped in full cards, and no test would fail.
- **Expected outcome:** add an e2e case for a cell with no "+N more" whose empty area is shorter than the hint. One way is a month card seeded with exactly the cap number of rows, at a viewport where the leftover area is below about 34px. If you pick a busy week column instead, check its area is short enough. The test asserts:
  - The area's measured height is below the ghost's height, so the precondition really holds.
  - Hovering the area leaves the ghost not drawn (`drawn(ghost)` false, checked with a short poll or after a settle).
  - Clicking the area still opens that day's new-task line.
  - The test carries a `// AC-14:` comment.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| TEST-2 | minor | The outdent back to the end-of-day form (`indentLine`) has no test for its hidden-task case | Settled at design. Existing subtasks e2e covers the visible paths; the hidden-task case is worth a test later, but it doesn't gate this round. |
| ARCH-1, UI-1 | minor | AddArea copies NewTaskLine's plus glyph and row geometry, and `1.45em`/`16px` are raw values in the `@container` rule | The copy was intentional (design: a ghost has to stay outside the listbox). The e2e alignment checks catch drift, and `var()` isn't allowed in container conditions. Worth a comment linking `--line` and NewTaskLine's padding (or a shared glyph) the next time these files are touched. |
| CONS-1 | minor | The brain's `focusOnMount` debt row is out of date; TaskRow and StatusMenu still have their own copies of the caret-at-end code | Brain upkeep for the close step: point the row at `ui/src/lib/focus.ts` and list TaskRow:426 and StatusMenu:103 as places to switch to `focusEnd`. |

## Rejected
| ID | Reason |
|---|---|
| — | — |

## Learnings candidates
- A test of "hidden when it doesn't fit" must reach the fit mechanism itself (here the container query). When a component has two separate reasons to hide something (a prop that switches it off, and a measured fit), each reason needs its own negative test. Otherwise a test that looks like it covers both only covers one.
- When a hint copies another component's shape on purpose, both sides need a comment that names the other, along with any token value written out by hand (CSS can't use `var()` in container query conditions). Otherwise only a pixel-alignment e2e catches the drift.
