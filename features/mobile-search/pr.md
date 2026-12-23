## Summary

The Android app showed one day or one week at a time and had no way to find a task by its text: finding last month's or next week's task meant paging through days. This adds global task search to the phone: any task or subtask, on any day and in any status, by words in its title or notes, with a jump to the task where it lives.

**How:**
- Core: a new unary `PlannerService.SearchTasks` (`GET /v1/tasks:search`) scans the in-memory tasks (no store change). It orders open tasks by distance to today, then done tasks by completion. It pages with an offset token bound to the query, returns a total count and a notes excerpt instead of notes, and shares one case-insensitive matcher with the link search (ADR 0046, amending 0011's no-page-buttons rule for search's "Show more").
- Android: a magnifier at the start of the bottom entry bar opens a search overlay over Today (field docked above the keyboard, results above). `SearchModel` lets the latest query win and keeps the last query for the process.
- Choosing a result moves the Day or Week view to the task's day, shows the row even if completed tasks are hidden or its parent is collapsed (without changing either setting), and flashes it. A task deleted meanwhile says "Task no longer exists".
- Extracted a shared `SearchField` (the link picker uses it too). User docs: `website/docs/android/search.md`.

## Review

2 review rounds; 13 findings raised, 3 fixed, 10 deferred, 0 rejected.

| Reviewer | Model | Rounds | What it checked | Findings (fixed / deferred / rejected) |
|---|---|---|---|---|
| Combined (spec, architecture, consistency, practices, tests) | opus 5.5 | 1, 2 | Every AC traced through core, adapter, Kotlin model/overlay/reveal and the tests; duplication against the harness and test support; test strength | 3 / 6 / 0 |
| Security | opus 5.5 | 1 | Trust boundary of the new RPC, input bounds, page-token tampering, logging of queries, in-memory query lifetime | 0 / 0 / 0 |
| API | opus 5.5 | 1 | The SearchTasks contract against existing RPCs; `buf lint`/`format`/`breaking` (clean); validation and error mapping end to end | 0 / 1 / 0 |
| UX | sonnet 5.5 | 1 | The search overlay's states, TalkBack, and the user docs page | 0 / 3 / 0 |

### Approver verdict: **DONE** (round 2, opus 5.5)

> Both round-1 fixes are resolved: the status-note helper moved to the shared acceptance harness, and the "latest query wins" test now sends every stale query and fails without `flatMapLatest`. The only new finding was a misplaced doc comment, since fixed.

<details><summary>Deferred items (10)</summary>

| Severity | Title | Reason |
|---|---|---|
| minor | Search field text comes from a collected StateFlow | Not shown to lose input; to confirm with a real keyboard |
| minor | Meta line uses the long status name, not the day view's short tag | Glyph and priority dot are shared; the chosen design's meta line |
| minor | Third private copy of a test-support helper (`inTag`) | Extract when next touched |
| minor | A failed first page leaves the previous query's results on screen (raised twice) | Needs a failure of the local core, which is rare |
| minor | A row beyond the day view's cap waits ~5 s and closes without a flash | Only on very full days |
| minor | A unit test checks state after a fixed sleep | Weak, not failing; fix when touched |
| minor | `total_count` instead of AIP-158 `total_size` | First total in the API; recorded in ADR 0046 |
| minor | TalkBack doesn't announce the result count or "no match" | Needs a debounce decision |
| minor | Docs list the status twice; result rows have no button role | Copy and accessibility polish |

</details>

## Acceptance tests

| AC | What it checks |
|---|---|
| [AC-1](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/androidTest/java/dev/nacx/dayplan/today/SearchTest.kt#L116) | Search opens from the Day and Week views with an empty, focused field and a hint |
| [AC-2](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/androidTest/java/dev/nacx/dayplan/today/SearchTest.kt#L164) | Closing (✕ or Back) returns to the same view, day and scroll position |
| [AC-3](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/test/acceptance/mobile-search/match_test.go#L25) | Title or notes match in any case, on every day and in every phase, subtasks included |
| [AC-4](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/test/acceptance/mobile-search/match_test.go#L65) | Status notes and deleted tasks don't match |
| [AC-5](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt#L329) | The query is trimmed; a blank query shows the hint |
| [AC-6](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt#L358) | Results follow typing and the latest query wins |
| [AC-7](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/test/acceptance/mobile-search/order_test.go#L28) | Open tasks by distance to today (the coming day on a tie), then done by completion |
| [AC-8](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/test/acceptance/mobile-search/order_test.go#L69) | 120 matches: the count, 50 at a time, Show more to the end with no duplicates |
| [AC-9](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/test/acceptance/mobile-search/match_test.go#L106) | No matches says so |
| [AC-10](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/test/acceptance/mobile-search/rows_test.go#L26) | A row shows the highlighted title, day (with year), priority, phase, parent, notes excerpt |
| [AC-11](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/androidTest/java/dev/nacx/dayplan/today/SearchTest.kt#L294) | From the Day view, a result 20 days ago shows that day with its row in view, flashing |
| [AC-12](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/androidTest/java/dev/nacx/dayplan/today/SearchTest.kt#L315) | From the Week view, a result 5 weeks ahead shows that week with the row flashing in its day |
| [AC-13](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt#L600) | A hidden done task or collapsed subtask is revealed without changing settings, until the day changes |
| [AC-14](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt#L547) | Reopening keeps the query with refreshed results |
| [AC-15](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt#L574) | Clearing, or a fresh process, starts empty |
| [AC-16](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/android/app/src/androidTest/java/dev/nacx/dayplan/today/SearchTest.kt#L396) | Tapping the revealed row opens its detail |
| [AC-17](https://github.com/nacx/dayplan/blob/9ac9a2046e0215fe9dcadf02d37bc2110b7cbb3a/test/acceptance/mobile-search/gone_test.go#L23) | A result deleted meanwhile says "Task no longer exists"; a moved one shows on its current day |

Each AC is also covered at the other levels where it applies (Go API, JVM model, device). A real cold start and a fast real-keyboard typing check are manual. Full device run: 245 tests, 3 failures outside search — two calendar tests that pass alone (flaky under load) and `CalendarA11yTest.ac23`, which fails the same way on main before this change (month-slide regression from #92, to be fixed separately).

---
🧑‍💻 Designed and developed with the [Software Factory](https://github.com/nacx/software-factory)
🤖 Generated with [Claude Code](https://claude.com/claude-code)
