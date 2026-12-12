## Reviewer: consistency & duplication
## Scope checked
Diff a0a5b8f..HEAD, four files: the two e2e specs, `CalendarGrid.svelte` and `ScrollRegion.svelte`. I grepped for the drag-press sequence and drag helpers across `test/e2e`, for `scroll-padding` and `--sticky-top` in `ui/src`, and for helper names in the specs. I did not read `conventions.md` or `abstractions.md` this round.

## Findings
### CONS-1 [minor] Press-and-nudge drag start is still copied across specs
- Where: `test/e2e/calendar-drag.spec.ts:71` (new `press`), `test/e2e/reorder.spec.ts:35`, `test/e2e/reorder-perf.spec.ts:120`, `test/e2e/reorder-motion.spec.ts:134`
- Rule: duplication check (≥2 near-copies and no extraction). Severity is minor because this diff reduces the duplication inside `calendar-drag.spec.ts`, and the other copies were already there.
- Evidence: the same sequence — `mouse.move` to the row, `mouse.down`, then `mouse.move(+4, -6, {steps: 4})` to start WebKit's native drag — appears in `press` and in three other specs. `fixtures.ts` already holds shared helpers such as `settled`. `reorder.spec.ts` also has its own `dragTo` with a different signature.
- Fix: optionally move `press` and `moveTo` into `test/e2e/fixtures.ts` and use them from the list drag specs. This is not needed to land the feature.

### CONS-2 [minor] The `--sticky-top` value of 17px is a literal in the caller and nothing ties it to the weekday row
- Where: `ui/src/lib/components/CalendarGrid.svelte:580`, `ui/src/lib/components/CalendarGrid.svelte:660`
- Rule: neighbouring code uses `--space-*` tokens, e.g. `padding-bottom: var(--space-1)` in the same rule.
- Evidence: the weekday row now has its height set by the variable, so the pair stays consistent. But 17px is a pixel literal tied to the label font size, and the fixed `height` could clip the label if the font size changes. I did not check the font size, so this is unconfirmed.
- Fix: derive the value from the same tokens as the label, or leave it as is.

### CONS-3 [minor] Doc comment line wraps unevenly
- Where: `ui/src/lib/components/ScrollRegion.svelte:21-23`
- Rule: the neighbouring comment blocks are wrapped to about 100 columns.
- Evidence: the line "focused or scrolled into view stops below the header, not under it. A week column is a region of its own" appears to exceed 100 columns, because the edit did not re-flow the paragraph.
- Fix: re-wrap the paragraph.

## Learnings candidates
- The shared drag-start sequence for e2e specs is not in `fixtures.ts`. If a convention for shared e2e helpers exists, it should say that drag helpers belong there.
