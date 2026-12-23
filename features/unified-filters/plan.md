# Plan: Unified task filters (priority + status) on mac and Android
Branch: unified-filters · Worktree: /Users/nacx/src/git-worktrees/dayplan-unified-filters · Target: main · Mode: lean

**Green**, for every slice, means:
- mac: `make lint`, `make test-unit`, `make check` (clean tree), and the e2e specs the slice touches
  (`make test-e2e E2E_ARGS='<specs>'`), with a full `make test-e2e` in the last mac slice;
- Android: `make android-check` (unit tests + APK checks), plus `make android-test-device` where
  noted (detached, with a stall watchdog and an ETA reported, per the learnings).

Run `make ui-build` once in the fresh worktree.

## Slice 0 — Contracts
- ACs: (none; contracts only)
- Goal: the design's types and signatures compile, so the test writer can write acceptance and e2e
  tests against them. No behavior.
- Files:
  - create `ui/src/lib/filter-rules.ts`: the `Blocked`, `FilterSel` and `FilterCounts` types, and
    `statusMatches` / `filterMatches` / `filterCounts` stubs that throw "not implemented". Its header
    comment states its role.
  - create `ui/src/lib/task-filters.svelte.ts`: the `TaskFilters` class with every member from the
    design (stubs), and `OnHide`.
  - create `test/fixtures/filters.json` with `{ "cases": [] }` and its schema in a header `"//"` key.
    The test writer fills it.
  - create `android/.../today/Filters.kt`: `TaskFilters` (data class, real `active`/`count`, stub
    `toggle`), `FilterCounts`, and the `statusMatches` / `matches` / `filterCounts` stubs (`TODO()`).
  - modify `TodayUiState.kt`: `Ready.filters`, `Ready.filterCounts` (default: empty maps),
    `Ready.matched`, `Ready.present`, `Ready.scope`, `RowUi.context = false` and
    `DaySection.filtered = false`, all defaulted.
  - modify `TodayRows.kt`: append `filters`, `filterKeep`, `pending` and `added` (defaulted, ignored)
    after `cache`.
  - modify `TodayViewModel.kt`: `toggleFilter(Priority)`, `toggleFilter(Status)` and
    `clearFilters()` as no-ops.
  - modify `TodayScreen.kt` `TodayTags`: `filterButton`, `filterSheet`, `filterChip(value)`,
    `filterSummary(value)`, `filterClear`, `noMatches`.
  - modify `Glyphs.kt`: add `Glyphs.Filter`, unused for now.
  - create `test/acceptance/unified-filters/README.md` listing AC-1…AC-25 (ID, name,
    Given/When/Then, where tested), per the repo convention.
- Done when: `make lint`, `make test-unit`, `make check` and `make android-check` are green; nothing
  behaves differently.
- Depends on: —

## Slice E1 — Extract StatusCheck
- ACs: (none; refactor)
- Goal: one decorative status check component (box + `StatusGlyph`, `size: "row" | "small"`),
  replacing StatusMenu's copy of TaskRow's check CSS. No behavior or visual change.
- Files: create `ui/src/lib/components/StatusCheck.svelte` (+ `StatusCheck.test.ts`); modify
  `StatusMenu.svelte`, and TaskRow's "change both together" comment so it points at `StatusCheck`.
- Existing call sites migrated: StatusMenu's item checks.
- Done when: `StatusMenu.test.ts`, `TaskRow.test.ts`, `task-statuses.spec.ts` and
  `blocker-reason.spec.ts` are green; `make lint`, `make test-unit` and `make check` pass.
- Depends on: 0

