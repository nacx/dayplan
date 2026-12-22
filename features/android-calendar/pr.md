## Summary

The phone showed one day at a time, a step at a time: there was no way to see the days ahead, jump to a date weeks away, or move a task to another day. This adds a week agenda where tasks can be dragged between days, a month grid unfolded from the header, and "Move to day…". It also fixes two defects found on the device: the header date was partly covered by the Today pill, and the "Subtask of …" hint was hidden under the lifted row while dragging.

**How:**
- Core: two new view streams, `WatchDays` (up to 7 days in one message, each exactly the day view, plus the week's counts) and `WatchDayCounts` (up to 42 days, for the month grid), built in one pass. They run on a latest-value watcher extracted from `WatchDay` (`internal/core/watch.go`).
- `DropTask` lands drops from another day's view and at the end of a day: literal ports of the Mac's `planCellDrop`/`planAppend`, plus the Mac drag layer's rule that a completed task never changes day. The shared drop fixtures gain a viewed day and new sections read by both `order.test.ts` and `drop_test.go`. ADR 0044 records this; three earlier error cases now land.
- Android: Day · Week tabs, a two-line header (the date is never cut or covered; no day swipe), the week agenda (a card per day, "+ Add to …", drag across days, TalkBack moves), the month grid (dots per day, paging, picking, drops on a cell), and "Move to day…" in the sheet. The nest hint is a tab hanging off the lifted row.

## Review

2 review rounds; 15 findings raised, 6 fixed, 8 deferred, 1 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (architecture, spec, practices, tests) | Opus 5.5 | 1–2 | Every AC traced through the core streams, drop dispatch, view model, week agenda, month grid and sheet; the round-1 fixes and their regression tests | 5 / 6 / 0 |
| API | Opus 5.5 | 1–2 | The new RPCs and messages, the wider DropTask, protovalidate rules and error codes; buf lint, format and breaking | 1 / 0 / 0 |
| UX | Sonnet 5.5 | 1 | The week agenda, month grid, header, tabs and the "Move to day…" sheet against the Day screen's patterns | 0 / 2 / 1 |

### Verdict: **DONE** (round 2, Opus 5.5)

> All three round-1 fix items are resolved in the code with regression tests that fail without them (delete and Undo in any Week section, month-cell drops after paging, TalkBack moves on Week rows); the deferred header flash, picker and proto-doc items were fixed in passing. All checks are green.

<details><summary>Deferred items (8)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | No JVM twin of the device test for delete/Undo in another Week section | The device test catches the regression end to end |
| minor | No test pinning that Day→Week no longer shows a loading header | The behaviour is consistent and noted; a test can follow |
| minor | Week rows rebuild their section's drop rows per row's semantics | Only while semantics are read; sections are small |
| minor | In Week, a move to a day outside the week isn't predicted | The local core answers in milliseconds |
| minor | `LocalDate.now()` / `Locale.getDefault()` in screen code | Consistency polish |
| minor | The "+" glyph of a Week add row isn't tappable on its own; Week add-line adds aren't announced | The label is a full-width 48 dp target |
| minor | Week labels are assembled in day–month order | The app is English-only; Day uses the same order |
| minor | The week-drag jank budget couldn't run on the AVD | Injected touches can't lift a row on this host's AVDs (the base branch fails the same Day test); a human check on the device |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L144) | Week lists Monday to Sunday of the shown day's week, today marked, the header reads the range |
| [AC-2](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/week_test.go#L62) | Each day of the week lists exactly what Day lists for it; carried tasks also under today |
| [AC-3](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L167) | Switching Day ↔ Week keeps the shown day, Week scrolled to it |
| [AC-4](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L203) | › steps a week and shows Today; Today returns to the current week |
| [AC-5](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L225) | The view is remembered; the foreground shows today's week with the grid folded |
| [AC-6](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/drop_test.go#L33) | A task dragged into another day lands between the rows it was dropped between |
| [AC-7](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/drop_test.go#L105) | A drop on an empty day or a heading lands at the end of that day |
| [AC-8](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/drop_test.go#L129) | A moved task takes its subtasks; a subtask dropped in another day leaves its parent |
| [AC-9](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/drop_test.go#L194) | A carried task moved to another day stops carrying; a completed task can't change day |
| [AC-10](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L475) | Week rows are fully editable: check, swipes with Undo, reorder, nest, add to a day |
| [AC-11](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/week_test.go#L171) | A task added by another client appears in its day's section and its count goes up |
| [AC-12](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/drop_test.go#L253) | A stale cross-day drop is refused and the core's state shows with a notice |
| [AC-13](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L545) | Tapping the date unfolds a Monday-first month grid under the header; tapping again folds it |
| [AC-14](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/test/acceptance/android-calendar/month_test.go#L46) | Month cells count unfinished tasks (open + in progress), carried ones into today, live |
| [AC-15](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L574) | ‹ › and one swipe page one month; Today returns to this month; the shown day doesn't change |
| [AC-16](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L601) | Picking a day folds the grid and shows it (its week in Week) |
| [AC-17](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L648) | A row dropped on a day cell moves to the end of that day; the shown day's cell does nothing |
| [AC-18](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L682) | "Move to day…" moves a task (and subtasks) to the picked day; none for completed tasks |
| [AC-19](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L738) | A swipe on the header no longer changes the day |
| [AC-20](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarHeaderTest.kt#L124) | At 360 dp and font scale 1.5 the header date is shown in full and nothing covers it |
| [AC-21](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarViewsTest.kt#L764) | The "Subtask of …" hint stays visible, clear of the lifted row and the finger, in Day and Week |
| [AC-22](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarA11yTest.kt#L109) | TalkBack names the switch, the date, steps, headings and cells, and offers "Move to day…" |
| [AC-23](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarA11yTest.kt#L222) | With animations off, the grid, week and month changes are instant |
| [AC-24](https://github.com/nacx/dayplan/blob/175b2e484af347aa35569be858c277225e05d3fe/android/app/src/androidTest/java/dev/nacx/dayplan/today/CalendarPerfTest.kt#L123) | Day ↔ Week, week step, grid open, month page and picking a day within 100 ms; a cross-day drop within one frame |

Measured on the benchmark AVD: Day ↔ Week 70 ms, week step 77 ms, grid open 97 ms, month page 61 ms, pick 83 ms, cross-day drop 12 ms in-app. The week-drag jank check is a human check on the device (see Deferred).

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
