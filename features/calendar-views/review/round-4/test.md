## Reviewer: test quality
## Scope checked
I read the diff a0a5b8f..HEAD. It touches test/e2e/calendar-drag.spec.ts, test/e2e/calendar-views.spec.ts, CalendarGrid.svelte and ScrollRegion.svelte. I also read the round-4 checks, where `make lint`, `make test`, `make build` and `make test-e2e` all exit 0 and e2e shows 125 passed, and I read settled.md. I did not re-run the tests, and the race detector does not apply to this e2e-only change.
## Findings
No blocking or major findings.

Round-3 fix (AC-29, month scroll): the new e2e test "a row selected upward in a scrolled month clears the weekday row" is a strong test.
- It asserts the selected row's top is at or below the weekday row's bottom. This fails if `scroll-padding-top` is dropped.
- It checks every step: Shift+Up to each earlier week, then j and k within the day.
- It requires that at least one step actually scrolled (`scrolled` is true), so it cannot pass vacuously.
- It uses a small viewport (1280x480), so the month is scrollable.
- It has no sleeps and no wall-clock time. It waits with `expect` and `toBeInViewport`.
- It follows the file's conventions: AC-tagged comment, shared helpers and seeded data.

Drag helper refactor (calendar-drag.spec.ts): `press`, `moveTo`, `pointOf` and `dragTo` replace three duplicated copies of the same code. Behaviour is the same, so no acceptance-test weakening and no assertions removed. One difference is that `dropAt` now moves in 12 steps instead of 8, which is harmless.

### TEST-1 [minor] Hard-coded `--sticky-top="17px"` is only checked indirectly
- Where: ui/src/lib/components/CalendarGrid.svelte:580
- Rule: Flakiness and strength (font-metric dependence)
- Evidence: The weekday row now has a fixed height of 17px, and its text plus `padding-bottom` must fit in it. The new test would fail if the content grew past 17px, because the row would then overlap the next row. That makes it a real guard, but a failure would point at the test, not at the constant. I did not confirm that a font or zoom change breaks it, so this is not blocking.
- Fix: None required. Optionally compare the `.weekday` box height to the region's scroll-padding in the test, so a mismatch fails with a clear message.
## Learnings candidates
- none
