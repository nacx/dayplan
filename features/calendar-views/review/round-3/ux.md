## Reviewer: UX
## Scope checked
Round 3 diff (b7ca2f4..HEAD) for the AC-29 scroll regions: ScrollRegion, App, CalendarGrid, DayCell, TaskList, dnd.ts, docs/design.md. I also read settled.md and the round 3 checks.md (lint, test, build and e2e all pass, 124 e2e). I did not launch the app.

## Findings
### UX-1 [minor] The month's sticky weekday row may cover a row that keyboard focus scrolls to the top edge
- Where: ui/src/lib/components/CalendarGrid.svelte:649-657 (sticky .weekday and .corner); ui/src/lib/components/ScrollRegion.svelte (.region sets no scroll-padding-top).
- Rule: AC-29, "weekday row fixed", together with the existing keyboard navigation (Shift+up/down, j/k), which relies on focus scrolling the row into view.
- Evidence: The weekday row is now position: sticky inside the month's scroll container. A "nearest" scroll-into-view aligns to the scrollport edge and does not account for the sticky header, so a row focused while scrolling up can land under the roughly 20 px weekday row. scrollIntoView is used the same way at App.svelte:87 and DayCell.svelte:148. I did not run this. The e2e tests pass, so they probably don't assert that the focused row is clear of the header.
- Fix: To confirm, scroll a busy month down, press Shift+up or k so the selection moves to a row near the top, and check whether it sits under the weekday row. If it does, add scroll-padding-top to the month's region equal to the weekday row height. A Playwright check that the selected row's top is at or below the weekday row's bottom would cover it.

## Learnings candidates
- A sticky header inside a scroll region needs a matching scroll-padding-top, otherwise focus or scrollIntoView can leave the selected row hidden behind it. This could be added to the UI conventions.
