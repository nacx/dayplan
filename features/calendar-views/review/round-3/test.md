## Reviewer: test quality
## Scope checked
Diff b7ca2f4..HEAD, scoped to AC-29. I read the e2e specs (calendar-views, calendar-drag, calendar helpers, reorder-perf), ui/src/lib/dnd.test.ts, the dnd.ts additions, and checks.md. I did not re-run the tests: checks.md shows make test and make test-e2e passing (124 e2e passed).
## Findings
No findings.

- **AC-29 coverage:** every clause has an e2e test at the design's level. Each view is covered for wheel scrolling with the bar, header, weekday row and hints fixed, and the document not scrolling. List, week and month are each covered for a keyboard selection scrolling into view and for a drag near the bottom edge scrolling and then dropping. Week columns are covered for scrolling independently. A short list has its hints right below the last row. A view switch resets the scroll, in the AC-28 test. `edgeSpeed` is unit-tested at its boundaries and ramp.
- **Strength:** assertions are concrete: before/after positions, scrollTop, `toBeInViewport({ratio:1})`, and the drop result. The drag tests would fail if the edge scrolling broke.
- **Acceptance-test integrity:** the only acceptance file touched in the range is the README (coverage doc). Edits to existing e2e tests are deliberate and explained in comments. The AC-28 test moved from window.scrollY to the region's scrollTop, because scrolling moved into the region. The viewport-size changes in the month-drag and reorder-perf tests keep drags clear of the new scroll edge. No assertions were loosened.
- **Flakiness:** the clock is fixed (TUE = 2026-12-01), the "2026-12-31" literal is therefore stable, and the tests use polling rather than sleeps.

Minor, no finding: `holdAtBottom` leaves the mouse button down if its poll times out. Playwright resets the page per test, so this is harmless.
## Learnings candidates
- none
