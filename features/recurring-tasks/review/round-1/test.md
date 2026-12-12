## Reviewer: test quality (TEST)
## Scope checked
I read the spec, design, settled.md, checks.md and the Testing conventions. I covered the acceptance tests in `test/acceptance/recurring-tasks/*`, `test/e2e/recurring-tasks.spec.ts`, the store migration and series tests, the domain tests, the core `series_test.go` and the vitest store tests. I ran `git log` on the acceptance folder, and grepped for skips, sleeps and `.only`. I did not re-run the tests, because checks.md already records `make test` as green with -race.

AC coverage:
- AC-1 to AC-16 each have a named acceptance test with an `// AC-n:` comment.
- AC-17 is `TestMigrationDropsSnooze`. It builds a version-3 database, then checks every field, the soft-deleted row and the dropped column.
- AC-18 to AC-24 each have an e2e test. The e2e spec also covers the week and month views, as the conventions checklist requires.
- Every edge case listed in the spec is covered by one of these ACs. The optimistic-failure rollback is covered by the vitest test "roll back a set or a stop the core rejects".

Test strength is good:
- The AC-14 undo/redo table runs all five actions and compares full task and series state before, after undo and after redo.
- It also asserts that the generated occurrence is exactly the occurrence plus its subtask.
- The "action changed nothing" guard prevents a vacuous pass.
- AC-22 delays the core by 1000 ms, so "at once" cannot be satisfied by waiting for the server.
- The AC-23 e2e uses an ordered `r` then `k` sync point instead of a sleep.
- The domain tests include `TestSeriesNextMatchesScan`, a day-by-day scan, besides the table.

Acceptance-test integrity: only one commit, `fc5a960`, touches `test/acceptance/recurring-tasks`, so the tests were not weakened later. Fakes are used, with no mocks of the unit under test. I found no skips, sleeps, `waitForTimeout` or `.only`. The only flake is the `@perf` reorder spec, which checks.md shows fails the same way on main, and the conventions say not to chase it.

## Findings
No findings.

## Learnings candidates
- none
