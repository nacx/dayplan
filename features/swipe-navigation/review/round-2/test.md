## Reviewer: test quality
## Scope checked
Round 2 diff (9d448a8..HEAD): swipe.test.ts, swipe.ts, swipe.spec.ts, TaskList.svelte. I read the round-2 checks.md results (lint, unit, e2e, make check) and did not re-run anything. I compared the AC-11 e2e change against its earlier version with git diff. I did not run the race detector, since the changed code is TypeScript and the unit suite is deterministic.

## Findings
### TEST-1 [minor] The empty-day peek has no test for the "today" or filtering wording
- Where: /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/components/TaskList.svelte:117-123 and :497-504. The e2e test is test/e2e/swipe.spec.ts ("an empty day's peek shows its empty message").
- Rule: AC coverage and test strength (checklist items 1-2). The peek's text should match what the page shows once it settles.
- Evidence:
  - The new e2e test only covers the "Nothing planned for tomorrow/yesterday." branch.
  - The shared `empty` snippet also has a "today" branch ("Nothing here yet…") and a "No matches." branch. The peek reaches the "today" branch when view.offset + pager.peek === 0. It reaches "No matches" while a filter is active.
  - Neither peek variant is asserted. If `peekName` were wrong at offset ±1, nothing would catch it.
  - I have not confirmed this is a real bug, only that no test would catch it.
- Fix: add one e2e case that swipes from tomorrow back to today on an empty today and expects the "Nothing here yet" text in the peek. Optionally add one with a filter active.

### TEST-2 [minor] The swipe-perf test is timing-based and flaky under load
- Where: /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/test/e2e/swipe.spec.ts (the perf test, unchanged this round). Evidence is in checks.md.
- Rule: Flakiness (checklist item 5).
- Evidence: checks.md records one earlier "follow 28 ms" spike against the 16 ms budget. It also records a reorder-perf frame-rate failure under load that passed when run alone. The design deliberately uses fakeClock: false for these tests, so the cause is load, not a logic bug.
- Fix: nothing for this feature. If the swipe-perf test flakes again in CI, give it the same treatment as the other perf specs: run it serially or retry it, not looser budgets.

## Round 2 changes that are good
- Settle-after-abandon (swipe.ts): the fix has unit coverage at both levels. SwipeGesture tests cover cancel for the vertical and still-pending cases. They also show the settle is cleared after a commit. swipeable tests cover pager.settle being called once.
- AC-11 list e2e: the test is strengthened. Heading assertions now run after each swipe, so a guard that misses both swipes can no longer pass. This closes the gap noted in settled.md. No acceptance test was weakened.

## Learnings candidates
- none