## Slice 1 — mac: filter rule, TaskFilters and multi-select priority
- ACs: AC-22 (mac, priority half), AC-4 (rule), AC-7 (priority counts)
- Goal:
  - implement `filter-rules.ts`;
  - implement `TaskFilters` except `track` and the added set;
  - replace `PriorityFilter` in App, TaskList, CalendarGrid and actions: `prio`/`prioGrace` become
    `filters`, and `prioHit` becomes `filters.shows`;
  - the digit keys call `togglePriority` (multi-select);
  - counts come from `filterCounts` over the inputs the design names (`dayOrder`, the grid's
    period tasks, done included, after `/`);
  - remove `priorityCounts`;
  - `PriorityCounter` takes a set.

  The per-action `cyclePriority` grace stays, routed through `filters`' Grace (removed in slice 3).
  The counter stays in the header for now.
- Files: `filter-rules.ts` (+ `filter-rules.test.ts` reading `test/fixtures/filters.json`),
  `task-filters.svelte.ts` (+ test), delete `priority-filter.svelte.ts` (+ test), `priority.ts`
  (+ test), `PriorityCounter.svelte` (+ test), `App.svelte`, `TaskList.svelte`,
  `CalendarGrid.svelte`, `actions.ts` (+ test).
- Reuse: `Grace` (the old prioGrace instance), `TaskStore.blocked`, `tree.ts` `also`.
- Unit tests to add: the fixture cases (single and multi dimension, Blocked incl. link-blocked, Done,
  counts that exclude their own dimension), and TaskFilters toggles.
- Existing tests to update: `priority-filter.spec.ts:147-164`, `:316-345` and `:475-521`
  (multi-select), and `calendar.ts:97-108` helpers.
- Acceptance tests to turn green: e2e AC-22 (priority).
- Done when: green (`priority-filter`, `priority-marker` and `shortcut-help` e2e specs).
- Depends on: 0

## Slice 2 — mac: filter strip, status filter and Done
- ACs: AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-12, AC-13, AC-21, AC-22, AC-23,
  AC-25
- Goal:
  - `FilterStrip` under the header (PriorityCounter always shown, then `StatusCounter`, then Clear);
  - status toggles;
  - `showDone` through `TaskStore.rows` → `RowOpts.showDone` and `TaskStore.forDay` (both list and
    grid);
  - the Esc owners (TaskList, CalendarGrid, CommandBar `onclear`) call `filters.clear()`;
  - "No matches." while any filter is on;
  - the `header` snippet type changes in its 4 sites;
  - the ARIA names from the design.
- Files: create `FilterStrip.svelte` and `StatusCounter.svelte` (+ tests); modify `App.svelte`,
  `TaskList.svelte`, `CalendarGrid.svelte`, `CommandBar.svelte` wiring, `tree.ts` (+ test) and
  `stores/tasks.svelte.ts` (+ test).
- Reuse: `StatusCheck` (E1), `PriorityCounter`, `filterCounts`.
- Existing tests to update: `priority-marker.spec.ts:710-713` (always shown) and
  `shortcut-help.spec.ts:366-391`.
- Acceptance tests to turn green: e2e AC-1, AC-2, AC-3, AC-4, AC-5, AC-6, AC-7, AC-8, AC-9, AC-12,
  AC-13, AC-21, AC-22, AC-23 and AC-25 (mac).
- Done when: green, plus a real-app look (`make run`) in light and dark. The strip is checked against
  the prototype at app scale.
- Depends on: 1, E1

## Slice 3 — mac: leaving rows (match diff), no inherit on add, reveal
- ACs: AC-10, AC-11, AC-14, AC-20, AC-24
- Goal:
  - `TaskFilters.track` (scoped baseline incl. `selectionKey`, `baseline ∩ present − matched`, cancel
    on re-match, grace cleared on a new scope, `untrack` on the baseline read);
  - the pending rows in `shows`;
  - each view's `matchedIds`/`presentIds` and its `$effect.pre`, declared above its readers;
  - `hideFiltered` with the visible-guard, replacing `hidePrio`;
  - remove `cyclePriority`'s grace start and `prio.leaves`;
  - the added set: `noteAdded` at every add site (TaskList `add`/`submitBelow`, CalendarGrid bar and
    cell line), which also stop passing the level;
  - App calls `forgetAdded` on day, period and mode changes;
  - `revealTask` clears hiding filters.
