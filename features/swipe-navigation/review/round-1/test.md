## Reviewer: test quality
## Scope checked
I mapped every AC (1–17) and the spec's edge cases to tests in `test/e2e/swipe.spec.ts`, `swipe.test.ts`, `pager.test.ts` and `view.test.ts`. I compared `swipe.spec.ts` at `be1a70b` against HEAD to check acceptance-test integrity. I scanned the new tests for sleeps, `waitForTimeout` and unseeded randomness. I did not re-run the tests, so my race-detector pass is not done. I relied on `checks.md`, which shows vitest 358 passing and e2e 157 passing.

## Findings
### TEST-1 [major] AC-11 list e2e can't catch a missing drag guard
- Where: `/Users/nacx/src/git-worktrees/dayplan-swipe-navigation/test/e2e/swipe.spec.ts:479-499` (`AC-11: a swipe during a drag in the list is ignored`)
- Rule: spec AC-11 ("the page does not change and the drag continues"). Test-strength check ("would the test fail if the behavior broke?"). `settled.md` records this as a known gap left for review.
- Evidence:
  - The test holds row A, swipes next (`swipeOnce(page, 1)`), then swipes previous (`longSwipe(page, -1)`).
  - Only after both swipes does it assert `heading == "Tue, Dec 1"`.
  - If the drag guard were broken, the first swipe would page to Dec 2 and the second would page back to Dec 1. The heading assertion would pass.
  - The drop assertion `["B","C","A"]` would probably still pass, because the drag monitor is attached to the list and the list is back on Dec 1 by then.
  - The week variant (lines 501-519) asserts the header right after the swipe, so it does catch a broken guard.
  - The `drags` seam unit test at `swipe.test.ts:260` covers the guard in jsdom only.
- Fix: assert `heading == "Tue, Dec 1"` straight after `swipeOnce(page, 1)`, and again after `longSwipe(page, -1)`. Drop the round trip, or keep the previous swipe but check between the two swipes.

## Learnings candidates
- none. AC coverage is complete, and no e2e or unit test reads the wall clock.
  - The e2e swipes use stamped event timestamps.
  - The unit `swipeable` tests fake only `setTimeout` and `clearTimeout`.
  - `swipe.spec.ts` changed after `be1a70b` only by dropping `test.fixme`, plus one prettier reflow of the AC-17 signature. No assertions were weakened.
  - The unit tests cover the 29 ms vs 31 ms gap boundary, a late call whose timestamp shows a short gap, axis-lock tables, and the `neighbour == step` and clamping tables.
  - The only scope narrowing is AC-13 covering the link popover only (the date popover doesn't exist yet). `settled.md` already records it, so I'm not re-raising it.
