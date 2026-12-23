## Reviewer: combined
## Scope checked
Full feature range 057fcc88..66ec5d6 (round 1). I traced each AC from the code first (spec pass before design.md):
- Go: `internal/core/search.go`, the `core.go` contracts, `connectapi/server.go` and `convert.go`, and the `ShownOn`/`InRange`/`dayView` ordering in the core and domain.
- Kotlin: `SearchModel.kt`, `SearchResults.kt`, `SearchOverlay.kt`, `ui/SearchField.kt`, `LastSearch.kt`, and the diffs of `TodayViewModel.kt` (`revealOn`, `revealIndex`, `revealed` clearing), `TodayRows.kt` (`rows(reveal)`), `TodayScreen.kt` (the `chosen` effect, `clearAndSetSemantics`), `WeekAgenda.kt`, `EntryBar.kt` and `Labels.kt`.
- Then `design.md`, `settled.md`, `implementation-notes.md`, the conventions' "Do NOT imitate" table and `checks.md` (all green; the full device suite was still running).
- Tests: the AC → test mapping across Go acceptance, core unit, JVM `SearchAcceptanceTest`/`SearchModelTest` and device `SearchTest`. I ran `git diff 0a4453a..66ec5d6` to check acceptance-test integrity: only setup and helper fixes after the tests were written, and no assertion was loosened (AC-12's section check became an `IndexForKey(weekRowKey(day,id))` check, which is equivalent).
- Duplication: grepped the codebase for `setStatusNote`, `inTag`, `texts`, `highlight` and `containsFold`, and for the text-field state pattern (`BasicTextField` callers).

Security, API and UX are left to the specialists running this round.

## Findings
| AC | verdict | evidence |
|---|---|---|
| AC-1 | met | `EntryBar.kt:86-91` magnifier is in the bar of both Day and Week (`TodayScreen.kt` EntryBar `onSearch`); `SearchOverlay.kt` `LaunchedEffect(Unit)` requests focus and shows the keyboard; a blank query gives `SearchState.Hint` |
| AC-2 | met | The overlay is drawn over the list inside the same `Box` (`TodayScreen.kt` `if (search != null && searchOpen)`), so the list and its `listState` stay composed; `BackHandler(onBack = onClose)`; touches are blocked by `clickable(enabled=false)` |
| AC-3 | met | `search.go:80-85` scans all live `s.tasks` with `containsFold` on title or notes, with no day or phase filter |
| AC-4 | met | Only title and notes are matched (`search.go:82`); `s.tasks` holds live tasks only (deleted ones are in `s.deleted`, `planner.go:54-59`) |
| AC-5 | met | Trimmed in both places: `search.go:63` and `SearchModel` `map { it.trim() }`; blank gives `SearchPage{}` / `Hint` |
| AC-6 | met (test weak, TEST-1) | `SearchModel` `combine(...).flatMapLatest { pages(q) }` cancels the older query's work |
| AC-7 | met | `compareSearch` (`search.go:140-158`): open before done; distance, then the later day; then `(topRank, topID, sub, rank, id)`; done by `CompletedAt` descending |
| AC-8 | met | Offset token (`search.go:103-105`); `SearchModel.pages` adds pages on `more`, de-duplicates by id; count uses `pluralStringResource(search_results)` |
| AC-9 | met | `SearchModel.state()` gives `NoMatch`; `R.string.search_no_match` |
| AC-10 | met | `resultRows` + `highlight`, `dayLabel(withYear=true)`, `parent_title`, `notes_excerpt` only when the title doesn't match (`search.go:101-103`), `alpha(DONE_ALPHA)` (phase-text nuance: CONS-3) |
| AC-11 | met | `revealOn`: WatchTask → `pick(day)` → waits for `revealIndex(taskId, day)`; `TodayScreen` `chosen` effect scrolls, then sets `flashing` |
| AC-12 | met | Week: `shows()` checks the week holds `day`, `revealIndex` uses the section of `day`, `WeekAgenda` uses `flashDay` |
| AC-13 | met (as settled) | `TodayRows.kt` `rows(reveal)`: `touched`/`holds` bypass the showCompleted filter and the cache; parent drawn expanded only for that render (settled [build]); the `init` collector clears `revealed` when the day or week changes |
| AC-14 | met | `LastSearch` holds the query; the overlay's `LaunchedEffect(Unit) { ui.refresh() }` runs it again |
| AC-15 | met | `setQuery("")` gives `Hint`; `LastSearch` is in-process only (restart check settled [build]) |
| AC-16 | met | The revealed row is an ordinary `TaskRow`, so a tap opens the detail as usual |
| AC-17 | met | `revealOn` returns `Gone` on `view.deleted`, then the overlay shows `GoneNotice` and calls `ui.refresh()`; a moved task's day comes from WatchTask's current `task.day` |
| Edge: title+notes match | met | no excerpt when the title matches (`search.go:101`) |
| Edge: long text | met | `maxLines = 1` with ellipsis; the excerpt is one line (whitespace becomes spaces) |
| Edge: recurring | met | each occurrence is a task in `s.tasks` |

No scope creep found. The implementation-notes deviations are minor or settled.

### CONS-1 [blocking] Feature-local copy of a generic acceptance helper (`setStatusNote`)
- Where: `test/acceptance/mobile-search/helpers_test.go:157-164`
- Rule: `conventions.md`, "Do NOT imitate": "Feature-local copies of generic helpers → `harness` helpers". Also conventions line 131: a new generic helper goes at the end of `test/acceptance/harness/helpers.go`.
- Evidence: `setStatusNote(t, c, id, note)` is a plain `SetStatusNote` wrapper. `test/acceptance/blocker-reason/helpers_test.go:97` already has its own `setStatusNote`, so this is the second feature-local copy. The other helpers in the file are feature-specific (`search`, `searchAll`, `wantTitles`) or thin wrappers over `harness.Add`/`harness.AddSub`, which is fine.
- Fix: Append `harness.SetStatusNote(t, c, client, id, note)` to the end of `test/acceptance/harness/helpers.go` and call it from mobile-search. Migrating blocker-reason's copy is optional ("when the file is touched").

### TEST-1 [major] The AC-6 test doesn't reliably exercise "an older query's answer never replaces a newer one"
- Where: `android/app/src/test/java/dev/nacx/dayplan/today/SearchAcceptanceTest.kt:346-385` (`ac6_liveResultsLatestQueryWins`)
- Rule: `checklist-reviewer.md` §3.2 (would the test fail if the behaviour broke?); learning "order races with deferreds… check the test fails with the fix disabled".
- Evidence: The test sets "r", "re", "ren" and "rent" in one `onMain` block. `SearchModel` reads `queryFlow` (a `StateFlow`) from a collector on `Dispatchers.IO`, and a `StateFlow` conflates: whether "r", "re" or "ren" ever reach the fake core depends on thread timing. Nothing asserts that the held queries were requested (`core.searches` is not checked for them), and `awaitAnswered(before + 1)` passes when only "rent" was sent. Replace `flatMapLatest` with `flatMapMerge`: any run where conflation drops the prefixes still passes, so the race AC-6 exists for is checked only by chance.
- Fix: Make the stale requests deterministic. Set each prefix and wait until `core.searches` contains it (held by its latch) before setting the next, then set "rent". Assert that "r", "re" and "ren" were requested, release them after "rent" has shown, and keep the existing no-stale-state assertions. Check that the test fails with `flatMapLatest` swapped for `flatMapMerge`.

### CONS-2 [minor] The search field's text comes from a collected `StateFlow`, unlike every other text field in the app
- Where: `SearchOverlay.kt` (`val query by ui.query.collectAsStateWithLifecycle()` → `QueryField(query, ui.setQuery, …)`)
- Rule: codebase pattern: `EntryBar`, `LinkPicker`, `TaskDetail` title and notes, and `SubtasksCard` all keep the field text in local Compose state (`TaskDetail.kt:245-262`, `LinksCard.kt` `var query`). Compose's TextField state guidance warns against async (Flow-collected) field values: a recomposition that sees the stale value resets the field (a lost character or a cursor jump).
- Evidence: `setQuery` updates `queryFlow` synchronously on main, and the collected value is delivered on the next dispatch. Under normal frame timing the collector resumes before recomposition, so I could not show a concrete loss. The device AC-6 test uses `performTextInput`, not a real IME. Confirm by typing fast with a real IME (with composition, e.g. Gboard suggestions) on the AVD.
- Fix: Keep a `var text by rememberSaveable { mutableStateOf(ui.query.value) }` in the overlay, set it and call `ui.setQuery` in `onValueChange` (as the link picker does).

### CONS-3 [minor] The result row's phase text differs from the day view's tag
- Where: `SearchOverlay.kt` `ResultRow` meta: `status.takeIf { … }` uses `statusName` ("Waiting for feedback", "Needs follow-up")
- Rule: spec Result row: "its priority and phase, the same way the day view shows them"; the day view uses `tagOf` with the coloured `Tag` pill ("Feedback", "Follow-up"), `TodayScreen.kt:1137-1140`.
- Evidence: `StatusCheck` and `PriorityDot` are shared, so the glyphs match. Only the meta text uses the long accessibility names. Design option B (user-chosen) only says "the phase when it isn't To do", so this is minor.
- Fix: Use `tagOf(status)` for the visible text (make it `internal`), and keep `statusName` for the TalkBack description.

### CONS-4 [minor] Third private copy of `inTag`
- Where: `android/app/src/androidTest/java/dev/nacx/dayplan/today/SearchSupport.kt:49`; also in `EditingSupport.kt:52` and `GesturesSupport.kt:51`
- Fix: When next touched, move one `internal fun inTag` into the `today` test support (e.g. `TodaySupport.kt`).

### PRAC-1 [minor] A failed first page leaves the previous query's results under the new query
- Where: `SearchModel.pages`: `var page = fetch(planner, q, "") ?: return@flow`
- Evidence: If the first SearchTasks call for a new query fails (non-INVALID_ARGUMENT, logged), nothing is emitted. The list keeps showing the older query's `Results` while the field shows the new query, against "a result list always belongs to the current query". This only happens on a core failure, which is rare locally.
- Fix: When page 1 fails, emit a state for the new query (e.g. `NoMatch(q)` or an error state).

### PRAC-2 [minor] A row the view can't show makes the user wait about 5 s and then closes silently
- Where: `TodayViewModel.revealOn` (`withTimeoutOrNull(REVEAL_WAIT_MS)` waiting for `revealIndex != null`)
- Evidence: A task beyond the day view's `MaxDayViewTasks` cap (the view's `omitted`) is never in `rows`. The tap leaves the overlay open for about 5 s with no feedback, then returns `Shown(null)`; the overlay closes on the day without a flash. This only happens on very full days.
- Fix: Defer, or return as soon as the landed view is shown (`shows(s, day)`) and let the index be null.

### TEST-2 [minor] `aFailedCallKeepsTheShownResults` checks state after a fixed `Thread.sleep(200)`
- Where: `android/app/src/test/java/dev/nacx/dayplan/today/SearchModelTest.kt:109`
- Evidence: The test passes even if `refresh()` hasn't run yet, so on a slow runner it can pass without checking anything.
- Fix: Wait for the fake transport to record the second request, then assert.

ARCH: no findings. Search is in the core (headless) and the adapter maps it with a range-checked int32 (no `nolint`). The Android files sit in `today/` beside `DetailModel`/`DetailOverlay`. `LastSearch` is process-scoped in `core/`; `SearchField` is in `ui/` and imports nothing feature-specific. Core calls run on `calls` (no main-thread connect-kotlin). The `chosen` effect clears its key in `finally` (learning followed). ADR 0046 is added and ADR 0011's status line is amended.

## Learnings candidates
- A "latest query wins" test that sets several values on a `StateFlow` in one block may never send the intermediate values (conflation): it must wait for each stale request to reach the fake before the next, and assert that they were sent.
- `setStatusNote` is now copied in two feature folders. Promote it to the harness, and add it to the "Feature-local copies of generic helpers" row of the "Do NOT imitate" table.
