# Plan: Search in the mobile app
Branch: mobile-search · Worktree: /Users/nacx/src/git-worktrees/dayplan-mobile-search · Mode: lean

Commands used below:
- **Go green:** `make lint && make test && make check` (check = gen + license + format, clean tree).
- **Android JVM:** `make android-test` (the bridge's Go tests, Android unit tests, APK checks).
- **Android device:** `make android-test-device` on the running emulator. It rebuilds the AAR; any
  direct `./gradlew connected…` needs `make android-aar` first after a Go change.
- Commit by explicit pathspec only (the test writer shares the worktree), never `git add -A`.

## Slice 0 — Contracts
- ACs: none (contracts only)
- Goal: every contract from design.md → Interfaces & contracts and API design compiles, with no behaviour.
- Files:
  - modify `api/dayplan/v1/planner.proto`: the `SearchTasks` RPC, `SearchTasksRequest`, `TaskMatch` and `SearchTasksResponse`, exactly as designed. Change the service doc line `:40` to "SearchLinkCandidates and SearchTasks carry no series."
  - run `make gen`: regenerates `api/gen`, `ui/src/gen` and `android/app/gen`.
  - modify `internal/core/core.go`: `Planner.SearchTasks`, `SearchQuery`, `SearchHit`, `SearchPage`, `DefaultSearchPage`, `MaxSearchPage`, `ExcerptRunes`.
  - create `internal/core/search.go`: `Service.SearchTasks(_ context.Context, _ SearchQuery)` returns `SearchPage{}, errors.New("not implemented")`.
  - modify `internal/adapter/connectapi/server.go`: `Server.SearchTasks` returns `connect.CodeUnimplemented`.
  - create Kotlin stubs in `android/app/src/main/java/dev/nacx/dayplan/today/`:
    - `SearchModel.kt`: `SearchState`, plus a `SearchModel` whose state stays `Hint` and whose functions are no-ops.
    - `SearchResults.kt`: `ResultUi`; `highlight` returns `emptyList()`; `resultRows` returns `emptyList()`.
    - `SearchOverlay.kt`: `SearchTags` test tags only (`OPEN`, `FIELD`, `CLEAR`, `CLOSE`, `COUNT`, `HINT`, `NO_MATCH`, `RESULT`, `MORE`).
  - create `android/…/core/LastSearch.kt` (process-scoped holder, `var query = ""`), held by `DayplanApp`.
  - modify `android/…/today/TodayViewModel.kt`:
    - add `val search: SearchModel`;
    - add `RevealOutcome` and `suspend fun revealOn(taskId: String): RevealOutcome = RevealOutcome.Gone` (stub);
    - change the signature to `revealIndex(taskId, day: LocalDate? = null)`, with unchanged behaviour for null.
  - modify `android/…/today/TodayRows.kt`: add the `rows(…, reveal: String? = null)` parameter (ignored for now).
  - modify `android/…/today/Labels.kt`: add the `dayLabel(…, withYear: Boolean = false)` parameter (ignored for now).
  - create `docs/adr/0046-task-search.md` (Proposed → Accepted with the feature). Its content is listed in design.md → Proposed ADRs: it amends 0011 and refines 0039. Add "amended by [0046](…)" to 0011's status line.
  - create `test/acceptance/mobile-search/README.md` (every AC: ID, name, G/W/T, where tested) and `doc.go`.
- Done when: **Go green** and **Android JVM** pass; `make breaking` is clean.
- Depends on: —

## Slice E1 — Extract containsFold and SearchField
- ACs: none (refactor, no behaviour change)
- Goal: the two shared pieces the design marks **Extract**, with their existing callers migrated.
- Files:
  - `internal/core/search.go`: `containsFold(s, lq string) bool`.
  - `internal/core/planner.go:965`: `SearchLinkCandidates` uses `containsFold`.
  - create `android/…/ui/SearchField.kt`: the `BasicTextField` and decoration now private in `LinkPicker` (`LinksCard.kt:207-229`): single line, `ImeAction.Search`, faint placeholder, background-colour decoration with a 10 dp radius. Parameters: value, onValueChange, placeholder, focusRequester, optional leading and trailing slots, modifier.
  - `today/LinksCard.kt`: `LinkPicker` uses `SearchField`.
- Existing call sites migrated: `SearchLinkCandidates`; `LinkPicker`.
- Unit tests to add: `containsFold` table (case, Unicode "É"/"é", empty).
- Done when: **Go green**, **Android JVM**, and the existing link tests stay green unchanged: `links_test.go` search cases, `test/acceptance/dependencies/search_test.go`, `android-details` link tests, and `DetailsTest.ac11_addAndRemoveLinks` in the next device run.
- Depends on: 0

## Slice 1 — Core SearchTasks
- ACs: AC-3, AC-4, AC-5 (core: trim; a blank query matches nothing), AC-7, AC-8 (API paging + total), AC-9 (API: zero matches), AC-10 (data: parent_title, notes_excerpt, notes blanked), AC-17 (API part: a deleted task no longer matches)
- Goal: `Service.SearchTasks` and `Server.SearchTasks` as designed.
  - The scan runs under `mu` over `s.tasks`, matching `containsFold` on title or notes.
  - `searchOrder` puts open tasks first, by distance to the core's today (the future first on a tie), then in day-view order (top rank, top id, subtask flag, own rank, id). Done tasks follow, newest `CompletedAt` first, then id.
  - Paging uses an offset `searchToken` bound to the query's fnv-64a hash, with the bounds checks from design API-5.
  - `excerpt` keeps 30 runes of context, replaces line breaks and tabs one for one, caps at 120 runes or the match plus 60, and adds "…" where it cuts.
  - The `maxQueryLen` rune check is reused.
  - The adapter adds `matchesToProto` and range-checks `Total`.
- Files: `internal/core/search.go`, `internal/core/search_test.go`, `internal/adapter/connectapi/server.go`, `convert.go`, `bench_test.go`.
- Reuse: `containsFold`; `maxQueryLen`; `toConnectError`; the base64url token conventions of `page.go`; the order rules of `children`/`sortTasks`.
- Unit tests to add (table-driven, `search_test.go`):
  - matching: title, notes, case, Unicode, status note excluded, deleted excluded;
  - order, including the tie and the subtask-under-parent cases;
  - paging: sizes 0, 1 and >200, a foreign token, a malformed token, a negative or huge offset, an offset past the end;
  - excerpt: start, middle, end, a long match, a notes-only match vs a title match;
  - invalid input: a query over the rune limit, a negative limit.
- Benchmarks: `BenchmarkSearchTasks` (10k tasks, 500-byte notes; queries that match every title and notes only; budget well under 16 ms) and `BenchmarkSearchTasksRPC` (a 200-match page).
- Acceptance tests to turn green: `test/acceptance/mobile-search` for AC-3, AC-4, AC-5 (API), AC-7, AC-8 (API), AC-9 (API), AC-10 (data), AC-17 (API).
- Done when: **Go green**, plus `make bench` within budget (report the numbers).
- Depends on: E1

## Slice 2 — Android search model and result presentation
- ACs: AC-5 (Hint), AC-6, AC-8 (model: Show more appends, de-duplicates, `more` flag), AC-9 (NoMatch), AC-10 (rows: day text with year, phase, parent, excerpt, highlight ranges, done), AC-14 (reopen → refresh), AC-15 (clear → Hint)
- Goal:
  - `SearchModel`: a query `MutableStateFlow` seeded from `LastSearch`, mapped with `flatMapLatest` to `searchTasks` on the core thread. Page 1 comes first. `showMore` appends the next token's page, guarded by the query, and de-duplicates by id. `refresh()` re-runs the current query; a foreign-token INVALID_ARGUMENT restarts it at page 1. `LastSearch` is updated on each query change.
  - `resultRows`, `highlight`, and `dayLabel(withYear)`.
  - `TodayViewModel.search` is wired.
- Files: `today/SearchModel.kt`, `today/SearchResults.kt`, `today/Labels.kt`, `today/TodayViewModel.kt`, `core/LastSearch.kt`, `DayplanApp.kt`. Tests: `test/…/today/SearchModelTest.kt`, `SearchResultsTest.kt`, `LabelsTest.kt` additions.
- Reuse: `CoreHolder`/`CoreState.Ready.planner`; the `flatMapLatest` pattern (`TodayViewModel.kt:196-202`); `FakeTransport`/`TaskCore` (`DetailsAcceptanceTest.kt:156-245`) for fakes; `dayLabel`.
- Unit tests to add:
  - latest wins, with delayed fake answers for "r", "re", "ren" and "rent";
  - paging append and de-dup;
  - a foreign-token restart;
  - Hint for a blank query, NoMatch;
  - `refresh` after a data change;
  - `LastSearch` seeding;
  - `highlight` with several occurrences, case and empty input;
  - `resultRows` facts;
  - `dayLabel` with a year;
  - no core call on the main thread (recording `PlannerService`, conventions).
- Acceptance tests to turn green: the JVM `SearchAcceptanceTest` for AC-5, 6, 8, 9, 10 (rows), 14 and 15 (clear).
- Done when: **Android JVM** and **Go green** pass.
- Depends on: 1

## Slice 3 — Search overlay and the entry-bar magnifier (option B)
- ACs: AC-1, AC-2, AC-8 (UI: "120 results", Show more row), AC-9 (UI), AC-10 (row facts on screen), AC-15 (restart empty)
- Goal: the visual design option B, as recorded in design.md → Visual design.
  - `Glyphs.Search`.
  - `EntryBar(onSearch)` gets a 48 dp magnifier at the start ("Search tasks").
  - `SearchOverlay` is drawn in `TodayScreen`'s root `Box` over the list:
    - a top strip with the count and a close ✕;
    - the results card, with a "Done" label and a "Show more" row;
    - `SearchField` docked at the bottom with `imePadding`, focused on open, with a clear ✕ and IME Search;
    - `BackHandler`; focus cleared on `ON_PAUSE`.
  - `ResultRow` merges its semantics into one TalkBack item: title, day, phase, priority, parent, excerpt.
  - The `search_*` strings and the `<plurals name="search_results">` go in `strings.xml`.
  - `statusName` becomes `internal`.
- Files: `today/Glyphs.kt`, `today/EntryBar.kt`, `today/TodayScreen.kt`, `today/SearchOverlay.kt`, `res/values/strings.xml`. Tests: `androidTest/…/today/SearchTest.kt`, `SearchSupport.kt`, `SearchA11yTest.kt`.
- Reuse: `SearchField`, `PriorityDot`, `StatusCheck`, `statusName`, `DetailOverlay`'s overlay and inset pattern, and the `more_tasks` plural pattern for "Show more".
- Unit tests to add: none beyond slice 2 (UI is covered on device).
- Acceptance tests to turn green: the instrumented `SearchTest` for AC-1, AC-2, AC-8 (UI), AC-9 (UI), AC-10 (UI) and AC-15 (restart).
- Done when: **Android JVM**, **Android device** (search tests, plus the full suite once at the end of the slice), and **Go green** all pass.
- Depends on: 2

## Slice 4 — Reveal on the task's day (day and week)
- ACs: AC-11, AC-12, AC-13, AC-16, AC-17 (UI: Gone message, moved task)
- Goal:
  - `revealOn(taskId)`:
    - Read the first `watchTask` message, then cancel. If it is deleted, return `Gone`: the overlay stays open, shows "Task no longer exists" and calls `search.refresh()`.
    - Otherwise `pick(task.day)` in the current mode, set `revealed = taskId` (plus the parent id for a subtask), wait for a Ready view containing that day, and return `Shown(revealIndex(taskId, day))`.
    - `revealed` clears when the shown day (Day) or week start (Week) changes.
  - `rows(…, reveal)` shows the revealed row (and its parent) past `showCompleted`. Under a collapsed parent it draws only the revealed subtask, keeps the parent's collapsed look, and bypasses `RowCache` for both rows.
  - `revealIndex(taskId, day)` finds the row in the Day list, or in the matching Week section.
  - `WeekAgenda` flashes in the section of the revealed day (`WeekAgenda.kt:280`).
  - Choosing a result closes the overlay, then the existing `reveal` and flash run (`TodayScreen.kt:336-375`).
  - `revealOnToday` (notifications) is unchanged.
- Files: `today/TodayViewModel.kt`, `today/TodayRows.kt`, `today/WeekAgenda.kt`, `today/TodayScreen.kt`, `today/SearchOverlay.kt`, `shell/MainActivity.kt` (only if the reveal wiring has to move). Tests: `TodayRowsTest.kt` (reveal, warm-cache both directions), `TodayViewModelTest.kt` (`revealOn` Gone, moved, clearing), and the instrumented `SearchTest` reveal cases.
- Reuse: the `keep` path in `rows()`, `pick()`, the `revealOnToday` wait pattern (`:554-563`), the flash animation, and `WatchTask`.
- Acceptance tests to turn green: the instrumented `SearchTest` for AC-11, 12, 13, 16 and 17; the JVM parts of AC-13 and AC-17.
- Done when: **Android JVM**, **Android device** (the full suite, including `RevealTest` and the notification reveal unchanged), and **Go green** all pass.
- Depends on: 3

## Slice 5 — User docs
- ACs: none (documentation)
- Goal: `website/docs/android/search.md`, which covers opening search, what it matches, the order, Show more, jumping to a task, and hidden rows. Link it from the Android overview and the sidebar, following the existing Android pages. Mention in `docs/architecture.md` where the Android search lives (one line beside the day views).
- Files: `website/docs/android/search.md`, `website/docs/android/overview.md`, sidebar config, `docs/architecture.md`.
- Done when: **Go green**, plus the docs site's own build target if the Makefile has one.
- Depends on: 4

## Human step
- Install on the phone (`make android-install`) and try search with real data: thumb reach, keyboard, the jump and flash. The agent also drives the emulator through instrumented tests, but the final feel check is the user's.

## Expected-failing tracker
| AC | Turned green in slice |
|----|----------------------|
| AC-1 open from day/week | 3 ✓ |
| AC-2 close unchanged | 3 ✓ |
| AC-3 title/notes, case, all days | 1 ✓ |
| AC-4 status note / deleted excluded | 1 ✓ |
| AC-5 trim, blank → hint | 1 (API), 2 (Hint) ✓ |
| AC-6 live, latest wins | 2 ✓ |
| AC-7 order | 1 ✓ |
| AC-8 paging + count | 1 (API), 2 (model), 3 (UI) ✓ |
| AC-9 no matches | 1 (API), 2 (model), 3 (UI) ✓ |
| AC-10 row content | 1 (data), 2 (rows), 3 (UI) ✓ |
| AC-11 choose from day view | 4 ✓ |
| AC-12 choose from week view | 4 ✓ |
| AC-13 reveal hidden row | 4 ✓ |
| AC-14 reopen keeps query, refreshed | 2 ✓ |
| AC-15 clear / restart empty | 2 (clear), 3 (restart) ✓ |
| AC-16 revealed row opens details | 4 ✓ |
| AC-17 gone / moved | 1 (API: deleted no longer matches), 4 (UI) ✓ |
