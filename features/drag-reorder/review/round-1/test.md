## Reviewer: test
## Scope checked
I read spec.md, design.md, settled.md and checks.md. I mapped AC-1 to AC-20 onto the tests in `test/acceptance/drag-reorder/*_test.go` (move, errors, undo), `test/e2e/reorder*.spec.ts`, `ui/src/lib/order.test.ts`, `flip.test.ts`, `motion.test.ts`, `stores/tasks.test.ts`, and the Go core and domain unit tests. I ran `git log` and `git diff` on the acceptance and e2e files to look for weakening. I did not re-run the suites; I relied on checks.md (lint, test with race detector, 61 e2e specs and build all exit 0).

## Findings
### TEST-1 [minor] Wall-clock timing assertion in a unit test
- Where: `ui/src/lib/order.test.ts:191-203`
- Rule: Flakiness check (wall-clock time). Design AC-20 row, "vitest budget test (planMove over 1000 rows)".
- Evidence: The test asserts that the mean `planMove` time over 200 runs is under 2 ms, using `performance.now()`. The margin is generous, since planMove is O(n) over 1000 rows. A heavily loaded CI machine could still make it flaky. I have not seen it fail, so this is unconfirmed; confirming would take repeated runs under load.
- Fix: Keep it, but widen the bound (for example to 5 ms). Alternatively assert on an operation count or move it into the tagged perf set.

### TEST-2 [minor] AC-5 has no UI-level test of a drag into the carried-over block
- Where: `test/e2e/reorder.spec.ts`, `ui/src/lib/order.test.ts:116`
- Rule: AC-5 is marked "(API/UI)". The design maps it to "order.ts unit + acceptance (API with resulting neighbours)", so this follows the design.
- Evidence: AC-5 is covered by the `planMove` unit test "puts a task of the day dropped into another day's block at the nearest end" and by the acceptance test `TestAC5_TodayTaskIntoCarriedOverBlock`. No e2e drags a today task above a carried-over row. The keyboard e2e crosses the boundary in only one direction (X down), and the Alt+Up no-op case is covered. Nothing here is blocking.
- Fix: Optionally add one e2e that drags A above carried-over X and expects X, A. The existing fake-clock setup in `reorder-keyboard.spec.ts` can be reused.

## Notes (no action needed)
- **AC coverage:** every AC and listed edge case has a test at the level the design chose.
  - AC-1 to AC-11 and AC-16 are in the acceptance tests.
  - AC-3 compares the untouched tasks and checks that the revision rises.
  - AC-9 checks the revision and that no undo step is recorded.
  - AC-10 has per-case tests, plus a stale-neighbour test and a check that failed moves record no undo step.
  - AC-12 to AC-16 and AC-18 are e2e tests, including reload, `answers()` counts of `MoveTask` calls, undo-step checks via Meta+z, and text-field and end-of-list cases.
  - AC-17 has both a store test and an e2e with `failNextWrites`.
  - AC-19 has e2e tests for local, undo and remote moves, and for reduced motion.
  - AC-20 has an e2e perf spec on 200 rows, a Go benchmark and the `planMove` unit test.
  - The subtask and rank-tie cases of AC-10 are covered in core unit tests, as recorded in settled.md.
- **Acceptance-test integrity:** after commit `ecc7266` the acceptance `.go` files were never touched; only `README.md` changed. The only edits to `reorder.spec.ts` after it was written moved the `answers` helper into `fixtures.ts` and added `settled()` before drags. These are not weakening: no assertions were removed and nothing is skipped (grep for skip/fixme finds none).
- **Strength:** the assertions are behavioural: order text, selection, checked state, class names, response counts and revision. I found no tautologies. The e2e tests use the real stack, and the store test uses a fake transport, matching the project's pattern.
- **Flakiness:** no sleeps and no `waitForTimeout`. The perf spec opts out of the fake clock and is tagged `@perf`, with a documented one-dropped-frame tolerance. The checks.md worst gap of 24-29 ms against a 32.3 ms budget is a thin margin, so watch for CI noise.

## Learnings candidates
- none
