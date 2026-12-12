## Reviewer: UX
## Scope checked
I read the spec and settled.md, then read the diffs of PriorityCounter.svelte, TaskRow.svelte, App.svelte, CalendarGrid.svelte and priority.ts. I judged the counter and the row against the existing header and row patterns. I did not run the app and did not check header wrapping at narrow widths.
## Findings
### UX-1 [minor] Counter levels carry aria-label on a role-less span
- Where: ui/src/lib/components/PriorityCounter.svelte:42
- Rule: spec AC-13 (each level has an accessible name such as `2 high priority open tasks`). ARIA does not allow naming a generic element, so screen readers may ignore `aria-label` on a plain `<span>`.
- Evidence: each `.level` is `<span aria-label=… title=…>` with no role. The inner SVG is `aria-hidden`, so the visible digit is the only exposed text. A screen reader may read "2", or read the names inconsistently.
- Fix: give each level `role="img"` with the same `aria-label`. Alternatively, make each level `aria-hidden` and put one visually hidden text per level inside it. Keep the outer `role="group"`. Check that the e2e/unit tests query by label or text, so the change doesn't break them.
## Learnings candidates
- none
