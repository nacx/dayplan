## Reviewer: spec compliance (SPEC)
## Scope checked
Round 3 focus is AC-29 (slice 10 and its follow-up, b7ca2f4..HEAD). I read spec, settled, implementation-notes and checks (lint, test, build and e2e all green: 124 passed). I traced the diff of App.svelte, CalendarGrid.svelte, TaskList.svelte, ScrollRegion.svelte, DayCell.svelte and dnd.ts, and the matching e2e tests and docs.

| AC | verdict | evidence |
|---|---|---|
| AC-29 list: only rows scroll | met | TaskList.svelte wraps `<ul>` and the empty line in `<ScrollRegion>`. App `main` is `100vh` in a flex column with `main > * { flex: none }`, so the bar, header and Hints never shrink. Test "only the list's rows scroll". |
| AC-29 week: only day columns scroll | met | Each DayCell content sits in `<ScrollRegion fill>`. `.grid.week { flex: 1 1 auto; min-height: 0 }`. This matches the settled.md week-column decision (line 25). Test "each week column scrolls on its own". |
| AC-29 month: only week rows scroll, weekday row fixed | met | CalendarGrid.svelte wraps the month grid in one region. `.weekday` and `.corner` are `position: sticky; top: 0`. Test "only the month's weeks scroll". |
| AC-29 header and bar fixed, clear of traffic lights | met, partly by hand | The bar and header are outside any region. The traffic-light check is a human step in the README. |
| AC-29 hints below the last row when short, pinned at the bottom when scrolling | met for list and month | Hints is a flex-none sibling after the region. The region has `flex: 0 1 auto`, so a short list leaves the hints right under it (test "a short list has its key hints right below the last row"). In the week the columns fill the height, so the hints always sit at the window bottom. That is within the settled "window-tall cards" choice. |
| AC-29 a view switch starts content at the top with the selected row in view | met | App.svelte `top()` scrolls every `[data-region]` to 0, then calls `scrollIntoView` on the selected row. It runs after `tick()` and again after the resize. Tests cover the list, the month and the week columns (`scrollTops` is `[0,0,0,0,0,0,0]`). |
| AC-29 drag near an edge scrolls | met | `scrollOnDrag` attachment in dnd.ts, with `edgeSpeed` unit tests and e2e drags in the list, a week column and the month. |
| AC-28 interplay | met | MONTH_CHROME is unchanged and re-checked in the real app (slice 10 note). No resize logic changed. |
| AC-1..AC-27 | not re-opened | Round 3 scope is slice 10. The e2e suite is green. The only changes to existing tests are viewport sizes and the scrollTop check, with no assertion weakened (slice 10 notes). |

Non-goals: none implemented. Scope creep: none found. `scrollOnDrag` and the region's `overscroll-behavior: contain` serve AC-29's "drag near an edge" and the scroll behaviour. Deviations: the implementation-notes deviations are test viewport sizes only, with no user-visible change. The week-column choice is in settled.md.

## Findings
No findings.

## Learnings candidates
- none
