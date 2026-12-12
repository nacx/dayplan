## Reviewer: test quality
## Scope checked
I read spec.md, design.md, settled.md and checks.md. I mapped every AC (1-25) to its tests: `test/acceptance/today-list/*`, `test/e2e/*.spec.ts`, and the vitest, core and domain tests. I ran `git log -p` on the acceptance and e2e files for weakening after their first commit. I did not re-run the tests; I relied on checks.md (make test passes with -race, e2e 33/33 with no fixme or skip).
## Findings
### TEST-1 [minor] Wall-clock and fixed sleeps in the grace-period e2e tests
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/test/e2e/complete.spec.ts:~58 (`Date.now() - start >= 500`), :82 and :103 (`waitForTimeout(1000)`)
- Rule: review checklist item 5 (flakiness: sleeps and wall-clock time)
- Evidence: the "hides after about 600 ms" assertion compares Node's real `Date.now()` with the page's timers. The "keeps it" tests wait a fixed 1000 ms. This works only while `page.clock` runs in real time. It could flake on a slow CI machine, or if the clock is later paused or controlled. The sleep-then-assert form also proves less than a poll that the row stays.
- Fix: drive the grace period with `page.clock.runFor(...)`, as rollover.spec.ts and failure.spec.ts already do. Or poll with `expect(...).toHaveCount` and a timeout instead of the fixed sleep.
### TEST-2 [minor] AC-23 at the e2e level covers only a failed add
- Where: /Users/nacx/src/git-worktrees/dayplan-today-list/test/e2e/failure.spec.ts
- Rule: spec AC-23 ("a mutation") and design AC map (e2e + vitest rollback)
- Evidence: the single e2e test fails an add. Rollback of other ops (update, complete, delete, undo) is covered only by vitest with a fake transport (tasks.test.ts:233 and :481). If the real UI's revert path differs per op, e2e would not catch it. The AC is satisfied at the design's chosen levels, so this is not blocking.
- Fix: optionally add one e2e case, using `failNextWrites`, for a failed complete or title edit that checks the revert in place.
## Learnings candidates
- none. Checked and no problem found: the acceptance tests were not weakened. The only later edits to `errors_test.go` and `tasks_test.go` add cases (879af24 AC-11 for `task_id`, 17269b4 AC-25). The e2e `test.fixme` placeholders were activated in later slices, not deleted, and no assertions were loosened. The test/acceptance/planner_test.go changes are a pure harness rename. Every AC has tests at its design level. AC-7 and AC-8 are table-driven across all intents. Acceptance tests carry AC comments and a README per the plan decision.
