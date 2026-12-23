<!--
  Copyright 2026 Ignasi Barrera

  Licensed under the Apache License, Version 2.0 (the "License");
  you may not use this file except in compliance with the License.
  You may obtain a copy of the License at

      http://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
-->

# Unified task filters (priority + status): acceptance criteria

Every acceptance criterion of the unified-filters feature and where it is tested: multi-select
priority and status filters (Done included) on mac and Android, with per-option counts and a grace
for rows that stop matching. The feature has no API change, so nothing is tested at the API level
here.
- **mac** criteria are tested end to end in `test/e2e/unified-filters.spec.ts`, each test with a
  `// AC-n:` comment. The e2e clock is fixed at Tuesday 2026-12-01.
- **Android** criteria are tested in JVM acceptance tests (`FiltersAcceptanceTest.kt`, fake
  transports) and instrumented tests (`FiltersTest.kt`).
- The shared rule cases live in `test/fixtures/filters.json`, read by both apps' unit tests.

| AC | Name | Given / When / Then | Tested in |
|----|------|---------------------|-----------|
| AC-1 | mac: status filter shows only that status | Given a day with tasks in To do, In progress, Needs follow-up and Blocked, When the user clicks the Needs follow-up option, Then the day list shows only the Needs follow-up tasks and that option is highlighted. | e2e: `test/e2e/unified-filters.spec.ts` |
| AC-2 | mac: status filter clears | Given the Needs follow-up filter is active, When the user chooses it again (single-select) or deselects it (multi-select), Then every task shows again. | e2e: `test/e2e/unified-filters.spec.ts` |
| AC-3 | Blocked includes link-blocked tasks | Given task A (To do) is blocked by unfinished task B, and task C has status Blocked, When the Blocked filter is active, Then A and C show and B doesn't (unless B is itself blocked), on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-4 | Priority and status combine | Given tasks covering high and low priority in both To do and Needs follow-up, When the high and Needs follow-up filters are both active, Then only high-priority Needs follow-up tasks show, on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-5 | mac: status combines with `/` | Given the Blocked filter is active, When the user types a `/` query, Then only Blocked tasks whose title or notes match the query show. | e2e: `test/e2e/unified-filters.spec.ts` |
| AC-6 | mac: status filter applies in week and month | Given the In progress filter is active, When the user switches to week and then to month, Then every cell shows only In progress tasks (including the rows behind "+N more"), and the filter is still active when they switch back to the day list. | e2e: `test/e2e/unified-filters.spec.ts` |
| AC-7 | Counts per option | Given a view with 2 open Blocked tasks (one high, one low), 1 open high To do task and 1 done high task, When no filter is active, Then the Blocked option shows 2, To do shows 1, and high shows 2. When Blocked is then made active, high shows 1 and low shows 1, and Blocked still shows 2. This holds on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-8 | A status filter without Done hides done rows | Given show completed is on and a done task exists, When a status filter without Done is active (e.g. Blocked), Then the done task is hidden. When the status filter is cleared, Then the done task shows again, dimmed. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-9 | Show completed under a priority filter | Given show completed is on, When the high filter is active, Then done high tasks show (dimmed) and done low tasks don't, on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-10 | Row that stops matching hides after a grace period | Given the Needs follow-up filter is active and a Needs follow-up task is shown, When the user changes its status to In progress, Then the row stays visible with its new status for the platform's completion grace (600 ms on mac, 2 s on Android) and then hides. When the user then undoes, Then it shows again as Needs follow-up. The same holds for a priority change under a priority filter, on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-11 | Adding while filtered does not inherit | Given the high and Blocked filters are active, When the user adds a task, Then it is created as To do with no priority, and it stays visible in the current day or period. When the user moves to another day and back, Then it is hidden. This holds on mac (day list and calendar cells) and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-12 | mac: Esc clears every filter | Given a `/` query, a priority filter and a status filter are active, and no row is selected, When the user presses Esc on the rows, Then all three are cleared and show completed is unchanged. | e2e: `test/e2e/unified-filters.spec.ts` |
| AC-13 | mac: priority filter keeps its speed | Given the mac day list, When the user presses `3` (or clicks the high option), Then the high filter toggles at once with no menu or popover. Each status option is also a single click from the header, with no menu to open first. | e2e: `test/e2e/unified-filters.spec.ts` |
| AC-14 | Filters are not persisted, show completed is | Given a priority and a status filter are active and show completed is on, When the app is restarted, Then no priority or status filter is active and show completed is still on, on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-15 | Android: priority filter | Given the Android day view with high, low and no-priority tasks, When the user selects the high option, Then only high tasks show. When the user selects "none", Then only tasks without a priority show. | Android: `android/app/src/test/.../today/FiltersAcceptanceTest.kt` (JVM) and `android/app/src/androidTest/.../today/FiltersTest.kt` (device) |
| AC-16 | Android: status filter | Given the Android day view with To do, Waiting for review and Blocked tasks, When the user selects Waiting for review, Then only Waiting for review tasks show. | Android: `android/app/src/test/.../today/FiltersAcceptanceTest.kt` (JVM) and `android/app/src/androidTest/.../today/FiltersTest.kt` (device) |
| AC-17 | Android: filters are consolidated and visible | Given the Android day or week view, When the user opens the filters, Then show completed, priority and status are all in that one place. When any priority or status filter is active, Then the day and week views show an indicator without opening anything. | Android: `android/app/src/test/.../today/FiltersAcceptanceTest.kt` (JVM) and `android/app/src/androidTest/.../today/FiltersTest.kt` (device) |
| AC-18 | Android: one action clears filters | Given a priority and a status filter are active on Android, When the user uses the clear action, Then neither is active and show completed is unchanged. | Android: `android/app/src/test/.../today/FiltersAcceptanceTest.kt` (JVM) and `android/app/src/androidTest/.../today/FiltersTest.kt` (device) |
| AC-19 | Android: week agenda filters each day | Given the high filter is active, When the user switches to the week agenda, Then every day section shows only high tasks, and a day with none shows "No matching tasks". | Android: `android/app/src/test/.../today/FiltersAcceptanceTest.kt` (JVM) and `android/app/src/androidTest/.../today/FiltersTest.kt` (device) |
| AC-20 | Filters persist across navigation | Given a status filter is active, When the user moves to another day or week (on mac, also to another view), Then the same filter is still active and applied. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-21 | Subtasks under a non-matching parent | Given a To do parent with a Blocked subtask and a To do subtask, When the Blocked filter is active, Then the parent shows as a context row with only the Blocked subtask under it, on mac (day list) and on Android (day list and week agenda). | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-22 | Same selection mode for both dimensions | Given multi-select, When the user selects two options of the same dimension in turn (two priorities, or two statuses), Then both are selected and tasks matching either show. When the user chooses one of them again, Then only the other stays selected. The rule is the same for both dimensions and on both apps, and on mac the digit keys follow it. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-23 | Empty result | Given no task matches the active filters, Then the mac day list shows "No matches." and the Android day list shows "No matching tasks". | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-24 | Opening a task from a reminder clears hiding filters | Given a status filter that hides task T is active, When the user opens T from its reminder notification, Then the filters are cleared and T shows, on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
| AC-25 | Done status filter | Given show completed is off, a done task D and an open Blocked task B, When the user selects Done, Then only done tasks show, D included, dimmed. When the user then also selects Blocked, Then D and B both show. The Done option's count is the number of completed tasks. This holds on mac and on Android. | e2e: `test/e2e/unified-filters.spec.ts`; Android: `FiltersAcceptanceTest.kt` / `FiltersTest.kt` |
