## Reviewer: PRAC (correctness & best practices)
## Scope checked
I reviewed the full diff `832926d..HEAD` (e4664e0, the fixes for round 1) in /Users/nacx/src/git-worktrees/dayplan-priority-marker against the round-1 fix brief (FX-1, FX-2, FX-3), settled.md, the TypeScript stack checklist and the brain conventions. Files: PriorityCounter.svelte and its test, the TaskRow.svelte header comment, test/e2e/fixtures.ts, and priority-marker, calendar-views, links and reorder-keyboard specs.

I ran `make lint` in the worktree, read-only. svelte-check reported 0 errors and 0 warnings, prettier passed in ui and in test/e2e, and e2e `tsc --noEmit` passed. The working tree was still clean afterwards. I also checked the added lines for anything over 100 columns and found none. I did not re-run e2e; the implementer reports 147/147 at HEAD.

What I checked:
- **FX-1 (counter names):** each `.level` now has `role="img"` with its `aria-label`, which follows TaskRow's carried-over glyph. The outer `role="group"` is unchanged, and the counter has no handlers and nothing focusable.
  - Unit test: asserts the computed name through `within(group).getByRole("img", { name })` and checks it is the same element as `level(...)`. All three levels are covered.
  - e2e: `expectCounts` now uses `toHaveRole("img")` and `toHaveAccessibleName`. AC-13 uses `getByRole("img", { name })`. These checks are stricter than before, and no assertion was weakened.
- **FX-2 (shared helpers):** `seedComplete`, `seedLink` and `selectRow` (j down, then k up) now live in `fixtures.ts`, and the local copies are gone from all four specs. No unused imports are left: `selectedRow` is still used in priority-marker.spec.ts and comes from `./calendar`, and `rpc`/`SEED` are still used by `seedStart`.
  - `selectRow` matches on the option's accessible name, exactly. Rows are `aria-labelledby="title-{id}{suffix}"` (TaskRow.svelte:299), so that name is the title alone. This is stricter than the old `toContainText`, and it matches the old reorder-keyboard `toHaveText(title)`.
  - It detects "no movement" by the selected option's `id`. Every row has a unique `id="task-{id}{suffix}"` (TaskRow.svelte:287), so the walk stops correctly at either end, and also when nothing is selected and the keys do nothing.
  - The reorder-keyboard helper no longer starts with `ArrowDown`. The j/k walk covers that case: j selects a row when none is selected, as the old priority-marker helper already relied on, and the suite passes.
- **FX-3 (comment wrap):** the TaskRow header comment now wraps at 100 columns or less.

## Findings
No findings.

## Learnings candidates
- none (the round-1 candidates about role="img" for named display elements, computed-name assertions, and the shared e2e helpers in fixtures.ts still stand, and this round's code follows them)