- Files: `task-filters.svelte.ts` (+ test: fake timers, undo cancels, a toggle with unchanged
  matches, a new scope), `TaskList.svelte`, `CalendarGrid.svelte`, `App.svelte`, `actions.ts`
  (+ test), and a component test that the leaving row is the **same DOM node** across the change.
- Existing tests to update: `priority-filter.spec.ts:314-349` and `:745-801`, and
  `list-inline-add.spec.ts:528-552` (no inherited priority; the task stays visible);
  `priority-filter.spec.ts:628-663` (reveal).
- Acceptance tests to turn green: e2e AC-10 (incl. the selection moving off, and undo), AC-11 (list,
  `n`, Enter, empty line, week bar, cell), AC-14 (reload), AC-20 and AC-24.
- Done when: green, plus a **full** `make test-e2e` (reorder and swipe `@perf` locally: re-run a
  failing perf spec alone and against main before calling it a regression).
- Depends on: 2

## Slice 4 — Android: rule, rows and view-model filters
- ACs: AC-3, AC-4, AC-7, AC-8, AC-9, AC-15, AC-16, AC-20, AC-21, AC-22, AC-25 (JVM level)
- Goal:
  - implement `Filters.kt` over `DayTask`;
  - `rows()`: hit = matches, or in `filterKeep`, `pending` or `added`; done rows follow
    `showCompleted || keep || Done selected`; context rows set on a copy after `RowCache`; matching
    subtasks show under collapsed parents;
  - VM: the `filters` flow joins the combine through `Overlay`, with `toggleFilter`/`clearFilters`;
  - `Ready.filters`, `filterCounts` (the day: `tasksList` before show completed; the week: deduped
    by id), `matched`, `present` and `scope`;
  - `DaySection.filtered`;
  - the memo keys extended per the design.
- Files: `Filters.kt` (+ `FiltersTest.kt` reading `test/fixtures/filters.json` via `MiniJson`),
  `TodayRows.kt` (+ `TodayRowsTest.kt` cases), `TodayViewModel.kt` (+ `TodayViewModelTest.kt`) and
  `TodayUiState.kt`.
- Reuse: `Phase.toStatus`, `Priority.toPriority`, `RowCache`, `memo`, `Overlay`.
- Acceptance tests to turn green: Android JVM acceptance for AC-3, AC-4, AC-7, AC-8, AC-9, AC-15,
  AC-16, AC-20, AC-21, AC-22 and AC-25, including toggling a filter on an unchanged view.
- Done when: `make android-check` and `make test-unit` (the shared fixture) are green.
- Depends on: 0 (the fixture is filled by the test writer; it runs alongside slices 1–3)

## Slice 5 — Android: leaving rows, added set, reveal
- ACs: AC-10, AC-11, AC-14, AC-24 (JVM level)
- Goal:
  - the leave step, `.onEach { leaveDiff(it) }` before `.flowOn(calls).stateIn(...)`:
    - a new scope cancels `filterJobs` and clears `filterKeep`;
    - on the same scope, `baseline ∩ present − matched` gets `GRACE_MS` jobs, re-matches cancel
      their jobs, and then the baseline moves forward;
  - `pending` is fed to `rows()`;
  - the `added` set from `add`/`addTo`, reset by `toggleFilter`, `clearFilters`, `go`, `goToday`,
    `pick` and `showMode`;
  - `revealOnToday` clears filters that hide the task.
- Files: `TodayViewModel.kt` (+ tests on virtual time: a status change under a filter is kept 2 s
  then hidden; undo cancels; a zero-count toggle then a change still gets grace; the stream stops
  when unsubscribed).
- Acceptance tests to turn green: Android JVM AC-10, AC-11, AC-14 (a new VM over the same prefs) and
  AC-24.
