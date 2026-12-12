## Reviewer: PRAC (correctness & best practices)
## Scope checked
I reviewed the full diff `d0e8f45..HEAD` in /Users/nacx/src/git-worktrees/dayplan-priority-marker against the TypeScript stack checklist, the brain conventions, the spec and settled.md. The UI files were TaskRow, PriorityCounter, CalendarGrid, TaskList, App, priority.ts, phase.ts, order.ts and the tasks store, plus their tests and the e2e specs. I did not re-run lint, test or e2e myself. checks.md for round 1 records `make lint`, `make test`, `make test-e2e` (147 passed), `make check` and `make build` all passing at HEAD 832926d. I made a read-only check of new lines over 100 columns.

## Findings
### PRAC-1 [major] The counter's per-level accessible names are on generic spans, where ARIA doesn't allow a name
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/PriorityCounter.svelte:41
- Rule: AC-13 ("each level exposes an accessible name such as `2 high priority open tasks`"); TypeScript stack checklist, Accessibility; the existing pattern in TaskRow.svelte for glyphs that carry their own name (`<span class="glyph" role="img" aria-label="Carried over">`).
- Evidence: `<span class="level" data-priority={level} aria-label={name(level)} title={name(level)}>` has no role, so its role is `generic`. ARIA 1.2 does not allow naming on `generic`, so assistive tech (VoiceOver in WKWebView) can ignore the `aria-label`. Failure scenario: a VoiceOver user moves through the header. They hear the group "Open tasks by priority" and then bare numbers ("2", "0", "1") with no level, because the svg is `aria-hidden` and the label on the span is not exposed. AC-13's e2e test (test/e2e/priority-marker.spec.ts:764-765) and PriorityCounter.test.ts only check the attribute with `toHaveAttribute("aria-label", …)`. They don't check the computed accessible name, so they wouldn't catch this.
- Fix: give each level `role="img"`, as the carried-over glyph does, so the name is permitted and replaces the bare number. Another option is to keep the span generic and add visually hidden text. Change the e2e and unit assertions to `toHaveAccessibleName` / `getByRole("img", { name: "2 high priority open tasks" })` so the name is actually checked.

### PRAC-2 [minor] The rewrapped TaskRow header comment runs past the line width
- Where: /Users/nacx/src/git-worktrees/dayplan-priority-marker/ui/src/lib/components/TaskRow.svelte:20
- Rule: the 100-column wrap used throughout the codebase's comments. Prettier doesn't rewrap comments, so lint can't catch this.
- Evidence: the edited line "title never moves), the title (edited in place, … a blocked or link glyph when it is linked, a" is about 175 characters. The lines around it are wrapped at 100.
- Fix: rewrap the comment block at 100 columns.

## Learnings candidates
- conventions.md (UI accessibility): an element that carries its own `aria-label` must have a role that allows naming. A display-only glyph or number uses `role="img"` (exemplar: TaskRow's carried-over glyph). Tests check the computed name with `toHaveAccessibleName` or `getByRole(..., { name })`, not `toHaveAttribute("aria-label")`.
