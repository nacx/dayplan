## Reviewer: test quality
## Scope checked
I read the round-2 diff (50315dc..HEAD, fix commit 8e71318) against spec, design and settled. I ran `go test -race ./internal/core/` and vitest on `ui/src/lib/tree.test.ts` and `ui/src/lib/order.test.ts`. Both pass: core ok, 124 vitest tests. I also read checks.md, where lint, test, check, breaking, build and e2e (223 passed) are all green.

## Findings
No findings. Notes on what I checked:
- **AC coverage:** the fix commit changes behavior in four places, and each has a test at the level the design chose.
  - Core: the AddTask retry-conflict reordering is covered by `TestAddSubtaskRetry` (`internal/core/planner_test.go`). It has two cases, parent completed and task un-nested then given subtasks. Both would fail with `ErrPrecondition` if the conflict check moved back after `checkParent`. It also asserts the revision is unchanged.
  - Core: the new `ID == Parent` check in AddTask was already covered by the existing "parent equal to the task id" row in `TestAddSubtaskFails`.
  - UI: the `mayNest` rule (reorder under a done parent allowed, re-parenting there rejected) is covered in `tree.test.ts` by an 8-row table. `order.test.ts` adds "reorders a subtask among its siblings under a done parent" and checks the negative cases too.
  - Filter: `filter.svelte.ts` now uses the same `matches` as the list, so list and calendar agree. The existing filter tests cover it.
  - E2E: a new week-cell test covers parents moved by Alt+arrow and by drop, carrying their subtasks, including a reload. It uses the answers/poll RPC counts rather than only DOM state.
- **Acceptance-test integrity:** the fix commit touches no acceptance test files, so nothing was weakened. The only existing assertion that changed is in `nestTarget`, and `mayNest` keeps the same results there (previous row done gives null).
- **Flakiness:** the e2e fix replaces a wall-clock `waitForTimeout(1000)` with `page.clock.runFor(1000)`. The fake clock is on by default (`fakeClock: true` in `test/e2e/fixtures.ts:357`), so this removes a flake source. The new core test has no sleeps, shared state or ordering assumptions.
- **Conventions:** the new tests are table-driven and reuse the existing helpers (`newService`, `nestSeed`, `failingService`, `cellRows`, `pointOf`).

## Learnings candidates
- none