- Done when: `make android-check` is green.
- Depends on: 4

## Slice 6 — Android: filter button, summary chips, sheet and empty lines
- ACs: AC-15, AC-16, AC-17, AC-18, AC-19, AC-23, AC-24 (device level)
- Goal:
  - count line: remove the "N done" toggle and add the `FilterButton` (`Glyphs.Filter`, tint and
    badge while active);
  - `FilterSummary` chips with ✕;
  - `FilterSheet` (`ModalBottomSheet`):
    - a Show completed switch with the done count;
    - priority chips (`PriorityDot`) and status chips (the `StatusCheck` composable), toggleable
      with `Role.Checkbox`, in PriorityChoice's look;
    - Clear;
    - it closes on scrim, swipe or Back;
  - "No matching tasks" in the day list and in each filtered empty week section (`DaySection.filtered`);
  - the context-row alpha;
  - the androidTest helpers: `TodaySupport.doneToggle` goes through the sheet, and the counts regex
    is checked.
- Files: create `FilterSheet.kt`; modify `TodayScreen.kt`, `WeekAgenda.kt`, `strings.xml` and
  `androidTest/.../TodaySupport.kt`.
- Acceptance tests to turn green: instrumented `FiltersTest` (AC-15, AC-16, AC-17, AC-18, AC-19,
  AC-23) and `RevealTest` (AC-24); `TodayTest.ac4_showCompletedPersists` still passes through the
  sheet.
- Done when:
  - `make android-check` is green;
  - one full `make android-test-device` run, detached with a stall watchdog and its ETA reported;
    each failure gets a cause line or a base reproduction;
  - the APK is launched on the AVD in light and dark and compared with the prototype.
- Depends on: 5

## Slice 7 — Docs and ADR 0047
- ACs: (docs: spec → Docs)
- Goal:
  - `docs/adr/0047-unified-task-filters.md`, which refines 0039 and through it 0028; add "refined by
    0047" to their status lines;
  - re-check the ADR number against main, mobile-search and in-flight designs before writing;
  - update `docs/architecture.md` (`:62-66` filters, the Android row) and `docs/design.md` (filters,
    the key table `3 2 1 0` multi-select, Esc, the strip, the Android filter sheet; drop
    "new tasks take the active priority");
  - update `website/docs/mac/filtering.md` and `website/docs/android/overview.md`, with screenshots
    if the site's `Shot` names need new captures.
- Files: as above.
- Done when: `make lint` and `make check` are green, and the docs build passes (the docs workflow's
  command, if local).
- Depends on: 3, 6

## Expected-failing tracker
| AC | Turned green in slice |
|---|---|
| AC-1 | 2 |
| AC-2 | 2 |
| AC-3 | 2 (mac), 4 (Android) |
| AC-4 | 2 (mac), 4 (Android) |
| AC-5 | 2 |
| AC-6 | 2 |
| AC-7 | 2 (mac), 4 (Android) |
| AC-8 | 2 (mac), 4 (Android) |
| AC-9 | 2 (mac), 4 (Android) |
| AC-10 | 3 (mac), 5 (Android) |
| AC-11 | 3 (mac), 5 (Android) |
| AC-12 | 2 |
| AC-13 | 2 |
| AC-14 | 3 (mac), 5 (Android) |
| AC-15 | 4 (JVM), 6 (device) |
| AC-16 | 4 (JVM), 6 (device) |
| AC-17 | 6 |
| AC-18 | 6 |
| AC-19 | 4 (JVM), 6 (device) |
| AC-20 | 3 (mac), 4 (Android) |
| AC-21 | 2 (mac), 4 (Android) |
| AC-22 | 1 (mac priority), 2 (mac status), 4 (Android) |
| AC-23 | 2 (mac), 6 (Android) |
| AC-24 | 3 (mac), 5 (JVM), 6 (device) |
| AC-25 | 2 (mac), 4 (Android) |
