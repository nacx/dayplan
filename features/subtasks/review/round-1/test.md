## Reviewer: test quality (TEST)
## Scope checked
I mapped AC-1..AC-32 and the edge cases to tests. I read the acceptance, e2e and core unit test inventories. I ran `git log` and `git diff` on `test/acceptance/subtasks`, the e2e specs and the touched vitest files, to look for weakening. I did not re-run the suites. checks.md already shows `make test` (Go unit with -race, acceptance, vitest) green on 50315dc, and the e2e failures it records are only the two @perf specs, which settled.md excludes.

Result: coverage is strong, and I found no blocking or major problems.
- **AC coverage:** AC-1..AC-21 are in `test/acceptance/subtasks` (collapsed, complete, delete, errors, move, nest, pending, undo). AC-20 uses a restart. AC-22..AC-32 are in `test/e2e/subtasks.spec.ts` (20 tests), backed by vitest for `tree.ts`, `subtasks.ts`, `order.ts`, `dnd.ts`, `flip.ts` and the store. The design's extra levels are present:
  - `checkTree` interleavings: `TestCheckTree` and `TestCheckTreeRules`.
  - Merge union: `TestHistoryPushMergesUnion`.
  - `keepView` and the collapsed flag: `TestSetCollapsed` in `planner_test.go`.
  - 10k-task benchmarks with subtasks: `BenchmarkMoveParentRPC`.
  - Drag perf: `reorder-perf.spec.ts`.
- **Acceptance integrity:** the acceptance Go files were committed once, in 7d3342d, and never touched afterwards. Later commits changed only the README. The e2e and vitest diffs against main remove only a helper, an import and a comment. Nothing was loosened and nothing is skipped (no `t.Skip`).
- **Test strength:** the tests use fakes (`memStore`, `fixedClock`) and real sqlite. They check structural outcomes such as order, parent, day and undo state, not just "no error". Rejection cases check that nothing changed and that no undo step was recorded.
- **Conventions:** table-driven style, the `// AC-n:` comments and the README matrix are all followed. New generic helpers were appended at the end of `harness/helpers.go`. `rpc` and `seedTask` moved to `fixtures.ts` as the design said.

## Findings
### TEST-1 [minor] Week/month cell behaviour with subtasks has no test
- Where: `ui/src/lib/components/CalendarGrid.svelte` (the keyboard-move change), `test/e2e/subtasks.spec.ts`
- Rule: settled.md line 29 (merge decisions) and the conventions' "every behaviour a test" practice. Spec AC-9 covers the core day carry, not the cells.
- Evidence: `grep` finds no use of `seedSubtask`, `parentId` or `parent_task_id` in any calendar or cell e2e spec, and no cell-related subtask test in vitest. These behaviours are untested:
  - Cells show only top-level tasks.
  - Alt+arrow on a parent in a cell moves it with its subtasks to another day. That path uses the new `planMove(..., () => [])` and `keyboardDrop` over `top` rows.
  - A subtask never appears in a cell.
  A regression such as a subtask leaking into a cell would pass the whole suite.
- Fix: add one e2e test, in `subtasks.spec.ts` or a calendar spec. Seed a parent with a subtask on a day, open the week view, and assert the cell lists only the parent. Alt+Arrow the parent to the next day, then assert (with a reload only at the end) that the subtask follows it, via the list or `rpc`. Alternatively add a vitest case on `store.forDay` and `dayOrder` with subtasks.

### TEST-2 [minor] Wall-clock sleep in a new e2e test
- Where: `test/e2e/subtasks.spec.ts:932`
- Rule: conventions Testing → E2E: "drive time with `page.clock.runFor`/`fastForward`, never wall-clock sleeps".
- Evidence: `await page.waitForTimeout(1000); // well past the grace period`. The same pattern exists in `complete.spec.ts:78` and `complete.spec.ts:102`, so it follows a precedent. It adds 1 s to the run and depends on real time.
- Fix: replace it with `page.clock.runFor(...)` or `fastForward` past the grace period, as the other grace-period specs do.

## Learnings candidates
- Conventions say "never wall-clock sleeps" in e2e, but `complete.spec.ts` and the new subtasks spec still use `waitForTimeout`. Either note the existing exceptions or fix them.
- Cell (week/month) behaviour for features that add per-task structure is a recurring blind spot after a merge from calendar-views. A checklist item for features touching `forDay`/`dayOrder` would help: test the cells too.
