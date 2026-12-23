## Reviewer: combined
## Scope checked
The full feature range b35c95cb..170908e2 (59 files), read through `diff.patch` and `git diff` for the core files:
- mac: `filter-rules.ts`, `task-filters.svelte.ts`, `App.svelte`, `TaskList.svelte`, `CalendarGrid.svelte`, `actions.ts`, `tree.ts`, `stores/tasks.svelte.ts`, `FilterStrip.svelte`, `priority.ts`.
- Android: `Filters.kt`, `TodayViewModel.kt`, `TodayRows.kt`, `TodayScreen.kt`, `WeekAgenda.kt`, `FilterSheet.kt`, `TodayUiState.kt`, `MainActivity.kt`.
- Docs: ADRs 0020 and 0047, `docs/design.md`, `docs/architecture.md`, website docs.

I checked the integrity of the acceptance tests with `git log` on `unified-filters.spec.ts`, `FiltersAcceptanceTest.kt`, `FiltersTest.kt` and `filters.json`: none of them changed after 37b0b567, and `filters.json` changed only in the contracts commit before it. I read the revised older e2e tests (`priority-filter`, `priority-marker`, `list-inline-add`): each revision follows from the spec's replacement of priority-filter AC-12/AC-16 and from multi-select. I grepped for leftovers (`PriorityFilter`, `prioGrace`, `inherited`) and for every add route (`store.add`, `AddTaskRequest`). I read `checks.md`, `design.md` (the overview and the contracts, after the AC table) and `settled.md`. I left the look and interaction of FilterStrip, StatusCounter and FilterSheet to the UX and UI specialists.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `FilterStrip.svelte` → `filters.toggleStatus`; `TaskList.svelte` `prioHit` = `filters.shows`; `filter-rules.ts` `statusMatches` |
| AC-2 | met | `task-filters.svelte.ts` `toggleStatus` (delete or add) |
| AC-3 | met | `filter-rules.ts` `statusMatches` (`s === "blocked" && blocked(t)`, `store.blocked` → `isBlocked`); `Filters.kt` `statusMatches` (`blockedByPrerequisite`) |
| AC-4 | met | `filterMatches` / `TaskFilters.matches`: OR within a dimension, AND across |
| AC-5 | met | `tree.ts` `hit = matches(query) && also` |
| AC-6 | met | `CalendarGrid.svelte` `cellsOf` uses `textRows.filter(prioHit)`; `TaskFilters` is owned by App |
| AC-7 | met | `filterCounts` (TS and Kotlin): each dimension applies the other's selection; status counts open tasks, done tasks only under Done |
| AC-8 | met | a done task matches no status but Done (`statusMatches`), so `also` / `hit` drop it |
| AC-25 | met | `tree.ts` / `forDay` `showDone`; `TodayRows.kt` `shownDone = showCompleted \|\| filters.showsDone` |
| AC-9 | met | the priority dimension only; done rows go through `showCompleted` |
| AC-10 | met | mac: `TaskFilters.track` with the baseline, called from `$effect.pre`, and `actions.touch`; Android: `leaveDiff`, `startFilterGrace` (`GRACE_MS`) and the restart in `edit()` |
| AC-11 | met | `TaskList.add`, `CalendarGrid.add` and the add line use `noteAdded` (no priority passed); App's `shownSpan` effect calls `forgetAdded`; Android `add()` puts the id in `added`, and `page`, `showMode`, `pick` and Today forget it |
| AC-12 | met | `TaskList.svelte` Esc with `selected < 0` clears `filter` and `filters`; CalendarGrid does the same |
| AC-13 | met | `FilterStrip` always rendered; digit keys in `App.svelte` |
| AC-14 | met | in memory only (App instance, VM `MutableStateFlow`); show completed still in prefs |
| AC-15 | met | `toggleFilter(Priority)`; `rows()` `hit` |
| AC-16 | met | `toggleFilter(Status)` |
| AC-17 | met | `Header` → `FilterButton` and `FilterSummary`; `FilterSheet` holds Show completed, priority and status |
| AC-18 | met | `clearFilters()` leaves show completed alone; `FilterSheet` has a Clear button |
| AC-19 | met | `DaySection.filtered` → "No matching tasks" in `WeekAgenda.kt` |
| AC-20 | met | the state outlives navigation on both apps; only `added` is forgotten |
| AC-21 | met | mac `tree.ts` (existing context rule); Android `TodayRows.kt` context branch (`.copy(context = true)`, collapsed too), used by both Day and Week |
| AC-22 | met | toggle semantics; digit keys go through `togglePriority` |
| AC-23 | met | mac `empty` snippet when `filters.active`; Android `R.string.no_matching` with `NO_MATCHES` |
| AC-24 | met | mac `TaskList` reveal → `filters.clear()` when the row is hidden; Android `revealOnToday` clears when `!shows(taskId)`; the search reveal clears too (settled) |
| Edge: To do and Blocked counted twice | met | `filterCounts` loops over every status |
| Edge: unblock, link or sync change → grace | met | the diff runs over any change to `matched` (`store.blocked` is reactive; Android uses the view's `blockedByPrerequisite`) |
| Edge: a 0-count option can be selected | met | no guard on toggle |
| Edge: counts are top-level only | met | `dayOrder` / `p.tasksList` / `tops` |

### CONS-1 [minor] ADR 0020's amendment still describes the removed `PriorityFilter` and `prioGrace`
- Where: `docs/adr/0020-calendar-views.md:38-40`
- Rule: checklist §2: docs follow the code. ADR 0047 replaces this arrangement.
- Evidence: the bullet says "`App` also owns a `PriorityFilter` and a second `Grace` (`prioGrace`…)". Both were deleted (`ui/src/lib/priority-filter.svelte.ts` is gone; App now owns `TaskFilters`). Comments in `TaskList.svelte` and `CalendarGrid.svelte` still say Esc "clears both the `/` and the priority filter", which is also stale.
- Fix: amend the bullet to say "`TaskFilters` (ADR 0047)" and refresh the two comments.

### PRAC-1 [minor] Android doesn't forget tasks added while filtered on two navigation routes
- Where: `TodayViewModel.kt` `revealOnToday` (sets `shownDay.value = null` directly) and `onForeground` (same)
- Rule: spec "Adding while filtered": a task stays until you move to another day; AC-11.
- Evidence: `page`, `pick`, `showMode` and the Today path call `forgetAdded()`. These two set `shownDay` without it. Failure: with High on and day D shown, you add "X" (no priority, kept by `added`). You background the app; on return `onForeground` shows today, and `added` still holds X. You go back to D and X still shows, although the spec says it is hidden after you move away and back. The same happens when a reminder tap moves you to today.
- Fix: call `forgetAdded()` where these two routes change `shownDay`, or forget in one place: in `leaveDiff` when the scope's day or week part changes.

### PRAC-2 [minor] The match-diff baseline is maintained while no filter is active
- Where: `TodayViewModel.kt` `leaveDiff`; `task-filters.svelte.ts` `track`
- Rule: practices: simplification and needless work.
- Evidence: while no filter is active, `matched == present`, so every add or delete makes `base != r.matched`. `filterState.update` then misses the memo (its key includes `fs`) and every Android state change builds twice. The baseline is never read while inactive: turning a filter on changes the scope (`filters.key`), which re-seeds. On mac the same write re-runs the `rows` derivation, which is cheap.
- Fix: when `!filters.active`, skip the baseline update (the scope's empty key already forces a re-seed on the first toggle).

### PRAC-3 [minor] A subtask added from the Android detail page while filtered is not kept
- Where: `DetailModel.kt:335` (AddTaskRequest for a subtask)
- Rule: spec "Adding while filtered" (any task added while filtered stays visible); parity with mac, where `TaskList.add(…, parent)` calls `noteAdded`.
- Evidence: only `TodayViewModel.add` puts the id in `added`. A new To do subtask under a parent that is shown only as context (for example, with Blocked active) is hidden when you go back to the list. The spec's AC-11 covers top-level adds only, so this is an edge case.
- Fix: route the detail's sub-add id into the filter state's `added`, or record it as accepted.

### TEST-1 [minor] The CalendarViewsTest#ac3 device failure is not shown to come from main
- Where: `checks.md` (android-test-device, exit 2)
- Rule: approver checks gate; project memory "fix flakes at their cause".
- Evidence: the other device failures are accounted for. AccessTest and AccessDetailsTest pass on a fresh install. CalendarA11yTest#ac23 fails on main too (2/2). ac3 "passes alone", but nobody ran it on main under load. It covers the Day→Week switch and scroll, where this feature adds a re-seed write per scope change (PRAC-2). Reading the code, the extra build emits an equal `Ready` (data-class equality, so StateFlow drops it), so a cause in this feature is unlikely.
- Fix: confirm against main under the full suite, and fix the flake at its cause in a separate PR if it is pre-existing.

No blocking or major findings in spec, architecture, consistency, correctness or tests:
- **Architecture:** ADR 0047 records the Kotlin twin of the rule, and both twins read `test/fixtures/filters.json`. The leave diff matches the design: `$effect.pre` on mac, `onEach` before `stateIn` on Android.
- **Consistency:** `StatusCheck` is extracted from `StatusMenu`, and the old `priorityCounts` and `PriorityFilter` are removed with no callers left.
- **Tests:** every AC has an acceptance test on each platform it names (e2e, JVM and device), the acceptance tests were not weakened, and the old e2e revisions follow from the spec.
- **In passing, for the UI specialist:** FilterSheet chips have a 40 dp minimum height, and `filtersOpen` uses `remember`, not `rememberSaveable`, so the sheet closes on rotation.

## Learnings candidates
- A "forget on navigation" rule needs one choke point. Android sets `shownDay` from about six routes, and two of them missed `forgetAdded`. Derive it from the scope change (as mac does with `shownSpan`) rather than calling it from each route.
- Leave-diff baselines don't need maintaining while the filter is off when the selection is part of the scope key. Skip the write, or every change builds twice on Android.
