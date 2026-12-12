## Reviewer: test quality
## Scope checked
Round 2 changes (e13839d..HEAD, including the merge) against spec ACs 1-20 and the design's AC to test map. I read the round-2 fix diff for `test/acceptance/drag-reorder`, `order.test.ts`, `tasks.test.ts` and `reorder-keyboard.spec.ts`, and the `git log` and stat for the acceptance files. I did not re-run tests. I relied on `checks.md`: lint, make test with -race, 62 WebKit e2e specs, build and check all exit 0.
## Findings
### TEST-1 [minor] @perf e2e spec failed intermittently under load
- Where: `/Users/nacx/src/git-worktrees/dayplan-drag-reorder/test/e2e/reorder-perf.spec.ts`
- Rule: Flakiness check; design "Risks" says AC-20 is noisy on CI and should be tagged and run locally.
- Evidence: `checks.md` notes the spec failed at load ~10 (43 ms, then 37 ms in 1 of 6 reruns) against the design budget of "no gap > 32 ms". It passed at load ~5. The design's tagging fallback is already in place (the `@perf` tag).
- Fix: Keep it tagged. If `make check` or CI runs it on shared machines, either exclude it or widen the budget. Alternatively, assert on a percentile or on the number of frames over budget, not a single gap. Not blocking.
## Verification notes
- AC coverage holds after the merge and fixes. The fix commit adds the AC-6 `planMove` full-order case in `order.test.ts`. It adds a store test for `dayTasks` and earlier-day loading, and a store test for the AC-6 move against the earlier day's full order. It adds a keyboard e2e that includes a reload. These assert the exact neighbour IDs sent (`[B,H]`, `[C,""]`) and the resulting orders, so they would fail if the behaviour broke.
- Acceptance-test integrity: `drag-reorder/{move,errors,undo}_test.go` changed in the fix only by moving helpers to `harness` (`harness.Add`, `harness.TodayList`, `Snapshot.Equal` and so on). I found no assertions removed, loosened or skipped. The `today-list` and `dock-badge` acceptance tests got the same mechanical refactor. Every `Test*` assertion survives as a renamed call.
- The merge combined `dock-badge`, `today-list` and `drag-reorder` onto the shared `harness/helpers.go`. The diff is consistent and `make test` passes.
- The `order.test.ts` signature change (`byDay` helper, `all` parameter) is mechanical. The no-op and null cases still assert the same outcomes.
- No sleeps or wall-clock assumptions in the new tests. The e2e uses `setNow` with a fake clock and `expect.poll`. The store test uses `vi.waitFor`.
## Learnings candidates
- The fixer's edit to the "Shared acceptance helpers" line in `conventions.md` (`checks.md` note) should be confirmed in learn. The shared helpers do now live in `test/acceptance/harness/helpers.go`, so the edit looks correct.
- Perf-budget e2e specs need an explicit "tagged, not run in the gate" or tolerance rule, because they are load-sensitive.
