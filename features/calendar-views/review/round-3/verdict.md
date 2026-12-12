# Round 3 verdict: FIX
All checks pass at a0a5b8f: lint, test, build and e2e (124 passed). The spec, test and UI reviewers found nothing, and I agree AC-29 is met. Two findings hold up and are worth fixing now. UX-1 is a visible defect in AC-29's own "selected row in view" clause, and the fix is one line. Since that already costs a round, CONS-1 (major, test-only) goes in the same round. Nothing oscillates: round 2 had no fixes, and the round-1 fixes weren't touched.

## Fix brief

### FX-1 (from UX-1) The month's sticky weekday row can hide the selected row
- **Where:** `ui/src/lib/components/CalendarGrid.svelte`, the month's `<ScrollRegion>` (around lines 579-592) and the sticky `.weekday`/`.corner` styles (around lines 649-657). `ScrollRegion.svelte` sets no scroll padding.
- **Problem:** the weekday row is `position: sticky; top: 0` inside the month's scroll region. A selected row gets scrolled into view in two ways: `row.focus()` in TaskRow.svelte:197/204/216, and `scrollIntoView({block: "nearest"})` in App.svelte:87 and DayCell.svelte:148. Both line the row up with the region's top edge, and neither allows for the sticky row. So when k, ↑ or ⇧↑ moves the selection to a row scrolled above the top, the row lands partly under the weekday row (about 20 px). That breaks AC-29's "selected row in view".
- **Expected outcome:**
  - In a scrolled month, a row selected by keyboard while moving up sits fully below the weekday row's bottom edge. The same holds after a view switch's reset.
  - The list and week regions don't change: they have no sticky header.
  - Suggested approach: give the month's region a `scroll-padding-top` equal to the weekday row's height. Prefer a prop or class on ScrollRegion, or a scoped `:global` hook, over a magic number spread across files.
  - Add an e2e check in `test/e2e/calendar-views.spec.ts`: scroll a busy month down, step the selection up with k until the region scrolls, then assert that the selected row's top is at or below the weekday row's bottom.
  - Confirm the defect with that test first. If the test shows WebKit already keeps the row clear, record that in implementation-notes and keep the test as a guard.

### FX-2 (from CONS-1) Extract the shared e2e drag steps
- **Where:** `test/e2e/calendar-drag.spec.ts`: `dragTo` at :52-73, plus `holdAtBottom` and `dropAt` at :319-355.
- **Problem:** `dropAt` repeats `dragTo`'s Spot-to-point math and the WebKit "one more move" step. `holdAtBottom` repeats the press sequence (move, down, 4-step nudge, 12-step move, extra move). The copies can drift apart. The undocumented WebKit late-move workaround in `dropAt` is the likeliest place.
- **Expected outcome:**
  - One helper turns a `Spot` into a point.
  - One helper presses and lifts a row.
  - One helper moves to a point and adds the WebKit extra move, with the comment kept in that one place.
  - `dragTo`, `holdAtBottom` and `dropAt` are built from these helpers.
  - The empty-area x differs today: `dragTo` uses `box.width / 2` and `dropAt` uses `Math.min(44, box.width / 2)`. Keep `dragTo`'s current behaviour for the existing tests: either parameterize it, or show that the unified value passes every drag test.
  - No assertions change, and all e2e tests stay green.

## Deferred
| ID | Severity | Title | Reason |
|---|---|---|---|
| PRAC-1 | minor | The edge-scroll loop keeps scheduling frames when the region can't scroll any further | Confirmed at dnd.ts:174-185: `speed()` ignores whether the region can scroll. The loop only runs while the pointer is in the 48 px band during a drag, and each frame is a no-op write, so the cost is negligible. It does contradict the doc comment's "costs nothing", so it's a cheap follow-up: zero the speed when `scrollTop` is at either bound. |
| PRAC-2 | minor | The perf test avoids the edge-scroll path instead of measuring it | The tall viewport (reorder-perf.spec.ts:108-110) deliberately keeps the AC-20 sweep measuring what it always measured, and the comment says so. A perf case for a drag held in the bottom band of a 200-row list is new coverage, not a regression. Follow-up. |

## Rejected
| ID | Reason |
|---|---|
| CONS-2 | The reviewer says no action is needed: `scrollTop` and `wheelDown` are only used in one spec. Move them to `calendar.ts` when a second spec needs them. |

## Re-review scope for next round
- UX: FX-1
- Consistency: FX-2, always included
- Practices: always included
- Test: both fixes add or reshape e2e helpers and tests

Spec, UI and architecture aren't needed.

## Learnings candidates
- **Brain staleness, scroll layout:**
  - conventions.md:52 (Svelte 5 gotchas) still says the document scroll survives an `{#if}` view swap. That's no longer true: the document never scrolls. Only `[data-region]` elements scroll, and App's `top()` resets them through `REGION`.
  - Replace that gotcha with a "scroll regions, not the document" convention:
    - a window-high flex column in `main` with `main > * { flex: none }`
    - one `ScrollRegion` per scrolling part, with `fill` for week columns
    - `scrollOnDrag`, because WebKit's native drag doesn't auto-scroll inner overflow
- **Sticky headers inside scroll regions:** they need a matching `scroll-padding-top`. Otherwise focus and `scrollIntoView` can leave the selected row hidden behind the header. Add this to the UI conventions and the review checklist.
- **abstractions.md:**
  - add `ScrollRegion` (with `fill`), `REGION`, and `scrollOnDrag`/`edgeSpeed` in dnd.ts
  - add the e2e helpers `region`, `columnRegion`, `scrollTops` and `hints` in `test/e2e/calendar.ts`
- **Recurring:** e2e pointer and drag helpers get copied, not shared, as seen here and in earlier features' harness helpers. Shared drag primitives should live in one place, with WebKit workarounds documented once.
- **Carried from round 2:** the round-2 learnings and final-report notes still stand. That includes the CONS-1 row-key table follow-up, the round-1 deferrals, and the hand-checked window fit.

Files:
- Round reports and checks: /Users/nacx/src/dayplan/.factory/features/calendar-views/review/round-3/
- FX-1: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/CalendarGrid.svelte, /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/components/ScrollRegion.svelte, /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/calendar-views.spec.ts
- FX-2: /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/calendar-drag.spec.ts
- Deferred PRAC-1: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/dnd.ts (lines 174-185)
