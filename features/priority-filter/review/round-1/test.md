## Reviewer: test quality
## Scope checked
I read spec.md, design.md and checks.md. I compared the AC list and the design's AC-to-test-level map against `test/e2e/priority-filter.spec.ts`, `test/acceptance/priority-filter/`, and the unit tests: `priority-filter.test.ts`, `actions.test.ts`, `grace.test.ts`, `tree.test.ts`, `PriorityCounter.test.ts`, `tasks.test.ts`, and the core `planner_test.go`. I ran `git log` on the acceptance files and diffed the changes to `priority-marker.spec.ts`. I did not re-run tests: checks.md shows `make test` (Go with -race, vitest 804/804, acceptance) and the full e2e run (286 passed) both green at HEAD.

## Findings
### TEST-1 [major] Add-while-filtered is e2e-tested only for the day list's `n` path
- Where: `/Users/nacx/src/git-worktrees/dayplan-priority-filter/test/e2e/priority-filter.spec.ts:314` (the only add test); untested code at `ui/src/lib/components/CalendarGrid.svelte:476` and `:499`
- Rule: spec "Adding while filtered" ("`n`, Enter, or a click on the empty line"); design.md AC-12 row; spec.md Edge cases ("Adding while filtered → AC-12")
- Evidence: AC-12's test only types into the bar opened with `n` in the day list. The week and month grids call `store.add(..., level())` in two separate places: `add(title)` at `CalendarGrid.svelte:476` and `submitLine` at `:499`. The grid's empty-line click path has no test. Neither does the list's Enter-below path (`submitBelow`) or adding a subtask while filtered. If a grid add path dropped the priority argument, no test would fail, and the new task would vanish from the filtered cell.
- Fix: add an e2e case in the week view with medium active. It should add a task through the cell's empty line and through `n`. It should assert the new row stays visible with a "Priority: medium" dot, and that `corePriority` is `PRIORITY_MEDIUM`. Optionally add a list Enter-below case.

### TEST-2 [minor] The swipe-preview test names do not carry AC tags
- Where: `/Users/nacx/src/git-worktrees/dayplan-priority-filter/test/e2e/priority-filter.spec.ts:445` and `:686`
- Rule: the e2e naming convention (`AC-n:` comment per test); acceptance README says "each test with a `// AC-n:` comment"
- Evidence: the swipe-preview tests have no AC id. This is expected, since the spec says they are "checked in e2e". Worth confirming each test has a comment pointing at the spec section.
- Fix: add a short `// spec: Swipe previews` comment if it is missing. This is cosmetic.

## Checks that came out clean
- **AC coverage:** AC-1 to AC-15, AC-17 and AC-18 each have an e2e test, and AC-16 has the acceptance tests (HIGH/MEDIUM/LOW, subtask, omitted/unspecified, undefined → rejected, one undo). Unit coverage matches the design map: PriorityFilter, `Grace.clear`, `cyclePriority` (including the context-parent case), `tree.rows` `also`, counts with `none`, and the PriorityCounter roles and names. Each edge case in the spec maps to a test.
- **Acceptance-test integrity:** `test/acceptance/priority-filter/*` appears in a single commit (`f5796ca`) and was never touched afterwards. Nothing was weakened.
- **Changes to priority-marker's e2e tests:** these are the intended supersessions listed in the design. The role changes from `img` to `button`, `none` is added to the counts, and the "hidden when all 0" and "quiet" assertions are updated. The old "never takes focus" assertions were removed because AC-15 supersedes them. Nothing else was loosened.
- **Test strength:** the e2e tests assert the exact rows, `aria-pressed`, the accessible names, and the core state through `corePriority`. The AC-11 test drives the grace with `page.clock.runFor` and checks the timer restart (400 ms + 400 ms). The unit tests use fake timers and assert `onhide` was called exactly once. I saw no tautological assertions and no mocks of the unit under test.
- **Flakiness:** there are no `waitForTimeout`, `.skip`, `.only`, `Date.now` or random calls. Timing goes through the fixed clock.

## Learnings candidates
- none
