## Reviewer: test-quality
## Scope checked
I read spec.md, design.md, settled.md and checks.md. I read the diff for `test/e2e/link-click.spec.ts`, `TaskRow.test.ts`, `Popover.test.ts`, `linking.test.ts` and `LinkPopover.test.ts`. I ran `git log` on the acceptance files and checked the notes-glyph and link-click e2e for blank-title coverage. I did not rerun the suites. checks.md reports lint, unit, e2e (238 passed) and build all clean.

AC coverage: AC-1 to AC-10 and AC-12 to AC-17 each have an e2e test. AC-11 is covered by the existing `links.spec.ts`, as the design says.
- The AC-12 tests cover week, month, the carried-over echo row, and Shift+L.
- AC-1 and AC-2 compare the computed color to the token in both light and dark.
- AC-17 computes contrast over the bg, surface, selected and hover backgrounds.
- AC-9 includes a stays-closed check using `page.clock.runFor`, and a straight move from one open row to another.

Acceptance-test integrity: the only post-hoc change was commit 7c24280. It dropped the `selectedRow` assertion from AC-15 and rewrote the AC's wording. That matches the user-approved "AC-15 revised" entry in settled.md, so I don't count it as unjustified weakening.

Flakiness: there are no `waitForTimeout` or sleep calls in `link-click.spec.ts`. It uses `expect.poll` and the fake `page.clock`.

## Findings
### TEST-1 [major] The pending-duty guard (ignore IDs no longer in the store) has no test at any level
- Where: `ui/src/lib/components/TaskList.svelte` and `ui/src/lib/components/CalendarGrid.svelte` (the `known`/`has(id)` guards); `ui/src/lib/components/TaskRow.test.ts:368-379`
- Rule: design.md "Pending-duty scope" risk says the notes-glyph e2e (`notes-glyph.spec.ts` blank-title case) guards the behavior that moves. conventions.md "Do NOT imitate" names this duty.
- Evidence:
  - The design relies on a blank-title case in `test/e2e/notes-glyph.spec.ts`. That file has no such test. Its title-edit tests (lines 239 and 268) use non-blank titles.
  - A grep for blank, blanked and known across `test/e2e` and the component tests finds only the `TaskRow.test.ts` unit test.
  - That unit test only shows the row calls `oncommit` and then `onexpand`. It doesn't exercise the view's guard.
  - Removing the guard from TaskList or CalendarGrid would leave every test green.
  - Failure scenario: while editing a title, the user blanks it and clicks a link or notes glyph on that row. The commit deletes the task, and the glyph handler then acts on a task that no longer exists.
- Fix: add one e2e test in `link-click.spec.ts`. Edit a title, blank it, click the same row's link glyph, and assert the task is deleted, no popover opens, and nothing throws. A second case for the notes glyph in the week view would also help. Alternatively, add a component-level test for the `onlink` and `onexpand` guards.

### TEST-2 [minor] AC-3 and AC-4 e2e cover the day list only
- Where: `test/e2e/link-click.spec.ts:357-403`
- Rule: design.md AC → component map (the e2e plus unit in `TaskRow.test.ts` is the planned level)
- Evidence: the TaskRow unit tests share the same component, so the risk is low. A calendar-specific regression in the glyph's shape or name would not be caught.
- Fix: optional. Assert the glyph name in the week cell test (AC-13).

## Learnings candidates
- A design that names an existing test as the guard for moved behavior should be checked against the test files. `notes-glyph.spec.ts` has no blank-title case, so the design's claim was wrong.
