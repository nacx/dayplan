## Reviewer: spec compliance
## Scope checked
Diff 0253546..HEAD: TaskRow.svelte, the unit tests, the e2e spec names and the acceptance README. I compared them against spec.md, settled.md and implementation-notes.md. I read checks.md but did not re-run anything. Nothing in the diff changes the other views' components; the week and month views reuse TaskRow, gated by `full = !compact || selected` (TaskRow.svelte:145), which matches the spec.

| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | TaskRow.svelte:394-418 button `onclick` calls `onexpand()`, which is the disclosure's path; the e2e test at notes-glyph.spec.ts:73 covers it |
| AC-2 | met | The same toggle collapses the row and saves through the existing autosave; test at notes-glyph.spec.ts:90 |
| AC-3 | met | The parent owns the single expanded id; test at notes-glyph.spec.ts:114 |
| AC-4 | met | `stopPropagation` keeps the click from reaching the row's edit path; `onclick` changes no task field; test at notes-glyph.spec.ts:136 |
| AC-5 | met | `<button aria-label="Show notes" aria-expanded={expanded}>` at TaskRow.svelte:394-400; the disclosure is "Notes"; tooltip is "Notes (⇧↩)", matching settled item 6 |
| AC-6 | met | The glyph renders when `full`, which covers the wide column and a selected compact row; test at notes-glyph.spec.ts:181 |
| AC-7 | met | Disclosure, Shift+Enter and Esc code is untouched; e2e locators were only renamed |

Edge cases:
- Clicking the glyph while the title is edited: met. A collapsed row commits and opens through `end("notes")`. An expanded row commits and collapses (round-1 fix). Settled item 8 covers the mousedown `preventDefault`.
- Click right after a drag: unchanged. The glyph does not add its own handling, and `stopPropagation` only skips row-level handlers. I did not verify how the row's drag-click suppression works, so I could not confirm it still applies to a click on the glyph. This is not an AC, so I rate it minor.
- Non-goals: none implemented. The glyph is still rendered only when `task.notes && full`, it has `tabindex="-1"`, and the disclosure, Shift+Enter and the editor are unchanged.
- Implementation-notes deviations: none change user-visible behavior without a settled decision.
- Scope creep: none. The only extras are the tooltip and the hover affordance, and both were asked for in the spec and settled.

## Findings
No blocking or major findings.

### SPEC-1 [minor] Drag-then-click suppression on the glyph is unverified
- Where: TaskRow.svelte:394-418
- Rule: spec.md edge case "A click right after dragging a row is ignored, as for the rest of the row"
- Evidence: the glyph's `onclick` calls `stopPropagation()`. If the drag-click suppression is a row-level click-capture handler, it still applies. If it is a bubble-phase handler on the row, the stopped click skips it and `onexpand()` runs after a drag that ends over the glyph. I did not confirm which one dnd.ts uses.
- Fix: confirm in dnd.ts that the suppression is capture-phase, or add a guard to the glyph's `onclick`.

## Learnings candidates
none
