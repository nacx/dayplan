## Reviewer: PRAC (correctness & best practices)
## Scope checked
The b7ca2f4..HEAD diff (AC-29 scroll regions) in /Users/nacx/src/git-worktrees/dayplan-calendar-views. I read in full: ui/src/App.svelte, ui/src/lib/components/{ScrollRegion,CalendarGrid,DayCell,TaskList,CommandBar}.svelte, ui/src/lib/dnd.ts with dnd.test.ts, ui/src/styles/tokens.css, the e2e helper changes, and docs/design.md. I also read the context the diff depends on: Popover placement (it re-places on scroll via `onscrollcapture`, so scrolling an inner region still moves it with its anchor), flip.ts, how TaskRow selects and drags, and how CalendarGrid moves the focus. I checked the diff against the TypeScript stack review checklist. I did not re-run lint: round-3/checks.md records `make lint`, `make test`, `make build` and `make test-e2e` all exiting 0 (124 e2e passed).

Things I checked that hold up:
- **Layout:** body margin is 0 and the drag strip sits inside `main`, so the document never scrolls. The class selectors win over `main > :global(*) { flex: none }` on specificity, so the `flex` settings on the regions and the week grid apply.
- **`scrollOnDrag` cleanup:** each new frame overwrites `frame` before the scroll, so `stop()` cancels the frame that is actually live. Tearing the attachment down cancels the frame and removes the monitor.
- **Region box read once per drag:** this is safe. A row is selected on click, and a drag suppresses the click, so the focus and the width of the wide week column don't change during a drag.
- **`edgeSpeed`:** the boundaries are exact and the unit tests cover them.
- **"+N more" `scrollIntoView` effect:** it depends on `expanded`, `more` and `moreEl`, and only one cell can have `more` true.
- **App reset:** it scrolls every `[data-region]` back to the top.
- **TaskList:** the empty message moved inside the region and the LinkPopover stayed outside. Nothing else depends on window scrolling: no other `window.scroll` or `scrollY` is left.

## Findings
### PRAC-1 [minor] The edge-scroll loop keeps scheduling frames when the region can't scroll any further
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/ui/src/lib/dnd.ts:174-185
- Rule: Simplification / no wasted work. The doc comment on `scrollOnDrag` says "Frames run only while the pointer is near an edge … a drag elsewhere costs nothing".
- Evidence: `speed()` looks only at where the pointer is, not whether the region can scroll. Three cases keep a requestAnimationFrame loop running for as long as the pointer stays within 48 px of an edge (or up to 48 px past it), even though `scrollTop += dy` changes nothing:
  - a short list that doesn't overflow, where dropping below the last row puts the pointer in the bottom band;
  - a region already scrolled to the top or bottom;
  - a week column with few rows.
  
  The behaviour is correct and the cost is small, but the loop never does anything in these cases.
- Fix: in `scroll`/`follow`, treat the speed as 0 when the region can't move in that direction. For example, scroll up only if `element.scrollTop > 0`, and scroll down only if `element.scrollTop + element.clientHeight < element.scrollHeight`.

### PRAC-2 [minor] The perf test now avoids the edge-scroll path instead of measuring it
- Where: /Users/nacx/src/git-worktrees/dayplan-calendar-views/test/e2e/reorder-perf.spec.ts:108-110
- Rule: Global and stack testing practice: a new hot path in a drag gets budget coverage (AC-6 performance budget).
- Evidence: the 200-row drag perf test raises the viewport to 1300 px tall so that the sweep never enters the list's bottom band. The new per-frame `scrollTop` writes during a drag over a long list are therefore not covered by the frame-rate budget. Those writes trigger layout and re-run the hitbox on dragover, which is the case most likely to drop frames.
- Fix: keep the tall-viewport sweep. Add a second perf case that holds the pointer in the bottom band of a 200-row list for about a second, and assert the same frame budget while the region scrolls.

## Learnings candidates
- none
