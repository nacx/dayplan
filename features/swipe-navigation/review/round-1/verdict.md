# Round 1 verdict: FIX
All checks are green, and spec, UX, security and architecture found nothing blocking. Two major findings hold up when checked against the code. PRAC-1: a short swipe can leave the page stuck off-centre. TEST-1: the AC-11 list e2e can't catch a broken drag guard. Both fixes are small and local. I also added one cheap polish item (UI-1). Nothing needs a human decision.

## Fix brief

### FX-1 (from PRAC-1) A short swipe can leave the page stuck off-centre if the next gesture starts before the idle timer fires
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/swipe.ts`. The `idle` closure in `swipeable` is at lines 143-146. `SwipeGesture.idle()` is at lines 115-117. The reset by timestamp is in `wheel()` at lines 87-91.
- **Problem:** The idle timer calls `pager.settle()` only when `gesture.idle()` returns "cancel", which needs `phase === "tracking"`.
  - Say gesture A tracks below the threshold, so `pager.offset` is non-zero and the peek is mounted.
  - The next wheel event then arrives with a timestamp more than 30 ms after A's last event, but before the timer fires. This can happen because the timer is scheduled from when the event was processed, not from its timestamp.
  - `wheel()` resets the gesture, and the new gesture becomes "vertical" or stays "pending"/"undecided".
  - When the timer fires, `idle()` returns "none" and nothing settles. The live page stays translated, with the inert neighbour showing, until the next page change.
  - I checked this path: `idle()` checks only the current phase, and only "track" re-arms the timer.
- **Expected outcome:**
  - An abandoned below-threshold swipe always springs back, whatever phase the gesture is in when its idle timer fires or when a new gesture replaces it.
  - Either approach works:
    - Settle unconditionally on idle. `Pager.settle()` already does nothing at rest or while a slide runs, and a new gesture that tracks re-arms the timer.
    - Or make `wheel()` report that it reset a gesture that was still tracking, so the attachment can settle.
  - Keep the current guarantee that a late timer can't split a swipe. A gesture that continues within 30 ms must not be settled in the middle of the swipe.
  - Add unit cases in `swipe.test.ts`:
    - Track to 40 px, then a vertical wheel at t0 + 35 ms, then fire the idle timer. Assert that `settle` was called.
    - The same, with a new gesture that is still "pending" when the timer fires.

### FX-2 (from TEST-1) The AC-11 list e2e must fail if the drag guard is broken
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-swipe-navigation/test/e2e/swipe.spec.ts`, around lines 479-499 (`AC-11: a swipe during a drag in the list is ignored`).
- **Problem:** The test swipes next and then previous before asserting the heading. With a broken guard, the page would go to Dec 2 and back to Dec 1, and the test would still pass. settled.md lists this as a known gap left for review.
- **Expected outcome:**
  - Straight after `swipeOnce(page, 1)`, with the drag held, assert that the list still shows "Tue, Dec 1". Use the same settle/frames wait the other negative tests use, so the check isn't satisfied before a page change could show up.
  - Either remove the return swipe, or keep it and assert again after it.
  - The drop assertion (`["B","C","A"]`) and the swipe after the drop stay as they are.
  - Don't weaken any assertion.

### FX-3 (from UI-1) The peek of an empty day should show the empty state
- **Where:** `/Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/components/TaskList.svelte`, the `page` snippet. The live branch renders `.empty` and the peek branch renders nothing.
- **Problem:** When the incoming day is empty, it slides in as a blank area. "Nothing planned for …" then pops in when the slide ends, so the page turn doesn't look the same as the settled page.
- **Expected outcome:**
  - The peek of an empty day shows the same empty message, worded for `peekDay`. It should look identical to the live page once it settles.
  - It stays inert and aria-hidden.
  - Check it in the running app (key → onto an empty day), and keep the swipe-perf budget green.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| ARCH-1 | minor | Peek TaskRow and DayCell still register pragmatic-dnd drag sources and drop targets | The pane is `inert`, so it isn't hit-tested and no drag or drop can land on it. It lives for at most one slide, and swipe-perf is within budget. Worth a follow-up: either a `static` prop on TaskRow and DayCell, or a sentence in ADR 0021 listing it as a bounded exception. |
| PRAC-2 | minor | The month peek duplicates `task-<id>` DOM ids during a slide | Confirmed: TaskRow.svelte:284 renders `id="task-{task.id}{suffix}"`, and neighbouring month grids share edge days. The only document-level lookup (TaskList.svelte:329) is list-only, and the list peek never shares a task with the live day. It is latent, not a current bug. |
| CONS-1 / PRAC-3 | minor | `NOOP` is declared in TaskList and CalendarGrid, and the `cell` branch is repeated in `monthGrid` | Both are one-liners. Extract a shared helper if a third use appears. |
| CONS-2 | minor | `localDay` repeats the formatting in `plusDays` (test/e2e/calendar.ts) | Cosmetic test-helper duplication. Pick it up if the file is touched anyway. |

## Rejected
| ID | Reason |
|---|---|
| SPEC-1 | Not a defect: the peek appearing one frame later is approved in settled.md (user, slice 5). The reviewer says no fix is needed. |
| SPEC-2 | Not a defect: the Reveal re-arm is approved in settled.md ("keep it", user). The reviewer says no fix is needed. |

## Re-review scope for next round
practices (PRAC-1), test (TEST-1), ui (UI-1), consistency, practices.

## Learnings candidates
- **Input handling (typescript/svelte checklist):** a gesture state machine that resets on event timestamps but cleans up on a wall-clock timer needs cleanup that is idempotent and doesn't depend on the phase. Otherwise a timer that fires after the next gesture's first event skips the cleanup. (PRAC)
- **Convention:** a component rendered as an inert copy (a peek or preview) should suppress its pragmatic-dnd attachments and unique DOM ids, not just its callbacks and live-only props. (ARCH-1, PRAC-2)
- **Test strength:** a negative e2e ("X does not change the page") must assert straight after the action. A there-and-back sequence hides the regression. (TEST-1)
- **abstractions.md is stale:**
  - The drag primitives `pointOf`, `press` and `moveTo` now live in `test/e2e/fixtures.ts`.
  - The `Reveal` entry should say it restarts per day from an `$effect.pre`.
  - Add entries for:
    - `Pager`/`PagerView`
    - `PageTrack` (`data-page="live"`/`"peek"`, `bind:live`; the single wrapper for paged view content)
    - `SwipeGesture`/`swipeable`/`SWIPE`
    - `watchDrags`
    - `ViewState.neighbour`/`periodOf`/`PageDir`
    - DayCell `limit`
    - the e2e swipe helpers (`swipe`, `swipeOnce`, `longSwipe`, `shortSwipe`, `swipeIdle`, `seedBusy`, `localDay`)
- **conventions.md "Scroll regions":** `PageTrack` wraps the paged region in each view and takes over its flex role. Popovers must render outside `PageTrack`, because its transform breaks `position: fixed`.

Files:
- /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/swipe.ts
- /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/test/e2e/swipe.spec.ts
- /Users/nacx/src/git-worktrees/dayplan-swipe-navigation/ui/src/lib/components/TaskList.svelte
- /Users/nacx/src/dayplan/.factory/features/swipe-navigation/review/round-1/
