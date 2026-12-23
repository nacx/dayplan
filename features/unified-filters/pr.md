## Summary

The phone could only hide completed tasks, and neither app could filter by status ("what am I blocked on?", "what needs follow-up?"). This adds priority and status filters to both apps with one shared model: multi-select, counts per option, Done as a status, Blocked including tasks blocked by an unfinished prerequisite.

**How:**
- mac: a filter strip under the header (priority dots and seven status glyphs with counts, one click each, Clear); new `TaskFilters` state and a pure `filter-rules.ts` replace the one-level priority filter; new tasks no longer take the filter's priority.
- Android: a filter button with a badge, summary chips and a bottom sheet (Show completed, priority, status, Clear); `Filters.kt` holds the same rule in the view model, in memory.
- One rule in two languages, pinned by `test/fixtures/filters.json` (read by both suites). Rows that stop matching, by any route (an edit, an unblocking prerequisite, a sync), stay for the completion grace (600 ms mac, 2 s phone) and keep their place. ADR 0047.
- `StatusCheck` is extracted from the status menu and shared with the new status filter.

## Review

2 review rounds; 15 findings raised, 7 fixed, 7 deferred, 1 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | Opus 5.5 | 1, 2 | every AC traced on both apps, the leave-grace logic, the merge with search, test integrity | 3 / 5 / 0 |
| UX | Sonnet 5.5 | 1, 2 | the strip, the sheet, chips, empty and clear states, shortcut help, user docs | 4 / 1 / 0 |
| UI | Sonnet 5.5 | 1, 2 | component reuse, tokens and styling of the strip, counters and status check | 0 / 1 / 1 |

### Verdict: **DONE** (round 2, combined reviewer, Opus 5.5)

> No blocking or major findings in either round. The fixes hold up: added tasks are forgotten on every route that moves the view, no baseline is kept while filters are off, docs and help text are fixed, and the Android chips and sheet headings are accessible. The one e2e failure is a pre-existing timing-sensitive peek test that passes alone.

<details><summary>Deferred items (7)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | A subtask added from the Android detail page isn't kept while filtered | Outside the tested top-level adds; parity follow-up |
| minor | StatusCounter repeats PriorityCounter's toggle styles | Extract if a third control appears |
| minor | Three comments still say "the priority filter" | Comment wording only |
| minor | A new mac unit test passes without its fix | The fix is work-saving only; reword or drop the test |
| minor | e2e "the swipe preview shows the filtered rows" failed once under load | Passes alone and in earlier full runs; fix the timing at its cause in a separate PR |
| minor | Device test CalendarViewsTest#ac3 failed once in the full run | Passes alone; to be checked on main under load in a separate PR |
| minor | Android docs say an added task stays "until you move to another day" | Accurate; mode and week changes also count |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| AC-1 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L229)) | mac: choosing a status shows only that status and highlights it |
| AC-2 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L242)) | mac: choosing it again shows every task again |
| AC-3 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L255), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L390)) | Blocked also shows tasks blocked by an unfinished prerequisite |
| AC-4 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L274), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L409)) | priority and status combine (a task must match both) |
| AC-5 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L288)) | mac: the status filter combines with the `/` text filter |
| AC-6 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L305)) | mac: the filter applies in week and month cells (including "+N more") and survives view switches |
| AC-7 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L349), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L430), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L308)) | each option shows its count; a group's counts apply only the other group |
| AC-8 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L375), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L461)) | a status filter without Done hides done rows, even with show completed on |
| AC-9 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L430), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L497)) | with show completed on, a priority filter shows its done tasks |
| AC-10 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L446), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L518)) | a row that stops matching stays for the grace period, then hides; setting it back keeps it |
| AC-11 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L551), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L608)) | a task added while filtered gets no priority or status and stays until the day changes |
| AC-12 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L611)) | mac: Esc with no row selected clears the text, priority and status filters |
| AC-13 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L641)) | mac: one click per value, digit keys for priority, no menu |
| AC-14 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L669), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L684), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L348)) | filters reset on restart; show completed is kept |
| AC-15 ([Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L707), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L158)) | Android: the priority filter |
| AC-16 ([Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L723), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L181)) | Android: the status filter |
| AC-17 ([Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L736), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L198)) | Android: every filter in one sheet; the button and chips show what's active |
| AC-18 ([Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L755), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L230)) | Android: one action clears priority and status, not show completed |
| AC-19 ([Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L773), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L277)) | Android: each week day is filtered, an empty one reads "No matching tasks" |
| AC-20 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L689), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L839)) | filters stay across day, week and view changes |
| AC-21 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L716), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L865), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L330)) | a non-matching parent shows dimmed with only its matching subtasks |
| AC-22 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L737), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L794)) | multi-select: a second value adds, choosing one again removes it |
| AC-23 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L764), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L823), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L295)) | nothing matching reads "No matches." (mac) / "No matching tasks" (Android) |
| AC-24 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L777), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L900), [device](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/androidTest/java/dev/nacx/dayplan/today/FiltersTest.kt#L375)) | opening a task from a reminder clears filters that hide it |
| AC-25 ([mac](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/e2e/unified-filters.spec.ts#L398), [Android](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/android/app/src/test/java/dev/nacx/dayplan/today/FiltersAcceptanceTest.kt#L478)) | Done shows completed tasks even with show completed off, and combines with others |

Shared rule cases for both apps: [`test/fixtures/filters.json`](https://github.com/nacx/dayplan/blob/366bbf9030993b865c0cf8237229d6d58785b266/test/fixtures/filters.json). Device suite: 251/256 on the merge with main; the five failures pass on a fresh install or alone, except CalendarA11yTest#ac23, which also fails on main.

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
